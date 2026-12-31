package startupcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/glade-sh/glade/internal/filestamp"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Version 24 invalidates snapshots from both version 23 branches. Rebuilt
// snapshots exclude rejected custom metadata batches and include administrator
// grants and Process Builder registration order. Version 25 adds
// MetadataRegistry.OrdersOutsideProject, the Orders capability retained while a
// project overrides Orders. Version 26 adds Param.Final, without which a
// restored method would accept a write to a final parameter, and
// the source positions compiled programs gained (TokenPos, OperatorPos and
// TrimmedLines). It drops Record.ReadOnlyChildLookup. Version 27 adds
// MetadataRegistry.SharingSets and SharingRules: a snapshot without them would
// read as a project that has neither.
// Version 29 adds Level, FromKind and FromName to SharingRuleTarget, without
// which an owner sharing rule is not followed. Version 32 adds what 0.5.6 stores of
// flows and workflow rules: FlowUpdateNumber and BooleanFilter. 0.5.5 has version 31.
const Version = 32

const manifestSchemaVersion = 1

// DAPCacheVersion tracks shared invalidations and changes to debugger snapshots.
// Generation 32 rebuilds the seeded Organization for scratch country and language.
// Generation 40 requires PersonAccount record type validation and retains
// the source line heap sizes added in generation 39.
// Generation 41 rebuilds snapshots with custom object deployment ordinals.
// Generation 44 rebuilds snapshots with final method parameters and trimmed
// source lines.
// Generation 45 rebuilds snapshots with the profile access rows and record
// fields that the seeded org gained.
// Generation 46 rebuilds snapshots with the sharing sets and sharing rules of
// the project.
// Generation 47 rebuilds snapshots whose Apex ran below the version floor.
const DAPCacheVersion = Version + 20

// SubdirTest is the on-disk cache directory used by glade test.
const SubdirTest = ".glade/test"

// SubdirDAP is the on-disk cache used by the DAP/debug path.
const SubdirDAP = ".glade/dap"

const stateFile = "startup.json"

type CompiledRuntime struct {
	Methods   map[string]vm.Method `json:"methods,omitempty"`
	Classes   []vm.Class           `json:"classes,omitempty"`
	Triggers  []vm.Trigger         `json:"triggers,omitempty"`
	PageNames []string             `json:"pageNames,omitempty"`
	// PageSourcesValidated marks registrations validated against source files alone.
	PageSourcesValidated bool `json:"pageSourcesValidated,omitempty"`
	// PageRegistryCandidates holds rejected source files that an in-memory
	// accepted definition could replace, grouped by project root.
	PageRegistryCandidates map[string][]string `json:"pageRegistryCandidates,omitempty"`
}

func (r *CompiledRuntime) restoreLiteralText() {
	vm.RestoreLiteralText(r.Methods, r.Classes, r.Triggers)
}

type Entry struct {
	Version     int              `json:"version"`
	ProjectRoot string           `json:"projectRoot"`
	BuiltAt     string           `json:"builtAt"`
	PlatformABI string           `json:"platformAbi"`
	RuntimeABI  string           `json:"runtimeAbi,omitempty"`
	RuntimeKey  string           `json:"runtimeKey,omitempty"`
	Manifest    Manifest         `json:"manifest"`
	Org         storage.OrgState `json:"org"`
	Runtime     CompiledRuntime  `json:"runtime"`
	// Inputs are the input-view observations the entry was built from. Only
	// debugger entries carry them; the JSON cache persists them and the split
	// test cache does not.
	Inputs []inputview.Observation `json:"inputs,omitempty"`
}

type Manifest struct {
	SchemaVersion    int         `json:"schemaVersion"`
	ProjectRoot      string      `json:"projectRoot"`
	SourceAPIVersion string      `json:"sourceApiVersion,omitempty"`
	Namespace        string      `json:"namespace,omitempty"`
	ProjectDigest    string      `json:"projectDigest"`
	Features         []string    `json:"features,omitempty"`
	Complete         bool        `json:"complete"`
	Files            []File      `json:"files"`
	ConfigFiles      []File      `json:"configFiles"`
	PackageRoots     []Directory `json:"packageRoots"`
}

type File struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
	SHA256  string `json:"sha256"`
}

type Directory struct {
	Path    string `json:"path"`
	ModTime int64  `json:"modTime"`
}

type ReadStats struct {
	ValidationNS int64 `json:"validationNs,omitempty"`
	DecodeNS     int64 `json:"decodeNs,omitempty"`
}

type WriteStats struct {
	EncodeNS int64 `json:"encodeNs,omitempty"`
}

// ValidatedInput is an immutable, content-exact startup-cache input
// generation. Cache readers may share one proof for a request instead of
// repeating project loading, directory discovery, and file hashing.
//
// A source digest snapshot says which bytes an index was built from, not what
// the files hold now. The proof may carry a snapshot digest for an Apex source
// without reading the file only when the caller's current-digest lookup
// returned it; the caller then stands behind it (the test runner's lookup is
// its generation seal). An Apex digest taken from the snapshot alone is
// recorded as unproven, and a freshness decision reads that file.
type ValidatedInput struct {
	hasApplicationFiles bool
	projectRoot         string
	manifest            Manifest
	digest              string
	// unproven are the absolute paths whose manifest digest came from the
	// snapshot with no current-digest lookup behind it.
	unproven []string
	// current is the caller's current-digest lookup, kept for the live
	// comparison a timestamp-only difference falls back to.
	current currentDigests
}

// currentDigests is a caller's lookup of digests it holds for the current
// content of selected paths. A miss means the file must be read.
type currentDigests struct {
	eligible func(string) bool
	lookup   func(string) ([sha256.Size]byte, bool)
}

func newCurrentDigests(eligible func(string) bool, lookups []func(string) ([sha256.Size]byte, bool)) currentDigests {
	if len(lookups) == 0 || lookups[0] == nil {
		return currentDigests{}
	}
	return currentDigests{eligible: eligible, lookup: lookups[0]}
}

func (c currentDigests) digest(path string) ([sha256.Size]byte, bool) {
	if c.lookup == nil || (c.eligible != nil && !c.eligible(path)) {
		return [sha256.Size]byte{}, false
	}
	return c.lookup(path)
}

// inputReadHook observes every file this package reads to hash for a manifest
// or a freshness decision.
var inputReadHook atomic.Pointer[func(string)]

// SetInputReadHookForTesting observes the files hashed from disk. The
// returned function restores the previous hook.
func SetInputReadHookForTesting(hook func(path string)) func() {
	var next *func(string)
	if hook != nil {
		next = &hook
	}
	previous := inputReadHook.Swap(next)
	return func() { inputReadHook.Store(previous) }
}

func observeInputRead(path string) {
	if hook := inputReadHook.Load(); hook != nil {
		(*hook)(path)
	}
}

