package gladecli

import (
	"context"
	"errors"
	"fmt"
	"github.com/glade-sh/glade/internal/flagparse"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/playground"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/vm"
)

const localHTTPReadHeaderTimeout = 10 * time.Second
const localHTTPReadTimeout = 5 * time.Second

func runServer(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	return runServerForOrg(ctx, args, w, progressW, nil)
}

func runServerForOrg(ctx context.Context, args []string, w io.Writer, progressW io.Writer, enrollment *orgListenerKey) (runErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	addr := "127.0.0.1:8080"
	publicDemo := false
	noJobs := false
	dbPath := ""
	root := "."
	projectProvided := false
	limitMode := vm.LimitMode("")
	limitProfile := ""
	limitCapValues := make(map[string]string)
	progress := false
	progressJSON := false
	noProgress := false
	for i := 0; i < len(args); i++ {
		if name, ok := strings.CutPrefix(args[i], "--"); ok && isLimitCapFlag(name) {
			value, err := takeFlagValue(args, &i, "--"+name+" requires a value")
			if err != nil {
				return err
			}
			limitCapValues[name] = value
			continue
		}
		switch args[i] {
		case "--no-jobs":
			noJobs = true
		case "--allow-public-demo":
			publicDemo = true
		case "--addr":
			value, err := takeFlagValue(args, &i, "--addr requires a value")
			if err != nil {
				return err
			}
			addr = value
		case "--db":
			value, err := takeFlagValue(args, &i, "--db requires a path")
			if err != nil {
				return err
			}
			dbPath = value
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			root = value
			projectProvided = true
		case "--limit-mode":
			value, err := takeFlagValue(args, &i, "--limit-mode requires a value")
			if err != nil {
				return err
			}
			mode, err := parseLimitMode(value)
			if err != nil {
				return err
			}
			limitMode = mode
		case "--limit-profile":
			value, err := takeFlagValue(args, &i, "--limit-profile requires a value")
			if err != nil {
				return err
			}
			limitProfile = value
		case "--progress":
			progress = true
		case "--progress-json":
			progressJSON = true
		case "--no-progress", "--quiet":
			noProgress = true
		case "--json", "-j":
			return jsonOutputConflict("server")
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: progressModeForFlags(false, progress, progressJSON, noProgress)})
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "server", Label: "Opening database"})
	limitCaps, limitCapsSet, err := parseLimitCapsFromFlags(limitProfile, func(name string) string {
		return limitCapValues[name]
	})
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
		return err
	}
	indexing := sync.OnceFunc(func() {
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "server", Label: "Indexing symbols", Current: 2, Total: 3})
	})
	configure := func(srv *server.Server) error {
		srv.PublicDemo = publicDemo
		srv.JobsWait = noJobs
		if limitMode != "" {
			srv.LimitMode = limitMode
		}
		srv.LimitProfile = limitProfile
		if limitCapsSet {
			srv.LimitCaps = limitCaps
		}
		indexing()
		indexRoot := root
		if dbPath != "" && srv.Source.Project.Root != "" {
			indexRoot = srv.Source.Project.Root
		}
		if index, err := loadIndex(indexRoot); err == nil {
			srv.SetProjectIndex(index)
		} else if projectProvided {
			return err
		}
		return nil
	}
	var handler interface {
		http.Handler
		Close() error
	}
	if dbPath != "" {
		warn := newDBWarner(progressW)
		handler, err = server.NewRestartingServer(func() (*server.Server, error) {
			return startDBServerWith(w, dbPath, root, warn, configure)
		})
		if err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
			return err
		}
	} else {
		org, err := orgForProject(root)
		if err != nil {
			var rejected *apextest.PersonRecordTypeReferenceError
			var parentMissing *apextest.RecordTypeParentObjectError
			if projectProvided || errors.As(err, &rejected) || errors.As(err, &parentMissing) {
				renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
				return err
			}
			org = storageBaseline()
		}
		source, _ := serverSourceMetadata(root)
		srv := server.NewWithSource(&org, source)
		if err := configure(srv); err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
			return errors.Join(err, srv.Close())
		}
		handler = srv
	}
	defer func() { runErr = errors.Join(runErr, handler.Close()) }()
	if err := validateServerBindAllowed(addr); err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
		return err
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
		return err
	}
	defer listener.Close()
	actualAddr := listener.Addr().String()
	owner, err := newListenerOwner(actualAddr, publicDemo)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
		return err
	}
	defer owner.close()
	if enrollment != nil && owner.file != "" {
		closeManagement, err := startOrgManagement(handler, *enrollment, owner, server.URL(actualAddr))
		if err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "server failed"})
			return err
		}
		defer closeManagement()
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "server", Label: "Starting listener", Current: 3, Total: 3})
	renderer.Finish(cliui.Result{OK: true, Label: "server ready"})
	url := server.URL(actualAddr)
	fmt.Fprintln(w, "Glade server")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Local Salesforce-shaped REST API started")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Address   %s\n", url)
	if dbPath != "" {
		fmt.Fprintf(w, "Database  %s\n", filepath.ToSlash(dbPath))
	} else {
		fmt.Fprintln(w, "Database  memory-only")
	}
	fmt.Fprintf(w, "Project   %s\n", filepath.ToSlash(root))
	fmt.Fprintln(w, "Mode      local")
	owner.print(w)
	fmt.Fprintln(w)
	authorities := []string{addr}
	if publicDemo {
		demoAddr := publicDemoRequestAddr(actualAddr)
		authorities = append(authorities, demoAddr)
		query := server.URL(demoAddr) + "/services/data/v60.0/query?q=SELECT+Name+FROM+Account"
		fmt.Fprintf(w, "Try  curl -H %q %q\n\n", "X-Glade-Client: 1", query)
	}
	fmt.Fprintln(w, "Stop:")
	fmt.Fprintln(w, "  Ctrl-C")
	if isPublicServerBind(addr) {
		fmt.Fprintln(w)
		if publicDemo {
			fmt.Fprintln(w, "WARNING  Public demo mode disables exposed-listener authorization; clients can execute code and change data.")
		} else {
			fmt.Fprintln(w, "WARNING  Server is network-reachable. Requests require the configured capability or a server-issued token.")
		}
	}
	if p, err := project.Load(root); err == nil {
		writeFlowsNotRunNotice(progressW, p, nil, dbPath != "")
	}
	if db, ok := handler.(*server.RestartingServer); ok {
		defer startLocalJobs(w, db, noJobs)()
	}
	return serveHTTPWithListener(ctx, listener, server.GuardHTTPAuthorityWithOptions(handler, actualAddr, owner.options, authorities...))
}

