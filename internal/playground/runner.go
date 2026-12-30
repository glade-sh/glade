package playground

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/redact"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type vmOrgStore struct {
	mu  sync.Mutex
	org storage.OrgState
	db  string

	store *storage.SQLiteStore // nil without a database
	loads uint64               // the revision: starts at the time and counts the loads after another process saved
}

type Runner struct {
	workspace          *Workspace
	version            string
	cache              *ResultCache
	store              *vmOrgStore
	lastOrg            *storage.OrgState
	lastOrgCacheKey    string // of the passing run that made lastOrg, with its ID
	lastOrgRunID       string
	loadWorkspaceIndex workspaceIndexLoader
	runtimeTemplate    *cachedRuntimeTemplate
	initErr            error
	usedLoads          uint64 // the load of store that lastOrg builds on
	toldLoads          uint64 // the load that the user has been told about
	mu                 sync.Mutex
}

type workspaceIndexLoader func(string) (typesys.Index, []diagnostic.Diagnostic, error)

type cachedRuntimeTemplate struct {
	workspaceHash string
	projectRoot   string
	version       string
	apiVersion    string
	index         typesys.Index
	template      *vm.VM
	org           storage.OrgState
	diagnostics   []diagnostic.Diagnostic
}

func NewRunner(workspace *Workspace, opts RunnerOptions) *Runner {
	version := opts.Version
	if version == "" {
		version = "dev"
	}
	store := opts.Org
	var initErr error
	if store == nil {
		store = &vmOrgStore{org: baselineOrg()}
		if opts.DBPath != "" {
			initErr = store.openDB(opts.DBPath)
		}
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return &Runner{
		usedLoads:          store.loads,
		toldLoads:          store.loads,
		workspace:          workspace,
		version:            version,
		cache:              NewResultCache(filepath.Join(workspace.DataRoot, "cache")),
		store:              store,
		loadWorkspaceIndex: loadWorkspaceIndex,
		initErr:            initErr,
	}
}

func (r *Runner) Org() storage.OrgState {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	return r.store.org.Clone()
}

// CurrentOrg returns the org that the database view shows, and its revision.
func (r *Runner) CurrentOrg() (storage.OrgState, uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.refresh(); err != nil {
		return storage.OrgState{}, 0, err
	}
	if r.lastOrg != nil {
		return r.lastOrg.Clone(), r.usedLoads, nil
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	return r.store.org.Clone(), r.usedLoads, nil
}

// Reset deletes the records. seen is the revision of the database that the user
// has looked at, or 0.
func (r *Runner) Reset(seen uint64) error {
	return r.resetAfter(r.confirmSeen, seen, func() (func() error, error) { return func() error { return nil }, nil })
}

// resetAfter asks confirm, calls first and then deletes the records, before
// another run can start. If the records stay, it undoes first.
func (r *Runner) resetAfter(confirm func(uint64) error, seen uint64, first func() (undo func() error, err error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.initErr != nil {
		return r.initErr
	}
	if err := r.refresh(); err != nil {
		return err
	}
	if err := confirm(seen); err != nil {
		return err
	}
	undo, err := first()
	if err != nil {
		return err
	}
	if err := r.resetStore(); err != nil {
		// Another process saved just now. The store has loaded that already.
		if isStaleSave(err) && r.refresh() == nil {
			if err = confirm(0); err == nil {
				err = errDatabaseChanged
			}
		}
		return errors.Join(err, undo())
	}
	r.lastOrg = nil
	r.lastOrgCacheKey = ""
	return nil
}

func (r *Runner) resetStore() error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	org := baselineOrg()
	org.MarkReplaced(r.store.org)
	if err := r.store.save(org); err != nil {
		return err
	}
	r.store.org = org.Clone()
	return nil
}

func (r *Runner) Seed(reader io.Reader) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	fixture, err := storage.ReadFixture(reader)
	if err != nil {
		return err
	}
	if r.initErr != nil {
		return r.initErr
	}
	if err := r.refresh(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	org := r.store.org.Clone()
	if len(org.Objects) == 0 {
		org = baselineOrg()
	}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		return err
	}
	if err := r.store.save(org); err != nil {
		return err
	}
	r.store.org = org
	r.lastOrg = nil
	r.lastOrgCacheKey = ""
	return nil
}

func (r *Runner) InvalidateSourceRuntime() {
	r.mu.Lock()
	r.runtimeTemplate = nil
	r.lastOrgCacheKey = ""
	r.mu.Unlock()
	apextest.InvalidateRuntimeCaches()
}

func (r *Runner) readinessError() error {
	if r == nil {
		return fmt.Errorf("playground runner is unavailable")
	}
	// initErr is fixed when the runner is constructed. Do not take the run mutex:
	// readiness must stay responsive while an execution is in progress.
	return r.initErr
}

func (r *Runner) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if ctx == nil {
		ctx = context.Background()
	}
	if r.initErr != nil {
		return RunResult{}, r.initErr
	}
	if req.Mode == "" {
		req.Mode = RunModeScratch
	}
	if req.LimitMode == "" {
		req.LimitMode = vm.LimitModePermissive
	}
	if err := r.refresh(); err != nil {
		return RunResult{}, err
	}
	started := time.Now().UTC()
	var compileStart time.Time
	var workspaceHash string
	var runtime *cachedRuntimeTemplate
	var indexDiagnostics []diagnostic.Diagnostic
	var runtimeErr error
	for attempt := 0; ; attempt++ {
		var runtimeSourceHash string
		var err error
		workspaceHash, runtimeSourceHash, err = r.workspace.workspaceHashes()
		if err != nil {
			return RunResult{}, err
		}
		compileStart = time.Now()
		warm := r.runtimeTemplate != nil && r.runtimeTemplate.workspaceHash == runtimeSourceHash &&
			r.runtimeTemplate.projectRoot == r.workspace.ProjectRoot && r.runtimeTemplate.version == r.version
		runtime, indexDiagnostics, runtimeErr = r.loadRuntimeTemplate(runtimeSourceHash)
		if warm {
			break
		}
		// Indexing reads the filesystem independently. Do not publish a runtime
		// built while runtime sources changed under that read.
		verifyStart := time.Now()
		runtimeAfter, err := r.workspace.RuntimeSourceHash()
		compileStart = compileStart.Add(time.Since(verifyStart))
		if err != nil {
			r.runtimeTemplate = nil
			return RunResult{}, err
		}
		if runtimeSourceHash == runtimeAfter {
			break
		}
		r.runtimeTemplate = nil
		if attempt == 2 {
			return RunResult{}, fmt.Errorf("runtime sources changed during preparation; retry the run")
		}
	}
	apiVersion := ""
	if runtime != nil {
		apiVersion = runtime.apiVersion
	}
	seedHash := r.workspace.FileHash("seed.json")
	cacheKey := CacheKey{
		WorkspaceHash:    workspaceHash,
		AnonymousBody:    req.AnonymousBody,
		SeedHash:         seedHash,
		ProjectRoot:      r.workspace.ProjectRoot,
		LimitMode:        string(req.LimitMode),
		RunMode:          string(req.Mode),
		Version:          r.version,
		SourceAPIVersion: apiVersion,
		OutputLimit:      req.OutputLimit,
		LimitCaps:        req.LimitCaps,
	}.String()

	result := RunResult{
		RunID:     runID(started),
		Status:    RunStatusPass,
		LimitMode: req.LimitMode,
		CacheKey:  cacheKey,
		StartedAt: started,
	}
	result.Diagnostics = append(result.Diagnostics, diagnosticsFromIndex(indexDiagnostics)...)

	if runtimeErr != nil {
		result.Status = RunStatusCompileError
		result.Diagnostics = append(result.Diagnostics, Diagnostic{Severity: "error", Message: runtimeErr.Error()})
		result.CompletedAt = time.Now().UTC()
		return result, nil
	}
	if (diagnostic.Report{Diagnostics: indexDiagnostics}).HasErrors() {
		result.Status = RunStatusCompileError
		result.CompileMS = millisSince(compileStart)
		result.CompletedAt = time.Now().UTC()
		return result, nil
	}
	// A persist run writes. An earlier result does not tell what is saved now.
	if req.UseCache && req.Mode != RunModePersist {
		if cached, ok, err := r.cache.Load(cacheKey); err != nil {
			return RunResult{}, err
		} else if ok && r.lastOrg != nil && r.lastOrgCacheKey == cacheKey && r.lastOrgRunID == cached.RunID {
			cached.CacheHit = true
			return cached, nil
		}
	}

	compileFailure := func(items ...Diagnostic) (RunResult, error) {
		result.Status = RunStatusCompileError
		result.Diagnostics = append(result.Diagnostics, items...)
		result.CompileMS = millisSince(compileStart)
		result.CompletedAt = time.Now().UTC()
		return result, nil
	}

	r.store.mu.Lock()
	before := mergeOrgSchema(r.store.org, runtime.org)
	r.store.mu.Unlock()

	keepRecordType := runtime.apiVersion == "62.0" || runtime.apiVersion == "67.0"
	index := sema.WithAnonymousOrgSchema(runtime.index, &before, keepRecordType)
	prepared, err := apextest.PrepareAnonymousSource(req.AnonymousBody, index, runtime.apiVersion)
	if err != nil {
		var declaration *apextest.AnonymousDeclarationAnalysisError
		if errors.As(err, &declaration) {
			return compileFailure(anonymousDiagnostics([]diagnostic.Diagnostic{declaration.Diagnostic})...)
		}
		return compileFailure(Diagnostic{Severity: "error", Message: err.Error()})
	}
	defer prepared.Close()

	runOrg := before.Clone()
	machine := runtime.template.CloneRuntime(nil)
	machine.SetOrg(&runOrg)
	index, analysis := sema.AnalyzeAnonymousWithFieldVisibility(prepared.Index, prepared.Body, prepared.APIVersion,
		machine.AnonymousPolicyHiddenFields(prepared.APIVersion, prepared.Body), nil, machine.Org)
	if analysis.HasErrors() {
		return compileFailure(anonymousDiagnostics(analysis.Diagnostics)...)
	}
	result.Diagnostics = append(result.Diagnostics, anonymousDiagnostics(analysis.Diagnostics)...)
	approved := sema.ApprovedAnonymousPrefixStatements(index, prepared.Body, prepared.APIVersion)
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{
		APIVersion: prepared.APIVersion, ApprovedPrefixStatements: approved,
	})
	if err != nil {
		return compileFailure(Diagnostic{Severity: "error", Message: err.Error()})
	}
	result.CompileMS = millisSince(compileStart)

	machine.SetContext(ctx)
	// Playground runs are anonymous transactions, like glade exec.
	machine.SetToolingExecuteAnonymous(true)
	machine.SetTraceEnabled(true)
	machine.SetDebugOutputLimit(req.OutputLimit)
	machine.SetTraceOutputLimit(req.OutputLimit * 2)
	machine.SetLimitMode(req.LimitMode)
	if req.LimitCaps != nil {
		machine.SetLimitCaps(*req.LimitCaps)
	}
	if err := prepared.RegisterRuntime(machine); err != nil {
		return compileFailure(Diagnostic{Severity: "error", Message: err.Error()})
	}

	execStart := time.Now()
	vmResult, execErr := machine.Execute(program)
	if execErr == nil {
		execErr = machine.DrainAsync(&vmResult)
	}
	result.ExecuteMS = millisSince(execStart)
	result.Logs = append([]string(nil), vmResult.Debug...)
	result.Limits = vmResult.Limits
	result.Trace = vmResult.Trace
	result.Vars = varsFromVM(vmResult.Vars)
	result.OrgDiff = diffOrg(before, runOrg)
	result.CompletedAt = time.Now().UTC()
	latest := runOrg.Clone()
	r.lastOrg = &latest
	r.lastOrgCacheKey = ""

	if execErr != nil {
		result.Status = RunStatusRuntimeError
		result.ErrorMessage = execErr.Error()
		result.Diagnostics = append(result.Diagnostics, Diagnostic{Severity: "error", Message: execErr.Error()})
		return result, nil
	}

	if req.Mode == RunModePersist {
		r.store.mu.Lock()
		persisted := runOrg.Clone()
		if err := r.store.save(persisted); err != nil {
			r.store.mu.Unlock()
			// Do not show records that were not saved.
			r.lastOrg, r.lastOrgCacheKey = nil, ""
			return RunResult{}, err
		}
		r.store.org = persisted
		r.store.mu.Unlock()
	}
	if !req.disableCacheWrite {
		if err := r.cache.Store(cacheKey, result); err != nil {
			return RunResult{}, err
		}
		r.lastOrgCacheKey, r.lastOrgRunID = cacheKey, result.RunID
	}
	return result, nil
}