// ValidateInputWithSourceDigests builds one full content-hash proof for the
// current project generation. A complete Apex source digest snapshot avoids
// rereading those source bodies; all other inputs are hashed from disk.
func ValidateInputWithSourceDigests(projectRoot string, digests *typesys.SourceDigestSet) (*ValidatedInput, error) {
	return validateInputWithSourceDigests(projectRoot, digests, nil)
}

// ValidateInputWithSourceDigestsAndDigestLookup can reuse digests from a
// caller's stamp-validated cache. The lookup must only return a digest for the
// file's current trusted identity; untrusted and absent entries return false.
func ValidateInputWithSourceDigestsAndDigestLookup(projectRoot string, digests *typesys.SourceDigestSet, lookup func(string) ([sha256.Size]byte, bool)) (*ValidatedInput, error) {
	return validateInputWithSourceDigests(projectRoot, digests, nil, lookup)
}

// ValidateInputWithSourceDigestsAndScopedLookup uses eligible as a cheap
// membership check before asking lookup for one current digest.
func ValidateInputWithSourceDigestsAndScopedLookup(projectRoot string, digests *typesys.SourceDigestSet, eligible func(string) bool, lookup func(string) ([sha256.Size]byte, bool)) (*ValidatedInput, error) {
	return validateInputWithSourceDigestsAndScope(projectRoot, digests, nil, eligible, lookup)
}

func validateInputWithSourceDigests(projectRoot string, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error), lookups ...func(string) ([sha256.Size]byte, bool)) (*ValidatedInput, error) {
	return validateInputWithSourceDigestsAndScope(projectRoot, digests, readFile, nil, lookups...)
}

func validateInputWithSourceDigestsAndScope(projectRoot string, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error), eligible func(string) bool, lookups ...func(string) ([sha256.Size]byte, bool)) (*ValidatedInput, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, err
	}
	root = filepath.Clean(root)
	loaded, err := project.Load(root)
	if err != nil {
		return nil, err
	}
	var unproven []string
	manifest, err := buildManifestTracked(root, loaded, true, digests, readFile, eligible, &unproven, lookups...)
	if err != nil {
		return nil, err
	}
	if !manifest.Complete {
		return nil, errors.New("startup cache validated input manifest is incomplete")
	}
	encoded, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(encoded)
	return &ValidatedInput{
		hasApplicationFiles: len(loaded.ApplicationFiles) != 0,
		projectRoot:         root,
		manifest:            cloneManifest(manifest),
		digest:              hex.EncodeToString(sum[:]),
		unproven:            unproven,
		current:             newCurrentDigests(eligible, lookups),
	}, nil
}

// ProjectRoot returns the canonical root bound to this proof.
func (input *ValidatedInput) ProjectRoot() string {
	if input == nil {
		return ""
	}
	return input.projectRoot
}

// Digest returns the canonical identity of every input in this proof.
func (input *ValidatedInput) Digest() string {
	if input == nil {
		return ""
	}
	return input.digest
}

// HasVisualforcePages reports whether the validated project inputs include page files.
func (input *ValidatedInput) HasVisualforcePages() bool {
	return input != nil && input.manifest.HasVisualforcePages()
}

// HasVisualforcePages reports whether the manifest lists page files.
func (manifest Manifest) HasVisualforcePages() bool {
	for _, file := range manifest.Files {
		path := strings.ToLower(file.Path)
		if strings.HasSuffix(path, ".page") || strings.HasSuffix(path, ".page-meta.xml") {
			return true
		}
	}
	return false
}

// HasApplicationFiles reports whether the validated project includes application metadata.
func (input *ValidatedInput) HasApplicationFiles() bool {
	return input != nil && input.hasApplicationFiles
}

// HasProfileFiles reports whether the validated project inputs include profiles.
func (input *ValidatedInput) HasProfileFiles() bool {
	if input == nil {
		return false
	}
	for _, file := range input.manifest.Files {
		path := strings.ToLower(file.Path)
		if strings.HasSuffix(path, ".profile") || strings.HasSuffix(path, ".profile-meta.xml") {
			return true
		}
	}
	return false
}

// Manifest returns a detached copy so callers cannot mutate the proof.
func (input *ValidatedInput) Manifest() Manifest {
	if input == nil {
		return Manifest{}
	}
	return cloneManifest(input.manifest)
}

func cloneManifest(manifest Manifest) Manifest {
	manifest.Features = append([]string(nil), manifest.Features...)
	manifest.Files = append([]File(nil), manifest.Files...)
	manifest.ConfigFiles = append([]File(nil), manifest.ConfigFiles...)
	manifest.PackageRoots = append([]Directory(nil), manifest.PackageRoots...)
	return manifest
}

func Read(projectRoot, subdir string) (*Entry, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, err
	}
	root = filepath.Clean(root)
	if subdir == SubdirTest {
		return readGob(root, subdir)
	}
	return readJSON(root, subdir)
}

func ReadWithStats(projectRoot, subdir string) (*Entry, ReadStats, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, ReadStats{}, err
	}
	root = filepath.Clean(root)
	if subdir == SubdirTest {
		return readSplitTestCacheWithStats(root, subdir)
	}
	entry, err := readJSON(root, subdir)
	return entry, ReadStats{}, err
}

// ReadFreshRuntimeWithSourceDigests validates a persisted runtime against the
// current source snapshot, runtime ABI, and exact runtime key before accepting
// the split test-cache payload.
func ReadFreshRuntimeWithSourceDigests(projectRoot, subdir string, expectedVersion int, expectedRuntimeABI, expectedRuntimeKey string, digests *typesys.SourceDigestSet) (*Entry, error) {
	return readFreshRuntimeWithSourceDigests(projectRoot, subdir, expectedVersion, expectedRuntimeABI, expectedRuntimeKey, digests, nil)
}

func readFreshRuntimeWithSourceDigests(projectRoot, subdir string, expectedVersion int, expectedRuntimeABI, expectedRuntimeKey string, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error)) (*Entry, error) {
	entry, _, err := readFreshRuntimeWithSourceDigestsAndStats(projectRoot, subdir, expectedVersion, expectedRuntimeABI, expectedRuntimeKey, digests, readFile)
	return entry, err
}

// ReadFreshRuntimeWithSourceDigestsAndStats is the measured variant of
// ReadFreshRuntimeWithSourceDigests.
func ReadFreshRuntimeWithSourceDigestsAndStats(projectRoot, subdir string, expectedVersion int, expectedRuntimeABI, expectedRuntimeKey string, digests *typesys.SourceDigestSet) (*Entry, ReadStats, error) {
	return readFreshRuntimeWithSourceDigestsAndStats(projectRoot, subdir, expectedVersion, expectedRuntimeABI, expectedRuntimeKey, digests, nil)
}

// ReadFreshRuntimeWithValidatedInput compares a cache entry against a
// previously established immutable input proof. It performs no project load,
// directory walk, or input hashing.
func ReadFreshRuntimeWithValidatedInput(projectRoot, subdir string, expectedVersion int, expectedRuntimeABI, expectedRuntimeKey string, input *ValidatedInput) (*Entry, error) {
	entry, _, err := ReadFreshRuntimeWithValidatedInputAndStats(projectRoot, subdir, expectedVersion, expectedRuntimeABI, expectedRuntimeKey, input)
	return entry, err
}

