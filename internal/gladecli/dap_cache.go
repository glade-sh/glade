package gladecli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/frontendcache"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const dapCacheVersion = startupcache.DAPCacheVersion

// dapLoadAttempts bounds the cold builds one startup makes while project
// inputs keep changing.
const dapLoadAttempts = 3

// dapRetryBackoff is the wait before attempts 2 and 3. Tests set it to zero.
var dapRetryBackoff = []time.Duration{100 * time.Millisecond, 400 * time.Millisecond}

// normalizedDAPRoot is the absolute, cleaned, symlink-resolved project root.
// Load slots and publish locks are keyed on it so two spellings of one project
// share them.
func normalizedDAPRoot(projectRoot string) (string, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return "", err
	}
	root = filepath.Clean(root)
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	return root, nil
}

var dapPublishLocks sync.Map // normalized root -> *sync.Mutex

func dapPublishLock(root string) *sync.Mutex {
	lock, _ := dapPublishLocks.LoadOrStore(root, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

func loadDAPStartupState(projectRoot string) (storage.OrgState, apextest.CompiledProjectRuntime, string, error) {
	org, runtime, apiVersion, _, err := loadDAPStartupStateWithIndex(context.Background(), projectRoot)
	return org, runtime, apiVersion, err
}

// dapLoadSeams are test hooks inside one cold build. Each receives the
// 1-based attempt number.
type dapLoadSeams struct {
	beforeLoad           func(attempt int)
	beforeFrontend       func(attempt int)
	afterFrontend        func(attempt int)
	afterIndex           func(attempt int)
	beforeRecheck        func(attempt int)
	beforeCompileRuntime func(attempt int)
	beforeBuildFrontend  func(attempt int)
}

func loadDAPStartupStateWithSeams(root string, seams dapLoadSeams) (storage.OrgState, apextest.CompiledProjectRuntime, string, error) {
	org, runtime, api, _, err := loadDAPStartupStateWithIndexAndSeams(context.Background(), root, seams, nil)
	return org, runtime, api, err
}

// loadDAPStartupStateWithIndex also returns the project index when this call
// had to build it (a startup cache miss). On a cache hit the index is nil.
func loadDAPStartupStateWithIndex(ctx context.Context, projectRoot string) (storage.OrgState, apextest.CompiledProjectRuntime, string, *typesys.Index, error) {
	org, runtime, api, state, err := loadDAPStartupStateWithIndexAndSeams(ctx, projectRoot, dapLoadSeams{}, nil)
	return org, runtime, api, state.typeIndex(), err
}

// DAPInputsChangingError reports that project inputs kept changing through
// every cold build attempt. It unwraps to the last change seen.
type DAPInputsChangingError struct {
	Root     string
	Attempts int
	Last     error
}

func (e *DAPInputsChangingError) Error() string {
	path, what := "", "file content"
	var changed *inputview.ChangedError
	var mismatch *apextest.SourceSnapshotMismatchError
	switch {
	case errors.As(e.Last, &changed):
		path, what = changed.Path, changed.What
	case errors.As(e.Last, &mismatch):
		path = mismatch.File
	}
	if rel, err := filepath.Rel(e.Root, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		path = filepath.ToSlash(rel)
	}
	return fmt.Sprintf("project files changed while the debugger was starting: %s (%s).\nGlade retried %d times and the project was still changing. Wait for the save, checkout or sync to finish, then start debugging again.", path, what, e.Attempts)
}

func (e *DAPInputsChangingError) Unwrap() error { return e.Last }

func loadDAPStartupStateWithIndexAndSeams(ctx context.Context, projectRoot string, seams dapLoadSeams, launch *dap.LaunchRequest) (storage.OrgState, apextest.CompiledProjectRuntime, string, *dapProjectIndex, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return storage.OrgState{}, apextest.CompiledProjectRuntime{}, "", nil, err
	}
	root = filepath.Clean(root)
	cache, err := readVerifiedDAPCache(root)
	if err != nil && launch == nil {
		return storage.OrgState{}, apextest.CompiledProjectRuntime{}, "", nil, err
	}
	if cache != nil && launch == nil {
		return cache.Org, compiledRuntimeFromCache(cache.Runtime, cache.Manifest), cache.Manifest.SourceAPIVersion, nil, nil
	}
	var last error
	for attempt := 1; attempt <= dapLoadAttempts; attempt++ {
		if attempt > 1 {
			if err := dapRetryWait(ctx, attempt); err != nil {
				return storage.OrgState{}, apextest.CompiledProjectRuntime{}, "", nil, err
			}
		}
		built, changed, err := buildDAPStateOnce(ctx, root, seams, attempt, cache, launch)
		if changed != nil {
			last = changed
			continue
		}
		if err != nil {
			return storage.OrgState{}, apextest.CompiledProjectRuntime{}, "", nil, err
		}
		if built.entry == nil {
			return built.org, built.runtime, built.apiVersion, &built.index, nil
		}
		lockRoot, _ := normalizedDAPRoot(root)
		publish := dapPublishLock(lockRoot)
		publish.Lock()
		if err := ctx.Err(); err != nil {
			publish.Unlock()
			return storage.OrgState{}, apextest.CompiledProjectRuntime{}, "", nil, err
		}
		// Publication is best effort; the verified state is served either way.
		// The debugger runtime cache carries code only. Slack needs its project catalog.
		if built.index.SlackCatalog() == nil {
			_ = startupcache.Write(built.entry, startupcache.SubdirDAP)
		}
		publish.Unlock()
		return built.org, built.runtime, built.apiVersion, &built.index, nil
	}
	return storage.OrgState{}, apextest.CompiledProjectRuntime{}, "", nil, &DAPInputsChangingError{Root: root, Attempts: dapLoadAttempts, Last: last}
}

func dapManifestHasSlackSources(manifest startupcache.Manifest) bool {
	for _, file := range manifest.Files {
		path := strings.ToLower(filepath.ToSlash(file.Path))
		folder := filepath.Base(filepath.Dir(path))
		if (folder == "slackapps" && strings.HasSuffix(path, ".slackapp")) ||
			(folder == "viewdefinitions" && strings.HasSuffix(path, ".view")) {
			return true
		}
	}
	return false
}

func readVerifiedDAPCache(root string) (*startupcache.Entry, error) {
	header, digest, err := startupcache.ReadDAPManifest(root)
	if err != nil || header == nil || dapManifestHasSlackSources(header.Manifest) || !startupcache.Fresh(header, root, dapCacheVersion) || !dapObservationsHold(root, header) {
		return nil, err
	}
	cache, err := startupcache.ReadDAPVerified(root, digest)
	if err != nil || !startupcache.Fresh(cache, root, dapCacheVersion) || !dapObservationsHold(root, cache) {
		return nil, err
	}
	// Only a nested project can supply aliases missing from the gob snapshot.
	for _, file := range cache.Manifest.ConfigFiles {
		if filepath.Base(file.Path) != "sfdx-project.json" || file.Path == "sfdx-project.json" || filepath.Dir(file.Path) == root {
			continue
		}
		p, err := project.Load(root)
		if err != nil {
			return nil, err
		}
		cache.Org.SetSourceNamespaces(p.SourceNamespaces)
		break
	}
	return cache, nil
}

func dapRetryWait(ctx context.Context, attempt int) error {
	var wait time.Duration
	if i := attempt - 2; i >= 0 && i < len(dapRetryBackoff) {
		wait = dapRetryBackoff[i]
	}
	if wait <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// dapProjectIndex retains the checked launch index and selected test method.
type dapProjectIndex struct {
	typesys.Index
	testErr          error
	eventSubscribers []string
	// requestedAPIVersion is the number the project names, which may be older
	// than the floor the index runs at.
	requestedAPIVersion string
}

func (p *dapProjectIndex) typeIndex() *typesys.Index {
	if p == nil {
		return nil
	}
	return &p.Index
}

type dapBuiltState struct {
	org        storage.OrgState
	runtime    apextest.CompiledProjectRuntime
	apiVersion string
	index      dapProjectIndex
	entry      *startupcache.Entry
}

// buildDAPStateOnce makes one cold build from one input view. changed is set
// when the inputs moved during the attempt; the caller then discards the
// attempt, loader error included, and retries.
func buildDAPStateOnce(ctx context.Context, root string, seams dapLoadSeams, attempt int, cache *startupcache.Entry, launch *dap.LaunchRequest) (dapBuiltState, error, error) {
	v := inputview.New()
	defer v.Close()
	if seams.beforeLoad != nil {
		seams.beforeLoad(attempt)
	}
	built, err := buildDAPStateFromView(ctx, root, v, seams, attempt, cache, launch)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return dapBuiltState{}, nil, ctxErr
	}
	if seams.beforeRecheck != nil {
		seams.beforeRecheck(attempt)
	}
	changed := v.Err()
	if changed == nil {
		changed = v.Recheck()
	}
	var mismatch *apextest.SourceSnapshotMismatchError
	if changed == nil && errors.As(err, &mismatch) {
		changed = err
	}
	if changed != nil {
		return dapBuiltState{}, changed, nil
	}
	if err != nil {
		return dapBuiltState{}, nil, err
	}
	if built.entry != nil {
		built.entry.Inputs = v.Observations()
	}
	if changed := v.Err(); changed != nil {
		return dapBuiltState{}, changed, nil
	}
	return built, nil, nil
}

func buildDAPStateFromView(ctx context.Context, root string, v *inputview.View, seams dapLoadSeams, attempt int, cache *startupcache.Entry, launch *dap.LaunchRequest) (dapBuiltState, error) {
	p, err := project.LoadWithInputs(root, v)
	if err != nil {
		return dapBuiltState{}, err
	}
	var index typesys.Index
	var artifacts typesys.BuildArtifacts
	s, schemaErr := schema.LoadProject(p)
	if seams.beforeFrontend != nil {
		seams.beforeFrontend(attempt)
	}
	if schemaErr == nil && apextest.ResolveDiskRuntimeCachePolicy(apextest.Options{}).Enabled {
		result := frontendcache.LoadOrBuild(p, s, func() (typesys.Index, typesys.BuildArtifacts) {
			if seams.beforeBuildFrontend != nil {
				seams.beforeBuildFrontend(attempt)
			}
			return typesys.BuildWithArtifacts(p, s)
		})
		index, artifacts = result.Index, result.Artifacts
	} else {
		index, artifacts = buildProjectIndexWithArtifacts(p)
	}
	if seams.afterFrontend != nil {
		seams.afterFrontend(attempt)
	}
	index = index.WithBuildSources(artifacts)
	fullIndex := index
	checked := dapProjectIndex{
		Index:               sema.HistoricalPaymentLaunchIndex(index, &artifacts),
		eventSubscribers:    p.Test.EventSubscribers,
		requestedAPIVersion: p.RequestedSourceVersion(),
	}
	if launch != nil && strings.TrimSpace(launch.ClassName) != "" && strings.TrimSpace(launch.MethodName) != "" {
		filtered, err := apextest.CompileSavedTestForRequest(ctx, checked.Index, p, launch.ClassName, launch.MethodName)
		checked.testErr = err
		if err == nil {
			index = filtered
			checked.Index = filtered
		}
	}
	state := dapBuiltState{apiVersion: p.SourceAPIVersion, index: checked}
	// The manifest comes from the same project and view, not a second load.
	proof, err := startupcache.ValidateLoadedInput(root, p, artifacts.SourceDigests)
	if err != nil {
		return dapBuiltState{}, err
	}
	warm := cache != nil && schemaErr == nil && proof.MatchesManifest(cache.Manifest) &&
		dapWarmIndexMatches(root, cache, v, fullIndex) && dapObservationsHold(root, cache)
	if !index.Subset && warm {
		state.org = cache.Org
		state.runtime = compiledRuntimeFromCache(cache.Runtime, cache.Manifest).WithExpressionTypes(index)
		return state, nil
	}
	org, err := orgStateFromIndex(root, p, index)
	if err != nil {
		return dapBuiltState{}, err
	}
	if err := ctx.Err(); err != nil {
		return dapBuiltState{}, err
	}
	if seams.afterIndex != nil {
		seams.afterIndex(attempt)
	}
	if err := v.CheckDirectories(); err != nil {
		return dapBuiltState{}, err
	}
	if seams.beforeCompileRuntime != nil {
		seams.beforeCompileRuntime(attempt)
	}
	runtime, err := apextest.CompileProjectRuntimeForProject(index, p, artifacts)
	if err != nil {
		return dapBuiltState{}, err
	}
	state.org, state.runtime = org, runtime
	// A scoped test still starts against its filtered runtime. On a cold
	// launch, publish the complete project runtime for later launches when
	// it can be built from this same captured generation.
	if index.Subset {
		if warm || fullIndex.SlackCatalog() != nil {
			return state, nil
		}
		org, err = orgStateFromIndex(root, p, fullIndex)
		if err != nil {
			return state, nil
		}
		runtime, err = apextest.CompileProjectRuntimeForProject(fullIndex, p, artifacts)
		if err != nil {
			return state, nil
		}
	}
	entry, err := startupcache.NewEntryWithValidatedInput(proof, org, compiledRuntimeToCache(runtime))
	if err != nil {
		return dapBuiltState{}, err
	}
	entry.Version = dapCacheVersion
	state.entry = &entry
	return state, nil
}

// dapObservationsHold re-observes the inputs a version 21 entry was built
// from. Fresh has already hashed the manifest files, so their file
// observations are skipped; everything else, including directory listings and
// optional files found absent, is checked again.
func dapObservationsHold(root string, entry *startupcache.Entry) bool {
	if len(entry.Inputs) == 0 {
		return false
	}
	verified := dapManifestHashes(root, entry.Manifest)
	return inputview.Verify(entry.Inputs, func(o inputview.Observation) bool {
		return (o.Kind == "file" || o.Kind == "stat") && o.Exists && o.Err == "" && verified[o.Path] != ""
	}) == nil
}

func dapManifestHashes(root string, manifest startupcache.Manifest) map[string]string {
	hashes := make(map[string]string, len(manifest.Files)+len(manifest.ConfigFiles))
	for _, files := range [][]startupcache.File{manifest.Files, manifest.ConfigFiles} {
		for _, file := range files {
			hashes[filepath.Join(root, filepath.FromSlash(file.Path))] = file.SHA256
		}
	}
	return hashes
}

// The manifest that proved the entry fresh says whether the project declares
// page sources; the cached runtime keeps only the names validation accepted.
func compiledRuntimeFromCache(runtime startupcache.CompiledRuntime, manifest startupcache.Manifest) apextest.CompiledProjectRuntime {
	return apextest.CompiledProjectRuntime{
		Methods:       runtime.Methods,
		Classes:       apextest.RestoreLazyClasses(runtime.Classes),
		Triggers:      runtime.Triggers,
		PageNames:     runtime.PageNames,
		PagesDeclared: manifest.HasVisualforcePages(),
	}
}

func compiledRuntimeToCache(runtime apextest.CompiledProjectRuntime) startupcache.CompiledRuntime {
	return startupcache.CompiledRuntime{
		Methods:   runtime.Methods,
		Classes:   apextest.PersistableClasses(runtime.Classes),
		Triggers:  runtime.Triggers,
		PageNames: runtime.PageNames,
	}
}

func buildDAPStartupCache(projectRoot string, p project.Project, index typesys.Index, org storage.OrgState, runtime apextest.CompiledProjectRuntime) startupcache.Entry {
	entry := startupcache.NewEntry(projectRoot, p, index, org, compiledRuntimeToCache(runtime))
	entry.Version = dapCacheVersion
	return entry
}