func startLocalJobs(w io.Writer, h *server.RestartingServer, disabled bool) func() {
	n, available := h.LocalJobStatus()
	switch {
	case disabled:
		fmt.Fprintf(w, "%d delayed jobs wait in this database. This worker is off (--no-jobs).\n", n)
		return func() {}
	case !available:
		fmt.Fprintf(w, "%d delayed jobs wait in this database. The bound project is unavailable.\n", n)
	case n == 1:
		fmt.Fprintln(w, "1 delayed job waits in this database and runs here.")
	default:
		fmt.Fprintf(w, "%d delayed jobs wait in this database and run here.\n", n)
	}
	return h.StartLocalJobs()
}

// startDBServer opens the database of a project and creates its server.
func startDBServer(w io.Writer, dbPath, root string, configure func(*server.Server) error) (*server.Server, error) {
	return startDBServerWith(w, dbPath, root, nil, configure)
}

func startDBServerWith(w io.Writer, dbPath, root string, warn *dbWarner, configure func(*server.Server) error) (*server.Server, error) {
	store, org, err := openDBStoreWith(w, dbPath, root, dbOpenOptions{warn: warn})
	if err != nil {
		return nil, err
	}
	binding, bound, err := store.ProjectBinding()
	if err != nil {
		return nil, errors.Join(err, store.Close())
	}
	if bound && binding.ProjectRoot != "" {
		root = binding.ProjectRoot
	}
	source, _ := serverSourceMetadata(root)
	srv := server.NewWithStoreAndSource(&org, store, source)
	srv.OnClose = store.Close
	if err := configure(srv); err != nil {
		return nil, errors.Join(err, srv.Close())
	}
	if srv.Index == nil || bound && !sameCleanPath(srv.Index.Project.Root, root) {
		if idx, err := loadIndex(root); err == nil {
			srv.SetProjectIndex(idx)
		}
	}
	return srv, nil
}