// ReadFreshRuntimeWithValidatedInputAndStats is the measured variant of
// ReadFreshRuntimeWithValidatedInput.
func ReadFreshRuntimeWithValidatedInputAndStats(projectRoot, subdir string, expectedVersion int, expectedRuntimeABI, expectedRuntimeKey string, input *ValidatedInput) (*Entry, ReadStats, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, ReadStats{}, err
	}
	root = filepath.Clean(root)
	if subdir == SubdirTest {
		return readFreshSplitTestRuntimeWithValidatedInput(root, subdir, expectedVersion, expectedRuntimeABI, expectedRuntimeKey, input)
	}
	started := time.Now()
	entry, err := readJSON(root, subdir)
	stats := ReadStats{ValidationNS: time.Since(started).Nanoseconds()}
	if err != nil || entry == nil {
		return entry, stats, err
	}
	validationStarted := time.Now()
	if !freshManifestWithValidatedInput(entry.Version, entry.ProjectRoot, entry.PlatformABI, entry.Manifest, root, expectedVersion, input) ||
		expectedRuntimeKey == "" || entry.RuntimeKey != expectedRuntimeKey ||
		(expectedRuntimeABI != "" && entry.RuntimeABI != expectedRuntimeABI) {
		stats.ValidationNS += time.Since(validationStarted).Nanoseconds()
		return nil, stats, nil
	}
	stats.ValidationNS += time.Since(validationStarted).Nanoseconds()
	return entry, stats, nil
}

func readFreshRuntimeWithSourceDigestsAndStats(projectRoot, subdir string, expectedVersion int, expectedRuntimeABI, expectedRuntimeKey string, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error)) (*Entry, ReadStats, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return nil, ReadStats{}, err
	}
	root = filepath.Clean(root)
	if subdir == SubdirTest {
		return readFreshSplitTestRuntimeWithSourceDigests(root, subdir, expectedVersion, expectedRuntimeABI, expectedRuntimeKey, digests, readFile)
	}
	started := time.Now()
	entry, err := readJSON(root, subdir)
	stats := ReadStats{ValidationNS: time.Since(started).Nanoseconds()}
	if err != nil || entry == nil {
		return entry, stats, err
	}
	validationStarted := time.Now()
	if !freshManifestWithSourceDigests(entry.Version, entry.ProjectRoot, entry.PlatformABI, entry.Manifest, root, expectedVersion, digests, readFile) ||
		expectedRuntimeKey == "" || entry.RuntimeKey != expectedRuntimeKey ||
		(expectedRuntimeABI != "" && entry.RuntimeABI != expectedRuntimeABI) {
		stats.ValidationNS += time.Since(validationStarted).Nanoseconds()
		return nil, stats, nil
	}
	stats.ValidationNS += time.Since(validationStarted).Nanoseconds()
	return entry, stats, nil
}

func readJSON(projectRoot, subdir string) (*Entry, error) {
	cacheRoot, err := openPrivateStartupCacheDir(projectRoot, subdir, false)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer cacheRoot.Close()
	data, err := cacheRoot.ReadFile(stateFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var entry Entry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, nil
	}
	entry.Runtime.restoreLiteralText()
	return &entry, nil
}

func Write(entry *Entry, subdir string) error {
	if subdir == SubdirTest {
		return writeGob(entry, subdir)
	}
	return writeJSON(entry, subdir)
}

func WriteWithStats(entry *Entry, subdir string) (WriteStats, error) {
	if subdir == SubdirTest {
		return writeSplitTestCacheWithStats(entry, subdir)
	}
	return WriteStats{}, writeJSON(entry, subdir)
}

func writeJSON(entry *Entry, subdir string) error {
	if entry == nil || entry.ProjectRoot == "" {
		return errors.New("startup cache entry requires project root")
	}
	cacheDir := filepath.Join(entry.ProjectRoot, filepath.FromSlash(subdir))
	if err := os.MkdirAll(cacheDir, 0o755); err != nil { // #nosec G301 -- project-local cache directories intentionally retain normal project traversal permissions.
		return err
	}
	path := filepath.Join(cacheDir, stateFile)
	tmp, err := os.CreateTemp(cacheDir, "startup-*.json")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	writeErr := func() error {
		defer os.Remove(tmpPath)
		defer tmp.Close()
		hasher := sha256.New()
		var output io.Writer = tmp
		if subdir == SubdirDAP {
			output = io.MultiWriter(tmp, hasher)
		}
		enc := json.NewEncoder(output)
		enc.SetIndent("", "  ")
		if err := enc.Encode(entry); err != nil {
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		if err := os.Rename(tmpPath, path); err != nil {
			return err
		}
		if subdir == SubdirDAP {
			return writeDAPManifest(entry, cacheDir, hex.EncodeToString(hasher.Sum(nil)))
		}
		return nil
	}()
	if writeErr != nil {
		_ = os.Remove(tmpPath)
		return writeErr
	}
	return nil
}

func Fresh(entry *Entry, projectRoot string, expectedVersion int) bool {
	if entry == nil {
		return false
	}
	return freshManifest(entry.Version, entry.ProjectRoot, entry.PlatformABI, entry.Manifest, projectRoot, expectedVersion)
}

func FreshRuntime(entry *Entry, projectRoot string, expectedVersion int, expectedRuntimeABI string) bool {
	if !Fresh(entry, projectRoot, expectedVersion) {
		return false
	}
	return entry.RuntimeABI != "" && entry.RuntimeABI == expectedRuntimeABI
}

func freshManifest(version int, entryProjectRoot, entryPlatformABI string, manifest Manifest, projectRoot string, expectedVersion int) bool {
	return freshManifestWithSourceDigests(version, entryProjectRoot, entryPlatformABI, manifest, projectRoot, expectedVersion, nil, nil)
}

// freshManifestWithSourceDigests reports whether manifest describes the files
// on disk. digests, the caller's snapshot, only rejects early: an entry whose
// Apex digest differs from the snapshot is not the caller's generation. It
// never stands in for a file's bytes. Every file is read and hashed unless
// one of current vouches for its digest.
func freshManifestWithSourceDigests(version int, entryProjectRoot, entryPlatformABI string, manifest Manifest, projectRoot string, expectedVersion int, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error), current ...currentDigests) bool {
	if version != expectedVersion || entryPlatformABI == "" || entryPlatformABI != currentPlatformABI() {
		return false
	}
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return false
	}
	root = filepath.Clean(root)
	if filepath.Clean(entryProjectRoot) != root {
		return false
	}
	if filepath.Clean(manifest.ProjectRoot) != root {
		return false
	}
	if manifest.SchemaVersion != manifestSchemaVersion || !manifest.Complete || manifest.ProjectDigest == "" {
		return false
	}
	loaded, err := project.Load(root)
	if err != nil {
		return false
	}
	live, err := buildManifestWithSourceDigests(root, loaded, false, digests, readFile)
	if err != nil || !live.Complete {
		return false
	}
	if manifest.SourceAPIVersion != live.SourceAPIVersion ||
		manifest.Namespace != live.Namespace ||
		manifest.ProjectDigest != live.ProjectDigest ||
		!reflect.DeepEqual(manifest.Features, live.Features) ||
		!sameFileMetadataSet(manifest.Files, live.Files) ||
		!sameFileMetadataSet(manifest.ConfigFiles, live.ConfigFiles) ||
		!sameDirectorySet(manifest.PackageRoots, live.PackageRoots) {
		return false
	}
	var vouched currentDigests
	if len(current) != 0 {
		vouched = current[0]
	}
	apexDigests, useSnapshot := completeApexSourceDigests(loaded, digests)
	savedFiles := append(append([]File(nil), manifest.Files...), manifest.ConfigFiles...)
	liveFiles := append(append([]File(nil), live.Files...), live.ConfigFiles...)
	for i, fp := range savedFiles {
		// The saved timestamp may be from another generation of the same
		// bytes; the content decides.
		fp.ModTime = liveFiles[i].ModTime
		absPath := filepath.Clean(filepath.Join(root, filepath.FromSlash(fp.Path)))
		if digest, isApex := apexDigests[absPath]; useSnapshot && isApex && hex.EncodeToString(digest[:]) != fp.SHA256 {
			return false
		}
		if digest, ok := vouched.digest(absPath); ok {
			if len(fp.SHA256) != sha256.Size*2 || hex.EncodeToString(digest[:]) != fp.SHA256 {
				return false
			}
			continue
		}
		if !fileFingerprintMatchesWithSourceDigest(root, fp, true, [sha256.Size]byte{}, false, readFile) {
			return false
		}
	}
	return true
}