func (r *Runner) loadRuntimeTemplate(workspaceHash string) (*cachedRuntimeTemplate, []diagnostic.Diagnostic, error) {
	if r.runtimeTemplate != nil &&
		r.runtimeTemplate.workspaceHash == workspaceHash &&
		r.runtimeTemplate.projectRoot == r.workspace.ProjectRoot &&
		r.runtimeTemplate.version == r.version {
		return r.runtimeTemplate, append([]diagnostic.Diagnostic(nil), r.runtimeTemplate.diagnostics...), nil
	}
	index, indexDiagnostics, err := r.loadWorkspaceIndex(r.workspace.ProjectRoot)
	if err != nil {
		return nil, nil, err
	}
	template, index, err := apextest.NewProjectRuntimeWithSourceSnapshot(index)
	if err != nil {
		return nil, indexDiagnostics, redact.HostFilesystemError(err)
	}
	template.SetTraceEnabled(true)
	r.runtimeTemplate = &cachedRuntimeTemplate{
		workspaceHash: workspaceHash,
		projectRoot:   r.workspace.ProjectRoot,
		version:       r.version,
		apiVersion:    index.Project.SourceAPIVersion,
		index:         index,
		template:      template,
		org:           apextest.OrgFromIndex(index),
		diagnostics:   append([]diagnostic.Diagnostic(nil), indexDiagnostics...),
	}
	return r.runtimeTemplate, append([]diagnostic.Diagnostic(nil), indexDiagnostics...), nil
}