func publicDemoRequestAddr(boundAddr string) string {
	host, port, err := net.SplitHostPort(boundAddr)
	if err != nil {
		return boundAddr
	}
	switch host {
	case "0.0.0.0":
		return net.JoinHostPort("127.0.0.1", port)
	case "::":
		return net.JoinHostPort("::1", port)
	default:
		return boundAddr
	}
}

func runPlayground(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	addr := "127.0.0.1:1789"
	addrProvided := false
	dbPath := filepath.Join(".glade", "playground", "org.sqlite")
	dataRoot := filepath.Join(".glade", "playground")
	workspaceID := "default"
	projectRoot := ""
	projectRefs := []playground.ProjectReference{}
	showExamples := false
	listExamples := false
	jsonOut := false
	exampleID := ""
	noDB := false
	resetOnStart := false
	limitMode := vm.LimitModePermissive
	openBrowser := false
	openBrowserSet := false
	once := false
	wizard := false
	managedWorkspaceRoot := ""
	public := false
	runTimeout := time.Duration(0)
	ratePerMinute := 0
	trustedProxy := ""
	progress := false
	progressJSON := false
	noProgress := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--addr":
			value, err := takeFlagValue(args, &i, "--addr requires a value")
			if err != nil {
				return err
			}
			addr = value
			addrProvided = true
		case "--db":
			value, err := takeFlagValue(args, &i, "--db requires a path")
			if err != nil {
				return err
			}
			dbPath = value
		case "--no-db":
			dbPath = ""
			noDB = true
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			projectRoot = value
		case "--project-ref":
			value, err := takeFlagValue(args, &i, "--project-ref requires a value")
			if err != nil {
				return err
			}
			ref, err := parsePlaygroundProjectRef(value)
			if err != nil {
				return err
			}
			projectRefs = append(projectRefs, ref)
		case "--examples":
			showExamples = true
		case "--list-examples":
			listExamples = true
		case "--example":
			value, err := takeFlagValue(args, &i, "--example requires a value")
			if err != nil {
				return err
			}
			exampleID = strings.TrimSpace(value)
			showExamples = true
		case "--reset-on-start":
			resetOnStart = true
		case "--public":
			public = true
		case "--run-timeout":
			value, err := takeFlagValue(args, &i, "--run-timeout requires a value")
			if err != nil {
				return err
			}
			d, err := time.ParseDuration(value)
			if err != nil {
				return usageErrorf("--run-timeout: %v", err)
			}
			if d <= 0 {
				return flagparse.UsageError("--run-timeout must be greater than zero")
			}
			runTimeout = d
		case "--trusted-proxy":
			value, err := takeFlagValue(args, &i, "--trusted-proxy requires an IP address")
			if err != nil {
				return err
			}
			if net.ParseIP(value) == nil {
				return usageErrorf("--trusted-proxy requires a single IP address")
			}
			trustedProxy = value
		case "--rate-per-minute":
			value, err := takeFlagValue(args, &i, "--rate-per-minute requires a value")
			if err != nil {
				return err
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				return usageErrorf("--rate-per-minute: %v", err)
			}
			if n <= 0 {
				return flagparse.UsageError("--rate-per-minute must be greater than zero")
			}
			ratePerMinute = n
		case "--data-root":
			value, err := takeFlagValue(args, &i, "--data-root requires a value")
			if err != nil {
				return err
			}
			dataRoot = value
		case "--workspace":
			value, err := takeFlagValue(args, &i, "--workspace requires a value")
			if err != nil {
				return err
			}
			workspaceID = value
		case "--limit-mode":
			value, err := takeFlagValue(args, &i, "--limit-mode requires a value")
			if err != nil {
				return err
			}
			mode, err := parseLimitMode(value)
			if err != nil {
				return err
			}
			limitMode = mode
		case "--open":
			openBrowser = true
			openBrowserSet = true
		case "--no-open":
			openBrowser = false
			openBrowserSet = true
		case "--once":
			once = true
		case "--wizard":
			wizard = true
		case "--progress":
			progress = true
		case "--progress-json":
			progressJSON = true
		case "--no-progress", "--quiet":
			noProgress = true
		case "--json", "-j":
			jsonOut = true
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	if jsonOut {
		// Only the routes that print and exit can produce one JSON result.
		if !wizard && !once && !listExamples {
			return jsonOutputConflict("playground")
		}
		requestJSONOutput(w, true)
	}
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: progressModeForFlags(false, progress, progressJSON, noProgress)})
	if exampleID != "" && !playgroundExampleExists(exampleID) {
		return usageErrorf("unknown playground example %q", exampleID)
	}
	if exampleID != "" && projectRoot != "" {
		return flagparse.UsageError("--example requires the managed scratch workspace; remove --project")
	}
	if exampleID != "" && len(projectRefs) > 0 {
		return flagparse.UsageError("--example cannot be combined with --project-ref")
	}
	if listExamples {
		return writePlaygroundExamplesList(w, projectRefs)
	}
	if resetOnStart && projectRoot != "" {
		return flagparse.UsageError("--reset-on-start refuses --project because it would delete project source")
	}
	if projectRoot == "" {
		workspaceRoot, err := playgroundWorkspaceRoot(dataRoot, workspaceID)
		if err != nil {
			return err
		}
		managedWorkspaceRoot = workspaceRoot
	}
	if noDB {
		dbPath = ""
	}
	if public && !addrProvided {
		port := strings.TrimSpace(os.Getenv("PORT"))
		if port == "" {
			port = "8080"
		}
		addr = "0.0.0.0:" + port
	}
	if wizard {
		return writePlaygroundWizard(w, playgroundWizardOptions{
			addr:           addr,
			addrProvided:   addrProvided,
			dbPath:         dbPath,
			dataRoot:       dataRoot,
			workspaceID:    workspaceID,
			projectRoot:    projectRoot,
			projectRefs:    projectRefs,
			showExamples:   showExamples,
			exampleID:      exampleID,
			noDB:           noDB,
			resetOnStart:   resetOnStart,
			limitMode:      limitMode,
			openBrowser:    openBrowser,
			openBrowserSet: openBrowserSet,
			public:         public,
			runTimeout:     runTimeout,
			ratePerMinute:  ratePerMinute,
			trustedProxy:   trustedProxy,
		})
	}
	if exampleID != "" && !resetOnStart {
		entries, readErr := os.ReadDir(managedWorkspaceRoot)
		if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return fmt.Errorf("inspect managed playground workspace: %w", readErr)
		}
		if readErr == nil && len(entries) > 0 {
			return fmt.Errorf("managed playground workspace %q is not empty; choose a fresh --data-root or pass --reset-on-start to replace it", filepath.ToSlash(managedWorkspaceRoot))
		}
	}
	if err := validateServerBindAllowed(addr); err != nil {
		return err
	}
	if resetOnStart {
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "playground", Label: "Preparing database"})
		if err := resetPlaygroundState(dataRoot, workspaceID, dbPath); err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "playground failed"})
			return err
		}
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "playground", Label: "Opening workspace"})
	ws, err := playground.OpenWorkspace(playground.WorkspaceOptions{
		DataRoot:    dataRoot,
		ID:          workspaceID,
		ProjectRoot: projectRoot,
	})
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "playground failed"})
		return err
	}
	if exampleID != "" {
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "playground", Label: "Loading example", Current: 2, Total: 3})
		if _, err := ws.LoadExample(exampleID); err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "playground failed"})
			return err
		}
	}
	if once {
		fmt.Fprintln(w, "Glade playground")
		fmt.Fprintln(w)
		if exampleID != "" {
			fmt.Fprintln(w, "Prepared demo project")
		} else {
			fmt.Fprintln(w, "Prepared managed workspace")
		}
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Project   %s\n", filepath.ToSlash(ws.ProjectRoot))
		if resetOnStart {
			fmt.Fprintln(w, "Reset     completed")
		}
		if exampleID != "" {
			fmt.Fprintf(w, "Example   %s loaded\n", exampleID)
		}
		if isPublicServerBind(addr) {
			fmt.Fprintln(progressW, "WARNING  Public bind requested; --once did not start a network-reachable server.")
		}
		renderer.Finish(cliui.Result{OK: true, Label: "playground prepared"})
		return nil
	}
	current, total := 2, 2
	if exampleID != "" {
		current, total = 3, 3
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "playground", Label: "Starting workbench", Current: current, Total: total})
	if !noDB && !public && dbPath == filepath.Join(".glade", "playground", "org.sqlite") {
		if err := createPlaygroundDatabaseFolder(filepath.Dir(dbPath)); err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "playground failed"})
			return err
		}
	}
	handler := playground.NewServer(ws, playground.ServerOptions{
		Version:             Version,
		DBPath:              dbPath,
		DefaultLimitMode:    limitMode,
		ProjectReferences:   projectRefs,
		ShowExamples:        showExamples,
		Public:              public,
		RunTimeout:          runTimeout,
		RatePerMinute:       ratePerMinute,
		TrustedProxy:        trustedProxy,
		DigitalOceanIngress: os.Getenv("GLADE_DO_APP_PLATFORM") == "1",
		InsecureLocalCookie: os.Getenv("GLADE_PLAYGROUND_INSECURE_LOCAL") == "1",
	})
	defer handler.Close()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	actualAddr := listener.Addr().String()
	owner, err := newListenerOwner(actualAddr, public)
	if err != nil {
		return err
	}
	defer owner.close()
	url := playgroundURL(actualAddr, exampleID)
	openTarget, err := owner.signInURL(url)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "Glade playground")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Started local browser workbench")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "URL       %s\n", url)
	owner.print(w)
	fmt.Fprintf(w, "Project   %s\n", filepath.ToSlash(ws.ProjectRoot))
	if showExamples {
		fmt.Fprintln(w, "Examples  enabled")
	} else {
		fmt.Fprintln(w, "Examples  disabled")
	}
	if noDB {
		fmt.Fprintln(w, "Database  memory-only")
	} else {
		fmt.Fprintf(w, "Database  %s\n", filepath.ToSlash(dbPath))
	}
	if resetOnStart {
		fmt.Fprintln(w, "Reset     completed")
	}
	if exampleID != "" {
		fmt.Fprintf(w, "Example   %s loaded\n", exampleID)
	}
	if public && isPublicServerBind(addr) {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "WARNING  Playground is network-reachable. Local org data and mutation routes are unauthenticated.")
	}
	renderer.Finish(cliui.Result{OK: true, Label: "playground ready"})
	if openBrowser {
		_ = openURL(openTarget)
	}
	return serveHTTPWithListener(ctx, listener, playgroundListenerHandler(handler, actualAddr, addr, owner.options))
}

