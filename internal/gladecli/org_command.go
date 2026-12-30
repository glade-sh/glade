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
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/redact"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	defaultOrgID   = storage.DefaultOrgID
	defaultUserID  = storage.DefaultUserID
	defaultOrgHost = "127.0.0.1"
	defaultOrgPort = 17911
)

type orgConfig struct {
	Alias       string `json:"alias"`
	Project     string `json:"project"`
	DB          string `json:"db"`
	Addr        string `json:"addr"`
	InstanceURL string `json:"instanceUrl"`
	OrgID       string `json:"orgId"`
	UserID      string `json:"userId"`
	ownerKey    *orgListenerKey
}

type orgStatus struct {
	orgConfig
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

func runOrg(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	args = orgArgsWithLeadingJSON(args)
	if len(args) == 0 || isHelpArg(args[0]) {
		return flagparse.UsageError("usage: glade org create|list|status|start|auth|token|suggest ...")
	}
	switch args[0] {
	case "create":
		return runOrgCreate(args[1:], w, progressW)
	case "suggest":
		return runOrgSuggest(args[1:], w)
	case "list":
		return runOrgList(args[1:], w, progressW)
	case "status":
		return runOrgStatus(ctx, args[1:], w)
	case "start":
		return runOrgStart(ctx, args[1:], w, progressW)
	case "auth":
		return runOrgAuth(ctx, args[1:], w, progressW)
	case "token":
		return runOrgToken(ctx, args[1:], w)
	default:
		return flagparse.UsageError("usage: glade org create|list|status|start|auth|token|suggest ...")
	}
}

// orgArgsWithLeadingJSON hands a JSON option written before the subcommand to
// the subcommand's parser. An alias is the first operand whatever it spells,
// so the option goes after it; without an alias the subcommand reports its
// usage and the option stays out of the alias position.
func orgArgsWithLeadingJSON(args []string) []string {
	leading := 0
	for leading < len(args) && (args[leading] == "--json" || args[leading] == "-j") {
		leading++
	}
	if leading == 0 || leading == len(args) {
		return args
	}
	options, rest := args[:leading], args[leading:]
	operands := 1
	switch rest[0] {
	case "create", "status", "start", "auth", "token":
		if len(rest) == 1 {
			return rest
		}
		operands = 2
	}
	return slices.Concat(rest[:operands], options, rest[operands:])
}

func runOrgSuggest(args []string, w io.Writer) error {
	root := "."
	jsonOut := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			root = value
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		case "--help", "-h":
			_, err := fmt.Fprintln(w, "usage: glade org suggest [--project <root>] [--json]")
			return err
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("project root %q: %w", root, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("project root %q is not a directory", root)
	}
	suggestions := project.SuggestOrgSetup(root)
	if suggestions == nil {
		suggestions = []project.OrgSetupSuggestion{}
	}
	if jsonOut {
		return writeOrgJSON(w, "org suggest", struct {
			Suggestions []project.OrgSetupSuggestion `json:"suggestions"`
		}{suggestions})
	}
	if len(suggestions) == 0 {
		_, err := fmt.Fprintln(w, "No org setup suggestions found.")
		return err
	}
	for _, suggestion := range suggestions {
		if _, err := fmt.Fprintln(w, suggestion.Reason); err != nil {
			return err
		}
		if len(suggestion.Files) > 0 {
			if _, err := fmt.Fprintf(w, "  Evidence: %s\n", strings.Join(suggestion.Files, ", ")); err != nil {
				return err
			}
		}
		if suggestion.YAML != "" {
			if _, err := fmt.Fprintln(w, suggestion.YAML); err != nil {
				return err
			}
		}
	}
	return nil
}

func runOrgCreate(args []string, w, stderr io.Writer) error {
	if len(args) == 0 {
		return flagparse.UsageError("usage: glade org create <alias> [--project <root>] [--db <path>] [--addr <host:port>] [--json]")
	}
	alias := args[0]
	if err := validateOrgAlias(alias); err != nil {
		return err
	}
	projectRoot := "."
	dbPath := ""
	addr := ""
	jsonOut := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			projectRoot = value
		case "--db":
			value, err := takeFlagValue(args, &i, "--db requires a path")
			if err != nil {
				return err
			}
			dbPath = value
		case "--addr":
			value, err := takeFlagValue(args, &i, "--addr requires a value")
			if err != nil {
				return err
			}
			addr = value
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	if dbPath == "" {
		dbPath = filepath.Join(".glade", "orgs", alias+".sqlite")
	}
	dbOpenPath := orgDBPath(projectRoot, dbPath)
	// The org database and configuration are not the CLI response.
	if err := rejectCommandJSONArtifactDestinations(w,
		cliArtifactDestination{Name: "--db", Path: sqliteDSNFile(dbOpenPath)},
		cliArtifactDestination{Name: "the org configuration", Path: orgConfigPath(projectRoot, alias)},
	); err != nil {
		return err
	}
	if addr == "" {
		var err error
		addr, err = nextOrgAddr(projectRoot, stderr)
		if err != nil {
			return err
		}
	}
	if err := validateServerBindAllowed(addr); err != nil {
		return err
	}
	store, _, err := openDBStoreWith(w, dbOpenPath, projectRoot, dbOpenOptions{warn: newDBWarner(stderr)})
	if err != nil {
		return err
	}
	if err := store.Close(); err != nil {
		return err
	}
	cfg := orgConfig{
		Alias:       alias,
		Project:     projectRoot,
		DB:          dbPath,
		Addr:        addr,
		InstanceURL: server.URL(addr),
		OrgID:       defaultOrgID,
		UserID:      defaultUserID,
	}
	if err := writeOrgConfig(projectRoot, cfg); err != nil {
		return err
	}
	if jsonOut {
		return writeOrgJSON(w, "org create", cfg)
	}
	fmt.Fprintf(w, "created org %s\n", alias)
	fmt.Fprintf(w, "Config    %s\n", filepath.ToSlash(orgConfigPath(projectRoot, alias)))
	fmt.Fprintf(w, "Database  %s\n", filepath.ToSlash(dbPath))
	fmt.Fprintf(w, "Address   %s\n", cfg.InstanceURL)
	return nil
}

func runOrgList(args []string, w, stderr io.Writer) error {
	jsonOut := false
	projectRoot := "."
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			projectRoot = value
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	orgs, _, err := loadOrgConfigs(projectRoot, stderr)
	if err != nil {
		return err
	}
	if jsonOut {
		return writeOrgJSON(w, "org list", struct {
			Orgs []orgConfig `json:"orgs"`
		}{Orgs: orgs})
	}
	if len(orgs) == 0 {
		fmt.Fprintln(w, "No local orgs configured.")
		return nil
	}
	for _, cfg := range orgs {
		fmt.Fprintf(w, "%s  %s  %s\n", cfg.Alias, cfg.InstanceURL, filepath.ToSlash(cfg.DB))
	}
	return nil
}

func runOrgStatus(ctx context.Context, args []string, w io.Writer) error {
	alias, projectRoot, jsonOut, err := parseOrgAliasProjectAndJSON("status", args, w)
	if err != nil {
		return err
	}
	cfg, err := readOrgConfig(projectRoot, alias)
	if err != nil {
		return err
	}
	status := checkOrgStatus(ctx, cfg)
	if jsonOut {
		return writeOrgJSON(w, "org status", status)
	}
	fmt.Fprintf(w, "%s  %s\n", status.Alias, status.Status)
	if status.Error != "" {
		fmt.Fprintf(w, "Error  %s\n", status.Error)
	}
	return nil
}

func runOrgStart(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	target, err := parseOrgAliasProject("start", args, w)
	if err != nil {
		return err
	}
	cfg, err := readOrgConfig(target.project, target.alias)
	if err != nil {
		return err
	}
	serverArgs := []string{"--project", cfg.Project, "--db", orgDBPath(cfg.Project, cfg.DB), "--addr", cfg.Addr}
	for _, arg := range args {
		switch arg {
		case "--progress", "--progress-json", "--no-progress", "--quiet":
			serverArgs = append(serverArgs, arg)
		}
	}
	return runServerForOrg(ctx, serverArgs, w, progressW, cfg.ownerKey)
}

func runOrgAuth(ctx context.Context, args []string, w, stderr io.Writer) error {
	if len(args) == 0 {
		return flagparse.UsageError("usage: glade org auth <alias> [--sf-config-dir <path>] [--print]")
	}
	alias := args[0]
	if err := validateOrgAlias(alias); err != nil {
		return err
	}
	projectRoot := "."
	sfConfigDir := ""
	expectedInstanceURL := ""
	printOnly := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			projectRoot = value
		case "--sf-config-dir":
			value, err := takeFlagValue(args, &i, "--sf-config-dir requires a path")
			if err != nil {
				return err
			}
			sfConfigDir = value
		case "--expect-instance-url":
			value, err := takeExpectedInstanceURL(args, &i)
			if err != nil {
				return err
			}
			expectedInstanceURL = value
		case "--print":
			printOnly = true
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	cfg, err := readOrgConfig(projectRoot, alias)
	if err != nil {
		return err
	}
	endpoint, err := orgEndpointForAuth(cfg, expectedInstanceURL)
	if err != nil {
		return err
	}
	commandArgs := []string{"sf", "org", "login", "access-token", "--instance-url", endpoint.origin, "--alias", cfg.Alias, "--no-prompt"}
	if printOnly {
		// An enrolled listener has a separate TLS management origin. Resolve
		// its owner record again and check the selected origin at execution.
		if endpoint.managementOrigin != "" {
			command := []string{"glade", "org", "auth", alias, "--project", projectRoot, "--expect-instance-url", endpoint.origin}
			if sfConfigDir != "" {
				command = append(command, "--sf-config-dir", sfConfigDir)
			}
			_, err := fmt.Fprintln(w, shellCommand(command...))
			return err
		}
		tokenCommand := shellCommand("glade", "org", "token", alias, "--project", projectRoot, "--expect-instance-url", endpoint.origin)
		tokenEnv := shellEnvAssignment("SF_ACCESS_TOKEN", orgIDOrDefault(cfg)+"!") + `"$token"`
		env := []string{tokenEnv}
		if sfConfigDir != "" {
			env = append(env, shellEnvAssignment("SF_CONFIG_DIR", sfConfigDir))
		}
		_, err := fmt.Fprintf(w, "(token=$(%s) && %s %s)\n", tokenCommand, strings.Join(env, " "), shellCommand(commandArgs...))
		return err
	}
	status := endpoint.checkStatus(ctx, orgStatus{orgConfig: cfg, Status: "stopped"})
	if status.Status != "running" {
		return fmt.Errorf("org %q is not running", cfg.Alias)
	}
	token, err := endpoint.requestToken(ctx, cfg.UserID)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, commandArgs[0], commandArgs[1:]...)
	accessToken := sfAccessToken(cfg, token)
	cmd.Env = append(os.Environ(), "SF_ACCESS_TOKEN="+accessToken)
	if sfConfigDir != "" {
		cmd.Env = append(cmd.Env, "SF_CONFIG_DIR="+sfConfigDir)
	}
	// Login can write a new auth file after printing the account identity.
	// Hold this non-interactive command's result until both the old
	// and newly persisted credentials can be removed.
	before := redact.WithAuthDir(sfConfigDir, accessToken, token, orgIDOrDefault(cfg))
	var output, diagnostic loginOutput
	err = runCapturedHelperWith(ctx, cmd, w, stderr, &output, &diagnostic)
	credentials := before.WithCredentials(redact.WithAuthDir(sfConfigDir, accessToken, token, orgIDOrDefault(cfg)))
	return errors.Join(credentials.DiagnosticError(err), output.flush(w, credentials), diagnostic.flush(stderr, credentials))
}