func freshManifestWithValidatedInput(version int, entryProjectRoot, entryPlatformABI string, manifest Manifest, projectRoot string, expectedVersion int, input *ValidatedInput) bool {
	if input == nil || input.digest == "" || version != expectedVersion || entryPlatformABI == "" || entryPlatformABI != currentPlatformABI() {
		return false
	}
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return false
	}
	root = filepath.Clean(root)
	if filepath.Clean(entryProjectRoot) != root || input.projectRoot != root {
		return false
	}
	if reflect.DeepEqual(manifest, input.manifest) {
		return input.unprovenMatch(root, manifest)
	}
	// A supplied source-digest snapshot can predate a timestamp change.
	// Validate against live bytes before relaxing cross-generation timestamps.
	return input.MatchesManifest(manifest) &&
		freshManifestWithSourceDigests(version, entryProjectRoot, entryPlatformABI, manifest, root, expectedVersion, nil, nil, input.current)
}

// unprovenMatch reads every file whose digest the proof took from a snapshot
// on trust and compares it with the saved fingerprint. A proof built with a
// current-digest lookup for all its Apex sources has none and reads nothing.
func (input *ValidatedInput) unprovenMatch(root string, saved Manifest) bool {
	if len(input.unproven) == 0 {
		return true
	}
	fingerprints := make(map[string]File, len(saved.Files))
	for _, fp := range saved.Files {
		fingerprints[fp.Path] = fp
	}
	for _, path := range input.unproven {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return false
		}
		fp, ok := fingerprints[filepath.ToSlash(filepath.Clean(rel))]
		if !ok || !fileFingerprintMatches(root, fp, true) {
			return false
		}
	}
	return true
}

// MatchesManifest compares fully validated generations without changing
// their timestamp-sensitive publication digests.
func (input *ValidatedInput) MatchesManifest(saved Manifest) bool {
	if input == nil {
		return false
	}
	current := input.manifest
	if !saved.Complete || !current.Complete || saved.SchemaVersion != manifestSchemaVersion ||
		saved.SchemaVersion != current.SchemaVersion || saved.ProjectRoot != current.ProjectRoot ||
		saved.SourceAPIVersion != current.SourceAPIVersion || saved.Namespace != current.Namespace ||
		saved.ProjectDigest == "" || saved.ProjectDigest != current.ProjectDigest ||
		!reflect.DeepEqual(saved.Features, current.Features) ||
		!sameDirectorySet(saved.PackageRoots, current.PackageRoots) ||
		!sameFileContentSet(saved.Files, current.Files) || !sameFileContentSet(saved.ConfigFiles, current.ConfigFiles) {
		return false
	}
	return true
}

func sameFileContentSet(saved, current []File) bool {
	if !sameFileMetadataSet(saved, current) {
		return false
	}
	for i := range saved {
		if len(current[i].SHA256) != sha256.Size*2 || saved[i].SHA256 != current[i].SHA256 {
			return false
		}
	}
	return true
}

func BuildManifest(projectRoot string, p project.Project, index typesys.Index) Manifest {
	_ = index
	manifest, _ := buildManifestWithSourceDigests(projectRoot, p, true, nil, nil)
	return manifest
}

func buildManifest(projectRoot string, p project.Project, includeHashes bool) (Manifest, error) {
	return buildManifestWithSourceDigests(projectRoot, p, includeHashes, nil, nil)
}

// BuildManifestWithSourceDigests reuses the exact Apex digests from an index
// build only when the snapshot covers every Apex source in the project closure.
// Non-Apex inputs retain the normal disk hashing path.
func BuildManifestWithSourceDigests(projectRoot string, p project.Project, index typesys.Index, digests *typesys.SourceDigestSet) Manifest {
	_ = index
	manifest, _ := buildManifestWithSourceDigests(projectRoot, p, true, digests, nil)
	return manifest
}

func buildManifestWithSourceDigests(projectRoot string, p project.Project, includeHashes bool, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error), lookups ...func(string) ([sha256.Size]byte, bool)) (Manifest, error) {
	return buildManifestWithSourceDigestsAndScope(projectRoot, p, includeHashes, digests, readFile, nil, lookups...)
}

func buildManifestWithSourceDigestsAndScope(projectRoot string, p project.Project, includeHashes bool, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error), eligible func(string) bool, lookups ...func(string) ([sha256.Size]byte, bool)) (Manifest, error) {
	return buildManifestTracked(projectRoot, p, includeHashes, digests, readFile, eligible, nil, lookups...)
}