// createPlaygroundDatabaseFolder makes the folder of the default database,
// which a project has only after a managed workspace ran in it. A folder that
// is already there is used as it is. Creating one does not follow a link that
// leaves the current directory.
func createPlaygroundDatabaseFolder(dir string) error {
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return nil
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create playground database folder %s: %w", filepath.ToSlash(dir), err)
	}
	return nil
}

// playgroundListenerHandler returns the handler the playground listener serves.
// Local listeners go through the shared HTTP authority guard. Public mode sits
// behind a hosting ingress with arbitrary Host values and keeps the playground's
// own same-origin, proxy and rate-limit checks.
func playgroundListenerHandler(handler http.Handler, actualAddr, configuredAddr string, options server.AuthorityOptions) http.Handler {
	if options.AllowPublicDemo {
		return handler
	}
	return server.GuardHTTPAuthorityWithOptions(handler, actualAddr, options, configuredAddr)
}

func serveHTTPWithContext(ctx context.Context, addr string, handler http.Handler) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	return serveHTTPWithListener(ctx, listener, handler)
}

func serveHTTPWithListener(ctx context.Context, listener net.Listener, handler http.Handler) error {
	serveCtx, cancel := context.WithCancel(ctx)
	var active sync.RWMutex
	httpServer := &http.Server{
		ReadHeaderTimeout: localHTTPReadHeaderTimeout,
		ReadTimeout:       localHTTPReadTimeout,
		BaseContext:       func(net.Listener) context.Context { return server.WithServerLifetime(serveCtx) },
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			active.RLock()
			defer active.RUnlock()
			if serveCtx.Err() != nil {
				http.Error(w, "server shutting down", http.StatusServiceUnavailable)
				return
			}
			handler.ServeHTTP(w, r)
		}),
	}

	done := make(chan struct{})
	context.AfterFunc(serveCtx, func() {
		defer close(done)
		shutdownCtx, stop := context.WithTimeout(context.Background(), 2*time.Second)
		defer stop()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			// Unblock reads and writes on peers that kept their connections open.
			_ = httpServer.Close()
		}
	})
	err := httpServer.Serve(listener)
	cancel()
	<-done
	// Close unblocks transport I/O but can return before a handler has removed
	// its upload, reaped its compiler, or finished a SQLite transaction.
	active.Lock()
	active.Unlock()
	return normalizeDevVFServeError(err)
}