func mergeOrgSchema(base storage.OrgState, schemaOrg storage.OrgState) storage.OrgState {
	out := base.Clone()
	if out.Objects == nil {
		out.Objects = make(map[string]storage.ObjectState)
	}
	for name, schemaObject := range schemaOrg.Objects {
		incoming := schemaObject.Clone()
		existing, ok := out.Objects[name]
		if !ok {
			out.Objects[name] = incoming
			continue
		}
		existing.Definition = mergeObjectDefinition(existing.Definition, incoming.Definition)
		if existing.Records == nil {
			existing.SetRecords(make(map[storage.ID]storage.Record))
		}
		for id, record := range incoming.Records {
			if _, hasRecord := existing.Records[id]; !hasRecord {
				existing.PutRecord(id, record.Clone())
			}
		}
		out.Objects[name] = existing
	}
	if !out.SameSourceNamespaces(schemaOrg) {
		out.CopySourceNamespaces(schemaOrg)
	}
	out.Metadata.PackageFieldsNarrow = schemaOrg.Metadata.PackageFieldsNarrow
	out.Metadata.SourcelessPackageNamespaces = schemaOrg.Metadata.SourcelessPackageNamespaces
	if out.Namespace == "" {
		out.Namespace = schemaOrg.Namespace
	}
	if out.APIVersion == "" {
		out.APIVersion = schemaOrg.APIVersion
	}
	return out
}

