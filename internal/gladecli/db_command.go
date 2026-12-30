package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/glade-sh/glade/internal/flagparse"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/orgimport"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/tui"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const dbUsage = "usage: glade db ui|seed|reset|export|inspect|query|describe|import [--project <root>] [--env <name>|--db <path>] [--json] [fixture.json]"

func runDB(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if hasUIFlag(args) {
		return runTUIView(ctx, args, tui.BoardData, w, progressW)
	}
	if len(args) == 0 {
		return flagparse.UsageError(dbUsage)
	}
	command := args[0]
	switch command {
	case "ui":
		return runDBUI(ctx, args[1:], w, progressW)
	case "seed", "reset", "export", "inspect", "query", "describe", "import":
		// These commands share the database flag parser below.
	default:
		return flagparse.UsageError(dbUsage)
	}
	dbPath := ""
	envName := "dev"
	root := "."
	jsonOut := false
	wizard := false
	limit := 0
	limitSet := false
	queryAll := false
	progress := false
	progressJSON := false
	noProgress := false
	targetOrg := ""
	importFields := make([]string, 0)
	importObjects := make([]string, 0)
	importQuery := ""
	importCategory := "all"
	listObjects := false
	positionals := make([]string, 0)
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--db":
			value, err := takeFlagValue(args, &i, "--db requires a path")
			if err != nil {
				return err
			}
			dbPath = value
		case "--env":
			value, err := takeFlagValue(args, &i, "--env requires a name")
			if err != nil {
				return err
			}
			if err := validateDBEnvName(value); err != nil {
				return err
			}
			envName = value
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			root = value
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		case "--wizard":
			wizard = true
		case "--limit":
			value, err := takeFlagValue(args, &i, "--limit requires a value")
			if err != nil {
				return err
			}
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed <= 0 {
				return usageErrorf("--limit requires a positive integer")
			}
			limit = parsed
			limitSet = true
		case "--query-all":
			queryAll = true
		case "--target-org", "-o":
			value, err := takeFlagValue(args, &i, "--target-org requires a value")
			if err != nil {
				return err
			}
			targetOrg = value
		case "--object":
			value, err := takeFlagValue(args, &i, "--object requires a value")
			if err != nil {
				return err
			}
			importObjects = append(importObjects, value)
		case "--fields":
			value, err := takeFlagValue(args, &i, "--fields requires a value")
			if err != nil {
				return err
			}
			importFields = append(importFields, splitCommaList(value)...)
		case "--query":
			value, err := takeFlagValue(args, &i, "--query requires a value")
			if err != nil {
				return err
			}
			importQuery = value
		case "--category":
			value, err := takeFlagValue(args, &i, "--category requires a value")
			if err != nil {
				return err
			}
			importCategory = value
		case "--list-objects":
			listObjects = true
		case "--progress":
			progress = true
		case "--progress-json":
			progressJSON = true
		case "--no-progress", "--quiet":
			noProgress = true
		case "--":
			positionals = append(positionals, args[i+1:]...)
			i = len(args)
		default:
			if strings.HasPrefix(args[i], "-") && args[i] != "-" {
				return usageErrorf("unknown flag %q", args[i])
			}
			positionals = append(positionals, args[i])
		}
	}
	if command != "query" && command != "import" && (limitSet || queryAll) {
		return usageErrorf("glade db %s does not accept --limit or --query-all", command)
	}
	if command != "import" && (targetOrg != "" || len(importObjects) > 0 || len(importFields) > 0 || importQuery != "" || importCategory != "all" || listObjects) {
		return usageErrorf("glade db %s does not accept Salesforce import flags", command)
	}
	if wizard {
		return writeDBWizard(w, command, resolveDBPath(dbPath, root, envName), root, jsonOut, positionals)
	}
	progressMode := progressModeForFlags(jsonOut, progress, progressJSON, noProgress)
	if command == "import" {
		if dbPath == "" && !listObjects {
			dbPath = projectEnvDBPath(root, envName)
		}
		return runDBImport(ctx, w, progressW, progressMode, dbPath, root, jsonOut, dbImportOptions{
			TargetOrg:   targetOrg,
			Objects:     importObjects,
			Fields:      importFields,
			Query:       importQuery,
			Limit:       limit,
			AllRows:     queryAll,
			Category:    importCategory,
			ListObjects: listObjects,
			Positionals: positionals,
		})
	}
	if dbPath == "" {
		dbPath = projectEnvDBPath(root, envName)
	}
	renderer := cliui.NewRenderer(cliui.RendererOptions{
		Stderr: progressW,
		Mode:   progressMode,
	})
	store, org, err := openDBStoreWith(w, dbPath, root, dbOpenOptions{
		reading: command != "seed" && command != "reset", warn: newDBWarner(progressW),
	})
	if command == "export" && len(positionals) == 0 && errors.Is(err, errDestructiveSchemaRefresh) {
		// The rejection asks for this backup, so export the saved state
		// without applying the refresh it rejected.
		return exportSavedDB(w, dbPath)
	}
	if err != nil {
		return err
	}
	defer store.Close()
	schemaVersion, err := store.SchemaVersion()
	if err != nil {
		return err
	}
	switch command {
	case "query":
		if !jsonOut {
			return flagparse.UsageError("usage: glade db query [--project <root>] [--env <name>|--db <path>] --json [--limit <n>] [--query-all] <soql>")
		}
		if len(positionals) != 1 {
			return flagparse.UsageError("usage: glade db query [--project <root>] [--env <name>|--db <path>] --json [--limit <n>] [--query-all] <soql>")
		}
		return writeDBQueryJSON(w, org, positionals[0], limit, limitSet, queryAll)
	case "describe":
		if !jsonOut {
			return flagparse.UsageError("usage: glade db describe [--project <root>] [--env <name>|--db <path>] --json [ObjectName]")
		}
		if len(positionals) > 1 {
			return usageErrorf("unexpected argument %q", positionals[1])
		}
		objectName := ""
		if len(positionals) == 1 {
			objectName = positionals[0]
		}
		return writeDBDescribeJSON(w, org, objectName)
	case "seed":
		if len(positionals) != 1 {
			return flagparse.UsageError("usage: glade db seed [--project <root>] [--env <name>|--db <path>] <fixture.json>")
		}
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "db seed", Label: "Opening fixture"})
		file, err := os.Open(positionals[0])
		if err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "db seed failed"})
			return err
		}
		defer file.Close()
		fixture, err := storage.ReadFixture(file)
		if err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "db seed failed"})
			return err
		}
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "db seed", Label: "Applying fixture", Current: 1, Total: 3})
		if err := fixture.ApplyAndDiscard(&org); err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "db seed failed"})
			return err
		}
		storage.EnsureDeterministicPlatformData(&org)
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "db seed", Label: "Saving database", Current: 2, Total: 3})
		if err := store.Save(org); err != nil {
			renderer.Finish(cliui.Result{OK: false, Label: "db seed failed"})
			return err
		}
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "db seed", Label: "Fixture applied", Current: 3, Total: 3})
		renderer.Finish(cliui.Result{OK: true, Label: "db seed complete"})
		return writeDBInspect(w, dbPath, org, jsonOut, schemaVersion, "")
	case "reset":
		if len(positionals) != 0 {
			return usageErrorf("unexpected argument %q", positionals[0])
		}
		storage.ResetData(&org)
		resource.ApplySavedStaticResources(&org, org.Metadata.ToolingRecords)
		if err := store.Save(org); err != nil {
			return err
		}
		return writeDBInspect(w, dbPath, org, jsonOut, schemaVersion, "")
	case "export":
		if len(positionals) != 0 {
			return usageErrorf("unexpected argument %q", positionals[0])
		}
		return storage.WriteFixture(w, storage.FixtureFromOrg(org))
	case "inspect":
		if len(positionals) != 0 {
			return usageErrorf("unexpected argument %q", positionals[0])
		}
		return writeDBInspect(w, dbPath, org, jsonOut, schemaVersion, "db inspect")
	default:
		return flagparse.UsageError(dbUsage)
	}
}

type dbUIOptions struct {
	publicDemo bool
	addr       string
	dbPath     string
	envName    string
	root       string
	readyFile  string
	open       bool
}

type dbUIReadyFile struct {
	URL             string `json:"url"`
	Addr            string `json:"addr"`
	DB              string `json:"db"`
	Project         string `json:"project"`
	Env             string `json:"env,omitempty"`
	CredentialsFile string `json:"credentialsFile,omitempty"`
}

func runDBUI(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	return runDBUIWithOpenURL(ctx, args, w, progressW, openURL)
}

func runDBUIWithOpenURL(ctx context.Context, args []string, w io.Writer, progressW io.Writer, opener func(string) error) error {
	return runDBUIWithOpenURLAndListen(ctx, args, w, progressW, opener, net.Listen)
}

func runDBUIWithOpenURLAndListen(ctx context.Context, args []string, w io.Writer, progressW io.Writer, opener func(string) error, listen func(string, string) (net.Listener, error)) (runErr error) {
	opts, err := parseDBUIOptions(args)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateServerBindAllowed(opts.addr); err != nil {
		return err
	}
	dbPath := resolveDBPath(opts.dbPath, opts.root, opts.envName)
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: cliui.ProgressAuto})
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "db ui", Label: "Opening database"})
	warn := newDBWarner(progressW)
	dbServer, err := server.NewRestartingServer(func() (*server.Server, error) {
		return startDBServerWith(w, dbPath, opts.root, warn, func(srv *server.Server) error {
			srv.PublicDemo = opts.publicDemo
			srv.RequireDBGeneration = true
			srv.JobsWait = true
			return nil
		})
	})
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "db ui failed"})
		return err
	}
	defer func() { runErr = errors.Join(runErr, dbServer.Close()) }()
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "db ui", Label: "Starting listener", Current: 1, Total: 2})
	listener, err := listen("tcp", opts.addr)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "db ui failed"})
		return err
	}
	actualAddr := listener.Addr().String()
	url := "http://" + actualAddr + "/db"
	owner, err := newListenerOwner(actualAddr, opts.publicDemo)
	if err != nil {
		_ = listener.Close()
		renderer.Finish(cliui.Result{OK: false, Label: "db ui failed"})
		return err
	}
	defer owner.close()
	openTarget, err := owner.signInURL(url)
	if err != nil {
		_ = listener.Close()
		renderer.Finish(cliui.Result{OK: false, Label: "db ui failed"})
		return err
	}
	if opts.readyFile != "" {
		if err := writeDBUIReadyFile(opts.readyFile, actualAddr, dbPath, opts.root, opts.envName, owner.file); err != nil {
			_ = listener.Close()
			renderer.Finish(cliui.Result{OK: false, Label: "db ui failed"})
			return err
		}
	}
	if opts.open {
		if err := opener(openTarget); err != nil {
			_ = listener.Close()
			renderer.Finish(cliui.Result{OK: false, Label: "db ui failed"})
			return err
		}
	}
	handler := dbUIRouteScopedHandler{next: dbServer}
	// owner.options carries AllowPublicDemo (from opts.publicDemo) and the
	// per-listener OwnerCapability.
	guarded := server.GuardHTTPAuthorityWithOptions(handler, actualAddr, owner.options, opts.addr)
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "db ui", Label: "Record manager ready", Current: 2, Total: 2})
	renderer.Finish(cliui.Result{OK: true, Label: "db ui ready"})
	printDBUIStartupSummary(w, url, actualAddr, dbPath, opts.root)
	if n, _ := dbServer.LocalJobStatus(); n != 0 {
		fmt.Fprintf(w, "delayed jobs waiting: %d. Start glade server on this database to run them.\n", n)
	}
	owner.print(w)

	return serveHTTPWithListener(ctx, listener, guarded)
}

type dbUIRouteScopedHandler struct {
	next http.Handler
}

func (h dbUIRouteScopedHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !dbUIRouteAllowed(r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	h.next.ServeHTTP(w, r)
}

func dbUIRouteAllowed(path string) bool {
	trimmed := strings.Trim(path, "/")
	if trimmed == "db" || strings.HasPrefix(trimmed, "db/") {
		return true
	}
	parts := strings.Split(trimmed, "/")
	return len(parts) >= 5 &&
		parts[0] == "services" &&
		parts[1] == "data" &&
		parts[3] == "glade" &&
		parts[4] == "db-manager"
}

func parseDBUIOptions(args []string) (dbUIOptions, error) {
	opts := dbUIOptions{addr: "127.0.0.1:0", envName: "dev", root: ".", open: true}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--db":
			value, err := takeFlagValue(args, &i, "--db requires a path")
			if err != nil {
				return opts, err
			}
			opts.dbPath = value
		case "--env":
			value, err := takeFlagValue(args, &i, "--env requires a name")
			if err != nil {
				return opts, err
			}
			if err := validateDBEnvName(value); err != nil {
				return opts, err
			}
			opts.envName = value
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return opts, err
			}
			opts.root = value
		case "--allow-public-demo":
			opts.publicDemo = true
		case "--addr":
			value, err := takeFlagValue(args, &i, "--addr requires a value")
			if err != nil {
				return opts, err
			}
			opts.addr = value
		case "--port":
			value, err := takeFlagValue(args, &i, "--port requires a value")
			if err != nil {
				return opts, err
			}
			port, err := strconv.Atoi(value)
			if err != nil || port < 0 || port > 65535 {
				return opts, flagparse.UsageError("--port requires a port number between 0 and 65535")
			}
			opts.addr = "127.0.0.1:" + value
		case "--ready-file":
			value, err := takeFlagValue(args, &i, "--ready-file requires a value")
			if err != nil {
				return opts, err
			}
			opts.readyFile = value
		case "--open":
			opts.open = true
		case "--no-open":
			opts.open = false
		case "--json", "-j":
			return opts, jsonOutputConflict("db ui")
		default:
			if strings.HasPrefix(args[i], "-") && args[i] != "-" {
				return opts, usageErrorf("unknown flag %q", args[i])
			}
			return opts, usageErrorf("unexpected argument %q", args[i])
		}
	}
	return opts, nil
}