func validateServerBindAllowed(addr string) error {
	if !isPublicServerBind(addr) || os.Getenv("GLADE_SERVER_PUBLIC") == "1" {
		return nil
	}
	return fmt.Errorf("refusing network-reachable bind %q; set GLADE_SERVER_PUBLIC=1 to allow it; check this command's capability and isolation requirements", addr)
}

func isPublicServerBind(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if strings.EqualFold(host, "localhost") {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return true
	}
	return !ip.IsLoopback()
}

type playgroundWizardOptions struct {
	addr           string
	addrProvided   bool
	dbPath         string
	dataRoot       string
	workspaceID    string
	projectRoot    string
	projectRefs    []playground.ProjectReference
	showExamples   bool
	exampleID      string
	noDB           bool
	resetOnStart   bool
	limitMode      vm.LimitMode
	openBrowser    bool
	openBrowserSet bool
	public         bool
	runTimeout     time.Duration
	ratePerMinute  int
	trustedProxy   string
}

func writePlaygroundWizard(w io.Writer, opts playgroundWizardOptions) error {
	args := []string{"glade", "playground"}
	if opts.public {
		args = append(args, "--public")
	} else if opts.addrProvided {
		args = append(args, "--addr", opts.addr)
	}
	if opts.projectRoot != "" {
		args = append(args, "--project", opts.projectRoot)
	}
	if opts.dbPath != "" && opts.dbPath != filepath.Join(".glade", "playground", "org.sqlite") {
		args = append(args, "--db", opts.dbPath)
	}
	if opts.dataRoot != "" {
		args = append(args, "--data-root", opts.dataRoot)
	}
	if opts.workspaceID != "" && opts.workspaceID != "default" {
		args = append(args, "--workspace", opts.workspaceID)
	}
	for _, ref := range opts.projectRefs {
		args = append(args, "--project-ref", ref.Name+"="+ref.Path)
	}
	if opts.showExamples {
		args = append(args, "--examples")
	}
	if opts.exampleID != "" {
		args = append(args, "--example", opts.exampleID)
	}
	if opts.noDB {
		args = append(args, "--no-db")
	}
	if opts.resetOnStart {
		args = append(args, "--reset-on-start")
	}
	if opts.limitMode != "" && opts.limitMode != vm.LimitModePermissive {
		args = append(args, "--limit-mode", string(opts.limitMode))
	}
	if opts.runTimeout > 0 {
		args = append(args, "--run-timeout", opts.runTimeout.String())
	}
	if opts.ratePerMinute > 0 {
		args = append(args, "--rate-per-minute", strconv.Itoa(opts.ratePerMinute))
	}
	if opts.trustedProxy != "" {
		args = append(args, "--trusted-proxy", opts.trustedProxy)
	}
	if opts.openBrowserSet {
		if opts.openBrowser {
			args = append(args, "--open")
		} else {
			args = append(args, "--no-open")
		}
	} else {
		args = append(args, "--open")
	}
	command := shellCommand(args...)
	if opts.public || isPublicServerBind(opts.addr) {
		command = "GLADE_SERVER_PUBLIC=1 " + command
	}
	fmt.Fprintln(w, "Playground wizard")
	fmt.Fprintf(w, "  %s\n", command)
	fmt.Fprintln(w, "  Open: "+playgroundURL(opts.addr, opts.exampleID))
	return nil
}