func mergeObjectDefinition(existing, incoming storage.ObjectDefinition) storage.ObjectDefinition {
	if incoming.APIName == "" {
		return existing
	}
	merged := incoming
	if merged.KeyPrefix == "" {
		merged.KeyPrefix = existing.KeyPrefix
	}
	if len(existing.Fields) > 0 {
		fields := make(map[string]storage.Field, len(existing.Fields)+len(incoming.Fields))
		for name, field := range existing.Fields {
			fields[name] = field
		}
		for name, field := range incoming.Fields {
			fields[name] = field
		}
		merged.Fields = fields
	}
	return merged
}

// openDB loads the saved org, or saves the first one. The database stays open:
// its connection tells the next save whether another process has written.
// Opening alone leaves a saved database as it is.
func (s *vmOrgStore) openDB(path string) error {
	s.db = path
	// A page can outlive the process that gave it a revision.
	s.loads = uint64(time.Now().UnixMicro())
	for attempt := 0; ; attempt++ {
		store, org, err := storage.OpenSQLiteUnchanged(path)
		if err != nil {
			return fmt.Errorf("load playground db %s: %w", path, err)
		}
		s.store, s.org = store, org
		if len(org.Objects) != 0 {
			return nil
		}
		s.org = baselineOrg()
		if err = s.save(s.org); err == nil {
			return nil
		}
		s.store = nil
		err = errors.Join(err, store.Close())
		if attempt > 0 || !errors.Is(err, storage.ErrSQLiteSnapshotStale) {
			return fmt.Errorf("bootstrap playground db %s: %w", path, err)
		}
		// Another process has just created the org. Load that one.
	}
}