// Login may save credentials after printing them. Spill large results privately
// until the final credential set is available, then replay them as a stream.
const maxLoginOutput = 1 << 20

type loginOutput struct {
	text           bytes.Buffer
	file           *os.File
	size, complete int64
	truncated      bool
}

func (o *loginOutput) Write(p []byte) (int, error) {
	if o.file == nil && len(p) > maxLoginOutput-o.text.Len() {
		file, err := openLoginSpill()
		if err != nil {
			return 0, err
		}
		o.file = file
	}
	var dst io.Writer = &o.text
	if o.file != nil {
		dst = o.file
	}
	n, err := dst.Write(p)
	if end := bytes.LastIndexByte(p[:n], '\n'); end >= 0 {
		o.complete = o.size + int64(end) + 1
	}
	o.size += int64(n)
	return n, err
}

func (o *loginOutput) Close() error { return nil }

func (o *loginOutput) CloseTruncated() error {
	o.truncated = true
	return nil
}

func (o *loginOutput) flush(w io.Writer, credentials redact.Redactor) error {
	var source io.Reader = &o.text
	if o.file != nil {
		defer o.file.Close()
		source = io.MultiReader(&o.text, io.NewSectionReader(o.file, 0, o.size-int64(o.text.Len())))
	} else if !o.truncated {
		if o.text.Len() == 0 {
			return nil
		}
		_, err := io.WriteString(w, credentials.DiagnosticText(o.text.String()))
		return err
	}
	length := o.size
	if o.truncated {
		length = o.complete
	}
	dest := &loginDiagnosticWriter{Writer: w, last: '\n'}
	stream := credentials.DiagnosticStream(dest)
	if _, err := io.Copy(stream, io.LimitReader(source, length)); err != nil {
		return err
	}
	if !o.truncated || o.size == 0 {
		return stream.Close()
	}
	if err := stream.CloseTruncated(); err != nil {
		return err
	}
	omission := "sf login output was truncated\n"
	if dest.last != '\n' {
		omission = "\n" + omission
	}
	_, err := io.WriteString(w, omission)
	return err
}