func writeDBUIReadyFile(path, addr, dbPath, root, envName, credentialsFile string) error {
	ready := dbUIReadyFile{
		URL:             "http://" + addr + "/db",
		Addr:            addr,
		DB:              filepath.ToSlash(dbPath),
		Project:         root,
		Env:             envName,
		CredentialsFile: credentialsFile,
	}
	data, err := json.MarshalIndent(ready, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeReadyFileAtomically(path, data, 0o644, os.Rename)
}

func printDBUIStartupSummary(w io.Writer, url, addr, dbPath, root string) {
	fmt.Fprintln(w, "Glade db ui")
	fmt.Fprintf(w, "URL: %s\n", url)
	fmt.Fprintf(w, "addr: %s\n", addr)
	fmt.Fprintf(w, "project: %s\n", root)
	fmt.Fprintf(w, "db: %s\n", dbPath)
}

func resolveDBPath(dbPath, root, envName string) string {
	if dbPath != "" {
		return dbPath
	}
	return projectEnvDBPath(root, envName)
}

func projectEnvDBPath(root, envName string) string {
	if envName == "" {
		envName = "dev"
	}
	return filepath.Join(root, ".glade", "envs", envName+".sqlite")
}

func validateDBEnvName(name string) error {
	if strings.TrimSpace(name) == "" {
		return flagparse.UsageError("--env requires a name")
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return usageErrorf("invalid db environment name %q", name)
	}
	return nil
}

type dbImportOptions struct {
	TargetOrg   string
	Objects     []string
	Fields      []string
	Query       string
	Limit       int
	AllRows     bool
	Category    string
	ListObjects bool
	Positionals []string
}

func runDBImport(ctx context.Context, w io.Writer, progressW io.Writer, progressMode cliui.ProgressMode, dbPath, root string, jsonOut bool, opts dbImportOptions) error {
	if len(opts.Positionals) != 1 || opts.Positionals[0] != "sf" {
		return flagparse.UsageError("usage: glade db import sf [--target-org <alias>] [--db <path>] [--object <Object>] [--fields Id,Name] [--limit <n>] [--json]")
	}
	if opts.ListObjects {
		objects, err := orgimport.ListObjects(ctx, orgimport.CommandRunner{}, orgimport.ListObjectsOptions{TargetOrg: opts.TargetOrg, Category: opts.Category})
		if err != nil {
			return err
		}
		if jsonOut {
			payload := struct {
				TargetOrg string   `json:"targetOrg,omitempty"`
				Category  string   `json:"category"`
				Objects   []string `json:"objects"`
			}{TargetOrg: opts.TargetOrg, Category: importCategoryOrDefault(opts.Category), Objects: objects}
			enc := json.NewEncoder(w)
			enc.SetIndent("", "  ")
			return enc.Encode(payload)
		}
		for _, object := range objects {
			if _, err := fmt.Fprintln(w, object); err != nil {
				return err
			}
		}
		return nil
	}
	if dbPath == "" {
		return flagparse.UsageError("glade db import sf requires --db <path>")
	}
	renderer := cliui.NewRenderer(cliui.RendererOptions{
		Stderr: progressW,
		Mode:   progressMode,
	})
	store, org, err := openDBStoreWith(w, dbPath, root, dbOpenOptions{warn: newDBWarner(progressW)})
	if err != nil {
		return err
	}
	defer store.Close()
	schemaVersion, err := store.SchemaVersion()
	if err != nil {
		return err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "db import sf", Label: "Querying Salesforce"})
	result, err := orgimport.Import(ctx, orgimport.CommandRunner{}, orgimport.ImportOptions{
		TargetOrg: opts.TargetOrg,
		Objects:   opts.Objects,
		Fields:    opts.Fields,
		Query:     opts.Query,
		Limit:     opts.Limit,
		AllRows:   opts.AllRows,
	})
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "db import failed"})
		return err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "db import sf", Label: "Applying imported rows", Current: 1, Total: 3})
	if err := storage.ApplyFixture(&org, result.Fixture); err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "db import failed"})
		return err
	}
	storage.EnsureDeterministicPlatformData(&org)
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "db import sf", Label: "Saving database", Current: 2, Total: 3})
	if err := store.Save(org); err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "db import failed"})
		return err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "db import sf", Label: fmt.Sprintf("Imported %d records", result.Records), Current: 3, Total: 3})
	renderer.Finish(cliui.Result{OK: true, Label: "db import complete"})
	return writeDBInspect(w, dbPath, org, jsonOut, schemaVersion, "")
}

func importCategoryOrDefault(category string) string {
	if category == "" {
		return "all"
	}
	return category
}

func writeDBWizard(w io.Writer, command, dbPath, root string, jsonOut bool, positionals []string) error {
	switch command {
	case "seed":
		fixture := "fixture.json"
		if len(positionals) > 0 {
			fixture = positionals[0]
		}
		args := []string{"glade", "db", "seed", "--db", dbPath, "--project", root, "--progress"}
		if jsonOut {
			args = append(args, "--json")
		}
		args = append(args, fixture)
		fmt.Fprintln(w, "DB seed wizard")
		fmt.Fprintf(w, "  %s\n", shellCommand(args...))
		fmt.Fprintf(w, "  %s\n", shellCommand("glade", "db", "inspect", "--db", dbPath, "--project", root))
		return nil
	default:
		return flagparse.UsageError("usage: glade db seed --wizard [--project <root>] [--env <name>|--db <path>] <fixture.json>")
	}
}

// uriDrivePath drops the slash a file URI puts before a Windows drive.
func uriDrivePath(name, goos string) string {
	if goos == "windows" && len(name) >= 3 && name[0] == '/' && name[2] == ':' &&
		('a' <= name[1]|0x20 && name[1]|0x20 <= 'z') {
		return name[1:]
	}
	return name
}

// sqliteResetFile returns the file that reset may delete for a database
// argument, or "". Only an argument that is itself the file name counts:
// a path, relative or not, or a link to one. A file: URI or a query string
// is an instruction to SQLite and grants no removal.
func sqliteResetFile(dsn string) string {
	if dsn == ":memory:" || strings.HasPrefix(dsn, "file:") || strings.IndexByte(dsn, '?') >= 1 {
		return ""
	}
	return dsn
}

// sqliteDSNFile returns the filesystem file a SQLite DSN opens, or "" for an
// in-memory database. A URI DSN names its file before any query or fragment;
// a plain DSN before the driver's query split.
func sqliteDSNFile(dsn string) string {
	if storage.SQLiteMemoryVFS(dsn) {
		return ""
	}
	name, isURI := strings.CutPrefix(dsn, "file:")
	if isURI {
		name, _, _ = strings.Cut(name, "#")
		_, query, _ := strings.Cut(name, "?")
		options, _ := url.ParseQuery(query)
		if slices.Contains(options["mode"], "memory") {
			return ""
		}
	}
	if query := strings.IndexByte(name, '?'); query >= 0 && (isURI || query >= 1) {
		name = name[:query]
	}
	if isURI {
		if rest, ok := strings.CutPrefix(name, "//"); ok {
			// file://host/path: only an empty or localhost authority is local.
			slash := strings.IndexByte(rest, '/')
			if slash < 0 || (slash > 0 && rest[:slash] != "localhost") {
				return ""
			}
			name = rest[slash:]
		}
		if unescaped, err := url.PathUnescape(name); err == nil {
			name = unescaped
		}
		name = uriDrivePath(name, runtime.GOOS)
	}
	if name == "" || name == ":memory:" {
		return ""
	}
	return name
}

func sqliteDBNeedsInitialization(dsn string) bool {
	file := sqliteDSNFile(dsn)
	if file == "" {
		return false
	}
	info, err := os.Stat(file)
	return errors.Is(err, os.ErrNotExist) || (err == nil && info.Mode().IsRegular() && info.Size() == 0)
}

var (
	dbOpenAfterLoadHookMu sync.RWMutex
	// dbOpenAfterLoadHook lets tests commit another open's writes between
	// the saved-state read and the project binding check.
	dbOpenAfterLoadHook func()
)

func setDBOpenAfterLoadHookForTesting(hook func()) func() {
	dbOpenAfterLoadHookMu.Lock()
	previous := dbOpenAfterLoadHook
	dbOpenAfterLoadHook = hook
	dbOpenAfterLoadHookMu.Unlock()
	return func() {
		dbOpenAfterLoadHookMu.Lock()
		dbOpenAfterLoadHook = previous
		dbOpenAfterLoadHookMu.Unlock()
	}
}

// openDBStore opens the database a command reads or writes. The database
// file is not the command's response, so a JSON command whose stdout is that
// file is refused before SQLite opens it.
func openDBStore(w io.Writer, path, root string) (*storage.SQLiteStore, storage.OrgState, error) {
	return openDBStoreWith(w, path, root, dbOpenOptions{})
}

// dbOpenOptions says what a command does with a database.
type dbOpenOptions struct {
	// reading is set for a command that saves nothing. Changed definitions of
	// the project count in the returned org only.
	reading bool
	// warn says why the database keeps older definitions.
	warn *dbWarner
}

func openDBStoreWith(w io.Writer, path, root string, options dbOpenOptions) (*storage.SQLiteStore, storage.OrgState, error) {
	return openDBStoreWithLoad(w, path, root, (*storage.SQLiteStore).LoadWithProjectBinding, nil, options)
}

// openDBStoreWithLoad opens the database a command reads or writes. The database
// file is not the command's response, so a JSON command whose stdout is that
// file is refused before SQLite opens it.
type openedDBProject struct {
	project                 project.Project
	org                     storage.OrgState
	unprojectedProcessRules map[string][]storage.FlowRule
	// keptDefinitions says why the database keeps older definitions.
	keptDefinitions error
	// fault is a part of the project that did not load.
	fault error
}

func openDBStoreWithLoad(w io.Writer, path, root string, load func(*storage.SQLiteStore) (storage.OrgState, storage.ProjectBinding, bool, error), openedProject *openedDBProject, options dbOpenOptions) (*storage.SQLiteStore, storage.OrgState, error) {
	if openedProject == nil {
		openedProject = &openedDBProject{}
	}
	filePath := sqliteDSNFile(path)
	if err := rejectCommandJSONArtifactDestinations(w, cliArtifactDestination{Name: "--db", Path: filePath}); err != nil {
		return nil, storage.OrgState{}, err
	}
	if dir := filepath.Dir(filePath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, storage.OrgState{}, err
		}
	}
	// SQLite otherwise creates files with mode 0644. Restrict new filesystem
	// databases without changing existing files or SQLite's special DSNs.
	if filePath != "" && !strings.HasPrefix(path, "file:") {
		file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			if err := file.Close(); err != nil {
				return nil, storage.OrgState{}, err
			}
		} else if !errors.Is(err, os.ErrExist) {
			return nil, storage.OrgState{}, err
		}
	}
	store, err := storage.OpenSQLite(path)
	if err != nil {
		return nil, storage.OrgState{}, err
	}
	org, storedBinding, bound, err := load(store)
	if err != nil {
		_ = store.Close()
		return nil, storage.OrgState{}, err
	}
	dbOpenAfterLoadHookMu.RLock()
	afterLoad := dbOpenAfterLoadHook
	dbOpenAfterLoadHookMu.RUnlock()
	if afterLoad != nil {
		afterLoad()
	}
	projectOrg, binding, hasBinding, err := loadDBProject(root, len(org.Objects) == 0, nil)
	if err != nil {
		_ = store.Close()
		return nil, storage.OrgState{}, err
	}
	if hasBinding {
		if len(org.Objects) > 0 {
			if bound && storedBinding.ProjectRoot != "" && !sameCleanPath(storedBinding.ProjectRoot, binding.ProjectRoot) {
				_ = store.Close()
				return nil, storage.OrgState{}, dbProjectMismatchError(path, root, storedBinding)
			}
		}
		if len(org.Objects) > 0 && !boundProjectIdentityMatches(binding.ProjectRoot, org) {
			_ = store.Close()
			return nil, storage.OrgState{}, flowProjectIdentityError(path)
		}
		markProjectFlowSources(&projectOrg)
	} else if len(org.Objects) > 0 {
		if (!bound || storedBinding.ProjectRoot == "") && legacyOrgHasFileBackedFlow(org, false) {
			_ = store.Close()
			return nil, storage.OrgState{}, flowProjectIdentityError(path)
		}
		if bound && storedBinding.ProjectRoot != "" {
			if org.Metadata.ProjectFlowRootID == "" {
				_ = store.Close()
				return nil, storage.OrgState{}, flowProjectIdentityError(path)
			}
			if org.Metadata.ProjectFlowOwnershipVersion == 0 {
				_ = store.Close()
				return nil, storage.OrgState{}, flowProjectIdentityError(path)
			}
			// A missing directory must not be treated as an empty project.
			// When it is available, always refresh so new Flows are found
			// even after the previous last project Flow was removed.
			info, statErr := os.Stat(storedBinding.ProjectRoot)
			if statErr != nil || !info.IsDir() {
				if legacyOrgHasFileBackedFlow(org, true) {
					_ = store.Close()
					return nil, storage.OrgState{}, fmt.Errorf("cannot load bound project to refresh Flow metadata")
				}
			} else {
				root = storedBinding.ProjectRoot
				projectOrg, binding, hasBinding, err = projectOrgAndDBBinding(root)
				if err != nil {
					_ = store.Close()
					var rejected *apextest.PersonRecordTypeReferenceError
					var parentMissing *apextest.RecordTypeParentObjectError
					if errors.As(err, &rejected) || errors.As(err, &parentMissing) {
						return nil, storage.OrgState{}, err
					}
					return nil, storage.OrgState{}, fmt.Errorf("cannot load bound project to refresh Flow metadata: %w", err)
				}
				if !hasBinding {
					_ = store.Close()
					return nil, storage.OrgState{}, fmt.Errorf("cannot load bound project to refresh Flow metadata")
				}
				if !boundProjectIdentityMatches(binding.ProjectRoot, org) {
					_ = store.Close()
					return nil, storage.OrgState{}, flowProjectIdentityError(path)
				}
				markProjectFlowSources(&projectOrg)
			}
		}
	}
	storedDomainURL := org.DomainURL
	if len(org.Objects) == 0 {
		org = projectOrg
		if storedDomainURL != "" {
			org.DomainURL = storedDomainURL
		}
		storage.EnsureDeterministicPlatformData(&org)
		if hasBinding {
			// A file-backed Flow and its source identity must become visible
			// together, including if initialization is interrupted.
			org, err = store.RefreshProjectBinding(binding, func(current storage.OrgState, _ storage.ProjectBinding, _ bool) (storage.OrgState, bool, error) {
				if len(current.Objects) != 0 {
					return current, false, errors.New("database was initialized concurrently; retry the command")
				}
				if current.DomainURL != "" {
					org.DomainURL = current.DomainURL
				}
				return org, true, nil
			})
		} else {
			err = store.Save(org)
		}
		if err != nil {
			_ = store.Close()
			return nil, storage.OrgState{}, err
		}
		if hasBinding {
			opened := openedDBProject{fault: binding.LoadFault}
			org, err = settleOpenedDB(store.Save, root, org, projectOrg, opened, openedProject)
			if err != nil {
				_ = store.Close()
				return nil, storage.OrgState{}, err
			}
		}
	} else if hasBinding {
		org, err = refreshOpenedDB(store, path, root, org, projectOrg, storedBinding, bound, binding, openedProject, options.reading)
		if err != nil {
			_ = store.Close()
			return nil, storage.OrgState{}, err
		}
		options.warn.kept(path, openedProject.keptDefinitions)
	}
	if hasBinding && openedProject.keptDefinitions == nil {
		// Nothing older is there to keep, so a part of the project is missing.
		options.warn.lacks(path, openedProject.fault)
	}
	return store, org, nil
}

