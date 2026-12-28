package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/glade-sh/glade/internal/flagparse"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
	"github.com/glade-sh/glade/internal/watch"
)

func runDevVF(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	return runDevVFWithOpenURL(ctx, args, w, progressW, openURL)
}

func runDevVFWithOpenURL(ctx context.Context, args []string, w io.Writer, progressW io.Writer, opener func(string) error) error {
	addr := "127.0.0.1:8080"
	publicDemo := false
	root := "."
	readyFile := ""
	open := false
	progress := false
	progressJSON := false
	noProgress := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--port":
			if i+1 >= len(args) {
				return flagparse.UsageError("--port requires a value")
			}
			addr = "127.0.0.1:" + args[i+1]
			i++
		case "--allow-public-demo":
			publicDemo = true
		case "--addr":
			if i+1 >= len(args) {
				return flagparse.UsageError("--addr requires a value")
			}
			addr = args[i+1]
			i++
		case "--project":
			if i+1 >= len(args) {
				return flagparse.UsageError("--project requires a value")
			}
			root = args[i+1]
			i++
		case "--ready-file":
			if i+1 >= len(args) {
				return flagparse.UsageError("--ready-file requires a value")
			}
			readyFile = args[i+1]
			i++
		case "--open":
			open = true
		case "--progress":
			progress = true
		case "--progress-json":
			progressJSON = true
		case "--no-progress", "--quiet":
			noProgress = true
		case "help", "-h", "--help":
			printDevVFHelp(w)
			return nil
		case "--json", "-j":
			return jsonOutputConflict("dev vf")
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	if err := validateServerBindAllowed(addr); err != nil {
		return err
	}
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: progressModeForFlags(false, progress, progressJSON, noProgress)})
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "dev vf", Label: "Loading project"})
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "dev vf", Label: "Indexing symbols", Current: 1, Total: 4})
	state, err := loadDevProject(root, loadProjectIndex)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
		return err
	}
	p := state.source.Project
	org := apextest.OrgFromIndex(state.index)
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "dev vf", Label: "Applying data fixtures", Current: 2, Total: 4})
	if err := applyDevVFProjectDataFixtures(p.Root, &org); err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
		return err
	}
	handler := server.NewWithSource(&org, state.source)
	configurePreviewServer(handler, publicDemo)
	defer handler.Close()
	handler.SetProjectRuntime(state.index, state.runtime, state.runtimeErr)
	if root, err := gladehome.EnsureRoot(); err != nil {
		renderer.Render(cliui.Event{Kind: cliui.EventWarn, Phase: "dev vf", Label: "LWC toolchain unavailable", Detail: err.Error()})
	} else {
		renderer.Render(cliui.Event{Kind: cliui.EventInfo, Phase: "dev vf", Label: "LWC toolchain ready", Detail: root})
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "dev vf", Label: "Starting server", Current: 3, Total: 4})
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
		return err
	}
	actualAddr := listener.Addr().String()
	owner, err := newListenerOwner(actualAddr, publicDemo)
	if err != nil {
		_ = listener.Close()
		renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
		return err
	}
	defer owner.close()
	openTarget, err := owner.signInURL("http://" + actualAddr + devVFStartRoute(p))
	if err != nil {
		_ = listener.Close()
		renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
		return err
	}
	if readyFile != "" {
		if err := writeDevVFReadyFile(readyFile, actualAddr, p, owner.file); err != nil {
			_ = listener.Close()
			renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
			return err
		}
	}
	if open {
		if err := opener(openTarget); err != nil {
			_ = listener.Close()
			renderer.Finish(cliui.Result{OK: false, Label: "dev vf failed"})
			return err
		}
	}
	guarded := server.GuardHTTPAuthorityWithOptions(handler, actualAddr, owner.options, addr)
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "dev vf", Label: "Server ready", Current: 4, Total: 4})
	renderer.Finish(cliui.Result{OK: true, Label: "dev vf ready"})
	printDevVFStartupSummary(w, actualAddr, p)
	owner.print(w)
	go runDevVFReload(ctx, root, handler, progressW)
	return serveHTTPWithListener(ctx, listener, guarded)
}