// Masking a multiline credential can consume the newline before a truncation notice.
type loginDiagnosticWriter struct {
	io.Writer
	last byte
}

func (w *loginDiagnosticWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if n > 0 {
		w.last = p[n-1]
	}
	return n, err
}

// sfAccessToken adds the "<org id>!" prefix that sf org login access-token
// requires. The local server accepts the prefixed form.
func sfAccessToken(cfg orgConfig, token string) string {
	return orgIDOrDefault(cfg) + "!" + token
}

func orgIDOrDefault(cfg orgConfig) string {
	if cfg.OrgID == "" {
		return defaultOrgID
	}
	return cfg.OrgID
}

func runOrgToken(ctx context.Context, args []string, w io.Writer) error {
	target, err := parseOrgAliasProject("token", args, w)
	if err != nil {
		return err
	}
	cfg, err := readOrgConfig(target.project, target.alias)
	if err != nil {
		return err
	}
	token, err := requestOrgAccessToken(ctx, cfg, target.expectedInstanceURL)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, token)
	return err
}

func requestOrgAccessToken(ctx context.Context, cfg orgConfig, expectedInstanceURL string) (string, error) {
	endpoint, err := orgEndpointForAuth(cfg, expectedInstanceURL)
	if err != nil {
		return "", err
	}
	return endpoint.requestToken(ctx, cfg.UserID)
}