func playgroundExampleExists(id string) bool {
	for _, example := range playground.ListExampleProjects() {
		if example.ID == id {
			return true
		}
	}
	return false
}

func playgroundURL(addr, exampleID string) string {
	out := "http://" + addr + "/playground/"
	if exampleID != "" {
		out += "?example=" + url.QueryEscape(exampleID)
	}
	return out
}

func writePlaygroundExamplesList(w io.Writer, refs []playground.ProjectReference) error {
	fmt.Fprintln(w, "Playground examples")
	seen := make(map[string]bool)
	for _, example := range playground.ListExampleProjects() {
		if seen[example.ID] {
			continue
		}
		seen[example.ID] = true
		fmt.Fprintf(w, "  %s\t%s\t%d files\t%s\n", example.ID, example.Name, example.FileCount, strings.Join(example.Tags, ", "))
	}
	for _, ref := range normalizePlaygroundCLIProjectReferences(refs) {
		count, err := countPlaygroundProjectRefFiles(ref.Path)
		if err != nil {
			return err
		}
		tags := append([]string{"local"}, ref.Tags...)
		fmt.Fprintf(w, "  %s\t%s\t%d files\t%s\n", ref.ID, ref.Name, count, strings.Join(tags, ", "))
	}
	return nil
}

func runExamples(args []string, w io.Writer) error {
	parsed, err := flagparse.New("glade examples").
		String("tag", "").
		Bool("json", "j").
		AllowPositionals(true).
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	tag := strings.ToLower(strings.TrimSpace(parsed.String("tag")))
	args = parsed.Positionals
	if len(args) == 0 {
		return writeExamplesList(w, tag)
	}
	switch args[0] {
	case "show":
		if len(args) != 2 {
			return flagparse.UsageError("usage: glade examples show <id>")
		}
		return writeExampleShow(w, args[1])
	case "run":
		if len(args) != 2 {
			return flagparse.UsageError("usage: glade examples run <id>")
		}
		if !playgroundExampleExists(args[1]) {
			return fmt.Errorf("unknown example %q", args[1])
		}
		fmt.Fprintln(w, "Example run")
		fmt.Fprintln(w)
		fmt.Fprintf(w, "Run:\n  glade playground --example %s --open\n", args[1])
		return nil
	default:
		return flagparse.UsageError("usage: glade examples [--tag <tag>] | glade examples show <id> | glade examples run <id>")
	}
}

