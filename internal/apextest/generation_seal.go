package apextest

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/glade-sh/glade/internal/filestamp"
)

// Generation seal
//
// A generation is the set of source and companion metadata bytes one request
// compiles, with the SHA-256 of each file taken from those same bytes when
// they were captured (typesys.BuildArtifacts, or the source cache's own read).
// Everything a request computes is computed from the captured bytes; nothing
// after capture reads a source from disk to compile, analyze or plan it. The
// content digests are the generation's identity, and every cache is keyed by
// them.
//
// What the captured bytes cannot say is whether they are still the content of
// the files. A file's stamp (device, inode, size, mtime, ctime) answers that
// only for a file that was already quiet when it was read: a later write moves
// mtime or ctime past the read. A file touched within fileDigestTrustAge of
// the read is racy. A same-size write inside one timestamp tick can leave
// every stamp field unchanged, so for a racy file only its bytes are evidence.
//
// requestFileDigests is the seal of one request's generation. It holds, per
// file, the evidence that the captured digest is the file's content:
//
//   - proven: the file was read (or found in the process-wide trust table)
//     under a stamp that was already quiet at that read. A later match of the
//     same stamp proves the same bytes, so later boundaries only stat.
//     A recently saved file the filesystem clock has ticked past counts as
//     quiet too while its probe remains valid; see quietByTickLocked.
//   - pending: the file is racy. Boundaries accept the captured digest
//     without reading and the seal reads it. A racy source whose size is not
//     the captured size is read at its first boundary instead: it cannot
//     hold the captured bytes.
//   - sealed: the seal read the file and it matched.
//
// A request that seals calls beginSealing before its first validation
// boundary and seal after its last one. seal is where the request is decided:
// it reads every pending file once, and requires each read to have come from
// the file the path still names afterwards (see readCurrentFileDigest). A
// pending file is decided by its own read. A proven file is decided by the
// stamp comparison of its last boundary while its proof remains valid.
//
// Each file matches its captured bytes at its own last validation. A file
// can change while the request finishes checking other files. The request
// continues to use its captured bytes.
//
// Two rules bind the rest of the request to that decision:
//
//   - Results. A request reports nothing derived from the generation (pass,
//     fail, diagnostics, a warm-up's nil) until seal has accepted it. A
//     rejected request reports the source snapshot mismatch instead and its
//     caller rebuilds the generation and retries.
//   - Publication. Every write of generation-derived state to a shared cache,
//     in memory or on disk, goes through publish. Before the seal the write
//     is queued; an accepted seal runs the queue in order, a rejected seal
//     drops it. A background writer is handed its write only at acceptance,
//     so no queued or detached writer holds a write for a generation that can
//     still be rejected. A boundary that sees the files move after an
//     accepted seal leaves the decision alone and stops further publication.
//
// An unchanged file normally needs at most one read. If its clock proof
// expires or is revoked before the seal, the seal reads it again.
//
// A request that never calls beginSealing has no later decision point. It
// reads a racy file at every boundary and publishes immediately after the
// boundary that guards each publication.
type requestFileDigests struct {
	mu      sync.Mutex
	entries map[string]requestFileDigestEntry
	// sealing is set by beginSealing.
	sealing  bool
	decision sealDecision
	err      error
	// deferred are the publications queued until the seal accepts.
	deferred []func()
	// drifted is set when a boundary after an accepted seal saw the files
	// move on. The decision stands; nothing more is published.
	drifted bool
	// sizes are the byte lengths of the captured sources, where known.
	sizes map[string]int64
	// Most projects use one device. Keep its clock observation inline and
	// allocate a map only if the request reads a second device.
	clockDevice uint64
	clockTick   fileClockTick
	otherTicks  map[uint64]fileClockTick
}

type fileClockTick struct {
	ctime  int64
	proof  *fileClockProof
	ok     bool
	probed bool
}

type requestFileDigestEntry struct {
	proof  *fileClockProof
	stamp  filestamp.Stamp
	digest [sha256.Size]byte
	state  requestFileDigestState
}

type requestFileDigestState uint8

const (
	requestDigestProven requestFileDigestState = iota
	requestDigestPending
	requestDigestSealed
	requestDigestNeedsReread // hashed at a boundary without proof
)

type sealDecision uint8

const (
	sealOpen sealDecision = iota
	sealAccepted
	sealRejected
)