func orgEndpointForAuth(cfg orgConfig, expectedInstanceURL string) (orgEndpoint, error) {
	endpoint, err := orgEndpointForConfig(cfg)
	if err != nil {
		return orgEndpoint{}, err
	}
	if expectedInstanceURL != "" && endpoint.origin != expectedInstanceURL {
		return orgEndpoint{}, errors.New("local org instance URL has changed; run glade org auth again")
	}
	return endpoint, nil
}

func (e orgEndpoint) requestToken(ctx context.Context, userID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.url("/services/oauth2/token"), strings.NewReader("grant_type=password"))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Glade-Client", "1")
	if userID != "" {
		req.Header.Set("X-GLADE-User-Id", userID)
	}
	if e.capability != "" {
		if err := e.requireCapabilityEndpoint(); err != nil {
			return "", err
		}
		req.Header.Set("X-Glade-Capability", e.capability)
	}
	client := e.client(5 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request local org access token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("request local org access token: HTTP %d", resp.StatusCode)
	}
	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode local org access token: %w", err)
	}
	if payload.AccessToken == "" {
		return "", errors.New("local org token response is missing an access token")
	}
	return payload.AccessToken, nil
}

type orgEndpoint struct {
	origin           string
	capability       string
	managementOrigin string
	transport        *http.Transport
}