// refreshOpenedDB brings a loaded database to its project. Opening a database
// and reloading the project of a running server both end here, so they answer
// the same.
func refreshOpenedDB(store *storage.SQLiteStore, path, root string, org, projectOrg storage.OrgState, storedBinding storage.ProjectBinding, bound bool, binding storage.ProjectBinding, openedProject *openedDBProject, reading bool) (storage.OrgState, error) {
	if org.Metadata.ProjectFlowOwnershipVersion == 0 {
		return storage.OrgState{}, flowProjectIdentityError(path)
	}
	fault, _ := errors.AsType[*projectFault](binding.LoadFault)
	if fault != nil {
		if reason := fault.blocks(org, projectOrg); reason != nil {
			// Everything stays as it was saved, also flows and subscribers.
			currentProject, err := project.Load(root)
			if err != nil {
				return storage.OrgState{}, err
			}
			if openedProject != nil {
				*openedProject = openedDBProject{project: currentProject, org: projectOrg, keptDefinitions: reason}
			}
			return org, nil
		}
	}
	state, err := validateDBProjectBinding(store, path, root, storedBinding, bound, binding, org, projectOrg, reading)
	if err != nil {
		return storage.OrgState{}, err
	}
	opened := openedDBProject{keptDefinitions: state.kept}
	if fault != nil {
		opened.fault = fault
	}
	if state.memoryOnly {
		org, _, opened.unprojectedProcessRules = refreshDBProjectFlows(state.org, projectOrg)
		keep := func(storage.OrgState) error { return nil }
		return settleOpenedDB(keep, root, org, projectOrg, opened, openedProject)
	}
	org, opened.unprojectedProcessRules, err = refreshBoundDBFlows(store, path, root, state.binding, state.org, projectOrg)
	if err != nil {
		return storage.OrgState{}, err
	}
	return settleOpenedDB(store.Save, root, org, projectOrg, opened, openedProject)
}

// settleOpenedDB applies the project settings that count on every open.
func settleOpenedDB(save func(storage.OrgState) error, root string, org, projectOrg storage.OrgState, opened openedDBProject, openedProject *openedDBProject) (storage.OrgState, error) {
	// Seed old saved orgs only when they have no explicit canonical origin.
	if org.DomainURL == "" && projectOrg.DomainURL != "" {
		org.DomainURL = projectOrg.DomainURL
		if err := save(org); err != nil {
			return storage.OrgState{}, err
		}
	}
	// The current project setting controls each open, including both
	// directions of a configuration change.
	settingChanged := org.StandardDuplicateRules != projectOrg.StandardDuplicateRules
	org.StandardDuplicateRules = projectOrg.StandardDuplicateRules
	// A legacy saved rule has no origin marker. Project metadata is the
	// authority when it defines a rule, even if it resembles a seed.
	for name, source := range projectOrg.Objects {
		target, ok := org.Objects[name]
		if !ok {
			continue
		}
		for _, rule := range source.Definition.DuplicateRules {
			if rule.Seeded {
				continue
			}
			found := false
			for i, existing := range target.Definition.DuplicateRules {
				if strings.EqualFold(existing.Name, rule.Name) && strings.EqualFold(existing.Subtype, rule.Subtype) {
					target.Definition.DuplicateRules[i] = rule
					found = true
					break
				}
			}
			if !found {
				target.Definition.DuplicateRules = append(target.Definition.DuplicateRules, rule)
			}
		}
		org.Objects[name] = target
	}
	if settingChanged {
		if err := save(org); err != nil {
			return storage.OrgState{}, err
		}
	}
	storage.MarkProjectMetadata(&org, projectOrg)
	resource.SyncProjectEventSubscribers(&org, &projectOrg)
	// Completeness is query policy. Refresh it even when the fields
	// themselves still match the saved schema fingerprint.
	for name, target := range org.Objects {
		complete := projectOrg.Objects[name].Definition.CompleteFieldSnapshot
		if target.Definition.CompleteFieldSnapshot != complete {
			target.Definition.CompleteFieldSnapshot = complete
			org.Objects[name] = target
		}
	}
	// Hierarchy grants are org configuration, not part of the structural
	// schema fingerprint. Reapply them even when the saved schema matches.
	var hierarchyObjects []string
	for name, state := range projectOrg.Objects {
		if state.Definition.Metadata["gladeHierarchyAccess"] == "true" {
			hierarchyObjects = append(hierarchyObjects, name)
		}
	}
	resource.ApplyHierarchyAccessObjects(&org, hierarchyObjects)
	currentProject, err := project.Load(root)
	if err != nil {
		return storage.OrgState{}, err
	}
	if err := resource.RefreshProjectOwnerSharingRules(&org, currentProject); err != nil {
		return storage.OrgState{}, err
	}
	if openedProject != nil {
		opened.project, opened.org = currentProject, projectOrg
		*openedProject = opened
	}
	return org, nil
}

// Mark rules loaded from the bound project so that ownership survives a later
// removal or retargeting of an external metadata root.
func markProjectFlowSources(org *storage.OrgState) {
	org.Metadata.ProjectFlowOwnershipVersion = 1
	mark := func(rules []storage.FlowRule) {
		for i := range rules {
			if rules[i].File != "" {
				rules[i].ProjectSourceOwned = true
			}
		}
	}
	for name, object := range org.Objects {
		mark(object.Definition.FlowRules)
		org.Objects[name] = object
	}
	mark(org.Metadata.Flows)
	mark(org.Metadata.FlowDeclarations)
}

// localProjectRootID returns a stable local filesystem identity where the
// platform exposes device and inode numbers. It contains no project content.
func localProjectRootID(root string) string {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() || info.Sys() == nil {
		return ""
	}
	value := reflect.Indirect(reflect.ValueOf(info.Sys()))
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return ""
	}
	number := func(name string) string {
		field := value.FieldByName(name)
		if !field.IsValid() {
			return ""
		}
		switch field.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return strconv.FormatInt(field.Int(), 10)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return strconv.FormatUint(field.Uint(), 10)
		default:
			return ""
		}
	}
	device, inode := number("Dev"), number("Ino")
	if device == "" || inode == "" {
		return ""
	}
	return device + ":" + inode
}

// A stored identity is required: source similarity cannot prove ownership.
func boundProjectIdentityMatches(root string, org storage.OrgState) bool {
	return org.Metadata.ProjectFlowRootID != "" && localProjectRootID(root) == org.Metadata.ProjectFlowRootID
}

func flowProjectIdentityError(path string) error {
	return fmt.Errorf("cannot identify bound project to refresh Flow metadata; rebuild the database: move %s aside and rerun the command with the project and database paths (existing data will not be retained)", path)
}

// legacyOrgHasFileBackedFlow detects ambiguous legacy sources or tagged
// project sources before a bound database opens without its project.
func legacyOrgHasFileBackedFlow(org storage.OrgState, projectOnly bool) bool {
	hasFile := func(rules []storage.FlowRule) bool {
		for _, rule := range rules {
			if projectOnly && !rule.ProjectSourceOwned {
				continue
			}
			// A startable background orchestration runs no record
			// automation, so a stale one cannot change stored data and
			// must not require the project to reopen a database. Other
			// Orchestrator sources keep their merge-base effect.
			if startableOrchestrationRule(rule) {
				continue
			}
			file := strings.ToLower(strings.TrimSpace(rule.File))
			if strings.HasSuffix(file, ".flow") || strings.HasSuffix(file, ".flow-meta.xml") {
				return true
			}
		}
		return false
	}
	for _, object := range org.Objects {
		if hasFile(object.Definition.FlowRules) {
			return true
		}
	}
	return hasFile(org.Metadata.Flows) || hasFile(org.Metadata.FlowDeclarations)
}

// startableOrchestrationRule reports the FlowRule that registers a
// background orchestration for Flow.Interview; every step it has is one.
func startableOrchestrationRule(rule storage.FlowRule) bool {
	if rule.ProcessType != "Orchestrator" || len(rule.Steps) == 0 {
		return false
	}
	for _, step := range rule.Steps {
		if step.Kind != "backgroundOrchestration" {
			return false
		}
	}
	return true
}

func refreshBoundDBFlows(store *storage.SQLiteStore, path, root string, binding storage.ProjectBinding, org, projectOrg storage.OrgState) (storage.OrgState, map[string][]storage.FlowRule, error) {
	projected, changed, unprojected := refreshDBProjectFlows(org, projectOrg)
	if !changed {
		return org, nil, nil
	}
	if unprojected == nil {
		// A loaded rule can differ from the saved one in memory only. Do not
		// commit then: servers beside this process start again after a commit.
		return projected, nil, store.SaveIfChanged(projected)
	}
	refreshed, err := store.RefreshProjectBinding(binding, func(current storage.OrgState, saved storage.ProjectBinding, bound bool) (storage.OrgState, bool, error) {
		schemaChanged, featuresChanged := dbProjectBindingChanges(saved, binding, current, projectOrg)
		if !bound || !sameCleanPath(saved.ProjectRoot, binding.ProjectRoot) || schemaChanged || featuresChanged {
			return current, false, dbProjectMismatchError(path, root, saved)
		}
		if current.Metadata.ProjectFlowOwnershipVersion == 0 || !boundProjectIdentityMatches(binding.ProjectRoot, current) {
			return current, false, flowProjectIdentityError(path)
		}
		updated, changed, _ := refreshDBProjectFlows(current, projectOrg)
		return updated, changed, nil
	})
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == sqlite3.SQLITE_READONLY {
		return projected, unprojected, nil
	}
	return refreshed, nil, err
}

// Reconcile the shared catalog and retain the persisted rules when only
// Process Builder registration changed. A read-only open uses those rules
// when checking whether the runtime transaction needs to write.
func refreshDBProjectFlows(org, projectOrg storage.OrgState) (storage.OrgState, bool, map[string][]storage.FlowRule) {
	changed := false
	registrationOnly := true
	var unprojected map[string][]storage.FlowRule
	for name, current := range org.Objects {
		source := projectOrg.Objects[name]
		old := current.Definition.FlowRules
		rules := reconcileDBFlowRules(old, source.Definition.FlowRules)
		if reflect.DeepEqual(old, rules) {
			continue
		}
		sameSaved := slices.EqualFunc(old, rules, sameSavedFlowRule)
		if sameSaved && slices.ContainsFunc(rules, func(rule storage.FlowRule) bool {
			return rule.ProcessRegistrationOrder != 0
		}) {
			continue
		}
		if !changed {
			org.Objects = maps.Clone(org.Objects)
			changed = true
		}
		if !sameSaved {
			if slices.EqualFunc(old, rules, func(saved, loaded storage.FlowRule) bool {
				loaded.ProcessRegistrationOrder = saved.ProcessRegistrationOrder
				return sameSavedFlowRule(saved, loaded)
			}) {
				if unprojected == nil {
					unprojected = make(map[string][]storage.FlowRule)
				}
				unprojected[name] = old
			} else {
				registrationOnly = false
			}
		}
		current.Definition.FlowRules = rules
		org.Objects[name] = current
	}
	flows := reconcileDBFlowRules(org.Metadata.Flows, projectOrg.Metadata.Flows)
	declarations := reconcileDBFlowRules(org.Metadata.FlowDeclarations, projectOrg.Metadata.FlowDeclarations)
	if !reflect.DeepEqual(org.Metadata.Flows, flows) || !reflect.DeepEqual(org.Metadata.FlowDeclarations, declarations) {
		registrationOnly = registrationOnly && slices.EqualFunc(org.Metadata.Flows, flows, sameSavedFlowRule) &&
			slices.EqualFunc(org.Metadata.FlowDeclarations, declarations, sameSavedFlowRule)
		org.Metadata.Flows, org.Metadata.FlowDeclarations = flows, declarations
		changed = true
	}
	if org.Metadata.ProjectFlowRootID == "" && projectOrg.Metadata.ProjectFlowRootID != "" {
		org.Metadata.ProjectFlowRootID = projectOrg.Metadata.ProjectFlowRootID
		changed, registrationOnly = true, false
	}
	// The closed statuses of the project's value set, which an older
	// database does not hold.
	if !slices.Equal(org.Metadata.CaseClosedStatuses, projectOrg.Metadata.CaseClosedStatuses) {
		org.Metadata.CaseClosedStatuses = projectOrg.Metadata.CaseClosedStatuses
		changed = true
	}
	if !slices.Equal(org.Metadata.StatusValues, projectOrg.Metadata.StatusValues) {
		org.Metadata.StatusValues = projectOrg.Metadata.StatusValues
		changed = true
	}
	if !registrationOnly {
		unprojected = nil
	}
	return org, changed, unprojected
}

// A loaded definition can omit empty fields the project compiler populated.
func sameSavedFlowRule(left, right storage.FlowRule) bool {
	if reflect.DeepEqual(left, right) {
		return true
	}
	saved, savedErr := json.Marshal(left)
	loaded, loadedErr := json.Marshal(right)
	return savedErr == nil && loadedErr == nil && bytes.Equal(saved, loaded)
}