// beginSealing commits the request to call seal before it reports a result.
// Call it before the request's first validation boundary. A second call
// starts a new decision: digests the previous seal read are dropped, because
// they decided that phase and not this one. It reports whether this call
// opened the decision, which makes the caller the one that must seal.
func (r *requestFileDigests) beginSealing() (owner bool) {
	if r == nil {
		return false
	}
	r.mu.Lock()
	owner = r.decision != sealRejected && !(r.sealing && r.decision == sealOpen)
	r.sealing = true
	if r.decision == sealAccepted {
		r.decision = sealOpen
		r.drifted = false
		for path, entry := range r.entries {
			if entry.state == requestDigestSealed {
				delete(r.entries, path)
			}
		}
	}
	r.mu.Unlock()
	return owner
}

// expectSizes records the byte length of each captured source. A boundary
// reads a racy file of another size at once instead of leaving it to the seal.
func (r *requestFileDigests) expectSizes(sources map[string]string) {
	if r == nil || len(sources) == 0 {
		return
	}
	r.mu.Lock()
	if r.sizes == nil {
		r.sizes = make(map[string]int64, len(sources))
	}
	for path, raw := range sources {
		r.sizes[path] = int64(len(raw))
	}
	r.mu.Unlock()
}

// digest returns the SHA-256 of path's current content for a caller with no
// captured digest to compare. It reads a racy file on every call.
func (r *requestFileDigests) digest(path string) ([sha256.Size]byte, error) {
	if r == nil {
		return currentFileDigest(path)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.resolveLocked(path, nil)
}

// current returns the SHA-256 of path's current content for a boundary that
// compares it with captured, the digest the generation holds for path. A
// digest other than captured rejects the request.
func (r *requestFileDigests) current(path string, captured [sha256.Size]byte) ([sha256.Size]byte, error) {
	if r == nil {
		return currentFileDigest(path)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	digest, err := r.resolveLocked(path, &captured)
	if err != nil {
		r.rejectLocked(sourceSnapshotMismatch(path, captured, nil, err))
	} else if digest != captured {
		r.rejectLocked(sourceSnapshotMismatch(path, captured, &digest, nil))
	}
	return digest, err
}

// absent is the boundary check of a path the generation captured as missing.
// It returns nil while the path still does not exist, and rejects the request
// otherwise.
func (r *requestFileDigests) absent(path string) error {
	_, statErr := os.Stat(path)
	if os.IsNotExist(statErr) {
		return nil
	}
	var mismatch error
	if statErr != nil {
		mismatch = sourceSnapshotMismatch(path, [sha256.Size]byte{}, nil, statErr)
	} else if actual, err := currentFileDigest(path); err != nil {
		mismatch = sourceSnapshotMismatch(path, [sha256.Size]byte{}, nil, err)
	} else {
		mismatch = sourceSnapshotMismatch(path, [sha256.Size]byte{}, &actual, nil)
	}
	if r != nil {
		r.mu.Lock()
		r.rejectLocked(mismatch)
		r.mu.Unlock()
	}
	return mismatch
}

func (r *requestFileDigests) resolveLocked(path string, captured *[sha256.Size]byte) ([sha256.Size]byte, error) {
	stamp, statOK := requestDigestStat(path)
	entry, hit := r.entries[path]
	deferrable := captured != nil && r.sealing && r.decision == sealOpen
	if hit && statOK && entry.stamp == stamp {
		if entry.proof.valid() {
			if entry.state == requestDigestProven || entry.state == requestDigestSealed || (captured != nil && *captured == entry.digest) {
				return entry.digest, nil
			}
		} else if deferrable && *captured == entry.digest {
			// The seal will read the bytes. Keep the expired proof so even a
			// newly populated shared table cannot stand in for that read.
			return entry.digest, nil
		}
	}
	// A racy file this request has not seen waits for the seal. A stamp the
	// request has seen move is a possible write: read now, so a changed file
	// fails at this boundary. So does a file whose size is not the captured
	// size: it cannot hold the captured bytes, and the request should not
	// compile a generation that is already known to be gone.
	//
	// A racy file the filesystem clock has already ticked past is not racy
	// any more: it is read now, once, and that read proves it.
	var proof *fileClockProof
	if !hit && statOK && deferrable && !stamp.OlderThan(fileDigestNow(), fileDigestTrustAge) {
		if size, known := r.sizes[path]; !known || size == stamp.Size {
			if proof = r.quietByTickLocked(stamp); proof == nil {
				r.storeLocked(path, requestFileDigestEntry{stamp: stamp, digest: *captured, state: requestDigestPending})
				return *captured, nil
			}
		}
	}
	read, trust, err := currentFileDigestWithClockProof(path, stamp, statOK, proof)
	if err != nil || trust == digestUnstamped {
		// A boundary that compares this result rejects the request.
		return read.digest, err
	}
	switch {
	case trust == digestAdmitted:
		r.storeLocked(path, requestFileDigestEntry{stamp: read.stamp, digest: read.digest, proof: read.proof})
	case deferrable && read.digest == *captured:
		// Rewritten with the captured bytes. The new stamp is racy, so this
		// read says nothing about a later boundary; the seal reads again.
		r.storeLocked(path, requestFileDigestEntry{stamp: read.stamp, digest: read.digest, state: requestDigestNeedsReread})
	default:
		delete(r.entries, path)
	}
	return read.digest, nil
}

func (r *requestFileDigests) storeLocked(path string, entry requestFileDigestEntry) {
	if r.entries == nil {
		r.entries = make(map[string]requestFileDigestEntry)
	}
	r.entries[path] = entry
}

func (r *requestFileDigests) rejectLocked(err error) {
	if r.decision == sealRejected {
		return
	}
	if r.decision == sealAccepted {
		r.drifted = true
		return
	}
	r.decision = sealRejected
	r.err = err
	r.deferred = nil
}

// reject records that the request's generation is not the one on disk. Queued
// publications are dropped and seal reports err.
func (r *requestFileDigests) reject(err error) {
	if r == nil || err == nil {
		return
	}
	r.mu.Lock()
	r.rejectLocked(err)
	r.mu.Unlock()
}

// rejected reports whether a boundary or the seal rejected the request.
func (r *requestFileDigests) rejected() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.decision == sealRejected
}

// publish runs write, a publication of state derived from the request's
// generation to a cache other requests or processes read. A sealing request
// queues it until the seal accepts and drops it when the seal rejects.
func (r *requestFileDigests) publish(write func()) {
	if r == nil {
		write()
		return
	}
	r.mu.Lock()
	switch {
	case r.decision == sealRejected || r.drifted:
		r.mu.Unlock()
	case r.sealing && r.decision == sealOpen:
		r.deferred = append(r.deferred, write)
		r.mu.Unlock()
	default:
		r.mu.Unlock()
		write()
	}
}

// seal decides the request. It reads every pending file once and rejects the
// request on the first one whose bytes are not the captured bytes. It also
// rereads files whose clock proof expired or was revoked. Other proven and
// absent files need no second look: every boundary observed them, the last
// one just before the seal. An accepted seal runs the queued
// publications in order. seal is idempotent, and a request that is not
// sealing only reports an earlier rejection.
func (r *requestFileDigests) seal() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	if !r.sealing || r.decision != sealOpen {
		err := r.err
		r.mu.Unlock()
		return err
	}
	clock := activeFileClock()
	for {
		epoch := clock.epoch.Load()
		var pending []string
		for path, entry := range r.entries {
			if entry.state == requestDigestPending || entry.state == requestDigestNeedsReread || !entry.proof.valid() {
				pending = append(pending, path)
			}
		}
		sort.Strings(pending)
		for _, path := range pending {
			if err := r.sealPendingLocked(path, r.entries[path]); err != nil {
				r.rejectLocked(err)
				r.mu.Unlock()
				return err
			}
		}
		// A rollback observed while checking another file also revokes
		// proofs already visited in this pass.
		if clock.epoch.Load() == epoch {
			break
		}
	}
	r.decision = sealAccepted
	deferred := r.deferred
	r.deferred = nil
	r.mu.Unlock()
	for _, write := range deferred {
		write()
	}
	return nil
}