func orgEndpointForConfig(cfg orgConfig) (orgEndpoint, error) {
	if cfg.ownerKey != nil {
		managed, found, err := readOrgManagement(*cfg.ownerKey)
		if found || err != nil {
			return managed, err
		}
	}
	if os.Getenv("GLADE_SERVER_CAPABILITY") != "" {
		if !orgCapabilityEndpointAllowed(cfg.InstanceURL) {
			return orgEndpoint{}, fmt.Errorf("refusing to send GLADE_SERVER_CAPABILITY to org URL %q: only loopback http(s) URLs without credentials are allowed", cfg.InstanceURL)
		}
		return orgEndpoint{}, errors.New("start the org with glade org start to use owner credentials (GLADE_SERVER_CAPABILITY_ADDR alone cannot verify the listener)")
	}
	return orgEndpoint{origin: cfg.InstanceURL}, nil
}

func parseOrgCapabilityOrigin(origin string) (netip.AddrPort, error) {
	instance, err := url.Parse(origin)
	if err != nil || instance.Scheme != "http" || instance.Opaque != "" || instance.User != nil ||
		instance.ForceQuery || instance.RawQuery != "" || strings.Contains(origin, "#") ||
		(instance.EscapedPath() != "" && instance.EscapedPath() != "/") {
		return netip.AddrPort{}, errors.New("expected a plain HTTP loopback origin")
	}
	address, err := netip.ParseAddrPort(instance.Host)
	if err != nil || !address.Addr().IsLoopback() || address.Addr().Zone() != "" || address.Port() == 0 {
		return netip.AddrPort{}, errors.New("expected a literal loopback address with a port")
	}
	return address, nil
}

func (e orgEndpoint) url(path string) string {
	if e.managementOrigin != "" {
		return e.managementOrigin + path
	}
	return strings.TrimRight(e.origin, "/") + path
}

func (e orgEndpoint) client(timeout time.Duration) http.Client {
	client := http.Client{
		Timeout:       timeout,
		CheckRedirect: orgCheckRedirect,
	}
	if e.capability != "" || e.managementOrigin != "" {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	if e.transport != nil {
		client.Transport = e.transport
	}
	return client
}

// Allow credential-free org requests to follow cross-origin redirects.
func orgCheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) == 0 || len(via) >= 10 || req.URL.User != nil {
		return http.ErrUseLastResponse
	}
	original := via[0]
	if !sameOrgOrigin(req.URL, original.URL) {
		if original.URL.User != nil {
			return http.ErrUseLastResponse
		}
		for _, header := range []string{"Authorization", "Proxy-Authorization", "Cookie", "X-Glade-Capability", "X-Glade-User-Id"} {
			if original.Header.Get(header) != "" {
				return http.ErrUseLastResponse
			}
		}
	}
	if !sameOrgOrigin(req.URL, via[len(via)-1].URL) {
		// Keep the previous request URL inside its own origin.
		req.Header.Del("Referer")
	}
	return nil
}

func sameOrgOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && strings.EqualFold(a.Host, b.Host)
}