// buildManifestTracked also appends to unproven the absolute path of every
// Apex source whose digest it took from the snapshot without a current-digest
// lookup returning it.
func buildManifestTracked(projectRoot string, p project.Project, includeHashes bool, digests *typesys.SourceDigestSet, readFile func(string) ([]byte, error), eligible func(string) bool, unproven *[]string, lookups ...func(string) ([sha256.Size]byte, bool)) (Manifest, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return Manifest{}, err
	}
	root = filepath.Clean(root)
	inputs := p.Inputs()
	if readFile != nil {
		// An explicit reader keeps its own byte source.
		inputs = nil
	}
	apexDigests, useSnapshot := completeApexSourceDigests(p, digests)
	vouched := newCurrentDigests(eligible, lookups)
	paths := make([]File, 0, 128)
	for _, manifestProject := range manifestProjects(p) {
		for _, file := range deduplicateStrings(appendProjectFilesFromProject(manifestProject)) {
			abs := absoluteProjectPath(manifestProject.Root, file)
			digest, isApex := apexDigests[filepath.Clean(abs)]
			if includeHashes && useSnapshot && isApex {
				if current, ok := vouched.digest(abs); ok {
					digest = current
				} else if unproven != nil {
					*unproven = append(*unproven, filepath.Clean(abs))
				}
			}
			fp, err := fingerprintInputForScope(inputs, root, abs, includeHashes, digest, useSnapshot && isApex, readFile, eligible, lookups...)
			if err != nil {
				return incompleteManifest(root, p), err
			}
			paths = append(paths, fp)
		}
		for _, source := range manifestProject.ApexFiles {
			sidecar := absoluteProjectPath(manifestProject.Root, source) + "-meta.xml"
			fp, exists, err := fingerprintOptionalInputForScope(inputs, root, sidecar, includeHashes, readFile, eligible, lookups...)
			if err != nil {
				return incompleteManifest(root, p), err
			}
			if exists {
				paths = append(paths, fp)
			}
		}
	}
	runtimeInputs, err := runtimeDiscoveredInputPaths(p)
	if err != nil {
		return incompleteManifest(root, p), err
	}
	for _, input := range runtimeInputs {
		fp, err := fingerprintInputForScope(inputs, root, input, includeHashes, [sha256.Size]byte{}, false, readFile, eligible, lookups...)
		if err != nil {
			return incompleteManifest(root, p), err
		}
		paths = append(paths, fp)
	}
	for _, artifactPath := range dependencyArtifactPaths(p) {
		fp, err := fingerprintInputForScope(inputs, root, artifactPath, includeHashes, [sha256.Size]byte{}, false, readFile, eligible, lookups...)
		if err != nil {
			return incompleteManifest(root, p), err
		}
		paths = append(paths, fp)
	}
	configPaths := make([]File, 0, 16)
	for _, manifestProject := range manifestProjects(p) {
		candidates, err := collectConfigPaths(manifestProject)
		if err != nil {
			return incompleteManifest(root, p), err
		}
		for _, configPath := range candidates {
			fp, exists, err := fingerprintOptionalInputForScope(inputs, root, configPath, includeHashes, readFile, eligible, lookups...)
			if err != nil {
				return incompleteManifest(root, p), err
			}
			if exists {
				configPaths = append(configPaths, fp)
			}
		}
	}
	packageRoots := make([]Directory, 0, len(p.PackageDirectories))
	for _, manifestProject := range manifestProjects(p) {
		for _, pkgRoot := range packageRootsForProject(manifestProject) {
			fp, ok, err := statOptionalInputDirectory(inputs, root, pkgRoot)
			if err != nil {
				return incompleteManifest(root, p), err
			}
			if ok {
				packageRoots = append(packageRoots, fp)
			}
		}
	}
	// Setup stages deploy before tests run; only the consumer project loads them.
	for _, setupRoot := range p.SetupMetadataRoots() {
		fp, ok, err := statOptionalInputDirectory(inputs, root, setupRoot)
		if err != nil {
			return incompleteManifest(root, p), err
		}
		if ok {
			packageRoots = append(packageRoots, fp)
		}
	}
	paths = deduplicateFileFingerprints(paths)
	configPaths = deduplicateFileFingerprints(configPaths)
	sort.Slice(packageRoots, func(i, j int) bool { return packageRoots[i].Path < packageRoots[j].Path })
	// Dependency views deploy into the same org, so their evidence is part of
	// the cached shape and its edits invalidate the entry.
	features := append([]string(nil), project.StandardFieldPolicyFeatures(project.Project{Root: root})...)
	if p.Root != "" {
		features = append([]string(nil), project.RuntimeOrgShapeFeatures(p)...)
	}
	sort.Strings(features)
	digest, err := semanticProjectDigest(root, p, features)
	if err != nil {
		return incompleteManifest(root, p), err
	}
	return Manifest{
		SchemaVersion:    manifestSchemaVersion,
		ProjectRoot:      root,
		SourceAPIVersion: p.SourceAPIVersion,
		Namespace:        p.Namespace,
		ProjectDigest:    digest,
		Features:         features,
		Complete:         true,
		Files:            paths,
		ConfigFiles:      configPaths,
		PackageRoots:     deduplicateDirectoryFingerprints(packageRoots),
	}, nil
}

func absoluteProjectPath(root, path string) string {
	abs := filepath.Clean(path)
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, abs)
	}
	return abs
}

func completeApexSourceDigests(p project.Project, digests *typesys.SourceDigestSet) (map[string][sha256.Size]byte, bool) {
	if digests == nil {
		return nil, false
	}
	out := make(map[string][sha256.Size]byte)
	for _, manifestProject := range manifestProjects(p) {
		for _, source := range deduplicateStrings(manifestProject.ApexFiles) {
			abs := absoluteProjectPath(manifestProject.Root, source)
			digest, ok := digests.Digest(source)
			if !ok {
				digest, ok = digests.Digest(abs)
			}
			if !ok {
				return nil, false
			}
			out[filepath.Clean(abs)] = digest
		}
	}
	return out, true
}

func runtimeDiscoveredInputPaths(p project.Project) ([]string, error) {
	if strings.TrimSpace(p.Root) == "" {
		return nil, nil
	}
	notificationTypes, err := notificationTypeInputPaths(p.Root)
	if err != nil {
		return nil, err
	}
	projectData, err := projectDataInputPaths(p.Root)
	if err != nil {
		return nil, err
	}
	paths := append(notificationTypes, projectData...)
	for _, dependency := range p.ManagedPackageDependencies {
		if dependency.Project == nil || dependency.Status != "loaded" {
			continue
		}
		dependencyData, err := projectDataInputPaths(dependency.Project.Root)
		if err != nil {
			return nil, err
		}
		paths = append(paths, dependencyData...)
	}
	return deduplicateStrings(paths), nil
}

func notificationTypeInputPaths(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		lower := strings.ToLower(filepath.ToSlash(path))
		if strings.HasSuffix(lower, ".notiftype-meta.xml") || strings.HasSuffix(lower, ".notiftype") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return paths, nil
}

func projectDataInputPaths(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && entry.IsDir() {
			if strings.HasPrefix(entry.Name(), ".") || skipProjectDataInputDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
			return nil
		}
		if strings.Contains(filepath.ToSlash(path), "/data/") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return paths, nil
}

func skipProjectDataInputDir(name string) bool {
	switch strings.ToLower(name) {
	case "node_modules", "vendor", "dist", "bin", "coverage", "__tests__", "__mocks__":
		return true
	default:
		return false
	}
}