func normalizeDevVFServeError(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// devReloadServer takes the project again after a file changed.
type devReloadServer interface {
	RecordDevRun(server.DevRunEvent) server.DevRunEvent
	ProjectGeneration() uint64
	ReloadProjectGeneration(uint64, server.SourceMetadata, typesys.Index, *vm.VM, error) (bool, error)
}

func runDevVFReload(ctx context.Context, root string, srv devReloadServer, w io.Writer) {
	runDevReload(ctx, root, srv, w, "Visualforce")
}

func runDevReload(ctx context.Context, root string, srv devReloadServer, w io.Writer, label string) {
	if w == nil {
		w = io.Discard
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = "local"
	}
	cfg := watch.Config{Root: root}
	previous, err := watch.CaptureSnapshot(root)
	if err != nil {
		fmt.Fprintf(w, "watch setup failed: %v\n", err)
		return
	}
	watcher, _, err := watch.NewBackendWatcher(ctx, cfg, previous)
	if err != nil {
		fmt.Fprintf(w, "watch setup failed: %v\n", err)
		return
	}
	defer watcher.Close()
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
			relevant := false
			for _, change := range changes {
				path := strings.ToLower(filepath.ToSlash(change.Path))
				if change.Kind == watch.FileKindApexMetadata || strings.HasSuffix(path, ".page") || strings.HasSuffix(path, ".component") || strings.HasSuffix(path, ".cls") ||
					strings.Contains(path, "/aura/") || strings.Contains(path, "/lwc/") || strings.Contains(path, "/staticresources/") ||
					strings.HasSuffix(path, ".app") || strings.HasSuffix(path, ".resource") || strings.HasSuffix(path, ".resource-meta.xml") {
					relevant = true
					break
				}
			}
			if !relevant {
				continue
			}
			runID := fmt.Sprintf("save-%d", time.Now().UnixNano())
			started := time.Now()
			changedFiles := devReloadChangedFiles(root, changes)
			if srv != nil {
				srv.RecordDevRun(server.DevRunEvent{
					ID:           runID,
					Status:       "running",
					Label:        fmt.Sprintf("Saved %d file(s)", len(changedFiles)),
					ChangedFiles: changedFiles,
					StartedAt:    started.Format(time.RFC3339Nano),
				})
			}
			recordReloadError := func(err error) {
				if srv != nil && err != nil {
					srv.RecordDevRun(server.DevRunEvent{
						ID:         runID,
						Status:     "error",
						Error:      err.Error(),
						DurationMS: int(time.Since(started).Milliseconds()),
						FinishedAt: time.Now().Format(time.RFC3339Nano),
					})
				}
			}
			err := reloadDevProject(srv, func() (devProjectState, error) {
				return loadDevProject(root, loadProjectIndex)
			})
			if err != nil {
				recordReloadError(err)
				fmt.Fprintf(w, "reload failed: %v\n", err)
				continue
			}
			if srv != nil {
				srv.RecordDevRun(server.DevRunEvent{
					ID:         runID,
					Status:     "success",
					DurationMS: int(time.Since(started).Milliseconds()),
					FinishedAt: time.Now().Format(time.RFC3339Nano),
					Reload:     true,
				})
			}
			fmt.Fprintf(w, "Reloaded %s project metadata (%d change(s)).\n", label, len(changes))
		}
	}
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
		installed, err := srv.ReloadProjectGeneration(generation, state.source, state.index, state.runtime, state.runtimeErr)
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

func printDevVFStartupSummary(w io.Writer, addr string, p project.Project) {
	fmt.Fprintf(w, "Visualforce dev server: http://%s\n", addr)
	pages := server.VisualforcePageRoutes(p)
	printDevStartupList(w, "Pages", "page", pages, "Use --ready-file for the complete list.")
	fmt.Fprintf(w, "Watching %s for .page, .component, .cls, aura, lwc, and static resource changes.\n", p.Root)
}

// devVFStartRoute is the page a browser opens first: the only page, or the
// list of pages.
func devVFStartRoute(p project.Project) string {
	if pages := server.VisualforcePageRoutes(p); len(pages) == 1 {
		return pages[0]
	}
	return "/apex"
}

// configurePreviewServer sets up the server that a local preview command owns.
// A private preview renders Visualforce as the seeded user unless
// GLADE_VISUALFORCE_HTML_USER_ID names another one. A public demo must name its
// user.
func configurePreviewServer(handler *server.Server, publicDemo bool) {
	handler.PublicDemo = publicDemo
	if !publicDemo && handler.VisualforceHTMLUserID == "" {
		handler.VisualforceHTMLUserID = storage.ID(storage.DefaultUserID)
	}
}