func writeExamplesList(w io.Writer, tag string) error {
	fmt.Fprintln(w, "Built-in examples")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "ID                           Name                         Tags")
	for _, example := range playground.ListExampleProjects() {
		if tag != "" && !exampleHasTag(example, tag) {
			continue
		}
		fmt.Fprintf(w, "%-28s %-28s %s\n", example.ID, example.Name, strings.Join(example.Tags, ", "))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Try:")
	fmt.Fprintln(w, "  glade playground --example refinement-service --open")
	fmt.Fprintln(w, "  glade examples show refinement-service")
	return nil
}

func writeExampleShow(w io.Writer, id string) error {
	for _, example := range playground.ListExampleProjects() {
		if example.ID != id {
			continue
		}
		fmt.Fprintf(w, "%s — %s\n\n", example.ID, example.Name)
		if strings.TrimSpace(example.Description) != "" {
			fmt.Fprintln(w, example.Description)
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "Files: %d\n", example.FileCount)
		fmt.Fprintf(w, "Tags:  %s\n", strings.Join(example.Tags, ", "))
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Try:")
		fmt.Fprintf(w, "  glade playground --example %s --open\n", example.ID)
		fmt.Fprintf(w, "  glade examples run %s\n", example.ID)
		return nil
	}
	return fmt.Errorf("unknown example %q", id)
}

func exampleHasTag(example playground.ExampleProject, tag string) bool {
	for _, candidate := range example.Tags {
		if strings.EqualFold(candidate, tag) {
			return true
		}
	}
	return false
}

