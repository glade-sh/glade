package gladecli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
	"github.com/glade-sh/glade/internal/watch"
)

// devReloadServer takes the project again after a file changed.
type devReloadServer interface {
	RecordDevRun(server.DevRunEvent) server.DevRunEvent
	ProjectGeneration() uint64
	ReloadProjectGeneration(uint64, server.SourceMetadata, typesys.Index, *vm.VM, error, server.ProjectOrgRefresh) (bool, error)
}

// devReloader keeps the server of a dev command on its project. After a
// reload the server answers like one that starts on the same records.
type devReloader struct {
	command string // glade dev vf
	label   string
	root    string
	dbPath  string // empty for a server that keeps its records in memory
	project project.Project
	// binding is the project that a server without a database holds.
	binding storage.ProjectBinding
	// folder identifies the project folder itself, not only its path.
	folder string
	// apexRows are the classes and triggers that the project has supplied to
	// an org in memory.
	apexRows map[string]bool

	// stale is set while the org has older objects, fields or labels than the
	// project. The next reload tries again.
	stale   bool
	problem string
	// kept names the setup rows whose files changed and that only a new org has.
	kept map[string]bool
	said string
	// warn has what the start of a server on a database left out.
	warn *dbWarner
	// afterLoad lets a test change a file that was just read.
	afterLoad func()
}

func newDevReloader(command, label, root string, state devProjectState) *devReloader {
	return &devReloader{command: command, label: label, root: root, project: state.source.Project, folder: localProjectRootID(state.source.Project.Root), kept: map[string]bool{}}
}

// keepsMemory records the project of an org without a database. Call it before
// the org takes fixtures.
func (r *devReloader) keepsMemory(org storage.OrgState) {
	root := r.project.Root
	if root == "" {
		root = r.root
	}
	r.apexRows = storage.ProjectApexRows(org)
	r.binding = memoryProjectBinding(root, org)
}

func (r *devReloader) scope(previous watch.Scope) watch.Scope {
	scope := watch.ProjectScopeWithPrevious(r.root, r.project, previous)
	scope.AllMetadata = true
	return scope
}

func (r *devReloader) run(ctx context.Context, srv devReloadServer, w io.Writer) {
	if w == nil {
		w = io.Discard
	}
	scope := r.scope(watch.Scope{})
	watcher, _, err := r.watch(ctx, scope)
	if err != nil {
		fmt.Fprintf(w, "watch setup failed: %v\n", err)
		return
	}
	defer func() { watcher.Close() }()
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-watcher.Errors():
			if err != nil {
				fmt.Fprintf(w, "watch error: %v\n", err)
			}
		case changes, ok := <-watcher.Changes():
			if !ok {
				return
			}
			changes = slices.DeleteFunc(slices.Clone(changes), r.ignores)
			for len(changes) != 0 && ctx.Err() == nil {
				var before watch.Snapshot
				if watchScopeChange(changes) {
					var err error
					if before, err = watch.CaptureScope(scope); err != nil {
						fmt.Fprintf(w, "watch error: %v\n", err)
					}
				}
				r.reload(srv, w, changes)
				next := r.scope(scope)
				if reflect.DeepEqual(scope, next) {
					break
				}
				// The project has other source folders now, such as those of a
				// package that glade.yml added.
				replacement, baseline, err := r.watch(ctx, next)
				if err != nil {
					fmt.Fprintf(w, "watch error: %v\n", err)
					break
				}
				_ = watcher.Close()
				watcher, scope = replacement, next
				// A file saved or deleted while the project loaded is in no
				// report of either watcher. Load once more, now that the new
				// one watches: that covers the new folders too, for which
				// there is no earlier snapshot.
				changes = []watch.Change{configChange(r.root)}
				if before.Files != nil {
					changes = append(changes, slices.DeleteFunc(watch.DiffSnapshots(before, baseline), r.ignores)...)
				}
				r.stale = true
			}
		}
	}
}

func (r *devReloader) watch(ctx context.Context, scope watch.Scope) (watch.BackendWatcher, watch.Snapshot, error) {
	baseline, err := watch.CaptureScope(scope)
	if err != nil {
		return nil, watch.Snapshot{}, err
	}
	watcher, _, err := watch.NewBackendWatcher(ctx, watch.Config{Root: r.root, Scope: scope}, baseline)
	return watcher, baseline, err
}

func configChange(root string) watch.Change {
	return watch.Change{Path: filepath.Join(root, "glade.yml"), Op: watch.ChangeModified, Kind: watch.FileKindIgnored}
}