type devVFReadyFile struct {
	URL             string   `json:"url"`
	Addr            string   `json:"addr"`
	Pages           []string `json:"pages"`
	CredentialsFile string   `json:"credentialsFile,omitempty"`
}

func writeDevVFReadyFile(path, addr string, p project.Project, credentialsFile string) error {
	ready := devVFReadyFile{
		URL:             "http://" + addr,
		Addr:            addr,
		Pages:           server.VisualforcePageRoutes(p),
		CredentialsFile: credentialsFile,
	}
	data, err := json.MarshalIndent(ready, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeReadyFileAtomically(path, data, 0o644, os.Rename)
}

func applyDevVFProjectDataFixtures(root string, org *storage.OrgState) error {
	if org == nil {
		return nil
	}
	matches, err := filepath.Glob(filepath.Join(root, "data", "*.json"))
	if err != nil {
		return err
	}
	sort.Strings(matches)
	var fixtures []storage.Fixture
	var paths []string
	var readErr error
	for _, path := range matches {
		fixture, ok, err := readDevVFProjectDataFixture(path)
		if err != nil {
			readErr = fmt.Errorf("read dev vf data fixture %s: %w", filepath.ToSlash(path), err)
			break
		}
		if ok {
			fixtures = append(fixtures, fixture)
			paths = append(paths, path)
		}
	}
	if i, err := storage.SeedFixtures(org, fixtures); err != nil {
		return fmt.Errorf("apply dev vf data fixture %s: %w", filepath.ToSlash(paths[i]), err)
	}
	if readErr != nil {
		return readErr
	}
	if len(fixtures) > 0 {
		storage.EnsureDeterministicPlatformData(org)
	}
	return nil
}

func readDevVFProjectDataFixture(path string) (storage.Fixture, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return storage.Fixture{}, false, err
	}
	trimmed := trimDevVFJSONBytes(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		return readDevVFSFDXTreeDataFixture(trimmed)
	}
	var tree struct {
		Records []map[string]json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal(trimmed, &tree); err == nil && len(tree.Records) > 0 {
		records, err := json.Marshal(tree.Records)
		if err != nil {
			return storage.Fixture{}, false, err
		}
		return readDevVFSFDXTreeDataFixture(records)
	}
	var header struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(trimmed, &header); err != nil {
		return storage.Fixture{}, false, err
	}
	if !strings.HasPrefix(strings.TrimSpace(header.Version), "glade.storage.") {
		return storage.Fixture{}, false, nil
	}
	fixture, err := storage.ReadFixture(bytes.NewReader(trimmed))
	if err != nil {
		return storage.Fixture{}, false, err
	}
	return fixture, true, nil
}

func trimDevVFJSONBytes(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	trimmed = bytes.TrimPrefix(trimmed, []byte{0xef, 0xbb, 0xbf})
	return bytes.TrimSpace(trimmed)
}

func readDevVFSFDXTreeDataFixture(data []byte) (storage.Fixture, bool, error) {
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return storage.Fixture{}, false, err
	}
	if len(rows) == 0 {
		return storage.Fixture{}, false, nil
	}
	hasTreeRecord := false
	for _, row := range rows {
		if _, ok := row["attributes"]; ok {
			hasTreeRecord = true
			break
		}
	}
	if !hasTreeRecord {
		return storage.Fixture{}, false, nil
	}
	byObject := map[string][]storage.FixtureRecord{}
	for i, row := range rows {
		attrs, err := readDevVFSFDXTreeAttributes(row["attributes"])
		if err != nil {
			return storage.Fixture{}, false, fmt.Errorf("records[%d].attributes: %w", i, err)
		}
		if attrs.Type == "" {
			return storage.Fixture{}, false, fmt.Errorf("records[%d].attributes.type is required", i)
		}
		record := storage.FixtureRecord{
			Alias:  attrs.ReferenceID,
			Fields: map[string]storage.Value{},
		}
		for name, raw := range row {
			if strings.EqualFold(name, "attributes") {
				continue
			}
			if strings.EqualFold(name, "Id") {
				id, ok, err := readDevVFSFDXTreeID(raw)
				if err != nil {
					return storage.Fixture{}, false, fmt.Errorf("records[%d].Id: %w", i, err)
				}
				if ok {
					record.ID = id
					continue
				}
			}
			value, isNull, err := readDevVFSFDXTreeValue(raw)
			if err != nil {
				return storage.Fixture{}, false, fmt.Errorf("records[%d].%s: %w", i, name, err)
			}
			if isNull {
				record.ExplicitNulls = append(record.ExplicitNulls, name)
				continue
			}
			record.Fields[name] = value
		}
		byObject[attrs.Type] = append(byObject[attrs.Type], record)
	}
	fixture := storage.NewFixture()
	for objectName, records := range byObject {
		fixture.Objects = append(fixture.Objects, storage.FixtureObject{Name: objectName, Records: records})
	}
	sort.Slice(fixture.Objects, func(i, j int) bool {
		return fixture.Objects[i].Name < fixture.Objects[j].Name
	})
	return fixture, true, nil
}