func reconcileDBFlowRules(existing, source []storage.FlowRule) []storage.FlowRule {
	out := make([]storage.FlowRule, 0, len(existing)+len(source))
	used := make([]bool, len(source))
	for _, old := range existing {
		match := -1
		for i, rule := range source {
			if strings.EqualFold(old.Name, rule.Name) {
				match = i
				break
			}
		}
		if match >= 0 {
			if !used[match] {
				out = append(out, source[match])
				used[match] = true
			}
			continue
		}
		if !old.ProjectSourceOwned {
			out = append(out, old)
		}
	}
	for i, rule := range source {
		if !used[i] {
			out = append(out, rule)
		}
	}
	if len(out) == 0 && existing == nil {
		out = nil
	}
	return out
}

// projectFlowSourceOwner identifies source rules using the same local package
// and extra-metadata roots that the project loader scans. Runtime-only rules
// without a source path stay outside this ownership boundary.
func projectFlowSourceOwner(root string) (func(storage.FlowRule) bool, error) {
	projectRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var externalRoots []string
	loaded := false
	within := func(root, file string) bool {
		rel, err := filepath.Rel(root, file)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	return func(rule storage.FlowRule) bool {
		if rule.ProjectSourceOwned {
			return true
		}
		file := strings.TrimSpace(rule.File)
		lower := strings.ToLower(file)
		if file == "" || !(strings.HasSuffix(lower, ".flow-meta.xml") || strings.HasSuffix(lower, ".flow")) {
			return false
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(projectRoot, file)
		}
		file = filepath.Clean(file)
		if within(projectRoot, file) {
			return true
		}
		if !loaded {
			loaded = true
			if p, err := project.Load(projectRoot); err == nil {
				externalRoots = append(externalRoots, p.PackageRoots()...)
				externalRoots = append(externalRoots, p.ExtraMetadataDirs...)
			}
		}
		for _, sourceRoot := range externalRoots {
			if within(sourceRoot, file) {
				return true
			}
		}
		return false
	}, nil
}

func projectOrgAndDBBinding(root string) (storage.OrgState, storage.ProjectBinding, bool, error) {
	return loadDBProject(root, false, nil)
}

func loadDBProject(root string, initialize bool, loadedProject *project.Project) (storage.OrgState, storage.ProjectBinding, bool, error) {
	if _, err := project.OrgDomainURL(root); err != nil {
		return storage.OrgState{}, storage.ProjectBinding{}, false, err
	}
	looseSources := root == "." && !currentDirIsGladeProjectRoot()
	if looseSources && !initialize {
		return storage.OrgState{}, storage.ProjectBinding{}, false, nil
	}
	p, index, err := loadProjectIndex(root)
	if err != nil {
		if root == "." {
			if initialize {
				return storageBaseline(), storage.ProjectBinding{}, false, nil
			}
			return storage.OrgState{}, storage.ProjectBinding{}, false, nil
		}
		return storage.OrgState{}, storage.ProjectBinding{}, false, err
	}
	org, fault, err := dbProjectOrg(root, p, index)
	if err != nil {
		// A new database cannot be made without the broken file. One that has
		// records opens with what it holds.
		broken := brokenProjectFile(p)
		if broken == nil {
			broken = findBrokenFile(p, true, nil)
		}
		if initialize || broken == nil {
			return storage.OrgState{}, storage.ProjectBinding{}, false, err
		}
		org, fault = storage.NewOrgState(), &projectFault{message: broken.message, whole: true}
	}
	if loadedProject != nil {
		*loadedProject = p
	}
	// New standalone databases can discover loose metadata in the current
	// directory. Persist its binding when the saved Flows depend on those
	// files so future opens can verify and refresh them.
	if looseSources && !legacyOrgHasFileBackedFlow(org, false) {
		return org, storage.ProjectBinding{}, false, nil
	}
	binding, err := bindDBProject(root, p, index, &org, fault)
	if err != nil {
		return storage.OrgState{}, storage.ProjectBinding{}, false, err
	}
	return org, binding, true, nil
}

// dbProjectOrg builds the project's org for a database, with the first part of
// the project that did not load.
func dbProjectOrg(root string, p project.Project, index typesys.Index) (storage.OrgState, *projectFault, error) {
	var fault *projectFault
	// The search runs beside the load, which takes longer.
	skipped := make(chan *projectFault, 1)
	go func() { skipped <- skippedProjectFile(p) }()
	org, err := buildExecOrgStateWithRules(root, p, withRecordFiles(p.Root, index), nil, false, true, func(rules automation.Index, err error) {
		fault = findProjectFault(p, index, rules, err)
	})
	if broken := <-skipped; broken != nil && (fault == nil || fault.dependency) {
		fault = broken
	}
	return org, fault, err
}

// bindDBProject identifies the project that org was built from, so that a
// later open can tell what changed.
func bindDBProject(root string, p project.Project, index typesys.Index, org *storage.OrgState, fault *projectFault) (storage.ProjectBinding, error) {
	fingerprint, err := storage.SchemaFingerprint(*org)
	if err != nil {
		return storage.ProjectBinding{}, err
	}
	names := make([]string, 0, len(index.Objects))
	for _, object := range index.Objects {
		names = append(names, object.Name)
	}
	definitions, err := storage.ProjectDefinitionFingerprint(*org, names)
	if err != nil {
		return storage.ProjectBinding{}, err
	}
	projectRoot := p.Root
	if projectRoot == "" {
		projectRoot = root
	}
	if abs, err := filepath.Abs(projectRoot); err == nil {
		projectRoot = abs
	}
	org.Metadata.ProjectFlowRootID = localProjectRootID(projectRoot)
	var loadFault error
	if fault != nil {
		loadFault = fault
	}
	return storage.ProjectBinding{
		LoadFault:             loadFault,
		ProjectRoot:           filepath.Clean(projectRoot),
		SchemaFingerprint:     fingerprint,
		DefinitionFingerprint: definitions,
		SourceAPIVersion:      p.SourceAPIVersion,
		Namespace:             org.Namespace,
		ProjectFeatures:       slices.Clone(org.Features),
		CustomAppCount:        len(org.Objects["CustomApplication"].Records),
	}, nil
}

// dbProjectState is a database org that follows its project.
type dbProjectState struct {
	org storage.OrgState
	// binding is what the database now says about its project.
	binding storage.ProjectBinding
	// memoryOnly is set when the database still has the older definitions.
	memoryOnly bool
	// kept says why the org has the older definitions too.
	kept error
}

// stored and ok must come from the snapshot that loaded org. Definitions are
// no reason to refuse a database that opened before: if only they differ and
// cannot be refreshed, it opens with the ones it has. A reading command
// refreshes them in memory.
func validateDBProjectBinding(store *storage.SQLiteStore, dbPath, root string, stored storage.ProjectBinding, ok bool, expected storage.ProjectBinding, org, projectOrg storage.OrgState, reading bool) (dbProjectState, error) {
	if stored.ProjectRoot != "" && !sameCleanPath(stored.ProjectRoot, expected.ProjectRoot) {
		return dbProjectState{org: org}, dbProjectMismatchError(dbPath, root, stored)
	}
	schemaChanged, featuresChanged := dbProjectBindingChanges(stored, expected, org, projectOrg)
	definitionsChanged := dbProjectDefinitionsChanged(stored, expected)
	otherChanged := !ok || schemaChanged || featuresChanged || !org.SameSourceNamespaces(projectOrg) || !projectSiteChanges(org, projectOrg).empty() ||
		len(dbProjectApplicationDeclarationChanges(org, projectOrg)) != 0 ||
		len(dbProjectDeploymentOrdinalChanges(org, projectOrg)) != 0
	current := dbProjectState{org: org, binding: stored}
	if definitionsChanged && !otherChanged && reading {
		refreshed, err := reconcileDBProjectBinding(dbPath, root, stored, expected, org.Clone(), projectOrg, false, false, true)
		if err != nil {
			current.kept = err
		} else {
			refreshed.CopySourceNamespaces(projectOrg)
			current.org, current.memoryOnly = refreshed, true
		}
	} else if definitionsChanged || otherChanged {
		var kept error
		refresh := func(current storage.OrgState, saved storage.ProjectBinding, bound bool) (storage.OrgState, bool, error) {
			var schemaChanged, featuresChanged, definitionsChanged bool
			if bound {
				if saved.ProjectRoot == "" || !sameCleanPath(saved.ProjectRoot, expected.ProjectRoot) {
					return current, false, dbProjectMismatchError(dbPath, root, saved)
				}
				schemaChanged, featuresChanged = dbProjectBindingChanges(saved, expected, current, projectOrg)
				definitionsChanged = dbProjectDefinitionsChanged(saved, expected)
			} else {
				if current.Metadata.ProjectFlowOwnershipVersion == 0 || !boundProjectIdentityMatches(expected.ProjectRoot, current) {
					return current, false, flowProjectIdentityError(dbPath)
				}
				actualFingerprint, err := storage.SchemaFingerprint(current)
				if err != nil {
					return current, false, err
				}
				if actualFingerprint != expected.SchemaFingerprint {
					return current, false, dbProjectMismatchError(dbPath, root, saved)
				}
			}
			// Compare against the saved rows. A schema refresh carries project
			// seeded Sites whose guest records it replaces with the saved ones.
			siteChanges := projectSiteChanges(current, projectOrg)
			if schemaChanged || featuresChanged || definitionsChanged {
				refreshed, err := reconcileDBProjectBinding(dbPath, root, saved, expected, current, projectOrg, schemaChanged, featuresChanged, definitionsChanged)
				switch {
				case err == nil:
					current = refreshed
				case schemaChanged || featuresChanged:
					return current, false, err
				default:
					// Earlier releases opened such a database and said nothing.
					// Leave its records and try again at the next open.
					kept, definitionsChanged = err, false
					expected.DefinitionFingerprint = saved.DefinitionFingerprint
				}
			}
			declarations := dbProjectApplicationDeclarationChanges(current, projectOrg)
			for name, definition := range declarations {
				object := current.Objects[name]
				object.Definition = definition
				current.Objects[name] = object
			}
			ordinals := dbProjectDeploymentOrdinalChanges(current, projectOrg)
			for name, ordinal := range ordinals {
				object := current.Objects[name]
				object.Definition.DeploymentOrdinal = ordinal
				current.Objects[name] = object
			}
			if len(declarations) != 0 || len(ordinals) != 0 {
				current.ClearRuntimeSchemaStamp()
			}
			for _, site := range siteChanges.additions {
				syncActivity, repair := siteChanges.repairs[strings.ToLower(site.Fields["Name"].String)]
				userID := storage.SeedProjectVisualforceSite(&current, site.Fields["Name"].String, site.Fields["MasterLabel"].String,
					site.Fields["UrlPathPrefix"].String, site.Fields["IsActive"].Boolean, repair, &projectOrg, site.Fields["GuestUserId"].ID)
				if syncActivity {
					siteChanges.setActivity("User", userID, current.Objects["User"].Records[userID], site.Fields["IsActive"])
				}
			}
			for objectName, changes := range siteChanges.activity {
				object, _ := storage.EnsureMutableObjectRecords(&current, objectName)
				for id, active := range changes {
					record := object.Records[id].Clone()
					record.Fields["IsActive"] = active
					delete(record.ExplicitNulls, "IsActive")
					object.PutRecord(id, record)
				}
				current.Objects[objectName] = *object
				storage.RebuildObjectIndexes(&current, objectName)
			}
			for _, guest := range siteChanges.guests {
				storage.RepairSiteGuestSetup(&current, guest.userID, guest.site.Fields["MasterLabel"].String, &projectOrg, guest.site.Fields["GuestUserId"].ID)
			}
			if len(siteChanges.additions) != 0 || len(siteChanges.guests) != 0 {
				storage.RebuildIndexes(&current)
			}
			namespacesChanged := !current.SameSourceNamespaces(projectOrg)
			current.CopySourceNamespaces(projectOrg)
			return current, namespacesChanged || schemaChanged || featuresChanged || definitionsChanged || !siteChanges.empty() || len(declarations) != 0 || len(ordinals) != 0, nil
		}
		refreshed, err := store.RefreshProject(&expected, refresh)
		if err == nil {
			return dbProjectState{org: refreshed, binding: expected, kept: kept}, nil
		}
		var sqliteErr *sqlite.Error
		if otherChanged || !errors.As(err, &sqliteErr) {
			return dbProjectState{org: refreshed}, err
		}
		// The transaction left the database as it was.
		current.kept = err
	}
	if stored.ProjectRoot != "" && stored.SchemaFingerprint == expected.SchemaFingerprint &&
		(stored.ProjectFeatures == nil || (!stored.HasCustomAppCount && expected.CustomAppCount > 0)) {
		return current, store.BackfillProjectFeatures(expected)
	}
	return current, nil
}

// dbProjectDefinitionsChanged reports a change that the structural fingerprint
// does not see. A database of an earlier release has no value to compare.
func dbProjectDefinitionsChanged(stored, expected storage.ProjectBinding) bool {
	return expected.DefinitionFingerprint != "" && stored.DefinitionFingerprint != expected.DefinitionFingerprint
}

// Deployment order is project metadata outside the structural schema fingerprint.
func dbProjectDeploymentOrdinalChanges(org, projectOrg storage.OrgState) map[string]int {
	var changes map[string]int
	for name, source := range projectOrg.Objects {
		ordinal := source.Definition.DeploymentOrdinal
		if ordinal == 0 {
			continue
		}
		if current, ok := org.Objects[name]; ok && current.Definition.DeploymentOrdinal != ordinal {
			if changes == nil {
				changes = make(map[string]int)
			}
			changes[name] = ordinal
		}
	}
	return changes
}

// A catalog-equivalent declaration can change availability without changing
// the structural schema fingerprint or any saved rows.
func dbProjectApplicationDeclarationChanges(org, projectOrg storage.OrgState) map[string]storage.ObjectDefinition {
	const name = dbApplicationObject
	object, exists := org.Objects[name]
	if !exists {
		return nil
	}
	definition, changed := object.Definition.WithProjectSchemaProvenance(projectOrg.Objects[name].Definition)
	if !changed {
		return nil
	}
	return map[string]storage.ObjectDefinition{name: definition}
}

// Storage keeps the application under this one key however a project or an
// older database spelled it.
const dbApplicationObject = "BusinessLicenseApplication"

type projectSiteRefresh struct {
	activity  map[string]map[storage.ID]storage.Value
	additions []storage.Record
	guests    []siteGuestPermissionSeed
	repairs   map[string]bool // Broken guest links by Site name; the value requests an activity update.
}

type siteGuestPermissionSeed struct {
	userID storage.ID
	site   storage.Record
}

func (r projectSiteRefresh) empty() bool {
	return len(r.activity) == 0 && len(r.additions) == 0 && len(r.guests) == 0
}

func (r *projectSiteRefresh) setActivity(objectName string, id storage.ID, record storage.Record, active storage.Value) {
	if stored, ok := record.GetField("IsActive"); ok && !record.HasExplicitNull("IsActive") &&
		stored.Kind == storage.ValueBoolean && stored.Boolean == active.Boolean {
		return
	}
	if r.activity == nil {
		r.activity = make(map[string]map[storage.ID]storage.Value)
	}
	if r.activity[objectName] == nil {
		r.activity[objectName] = make(map[storage.ID]storage.Value)
	}
	r.activity[objectName][id] = active
}

// Match deployed Visualforce Sites by metadata name and follow each saved
// record's guest link. A project seed can have different record IDs.
func projectSiteChanges(org, projectOrg storage.OrgState) projectSiteRefresh {
	var refresh projectSiteRefresh
	projectSites := make(map[string]storage.Record)
	for _, site := range projectOrg.Objects["Site"].Records {
		if site.Fields["SiteType"].String == "Visualforce" {
			projectSites[strings.ToLower(site.Fields["Name"].String)] = site
		}
	}
	if len(projectSites) == 0 {
		return refresh
	}
	// Resolve shared legacy links before synchronizing activity. A Site
	// outside this project keeps its guest. A login can be edited to match
	// a new Site, so use the original email and profile to break ties.
	type claim struct {
		siteID   storage.ID
		priority int
	}
	owners := make(map[storage.ID]claim)
	for id, site := range org.Objects["Site"].Records {
		if site.System.IsDeleted {
			continue
		}
		guestID, guest, found := storage.LookupRecordByID(org.Objects["User"].Records, site.Fields["GuestUserId"].ID)
		if !found || guest.Fields["UserType"].String != "Guest" {
			continue
		}
		deployed, present := projectSites[strings.ToLower(site.Fields["Name"].String)]
		priority := 0
		if !present || site.Fields["SiteType"].String != "Visualforce" {
			priority = 3
		} else {
			source := projectOrg.Objects["User"].Records[deployed.Fields["GuestUserId"].ID]
			_, profile, _ := storage.LookupRecordByID(org.Objects["Profile"].Records, guest.Fields["ProfileId"].ID)
			switch {
			case source.Fields["Email"].String != "" && strings.EqualFold(guest.Fields["Email"].String, source.Fields["Email"].String):
				priority = 2
			case strings.EqualFold(profile.Fields["Name"].String, site.Fields["MasterLabel"].String+" Profile"):
				priority = 1
			}
		}
		owner, taken := owners[guestID]
		if !taken || priority > owner.priority || priority == owner.priority && id < owner.siteID {
			owners[guestID] = claim{id, priority}
		}
	}
	savedSites := make(map[string]bool, len(projectSites))
	for id, site := range org.Objects["Site"].Records {
		name := strings.ToLower(site.Fields["Name"].String)
		deployed, exists := projectSites[name]
		if !exists || site.Fields["SiteType"].String != "Visualforce" {
			continue
		}
		active := deployed.Fields["IsActive"]
		refresh.setActivity("Site", id, site, active)
		_, changed := refresh.activity["Site"][id]
		// Preserve independent deactivation on an unchanged active Site.
		syncGuestActivity := changed || !active.Boolean
		guestID, guest, found := storage.LookupRecordByID(org.Objects["User"].Records, site.Fields["GuestUserId"].ID)
		if !found || guest.Fields["UserType"].String != "Guest" || (!site.System.IsDeleted && owners[guestID].siteID != id) {
			// This saved Site needs a repair, even when other Sites are new.
			if refresh.repairs == nil {
				refresh.repairs = make(map[string]bool)
			}
			refresh.repairs[name] = syncGuestActivity
			continue
		}
		savedSites[name] = true
		if syncGuestActivity {
			refresh.setActivity("User", guestID, guest, active)
		}
		if storage.SiteGuestNeedsRepair(&org, guest) {
			refresh.guests = append(refresh.guests, siteGuestPermissionSeed{guestID, deployed})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(projectSites)) {
		if !savedSites[name] {
			refresh.additions = append(refresh.additions, projectSites[name])
		}
	}
	slices.SortFunc(refresh.guests, func(a, b siteGuestPermissionSeed) int {
		return strings.Compare(string(a.userID), string(b.userID))
	})
	return refresh
}

func dbProjectBindingChanges(stored, expected storage.ProjectBinding, org, projectOrg storage.OrgState) (schemaChanged, featuresChanged bool) {
	structuralChange := stored.SchemaFingerprint != "" && stored.SchemaFingerprint != expected.SchemaFingerprint
	return structuralChange || dbProjectCustomFieldMetadataChanged(org, projectOrg),
		dbProjectFeaturesChanged(stored, expected, org) || dbStaleOrderQuoteReferences(&org)
}

// An unchanged project signature can still have old generated reference fields.
func dbStaleOrderQuoteReferences(org *storage.OrgState) bool {
	enabled := dbOrderQuoteReferencesEnabled(org)
	canRemove := !org.HasFeatureReadOnly(project.UnspecifiedStandardFieldShape)
	for _, ref := range []struct{ object, field string }{{"Order", "QuoteId"}, {"OrderItem", "QuoteLineItemId"}} {
		if storage.StandardFieldPolicyPreservesConfiguredField(org.Objects[ref.object].Definition, ref.field) {
			continue
		}
		for _, name := range []string{ref.object, storage.ChangeEventAPIName(ref.object)} {
			object, materialized := org.Objects[name]
			if !materialized || (name != ref.object && !storage.IsChangeEventObject(object.Definition)) {
				continue
			}
			_, exists := storage.ResolveFieldName(object.Definition, "", ref.field)
			if exists != enabled && (enabled || canRemove) {
				return true
			}
		}
	}
	return false
}

func dbOrderQuoteReferencesEnabled(org *storage.OrgState) bool {
	return org.HasFeatureReadOnly("OrdersEnabled") && org.HasFeatureReadOnly("Quotes")
}

// The persisted fingerprint identifies structural schemas across releases.
// Compare the project metadata on saved custom fields directly.
func dbProjectCustomFieldMetadataChanged(org, projectOrg storage.OrgState) bool {
	for name, projectObject := range projectOrg.Objects {
		savedFields := org.Objects[name].Definition.Fields
		for fieldName, field := range projectObject.Definition.Fields {
			if saved, ok := savedFields[fieldName]; ok &&
				(saved.Label != field.Label || saved.ChildRelationshipName != field.ChildRelationshipName) &&
				strings.HasSuffix(strings.ToLower(fieldName), "__c") {
				return true
			}
		}
	}
	return false
}

func reconcileDBProjectBinding(dbPath, root string, stored, expected storage.ProjectBinding, org, projectOrg storage.OrgState, schemaChanged, featuresChanged, definitionsChanged bool) (storage.OrgState, error) {
	projectFeatures := stored.ProjectFeatures
	if schemaChanged {
		var err error
		projectFeatures, err = savedDBProjectFeatures(org, projectOrg, stored)
		if err != nil {
			return org, err
		}
	}
	hasRemovedFeature := slices.ContainsFunc(projectFeatures, func(feature string) bool {
		return !strings.HasPrefix(feature, "__glade_") && !projectOrg.HasFeature(feature)
	})
	// A Flow can add standard objects. Such a change leaves the definitions of
	// the project alone.
	if !featuresChanged && !definitionsChanged && !hasRemovedFeature {
		if reconciled, ok, err := reconcileFlowOnlyStandardObjects(org, projectOrg, root); err != nil {
			return org, err
		} else if ok {
			if err := validateDBSavedObjectNames(dbPath, root, org, reconciled); err != nil {
				return org, err
			}
			return reconciled, nil
		}
	}
	// The project does not set the REST API version, and sets the namespace
	// only through its own namespace. Keep the saved values otherwise, such
	// as those a seed fixture applied. Name validation resolves saved objects
	// under this namespace, so set it before the refresh.
	if org.APIVersion != "" {
		projectOrg.APIVersion = org.APIVersion
	}
	if stored.Namespace == expected.Namespace {
		projectOrg.Namespace = org.Namespace
	}
	return refreshDBProjectBinding(dbPath, root, org, projectOrg, expected, projectFeatures, savedDBAppCount(stored, expected, org), schemaChanged || definitionsChanged, !schemaChanged)
}

func dbProjectFeaturesChanged(stored, expected storage.ProjectBinding, org storage.OrgState) bool {
	if stored.ProjectRoot == "" {
		return false
	}
	if org.Metadata.OrdersOutsideProject == nil && (slices.Contains(expected.ProjectFeatures, "OrdersEnabled") ||
		slices.Contains(expected.ProjectFeatures, project.OrdersDisabled)) {
		return true
	}
	if savedDBAppCount(stored, expected, org) != expected.CustomAppCount {
		return true
	}
	if stored.ProjectFeatures != nil {
		// Project profiles are canonicalized when the org shape is built.
		return !slices.Equal(stored.ProjectFeatures, expected.ProjectFeatures)
	}
	// Without a baseline, extra active capabilities may belong to a fixture.
	// We can still detect project capabilities missing from the stored org.
	return slices.ContainsFunc(expected.ProjectFeatures, func(feature string) bool {
		return !org.HasFeature(feature)
	})
}

func savedDBAppCount(stored, expected storage.ProjectBinding, org storage.OrgState) int {
	if stored.HasCustomAppCount || expected.CustomAppCount == 0 ||
		(stored.ProjectFeatures != nil && !slices.Contains(stored.ProjectFeatures, "AddCustomApps")) ||
		!org.HasFeature("AddCustomApps") {
		return stored.CustomAppCount
	}
	// An old binding did not record the configured count. A missing seed
	// slot could be a local deletion or reset, so adopt the current count
	// as the initial baseline without adding rows.
	return expected.CustomAppCount
}

// Legacy bindings only recorded the project schema fingerprint. A saved
// capability belongs to the old project only when its schema requires it.
func savedDBProjectFeatures(current, projectOrg storage.OrgState, binding storage.ProjectBinding) ([]string, error) {
	if binding.ProjectFeatures != nil {
		return binding.ProjectFeatures, nil
	}
	candidates := slices.DeleteFunc(slices.Clone(current.Features), func(feature string) bool {
		return projectOrg.HasFeature(feature) || strings.HasPrefix(feature, "__glade_")
	})
	if len(candidates) == 0 {
		return nil, nil
	}
	current, exact, err := legacyDBProjectSchema(current, projectOrg, binding.SchemaFingerprint)
	if err != nil {
		return nil, err
	}

	// Rebuild the same platform seeds that a project open applies. A later
	// fixture seed may have reapplied the field overlays to these objects.
	bootstrap := func(features []string) storage.OrgState {
		org := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&org, features)
		storage.EnsureDeterministicPlatformData(&org)
		storage.ApplyProjectOrgShape(&org, features)
		return org
	}
	full := bootstrap(current.Features)
	var generated []string
	for name, object := range full.Objects {
		saved, ok := current.Objects[name]
		if !ok {
			continue
		}
		if exact {
			// Keep source overrides in an already verified schema.
			same, err := sameDBObjectSchema(name, object, saved)
			if err != nil {
				return nil, err
			}
			if !same {
				continue
			}
		}
		generated = append(generated, name)
	}
	fingerprint := func(candidate storage.OrgState) (string, error) {
		objects := maps.Clone(current.Objects)
		for _, name := range generated {
			if original, ok := candidate.Objects[name]; ok {
				objects[name] = original
			} else {
				delete(objects, name)
			}
		}
		return storage.SchemaFingerprint(storage.OrgState{Objects: objects})
	}
	hash := func(features []string) (string, error) {
		return fingerprint(bootstrap(features))
	}
	profile := current.Features
	if !exact {
		fullHash, err := fingerprint(full)
		if err != nil {
			return nil, err
		}
		profile, err = verifyLegacyDBFeatureProfile(profile, current.Metadata.FixtureFeatures, fullHash, binding.SchemaFingerprint, hash)
		if err != nil || profile == nil {
			return nil, err
		}
	}
	// A schema-neutral fixture feature leaves the historical hash intact.
	var required []string
	for _, feature := range candidates {
		trial := slices.DeleteFunc(slices.Clone(profile), func(f string) bool { return f == feature })
		got, err := hash(trial)
		if err != nil {
			return nil, err
		}
		if got != binding.SchemaFingerprint {
			required = append(required, feature)
		}
	}
	return required, nil
}

// verifyLegacyDBFeatureProfile looks for a profile backed by the historical
// project schema hash. A fixture could have changed several parts of the schema.
func verifyLegacyDBFeatureProfile(profile, fixtureFeatures []string, full, want string, hash func([]string) (string, error)) ([]string, error) {
	if full == want {
		return profile, nil
	}
	if len(fixtureFeatures) != 0 {
		trial := slices.DeleteFunc(slices.Clone(profile), func(feature string) bool {
			return slices.Contains(fixtureFeatures, feature)
		})
		got, err := hash(trial)
		if err != nil || got == want {
			return trial, err
		}
	}

	// Leave schema-neutral capabilities out of the search. Test additions
	// and removals so dependent features and features sharing shapes can
	// both participate.
	policy := slices.DeleteFunc(slices.Clone(profile), func(feature string) bool {
		return !strings.HasPrefix(feature, "__glade_")
	})
	baseline, err := hash(policy)
	if err != nil {
		return nil, err
	}
	const maxCandidates = 7 // At most 127 reconstructed profiles.
	var candidates []string
	for _, feature := range profile {
		if slices.Contains(policy, feature) {
			continue
		}
		with, err := hash(slices.Concat(policy, []string{feature}))
		if err != nil {
			return nil, err
		}
		if with == baseline {
			without, err := hash(slices.DeleteFunc(slices.Clone(profile), func(f string) bool { return f == feature }))
			if err != nil {
				return nil, err
			}
			if without == full {
				continue
			}
		}
		candidates = append(candidates, feature)
		if len(candidates) > maxCandidates {
			return nil, nil
		}
	}

	var verified []string
	for exclude := 1; exclude < 1<<len(candidates); exclude++ {
		trial := slices.DeleteFunc(slices.Clone(profile), func(feature string) bool {
			i := slices.Index(candidates, feature)
			return i >= 0 && exclude&(1<<i) != 0
		})
		got, err := hash(trial)
		if err != nil {
			return nil, err
		}
		if got == want {
			if verified != nil {
				return nil, nil // Multiple profiles fit the historical hash.
			}
			verified = trial
		}
	}
	return verified, nil
}

// Find the old project definitions, first excluding fixture placeholders,
// then extra catalog objects that could have been materialized by a seed.
func legacyDBProjectSchema(current, projectOrg storage.OrgState, hash string) (storage.OrgState, bool, error) {
	fingerprint, err := storage.SchemaFingerprint(current)
	if err != nil || fingerprint == hash {
		return current, fingerprint == hash, err
	}
	objects := maps.Clone(current.Objects)
	maps.DeleteFunc(objects, func(name string, object storage.ObjectState) bool {
		return !storage.IsKnownStandardObject(name) && storage.IsFixturePlaceholderDefinition(object.Definition)
	})
	filtered := len(objects) != len(current.Objects)
	current.Objects = objects
	if filtered {
		fingerprint, err = storage.SchemaFingerprint(current)
		if err != nil || fingerprint == hash {
			return current, fingerprint == hash, err
		}
	}

	shapedProject := projectOrg.Clone()
	storage.ApplyOrgShape(&shapedProject, current.Features)
	for name, object := range objects {
		if _, installed := shapedProject.Objects[name]; installed {
			continue
		}
		canonical, err := canonicalDBStandardObject(name, object, current.Features)
		if err != nil {
			return current, false, err
		}
		if canonical {
			delete(objects, name)
		}
	}
	fingerprint, err = storage.SchemaFingerprint(current)
	return current, fingerprint == hash, err
}

// reconcileFlowOnlyStandardObjects preserves canonical standard objects already
// stored in the database, and permits new ones required by project Flows.
func reconcileFlowOnlyStandardObjects(current, projectOrg storage.OrgState, root string) (storage.OrgState, bool, error) {
	owned, err := projectFlowSourceOwner(root)
	if err != nil {
		return current, false, err
	}
	left, right := current.Clone(), projectOrg.Clone()
	changed := false
	addMissing := func(dst *storage.OrgState, src storage.OrgState, requireProjectFlow bool) (bool, error) {
		for name, object := range src.Objects {
			if _, exists := dst.Objects[name]; exists {
				continue
			}
			ownedFlow := false
			for _, rule := range object.Definition.FlowRules {
				if owned(rule) {
					ownedFlow = true
					break
				}
			}
			if requireProjectFlow && !ownedFlow {
				return false, nil
			}
			matches, err := canonicalDBStandardObject(name, object, src.Features)
			if err != nil || !matches {
				return false, err
			}
			object.SetRecords(make(map[storage.ID]storage.Record))
			dst.Objects[name] = object
			changed = true
		}
		return true, nil
	}
	if ok, err := addMissing(&left, projectOrg, true); err != nil || !ok {
		return current, false, err
	}
	if ok, err := addMissing(&right, current, false); err != nil || !ok {
		return current, false, err
	}
	if !changed || dbProjectCustomFieldMetadataChanged(left, right) {
		return current, false, nil
	}
	a, err := storage.SchemaFingerprint(left)
	if err != nil {
		return current, false, err
	}
	b, err := storage.SchemaFingerprint(right)
	if err != nil {
		return current, false, err
	}
	if a != b {
		return current, false, nil
	}
	return left, true, nil
}

// canonicalDBStandardObject recognizes standard objects materialized by local
// fixtures or Flows without a structural project override.
func canonicalDBStandardObject(name string, object storage.ObjectState, features []string) (bool, error) {
	if _, known := storage.ResolveKnownStandardObjectName(name); !known {
		return false, nil
	}
	base, shaped := dbCatalogObjects(name, features)
	return sameDBCatalogSchema(name, object, base, shaped, features)
}

func sameDBCatalogSchema(name string, saved, base, shaped storage.ObjectState, features []string) (bool, error) {
	if same, err := sameDBObjectSchema(name, saved, base, shaped); same || err != nil {
		return same, err
	}
	// Older fixture seeds could materialize the feature-specific catalog
	// before applying org-level fields such as FinanceTransaction.CurrencyIsoCode.
	// Require the entire saved schema to match that earlier catalog shape.
	legacy := storage.ObjectDefinition{APIName: name}
	storage.EnsureStandardObjectFieldsForFeatures(&legacy, features)
	legacy.KeyPrefix = base.Definition.KeyPrefix
	return sameDBObjectSchema(name, saved, storage.ObjectState{Definition: legacy})
}

func sameDBObjectSchema(name string, object storage.ObjectState, candidates ...storage.ObjectState) (bool, error) {
	have, err := storage.SchemaFingerprint(storage.OrgState{Objects: map[string]storage.ObjectState{name: object}})
	if err != nil {
		return false, err
	}
	for _, candidate := range candidates {
		want, err := storage.SchemaFingerprint(storage.OrgState{Objects: map[string]storage.ObjectState{name: candidate}})
		if err != nil || have == want {
			return have == want, err
		}
	}
	return false, nil
}

// Fixtures have hydrated catalog objects both before and after the shape's
// per-object overlays. Either definition can be present in a saved database.
func dbCatalogObjects(name string, features []string) (base, shaped storage.ObjectState) {
	org := storage.NewOrgState()
	org.Features = slices.Clone(features)
	storage.EnsureStandardObject(&org, name)
	base = org.Objects[name]
	storage.ApplyOrgShapeToObject(&org, name)
	return base, org.Objects[name]
}

func refreshDBProjectBinding(dbPath, root string, current, projectOrg storage.OrgState, binding storage.ProjectBinding, projectFeatures []string, previousAppCount int, schemaChanged, sameStructure bool) (storage.OrgState, error) {
	if schemaChanged {
		storage.DropRemovedMetadataTypes(&current, projectOrg)
	}
	refreshed := projectOrg.Clone()
	if schemaChanged {
		// The records of a new type get IDs after the types that have records
		// here have claimed their prefixes. SyncProjectMetadataRows adds them.
		for name, object := range refreshed.Objects {
			if _, had := current.Objects[name]; !had && storage.IsCustomMetadataDefinition(object.Definition) && len(object.Records) != 0 {
				object.SetRecords(make(map[storage.ID]storage.Record))
				refreshed.Objects[name] = object
			}
		}
	}
	refreshed.OrgID = current.OrgID
	if current.DomainURL != "" {
		refreshed.DomainURL = current.DomainURL
	}
	refreshed.SystemTimestampBase = current.SystemTimestampBase
	refreshed.SystemTimestampSequence = current.SystemTimestampSequence
	// A seed fixture can add capabilities to the database. Keep them when
	// regenerating project schema, using the current project's shape policy.
	refreshed.Metadata.FixtureFeatures = current.Metadata.FixtureFeatures
	var savedFeatures []string
	for _, feature := range current.Features {
		if strings.EqualFold(feature, "OrdersEnabled") {
			continue
		}
		projectOnly := slices.Contains(projectFeatures, feature) && !slices.Contains(current.Metadata.FixtureFeatures, feature)
		if !strings.HasPrefix(feature, "__glade_") && !projectOnly && !refreshed.HasFeature(feature) {
			savedFeatures = append(savedFeatures, feature)
		}
	}
	fixtureOrders := slices.ContainsFunc(current.Metadata.FixtureFeatures, func(f string) bool { return strings.EqualFold(f, "OrdersEnabled") })
	legacyOrders := current.HasFeatureReadOnly("OrdersEnabled") && !slices.Contains(projectFeatures, "OrdersEnabled")
	if fixtureOrders || storage.FieldFlagValue(current.Metadata.OrdersOutsideProject, legacyOrders) {
		savedFeatures = append(savedFeatures, "OrdersEnabled")
	}
	if len(savedFeatures) > 0 {
		storage.ApplyOrgShape(&refreshed, savedFeatures)
	}

	previousFeatures := current.Features
	previousOrderQuoteReferences := dbOrderQuoteReferencesEnabled(&current)
	// Merge just the newly configured seeds. Saved rows override matching
	// slots, and an unrelated refresh leaves deleted seeds alone.
	added := storage.NewOrgState()
	storage.SeedAdditionalCustomApps(&added, previousAppCount, binding.CustomAppCount)
	if schemaChanged {
		// Tooling and Metadata API writes live in the database, independently
		// of the project files used to rebuild the schema.
		refreshed.Metadata.ToolingRecords = current.Metadata.ToolingRecords
		resource.ApplySavedStaticResources(&refreshed, refreshed.Metadata.ToolingRecords)
		var err error
		refreshed, err = refreshDBProjectSchema(dbPath, root, current, refreshed, added)
		if err != nil {
			return storage.OrgState{}, err
		}
		if sameStructure {
			keepDBUndeclaredDefinitions(&refreshed, current, projectOrg)
		}
		if err := storage.AddNewFieldGrants(&refreshed, current, projectOrg); err != nil {
			return storage.OrgState{}, err
		}
		keepDBFeatureParameterValues(&refreshed, current)
		if err := storage.SyncProjectMetadataRows(&refreshed, projectOrg); err != nil {
			return storage.OrgState{}, err
		}
		resource.ApplySavedStaticResources(&refreshed, refreshed.Metadata.ToolingRecords)
	} else {
		// Adopt the refreshed capabilities before merging additional app seeds.
		current.Features = refreshed.Features
		current.Metadata.OrdersOutsideProject = refreshed.Metadata.OrdersOutsideProject
		refreshed = current
		mergeDBCustomAppSeeds(&refreshed, added)
	}
	if previousOrderQuoteReferences != dbOrderQuoteReferencesEnabled(&refreshed) || dbStaleOrderQuoteReferences(&refreshed) {
		storage.ApplyOrgShapeToObject(&refreshed, "Order")
		storage.ApplyOrgShapeToObject(&refreshed, "OrderItem")
	}
	storage.RefreshSavedOrgFeatures(&refreshed, previousFeatures)
	storage.RebuildIndexes(&refreshed)
	return refreshed, nil
}

// keepDBUndeclaredDefinitions leaves standard objects that only the database
// has as they were saved. Changed definitions of the project are no reason to
// rebuild them from the catalog.
func keepDBUndeclaredDefinitions(refreshed *storage.OrgState, saved, projectOrg storage.OrgState) {
	for name, object := range refreshed.Objects {
		old, exists := saved.Objects[name]
		if _, declared := projectOrg.Objects[name]; declared || !exists || !storage.IsKnownStandardObject(name) {
			continue
		}
		flows := object.Definition.FlowRules
		object.Definition = old.Definition
		object.Definition.FlowRules = flows
		refreshed.Objects[name] = object
	}
	refreshed.ClearRuntimeSchemaStamp()
}

// keepDBFeatureParameterValues keeps what Apex saved with
// FeatureManagement.setPackage*Value. Only parameters that the subscriber
// reports are writable; the project decides the value of every other one.
func keepDBFeatureParameterValues(refreshed *storage.OrgState, saved storage.OrgState) {
	parameters := slices.Clone(refreshed.Metadata.FeatureParameters)
	for i, parameter := range parameters {
		if !strings.EqualFold(parameter.DataflowDirection, "SubscriberToLmo") {
			continue
		}
		for _, old := range saved.Metadata.FeatureParameters {
			if strings.EqualFold(old.Name, parameter.Name) && old.Type == parameter.Type && strings.EqualFold(old.DataflowDirection, parameter.DataflowDirection) {
				parameters[i].Value = old.Value
			}
		}
	}
	refreshed.Metadata.FeatureParameters = parameters
}

func mergeDBCustomAppSeeds(org *storage.OrgState, added storage.OrgState) {
	for name, slots := range added.Objects {
		object := org.Objects[name]
		for id, row := range slots.Records {
			if _, _, saved := storage.LookupRecordByID(object.Records, id); !saved {
				object.PutRecord(id, row)
			}
		}
		org.Objects[name] = object
	}
}

func refreshDBProjectSchema(dbPath, root string, current, refreshed, added storage.OrgState) (storage.OrgState, error) {
	var oldFeatureObjects map[string]storage.ObjectState
	if slices.ContainsFunc(current.Features, func(feature string) bool {
		return !strings.HasPrefix(feature, "__glade_") && !refreshed.HasFeature(feature)
	}) {
		// Objects supplied by a removed shape do not become fixture objects
		// just because their definitions also exist in the standard catalog.
		oldShape := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&oldShape, current.Features)
		oldFeatureObjects = oldShape.Objects
	}
	refreshedNames := make(map[string]struct{}, len(refreshed.Objects))
	for name := range refreshed.Objects {
		refreshedNames[strings.ToLower(name)] = struct{}{}
	}
	for name, existingObject := range current.Objects {
		target, ok := refreshed.Objects[name]
		sourceRules := target.Definition.FlowRules
		isApplication := name == dbApplicationObject
		var savedDuplicateRules []storage.DuplicateRule
		if isApplication {
			for _, rule := range existingObject.Definition.DuplicateRules {
				if !rule.Seeded && !dbProjectApplicationDuplicateRule(current, name, rule) {
					savedDuplicateRules = append(savedDuplicateRules, rule)
				}
			}
		}
		if !ok {
			foldedName := strings.ToLower(name)
			_, collision := refreshedNames[foldedName]
			_, oldFeatureObject := oldFeatureObjects[name]
			becameUnavailable := storage.IsKnownStandardObject(name) &&
				current.AllowsStandardObject(name) && !refreshed.AllowsStandardObject(name)
			if collision {
				continue
			}
			// Keep a carrier for saved application state even when the new
			// shape does not provision the object. The catalog comparison
			// below still rejects a removed structural override.
			keepApplication := isApplication && refreshed.AllowsStandardObjectWithSchema(name, true) &&
				(len(existingObject.Records) != 0 || existingObject.OccupiedIDSequence != 0 || len(savedDuplicateRules) != 0 ||
					slices.ContainsFunc(existingObject.Definition.FlowRules, func(rule storage.FlowRule) bool {
						return !rule.ProjectSourceOwned
					}))
			if (oldFeatureObject || becameUnavailable) && !keepApplication {
				continue
			}
			// The VM can install its own catalog when a job first runs.
			runtimeCatalog := false
			if definition, found := vm.AsyncObjectDefinition(name); found {
				var err error
				runtimeCatalog, err = sameDBObjectSchema(name, existingObject, storage.ObjectState{Definition: definition})
				if err != nil {
					return storage.OrgState{}, err
				}
			}
			if runtimeCatalog || keepDBLegacyShare(existingObject, current, refreshed) {
				target.Definition = existingObject.Definition
			} else if storage.IsFixturePlaceholderDefinition(existingObject.Definition) {
				// The current org shape is applied below, which also drops
				// fields of a capability the refresh removed.
				target.Definition = storage.FixturePlaceholderBase(existingObject.Definition)
			} else {
				if !storage.IsKnownStandardObject(name) {
					continue
				}
				// The release that saved the database may have used an older
				// standard field catalog or allocated a local key prefix.
				storage.RefreshStandardObjectFieldOverlay(&existingObject.Definition)
				base, shaped := dbCatalogObjects(name, current.Features)
				base.Definition.KeyPrefix = existingObject.Definition.KeyPrefix
				shaped.Definition.KeyPrefix = existingObject.Definition.KeyPrefix
				canonical, err := sameDBCatalogSchema(name, existingObject, base, shaped, current.Features)
				if err != nil {
					return storage.OrgState{}, err
				}
				if !canonical {
					continue
				}
				// Preserve compatible definitions, including empty objects
				// materialized by a fixture.
				_, target = dbCatalogObjects(name, refreshed.Features)
				target.Definition.KeyPrefix = existingObject.Definition.KeyPrefix
				// The structural fingerprint allows saved field facets to differ.
				// Keep the stored currency definition when the new shape supports it.
				if _, supported := target.Definition.Fields["CurrencyIsoCode"]; supported {
					if key, saved := storage.ResolveFieldName(existingObject.Definition, "", "CurrencyIsoCode"); saved {
						target.Definition.Fields = maps.Clone(target.Definition.Fields)
						target.Definition.Fields["CurrencyIsoCode"] = existingObject.Definition.Fields[key]
					}
				}
			}
			refreshedNames[foldedName] = struct{}{}
		}
		target.Definition.FlowRules = reconcileDBFlowRules(existingObject.Definition.FlowRules, sourceRules)
		for _, saved := range savedDuplicateRules {
			if !slices.ContainsFunc(target.Definition.DuplicateRules, func(rule storage.DuplicateRule) bool {
				return strings.EqualFold(rule.Name, saved.Name) && strings.EqualFold(rule.Subtype, saved.Subtype)
			}) {
				target.Definition.DuplicateRules = append(target.Definition.DuplicateRules, saved)
			}
		}
		target.OccupiedIDSequence = existingObject.OccupiedIDSequence
		target.PurgedIDs = existingObject.PurgedIDs
		target.SetRecords(make(map[storage.ID]storage.Record, len(existingObject.Records)))
		for id, record := range existingObject.Records {
			target.PutRecord(id, record.Clone())
		}
		refreshed.Objects[name] = target
		if !ok && storage.IsFixturePlaceholderDefinition(existingObject.Definition) {
			// A seed applies the active capabilities to the objects it keeps.
			storage.ApplyOrgShapeToObject(&refreshed, name)
		}
	}
	refreshed.Metadata.Flows = reconcileDBFlowRules(current.Metadata.Flows, refreshed.Metadata.Flows)
	refreshed.Metadata.FlowDeclarations = reconcileDBFlowRules(current.Metadata.FlowDeclarations, refreshed.Metadata.FlowDeclarations)
	mergeDBCustomAppSeeds(&refreshed, added)
	if err := validateDBSavedObjectNames(dbPath, root, current, refreshed); err != nil {
		return storage.OrgState{}, err
	}
	// Fixture sequences can exist without an object definition.
	if refreshed.IDSequences == nil {
		refreshed.IDSequences = make(map[string]uint64, len(current.IDSequences))
	}
	maps.Copy(refreshed.IDSequences, current.IDSequences)
	refreshed.RestoreLocalJobs(&current)
	// Source schema regenerates local key prefixes; keep the ones the stored
	// records' IDs require.
	storage.AdoptRecordKeyPrefixes(&refreshed)
	storage.EnsureUniqueKeyPrefixes(&refreshed)
	storage.RefreshGeneratedCurrencyChoices(&refreshed)
	storage.EnsureDeterministicPlatformData(&refreshed)
	return refreshed, nil
}

