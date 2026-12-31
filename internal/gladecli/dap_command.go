package gladecli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func runDAP(ctx context.Context, args []string, r io.Reader, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	projectRoot := "."
	dbPath := ""
	dryRun := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--project":
			if i+1 >= len(args) {
				return flagparse.UsageError("--project requires a value")
			}
			projectRoot = args[i+1]
			i++
		case "--db":
			if i+1 >= len(args) {
				return flagparse.UsageError("--db requires a path")
			}
			dbPath = args[i+1]
			i++
		case "--dry-run":
			dryRun = true
		case "--json", "-j":
			return jsonOutputConflict("dap")
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}

	handler := dap.NewHandler(dap.Snapshot{})
	handler.SetLaunchHandlerContext(func(launchCtx context.Context, request dap.LaunchRequest) error {
		// End the launch when either the command or the client cancels it.
		merged, cancel := context.WithCancel(launchCtx)
		defer cancel()
		stop := context.AfterFunc(ctx, cancel)
		defer stop()
		return handleDAPLaunch(merged, handler, request, projectRoot, dbPath, dryRun)
	})
	return dap.Serve(r, w, handler)
}

func handleDAPLaunch(ctx context.Context, handler *dap.Handler, launch dap.LaunchRequest, defaultProject string, defaultDBPath string, dryRun bool) error {
	trace := newDAPStartupTrace()
	defer trace.done()
	if err := ctx.Err(); err != nil {
		return err
	}
	projectRoot := strings.TrimSpace(launch.ProjectRoot)
	if projectRoot == "" {
		projectRoot = strings.TrimSpace(launch.Project)
	}
	if projectRoot == "" {
		projectRoot = defaultProject
	}
	dbPath := strings.TrimSpace(launch.DBPath)
	if dbPath == "" {
		dbPath = strings.TrimSpace(defaultDBPath)
	}
	testLaunch := strings.TrimSpace(launch.ClassName) != "" && strings.TrimSpace(launch.MethodName) != ""
	source, err := launchSource(launch)
	if err != nil {
		return err
	}
	trace.mark("source")
	if err := ctx.Err(); err != nil {
		return err
	}
	state, err := awaitDAPStartup(ctx, projectRoot, &launch)
	if err != nil {
		return err
	}
	org, runtime, apiVersion := state.org, state.runtime, state.apiVersion
	trace.mark("load-startup-state")
	if err := ctx.Err(); err != nil {
		return err
	}
	var projectIndex typesys.Index
	if !testLaunch {
		projectIndex = state.index.Index
	}
	preparedAnonymous, err := apextest.PrepareAnonymousSource(source, projectIndex, apiVersion)
	if err != nil {
		return err
	}
	defer preparedAnonymous.Close()
	if testLaunch && apexversion.Before(preparedAnonymous.APIVersion, sema.StringJoinSetMinAPI) {
		analysisIndex := apextest.MergeAnonymousIndex(state.index.Index, preparedAnonymous.Index)
		if diagnostics := sema.AnonymousStringJoinDiagnostics(analysisIndex, preparedAnonymous.Body, preparedAnonymous.APIVersion); len(diagnostics) != 0 {
			return errors.New(diagnostics[0].Message)
		}
	}
	// The project's own number, which may be older than the one the body runs
	// at: checker and runtime read it, as in glade exec.
	savedAPIVersion := ""
	if state.index.requestedAPIVersion != preparedAnonymous.APIVersion {
		savedAPIVersion = state.index.requestedAPIVersion
	}
	approved := sema.ApprovedAnonymousPrefixStatements(preparedAnonymous.Index, preparedAnonymous.Body, preparedAnonymous.APIVersion)
	program, err := vm.CompileAnonymousWithOptions(preparedAnonymous.Body, vm.CompileOptions{APIVersion: preparedAnonymous.APIVersion, ApprovedPrefixStatements: approved})
	if err != nil {
		return err
	}
	if testLaunch {
		// A named launch executes a wrapper around the saved test, so it does
		// not run the general anonymous analysis below.
		if strings.Contains(strings.ToLower(preparedAnonymous.Body), "insert") {
			analysisIndex := apextest.MergeAnonymousIndex(state.index.Index, preparedAnonymous.Index)
			if issue := sema.CheckAnonymousAuthProviderInsert(analysisIndex, preparedAnonymous.Body, preparedAnonymous.APIVersion); issue != nil {
				return anonymousBodyDiagnosticError(*issue, preparedAnonymous.Body)
			}
		}
		if state.index.testErr != nil {
			return state.index.testErr
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	persist := dbPath != "" && !dryRun && !testLaunch
	// Standard output carries the debug protocol.
	warn := newDBWarner(os.Stderr)
	var before storage.OrgState
	loadDatabase := func() error {
		loadedStore, dbOrg, err := openDBStoreWith(nil, dbPath, projectRoot, dbOpenOptions{reading: !persist, warn: warn})
		if err != nil {
			return err
		}
		org = dbOrg
		if persist {
			// Opening applies project metadata in memory only. Commit it now,
			// as glade exec does, so the session delta has a baseline that
			// matches SQLite and edits made while paused survive.
			opened := storage.SnapshotRuntimeOrg(&org)
			if err := loadedStore.SaveIfChanged(opened); err != nil {
				_ = loadedStore.Close()
				return err
			}
			// Keep the baseline isolated from VM writes while the session runs.
			before = opened.CloneRuntimeFrozenDefinition()
		}
		return loadedStore.Close()
	}
	// Existing data can contribute object declarations. A new database does
	// not need to be created to validate the project and platform symbols.
	useStoredSchema := !testLaunch && dbPath != "" && !sqliteDBNeedsInitialization(dbPath)
	if useStoredSchema {
		if err := loadDatabase(); err != nil {
			return err
		}
	}
	machine := vm.New(nil)
	if !testLaunch {
		analysisIndex := preparedAnonymous.Index
		if useStoredSchema {
			machine.SetOrg(&org)
			analysisIndex = sema.WithAnonymousOrgSchema(analysisIndex, &org, true)
		}
		_, analysis := sema.AnalyzeAnonymousWithFieldVisibility(analysisIndex, preparedAnonymous.Body, cmp.Or(savedAPIVersion, preparedAnonymous.APIVersion),
			machine.AnonymousPolicyHiddenFields(preparedAnonymous.APIVersion, preparedAnonymous.Body), nil, machine.Org)
		if len(analysis.Diagnostics) != 0 {
			first := analysis.Diagnostics[0]
			paymentVersion := first.Code == "GLADESEMA028" && strings.HasPrefix(first.NativeMessage, "Method not added until version ") &&
				strings.Contains(first.NativeMessage, ": void commercepayments.")
			if (first.StringJoinSetUnavailable || paymentVersion) && first.NativeMessage != "" {
				return errors.New(first.NativeMessage)
			}
			return anonymousBodyDiagnosticError(first, preparedAnonymous.Body)
		}
	}
	trace.mark("compile-anonymous")
	if err := ctx.Err(); err != nil {
		return err
	}
	if dbPath != "" && !useStoredSchema {
		if err := loadDatabase(); err != nil {
			return err
		}
	}
	if testLaunch && state.index.Project.ProfilePermissionSetLabelsByName {
		storage.ApplyProfilePermissionSetNameLabels(&org)
	}
	machine.SetTraceEnabled(true)
	if !useStoredSchema {
		machine.SetOrg(&org)
	}
	machine.SetCurrentNamespace(org.Namespace)
	if testLaunch {
		settings, _, err := config.LoadNearest(state.index.Project.Root)
		if err != nil && !errors.Is(err, config.ErrNotFound) {
			return err
		}
		environment := config.TestConfig{
			HeapBaselineBytes: settings.Test.HeapBaselineBytes,
			EventSubscribers:  state.index.eventSubscribers,
		}
		if err := machine.ConfigureTestEnvironment(environment); err != nil {
			return err
		}
		machine.EnableTestContext()
	} else {
		// An anonymous launch is an anonymous transaction, as in glade exec.
		machine.SetToolingExecuteAnonymous(true)
		machine.AnonymousSavedAPIVersion = savedAPIVersion
	}
	if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
		return err
	}
	if err := preparedAnonymous.RegisterRuntime(machine); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if testLaunch {
		if err := apextest.PrepareDebuggerTest(ctx, machine, state.index.Index, launch.ClassName, launch.MethodName); err != nil {
			return err
		}
	}
	trace.mark("register-project-runtime")
	// Never install a pending session for a launch that was cancelled.
	if err := ctx.Err(); err != nil {
		return err
	}
	handler.PrepareLiveSessionInClassWithHooks(machine, program, strings.TrimSpace(launch.ClassName), testLaunch, func(machine *vm.VM) {
		visualforce.SetVMLazyRenderEnvironment(machine, projectRoot)
	}, func(machine *vm.VM, execErr error) error {
		defer visualforce.ClearVMRenderEnvironment(machine)
		if !persist || execErr != nil || machine.Org == nil {
			return nil
		}
		store, _, err := openDBStoreWith(nil, dbPath, projectRoot, dbOpenOptions{warn: warn})
		if err != nil {
			return err
		}
		defer store.Close()
		if err := dml.ReconcileCriteriaSharing(machine.Org); err != nil {
			return err
		}
		return store.SaveDelta(before, storage.SnapshotRuntimeOrg(machine.Org))
	})
	return nil
}

type dapStartup struct {
	org        storage.OrgState
	runtime    apextest.CompiledProjectRuntime
	apiVersion string
	// A launch that requests diagnostics gets the project index and metadata
	// that match its runtime, including on a startup cache hit.
	index *dapProjectIndex
	err   error
}

// dapStartupLoader builds the launch state for a project root. Tests replace it.
// It should stop early and publish nothing once ctx ends.
var dapStartupLoader = func(ctx context.Context, root string, launch *dap.LaunchRequest) dapStartup {
	org, runtime, apiVersion, index, err := loadDAPStartupStateWithIndexAndSeams(ctx, root, dapLoadSeams{}, launch)
	return dapStartup{org: org, runtime: runtime, apiVersion: apiVersion, index: index, err: err}
}

// dapLoadSlots allows one project load per root at a time, so repeated
// launch and cancel cycles cannot pile up background builds.
var dapLoadSlots sync.Map // root -> chan struct{}

func acquireDAPLoadSlot(ctx context.Context, root string) (release func(), err error) {
	value, _ := dapLoadSlots.LoadOrStore(root, make(chan struct{}, 1))
	slot := value.(chan struct{})
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// A cancelled launch returns immediately. Its remaining loader work retains
// the per-project slot until it observes cancellation.
func awaitDAPStartup(ctx context.Context, root string, launch *dap.LaunchRequest) (dapStartup, error) {
	if normalized, err := normalizedDAPRoot(root); err == nil {
		root = normalized
	}
	release, err := acquireDAPLoadSlot(ctx, root)
	if err != nil {
		return dapStartup{}, err
	}
	result := make(chan dapStartup, 1)
	go func() {
		defer release()
		result <- dapStartupLoader(ctx, root, launch)
	}()
	select {
	case state := <-result:
		return state, state.err
	case <-ctx.Done():
		return dapStartup{}, ctx.Err()
	}
}

type dapStartupTrace struct {
	enabled bool
	start   time.Time
	last    time.Time
}

func newDAPStartupTrace() dapStartupTrace {
	enabled := strings.TrimSpace(os.Getenv("GLADE_DAP_STARTUP_TRACE")) != ""
	now := time.Now()
	return dapStartupTrace{enabled: enabled, start: now, last: now}
}

func (t *dapStartupTrace) mark(name string) {
	if !t.enabled {
		return
	}
	now := time.Now()
	fmt.Fprintf(os.Stderr, "glade dap startup: %s step=%s total=%s\n", name, now.Sub(t.last).Round(time.Millisecond), now.Sub(t.start).Round(time.Millisecond))
	t.last = now
}

func (t *dapStartupTrace) done() {
	if !t.enabled {
		return
	}
	now := time.Now()
	fmt.Fprintf(os.Stderr, "glade dap startup: done step=%s total=%s\n", now.Sub(t.last).Round(time.Millisecond), now.Sub(t.start).Round(time.Millisecond))
}

func launchSource(launch dap.LaunchRequest) (string, error) {
	if strings.TrimSpace(launch.AnonymousBody) != "" {
		return launch.AnonymousBody, nil
	}
	if strings.TrimSpace(launch.Source) != "" {
		return launch.Source, nil
	}
	program := strings.TrimSpace(launch.Program)
	if program == "" {
		return "", errors.New("launch requires program or source")
	}
	if data, err := os.ReadFile(program); err == nil {
		return string(data), nil
	}
	if strings.Contains(program, ";") || strings.Contains(program, "\n") || strings.Contains(program, "(") {
		return launch.Program, nil
	}
	return program + "();", nil
}

func encodeDAPRequest(command string, seq int, args any) ([]byte, error) {
	var raw json.RawMessage
	if args != nil {
		data, err := json.Marshal(args)
		if err != nil {
			return nil, err
		}
		raw = data
	}
	return dap.Encode(dap.Request{Seq: seq, Type: dap.MessageTypeRequest, Command: command, Arguments: raw})
}