func (r *requestFileDigests) sealPendingLocked(path string, entry requestFileDigestEntry) error {
	// This request deferred its read or lost its proof. Another request may
	// have populated the shared digest table in the meantime.
	read, trust, err := readCurrentFileDigest(path, filestamp.Stamp{}, nil)
	if err != nil {
		return sourceSnapshotMismatch(path, entry.digest, nil, err)
	}
	if read.digest != entry.digest {
		return sourceSnapshotMismatch(path, entry.digest, &read.digest, nil)
	}
	if trust != digestUnstamped {
		r.entries[path] = requestFileDigestEntry{stamp: read.stamp, digest: read.digest, proof: read.proof, state: requestDigestSealed}
	} else {
		delete(r.entries, path)
	}
	return nil
}

// quietByTickLocked reports whether the filesystem clock has moved past
// stamp's ctime. The 2 s rule treats every recently saved file as racy because
// the tick length of its filesystem is unknown. A probe measures it instead:
// the request writes one byte to a file of its own on the same device and
// reads that file's ctime back. The kernel stamps every content change with
// the filesystem clock. While the clock advances, a write to any file on the
// device after the probe gets a ctime no earlier than the probe's. A file
// whose ctime is strictly earlier than the probe's therefore cannot be written
// again without its stamp moving. A read that starts after the probe proves
// such a file exactly as a read of an old file does. A file in the probe's
// own tick stays racy and waits for the seal.
//
// A fresh probe is still a lower bound for that device. Refresh when a bound
// is stale or does not prove the stamp. A device with no probe location keeps
// the 2 s rule.
func (r *requestFileDigests) quietByTickLocked(stamp filestamp.Stamp) *fileClockProof {
	primary := r.clockDevice == stamp.Dev || (!r.clockTick.ok && !r.clockTick.probed)
	tick := r.clockTick
	if !primary {
		tick = r.otherTicks[stamp.Dev]
	}
	if tick.probed && !tick.ok {
		return nil
	}
	clock := activeFileClock()
	if tick.ok && tick.proof.valid() {
		if stamp.Ctime < tick.ctime {
			return tick.proof
		}
		if tick.probed {
			return nil
		}
	}
	tick = clock.observe(stamp.Dev, stamp.Ctime)
	if primary {
		r.clockDevice, r.clockTick = stamp.Dev, tick
	} else {
		if r.otherTicks == nil {
			r.otherTicks = make(map[uint64]fileClockTick)
		}
		r.otherTicks[stamp.Dev] = tick
	}
	if tick.ok && stamp.Ctime < tick.ctime {
		return tick.proof
	}
	return nil
}

