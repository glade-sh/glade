package gladecli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/project"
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
	if len(args) == 0 || isHelpArg(args[0]) {
		return errors.New("usage: glade org create|list|status|start|auth|token|suggest ...")
	}
	switch args[0] {
	case "create":
		return runOrgCreate(args[1:], w)
	case "suggest":
		return runOrgSuggest(args[1:], w)
	case "list":
		return runOrgList(args[1:], w)
	case "status":
		return runOrgStatus(ctx, args[1:], w)
	case "start":
		return runOrgStart(ctx, args[1:], w, progressW)
	case "auth":
		return runOrgAuth(ctx, args[1:], w)
	case "token":
		return runOrgToken(ctx, args[1:], w)
	default:
		return errors.New("usage: glade org create|list|status|start|auth|token|suggest ...")
	}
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
		case "--json":
			jsonOut = true
		case "--help", "-h":
			_, err := fmt.Fprintln(w, "usage: glade org suggest [--project <root>] [--json]")
			return err
		default:
			return fmt.Errorf("unknown flag %q", args[i])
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

func runOrgCreate(args []string, w io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: glade org create <alias> [--project <root>] [--db <path>] [--addr <host:port>] [--json]")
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
		case "--json":
			jsonOut = true
		default:
			return fmt.Errorf("unknown flag %q", args[i])
		}
	}
	if dbPath == "" {
		dbPath = filepath.Join(".glade", "orgs", alias+".sqlite")
	}
	dbOpenPath := orgDBPath(projectRoot, dbPath)
	if addr == "" {
		var err error
		addr, err = nextOrgAddr(projectRoot)
		if err != nil {
			return err
		}
	}
	if err := validateServerBindAllowed(addr); err != nil {
		return err
	}
	store, _, err := openDBStore(dbOpenPath, projectRoot)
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

func runOrgList(args []string, w io.Writer) error {
	jsonOut := false
	projectRoot := "."
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOut = true
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return err
			}
			projectRoot = value
		default:
			return fmt.Errorf("unknown flag %q", args[i])
		}
	}
	orgs, err := loadOrgConfigs(projectRoot)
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
	alias, projectRoot, jsonOut, err := parseOrgAliasProjectAndJSON("status", args)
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
	target, err := parseOrgAliasProject("start", args)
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

func runOrgAuth(ctx context.Context, args []string, w io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: glade org auth <alias> [--sf-config-dir <path>] [--print]")
	}
	alias := args[0]
	if err := validateOrgAlias(alias); err != nil {
		return err
	}
	projectRoot := "."
	sfConfigDir := ""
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
		case "--print":
			printOnly = true
		default:
			return fmt.Errorf("unknown flag %q", args[i])
		}
	}
	cfg, err := readOrgConfig(projectRoot, alias)
	if err != nil {
		return err
	}
	endpoint, err := orgEndpointForConfig(cfg)
	if err != nil {
		return err
	}
	commandArgs := []string{"sf", "org", "login", "access-token", "--instance-url", endpoint.origin, "--alias", cfg.Alias, "--no-prompt"}
	if printOnly {
		// An enrolled listener has a separate TLS management origin. Resolve
		// its owner record again when the printed command runs.
		if endpoint.managementOrigin != "" && endpoint.managementOrigin != endpoint.origin {
			command := []string{"glade", "org", "auth", alias, "--project", projectRoot}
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
	cmd.Stdout = w
	cmd.Stderr = w
	cmd.Env = append(os.Environ(), "SF_ACCESS_TOKEN="+sfAccessToken(cfg, token))
	if sfConfigDir != "" {
		cmd.Env = append(cmd.Env, "SF_CONFIG_DIR="+sfConfigDir)
	}
	return cmd.Run()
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
	target, err := parseOrgAliasProject("token", args)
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
	endpoint, err := orgEndpointForConfig(cfg)
	if err != nil {
		return "", err
	}
	if expectedInstanceURL != "" && endpoint.origin != expectedInstanceURL {
		return "", errors.New("local org instance URL has changed; run glade org auth again")
	}
	return endpoint.requestToken(ctx, cfg.UserID)
}

func (e orgEndpoint) requestToken(ctx context.Context, userID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.url("/services/oauth2/token"), strings.NewReader("grant_type=password"))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Glade-Client", "1")
	req.Header.Set("X-GLADE-User-Id", userID)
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
	capability := os.Getenv("GLADE_SERVER_CAPABILITY")
	if capability == "" {
		return orgEndpoint{origin: cfg.InstanceURL}, nil
	}
	if !orgCapabilityEndpointAllowed(cfg.InstanceURL) {
		return orgEndpoint{}, fmt.Errorf("refusing to send GLADE_SERVER_CAPABILITY to org URL %q: only loopback http(s) URLs without credentials are allowed", cfg.InstanceURL)
	}
	// A manual listener has no owner record. Only the independently selected
	// address may act as both its API and its management origin.
	trusted, err := netip.ParseAddrPort(os.Getenv("GLADE_SERVER_CAPABILITY_ADDR"))
	if err != nil || !trusted.Addr().IsLoopback() || trusted.Addr().Zone() != "" || trusted.Port() == 0 {
		return orgEndpoint{}, errors.New("set GLADE_SERVER_CAPABILITY_ADDR to the trusted loopback IP and port, or start the org with glade org start")
	}
	address, err := parseOrgCapabilityOrigin(cfg.InstanceURL)
	if err != nil || address != trusted {
		return orgEndpoint{}, errors.New("org URL must match GLADE_SERVER_CAPABILITY_ADDR")
	}
	origin := server.URL(trusted.String())
	return orgEndpoint{
		origin:           origin,
		managementOrigin: origin,
		capability:       capability,
		transport:        &http.Transport{DisableKeepAlives: true},
	}, nil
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
		CheckRedirect: orgNoRedirect,
	}
	if e.transport != nil {
		client.Transport = e.transport
	}
	return client
}