type devVFSFDXTreeAttributes struct {
	Type        string `json:"type"`
	ReferenceID string `json:"referenceId"`
}

func readDevVFSFDXTreeAttributes(raw json.RawMessage) (devVFSFDXTreeAttributes, error) {
	if len(raw) == 0 {
		return devVFSFDXTreeAttributes{}, errors.New("is required")
	}
	var attrs devVFSFDXTreeAttributes
	if err := json.Unmarshal(raw, &attrs); err != nil {
		return devVFSFDXTreeAttributes{}, err
	}
	attrs.Type = strings.TrimSpace(attrs.Type)
	attrs.ReferenceID = strings.TrimSpace(attrs.ReferenceID)
	return attrs, nil
}

func readDevVFSFDXTreeID(raw json.RawMessage) (storage.ID, bool, error) {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false, err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false, nil
	}
	return storage.ID(value), true, nil
}

func readDevVFSFDXTreeValue(raw json.RawMessage) (storage.Value, bool, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return storage.NullValue(), true, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return storage.StringValue(text), false, nil
	}
	var boolean bool
	if err := json.Unmarshal(raw, &boolean); err == nil {
		return storage.BooleanValue(boolean), false, nil
	}
	var number json.Number
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&number); err == nil {
		return storage.DecimalValue(number.String()), false, nil
	}
	return storage.Value{}, false, errors.New("unsupported SFDX tree value")
}

func printDevVFHelp(w io.Writer) {
	fmt.Fprint(w, strings.TrimSpace(`
Start a local Visualforce preview development server with hot reload.

Usage:
  glade dev vf [--project <root>] [--port <port>|--addr <host:port>] [--ready-file <path>] [--open]


Listener and progress flags:
  --project <root>          Project root. Defaults to current directory.
  --port <port>             Port on 127.0.0.1.
  --addr <host:port>        Bind address. Network-reachable binds require GLADE_SERVER_PUBLIC=1.
  --ready-file <path>       Write listener readiness details as JSON.
  --open                    Open the page in your browser, already signed in.
  --allow-public-demo       Allow access to a network-exposed disposable demo without a capability or issued credential.
  --progress                Show progress on stderr.
  --progress-json           Print NDJSON progress events to stderr.
  --no-progress, --quiet    Disable progress.

Preview feature:
  Useful local /apex rendering for development. Not full hosted Salesforce
  chrome, lifecycle, component-edge, getContent*, or PDF parity.
  Pages render as the seeded local user. Set GLADE_VISUALFORCE_HTML_USER_ID to
  use another User Id.

Examples:
  glade dev vf --project . --open
  glade dev vf --port 8080
  glade dev vf --addr 127.0.0.1:0 --ready-file /tmp/glade-vf-ready.json
`)+"\n")
}

type devProjectState struct {
	source     server.SourceMetadata
	index      typesys.Index
	runtime    *vm.VM
	runtimeErr error
}

// Retry the complete load once if a save crossed the index/runtime boundary.
func loadDevProject(root string, load func(string) (project.Project, typesys.Index, error)) (devProjectState, error) {
	for attempt := 0; ; attempt++ {
		p, index, err := load(root)
		if err != nil {
			return devProjectState{}, err
		}
		source, err := server.NewSourceMetadataFromProject(p)
		if err != nil {
			return devProjectState{}, err
		}
		machine, index, err := apextest.NewProjectRuntimeWithSourceSnapshot(index)
		var bodyDrift *apextest.SourceSnapshotMismatchError
		var metadataDrift *typesys.SourceSnapshotMismatchError
		if errors.As(err, &bodyDrift) || errors.As(err, &metadataDrift) {
			if attempt == 0 {
				continue
			}
			return devProjectState{}, err
		}
		if machine != nil {
			machine.SetCurrentNamespace(index.Project.Namespace)
		}
		return devProjectState{source: source, index: index, runtime: machine, runtimeErr: err}, nil
	}
}