// Legacy project rules were linked to their deployed setup record before
// definitions carried a project ownership flag.
func dbProjectApplicationDuplicateRule(org storage.OrgState, objectName string, rule storage.DuplicateRule) bool {
	if rule.ProjectSourceOwned {
		return true
	}
	_, row, found := storage.LookupRecordByID(org.Objects["DuplicateRule"].Records, rule.ID)
	return found && strings.EqualFold(row.Fields["DeveloperName"].String, rule.Name) &&
		strings.EqualFold(row.Fields["SobjectType"].String, objectName) &&
		strings.EqualFold(row.Fields["SobjectSubtype"].String, rule.Subtype)
}

// keepDBLegacyShare preserves local data from a share table that older
// releases generated for an object that remains in the project.
func keepDBLegacyShare(share storage.ObjectState, current, refreshed storage.OrgState) bool {
	if !storage.IsGeneratedShareObject(share.Definition) {
		return false
	}
	hasSavedFlow := slices.ContainsFunc(share.Definition.FlowRules, func(rule storage.FlowRule) bool {
		return !rule.ProjectSourceOwned
	})
	if len(share.Records) == 0 && share.OccupiedIDSequence == 0 && !hasSavedFlow {
		return false
	}
	parent := share.Definition.Metadata["parentObject"]
	_, hadParent := current.Objects[parent]
	newParent, hasParent := refreshed.Objects[parent]
	if !hadParent || !hasParent || storage.IsCustomSettingDefinition(newParent.Definition) {
		return false
	}
	// The old schema fingerprint ignored both sharing defaults, so the
	// saved parent may have stale values. Use the current project defaults
	// to identify tables the new generator excludes even with sharing enabled.
	object := gladeschema.Object{
		Name:                 parent,
		SharingModel:         newParent.Definition.SharingModel,
		ExternalSharingModel: newParent.Definition.ExternalSharingModel,
		EnableSharing:        true,
	}
	return object.GeneratedShareName() == ""
}