func NewEntry(projectRoot string, p project.Project, index typesys.Index, org storage.OrgState, runtime CompiledRuntime) Entry {
	return NewEntryWithSourceDigests(projectRoot, p, index, nil, org, runtime)
}

// NewEntryWithSourceDigests creates an entry whose manifest reuses a complete
// Apex digest snapshot while retaining disk hashing for every non-Apex input.
func NewEntryWithSourceDigests(projectRoot string, p project.Project, index typesys.Index, digests *typesys.SourceDigestSet, org storage.OrgState, runtime CompiledRuntime) Entry {
	root, _ := filepath.Abs(projectRoot)
	root = filepath.Clean(root)
	return Entry{
		Version:     Version,
		ProjectRoot: root,
		BuiltAt:     time.Now().Format(time.RFC3339Nano),
		PlatformABI: currentPlatformABI(),
		Manifest:    BuildManifestWithSourceDigests(root, p, index, digests),
		Org:         org,
		Runtime:     runtime,
	}
}

// NewEntryWithValidatedInput creates a cache entry bound to an already
// validated input generation without reloading or rehashing project inputs.
func NewEntryWithValidatedInput(input *ValidatedInput, org storage.OrgState, runtime CompiledRuntime) (Entry, error) {
	if input == nil || input.projectRoot == "" || input.digest == "" || !input.manifest.Complete {
		return Entry{}, errors.New("startup cache entry requires a complete validated input")
	}
	return Entry{
		Version:     Version,
		ProjectRoot: input.projectRoot,
		BuiltAt:     time.Now().Format(time.RFC3339Nano),
		PlatformABI: currentPlatformABI(),
		Manifest:    cloneManifest(input.manifest),
		Org:         org,
		Runtime:     runtime,
	}, nil
}

func fileFingerprintMatches(projectRoot string, expected File, required bool) bool {
	return fileFingerprintMatchesWithSourceDigest(projectRoot, expected, required, [sha256.Size]byte{}, false, nil)
}

func fileFingerprintMatchesWithSourceDigest(projectRoot string, expected File, required bool, digest [sha256.Size]byte, useDigest bool, readFile func(string) ([]byte, error)) bool {
	absPath := filepath.Clean(filepath.Join(projectRoot, filepath.FromSlash(expected.Path)))
	if useDigest {
		info, err := os.Stat(absPath)
		if err != nil {
			return !required && errors.Is(err, os.ErrNotExist)
		}
		if !fingerprintMetadataMatches(info, expected) {
			return false
		}
	} else {
		var err error
		_, digest, err = hashStartupInput(absPath, readFile, &expected)
		if err != nil {
			return !required && errors.Is(err, os.ErrNotExist)
		}
	}
	return len(expected.SHA256) == sha256.Size*2 && hex.EncodeToString(digest[:]) == expected.SHA256
}

func fingerprintMetadataMatches(info os.FileInfo, expected File) bool {
	return !info.IsDir() && info.Size() == expected.Size && info.ModTime().UnixNano() == expected.ModTime
}

func statFile(projectRoot, absPath string) (File, bool) {
	fp, err := fingerprintFile(projectRoot, absPath, true)
	if err != nil {
		return File{}, false
	}
	return fp, true
}

func fingerprintFile(projectRoot, path string, includeHash bool) (File, error) {
	return fingerprintFileWithSourceDigest(projectRoot, path, includeHash, [sha256.Size]byte{}, false, nil)
}

func fingerprintFileWithSourceDigest(projectRoot, path string, includeHash bool, digest [sha256.Size]byte, useDigest bool, readFile func(string) ([]byte, error)) (File, error) {
	var info os.FileInfo
	var err error
	if includeHash && !useDigest {
		info, digest, err = hashStartupInput(path, readFile, nil)
	} else {
		info, err = os.Stat(path)
	}
	if err != nil {
		return File{}, err
	}
	fp, err := fileFingerprintFromInfo(projectRoot, path, info)
	if err != nil {
		return File{}, err
	}
	if includeHash {
		fp.SHA256 = hex.EncodeToString(digest[:])
	}
	return fp, nil
}

var errStartupInputChanged = errors.New("startup cache input changed while hashing")

// hashStartupInput retries a read once if the opened file no longer matches
// the path. A disappearing input on retry is drift, even for an optional file.
func hashStartupInput(path string, readFile func(string) ([]byte, error), expected *File) (os.FileInfo, [sha256.Size]byte, error) {
	info, digest, err := hashStartupInputOnce(path, readFile, expected)
	if !errors.Is(err, errStartupInputChanged) {
		return info, digest, err
	}
	info, digest, err = hashStartupInputOnce(path, readFile, expected)
	if errors.Is(err, os.ErrNotExist) {
		err = errStartupInputChanged
	}
	return info, digest, err
}

func hashStartupInputOnce(path string, readFile func(string) ([]byte, error), expected *File) (os.FileInfo, [sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	file, err := os.Open(path) // #nosec G304 -- path is a discovered project input.
	if err != nil {
		return nil, digest, err
	}
	defer file.Close()

	info, before, beforeOK := filestamp.FstatWithInfo(file)
	if info == nil {
		return nil, digest, errStartupInputChanged
	}
	if info.IsDir() {
		return nil, digest, errors.New("startup cache input is a directory")
	}
	if expected != nil && !fingerprintMetadataMatches(info, *expected) {
		return nil, digest, errors.New("startup cache input metadata does not match")
	}
	if readFile == nil {
		observeInputRead(path)
		hasher := sha256.New()
		if _, err := io.Copy(hasher, file); err != nil {
			return nil, digest, err
		}
		hasher.Sum(digest[:0])
	} else {
		data, err := readFile(path)
		if err != nil {
			return nil, digest, err
		}
		digest = sha256.Sum256(data)
	}

	// A descriptor is still readable after an atomic save replaces its path.
	// Compare against the live path to bind both identity and content stamp.
	live, after, afterOK := filestamp.StatWithInfo(path)
	if live == nil || !os.SameFile(info, live) || info.Size() != live.Size() ||
		!info.ModTime().Equal(live.ModTime()) || (beforeOK && (!afterOK || before != after)) {
		return nil, digest, errStartupInputChanged
	}
	return info, digest, nil
}

func fileFingerprintFromInfo(projectRoot, path string, info os.FileInfo) (File, error) {
	if info.IsDir() {
		return File{}, errors.New("startup cache input is a directory")
	}
	rel, err := filepath.Rel(projectRoot, path)
	if err != nil {
		return File{}, err
	}
	return File{
		Path:    filepath.ToSlash(filepath.Clean(rel)),
		Size:    info.Size(),
		ModTime: info.ModTime().UnixNano(),
	}, nil
}

func currentPlatformABI() string {
	return runtime.GOOS + "/" + runtime.GOARCH
}

func incompleteManifest(root string, p project.Project) Manifest {
	return Manifest{
		SchemaVersion:    manifestSchemaVersion,
		ProjectRoot:      root,
		SourceAPIVersion: p.SourceAPIVersion,
		Namespace:        p.Namespace,
	}
}

func fingerprintOptionalFile(projectRoot, path string, includeHash bool) (File, bool, error) {
	return fingerprintOptionalFileWithReader(projectRoot, path, includeHash, nil)
}

func fingerprintOptionalFileWithReader(projectRoot, path string, includeHash bool, readFile func(string) ([]byte, error)) (File, bool, error) {
	fp, err := fingerprintFileWithSourceDigest(projectRoot, path, includeHash, [sha256.Size]byte{}, false, readFile)
	if errors.Is(err, os.ErrNotExist) {
		return File{}, false, nil
	}
	if err != nil {
		return File{}, false, err
	}
	return fp, true, nil
}

func statOptionalDirectory(projectRoot, path string) (Directory, bool, error) {
	return statOptionalInputDirectory(nil, projectRoot, path)
}

func statOptionalInputDirectory(inputs *inputview.View, projectRoot, path string) (Directory, bool, error) {
	info, err := inputs.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Directory{}, false, nil
	}
	if err != nil {
		return Directory{}, false, err
	}
	if !info.IsDir() {
		return Directory{}, false, errors.New("startup cache package root is not a directory")
	}
	rel, err := filepath.Rel(projectRoot, path)
	if err != nil {
		return Directory{}, false, err
	}
	return Directory{
		Path:    filepath.ToSlash(filepath.Clean(rel)),
		ModTime: info.ModTime().UnixNano(),
	}, true, nil
}