// orgCapabilityEndpointAllowed reports whether raw is a local server endpoint
// that may receive the server capability: http(s), a loopback literal or exactly
// "localhost", no userinfo and no fragment. Org URLs come from project-local
// files, so they are untrusted.
func orgCapabilityEndpointAllowed(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil || u.Fragment != "" || u.RawFragment != "" || strings.Contains(raw, "#") {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := u.Hostname()
	if host == "" || u.Host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// requireCapabilityEndpoint applies the loopback endpoint gate to every request
// that carries a capability, in addition to the owner-enrolled origin checks.
func (e orgEndpoint) requireCapabilityEndpoint() error {
	if target := e.url(""); !orgCapabilityEndpointAllowed(target) {
		return fmt.Errorf("refusing to send capability to org URL %q: only loopback http(s) URLs without credentials are allowed", target)
	}
	return nil
}

type orgAliasProject struct {
	alias               string
	project             string
	expectedInstanceURL string
}

func takeExpectedInstanceURL(args []string, index *int) (string, error) {
	const message = "--expect-instance-url requires a value"
	value, err := takeFlagValue(args, index, message)
	if err != nil || value == "" {
		return "", flagparse.UsageError(message)
	}
	return value, nil
}

func parseOrgAliasProject(command string, args []string, w io.Writer) (orgAliasProject, error) {
	if len(args) == 0 {
		return orgAliasProject{}, usageErrorf("usage: glade org %s <alias> [--project <root>]", command)
	}
	target := orgAliasProject{alias: args[0], project: "."}
	if err := validateOrgAlias(target.alias); err != nil {
		return orgAliasProject{}, err
	}
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return orgAliasProject{}, err
			}
			target.project = value
		case "--expect-instance-url":
			if command != "token" {
				return orgAliasProject{}, usageErrorf("unknown flag %q", args[i])
			}
			value, err := takeExpectedInstanceURL(args, &i)
			if err != nil {
				return orgAliasProject{}, err
			}
			target.expectedInstanceURL = value
		case "--json", "-j":
			if command == "start" {
				return orgAliasProject{}, jsonOutputConflict("org start")
			}
			requestJSONOutput(w, true)
		case "--progress", "--progress-json", "--no-progress", "--quiet":
		default:
			return orgAliasProject{}, usageErrorf("unknown flag %q", args[i])
		}
	}
	return target, nil
}

func parseOrgAliasProjectAndJSON(command string, args []string, w io.Writer) (string, string, bool, error) {
	if len(args) == 0 {
		return "", "", false, usageErrorf("usage: glade org %s <alias> [--project <root>] [--json]", command)
	}
	alias := args[0]
	if err := validateOrgAlias(alias); err != nil {
		return "", "", false, err
	}
	projectRoot := "."
	jsonOut := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return "", "", false, err
			}
			projectRoot = value
		default:
			return "", "", false, usageErrorf("unknown flag %q", args[i])
		}
	}
	return alias, projectRoot, jsonOut, nil
}