// ignores reports files that no project loads. A package can be installed in
// such a folder, for example below .glade-deps, so only the part of the path
// below its own source folder counts. The server writes the classes deployed
// to it below .glade-apex-*.
func (r *devReloader) ignores(change watch.Change) bool {
	below := ""
	for _, root := range r.sourceRoots() {
		path, err := filepath.Rel(root, change.Path)
		if err != nil || path == ".." || strings.HasPrefix(path, ".."+string(filepath.Separator)) {
			continue
		}
		if below == "" || len(path) < len(below) {
			below = path
		}
	}
	for _, part := range strings.Split(filepath.ToSlash(below), "/") {
		if part == ".glade" || strings.HasPrefix(part, ".glade-apex-") || part == ".git" || part == ".sf" || part == ".sfdx" || part == "node_modules" {
			return true
		}
	}
	return false
}

// sourceRoots are the folders that the project loads, as configured and
// without symbolic links, as the watcher can report either.
func (r *devReloader) sourceRoots() []string {
	roots := append([]string{r.root, r.project.Root}, r.project.ExtraMetadataDirs...)
	add := func(root string, dependency *project.Project) {
		roots = append(roots, root)
		if dependency != nil {
			roots = append(append(roots, dependency.Root), dependency.ExtraMetadataDirs...)
		}
	}
	for _, dependency := range r.project.ManagedPackageDependencies {
		if dependency.ArtifactPath == "" {
			add(dependency.SourceRoot, dependency.Project)
		}
	}
	for _, shim := range r.project.PackageShims {
		add(shim.SourceRoot, shim.Project)
	}
	var out []string
	for _, root := range roots {
		if root == "" {
			continue
		}
		abs, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		out = append(out, abs)
		if physical, err := filepath.EvalSymlinks(abs); err == nil && physical != abs {
			out = append(out, physical)
		}
	}
	return out
}

func (r *devReloader) reload(srv devReloadServer, w io.Writer, changes []watch.Change) {
	runID := fmt.Sprintf("save-%d", time.Now().UnixNano())
	started := time.Now()
	changedFiles := devReloadChangedFiles(r.root, changes)
	record := func(event server.DevRunEvent) {
		if srv == nil {
			return
		}
		event.ID = runID
		if event.Status != "running" {
			event.DurationMS = int(time.Since(started).Milliseconds())
			event.FinishedAt = time.Now().Format(time.RFC3339Nano)
		}
		srv.RecordDevRun(event)
	}
	record(server.DevRunEvent{
		Status:       "running",
		Label:        fmt.Sprintf("Saved %d file(s)", len(changedFiles)),
		ChangedFiles: changedFiles,
		StartedAt:    started.Format(time.RFC3339Nano),
	})
	if slices.ContainsFunc(changes, changesOrg) {
		r.stale = true
	}
	for _, change := range changes {
		if kind := r.keptSetup(change); kind != "" {
			r.kept[kind] = true
		}
	}
	if err := r.install(srv); err != nil {
		record(server.DevRunEvent{Status: "error", Error: err.Error()})
		fmt.Fprintf(w, "reload failed: %v\n", err)
		return
	}
	notice := r.notice()
	record(server.DevRunEvent{Status: "success", Message: notice, Reload: true})
	fmt.Fprintf(w, "Reloaded %s project metadata (%d change(s)).\n", r.label, len(changes))
	if notice != "" && notice != r.said {
		fmt.Fprintln(w, notice)
	}
	r.said = notice
}

// install loads the project and publishes it, with the org when it is stale.
func (r *devReloader) install(srv devReloadServer) error {
	var loaded devProjectState
	var outcome devOrgOutcome
	refreshing := false
	err := reloadDevProject(srv, func() (devProjectState, error) {
		state, err := loadDevProject(r.root, loadProjectIndex)
		if err != nil {
			return state, err
		}
		outcome = devOrgOutcome{}
		if was, is := r.project.Root, state.source.Project.Root; was != "" && !sameCleanPath(was, is) {
			// The records belong to the project that the server started with.
			return state, fmt.Errorf("the configuration now names another project, %s. The server goes on with %s and its records. Restart %s to use the other one", is, was, r.command)
		}
		for _, diag := range state.index.Diagnostics {
			if diag.Code == "GLADESCHEMA001" {
				// No object or field could be read, so nothing of this load is right.
				return state, errors.New(namedFault(state.source.Project, diag.Message))
			}
		}
		refreshing = r.stale
		if !refreshing {
			state.refreshOrg = func(live server.ProjectOrg) (storage.OrgState, bool, error) {
				return storage.OrgState{}, false, r.checkFolder(state.source.Project.Root, live)
			}
		} else {
			if state.refreshOrg, err = r.orgRefresh(state, &outcome); err != nil {
				return state, err
			}
		}
		loaded = state
		if r.afterLoad != nil {
			r.afterLoad()
		}
		return state, nil
	})
	if err != nil && (loaded.runtimeErr == nil || err.Error() != loaded.runtimeErr.Error()) {
		return err
	}
	// Classes that do not compile are published too, with their error.
	r.project = loaded.source.Project
	if refreshing {
		r.problem = outcome.problem
		r.stale = !outcome.done
		if outcome.taken {
			r.binding = outcome.binding
			if outcome.apexRows != nil {
				r.apexRows = outcome.apexRows
			}
		}
	}
	return err
}