func normalizePlaygroundCLIProjectReferences(refs []playground.ProjectReference) []playground.ProjectReference {
	out := make([]playground.ProjectReference, 0, len(refs))
	used := make(map[string]int)
	for _, ref := range refs {
		ref.Path = strings.TrimSpace(ref.Path)
		if ref.Path == "" {
			continue
		}
		if abs, err := filepath.Abs(ref.Path); err == nil {
			ref.Path = abs
		}
		ref.Name = strings.TrimSpace(ref.Name)
		if ref.Name == "" {
			ref.Name = filepath.Base(ref.Path)
		}
		ref.ID = strings.TrimSpace(ref.ID)
		if ref.ID == "" {
			ref.ID = "local-" + playgroundCLISlugID(ref.Name)
		}
		if n := used[ref.ID]; n > 0 {
			used[ref.ID] = n + 1
			ref.ID = fmt.Sprintf("%s-%d", ref.ID, n+1)
		} else {
			used[ref.ID] = 1
		}
		ref.Tags = append([]string(nil), ref.Tags...)
		out = append(out, ref)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func playgroundCLISlugID(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(value) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			continue
		}
		if b.Len() > 0 && b.String()[b.Len()-1] != '-' {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "project"
	}
	return out
}

func countPlaygroundProjectRefFiles(root string) (int, error) {
	info, err := os.Stat(root)
	if err != nil {
		return 0, err
	}
	if !info.IsDir() {
		return 0, fmt.Errorf("project reference is not a directory: %s", root)
	}
	count := 0
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if shouldSkipPlaygroundCLIProjectRefDir(entry.Name()) && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if isAllowedPlaygroundCLIExtension(filepath.Ext(path)) {
			count++
		}
		return nil
	}); err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, fmt.Errorf("project reference has no loadable files: %s", root)
	}
	return count, nil
}

func shouldSkipPlaygroundCLIProjectRefDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case ".git", ".hg", ".svn", ".sf", ".sfdx", ".glade", "node_modules", "dist", "bin":
		return true
	default:
		return false
	}
}

func isAllowedPlaygroundCLIExtension(ext string) bool {
	switch strings.ToLower(ext) {
	case ".cls", ".trigger", ".apex", ".json", ".xml", ".yml", ".yaml":
		return true
	default:
		return false
	}
}

func resetPlaygroundState(dataRoot, workspaceID, dbPath string) error {
	id := strings.TrimSpace(workspaceID)
	if id == "" {
		id = "default"
	}
	_, err := playgroundWorkspaceRoot(dataRoot, workspaceID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataRoot, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dataRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	var workspace *os.Root
	workspaces, err := openVerifiedPlaygroundDirectory(root, "workspaces")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil {
		defer workspaces.Close()
		workspace, err = openVerifiedPlaygroundDirectory(workspaces, id)
		if errors.Is(err, os.ErrNotExist) {
			workspace = nil
		} else if err != nil {
			return err
		}
		if workspace != nil {
			defer workspace.Close()
		}
	}
	db := sqliteResetFile(dbPath)
	return playground.ClearScratch(root, workspace, db)
}

func openVerifiedPlaygroundDirectory(parent *os.Root, name string) (*os.Root, error) {
	info, err := parent.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, fmt.Errorf("playground directory is not safe: %s", name)
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	opened, err := child.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		child.Close()
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("playground directory changed while opening: %s", name)
	}
	return child, nil
}

func playgroundWorkspaceRoot(dataRoot, workspaceID string) (string, error) {
	id := strings.TrimSpace(workspaceID)
	if id == "" {
		id = "default"
	}
	if filepath.IsAbs(id) || strings.ContainsAny(id, `/\`) {
		return "", fmt.Errorf("invalid playground workspace id %q", workspaceID)
	}
	clean := filepath.Clean(id)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || clean != id {
		return "", fmt.Errorf("invalid playground workspace id %q", workspaceID)
	}
	base := filepath.Join(dataRoot, "workspaces")
	root := filepath.Join(base, id)
	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if absRoot != absBase && !strings.HasPrefix(absRoot, absBase+string(filepath.Separator)) {
		return "", fmt.Errorf("workspace path escapes playground data root: %s", workspaceID)
	}
	return root, nil
}

func parsePlaygroundProjectRef(value string) (playground.ProjectReference, error) {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return playground.ProjectReference{}, flagparse.UsageError("--project-ref must be name=path")
	}
	return playground.ProjectReference{Name: strings.TrimSpace(parts[0]), Path: strings.TrimSpace(parts[1])}, nil
}

func openURL(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func serverSourceMetadata(root string) (server.SourceMetadata, error) {
	p, err := project.Load(root)
	if err != nil {
		return server.SourceMetadata{}, err
	}
	return server.NewSourceMetadataFromProject(p)
}