func sameFileMetadataSet(expected, current []File) bool {
	if len(expected) != len(current) {
		return false
	}
	for i := range expected {
		if expected[i].Path == "" ||
			expected[i].Path != current[i].Path ||
			expected[i].Size != current[i].Size ||
			len(expected[i].SHA256) != sha256.Size*2 {
			return false
		}
		if i > 0 && expected[i-1].Path >= expected[i].Path {
			return false
		}
	}
	return true
}

func sameDirectorySet(expected, current []Directory) bool {
	if len(expected) != len(current) {
		return false
	}
	for i := range expected {
		if expected[i].Path == "" || expected[i].Path != current[i].Path {
			return false
		}
		if i > 0 && expected[i-1].Path >= expected[i].Path {
			return false
		}
	}
	return true
}

func deduplicateFileFingerprints(values []File) []File {
	if len(values) == 0 {
		return nil
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Path < values[j].Path })
	out := values[:0]
	for _, value := range values {
		if value.Path == "" || (len(out) > 0 && out[len(out)-1].Path == value.Path) {
			continue
		}
		out = append(out, value)
	}
	return out
}

type semanticProject struct {
	StandardDuplicateRules    bool                       `json:"standardDuplicateRules,omitempty"`
	CustomLabelValueSemantics string                     `json:"customLabelValueSemantics,omitempty"`
	Root                      string                     `json:"root"`
	Namespace                 string                     `json:"namespace,omitempty"`
	SourceAPIVersion          string                     `json:"sourceApiVersion,omitempty"`
	PackageDirectories        []project.PackageDirectory `json:"packageDirectories"`
	ExtraMetadataDirs         []string                   `json:"extraMetadataDirs,omitempty"`
	NamespaceRemaps           []string                   `json:"namespaceRemaps,omitempty"`
	NamespaceRemapFingerprint string                     `json:"namespaceRemapFingerprint,omitempty"`
	Dependencies              []semanticDependency       `json:"dependencies,omitempty"`
	PackageShims              []semanticPackageShim      `json:"packageShims,omitempty"`
}

type semanticDependency struct {
	Namespace    string           `json:"namespace"`
	SourceRoot   string           `json:"sourceRoot,omitempty"`
	ArtifactPath string           `json:"artifactPath,omitempty"`
	Version      string           `json:"version,omitempty"`
	Status       string           `json:"status"`
	Project      *semanticProject `json:"project,omitempty"`
}

type semanticPackageShim struct {
	Namespace  string           `json:"namespace"`
	SourceRoot string           `json:"sourceRoot"`
	Status     string           `json:"status"`
	Project    *semanticProject `json:"project,omitempty"`
}

type semanticManifest struct {
	Project  semanticProject `json:"project"`
	Features []string        `json:"features,omitempty"`
}