// checkFolder runs right before the server takes new code or data. Another
// project can stand at the same path by then.
func (r *devReloader) checkFolder(root string, live server.ProjectOrg) error {
	now := localProjectRootID(root)
	if r.folder != "" && now != r.folder || r.dbPath != "" && live.Org.Metadata.ProjectFlowRootID != "" && now != live.Org.Metadata.ProjectFlowRootID {
		return fmt.Errorf("the project folder %s was replaced by another one. The server goes on with the project it loaded and its records. Restart %s to use the new folder", root, r.command)
	}
	return nil
}

func (r *devReloader) notice() string {
	var parts []string
	if r.problem != "" {
		parts = append(parts, r.problem)
	}
	if len(r.kept) != 0 {
		kinds := joinWords(slices.Sorted(maps.Keys(r.kept)))
		if r.dbPath != "" {
			parts = append(parts, fmt.Sprintf("The database keeps the %s it was made with. To use the saved ones, start %s with a new database file.", kinds, r.command))
		} else {
			parts = append(parts, fmt.Sprintf("Your changes to %s count in full after you restart %s. A restart drops the records entered since the start.", kinds, r.command))
		}
	}
	return strings.Join(parts, "\n")
}

func joinWords(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// changesOrg reports a change that the running org can hold: anything but the
// text of code. A class or page that comes or goes is a row of the org.
func changesOrg(change watch.Change) bool {
	switch change.Kind {
	case watch.FileKindApexClass, watch.FileKindApexTrigger, watch.FileKindVisualforcePage:
		return change.Op != watch.ChangeModified
	case watch.FileKindApexMetadata, watch.FileKindVisualforceComponent, watch.FileKindLightningWebComponent, watch.FileKindAuraBundle:
		return false
	}
	return true
}

// Setup rows that an existing org keeps. RefreshProjectSetup adds new rows and
// grants of the first group to an org in memory.
var (
	devAddedSetup = map[string]string{
		".permissionset": "permission sets", ".permissionsetgroup": "permission sets", ".mutingpermissionset": "permission sets",
		".profile": "profiles", ".role": "roles", ".queue": "queues", ".group": "public groups",
		".custompermission": "custom permissions",
	}
	devKeptSetup = map[string]string{
		".network": "networks", ".email": "email templates",
		".report": "reports", ".dashboard": "dashboards", ".document": "documents",
	}
)

func (r *devReloader) keptSetup(change watch.Change) string {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(change.Path)), "-meta.xml")
	extension := filepath.Ext(name)
	if kind := devKeptSetup[extension]; kind != "" {
		return kind
	}
	if extension == ".site" && r.dbPath == "" {
		return "sites"
	}
	if r.dbPath == "" && change.Op == watch.ChangeAdded {
		return ""
	}
	return devAddedSetup[extension]
}

func reloadDevProject(srv devReloadServer, load func() (devProjectState, error)) error {
	for {
		var generation uint64
		if srv != nil {
			generation = srv.ProjectGeneration()
		}
		state, err := load()
		if err != nil || srv == nil {
			return err
		}
		installed, err := srv.ReloadProjectGeneration(generation, state.source, state.index, state.runtime, state.runtimeErr, state.refreshOrg)
		if err != nil {
			return err
		}
		if installed {
			return state.runtimeErr
		}
	}
}

func devReloadChangedFiles(root string, changes []watch.Change) []string {
	files := make([]string, 0, len(changes))
	seen := map[string]bool{}
	for _, change := range changes {
		path := filepath.Clean(change.Path)
		if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
			path = rel
		}
		path = filepath.ToSlash(path)
		if path == "." || path == "" || seen[path] {
			continue
		}
		seen[path] = true
		files = append(files, path)
	}
	sort.Strings(files)
	return files
}