// Check the completed schema: every previously reachable row and counter must
// remain reachable under its saved name. A sequence without a definition is
// keyed by the name a fixture will use when it first seeds that object.
func validateDBSavedObjectNames(dbPath, root string, current, refreshed storage.OrgState) error {
	names := make(map[string]struct{})
	for name, object := range current.Objects {
		if len(object.Records) != 0 || object.OccupiedIDSequence != 0 {
			names[name] = struct{}{}
		}
	}
	for name, sequence := range current.IDSequences {
		if sequence != 0 {
			names[name] = struct{}{}
		}
	}

	// Saved Flows and purged record identities need their object under the
	// same name even when the object has no live rows.
	var lostFlows, lostPurgeHistory []string
	for name, object := range current.Objects {
		if _, kept := refreshed.Objects[name]; kept && !dbObjectNameShadowed(current, refreshed, name) {
			continue
		}
		if len(object.PurgedIDs) > 0 {
			lostPurgeHistory = append(lostPurgeHistory, name)
		}
		for _, rule := range object.Definition.FlowRules {
			if !rule.ProjectSourceOwned {
				lostFlows = append(lostFlows, name+": "+rule.Name)
			}
		}
	}

	dropped := make(map[string]int)
	var lostCounters []string
	for name := range names {
		saved := current.Objects[name]
		_, kept := refreshed.Objects[name]
		resolved, _ := storage.ResolveObjectName(refreshed, name)
		shadowed := dbObjectNameShadowed(current, refreshed, name)
		switch {
		case len(saved.Records) != 0 && (!kept || shadowed):
			dropped[name] = len(saved.Records)
		case shadowed:
			lostCounters = append(lostCounters, name+" resolves to "+resolved)
		case !kept && saved.OccupiedIDSequence != 0:
			// The occupied slot belongs to the definition. Folding it into the
			// allocation cursor would consume reusable IDs below that slot.
			lostCounters = append(lostCounters, name+" has a saved occupied ID slot")
		}
	}
	if len(dropped) != 0 {
		return destructiveSchemaRefreshError(dbPath, root, dropped)
	}
	if len(lostCounters) != 0 {
		sort.Strings(lostCounters)
		return fmt.Errorf("schema refresh would drop local ID sequences from %s (%s)", filepath.ToSlash(dbPath), strings.Join(lostCounters, ", "))
	}
	if len(lostPurgeHistory) != 0 {
		sort.Strings(lostPurgeHistory)
		return fmt.Errorf("schema refresh would drop purged record IDs from %s (%s)", filepath.ToSlash(dbPath), strings.Join(lostPurgeHistory, ", "))
	}
	if len(lostFlows) != 0 {
		sort.Strings(lostFlows)
		return fmt.Errorf("schema refresh would drop saved Flows from %s (%s)", filepath.ToSlash(dbPath), strings.Join(lostFlows, ", "))
	}
	return nil
}