func semanticProjectDigest(root string, p project.Project, features []string) (string, error) {
	semantic := semanticManifest{
		Project:  projectSemantics(root, p, make(map[string]bool)),
		Features: append([]string(nil), features...),
	}
	data, err := json.Marshal(semantic)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func projectSemantics(root string, p project.Project, seen map[string]bool) semanticProject {
	projectRoot := filepath.Clean(p.Root)
	out := semanticProject{
		StandardDuplicateRules:    p.StandardDuplicateRules,
		Root:                      semanticPath(root, projectRoot),
		Namespace:                 p.Namespace,
		SourceAPIVersion:          p.SourceAPIVersion,
		PackageDirectories:        canonicalPackageDirectories(p.PackageDirectories),
		NamespaceRemapFingerprint: namespaceremap.Fingerprint(p.NamespaceRemaps),
	}
	if len(p.LabelFiles) != 0 {
		// Older cached orgs lost next-line and nonbreaking spaces from custom labels.
		out.CustomLabelValueSemantics = "edge-whitespace-v1"
	}
	for _, dir := range p.ExtraMetadataDirs {
		out.ExtraMetadataDirs = append(out.ExtraMetadataDirs, semanticPath(root, dir))
	}
	out.ExtraMetadataDirs = deduplicateStrings(out.ExtraMetadataDirs)
	for _, remap := range p.NamespaceRemaps {
		out.NamespaceRemaps = append(out.NamespaceRemaps, remap.From+":"+remap.To)
	}
	sort.Strings(out.NamespaceRemaps)
	if seen[projectRoot] {
		return out
	}
	seen[projectRoot] = true
	defer delete(seen, projectRoot)
	for _, dep := range p.ManagedPackageDependencies {
		semantic := semanticDependency{
			Namespace:    dep.Namespace,
			SourceRoot:   semanticPath(root, dep.SourceRoot),
			ArtifactPath: semanticPath(root, dep.ArtifactPath),
			Version:      dep.Version,
			Status:       dep.Status,
		}
		if dep.Project != nil {
			child := projectSemantics(root, *dep.Project, seen)
			semantic.Project = &child
		}
		out.Dependencies = append(out.Dependencies, semantic)
	}
	sort.Slice(out.Dependencies, func(i, j int) bool {
		left, right := out.Dependencies[i], out.Dependencies[j]
		return strings.Join([]string{left.Namespace, left.SourceRoot, left.ArtifactPath, left.Version, left.Status}, "\x00") <
			strings.Join([]string{right.Namespace, right.SourceRoot, right.ArtifactPath, right.Version, right.Status}, "\x00")
	})
	for _, shim := range p.PackageShims {
		semantic := semanticPackageShim{
			Namespace:  shim.Namespace,
			SourceRoot: semanticPath(root, shim.SourceRoot),
			Status:     shim.Status,
		}
		if shim.Project != nil {
			child := projectSemantics(root, *shim.Project, seen)
			semantic.Project = &child
		}
		out.PackageShims = append(out.PackageShims, semantic)
	}
	sort.Slice(out.PackageShims, func(i, j int) bool {
		left, right := out.PackageShims[i], out.PackageShims[j]
		return strings.Join([]string{left.Namespace, left.SourceRoot, left.Status}, "\x00") <
			strings.Join([]string{right.Namespace, right.SourceRoot, right.Status}, "\x00")
	})
	return out
}

func canonicalPackageDirectories(values []project.PackageDirectory) []project.PackageDirectory {
	out := make([]project.PackageDirectory, len(values))
	for i, value := range values {
		out[i] = value
		out[i].Path = filepath.ToSlash(filepath.Clean(value.Path))
		out[i].Dependencies = append([]project.PackageDependency(nil), value.Dependencies...)
		sort.Slice(out[i].Dependencies, func(left, right int) bool {
			leftDep, rightDep := out[i].Dependencies[left], out[i].Dependencies[right]
			return leftDep.Package+"\x00"+leftDep.VersionNumber < rightDep.Package+"\x00"+rightDep.VersionNumber
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		if out[i].Package != out[j].Package {
			return out[i].Package < out[j].Package
		}
		if out[i].Default != out[j].Default {
			return !out[i].Default
		}
		return packageDependencyKey(out[i].Dependencies) < packageDependencyKey(out[j].Dependencies)
	})
	return out
}

func packageDependencyKey(values []project.PackageDependency) string {
	parts := make([]string, 0, len(values)*2)
	for _, value := range values {
		parts = append(parts, value.Package, value.VersionNumber)
	}
	return strings.Join(parts, "\x00")
}

func semanticPath(root, path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	clean := filepath.Clean(path)
	if !filepath.IsAbs(clean) {
		return filepath.ToSlash(clean)
	}
	rel, err := filepath.Rel(root, clean)
	if err != nil {
		return filepath.ToSlash(clean)
	}
	return filepath.ToSlash(filepath.Clean(rel))
}

func appendProjectFilesFromProject(p project.Project) []string {
	out := make([]string, 0, 128)
	pValue := reflect.ValueOf(p)
	for i := 0; i < pValue.NumField(); i++ {
		name := pValue.Type().Field(i).Name
		if !strings.HasSuffix(name, "Files") && !strings.HasSuffix(name, "Metas") {
			continue
		}
		field := pValue.Field(i)
		if field.Kind() != reflect.Slice || field.Type().Elem().Kind() != reflect.String {
			continue
		}
		for _, value := range field.Interface().([]string) {
			if value != "" {
				out = append(out, filepath.Clean(value))
			}
		}
	}
	return out
}

func manifestProjects(p project.Project) []project.Project {
	viewKey := func(p project.Project) string {
		return filepath.Clean(p.Root) + "\x00" + strings.Join(packageRootsForProject(p), "\x00")
	}
	out := []project.Project{p}
	seen := map[string]bool{viewKey(p): true}
	var appendProjects func(project.Project)
	appendProjects = func(parent project.Project) {
		for _, dep := range parent.ManagedPackageDependencies {
			if dep.Project == nil || dep.Project.Root == "" {
				continue
			}
			key := viewKey(*dep.Project)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, *dep.Project)
			appendProjects(*dep.Project)
		}
		for _, shim := range parent.PackageShims {
			if shim.Project == nil || shim.Project.Root == "" {
				continue
			}
			key := viewKey(*shim.Project)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, *shim.Project)
			appendProjects(*shim.Project)
		}
	}
	appendProjects(p)
	return out
}

func dependencyArtifactPaths(p project.Project) []string {
	var out []string
	var appendDeps func(project.Project)
	appendDeps = func(parent project.Project) {
		for _, dep := range parent.ManagedPackageDependencies {
			if dep.ArtifactPath != "" {
				out = append(out, filepath.Clean(dep.ArtifactPath))
			}
			if dep.Project != nil {
				appendDeps(*dep.Project)
			}
		}
	}
	appendDeps(p)
	return deduplicateStrings(out)
}

func collectConfigPaths(p project.Project) ([]string, error) {
	root := p.Root
	paths := []string{
		filepath.Join(root, "sfdx-project.json"),
		filepath.Join(root, "glade.yml"),
		filepath.Join(root, "config", "project-scratch-def.json"),
		filepath.Join(root, "config", "hc-project-scratch-def.json"),
		filepath.Join(root, "cumulusci.yml"),
		filepath.Join(root, "cumulusci.template.yml"),
		filepath.Join(root, project.ForceIgnoreFileName),
	}
	paths = append(paths, p.ForceIgnoreConfigs...)
	for dir := range p.SourceNamespaceRoots {
		paths = append(paths, filepath.Join(dir, "sfdx-project.json"))
	}
	for dir := filepath.Clean(root); ; dir = filepath.Dir(dir) {
		nearest := filepath.Join(dir, "glade.yml")
		if _, err := p.Stat(nearest); err == nil {
			paths = append(paths, nearest)
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	for _, name := range []string{"cumulusci.yml", "cumulusci.template.yml"} {
		configPath := filepath.Join(root, name)
		data, err := p.ReadFile(configPath) // #nosec G304 -- configPath is constructed from the loaded project root and a fixed filename.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "config_file:") {
				continue
			}
			path := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "config_file:")), `"'`)
			if path == "" || filepath.IsAbs(path) || !strings.HasSuffix(strings.ToLower(path), ".json") {
				continue
			}
			full := filepath.Clean(filepath.Join(root, filepath.FromSlash(path)))
			if full == filepath.Clean(root) || !strings.HasPrefix(full, filepath.Clean(root)+string(os.PathSeparator)) || !project.PathInsideRootWithInputs(p.Inputs(), root, full) {
				continue
			}
			paths = append(paths, full)
		}
	}
	return deduplicateStrings(paths), nil
}

func packageRootsForProject(p project.Project) []string {
	roots := append([]string(nil), p.ExtraMetadataDirs...)
	for _, dir := range p.PackageDirectories {
		if dir.Path == "" {
			continue
		}
		roots = append(roots, filepath.Clean(filepath.Join(p.Root, filepath.FromSlash(dir.Path))))
	}
	return deduplicateStrings(roots)
}

func deduplicateStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		value = filepath.Clean(filepath.ToSlash(value))
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func deduplicateDirectoryFingerprints(values []Directory) []Directory {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]Directory, 0, len(values))
	for _, value := range values {
		if value.Path == "" {
			continue
		}
		key := filepath.Clean(filepath.ToSlash(value.Path))
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, Directory{Path: key, ModTime: value.ModTime})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}