// Each successful probe owns an immutable proof. Refreshing a bound never
// renews the lifetime of a digest verified with an earlier probe.
type fileClockProof struct {
	clock *fileClock
	taken fileClockTime
	epoch uint64
}

func (p *fileClockProof) valid() bool {
	if p == nil {
		return true // no dependency on the filesystem clock probe
	}
	c := p.clock
	now := c.readTime()
	if now.wall < p.taken.wall {
		// Record the rollback even when a digest lookup detects it first.
		c.mu.Lock()
		if p.epoch == c.epoch.Load() {
			c.discardTicksLocked()
		}
		c.mu.Unlock()
		return false
	}
	return p.taken.freshAt(now) && p.epoch == c.epoch.Load()
}

type fileClock struct {
	probe func(dev uint64) (int64, bool)
	now   func() fileClockTime
	mu    sync.Mutex
	ticks map[uint64]fileClockTick
	epoch atomic.Uint64 // Rollback or runtime invalidation revokes request-local ticks too.
}

const fileClockProbeTTL = time.Second

type fileClockTime struct {
	wall      int64
	monotonic time.Duration
}

func (t fileClockTime) freshAt(now fileClockTime) bool {
	return t.wall <= now.wall && now.monotonic-t.monotonic <= fileClockProbeTTL
}

var fileClockStart = time.Now()

func (c *fileClock) readTime() fileClockTime {
	if c.now != nil {
		return c.now()
	}
	now := time.Now()
	return fileClockTime{wall: now.UnixNano(), monotonic: now.Sub(fileClockStart)}
}

var processFileClock = fileClock{probe: probeFileClock}

// Tests get a separate cache for each simulated clock.
var fileClockProbeHook atomic.Pointer[fileClock]

// SetFileValidationTimeForTesting holds the digest age and the device clock
// at one instant. Read-budget tests can exercise a request within one proof
// lifetime regardless of the time the instrumented runner takes.
func SetFileValidationTimeForTesting(now time.Time) func() {
	fixed := func() time.Time { return now }
	clock := &fileClock{
		now:   func() fileClockTime { return fileClockTime{wall: now.UnixNano()} },
		probe: func(uint64) (int64, bool) { return now.UnixNano(), true },
	}
	oldTime := fileDigestClock.Swap(&fixed)
	oldClock := fileClockProbeHook.Swap(clock)
	return func() {
		fileClockProbeHook.Store(oldClock)
		fileDigestClock.Store(oldTime)
	}
}