func validateOrgAlias(alias string) error {
	if strings.TrimSpace(alias) == "" {
		return flagparse.UsageError("org alias is required")
	}
	if strings.ContainsAny(alias, `/\`) || alias == "." || alias == ".." {
		return usageErrorf("invalid org alias %q", alias)
	}
	return nil
}

func orgConfigPath(projectRoot, alias string) string {
	return filepath.Join(projectRoot, ".glade", "orgs", alias, "org.json")
}

func orgDBPath(projectRoot, dbPath string) string {
	if filepath.IsAbs(dbPath) {
		return dbPath
	}
	return filepath.Join(projectRoot, dbPath)
}

func writeOrgConfig(projectRoot string, cfg orgConfig) error {
	path := orgConfigPath(projectRoot, cfg.Alias)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

var errInvalidOrgID = errors.New("invalid org id")

func readOrgConfig(projectRoot, alias string) (orgConfig, error) {
	data, err := os.ReadFile(orgConfigPath(projectRoot, alias))
	if err != nil {
		return orgConfig{}, err
	}
	var cfg orgConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return orgConfig{}, err
	}
	if cfg.OrgID != "" && storage.ValidateID(storage.ID(cfg.OrgID)) != nil {
		return cfg, fmt.Errorf("org %q: %w", alias, errInvalidOrgID)
	}
	cfg.ownerKey = &orgListenerKey{project: projectRoot, alias: alias}
	return cfg, nil
}

func loadOrgConfigs(projectRoot string, stderr io.Writer) (orgs, invalid []orgConfig, err error) {
	root := filepath.Join(projectRoot, ".glade", "orgs")
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	orgs = []orgConfig{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		cfg, err := readOrgConfig(projectRoot, entry.Name())
		if os.IsNotExist(err) {
			continue
		}
		if errors.Is(err, errInvalidOrgID) {
			fmt.Fprintf(stderr, "warning: %v\n", err)
			invalid = append(invalid, cfg)
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		orgs = append(orgs, cfg)
	}
	sort.Slice(orgs, func(i, j int) bool {
		return orgs[i].Alias < orgs[j].Alias
	})
	return orgs, invalid, nil
}

func nextOrgAddr(projectRoot string, stderr io.Writer) (string, error) {
	orgs, invalid, err := loadOrgConfigs(projectRoot, stderr)
	if err != nil {
		return "", err
	}
	// An invalid ID does not free the alias's configured port.
	used := map[int]bool{}
	for _, cfg := range append(orgs, invalid...) {
		host, portText, err := net.SplitHostPort(cfg.Addr)
		if err != nil || host != defaultOrgHost {
			continue
		}
		port, err := strconv.Atoi(portText)
		if err == nil {
			used[port] = true
		}
	}
	for port := defaultOrgPort; port < 65536; port++ {
		if !used[port] {
			return net.JoinHostPort(defaultOrgHost, strconv.Itoa(port)), nil
		}
	}
	return "", errors.New("no default org ports available")
}

func checkOrgStatus(ctx context.Context, cfg orgConfig) orgStatus {
	status := orgStatus{orgConfig: cfg, Status: "stopped"}
	endpoint, err := orgEndpointForConfig(cfg)
	if err != nil {
		status.Error = err.Error()
		return status
	}
	return endpoint.checkStatus(ctx, status)
}

func (e orgEndpoint) checkStatus(ctx context.Context, status orgStatus) orgStatus {
	if e.managementOrigin != "" {
		status.InstanceURL = e.origin
		status.Addr = strings.TrimPrefix(e.origin, "http://")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.url("/services/oauth2/userinfo"), nil)
	if err != nil {
		status.Error = err.Error()
		return status
	}
	req.Header.Set("X-Glade-Client", "1")
	if e.managementOrigin != "" {
		if err := e.requireCapabilityEndpoint(); err != nil {
			status.Error = err.Error()
			return status
		}
		req.Header.Set("X-Glade-Capability", e.capability)
	}
	client := e.client(750 * time.Millisecond)
	resp, err := client.Do(req)
	if err != nil {
		status.Error = err.Error()
		return status
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if !isGladeUserinfo(resp.Body) {
			status.Error = "response is not a Glade userinfo body"
			return status
		}
		status.Status = "running"
		return status
	}
	status.Error = resp.Status
	return status
}

// isGladeUserinfo checks for a complete Glade userinfo document and an HTTP(S)
// profile URL with the identity path /id/<org id>/<user id>.
func isGladeUserinfo(body io.Reader) bool {
	const maxUserinfoBytes = 64 * 1024
	data, err := io.ReadAll(io.LimitReader(body, maxUserinfoBytes+1))
	if err != nil || len(data) > maxUserinfoBytes {
		return false
	}

	var payload struct {
		OrganizationID string `json:"organization_id"`
		UserID         string `json:"user_id"`
		Profile        string `json:"profile"`
	}
	if err := json.Unmarshal(data, &payload); err != nil || payload.OrganizationID == "" || payload.UserID == "" {
		return false
	}
	profile, err := url.Parse(payload.Profile)
	return err == nil && (profile.Scheme == "http" || profile.Scheme == "https") &&
		profile.Hostname() != "" && !strings.ContainsAny(payload.Profile, "?#") &&
		profile.EscapedPath() == "/id/"+payload.OrganizationID+"/"+payload.UserID
}

func writeOrgJSON(w io.Writer, command string, value any) error {
	return writeCLIJSONEnvelope(w, cliJSONEnvelope{
		Command:  command,
		Status:   "passed",
		ExitCode: 0,
		Data:     value,
	})
}

func shellEnvAssignment(name, value string) string {
	return name + "=" + shellQuoteArg(value)
}