// orgNoRedirect stops org requests from following redirects, so request headers
// cannot be forwarded to another host.
func orgNoRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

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

func parseOrgAliasProject(command string, args []string) (orgAliasProject, error) {
	if len(args) == 0 {
		return orgAliasProject{}, fmt.Errorf("usage: glade org %s <alias> [--project <root>]", command)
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
				return orgAliasProject{}, fmt.Errorf("unknown flag %q", args[i])
			}
			value, err := takeFlagValue(args, &i, "--expect-instance-url requires a value")
			if err != nil || value == "" {
				return orgAliasProject{}, errors.New("--expect-instance-url requires a value")
			}
			target.expectedInstanceURL = value
		case "--progress", "--progress-json", "--no-progress", "--quiet":
		default:
			return orgAliasProject{}, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	return target, nil
}

func parseOrgAliasProjectAndJSON(command string, args []string) (string, string, bool, error) {
	if len(args) == 0 {
		return "", "", false, fmt.Errorf("usage: glade org %s <alias> [--project <root>] [--json]", command)
	}
	alias := args[0]
	if err := validateOrgAlias(alias); err != nil {
		return "", "", false, err
	}
	projectRoot := "."
	jsonOut := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOut = true
		case "--project":
			value, err := takeFlagValue(args, &i, "--project requires a value")
			if err != nil {
				return "", "", false, err
			}
			projectRoot = value
		default:
			return "", "", false, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	return alias, projectRoot, jsonOut, nil
}

func validateOrgAlias(alias string) error {
	if strings.TrimSpace(alias) == "" {
		return errors.New("org alias is required")
	}
	if strings.ContainsAny(alias, `/\`) || alias == "." || alias == ".." {
		return fmt.Errorf("invalid org alias %q", alias)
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

func readOrgConfig(projectRoot, alias string) (orgConfig, error) {
	data, err := os.ReadFile(orgConfigPath(projectRoot, alias))
	if err != nil {
		return orgConfig{}, err
	}
	var cfg orgConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return orgConfig{}, err
	}
	if cfg.OrgID != "" {
		if err := storage.ValidateID(storage.ID(cfg.OrgID)); err != nil {
			return orgConfig{}, fmt.Errorf("invalid org id: %w", err)
		}
	}
	cfg.ownerKey = &orgListenerKey{project: projectRoot, alias: alias}
	return cfg, nil
}

func loadOrgConfigs(projectRoot string) ([]orgConfig, error) {
	root := filepath.Join(projectRoot, ".glade", "orgs")
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	orgs := []orgConfig{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		cfg, err := readOrgConfig(projectRoot, entry.Name())
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		orgs = append(orgs, cfg)
	}
	sort.Slice(orgs, func(i, j int) bool {
		return orgs[i].Alias < orgs[j].Alias
	})
	return orgs, nil
}

func nextOrgAddr(projectRoot string) (string, error) {
	orgs, err := loadOrgConfigs(projectRoot)
	if err != nil {
		return "", err
	}
	used := map[int]bool{}
	for _, cfg := range orgs {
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
		status.Status = "running"
		return status
	}
	status.Error = resp.Status
	return status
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