// dbObjectNameShadowed reports whether a saved name that reached its own
// object now resolves to another object in the refreshed schema.
func dbObjectNameShadowed(current, refreshed storage.OrgState, name string) bool {
	resolved, ok := storage.ResolveObjectName(refreshed, name)
	if !ok || resolved == name {
		return false
	}
	previous, hadName := storage.ResolveObjectName(current, name)
	return !hadName || previous == name
}

var errDestructiveSchemaRefresh = errors.New("schema refresh would drop local records")

// exportSavedDB writes the saved state as a fixture without a project refresh.
func exportSavedDB(w io.Writer, dbPath string) error {
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		return err
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		return err
	}
	return storage.WriteFixture(w, storage.FixtureFromOrg(org))
}

func destructiveSchemaRefreshError(dbPath, root string, dropped map[string]int) error {
	names := make([]string, 0, len(dropped))
	for name := range dropped {
		names = append(names, name)
	}
	sort.Strings(names)
	var b strings.Builder
	fmt.Fprintf(&b, "%s from %s\n", errDestructiveSchemaRefresh, filepath.ToSlash(dbPath))
	fmt.Fprintln(&b, "Dropped records:")
	for _, name := range names {
		fmt.Fprintf(&b, "  %s: %d\n", name, dropped[name])
	}
	fmt.Fprintf(&b, "Export a backup first: %s > exported-fixture.json", shellCommand("glade", "db", "export", "--db", filepath.ToSlash(dbPath), "--project", shellPathArg(root)))
	return destructiveSchemaRefresh{message: strings.TrimSpace(b.String()), dropped: dropped}
}

type destructiveSchemaRefresh struct {
	message string
	dropped map[string]int // records by object
}

func (e destructiveSchemaRefresh) Error() string { return e.message }

func (destructiveSchemaRefresh) Unwrap() error { return errDestructiveSchemaRefresh }

func dbProjectMismatchError(dbPath, root string, stored storage.ProjectBinding) error {
	detail := ""
	if stored.ProjectRoot != "" {
		detail = "\nDatabase project: " + filepath.ToSlash(stored.ProjectRoot)
	}
	return fmt.Errorf("database belongs to a different Glade project schema: %s%s\nUse this project's database with: glade db inspect --project %s", filepath.ToSlash(dbPath), detail, shellPathArg(root))
}

func sameCleanPath(left, right string) bool {
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	if leftErr == nil {
		left = leftAbs
	}
	if rightErr == nil {
		right = rightAbs
	}
	return filepath.Clean(left) == filepath.Clean(right)
}

func orgForProject(root string) (storage.OrgState, error) {
	if _, err := project.OrgDomainURL(root); err != nil {
		return storage.OrgState{}, err
	}
	p, index, err := loadProjectIndex(root)
	if err != nil {
		if root == "." {
			return storageBaseline(), nil
		}
		return storage.OrgState{}, err
	}
	return orgStateFromIndex(root, p, index)
}

func orgStateFromIndex(root string, p project.Project, index typesys.Index) (storage.OrgState, error) {
	return orgStateFromIndexWithSpread(root, p, index, false)
}

// orgStateFromIndexWithSpread optionally gives the org the standard object
// spread that `glade test` uses. The spread is lazy: catalog objects are added
// on first reference with the feature shape applied below, which also turns
// off objects the project's features exclude. Building the whole catalog here
// cost `glade exec` about 70% more instructions on a minimal project.
//
// The standard objects the lean org installs anyway (platform fixtures, project
// metadata, flows) start from the catalog, as they did in the eager spread, so
// their definitions do not depend on which fixture created them. A first pass
// finds that set; the second pass seeds it before anything else runs.
//
// loaded receives the project's automation as the org was given it.
func orgStateFromIndexWithSpread(root string, p project.Project, index typesys.Index, standardSpread bool, loaded ...*automation.Index) (storage.OrgState, error) {
	var catalogSeed []string
	if standardSpread {
		lean, err := buildExecOrgState(root, p, index, nil, true, true)
		if err != nil {
			return storage.OrgState{}, err
		}
		catalogSeed = storage.StandardSpreadObjectsOf(lean)
	}
	org, err := buildExecOrgStateWithRules(root, p, index, catalogSeed, standardSpread, standardSpread, func(rules automation.Index, err error) {
		for _, index := range loaded {
			*index = rules
		}
	})
	if err != nil {
		return storage.OrgState{}, err
	}
	if standardSpread {
		org.EnableLazyStandardSpread()
	}
	apextest.ApplyProjectNotificationTypeRecords(&org, p.Root, p.ReadFile)
	return org, nil
}