func activeFileClock() *fileClock {
	if clock := fileClockProbeHook.Load(); clock != nil {
		return clock
	}
	return &processFileClock
}

func (c *fileClock) observe(dev uint64, before int64) fileClockTick {
	c.mu.Lock()
	started := c.readTime()
	bound := c.cachedTickLocked(dev, started)
	epoch := c.epoch.Load()
	c.mu.Unlock()
	if bound.ok && before < bound.ctime {
		return bound
	}
	ctime, ok := c.probe(dev)
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.readTime()
	bound = c.cachedTickLocked(dev, now)
	// A filesystem stamp ahead of completion also reveals a rollback, even
	// when completion is later than the starting wall time.
	if (ok && ctime > now.wall) || (epoch == c.epoch.Load() && now.wall < started.wall) {
		c.discardTicksLocked()
		bound = fileClockTick{}
	}
	// Another request may have finished a newer probe while ours ran.
	// A probe spanning a detected rollback or the TTL cannot publish a bound.
	if ok && epoch == c.epoch.Load() && started.freshAt(now) && (!bound.ok || bound.ctime < ctime) {
		if c.ticks == nil {
			c.ticks = make(map[uint64]fileClockTick)
		}
		// Compare wall time at completion and measure age from before the write.
		taken := fileClockTime{wall: now.wall, monotonic: started.monotonic}
		proof := &fileClockProof{clock: c, taken: taken, epoch: epoch}
		bound = fileClockTick{ctime: ctime, proof: proof, ok: true}
		c.ticks[dev] = bound
	}
	bound.probed = true
	return bound
}

func (c *fileClock) cachedTickLocked(dev uint64, now fileClockTime) fileClockTick {
	bound := c.ticks[dev]
	if !bound.ok || bound.proof.taken.freshAt(now) {
		return bound
	}
	if now.wall < bound.proof.taken.wall {
		c.discardTicksLocked()
	} else {
		delete(c.ticks, dev)
	}
	return fileClockTick{}
}

func (c *fileClock) discardTicksLocked() {
	clear(c.ticks)
	c.epoch.Add(1)
}

// fileClockProbeDirs are the places the probe file may live. Each is outside
// any project; the first one on the wanted device wins.
func fileClockProbeDirs() []string {
	dirs := []string{os.TempDir()}
	if cache, err := os.UserCacheDir(); err == nil {
		dirs = append(dirs, filepath.Join(cache, "glade"))
	}
	return dirs
}

var fileClockProbeDevices sync.Map // device -> *os.File, nil when unavailable

// Keep the descriptor for the process lifetime. Unlink its private name
// before publishing it so refreshes need no pathname and leave no artifacts.
func openFileClockProbe(dev uint64) *os.File {
	for _, parent := range fileClockProbeDirs() {
		dir, err := os.MkdirTemp(parent, "glade-clock-")
		if err != nil {
			continue
		}
		path := filepath.Join(dir, "tick")
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if err != nil {
			_ = os.Remove(dir)
			continue
		}
		unlinkErr := os.Remove(path)
		_ = os.Remove(dir)
		if stamp, ok := filestamp.Fstat(f); unlinkErr == nil && ok && stamp.Dev == dev {
			return f
		}
		_ = f.Close()
	}
	return nil
}

func probeFileClock(dev uint64) (int64, bool) {
	value, known := fileClockProbeDevices.Load(dev)
	if !known {
		candidate := openFileClockProbe(dev)
		var loaded bool
		value, loaded = fileClockProbeDevices.LoadOrStore(dev, candidate)
		if loaded && candidate != nil {
			_ = candidate.Close()
		}
	}
	probe := value.(*os.File)
	if probe == nil {
		return 0, false
	}
	if _, err := probe.WriteAt([]byte{0}, 0); err != nil {
		return 0, false
	}
	stamp, ok := filestamp.Fstat(probe)
	if !ok || stamp.Dev != dev {
		return 0, false
	}
	return stamp.Ctime, true
}