// save writes org to the database, if there is one. It refuses when another
// process has written since the org was loaded, because it replaces every row.
// The org in use is then the one that process left.
func (s *vmOrgStore) save(org storage.OrgState) error {
	if s.store == nil {
		if s.db != "" {
			return fmt.Errorf("playground db %s is not open", s.db)
		}
		return nil
	}
	err := s.store.PrepareSave()
	if err == nil {
		err = s.store.Save(org)
	}
	if isStaleSave(err) {
		return s.staleSave(err)
	}
	if err != nil {
		return fmt.Errorf("save playground db %s: %w", s.db, err)
	}
	return nil
}

func (s *vmOrgStore) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.store != nil {
		_ = s.store.Close()
	}
}

func loadWorkspaceIndex(root string) (typesys.Index, []diagnostic.Diagnostic, error) {
	p, err := project.Load(root)
	if err != nil {
		return typesys.Index{}, nil, redact.New().DiagnosticError(redact.HostFilesystemError(err))
	}
	p.Namespace = ""
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		index := typesys.Build(p, gladeschema.Schema{})
		index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESCHEMA001",
			Message:  "metadata schema load failed: " + redact.New().DiagnosticError(redact.HostFilesystemError(err)).Error(),
		})
		return index, index.Diagnostics, nil
	}
	index := typesys.Build(p, s)
	return index, index.Diagnostics, nil
}

func diagnosticsFromIndex(in []diagnostic.Diagnostic) []Diagnostic {
	out := make([]Diagnostic, 0, len(in))
	for _, d := range in {
		result := Diagnostic{Severity: string(d.Severity), Message: d.Message}
		if d.Range != nil {
			result.Line = d.Range.Start.Line
			result.Column = d.Range.Start.Column
		}
		out = append(out, result)
	}
	return out
}

func anonymousDiagnostics(in []diagnostic.Diagnostic) []Diagnostic {
	out := diagnosticsFromIndex(in)
	for i, item := range in {
		if item.NativeMessage != "" {
			out[i].Message = strings.TrimPrefix(item.NativeMessage, "\n")
		}
		if item.NativePosition != nil {
			out[i].Line = item.NativePosition.Line
			out[i].Column = item.NativePosition.Column
		}
		if item.NativeLine != nil {
			out[i].Line = *item.NativeLine
		}
	}
	return out
}

func varsFromVM(vars map[string]vm.Value) []VarResult {
	out := make([]VarResult, 0, len(vars))
	for name, value := range vars {
		out = append(out, VarResult{Name: name, Type: valueType(value), Value: value})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func valueType(value vm.Value) string {
	if value.Type != "" {
		return value.Type
	}
	return string(value.Kind)
}

func baselineOrg() storage.OrgState {
	org := storage.NewOrgState()
	org.APIVersion = "65.0"
	org.Objects["Account"] = storage.NewObjectState(storage.ObjectDefinition{
		APIName:   "Account",
		KeyPrefix: "001",
		Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString},
		},
	})
	storage.EnsureDeterministicPlatformData(&org)
	return org
}

func runID(t time.Time) string {
	return strings.ReplaceAll(t.Format("20060102T150405.000000000Z07:00"), ":", "")[:24]
}

func millisSince(start time.Time) int64 {
	return time.Since(start).Milliseconds()
}