func buildExecOrgState(root string, p project.Project, index typesys.Index, catalogSeed []string, standardSpread, scratchRecordTypeVisibility bool) (storage.OrgState, error) {
	return buildExecOrgStateWithRules(root, p, index, catalogSeed, standardSpread, scratchRecordTypeVisibility, nil)
}

// buildExecOrgStateWithRules hands the loaded automation to loaded, with the
// error that the org goes on without.
func buildExecOrgStateWithRules(root string, p project.Project, index typesys.Index, catalogSeed []string, standardSpread, scratchRecordTypeVisibility bool, loaded func(automation.Index, error)) (storage.OrgState, error) {
	org := storage.NewOrgState()
	if standardSpread {
		org.OrgID = storage.DefaultOrgID
		storage.SeedStartupStandardObjects(&org, catalogSeed, startupcache.Version)
	}
	domainURL, err := storage.NormalizeOrgDomainURL(p.OrgDomainURL)
	if err != nil {
		return storage.OrgState{}, err
	}
	org.DomainURL = domainURL
	org.APIVersion = storage.DefaultRESTAPIVersion
	org.Namespace = index.Project.Namespace
	org.SetSourceNamespaces(index.SourceNamespaces)
	org.Metadata.DeclaredPackages = index.AllDeclaredPackages()
	features := project.RuntimeOrgShapeFeatures(p)
	registry := sobject.BuildDescribeRegistry(gladeschema.Schema{Objects: append([]gladeschema.Object(nil), index.Objects...)})
	for _, describe := range registry.Objects {
		definition := sobject.ToObjectDefinition(describe)
		// Developer scratch Account visibility also applies to the lean
		// in-memory org used by the server and DAP.
		if scratchRecordTypeVisibility || definition.APIName == "Account" {
			apextest.ApplyScratchRecordTypeVisibility(&p, features, &definition)
		}
		object := storage.ProjectObjectState(org.WithDeclaredPrefixes(definition))
		name := object.Definition.APIName
		org.Objects[name] = object
		if standardSpread && storage.IsKnownStandardObject(name) {
			storage.EnsureStandardObject(&org, name)
		}
	}
	// Platform seeding reads the org shape: the Developer administrator's
	// permission inventory depends on it. Apply the shape here, before the
	// project metadata and the seeding below, as the test runner does. It is
	// applied again after seeding for the objects seeding adds.
	storage.ApplyProjectOrgShape(&org, features)
	if err := resource.ApplyProjectEventSubscribers(&org, index, p.ReadFile); err != nil {
		return storage.OrgState{}, err
	}
	if err := storage.ApplyCustomMetadataRecords(&org, index.CustomMetadataRecords, index.DeclaredPackageNamespaces()...); err != nil {
		return storage.OrgState{}, err
	}
	storage.MarkProjectMetadata(&org, org)
	if _, err := resource.ApplyProjectTolerant(&org, p); err != nil {
		return storage.OrgState{}, err
	}
	automationIndex, err := automation.LoadProject(p)
	if loaded != nil {
		loaded(automationIndex, err)
	}
	if err == nil {
		if err := automationIndex.FlowMetadataVersionError(); err != nil {
			return storage.OrgState{}, err
		}
		for _, rule := range automationIndex.DuplicateRules {
			if _, ok := storage.ResolveKnownStandardObjectName(rule.Object); ok {
				storage.EnsureStandardObject(&org, rule.Object)
			}
		}
		for _, flow := range automationIndex.Flows {
			if _, ok := storage.ResolveKnownStandardObjectName(flow.ObjectName); ok {
				storage.EnsureStandardObject(&org, flow.ObjectName)
			}
		}
		automation.ApplyToOrg(&org, automationIndex)
	}
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyProjectOrgShape(&org, features)
	if err := resource.ApplyProjectNetworks(&org, p); err != nil {
		return storage.OrgState{}, err
	}
	if err := resource.ApplyProjectRoles(&org, p); err != nil {
		return storage.OrgState{}, err
	}
	if err := resource.ApplyProjectGroups(&org, p); err != nil {
		return storage.OrgState{}, err
	}
	if err := resource.ApplyProjectQueues(&org, p); err != nil {
		return storage.OrgState{}, err
	}
	if err := resource.ApplyProjectOwnerSharingRules(&org, p); err != nil {
		return storage.OrgState{}, err
	}
	if err := apextest.ApplyProjectProfileMetadata(&org, p, index.Objects); err != nil {
		return storage.OrgState{}, err
	}
	apextest.ApplyProjectPermissionSets(&org, p)
	if err := resource.ApplyProjectSites(&org, p, p.ReadFile); err != nil {
		return storage.OrgState{}, err
	}
	apextest.ApplyScratchCountryAnonymousOrg(&org, p)
	return org, nil
}

func writeDBInspect(w io.Writer, path string, org storage.OrgState, jsonOut bool, schemaVersion int, command string) error {
	summary := storage.InspectOrg(path, org)
	summary.SchemaVersion = schemaVersion
	if jsonOut {
		if strings.TrimSpace(command) != "" {
			return writeCLIJSONEnvelope(w, cliJSONEnvelope{
				Command:  command,
				Status:   "passed",
				ExitCode: 0,
				Data:     summary,
			})
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(summary)
	}
	fmt.Fprintln(w, "Glade db inspect")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Database: %s\n", filepath.ToSlash(path))
	fmt.Fprintf(w, "db: %s\n", path)
	if schemaVersion > 0 {
		fmt.Fprintf(w, "schemaVersion: %d\n", schemaVersion)
	}
	fmt.Fprintf(w, "objects: %d\n", summary.Objects)
	fmt.Fprintf(w, "records: %d\n", summary.Records)
	fmt.Fprintf(w, "users: %d\n", summary.Users)
	fmt.Fprintf(w, "profiles: %d\n", summary.Profiles)
	fmt.Fprintf(w, "permissions: %d\n", summary.Permissions)
	objects := make([]string, 0, len(summary.ByObject))
	for object := range summary.ByObject {
		objects = append(objects, object)
	}
	sort.Strings(objects)
	if len(objects) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Objects:")
	}
	budget := cliui.OutputBudget{}
	visible := budget.VisibleCount(len(objects))
	for _, object := range objects[:visible] {
		count := summary.ByObject[object]
		fmt.Fprintf(w, "%s: %d\n", object, count)
	}
	if omitted := budget.OmittedCount(len(objects)); omitted > 0 {
		fmt.Fprintf(w, "... %d more objects omitted. Use `glade db inspect --db %s --project . --json` for complete output.\n", omitted, filepath.ToSlash(path))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Next:")
	fmt.Fprintf(w, "  glade db export --db %s > exported-fixture.json\n", filepath.ToSlash(path))
	return nil
}

type dbQueryJSON struct {
	Query     string           `json:"query"`
	TotalSize int              `json:"totalSize"`
	Done      bool             `json:"done"`
	Columns   []string         `json:"columns"`
	Records   []map[string]any `json:"records"`
}

func writeDBQueryJSON(w io.Writer, org storage.OrgState, rawQuery string, limit int, limitSet bool, queryAll bool) error {
	query, err := soql.ParseAtWithFiscalYearStartMonth(rawQuery, time.Now().UTC(), soql.FiscalYearStartMonth(org))
	if err != nil {
		return err
	}
	if limitSet {
		query.Limit = limit
		query.HasLimit = true
	}
	if queryAll {
		query.AllRows = true
	}
	result, err := soql.Execute(org, query)
	if err != nil {
		return err
	}
	records := dbQueryRecordsPayload(result.Records)
	payload := dbQueryJSON{
		Query:     rawQuery,
		TotalSize: result.Rows,
		Done:      true,
		Columns:   dbQueryColumns(query, records),
		Records:   records,
	}
	return streamCLIJSONEnvelope(w, cliJSONEnvelope{
		Command:  "db query",
		Status:   "passed",
		ExitCode: 0,
		Data:     payload,
	})
}

func dbQueryColumns(query soql.Query, records []map[string]any) []string {
	recordColumns := dbQueryColumnsFromRecords(records)
	if len(recordColumns) > 0 {
		recordColumnSet := make(map[string]bool, len(recordColumns))
		for _, column := range recordColumns {
			recordColumnSet[column] = true
		}
		ordered := make([]string, 0, len(recordColumns))
		seen := make(map[string]bool, len(recordColumns))
		for _, column := range dbQueryRequestedColumns(query) {
			if recordColumnSet[column] && !seen[column] {
				ordered = append(ordered, column)
				seen[column] = true
			}
		}
		for _, column := range recordColumns {
			if !seen[column] {
				ordered = append(ordered, column)
			}
		}
		return ordered
	}
	return dbQueryRequestedColumns(query)
}

func dbQueryRequestedColumns(query soql.Query) []string {
	columns := append([]string(nil), query.Fields...)
	for _, child := range query.ChildQueries {
		columns = append(columns, child.Relationship)
	}
	for _, spec := range query.Typeofs {
		columns = append(columns, spec.Relationship)
	}
	return columns
}

func dbQueryColumnsFromRecords(records []map[string]any) []string {
	columns := []string{}
	seen := map[string]bool{}
	var names []string
	for _, record := range records {
		names = names[:0]
		for name := range record {
			if !seen[name] {
				names = append(names, name)
				seen[name] = true
			}
		}
		sort.Strings(names)
		columns = append(columns, names...)
	}
	return columns
}

func dbQueryRecordsPayload(records []storage.Record) []map[string]any {
	out := make([]map[string]any, 0, len(records))
	for _, record := range records {
		out = append(out, dbQueryRecordPayload(record))
	}
	return out
}

func dbQueryRecordPayload(record storage.Record) map[string]any {
	row := map[string]any{}
	if record.ID != "" {
		row["Id"] = string(record.ID)
	}
	for name, value := range record.Fields {
		if name != "Id" {
			row[name] = dbStorageValueJSON(value)
		}
	}
	for name, isNull := range record.ExplicitNulls {
		if _, present := record.Fields[name]; isNull && name != "Id" && !present {
			row[name] = nil
		}
	}
	for relationship, children := range record.Children {
		row[relationship] = map[string]any{
			"totalSize": len(children),
			"done":      true,
			"records":   dbQueryRecordsPayload(children),
		}
	}
	return row
}

func dbStorageValueJSON(value storage.Value) any {
	switch value.Kind {
	case storage.ValueNull:
		return nil
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return value.String
	case storage.ValueInteger:
		return value.Integer
	case storage.ValueBoolean:
		return value.Boolean
	case storage.ValueDecimal:
		return value.Decimal
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueList:
		items := make([]any, 0, len(value.List))
		for _, item := range value.List {
			items = append(items, dbStorageValueJSON(item))
		}
		return items
	default:
		return nil
	}
}

type dbDescribeListJSON struct {
	Objects []dbDescribeObjectSummaryJSON `json:"objects"`
}

type dbDescribeObjectSummaryJSON struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	KeyPrefix string `json:"keyPrefix"`
	Records   int    `json:"records"`
}

type dbDescribeObjectJSON struct {
	Name      string                `json:"name"`
	Label     string                `json:"label"`
	KeyPrefix string                `json:"keyPrefix"`
	Fields    []dbDescribeFieldJSON `json:"fields"`
}

type dbDescribeFieldJSON struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`
	DisplayType string   `json:"displayType"`
	ReferenceTo []string `json:"referenceTo"`
}

func writeDBDescribeJSON(w io.Writer, org storage.OrgState, objectName string) error {
	if strings.TrimSpace(objectName) == "" {
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:  "db describe",
			Status:   "passed",
			ExitCode: 0,
			Data:     dbDescribeListJSON{Objects: dbDescribeObjectSummaries(org)},
		})
	}
	resolved, ok := storage.ResolveObjectName(org, objectName)
	if !ok {
		return fmt.Errorf("unknown object %s", objectName)
	}
	object := org.Objects[resolved]
	return writeCLIJSONEnvelope(w, cliJSONEnvelope{
		Command:  "db describe",
		Status:   "passed",
		ExitCode: 0,
		Data: dbDescribeObjectJSON{
			Name:      firstNonEmpty(object.Definition.APIName, resolved),
			Label:     firstNonEmpty(object.Definition.Label, object.Definition.APIName, resolved),
			KeyPrefix: object.Definition.KeyPrefix,
			Fields:    dbDescribeFields(object.Definition),
		},
	})
}

func dbDescribeObjectSummaries(org storage.OrgState) []dbDescribeObjectSummaryJSON {
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	objects := make([]dbDescribeObjectSummaryJSON, 0, len(names))
	for _, name := range names {
		object := org.Objects[name]
		objects = append(objects, dbDescribeObjectSummaryJSON{
			Name:      firstNonEmpty(object.Definition.APIName, name),
			Label:     firstNonEmpty(object.Definition.Label, object.Definition.APIName, name),
			KeyPrefix: object.Definition.KeyPrefix,
			Records:   len(object.Records),
		})
	}
	return objects
}

func dbDescribeFields(definition storage.ObjectDefinition) []dbDescribeFieldJSON {
	names := make([]string, 0, len(definition.Fields))
	for name := range definition.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	fields := make([]dbDescribeFieldJSON, 0, len(names))
	for _, name := range names {
		field := definition.Fields[name]
		referenceTo := append([]string(nil), field.ReferenceTo...)
		if referenceTo == nil {
			referenceTo = []string{}
		}
		fields = append(fields, dbDescribeFieldJSON{
			Name:        firstNonEmpty(field.APIName, name),
			Label:       firstNonEmpty(field.Label, field.APIName, name),
			Type:        string(field.Type),
			DisplayType: field.DisplayType,
			ReferenceTo: referenceTo,
		})
	}
	return fields
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func writeTraceFile(path string, events []trace.Event) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return trace.WriteJSON(file, trace.NewDocument(events))
}

// writeDebugLog writes a Salesforce-style debug log to path. The sentinel "-"
// writes to the command's stdout writer instead of a file.
func writeDebugLog(path, log string, stdout io.Writer) error {
	if path == "-" {
		_, err := io.WriteString(stdout, log)
		return err
	}
	if dir := filepath.Dir(path); dir != "." && strings.TrimSpace(dir) != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.WriteString(file, log)
	return err
}
