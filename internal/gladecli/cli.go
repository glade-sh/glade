package gladecli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/codeintel"
	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/frontendcache"
	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/lsp"
	"github.com/glade-sh/glade/internal/orgdescribe"
	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/pluginhost"
	"github.com/glade-sh/glade/internal/profile"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/redact"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/semanticcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

var Version = "0.0.0-dev"

var errCLIConfig = errors.New("cli config error")

var (
	checkGenerationValidationHookMu sync.RWMutex
	checkGenerationValidationHook   func()
	checkSemanticIdentityHookMu     sync.RWMutex
	checkSemanticIdentityHook       func()
	checkSemanticResults            = semanticcache.NewManager(semanticcache.Limits{MaxEntries: 8, MaxBytes: 512 << 20})
)

func setCheckGenerationValidationHookForTesting(hook func()) func() {
	checkGenerationValidationHookMu.Lock()
	previous := checkGenerationValidationHook
	checkGenerationValidationHook = hook
	checkGenerationValidationHookMu.Unlock()
	return func() {
		checkGenerationValidationHookMu.Lock()
		checkGenerationValidationHook = previous
		checkGenerationValidationHookMu.Unlock()
	}
}

func invokeCheckGenerationValidationHook() {
	checkGenerationValidationHookMu.RLock()
	hook := checkGenerationValidationHook
	checkGenerationValidationHookMu.RUnlock()
	if hook != nil {
		hook()
	}
}

func setCheckSemanticIdentityHookForTesting(hook func()) func() {
	checkSemanticIdentityHookMu.Lock()
	previous := checkSemanticIdentityHook
	checkSemanticIdentityHook = hook
	checkSemanticIdentityHookMu.Unlock()
	return func() {
		checkSemanticIdentityHookMu.Lock()
		checkSemanticIdentityHook = previous
		checkSemanticIdentityHookMu.Unlock()
	}
}

func invokeCheckSemanticIdentityHook() {
	checkSemanticIdentityHookMu.RLock()
	hook := checkSemanticIdentityHook
	checkSemanticIdentityHookMu.RUnlock()
	if hook != nil {
		hook()
	}
}

type versionInfo struct {
	Version     string `json:"version"`
	Go          string `json:"go"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Commit      string `json:"commit"`
	SemanticABI string `json:"semanticABI"`
	PlatformABI string `json:"platformABI"`
}

type cliJSONEnvelope struct {
	SchemaVersion string   `json:"schemaVersion"`
	Command       string   `json:"command"`
	Status        string   `json:"status"`
	ExitCode      int      `json:"exitCode"`
	Project       any      `json:"project,omitempty"`
	Summary       any      `json:"summary,omitempty"`
	Diagnostics   any      `json:"diagnostics,omitempty"`
	Artifacts     []any    `json:"artifacts,omitempty"`
	Timings       any      `json:"timings,omitempty"`
	Suggestions   []string `json:"suggestions,omitempty"`
	Tests         any      `json:"tests,omitempty"`
	Data          any      `json:"data,omitempty"`
}

const cliJSONSchemaVersion = "1.0"

func writeCLIJSONEnvelope(w io.Writer, env cliJSONEnvelope) error {
	return writeParseCLIJSONEnvelope(w, env)
}

func statusForOK(ok bool) string {
	if ok {
		return "passed"
	}
	return "failed"
}

func exitCodeForOK(ok bool) int {
	if ok {
		return 0
	}
	return 1
}

func cliExitCode(err error) int {
	var usage flagparse.UsageError
	var unknown unknownCommandError
	if errors.As(err, &usage) || errors.As(err, &unknown) {
		return 2
	}
	if errors.Is(err, errCLIConfig) {
		return 3
	}
	return 1
}

func progressModeForFlags(jsonOut, progress, progressJSON, noProgress bool) cliui.ProgressMode {
	switch {
	case progressJSON:
		return cliui.ProgressJSON
	case progress:
		return cliui.ProgressVisible
	case noProgress || jsonOut:
		return cliui.ProgressOff
	default:
		return cliui.ProgressAuto
	}
}

func diagnosticsJSON(projectRoot string, diags []diagnostic.Diagnostic) []map[string]any {
	out := []map[string]any{}
	for _, diag := range diags {
		row := map[string]any{
			"severity": diag.Severity,
			"message":  diag.Message,
		}
		if diag.Code != "" {
			row["code"] = diag.Code
			row["docs"] = "https://glade.sh/guide/errors#" + strings.ToLower(diag.Code)
		}
		if diag.File != "" {
			row["file"] = cliui.ProjectRelativePath(projectRoot, diag.File)
		}
		if diag.Component != "" {
			row["component"] = diag.Component
		}
		if diag.Range != nil {
			// A measured native diagnostic with native line 0 is a component
			// error that Salesforce reports with no lineNumber and no
			// columnNumber. Its row carries only the editor range.
			//
			// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:2 deploy 49.0
			// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:6 deploy 50.0
			// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:132 deploy 68.0
			if diag.NativeMessage == "" || diag.NativeLine == nil || *diag.NativeLine != 0 {
				row["line"] = diag.Range.Start.Line
				row["column"] = diag.Range.Start.Column
			}
			row["range"] = diag.Range
		}
		if pos := diag.NativePosition; pos != nil {
			// The compiler can count columns after removing comments.
			// Only the physical range carries source byte offsets.
			row["nativePosition"] = diagnostic.Position{Line: pos.Line, Column: pos.Column}
		}
		if why := diagnosticWhy(diag.Code); why != "" {
			row["why"] = why
		}
		if try := diagnosticTry(diag.Code); len(try) > 0 {
			row["try"] = try
		}
		out = append(out, row)
	}
	return out
}

func diagnosticWhy(code string) string {
	switch code {
	case "GLADESEMA002":
		return "The Apex type reference is not present in local Apex, schema, or platform symbols."
	case "GLADESCHEMA001":
		return "Glade could not load local Salesforce metadata for this project."
	default:
		return ""
	}
}

func diagnosticTry(code string) []string {
	switch code {
	case "GLADESEMA002", "GLADESCHEMA001":
		return []string{"glade schema load --project .", "glade check --project ."}
	default:
		return nil
	}
}

// siblingDependenciesFlag opts in to resolving declared SFDX package
// dependencies from sibling project directories (off by default).
const siblingDependenciesFlag = "--sibling-dependencies"

// applySiblingDependenciesFlag removes the global --sibling-dependencies flag
// (anywhere before a "--" terminator) and records the choice in the environment
// so every project load in this process and its children sees it.
func applySiblingDependenciesFlag(args []string) []string {
	out := args[:0:0]
	for i, arg := range args {
		if arg == "--" {
			out = append(out, args[i:]...)
			break
		}
		if arg == siblingDependenciesFlag {
			_ = os.Setenv(project.SiblingDependencyScanEnvVar, "1")
			continue
		}
		out = append(out, arg)
	}
	return out
}

// platformNamespaceGatedCommand reports a command whose platform view leaves
// the ConnectApi and Slack stubs out until the project names them (typesys
// platform_gate.go): the commands that run, check or serve Apex.
func platformNamespaceGatedCommand(command string) bool {
	switch command {
	case "test", "exec", "check", "server":
		return true
	}
	return false
}

func runCommand(ctx context.Context, args []string, stdout, stderr io.Writer, fail func(error) int) int {
	if len(args) == 0 {
		if err := cliui.WriteHelp(stdout); err != nil {
			return fail(err)
		}
		return 0
	}
	if isHelpArg(args[0]) {
		var err error
		if args, err = parseHelpFlags(args, stdout); err != nil {
			return fail(err)
		}
	} else if _, help := helpRequestTopic(args); help {
		// The command's arguments keep their value boundaries.
		if err := parseCommandHelpFlags(args, stdout); err != nil {
			return fail(err)
		}
	}
	if isHelpArg(args[0]) {
		if err := printHelpTopic(stdout, args[1:]); err != nil {
			return fail(err)
		}
		return 0
	}
	if topic, ok := helpRequestTopic(args); ok {
		if err := printHelpTopic(stdout, topic); err != nil {
			return fail(err)
		}
		return 0
	}

	if !platformNamespaceGatedCommand(args[0]) {
		// Editor, inspection and report commands read whole platform tables;
		// they keep the gated ConnectApi and Slack stubs as before the gate.
		typesys.RequestAllGatedNamespaces()
	}

	switch args[0] {
	case "version", "--version":
		if err := runVersion(args[1:], args[0] == "--version", stdout); err != nil {
			return fail(err)
		}
		return 0
	case "update":
		if err := runUpdate(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "completion":
		if err := runCompletion(args[1:], stdout); err != nil {
			return fail(err)
		}
		return 0
	case "examples":
		if err := runExamples(args[1:], stdout); err != nil {
			return fail(err)
		}
		return 0
	case "explain":
		operands, err := parseJSONOnlyFlags("glade explain", args[1:], stdout)
		if err != nil {
			return fail(err)
		}
		if len(operands) != 1 {
			return fail(flagparse.UsageError("usage: glade explain <error-code>"))
		}
		if err := cliui.WriteErrorCodeHelp(stdout, operands[0]); err != nil {
			return fail(err)
		}
		return 0
	case "support":
		operands, err := parseJSONOnlyFlags("glade support", args[1:], stdout)
		if err != nil {
			return fail(err)
		}
		if len(operands) > 0 {
			return fail(flagparse.UsageError("usage: glade support"))
		}
		if err := cliui.WriteSupportHelp(stdout); err != nil {
			return fail(err)
		}
		return 0
	case "doctor":
		code, err := runDoctor(ctx, args[1:], stdout)
		if err != nil {
			return fail(err)
		}
		return code
	case "config":
		if err := runConfig(".", args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "init":
		if err := runConfigInit(".", args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "toolchain":
		if err := runToolchain(ctx, args[1:], stdout); err != nil {
			return fail(err)
		}
		return 0
	case "parse":
		result, err := runParse(ctx, args[1:], stdout, stderr)
		if err != nil {
			return fail(err)
		}
		if result.HasErrors() {
			return 1
		}
		return 0
	case "inspect":
		index, err := runInspect(ctx, args[1:], stdout, stderr)
		if err != nil {
			return fail(err)
		}
		if index.HasErrors() {
			return 1
		}
		return 0
	case "schema":
		if err := runSchema(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "check":
		result, err := runCheck(ctx, args[1:], stdout, stderr)
		if err != nil {
			return fail(err)
		}
		if result.HasErrors() {
			return 1
		}
		return 0
	case "exec":
		if err := runExecWithProjectLoader(ctx, args[1:], stdout, stderr, loadExecProject); err != nil {
			return fail(err)
		}
		return 0
	case "test":
		result, err := runTest(ctx, args[1:], stdout, stderr)
		if err != nil {
			return fail(err)
		}
		code := testCommandExitCode(result, nil)
		if code != 0 {
			hint := func() { writeTestOrgSetupHint(stderr, args[1:], result) }
			// The hint searches the whole project. A staged report is written
			// when the command returns, so the search follows it.
			if output, ok := stagedJSONOutput(stdout); ok {
				output.followUp = hint
			} else {
				hint()
			}
		}
		return code
	case "dev":
		result, ranTests, err := runDev(ctx, args[1:], stdout, stderr)
		if errors.Is(err, errDevWatchStoppedWaiting) {
			return 1
		}
		if err != nil {
			return fail(err)
		}
		if ranTests {
			return testCommandExitCode(result, nil)
		}
		return 0
	case "tui":
		if err := runTUI(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "report":
		if err := runReport(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "refactor":
		if err := runRefactor(args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "lsp":
		if err := runLSP(ctx, args[1:], stdout); err != nil {
			return fail(err)
		}
		return 0
	case "profile":
		if err := runProfile(ctx, args[1:], stdout); err != nil {
			return fail(err)
		}
		return 0
	case "debug":
		if err := runDebug(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "editor":
		if err := runEditor(ctx, args[1:], stdout); err != nil {
			return fail(err)
		}
		return 0
	case "dap":
		if err := runDAP(ctx, args[1:], os.Stdin, stdout); err != nil {
			return fail(err)
		}
		return 0
	case "package":
		if err := runPackage(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "server":
		if err := runServer(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "org":
		if err := runOrg(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "playground":
		if err := runPlayground(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "db":
		if err := runDB(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	case "plugins":
		if err := runPlugins(ctx, args[1:], stdout, stderr); err != nil {
			return fail(err)
		}
		return 0
	default:
		message := fmt.Sprintf("unknown command %q", args[0])
		if suggestion := flagparse.Suggest(args[0], cliui.CommandNames()); suggestion != "" {
			message += fmt.Sprintf("; did you mean %q?", suggestion)
		}
		return fail(unknownCommandError(redact.New().DiagnosticText(message)))
	}
}

func printHelpTopic(w io.Writer, args []string) error {
	if len(args) == 0 {
		return cliui.WriteHelp(w)
	}
	switch args[0] {
	case "help", "-h", "--help":
		return cliui.WriteHelp(w)
	case "commands":
		return cliui.WriteCommandsHelp(w)
	case "workflows":
		return cliui.WriteWorkflowsHelp(w)
	case "exit-codes":
		return cliui.WriteExitCodesHelp(w)
	case "test":
		return writeTestHelp(w)
	case "schema":
		if len(args) >= 3 && args[1] == "import" && args[2] == "describe" {
			return writeSchemaImportDescribeHelp(w)
		}
	case "dev":
		if len(args) >= 2 && args[1] == "vf" {
			printDevVFHelp(w)
			return nil
		}
		if len(args) >= 2 && args[1] == "lwc" {
			printDevLWCHelp(w)
			return nil
		}
	}
	if _, ok := cliui.FindCommandHelp(args[0]); !ok {
		return usageErrorf("unknown help topic %q", args[0])
	}
	return cliui.WriteCommandHelp(w, args)
}

func isHelpArg(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}

func writeCommandError(w io.Writer, command string, err error) {
	fmt.Fprintf(w, "glade: %s\n", commandErrorMessage(command, err))
}

func commandErrorMessage(command string, err error) string {
	message := err.Error()
	if !strings.Contains(message, "did you mean") {
		if suggestion := suggestFlagForCommand(command, message); suggestion != "" {
			message += fmt.Sprintf("; did you mean %q?", suggestion)
		}
	}
	// These commands present Glade's own diagnostics. Native program
	// diagnostics from test, exec and the compiler retain their original text.
	switch command {
	case "completion", "config", "doctor", "editor", "explain", "init", "org", "plugins", "support", "toolchain", "update", "version":
		return redact.New().DiagnosticText(message)
	}
	var listenErr *net.OpError
	if errors.As(err, &listenErr) && listenErr.Op == "listen" || errors.Is(err, fs.ErrPermission) || errors.Is(err, fs.ErrNotExist) {
		return redact.New().DiagnosticText(message)
	}
	return message
}

func suggestFlagForCommand(command, message string) string {
	if !strings.HasPrefix(message, "unknown flag ") {
		return ""
	}
	flag := quotedValue(message)
	if flag == "" {
		return ""
	}
	ref, ok := cliui.FindCommandHelp(command)
	if !ok {
		return ""
	}
	candidates := make([]string, 0, len(ref.Flags))
	for _, flagHelp := range ref.Flags {
		candidates = append(candidates, flagHelp.Name)
	}
	return flagparse.Suggest(flag, candidates)
}

func quotedValue(message string) string {
	start := strings.IndexByte(message, '"')
	if start < 0 {
		return ""
	}
	end := strings.IndexByte(message[start+1:], '"')
	if end < 0 {
		return ""
	}
	return message[start+1 : start+1+end]
}

func shellCommand(args ...string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, shellQuoteArg(arg))
	}
	return strings.Join(quoted, " ")
}

func shellQuoteArg(arg string) string {
	if arg == "" {
		return "''"
	}
	// Leave only words POSIX sh reads literally unquoted. A denylist misses
	// characters such as '#', which starts a comment at the start of a word.
	if strings.IndexFunc(arg, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("@%+=:,./_-", r))
	}) < 0 {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", "'\\''") + "'"
}

func takeFlagValue(args []string, index *int, message string) (string, error) {
	if *index+1 >= len(args) || flagTokenMissingValue(args[*index+1]) {
		return "", flagparse.UsageError(message)
	}
	*index++
	return args[*index], nil
}

// takePathFlagValue takes the next argument literally: a path may start with
// a dash, or be spelled like a flag.
func takePathFlagValue(args []string, index *int, message string) (string, error) {
	if *index+1 >= len(args) {
		return "", flagparse.UsageError(message)
	}
	*index++
	return args[*index], nil
}

func flagTokenMissingValue(value string) bool {
	return strings.HasPrefix(value, "-") && value != "-"
}

func helpRequestTopic(args []string) ([]string, bool) {
	if len(args) < 2 {
		return nil, false
	}
	if _, ok := cliui.FindCommandHelp(args[0]); !ok {
		return nil, false
	}
	for i := 1; i < len(args); i++ {
		if args[i] == "--" {
			break
		}
		if !isHelpArg(args[i]) {
			continue
		}
		topic := []string{args[0]}
		for _, arg := range args[1:i] {
			if strings.HasPrefix(arg, "-") {
				continue
			}
			topic = append(topic, arg)
		}
		return topic, true
	}
	return nil, false
}

func runVersion(args []string, showBuildIdentity bool, w io.Writer) error {
	parsed, err := flagparse.New("glade version").
		Bool("json", "j").
		Parse(args)
	if err != nil {
		return err
	}
	jsonOut := requestJSONOutput(w, parsed.Bool("json"))
	if !jsonOut && !showBuildIdentity {
		_, err := fmt.Fprintf(w, "glade %s\n", Version)
		return err
	}

	info := versionInfo{
		Version:     Version,
		Go:          runtime.Version(),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Commit:      "unknown",
		SemanticABI: sema.SemanticABI,
		PlatformABI: sema.PlatformABI,
	}
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range build.Settings {
			if setting.Key == "vcs.revision" {
				info.Commit = setting.Value
				break
			}
		}
	}

	if jsonOut {
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:  "version",
			Status:   "passed",
			ExitCode: 0,
			Data:     info,
		})
	}
	_, err = fmt.Fprintf(w, "glade %s commit=%s semanticABI=%s platformABI=%s\n",
		info.Version, info.Commit, info.SemanticABI, info.PlatformABI)
	return err
}

func runPackage(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) == 0 {
		return flagparse.UsageError("usage: glade package build|info|validate|diff|capture ...")
	}

	switch args[0] {
	case "build":
		return runPackageBuild(ctx, args[1:], w, progressW)
	case "info":
		return runPackageInfo(args[1:], w)
	case "validate":
		return runPackageValidate(args[1:], w)
	case "diff":
		return runPackageDiff(args[1:], w)
	case "capture":
		return runPackageCaptureBridge(ctx, args[1:], w, progressW)
	default:
		return flagparse.UsageError("usage: glade package build|info|validate|diff|capture ...")
	}
}

func runPackageCaptureBridge(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	state, err := pluginhost.NewStore(pluginhost.DefaultRoot()).ReadInstalled()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	plugin, ok := pluginhost.FindByCommandRoot(state, "orgpackage")
	if !ok {
		return errors.New("glade package capture requires the @glade/orgpackage plugin; run `glade plugins install @glade/orgpackage`, then `glade orgpackage capture --target-org <alias> --namespace <ns> --output <path>`")
	}
	code, err := pluginhost.RunPlugin(ctx, plugin, append([]string{"orgpackage", "capture"}, args...), stdout, stderr)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("orgpackage capture exited with code %d", code)
	}
	return nil
}

func runPackageBuild(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root := "."
	namespace := ""
	version := ""
	output := ""
	parsed, err := flagparse.New("glade package build").
		String("project", "p").
		String("namespace", "n").
		String("version", "v").
		String("output", "o").
		Bool("json", "j").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	namespace = strings.TrimSpace(parsed.String("namespace"))
	version = strings.TrimSpace(parsed.String("version"))
	output = parsed.String("output")
	jsonOut := parsed.Bool("json")
	if namespace == "" {
		return flagparse.UsageError("--namespace is required")
	}
	if output == "" {
		return flagparse.UsageError("--output is required")
	}
	// The artifact and the CLI response are different documents.
	if err := rejectCommandJSONArtifactDestinations(w, cliArtifactDestination{Name: "--output", Path: output}); err != nil {
		return err
	}
	progressMode := progressModeForFlags(jsonOut, parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	renderer := cliui.NewRenderer(cliui.RendererOptions{
		Stderr: progressW,
		Mode:   progressMode,
	})

	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "package", Label: "Loading project"})
	p, err := project.Load(root)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "package failed"})
		return err
	}
	p.Namespace = namespace
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "package", Label: "Loading metadata", Current: 1, Total: 4})
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "package failed"})
		return err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "package", Label: "Indexing package symbols", Current: 2, Total: 4})
	idx := typesys.Build(p, s)
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "package", Label: "Building artifact", Current: 3, Total: 4})
	artifact, err := packageartifact.Build(namespace, version, p, s, packageArtifactTypes(idx.Types))
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "package failed"})
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "package failed"})
		return err
	}
	if err := packageartifact.WriteJSON(output, artifact); err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "package failed"})
		return err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "package", Label: "Artifact written", Detail: output, Current: 4, Total: 4})
	renderer.Finish(cliui.Result{OK: true, Label: "package built"})
	if jsonOut {
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:  "package build",
			Status:   "passed",
			ExitCode: 0,
			Data:     artifact,
		})
	}
	fmt.Fprintf(w, "package artifact: %s\n", output)
	fmt.Fprintf(w, "namespace: %s\n", artifact.Namespace)
	if artifact.Version != "" {
		fmt.Fprintf(w, "version: %s\n", artifact.Version)
	}
	fmt.Fprintf(w, "apexTypes: %d\n", len(artifact.ApexTypes))
	fmt.Fprintf(w, "objects: %d\n", len(artifact.Objects))
	fmt.Fprintf(w, "sourceHash: %s\n", artifact.SourceHash)
	return nil
}

func runPackageInfo(args []string, w io.Writer) error {
	parsed, err := flagparse.New("glade package info").
		Bool("json", "j").
		AllowPositionals(true).
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if len(parsed.Positionals) != 1 {
		return flagparse.UsageError("usage: glade package info <artifact.json> [--json]")
	}
	artifact, err := packageartifact.ReadJSON(parsed.Positionals[0])
	if err != nil {
		return err
	}
	info := packageartifact.Inspect(artifact)
	if parsed.Bool("json") {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	}
	fmt.Fprintf(w, "namespace: %s\n", info.Namespace)
	if info.Version != "" {
		fmt.Fprintf(w, "version: %s\n", info.Version)
	}
	fmt.Fprintf(w, "sourceRoot: %s\n", info.SourceRoot)
	fmt.Fprintf(w, "sourceApiVersion: %s\n", info.SourceAPIVersion)
	if info.Capture.Source != "" {
		fmt.Fprintf(w, "captureSource: %s\n", info.Capture.Source)
	}
	if info.Capture.TargetOrg != "" {
		fmt.Fprintf(w, "captureTargetOrg: %s\n", info.Capture.TargetOrg)
	}
	if info.Capture.OrgID != "" {
		fmt.Fprintf(w, "captureOrgId: %s\n", info.Capture.OrgID)
	}
	if info.Capture.PackageID != "" {
		fmt.Fprintf(w, "capturePackageId: %s\n", info.Capture.PackageID)
	}
	fmt.Fprintf(w, "apexTypes: %d\n", info.ApexTypes)
	fmt.Fprintf(w, "objects: %d\n", info.Objects)
	fmt.Fprintf(w, "customMetadataRecords: %d\n", info.CustomMetadataRecords)
	fmt.Fprintf(w, "labels: %d\n", info.Labels)
	fmt.Fprintf(w, "staticResources: %d\n", info.StaticResources)
	fmt.Fprintf(w, "sourceHash: %s\n", info.SourceHash)
	return nil
}

func runPackageValidate(args []string, w io.Writer) error {
	parsed, err := flagparse.New("glade package validate").
		Bool("json", "j").
		AllowPositionals(true).
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if len(parsed.Positionals) != 1 {
		return flagparse.UsageError("usage: glade package validate <artifact.json> [--json]")
	}
	artifact, err := packageartifact.ReadJSON(parsed.Positionals[0])
	if err != nil {
		return err
	}
	issues := packageartifact.Validate(artifact)
	if parsed.Bool("json") {
		out := struct {
			OK     bool     `json:"ok"`
			Issues []string `json:"issues,omitempty"`
		}{OK: len(issues) == 0, Issues: issues}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	if len(issues) == 0 {
		fmt.Fprintln(w, "package artifact ok")
		return nil
	}
	for _, issue := range issues {
		fmt.Fprintf(w, "package artifact issue: %s\n", issue)
	}
	return fmt.Errorf("package artifact has %d issue(s)", len(issues))
}

func runPackageDiff(args []string, w io.Writer) error {
	parsed, err := flagparse.New("glade package diff").
		Bool("json", "j").
		AllowPositionals(true).
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if len(parsed.Positionals) != 2 {
		return flagparse.UsageError("usage: glade package diff <from.json> <to.json> [--json]")
	}
	from, err := packageartifact.ReadJSON(parsed.Positionals[0])
	if err != nil {
		return err
	}
	to, err := packageartifact.ReadJSON(parsed.Positionals[1])
	if err != nil {
		return err
	}
	diff := packageartifact.Compare(from, to)
	if parsed.Bool("json") {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(diff)
	}
	fmt.Fprintf(w, "changed: %t\n", diff.Changed)
	fmt.Fprintf(w, "types: +%d -%d changed=%d\n", diff.AddedTypes, diff.RemovedTypes, diff.ChangedTypes)
	fmt.Fprintf(w, "objects: +%d -%d changed=%d\n", diff.AddedObjects, diff.RemovedObjects, diff.ChangedObjects)
	if diff.SourceHashChanged {
		fmt.Fprintln(w, "sourceHash: changed")
	}
	for _, name := range diff.AddedTypeNames {
		fmt.Fprintf(w, "+ type %s\n", name)
	}
	for _, name := range diff.RemovedTypeNames {
		fmt.Fprintf(w, "- type %s\n", name)
	}
	for _, name := range diff.ChangedTypeNames {
		fmt.Fprintf(w, "~ type %s\n", name)
	}
	for _, name := range diff.AddedObjectNames {
		fmt.Fprintf(w, "+ object %s\n", name)
	}
	for _, name := range diff.RemovedObjectNames {
		fmt.Fprintf(w, "- object %s\n", name)
	}
	for _, name := range diff.ChangedObjectNames {
		fmt.Fprintf(w, "~ object %s\n", name)
	}
	return nil
}

func packageArtifactTypes(types []typesys.TypeSymbol) []packageartifact.ApexType {
	out := make([]packageartifact.ApexType, 0, len(types))
	for _, typ := range types {
		out = append(out, packageartifact.ApexType{
			Kind:       typ.Kind,
			Name:       typ.Name,
			File:       typ.File,
			Namespace:  typ.Namespace,
			SourceRoot: typ.SourceRoot,
			Version:    typ.Version,
			Dependency: typ.Dependency,
			Modifiers:  append([]string(nil), typ.Modifiers...),
			IsTest:     typ.IsTest,
			SuperClass: typ.SuperClass,
			Interfaces: append([]string(nil), typ.Interfaces...),
			Range:      typ.Range,
			Members:    packageArtifactMembers(typ.Members),
		})
	}
	return out
}

func packageArtifactMembers(members []typesys.MemberSymbol) []packageartifact.ApexMember {
	out := make([]packageartifact.ApexMember, 0, len(members))
	for _, member := range members {
		out = append(out, packageartifact.ApexMember{
			Kind:       member.Kind,
			Name:       member.Name,
			Type:       member.Type,
			Modifiers:  append([]string(nil), member.Modifiers...),
			Parameters: append([]apexast.Parameter(nil), member.Parameters...),
			Accessors:  append([]apexast.Accessor(nil), member.Accessors...),
			IsTest:     member.IsTest,
			Range:      member.Range,
		})
	}
	return out
}

func runDoctor(ctx context.Context, args []string, w io.Writer) (int, error) {
	if err := ctx.Err(); err != nil {
		return 1, err
	}

	root := "."
	parsed, err := flagparse.New("glade doctor").
		String("project", "p").
		Bool("json", "j").
		Parse(args)
	if err != nil {
		return 1, err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	var rootProblem error
	if stat, statErr := os.Stat(root); statErr != nil {
		rootProblem = fmt.Errorf("project root %q: %w", root, statErr)
	} else if !stat.IsDir() {
		rootProblem = fmt.Errorf("project root %q is not a directory", root)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return 1, err
	}

	var cfg config.Config
	var cfgPath string
	var configErr error
	if rootProblem == nil {
		cfg, cfgPath, configErr = config.LoadNearest(root)
	} else {
		configErr = errors.New("not checked because the project root is unavailable")
	}
	configMissing := errors.Is(configErr, config.ErrNotFound)
	configOK := configErr == nil
	effectiveRoot := root
	if configOK {
		configDir := filepath.Dir(cfgPath)
		effectiveRoot = configDir
		if strings.TrimSpace(cfg.Project.Root) != "" {
			effectiveRoot = cfg.Project.Root
			if !filepath.IsAbs(effectiveRoot) {
				effectiveRoot = filepath.Join(configDir, filepath.FromSlash(effectiveRoot))
			}
		}
		effectiveRoot = filepath.Clean(effectiveRoot)
	}

	parserStatus := parserSelfCheck()
	toolchainPath, toolchainOK, toolchainDetail := gladehome.ToolchainStatusBounded(ctx)
	loadedProject := project.Project{}
	projectErr := rootProblem
	// The shared project loader also accepts loose source trees. Doctor needs a
	// project marker before it walks sources or looks for org setup evidence.
	if configMissing {
		if manifestRoot, err := nearestDoctorManifestRoot(root); err != nil {
			projectErr = err
		} else {
			effectiveRoot = manifestRoot
		}
	}
	var orgSetup []cliui.DoctorOrgSetup
	if projectErr == nil {
		loadedProject, projectErr = project.Load(effectiveRoot)
		orgSetup = doctorOrgSetup(effectiveRoot)
	}
	info := cliui.DoctorInfo{
		SchemaVersion:      "1.1",
		PDFRenderer:        "local text-only PDF writer",
		Command:            "doctor",
		ReadinessScope:     "apex",
		Version:            Version,
		GoVersion:          runtime.Version(),
		OSArch:             runtime.GOOS + "/" + runtime.GOARCH,
		CWD:                cwd,
		ParserStatus:       parserStatus,
		ParserOK:           cliui.ParserStatusOK(parserStatus),
		ToolchainPath:      toolchainPath,
		ToolchainStatus:    toolchainDetail,
		ToolchainOK:        toolchainOK,
		ProjectOK:          projectErr == nil,
		OrgSetup:           orgSetup,
		ConfigMissing:      configMissing,
		ConfigOK:           configOK,
		ConfigPath:         cfgPath,
		SalesforceBoundary: "not contacted; hosted services and final validation stay in Salesforce",
	}
	credentials := redact.New()
	if !toolchainOK {
		info.ToolchainStatus = credentials.DiagnosticText(toolchainDetail)
	}
	if command := visualforce.PDFCommandFromEnvironment(); command != "" {
		info.PDFRenderer = command
	}
	if configErr != nil && !configMissing {
		info.ConfigStatus = credentials.DiagnosticText(configErr.Error())
	}
	if projectErr != nil {
		info.ProjectStatus = credentials.DiagnosticText(projectErr.Error())
	} else {
		info.ProjectRoot = loadedProject.Root
		info.DefaultNamespace = loadedProject.Namespace
		info.SourceAPIVersion = loadedProject.SourceAPIVersion
		requestedVersion := loadedProject.RequestedSourceVersion()
		if floorNotice := apexversion.SourceFloorNotice(requestedVersion, loadedProject.SourceAPIVersion); floorNotice != "" {
			info.SourceAPIStatus = loadedProject.SourceAPIVersion + " (requested " + requestedVersion + ")"
			info.Advisories = append(info.Advisories, floorNotice)
		} else {
			// Project load has already raised the version to the floor or
			// rejected it, so it is inside the window here.
			info.SourceAPIInCheckedWindow = true
			info.SourceAPIStatus = loadedProject.SourceAPIVersion + " (in checked window: " + apexversion.CheckedWindow() + ")"
		}
		if loadedProject.Test.HasEnvironment() {
			env := loadedProject.Test.EffectiveEnvironment()
			info.TestEnvironment = &env
		}
	}
	if configOK {
		if info.DefaultNamespace == "" {
			info.DefaultNamespace = cfg.Project.DefaultNamespace
		}
		if info.ProjectOK {
			localData := doctorLocalData(effectiveRoot)
			if !localData.OK {
				localData.Detail = credentials.DiagnosticText(localData.Detail)
			}
			info.LocalData = &localData
		}
	}
	ok := info.ProjectOK && info.ParserOK && info.ConfigOK
	info.ApexReady = ok
	info.Status = statusForOK(ok)
	info.ExitCode = exitCodeForOK(ok)
	if !info.ToolchainOK {
		advisory := "LWC compilation and Lightning runtime routes need the bundled toolchain. Reinstall the Glade release, or install it from a Glade source checkout."
		if strings.Contains(toolchainDetail, "recovery busy") {
			advisory = "If installation has stopped, run glade toolchain status in the original managed toolchain environment to recover it, then retry glade doctor."
		} else if strings.Contains(toolchainDetail, "busy") || strings.Contains(toolchainDetail, "retry") {
			advisory = "The toolchain check did not complete. Retry glade doctor after installation or recovery finishes."
		} else if strings.Contains(toolchainDetail, "interrupted installer transaction") {
			advisory = "Rerun the installer to recover the interrupted toolchain transaction, then retry glade doctor."
		}
		if ok {
			advisory = "Apex check and test are available; " + advisory
		}
		info.Advisories = append(info.Advisories, advisory)
	}
	commandRoot := effectiveRoot
	if info.ProjectOK {
		commandRoot = loadedProject.Root
	}
	if sameCleanPath(cwd, commandRoot) {
		commandRoot = "."
	}
	projectArg := doctorProjectCommandArg(commandRoot)
	if info.LocalData != nil && !info.LocalData.OK {
		advisory := "Refresh local data before DB-backed workflows with glade db inspect --project " + projectArg + "."
		if ok {
			advisory = "Apex check and test are available; refresh local data before DB-backed workflows with glade db inspect --project " + projectArg + "."
		}
		info.Advisories = append(info.Advisories, advisory)
	}
	if ok {
		info.Suggestions = []string{
			"glade check --project " + projectArg,
			"glade test --project " + projectArg,
			"glade playground --project " + projectArg + " --open",
		}
	} else {
		if rootProblem != nil || errors.Is(projectErr, errNoDoctorProject) {
			info.Recovery = append(info.Recovery, "Run from a Salesforce DX project root, or pass an existing directory with --project.")
		} else if !info.ProjectOK {
			info.Recovery = append(info.Recovery, "Fix sfdx-project.json or glade.yml in the project shown above.")
		}
		if info.ConfigMissing {
			info.Recovery = append(info.Recovery, "glade init --project "+projectArg+" --yes")
		} else if !info.ConfigOK && rootProblem == nil {
			info.Recovery = append(info.Recovery, "glade config validate --project "+projectArg)
			info.Recovery = append(info.Recovery, "Fix the invalid glade.yml shown above, then validate it again.")
		}
		if !info.ParserOK {
			info.Recovery = append(info.Recovery, "Reinstall a Glade release, or rebuild with CGO_ENABLED=1 and a C compiler.")
		}
		if rootProblem == nil {
			info.Recovery = append(info.Recovery, "glade doctor --project "+projectArg)
		}
	}
	if parsed.Bool("json") {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return info.ExitCode, enc.Encode(info)
	}
	return info.ExitCode, cliui.WriteDoctor(w, info)
}

var errNoDoctorProject = errors.New("no Salesforce DX project found (missing sfdx-project.json)")

func nearestDoctorManifestRoot(root string) (string, error) {
	dir, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "sfdx-project.json")); err == nil {
			return dir, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errNoDoctorProject
		}
		dir = parent
	}
}

func doctorProjectCommandArg(root string) string {
	root = filepath.ToSlash(root)
	if root == "" {
		return "."
	}
	if strings.IndexFunc(root, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && !strings.ContainsRune("/._-~", r)
	}) == -1 {
		return root
	}
	if runtime.GOOS == "windows" {
		return strconv.Quote(root)
	}
	return "'" + strings.ReplaceAll(root, "'", "'\"'\"'") + "'"
}

func doctorOrgSetup(root string) []cliui.DoctorOrgSetup {
	var out []cliui.DoctorOrgSetup
	for _, s := range project.SuggestOrgSetup(root) {
		out = append(out, cliui.DoctorOrgSetup{Kind: s.Kind, Feature: s.Feature, Names: s.Names, Reason: s.Reason, Files: s.Files, YAML: s.YAML})
	}
	return out
}

func doctorLocalData(root string) cliui.DoctorLocalData {
	path := projectEnvDBPath(root, "dev")
	info := cliui.DoctorLocalData{
		Env:    "dev",
		Path:   path,
		Status: "missing",
		OK:     true,
	}
	stat, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return info
	}
	if err != nil {
		info.Status = "error"
		info.OK = false
		info.Detail = err.Error()
		return info
	}
	if stat.IsDir() {
		info.Status = "error"
		info.OK = false
		info.Detail = "path is a directory"
		return info
	}
	info.Exists = true
	store, err := storage.OpenSQLite(path)
	if err != nil {
		info.Status = "error"
		info.OK = false
		info.Detail = err.Error()
		return info
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		info.Status = "error"
		info.OK = false
		info.Detail = err.Error()
		return info
	}
	summary := storage.InspectOrg(path, org)
	info.Objects = summary.Objects
	info.Records = summary.Records
	if version, err := store.SchemaVersion(); err == nil {
		info.SchemaVersion = version
	}
	if err := checkDoctorLocalDataBinding(store, root, org); err != nil {
		info.Status = "mismatch"
		info.OK = false
		info.Detail = err.Error()
		return info
	}
	info.Status = "ready"
	return info
}

func checkDoctorLocalDataBinding(store *storage.SQLiteStore, root string, org storage.OrgState) error {
	_, expected, hasBinding, err := projectOrgAndDBBinding(root)
	if err != nil || !hasBinding {
		return err
	}
	stored, ok, err := store.ProjectBinding()
	if err != nil {
		return err
	}
	if ok {
		if stored.ProjectRoot != "" && !sameCleanPath(stored.ProjectRoot, expected.ProjectRoot) {
			return errors.New("schema mismatch")
		}
		if stored.SchemaFingerprint != "" && stored.SchemaFingerprint != expected.SchemaFingerprint {
			if stored.ProjectRoot != "" {
				return fmt.Errorf("schema changed; run glade db inspect --project %s to refresh", shellPathArg(root))
			}
			return errors.New("schema mismatch")
		}
		if dbProjectFeaturesChanged(stored, expected, org) {
			return fmt.Errorf("project features changed; run glade db inspect --project %s to refresh", shellPathArg(root))
		}
		return nil
	}
	actualFingerprint, err := storage.SchemaFingerprint(org)
	if err != nil {
		return err
	}
	if actualFingerprint != expected.SchemaFingerprint {
		return errors.New("schema mismatch")
	}
	return nil
}

// parserSelfCheck parses a trivial Apex class and reports whether the bundled
// tree-sitter parser is available. Binaries built without CGO ship a stub that
// emits APEXPARSECGO and cannot parse project sources; surfacing this in doctor
// makes a broken distribution obvious right away.
func parserSelfCheck() string {
	file := apexast.ParseSource("doctor.cls", "public class GladeDoctor {}")
	for _, diag := range file.Diagnostics {
		if diag.Code == "APEXPARSECGO" {
			return "UNAVAILABLE (binary built without CGO; check/test/parse on project sources will fail)"
		}
	}
	if file.Kind == apexast.FileKindClass || len(file.Declarations) > 0 {
		return "ok (tree-sitter)"
	}
	return "UNAVAILABLE (could not parse a trivial class)"
}

func runParse(ctx context.Context, args []string, w io.Writer, progressW io.Writer) (apexast.Result, error) {
	if err := ctx.Err(); err != nil {
		return apexast.Result{}, err
	}

	parsed, err := flagparse.New("glade parse").
		Bool("json", "j").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		AllowPositionals(true).
		Parse(args)
	if err != nil {
		return apexast.Result{}, err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	jsonOut := parsed.Bool("json")
	paths := parsed.Positionals
	if len(paths) == 0 {
		return apexast.Result{}, flagparse.UsageError("usage: glade parse <paths...> [--json] [--progress|--progress-json|--no-progress]")
	}
	progressMode := progressModeForFlags(jsonOut, parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: progressMode})
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: "parse", Label: "Finding Apex files"})

	files, err := expandApexPaths(paths)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "parse failed"})
		return apexast.Result{}, err
	}

	parser := apexast.NewParser()
	defer parser.Close()
	result := apexast.Result{Files: make([]apexast.File, 0, len(files))}
	for i, path := range files {
		renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: "parse", Label: filepath.Base(path), Current: i + 1, Total: len(files)})
		file, err := parser.ParseFile(path)
		if err != nil {
			result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{
				Severity: diagnostic.Error,
				Code:     "GLADEPARSE000",
				Message:  redact.New().DiagnosticText(err.Error()),
				File:     path,
			})
			continue
		}
		result.Files = append(result.Files, file)
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: "parse", Label: "Apex parsed", Current: len(files), Total: len(files)})
	renderer.Finish(cliui.Result{OK: !result.HasErrors(), Label: "parse complete"})

	if jsonOut {
		return result, writeParseCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:  "parse",
			Status:   statusForOK(!result.HasErrors()),
			ExitCode: exitCodeForOK(!result.HasErrors()),
			Data:     result,
		})
	}

	for _, file := range result.Files {
		if len(file.Diagnostics) > 0 {
			_ = diagnostic.Report{Diagnostics: file.Diagnostics}.WriteText(w)
			fmt.Fprintln(w)
			continue
		}
		fmt.Fprintf(w, "%s: %s", file.Path, file.Kind)
		if len(file.Declarations) > 0 {
			fmt.Fprintf(w, " %s", file.Declarations[0].Name)
		}
		fmt.Fprintln(w)
	}
	if len(result.Diagnostics) > 0 {
		_ = diagnostic.Report{Diagnostics: result.Diagnostics}.WriteText(w)
		fmt.Fprintln(w)
	}
	return result, nil
}

func runInspect(ctx context.Context, args []string, w io.Writer, progressW io.Writer) (typesys.Index, error) {
	if err := ctx.Err(); err != nil {
		return typesys.Index{}, err
	}
	if len(args) == 0 {
		return typesys.Index{}, flagparse.UsageError(inspectUsage())
	}
	if args[0] == "graph" {
		return typesys.Index{}, runInspectGraph(ctx, args[1:], w, progressW)
	}
	if args[0] == "definition" {
		return typesys.Index{}, runInspectDefinition(ctx, args[1:], w, progressW)
	}
	if args[0] == "references" {
		return typesys.Index{}, runInspectReferences(ctx, args[1:], w, progressW)
	}
	if args[0] != "symbols" {
		if args[0] == "performance" {
			return typesys.Index{}, unsupportedCommandError(w, args[1:], errors.New("performance scans are provided by the performance plugin; "+
				"run `glade plugins install @glade/performance`, then `glade performance scan --project .`"))
		}
		return typesys.Index{}, flagparse.UsageError(inspectUsage())
	}

	root, jsonOut, fullPaths, kindFilter, progressMode, err := parseInspectSymbolsFlags(args[1:])
	if err != nil {
		return typesys.Index{}, err
	}
	requestJSONOutput(w, jsonOut)
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: progressMode})
	_, index, err := loadProjectIndexWithProgress(root, "inspect symbols", renderer)
	if err != nil {
		return typesys.Index{}, err
	}

	if jsonOut {
		renderer.Finish(cliui.Result{OK: !index.HasErrors(), Label: "inspect complete", ExitCode: exitCodeForOK(!index.HasErrors())})
		return index, writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:     "inspect symbols",
			Status:      statusForOK(!index.HasErrors()),
			ExitCode:    exitCodeForOK(!index.HasErrors()),
			Project:     index.Project,
			Summary:     inspectSymbolsSummary(index),
			Diagnostics: diagnosticsJSON(index.Project.Root, index.Diagnostics),
			Data:        index,
			Suggestions: []string{"glade check --project .", "glade inspect graph --project ."},
		})
	}

	fmt.Fprintln(w, "Project symbols")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Summary:")
	fmt.Fprintf(w, "  Apex types   %d\n", len(index.Types))
	fmt.Fprintf(w, "  Triggers     %d\n", len(index.Triggers))
	fmt.Fprintf(w, "  Objects      %d\n", len(index.Objects))
	fmt.Fprintf(w, "  Fields       %d\n", countIndexFields(index))
	if index.Project.Namespace != "" {
		fmt.Fprintf(w, "  Namespace    %s\n", index.Project.Namespace)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Symbols:")
	fmt.Fprintln(w, "  Kind     Name             File")
	symbolRows := []string{}
	for _, typ := range index.Types {
		if kindFilter != "" && kindFilter != string(typ.Kind) {
			continue
		}
		file := typ.File
		if !fullPaths {
			file = cliui.ProjectRelativePath(index.Project.Root, file)
		}
		symbolRows = append(symbolRows, fmt.Sprintf("  %-8s %-16s %s", typ.Kind, typ.Name, file))
	}
	for _, trigger := range index.Triggers {
		if kindFilter != "" && kindFilter != "trigger" {
			continue
		}
		file := trigger.File
		if !fullPaths {
			file = cliui.ProjectRelativePath(index.Project.Root, file)
		}
		symbolRows = append(symbolRows, fmt.Sprintf("  %-8s %-16s %s", "trigger", trigger.Name, file))
	}
	for _, object := range index.Objects {
		if kindFilter != "" && kindFilter != "object" && kindFilter != "sobject" {
			continue
		}
		symbolRows = append(symbolRows, fmt.Sprintf("  %-8s %-16s %s", "object", object.Name, "local schema"))
	}
	budget := cliui.OutputBudget{}
	visible := budget.VisibleCount(len(symbolRows))
	for _, row := range symbolRows[:visible] {
		fmt.Fprintln(w, row)
	}
	if omitted := budget.OmittedCount(len(symbolRows)); omitted > 0 {
		fmt.Fprintf(w, "  ... %d more symbols omitted. Use `glade inspect symbols --project . --json` for complete output.\n", omitted)
	}
	if len(index.Diagnostics) > 0 {
		fmt.Fprintln(w)
		_ = diagnostic.Report{Diagnostics: index.Diagnostics}.WriteText(w)
		fmt.Fprintln(w)
	}
	renderer.Finish(cliui.Result{OK: !index.HasErrors(), Label: "inspect complete", ExitCode: exitCodeForOK(!index.HasErrors())})
	return index, nil
}

func inspectUsage() string {
	return "usage: glade inspect symbols [--project <root>] [--kind <kind>] [--full-paths] [--json] | glade inspect graph [--project <root>] [--json] | glade inspect definition --project <root> --symbol <name> [--json] | glade inspect references --project <root> --symbol <name> [--include-declaration] [--json]"
}

type inspectDefinitionFlags struct {
	root         string
	symbol       string
	file         string
	line         int
	column       int
	jsonOut      bool
	progressMode cliui.ProgressMode
}

type inspectReferencesFlags struct {
	root               string
	symbol             string
	jsonOut            bool
	includeDeclaration bool
	progressMode       cliui.ProgressMode
}

type inspectDefinitionData struct {
	Symbol     string                    `json:"symbol"`
	Definition inspectIntelligenceSymbol `json:"definition"`
}

type inspectReferencesData struct {
	Symbol     string                    `json:"symbol"`
	Count      int                       `json:"count"`
	References []inspectIntelligenceUse  `json:"references"`
	Definition inspectIntelligenceSymbol `json:"definition,omitempty"`
}

type inspectIntelligenceSymbol struct {
	ID        codeintel.SymbolID   `json:"id"`
	Name      string               `json:"name"`
	Kind      codeintel.SymbolKind `json:"kind"`
	File      string               `json:"file,omitempty"`
	Range     diagnostic.Range     `json:"range"`
	Signature string               `json:"signature,omitempty"`
	Container codeintel.SymbolID   `json:"container,omitempty"`
}

type inspectIntelligenceUse struct {
	File   string            `json:"file"`
	Line   int               `json:"line"`
	Column int               `json:"column"`
	Kind   codeintel.UseKind `json:"kind"`
	Name   string            `json:"name"`
	Range  diagnostic.Range  `json:"range"`
}

func runInspectDefinition(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	flags, err := parseInspectDefinitionFlags(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, flags.jsonOut)
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: flags.progressMode})
	index, graph, _, err := buildInspectCodeIntelWithProgress(flags.root, "inspect definition", renderer)
	if err != nil {
		return err
	}
	symbol, query, err := resolveInspectDefinition(graph, flags)
	if err != nil {
		return err
	}
	data := inspectDefinitionData{
		Symbol:     query,
		Definition: inspectSymbolJSON(index.Project.Root, symbol),
	}
	if flags.jsonOut {
		renderer.Finish(cliui.Result{OK: true, Label: "inspect complete"})
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:     "inspect definition",
			Status:      "passed",
			ExitCode:    0,
			Project:     index.Project,
			Diagnostics: diagnosticsJSON(index.Project.Root, index.Diagnostics),
			Data:        data,
		})
	}
	writeInspectDefinitionText(w, data.Definition)
	renderer.Finish(cliui.Result{OK: true, Label: "inspect complete"})
	return nil
}

func runInspectReferences(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	flags, err := parseInspectReferencesFlags(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, flags.jsonOut)
	renderer := cliui.NewRenderer(cliui.RendererOptions{Stderr: progressW, Mode: flags.progressMode})
	index, graph, loadedProject, err := buildInspectCodeIntelWithProgress(flags.root, "inspect references", renderer)
	if err != nil {
		return err
	}
	symbol, err := findInspectSymbol(graph, flags.symbol)
	if err != nil {
		return err
	}
	refs := graph.References(symbol.ID, flags.includeDeclaration)
	refs = fillInspectDeclarationLocations(loadedProject, symbol, refs)
	data := inspectReferencesData{
		Symbol:     flags.symbol,
		Count:      len(refs),
		Definition: inspectSymbolJSON(index.Project.Root, symbol),
		References: inspectUsesJSON(index.Project.Root, refs),
	}
	if flags.jsonOut {
		renderer.Finish(cliui.Result{OK: true, Label: "inspect complete"})
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:     "inspect references",
			Status:      "passed",
			ExitCode:    0,
			Project:     index.Project,
			Diagnostics: diagnosticsJSON(index.Project.Root, index.Diagnostics),
			Data:        data,
		})
	}
	writeInspectReferencesText(w, data)
	renderer.Finish(cliui.Result{OK: true, Label: "inspect complete"})
	return nil
}

func parseInspectDefinitionFlags(args []string) (inspectDefinitionFlags, error) {
	parsed, err := flagparse.New("glade inspect definition").
		String("project", "p").
		String("symbol", "").
		String("file", "").
		String("line", "").
		String("column", "").
		Bool("json", "j").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Parse(args)
	if err != nil {
		return inspectDefinitionFlags{}, err
	}
	line, err := parseInspectPositiveInt(parsed.String("line"), "line")
	if err != nil {
		return inspectDefinitionFlags{}, err
	}
	column, err := parseInspectPositiveInt(parsed.String("column"), "column")
	if err != nil {
		return inspectDefinitionFlags{}, err
	}
	flags := inspectDefinitionFlags{
		root:    ".",
		symbol:  strings.TrimSpace(parsed.String("symbol")),
		file:    strings.TrimSpace(parsed.String("file")),
		line:    line,
		column:  column,
		jsonOut: parsed.Bool("json"),
	}
	flags.progressMode = progressModeForFlags(flags.jsonOut, parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	if parsed.String("project") != "" {
		flags.root = parsed.String("project")
	}
	hasSymbol := flags.symbol != ""
	hasLocation := flags.file != "" || flags.line != 0 || flags.column != 0
	if hasSymbol == hasLocation {
		return inspectDefinitionFlags{}, flagparse.UsageError("usage: glade inspect definition --project <root> --symbol <name> [--json] | --file <path> --line <n> --column <n> [--json]")
	}
	if hasLocation && (flags.file == "" || flags.line <= 0 || flags.column <= 0) {
		return inspectDefinitionFlags{}, flagparse.UsageError("usage: glade inspect definition --file <path> --line <n> --column <n> [--project <root>] [--json]")
	}
	return flags, nil
}

func parseInspectPositiveInt(value, name string) (int, error) {
	if value == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 0, usageErrorf("--%s must be a positive integer", name)
	}
	return n, nil
}

func parseInspectReferencesFlags(args []string) (inspectReferencesFlags, error) {
	parsed, err := flagparse.New("glade inspect references").
		String("project", "p").
		String("symbol", "").
		Bool("include-declaration", "").
		Bool("json", "j").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Parse(args)
	if err != nil {
		return inspectReferencesFlags{}, err
	}
	flags := inspectReferencesFlags{
		root:               ".",
		symbol:             strings.TrimSpace(parsed.String("symbol")),
		jsonOut:            parsed.Bool("json"),
		includeDeclaration: parsed.Bool("include-declaration"),
	}
	flags.progressMode = progressModeForFlags(flags.jsonOut, parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	if parsed.String("project") != "" {
		flags.root = parsed.String("project")
	}
	if flags.symbol == "" {
		return inspectReferencesFlags{}, flagparse.UsageError("usage: glade inspect references --project <root> --symbol <name> [--include-declaration] [--json]")
	}
	return flags, nil
}

func buildInspectCodeIntel(root string) (typesys.Index, codeintel.Graph, project.Project, error) {
	p, err := project.Load(root)
	if err != nil {
		return typesys.Index{}, codeintel.Graph{}, project.Project{}, err
	}
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		return typesys.Index{}, codeintel.Graph{}, project.Project{}, err
	}
	index := typesys.Build(p, s)
	graph := codeintel.Build(index, codeintel.Options{UseCache: true})
	return index, graph, p, nil
}

func buildInspectCodeIntelWithProgress(root, phase string, renderer cliui.Renderer) (typesys.Index, codeintel.Graph, project.Project, error) {
	p, index, err := loadProjectIndexWithProgress(root, phase, renderer)
	if err != nil {
		return typesys.Index{}, codeintel.Graph{}, project.Project{}, err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: phase, Label: "Building code intelligence graph", Current: 3, Total: 4})
	graph := codeintel.Build(index, codeintel.Options{UseCache: true})
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: phase, Label: "Code intelligence ready", Current: 4, Total: 4})
	return index, graph, p, nil
}

func resolveInspectDefinition(graph codeintel.Graph, flags inspectDefinitionFlags) (codeintel.Symbol, string, error) {
	if flags.symbol != "" {
		symbol, err := findInspectSymbol(graph, flags.symbol)
		return symbol, flags.symbol, err
	}
	id, ok := findInspectSymbolAtLocation(graph, flags.file, flags.line, flags.column)
	if !ok {
		return codeintel.Symbol{}, "", fmt.Errorf("no symbol found at %s:%d:%d", flags.file, flags.line, flags.column)
	}
	symbol, ok := graph.Definition(id)
	if !ok {
		return codeintel.Symbol{}, "", fmt.Errorf("no definition found for symbol at %s:%d:%d", flags.file, flags.line, flags.column)
	}
	return symbol, symbol.Name, nil
}

func findInspectSymbol(graph codeintel.Graph, query string) (codeintel.Symbol, error) {
	if symbol, ok := graph.Definition(codeintel.SymbolID(query)); ok {
		return symbol, nil
	}
	var matches []codeintel.Symbol
	for _, symbol := range graph.SortedSymbols() {
		if inspectSymbolMatchesQuery(graph, symbol, query) {
			matches = append(matches, symbol)
		}
	}
	if len(matches) == 0 {
		return codeintel.Symbol{}, fmt.Errorf("symbol %q not found", query)
	}
	if len(matches) > 1 {
		return codeintel.Symbol{}, fmt.Errorf("symbol %q is ambiguous; use a fully qualified symbol id", query)
	}
	return matches[0], nil
}

func inspectSymbolMatchesQuery(graph codeintel.Graph, symbol codeintel.Symbol, query string) bool {
	if symbol.Name == query {
		return true
	}
	if symbol.Kind == codeintel.SymbolSObjectField {
		parts := codeintel.ParseID(symbol.ID)
		return len(parts) == 4 && query == parts[2]+"."+parts[3]
	}
	if symbol.Kind != codeintel.SymbolApexMember || !strings.Contains(query, ".") {
		return false
	}
	parts := strings.Split(query, ".")
	if len(parts) != 2 || parts[1] != symbol.Name {
		return false
	}
	container, ok := graph.Definition(symbol.Container)
	return ok && container.Name == parts[0]
}

func findInspectSymbolAtLocation(graph codeintel.Graph, file string, line, column int) (codeintel.SymbolID, bool) {
	normalized := normalizeInspectPath(file)
	var bestID codeintel.SymbolID
	bestWidth := int(^uint(0) >> 1)
	for _, use := range graph.Uses {
		if inspectSameProjectPath(graph.ProjectRoot, use.File, normalized) && inspectRangeContains(use.Range, line, column) && use.SymbolID != "" {
			if width := inspectRangeWidth(use.Range); width < bestWidth {
				bestID = use.SymbolID
				bestWidth = width
			}
		}
	}
	for _, symbol := range graph.SortedSymbols() {
		if inspectSameProjectPath(graph.ProjectRoot, symbol.File, normalized) && inspectRangeContains(symbol.Range, line, column) {
			if width := inspectRangeWidth(symbol.Range); width < bestWidth {
				bestID = symbol.ID
				bestWidth = width
			}
		}
	}
	return bestID, bestID != ""
}

func inspectSameProjectPath(projectRoot, candidate, normalizedQuery string) bool {
	normalizedCandidate := normalizeInspectPath(candidate)
	if normalizedCandidate == normalizedQuery {
		return true
	}
	if projectRoot == "" {
		return false
	}
	return normalizeInspectPath(cliui.ProjectRelativePath(projectRoot, candidate)) == normalizedQuery
}

func inspectRangeContains(r diagnostic.Range, line, column int) bool {
	if r.Start.Line == 0 {
		return false
	}
	if line < r.Start.Line || line > r.End.Line {
		return false
	}
	if line == r.Start.Line && column < r.Start.Column {
		return false
	}
	if line == r.End.Line && r.End.Column > 0 && column > r.End.Column {
		return false
	}
	return true
}

func inspectRangeWidth(r diagnostic.Range) int {
	if r.Start.Offset != 0 || r.End.Offset != 0 {
		return r.End.Offset - r.Start.Offset
	}
	return (r.End.Line-r.Start.Line)*10000 + (r.End.Column - r.Start.Column)
}

func normalizeInspectPath(path string) string {
	return filepath.ToSlash(filepath.Clean(path))
}

func inspectSymbolJSON(projectRoot string, symbol codeintel.Symbol) inspectIntelligenceSymbol {
	file := symbol.File
	if file != "" {
		file = cliui.ProjectRelativePath(projectRoot, file)
	}
	return inspectIntelligenceSymbol{
		ID:        symbol.ID,
		Name:      symbol.Name,
		Kind:      symbol.Kind,
		File:      file,
		Range:     symbol.Range,
		Signature: symbol.Signature,
		Container: symbol.Container,
	}
}

func inspectUsesJSON(projectRoot string, refs []codeintel.Use) []inspectIntelligenceUse {
	out := make([]inspectIntelligenceUse, 0, len(refs))
	for _, ref := range refs {
		file := ref.File
		if file != "" {
			file = cliui.ProjectRelativePath(projectRoot, file)
		}
		out = append(out, inspectIntelligenceUse{
			File:   file,
			Line:   ref.Range.Start.Line,
			Column: ref.Range.Start.Column,
			Kind:   ref.Kind,
			Name:   ref.Name,
			Range:  ref.Range,
		})
	}
	return out
}

func fillInspectDeclarationLocations(p project.Project, symbol codeintel.Symbol, refs []codeintel.Use) []codeintel.Use {
	file := symbol.File
	if file == "" {
		file = inspectMetadataDeclarationFile(p, symbol)
	}
	if file == "" {
		return refs
	}
	out := make([]codeintel.Use, len(refs))
	copy(out, refs)
	for i := range out {
		if out[i].Kind != codeintel.UseDeclaration || out[i].File != "" {
			continue
		}
		out[i].File = file
		if out[i].Range.Start.Line == 0 {
			out[i].Range = diagnostic.Range{
				Start: diagnostic.Position{Line: 1, Column: 1},
				End:   diagnostic.Position{Line: 1, Column: 1},
			}
		}
	}
	return out
}

func inspectMetadataDeclarationFile(p project.Project, symbol codeintel.Symbol) string {
	parts := codeintel.ParseID(symbol.ID)
	switch symbol.Kind {
	case codeintel.SymbolSObject:
		if len(parts) != 3 {
			return ""
		}
		suffix := normalizeInspectPath(filepath.Join("objects", parts[2], parts[2]+".object-meta.xml"))
		for _, file := range p.ObjectFiles {
			if strings.HasSuffix(normalizeInspectPath(file), suffix) {
				return file
			}
		}
	case codeintel.SymbolSObjectField:
		if len(parts) != 4 {
			return ""
		}
		suffix := normalizeInspectPath(filepath.Join("objects", parts[2], "fields", parts[3]+".field-meta.xml"))
		for _, file := range p.FieldFiles {
			if strings.HasSuffix(normalizeInspectPath(file), suffix) {
				return file
			}
		}
	}
	return ""
}

func writeInspectDefinitionText(w io.Writer, symbol inspectIntelligenceSymbol) {
	fmt.Fprintln(w, "Definition")
	fmt.Fprintf(w, "  symbol: %s\n", symbol.Name)
	fmt.Fprintf(w, "  kind: %s\n", symbol.Kind)
	if symbol.File != "" {
		fmt.Fprintf(w, "  file: %s\n", symbol.File)
	}
	fmt.Fprintf(w, "  range: %s\n", inspectRangeString(symbol.Range))
}

func writeInspectReferencesText(w io.Writer, data inspectReferencesData) {
	fmt.Fprintln(w, "References")
	fmt.Fprintf(w, "  symbol: %s\n", data.Symbol)
	fmt.Fprintf(w, "  count: %d\n", data.Count)
	for _, ref := range data.References {
		fmt.Fprintf(w, "  %s:%d:%d %s\n", ref.File, ref.Line, ref.Column, ref.Kind)
	}
}

func inspectRangeString(r diagnostic.Range) string {
	return fmt.Sprintf("%d:%d-%d:%d", r.Start.Line, r.Start.Column, r.End.Line, r.End.Column)
}

func parseInspectSymbolsFlags(args []string) (root string, jsonOut bool, fullPaths bool, kind string, progressMode cliui.ProgressMode, err error) {
	root = "."
	parsed, err := flagparse.New("glade inspect symbols").
		String("project", "p").
		Bool("json", "j").
		Bool("full-paths", "").
		String("kind", "").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Parse(args)
	if err != nil {
		return "", false, false, "", cliui.ProgressOff, err
	}
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	kind = strings.ToLower(strings.TrimSpace(parsed.String("kind")))
	jsonOut = parsed.Bool("json")
	progressMode = progressModeForFlags(jsonOut, parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	return root, jsonOut, parsed.Bool("full-paths"), kind, progressMode, nil
}

func inspectSymbolsSummary(index typesys.Index) map[string]int {
	return map[string]int{
		"apexTypes": len(index.Types),
		"triggers":  len(index.Triggers),
		"objects":   len(index.Objects),
		"fields":    countIndexFields(index),
	}
}

func countIndexFields(index typesys.Index) int {
	fields := 0
	for _, object := range index.Objects {
		fields += len(object.Fields)
	}
	return fields
}

func runSchema(ctx context.Context, args []string, w io.Writer, progressW io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) >= 2 && args[0] == "import" && args[1] == "describe" {
		return runSchemaImportDescribe(args[2:], w)
	}
	if len(args) == 0 || args[0] != "load" {
		return flagparse.UsageError("usage: glade schema load [--project <root>] [--json] [--progress|--progress-json|--no-progress] | glade schema import describe --input <describe.json> [--output <schema.json>] [--project-cache <root>]")
	}

	root, jsonOut, progressMode, err := parseProjectProgressFlags(args[1:])
	if err != nil {
		return err
	}
	requestJSONOutput(w, jsonOut)
	renderer := cliui.NewRenderer(cliui.RendererOptions{
		Stderr: progressW,
		Mode:   progressMode,
	})
	renderer.Render(cliui.Event{
		Kind:  cliui.EventPhaseStart,
		Phase: "schema",
		Label: "Loading project",
	})
	p, err := project.Load(root)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "schema failed"})
		return err
	}

	renderer.Render(cliui.Event{
		Kind:    cliui.EventPhaseTick,
		Phase:   "schema",
		Label:   "Loading metadata",
		Current: 1,
		Total:   2,
	})
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "schema failed"})
		return err
	}
	renderer.Render(cliui.Event{
		Kind:    cliui.EventPhaseEnd,
		Phase:   "schema",
		Label:   "Metadata loaded",
		Current: 2,
		Total:   2,
	})
	renderer.Finish(cliui.Result{OK: true, Label: "schema loaded"})
	if jsonOut {
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:  "schema load",
			Status:   "passed",
			ExitCode: 0,
			Project:  p,
			Summary: map[string]any{
				"objects": len(s.Objects),
				"fields":  countSchemaFields(s),
				"sources": packageDirectoryPaths(p),
			},
			Data:        s,
			Suggestions: []string{"glade check"},
		})
	}

	fmt.Fprintln(w, "Glade schema load")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Loaded local metadata")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Objects   %d\n", len(s.Objects))
	fmt.Fprintf(w, "Fields    %d\n", countSchemaFields(s))
	if sources := packageDirectoryPaths(p); len(sources) > 0 {
		fmt.Fprintf(w, "Sources   %s\n", strings.Join(sources, ", "))
	}
	if len(s.Objects) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Objects:")
		budget := cliui.OutputBudget{}
		visible := budget.VisibleCount(len(s.Objects))
		for _, object := range s.Objects[:visible] {
			fmt.Fprintf(w, "  %s\n", object.Name)
		}
		if omitted := budget.OmittedCount(len(s.Objects)); omitted > 0 {
			fmt.Fprintf(w, "  ... %d more objects omitted. Use `glade schema load --project . --json` for complete output.\n", omitted)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Next:")
	fmt.Fprintln(w, "  glade check")
	return nil
}

func countSchemaFields(s gladeschema.Schema) int {
	total := 0
	for _, object := range s.Objects {
		total += len(object.Fields)
	}
	return total
}

func packageDirectoryPaths(p project.Project) []string {
	out := make([]string, 0, len(p.PackageDirectories))
	for _, dir := range p.PackageDirectories {
		if strings.TrimSpace(dir.Path) != "" {
			out = append(out, filepath.ToSlash(dir.Path))
		}
	}
	return out
}

func runSchemaImportDescribe(args []string, w io.Writer) error {
	if len(args) > 0 && isHelpArg(args[0]) {
		return writeSchemaImportDescribeHelp(w)
	}
	input := ""
	output := ""
	projectCache := ""
	parsed, err := flagparse.New("glade schema import describe").
		Bool("json", "j").
		String("input", "").
		String("output", "").
		String("project-cache", "").
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	input = parsed.String("input")
	output = parsed.String("output")
	projectCache = parsed.String("project-cache")
	if strings.TrimSpace(input) == "" {
		return flagparse.UsageError("usage: glade schema import describe --input <describe.json> [--output <schema.json>] [--project-cache <root>]")
	}
	destinations := []cliArtifactDestination{{Name: "--output", Path: output}}
	if strings.TrimSpace(projectCache) != "" {
		destinations = append(destinations, cliArtifactDestination{Name: "--project-cache", Path: codeintel.CacheIndexPath(projectCache)})
	}
	if err := rejectCommandJSONArtifactDestinations(w, destinations...); err != nil {
		return err
	}
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	var catalog orgdescribe.Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return err
	}
	importedSchema := catalog.ToSchema()
	schemaData, err := json.MarshalIndent(importedSchema, "", "  ")
	if err != nil {
		return err
	}
	schemaData = append(schemaData, '\n')
	if strings.TrimSpace(output) == "" {
		if _, err := w.Write(schemaData); err != nil {
			return err
		}
	} else if err := os.WriteFile(output, schemaData, 0o644); err != nil {
		return err
	}
	if strings.TrimSpace(projectCache) == "" {
		return nil
	}
	if err := requireGladeProjectRoot(projectCache); err != nil {
		return err
	}
	return codeintel.WriteSchemaCache(projectCache, importedSchema)
}

func writeSchemaImportDescribeHelp(w io.Writer) error {
	_, err := fmt.Fprintln(w, strings.TrimSpace(`
Import captured Salesforce describe JSON into a local Glade schema.

Usage:
  glade schema import describe --input <describe.json> [--output <schema.json>] [--project-cache <root>]

Flags:
  --input <describe.json>   Captured org describe catalog JSON.
  --output <schema.json>    Write schema JSON to a file. Defaults to stdout.
  --project-cache <root>    Write schema symbols into the project codeintel cache.

Live org capture belongs in a plugin.
`))
	return err
}

func requireGladeProjectRoot(root string) error {
	cleanRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	cleanRoot = filepath.Clean(cleanRoot)
	for _, marker := range []string{"sfdx-project.json", "glade.yml"} {
		_, err := os.Stat(filepath.Join(cleanRoot, marker))
		if err == nil {
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return fmt.Errorf("%s is not a Glade project root (missing sfdx-project.json or glade.yml)", cleanRoot)
}

type checkOptions struct {
	root           string
	outputFormat   string
	stdoutJSON     bool
	outputPath     string
	progressMode   cliui.ProgressMode
	cpuProfilePath string
	memProfilePath string
	perfJSONPath   string
	noCache        bool
}

type checkPerfSummary struct {
	FrontendCacheHit    bool                   `json:"frontendCacheHit"`
	FrontendIndexBuilds int                    `json:"frontendIndexBuilds"`
	SchemaVersion       string                 `json:"schemaVersion"`
	Command             string                 `json:"command"`
	GeneratedAt         string                 `json:"generatedAt"`
	Project             string                 `json:"project"`
	Status              string                 `json:"status"`
	ExitCode            int                    `json:"exitCode"`
	TotalMS             int64                  `json:"totalMs"`
	Summary             sema.Summary           `json:"summary"`
	ProjectLoadNS       int64                  `json:"projectLoadNs"`
	SchemaLoadNS        int64                  `json:"schemaLoadNs"`
	IndexBuildNS        int64                  `json:"indexBuildNs"`
	OutputNS            int64                  `json:"outputNs"`
	SemaPerf            checkSemaPerf          `json:"semaPerf"`
	SemanticCache       checkSemanticCachePerf `json:"semanticCache"`
	CPUProfilePath      string                 `json:"cpuProfilePath,omitempty"`
	MemProfilePath      string                 `json:"memProfilePath,omitempty"`
}

type checkSemanticCachePerf struct {
	Identity      semanticcache.Identity   `json:"identity"`
	Source        semanticcache.Source     `json:"source,omitempty"`
	Waited        bool                     `json:"waited,omitempty"`
	MissReason    semanticcache.MissReason `json:"missReason,omitempty"`
	RetainedBytes int64                    `json:"retainedBytes,omitempty"`
	Evictions     uint64                   `json:"evictions,omitempty"`
}

type checkSemaPerf struct {
	Enabled                  bool           `json:"enabled"`
	TotalNS                  uint64         `json:"totalNs"`
	SourceSchemaEnrichment   checkSemaPhase `json:"sourceSchemaEnrichment"`
	PlatformModel            checkSemaPhase `json:"platformModel"`
	TypeMemberModel          checkSemaPhase `json:"typeMemberModel"`
	MethodBodies             checkSemaPhase `json:"methodBodies"`
	Inheritance              checkSemaPhase `json:"inheritance"`
	QuerySemantics           checkSemaPhase `json:"querySemantics"`
	Export                   checkSemaPhase `json:"export"`
	Mallocs                  uint64         `json:"mallocs"`
	TotalAllocBytes          uint64         `json:"totalAllocBytes"`
	GCCount                  uint64         `json:"gcCount"`
	GCPauseNS                uint64         `json:"gcPauseNs"`
	WorkspacePhysicalReads   uint64         `json:"workspacePhysicalReads"`
	WorkspacePhysicalSources uint64         `json:"workspacePhysicalSources"`
	WorkspaceLogicalViews    uint64         `json:"workspaceLogicalViews"`
	WorkspaceOccurrences     uint64         `json:"workspaceOccurrences"`
	SourceArenaHits          uint64         `json:"sourceArenaHits"`
	SourceArenaMisses        uint64         `json:"sourceArenaMisses"`
	SourceArenaFallbackReads uint64         `json:"sourceArenaFallbackReads"`
}

type checkSemaPhase struct {
	Calls      uint64 `json:"calls"`
	DurationNS uint64 `json:"durationNs"`
}

func runCheck(ctx context.Context, args []string, w io.Writer, progressW io.Writer) (result sema.Result, retErr error) {
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}

	opts, err := parseCheckFlags(args)
	if err != nil {
		return sema.Result{}, err
	}
	requestJSONOutput(w, opts.stdoutJSON)
	perfEnabled := opts.perfJSONPath != ""
	profileDestinations := []cliArtifactDestination{
		{Name: "--perf-json", Path: opts.perfJSONPath},
		{Name: "--cpu-profile", Path: strings.TrimSpace(opts.cpuProfilePath)},
		{Name: "--mem-profile", Path: strings.TrimSpace(opts.memProfilePath)},
	}
	if err := rejectCommandJSONArtifactDestinations(w, profileDestinations...); err != nil {
		return sema.Result{}, err
	}
	if err := validateDistinctCLIArtifactDestinations(
		append(profileDestinations, cliArtifactDestination{Name: "--output", Path: opts.outputPath})...,
	); err != nil {
		return sema.Result{}, err
	}
	if err := requireProject(opts.root); err != nil {
		return sema.Result{}, err
	}
	stopProfile, err := startCLIProfiler(opts.cpuProfilePath, opts.memProfilePath, nil)
	if err != nil {
		return sema.Result{}, err
	}
	defer func() {
		if stopProfile == nil {
			return
		}
		stop := stopProfile
		stopProfile = nil
		if err := stop(); err != nil && retErr == nil {
			retErr = err
		}
	}()
	renderer := cliui.NewRenderer(cliui.RendererOptions{
		Stderr: progressW,
		Mode:   opts.progressMode,
	})
	renderer.Render(cliui.Event{
		Kind:  cliui.EventPhaseStart,
		Phase: "check",
		Label: "Loading project",
	})
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	var totalStarted time.Time
	var projectStarted time.Time
	if perfEnabled {
		totalStarted = time.Now()
		projectStarted = totalStarted
	}
	p, err := project.LoadForBuild(opts.root, nil)
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	var projectLoadNS int64
	if perfEnabled {
		projectLoadNS = time.Since(projectStarted).Nanoseconds()
	}
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: "check failed"})
		return sema.Result{}, err
	}
	if n := len(p.ForceIgnored); n > 0 {
		renderer.Render(cliui.Event{
			Kind:   cliui.EventInfo,
			Phase:  "check",
			Label:  fmt.Sprintf("%d source files excluded by .forceignore", n),
			Detail: "a source deploy skips them",
		})
	}
	renderer.Render(cliui.Event{
		Kind:    cliui.EventPhaseTick,
		Phase:   "check",
		Label:   "Loading metadata",
		Current: 1,
		Total:   4,
	})
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	var schemaStarted time.Time
	if perfEnabled {
		schemaStarted = time.Now()
	}
	s, err := gladeschema.LoadProject(p)
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	var schemaLoadNS int64
	if perfEnabled {
		schemaLoadNS = time.Since(schemaStarted).Nanoseconds()
	}
	var index typesys.Index
	var buildArtifacts typesys.BuildArtifacts
	frontendCacheHit := false
	frontendIndexBuilds := 1
	var indexStarted time.Time
	if perfEnabled {
		indexStarted = time.Now()
	}
	if err != nil {
		index, buildArtifacts = typesys.BuildWithArtifacts(p, gladeschema.Schema{})
		index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESCHEMA001",
			Message:  fmt.Sprintf("metadata schema load failed: %v", err),
		})
	} else {
		renderer.Render(cliui.Event{
			Kind:    cliui.EventPhaseTick,
			Phase:   "check",
			Label:   "Indexing Apex symbols",
			Current: 2,
			Total:   4,
		})
		if err := ctx.Err(); err != nil {
			return sema.Result{}, err
		}
		if apextest.ResolveDiskRuntimeCachePolicy(apextest.Options{NoDiskCache: opts.noCache}).Enabled {
			frontendIndexBuilds = 0
			frontend := frontendcache.LoadOrBuild(p, s, func() (typesys.Index, typesys.BuildArtifacts) {
				frontendIndexBuilds++
				return typesys.BuildWithArtifacts(p, s)
			})
			index, buildArtifacts = frontend.Index, frontend.Artifacts
			frontendCacheHit = frontend.Hit
			if frontend.Reused {
				frontendIndexBuilds++
			}
		} else {
			index, buildArtifacts = typesys.BuildWithArtifacts(p, s)
		}
	}
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	var indexBuildNS int64
	if perfEnabled {
		indexBuildNS = time.Since(indexStarted).Nanoseconds()
	}
	renderer.Render(cliui.Event{
		Kind:    cliui.EventPhaseTick,
		Phase:   "check",
		Label:   "Running semantic checks",
		Current: 3,
		Total:   4,
	})
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	var semaCounters *sema.PerfCounters
	var semanticCachePerf checkSemanticCachePerf
	if perfEnabled {
		semaCounters = &sema.PerfCounters{Enabled: true}
	}
	var componentDiagnostics []diagnostic.Diagnostic
	invokeCheckGenerationValidationHook()
	if generationErr := typesys.ValidateBuildGeneration(index, &buildArtifacts); generationErr != nil {
		diagnostics := append([]diagnostic.Diagnostic(nil), index.Diagnostics...)
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADEGEN001",
			Message:  generationErr.Error(),
		})
		result = sema.Result{
			Project: index.Project,
			Summary: sema.Summary{
				Types:       len(index.Types),
				Triggers:    len(index.Triggers),
				Objects:     len(index.Objects),
				Diagnostics: len(diagnostics),
			},
			Diagnostics: diagnostics,
		}
	} else {
		analyzeOptions := sema.AnalyzeOptions{
			Diagnostics:                    true,
			ExportTypes:                    true,
			SuppressPerformanceDiagnostics: true,
			PerfCounters:                   semaCounters,
			BuildArtifacts:                 &buildArtifacts,
		}
		var analysisIndex typesys.Index
		analysisIndex, componentDiagnostics = deployedComponents(apextest.SemanticAnalysisIndex(index), p)
		identity, identityErr := semanticcache.IdentityForBuild(analysisIndex, &buildArtifacts, analyzeOptions)
		if identityErr != nil {
			return sema.Result{}, identityErr
		}
		cacheAllowed := apextest.ResolveDiskRuntimeCachePolicy(apextest.Options{NoDiskCache: opts.noCache}).Enabled
		semanticCachePerf.Identity = identity
		invokeCheckSemanticIdentityHook()
		cached := func(identity semanticcache.Identity, analyze func() sema.Result) (sema.Result, semanticcache.Access, error) {
			return checkSemanticResults.GetOrCompute(ctx, semanticcache.Request{
				Identity:     identity,
				ProjectRoot:  index.Project.Root,
				RelativePath: filepath.Join(".glade", "semantic", "result-"+identity.OptionsFingerprint+".json"), // precheck:allow the cache file name, a hash of the analysis options
				NoDisk:       !cacheAllowed,
				BypassMemory: !cacheAllowed,
			}, func() (sema.Result, error) {
				analyzed := analyze()
				if err := typesys.ValidateBuildGeneration(index, &buildArtifacts); err != nil {
					return sema.Result{}, err
				}
				return analyzed, nil
			})
		}
		// The test gate reads the same entry, so it holds the plain analysis.
		// A project with a missing type has a second entry for its deployment.
		// An index without the rejected components is only analyzed here, so
		// it has the deployment entry alone.
		var deployed *sema.Result
		deploymentIdentity := identity
		deploymentIdentity.OptionsFingerprint += "-deployment" // precheck:allow a second cache entry for the same analysis options
		deployment := func() sema.Result {
			if deployed == nil {
				analyzed, _ := sema.AnalyzeDeployment(analysisIndex, analyzeOptions)
				deployed = &analyzed
			}
			return *deployed
		}
		var cachedResult sema.Result
		var access semanticcache.Access
		var cacheErr error
		if analysisIndex.CustomSchemaClosed || len(analysisIndex.RejectedComponents) != 0 {
			cachedResult, access, cacheErr = cached(deploymentIdentity, deployment)
		} else {
			cachedResult, access, cacheErr = cached(identity, func() sema.Result {
				analyzed, plain := sema.AnalyzeDeployment(analysisIndex, analyzeOptions)
				deployed = &analyzed
				return plain
			})
			if cacheErr == nil && sema.HasMissingType(cachedResult.Diagnostics) {
				cachedResult, _, cacheErr = cached(deploymentIdentity, deployment)
			}
		}
		semanticCachePerf.Source = access.Source
		semanticCachePerf.Waited = access.Waited
		semanticCachePerf.MissReason = access.DiskMissReason
		semanticCachePerf.RetainedBytes = access.RetainedBytes
		semanticCachePerf.Evictions = access.Evictions
		if cacheErr != nil {
			var mismatch *typesys.SourceSnapshotMismatchError
			if !errors.As(cacheErr, &mismatch) {
				return sema.Result{}, cacheErr
			}
			result = checkGenerationErrorResult(index, cacheErr)
		} else if generationErr := typesys.ValidateBuildGeneration(index, &buildArtifacts); generationErr != nil {
			checkSemanticResults.Evict(identity)
			checkSemanticResults.Evict(deploymentIdentity)
			result = checkGenerationErrorResult(index, generationErr)
		} else {
			result = cachedResult
			// Group metadata belongs to the loaded project, outside the Apex
			// semantic cache. Use this request's snapshot on every check.
			if extra := sema.CheckProjectKnowledgeDataCategories(index, p, analyzeOptions); len(extra) != 0 {
				result.Diagnostics = sema.MergeKnowledgeDataCategoryDiagnostics(result.Diagnostics, extra)
				result.Summary.Diagnostics += len(extra)
			}
		}
	}
	result.Diagnostics = sema.CheckInnerTypeNestingMessages(index, checkDiagnostics(result.Diagnostics))
	result.Summary.Diagnostics = len(result.Diagnostics)
	result = withCustomMetadataTypeDiagnostics(result, index)
	fieldDefinitions := customFieldDefinitionDiagnostics(index, p)
	componentDiagnostics = withoutRepeatedFields(componentDiagnostics, fieldDefinitions)
	result = withErrors(result, withFieldPositions(fieldDefinitions, p))
	if len(componentDiagnostics) != 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), componentDiagnostics...)
		result.Summary.Diagnostics += len(componentDiagnostics)
	}
	result = withErrors(result, withFieldPositions(rollupFormulaDiagnostics(index, p), p))
	result = withErrors(result, customLabelDescriptionDiagnostics(p))
	result = withAutomationDiagnostics(result, p)
	result = withFlowActionNamespaceDiagnostics(result, p, index)
	if extra := visualforce.PagePermissionDiagnostics(p); len(extra) > 0 {
		result.Diagnostics = append(slices.Clone(result.Diagnostics), extra...)
		result.Summary.Diagnostics += len(extra)
	}
	result.Diagnostics = sema.DeployedSourcePositions(index, &buildArtifacts, result.Diagnostics)
	result = withProjectSourceWarnings(result, p)
	result = withDataWeaveToolchainWarning(result, p)
	if err := ctx.Err(); err != nil {
		return sema.Result{}, err
	}
	renderer.Render(cliui.Event{
		Kind:    cliui.EventPhaseEnd,
		Phase:   "check",
		Label:   "Semantic checks complete",
		Current: 4,
		Total:   4,
	})
	renderer.Finish(cliui.Result{
		OK:       !result.HasErrors(),
		Label:    "check complete",
		ExitCode: exitCodeForOK(!result.HasErrors()),
	})

	var outputStarted time.Time
	if perfEnabled {
		outputStarted = time.Now()
	}
	out := w
	var file *os.File
	if opts.outputPath != "" && !(opts.stdoutJSON && isCommandJSONDestination(w, opts.outputPath)) {
		if err := os.MkdirAll(filepath.Dir(opts.outputPath), 0o750); err != nil {
			return result, err
		}
		file, err = os.OpenFile(opts.outputPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return result, err
		}
		defer func() {
			retErr = errors.Join(retErr, file.Close())
		}()
		out = file
		if opts.stdoutJSON {
			out = io.MultiWriter(file, w)
		}
	}

	var writeErr error
	switch opts.outputFormat {
	case "json":
		checkData := result
		checkData.Diagnostics = nil
		writeErr = writeCLIJSONEnvelope(out, cliJSONEnvelope{
			Command:     "check",
			Status:      statusForOK(!result.HasErrors()),
			ExitCode:    exitCodeForOK(!result.HasErrors()),
			Project:     result.Project,
			Summary:     result.Summary,
			Diagnostics: diagnosticsJSON(result.Project.Root, result.Diagnostics),
			Artifacts:   []any{},
			Suggestions: []string{"glade schema load --project .", "glade check --project ."},
			Data:        checkData,
		})
	case "sarif":
		writeErr = diagnostic.Report{Diagnostics: result.Diagnostics}.WriteSARIF(out)
	case "github":
		writeErr = diagnostic.Report{Diagnostics: result.Diagnostics}.WriteGitHubAnnotations(out)
	default:
		writeErr = cliui.WriteCheckResult(out, cliui.CheckResultInfo{
			ProjectRoot: result.Project.Root,
			Types:       result.Summary.Types,
			Triggers:    result.Summary.Triggers,
			Objects:     result.Summary.Objects,
			ExitCode:    exitCodeForOK(!result.HasErrors()),
			Diagnostics: result.Diagnostics,
		})
	}
	var outputNS int64
	if perfEnabled {
		outputNS = time.Since(outputStarted).Nanoseconds()
	}
	if writeErr != nil {
		return result, writeErr
	}
	if stopProfile != nil {
		stop := stopProfile
		stopProfile = nil
		if err := stop(); err != nil {
			return result, err
		}
	}
	if perfEnabled {
		if err := writeCheckPerfJSON(opts.perfJSONPath, result, checkPerfSummary{
			FrontendCacheHit: frontendCacheHit, FrontendIndexBuilds: frontendIndexBuilds,
			ProjectLoadNS:  projectLoadNS,
			SchemaLoadNS:   schemaLoadNS,
			IndexBuildNS:   indexBuildNS,
			OutputNS:       outputNS,
			TotalMS:        time.Since(totalStarted).Milliseconds(),
			SemaPerf:       newCheckSemaPerf(*semaCounters),
			SemanticCache:  semanticCachePerf,
			CPUProfilePath: strings.TrimSpace(opts.cpuProfilePath),
			MemProfilePath: strings.TrimSpace(opts.memProfilePath),
		}); err != nil {
			return result, err
		}
	}
	return result, nil
}

// checkDiagnostics presents the captured deployment wording for selected diagnostics.
// The semantic result may be cached, so keep its diagnostics intact.
func checkDiagnostics(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if len(diagnostics) == 0 {
		return diagnostics
	}
	presented := sema.DiagnosticsWithSharedFieldTypesCollapsed(diagnostics)
	for i, d := range presented {
		showNative := d.HasNativeTokenRange || d.NativeMessage == sema.QueryWithBindsOverloadNativeMessage ||
			(d.Code == "GLADESEMA028" && strings.HasPrefix(d.NativeMessage, "Property not added until version ")) ||
			// The local text of a rejected call only says "unknown method".
			d.Code == "GLADESEMA008" ||
			unknownLocalTypeNativeDeployment(d)
		if showNative && d.NativeMessage != "" {
			presented[i].Message = d.NativeMessage
		}
	}
	return presented
}

// unknownLocalTypeNativeDeployment reports the diagnostic for a local
// declaration whose written type no source, schema or platform type names. Its
// range starts at the written type, where the deployment puts the error.
//
// NATIVE deployment receipts classes/<own-namespace probe a28> 1:56 and a30
// 1:56, "Invalid type: <type as written>", API 50.0-68.0 (oracle fast-grid
// 20261125, probes with V035OwnRej_a28 and a30 sources).
func unknownLocalTypeNativeDeployment(d diagnostic.Diagnostic) bool {
	ref, ok := strings.CutPrefix(d.NativeMessage, "Invalid type: ")
	return ok && d.Code == "GLADESEMA006" && d.Range != nil && !d.HasNativeTokenRange &&
		strings.HasSuffix(d.Message, ` with unknown type "`+ref+`"`) && strings.Contains(d.Message, ` declares local "`)
}

func parseCheckFlags(args []string) (checkOptions, error) {
	opts := checkOptions{root: ".", outputFormat: "text"}
	parsed, err := flagparse.New("glade check").
		String("project", "p").
		Bool("json", "j").
		String("format", "").
		String("output", "o").
		String("cpu-profile", "").
		String("mem-profile", "").
		String("perf-json", "").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Bool("no-cache", "").
		Parse(args)
	if err != nil {
		return checkOptions{}, err
	}
	if parsed.String("project") != "" {
		opts.root = parsed.String("project")
	}
	opts.stdoutJSON = parsed.Bool("json")
	if opts.stdoutJSON {
		opts.outputFormat = "json"
	}
	if parsed.String("format") != "" {
		opts.outputFormat = strings.ToLower(strings.TrimSpace(parsed.String("format")))
		if parsed.Bool("json") && opts.outputFormat != "json" {
			return checkOptions{}, flagparse.UsageError("--json requires --format json when --format is supplied")
		}
	}
	switch opts.outputFormat {
	case "text", "json", "sarif", "github":
	default:
		return checkOptions{}, usageErrorf("--format must be text, json, sarif, or github")
	}
	opts.outputPath = parsed.String("output")
	opts.cpuProfilePath = parsed.String("cpu-profile")
	opts.memProfilePath = parsed.String("mem-profile")
	opts.perfJSONPath = parsed.String("perf-json")
	if strings.TrimSpace(opts.perfJSONPath) == "" {
		opts.perfJSONPath = ""
	}
	opts.noCache = parsed.Bool("no-cache")
	opts.progressMode = progressModeForFlags(opts.outputFormat == "json", parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	return opts, nil
}

func checkGenerationErrorResult(index typesys.Index, generationErr error) sema.Result {
	diagnostics := append([]diagnostic.Diagnostic(nil), index.Diagnostics...)
	diagnostics = append(diagnostics, diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADEGEN001",
		Message:  generationErr.Error(),
	})
	return sema.Result{
		Project: index.Project,
		Summary: sema.Summary{
			Types:       len(index.Types),
			Triggers:    len(index.Triggers),
			Objects:     len(index.Objects),
			Diagnostics: len(diagnostics),
		},
		Diagnostics: diagnostics,
	}
}

func newCheckSemaPerf(counters sema.PerfCounters) checkSemaPerf {
	phase := func(counters sema.PhaseCounters) checkSemaPhase {
		return checkSemaPhase{Calls: counters.Calls, DurationNS: counters.DurationNS}
	}
	return checkSemaPerf{
		Enabled:                  counters.Enabled,
		TotalNS:                  counters.TotalNS,
		SourceSchemaEnrichment:   phase(counters.SourceSchemaEnrichment),
		PlatformModel:            phase(counters.PlatformModel),
		TypeMemberModel:          phase(counters.TypeMemberModel),
		MethodBodies:             phase(counters.MethodBodies),
		Inheritance:              phase(counters.Inheritance),
		QuerySemantics:           phase(counters.QuerySemantics),
		Export:                   phase(counters.Export),
		Mallocs:                  counters.Mallocs,
		TotalAllocBytes:          counters.TotalAllocBytes,
		GCCount:                  counters.GCCount,
		GCPauseNS:                counters.GCPauseNS,
		WorkspacePhysicalReads:   counters.WorkspacePhysicalReads,
		WorkspacePhysicalSources: counters.WorkspacePhysicalSources,
		WorkspaceLogicalViews:    counters.WorkspaceLogicalViews,
		WorkspaceOccurrences:     counters.WorkspaceOccurrences,
		SourceArenaHits:          counters.SourceArenaHits,
		SourceArenaMisses:        counters.SourceArenaMisses,
		SourceArenaFallbackReads: counters.SourceArenaFallbackReads,
	}
}

func writeCheckPerfJSON(path string, result sema.Result, perf checkPerfSummary) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	absRoot, _ := filepath.Abs(result.Project.Root)
	perf.SchemaVersion = "1.0"
	perf.Command = "check"
	perf.GeneratedAt = time.Now().UTC().Format(time.RFC3339)
	perf.Project = absRoot
	perf.Status = statusForOK(!result.HasErrors())
	perf.ExitCode = exitCodeForOK(!result.HasErrors())
	perf.Summary = result.Summary
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(perf, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

type cliArtifactDestination struct {
	Name string
	Path string
}

func validateDistinctCLIArtifactDestinations(destinations ...cliArtifactDestination) error {
	nonEmpty := 0
	for _, destination := range destinations {
		if destination.Path != "" {
			nonEmpty++
		}
	}
	if nonEmpty <= 1 {
		return nil
	}
	resolved := make(map[string]string, nonEmpty)
	type existingDestination struct {
		name string
		info os.FileInfo
	}
	existing := make([]existingDestination, 0, nonEmpty)
	for _, destination := range destinations {
		if destination.Path == "" {
			continue
		}
		path, err := resolveCLIArtifactDestination(destination.Path)
		if err != nil {
			return fmt.Errorf("resolve %s artifact destination: %w", destination.Name, err)
		}
		if previous, ok := resolved[path]; ok {
			return usageErrorf("%s and %s must use different paths; they resolve to the same path", previous, destination.Name)
		}
		resolved[path] = destination.Name
		info, err := os.Stat(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return fmt.Errorf("stat %s artifact destination: %w", destination.Name, err)
		}
		for _, previous := range existing {
			if os.SameFile(previous.info, info) {
				return usageErrorf("%s and %s must use different paths; they resolve to the same path", previous.name, destination.Name)
			}
		}
		existing = append(existing, existingDestination{name: destination.Name, info: info})
	}
	return nil
}

func resolveCLIArtifactDestination(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(absolute)
	current := clean
	var unresolved []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			for index := len(unresolved) - 1; index >= 0; index-- {
				resolved = filepath.Join(resolved, unresolved[index])
			}
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return clean, nil
		}
		unresolved = append(unresolved, filepath.Base(current))
		current = parent
	}
}

func loadIndex(root string) (typesys.Index, error) {
	_, index, err := loadProjectIndex(root)
	if err != nil {
		return typesys.Index{}, err
	}
	return index, nil
}

func loadProjectIndex(root string) (project.Project, typesys.Index, error) {
	p, err := project.Load(root)
	if err != nil {
		return project.Project{}, typesys.Index{}, err
	}
	return p, buildProjectIndex(p), nil
}

func buildProjectIndex(p project.Project) typesys.Index {
	index, _ := buildProjectIndexWithArtifacts(p)
	return index
}

// buildProjectIndexWithArtifacts also returns the digests of the sources the
// build read.
func buildProjectIndexWithArtifacts(p project.Project) (typesys.Index, typesys.BuildArtifacts) {
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		index, artifacts := typesys.BuildWithArtifacts(p, gladeschema.Schema{})
		index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESCHEMA001",
			Message:  fmt.Sprintf("metadata schema load failed: %v", err),
		})
		return index, artifacts
	}
	return typesys.BuildWithArtifacts(p, s)
}

func loadProjectIndexWithProgress(root, phase string, renderer cliui.Renderer) (project.Project, typesys.Index, error) {
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseStart, Phase: phase, Label: "Loading project"})
	p, err := project.Load(root)
	if err != nil {
		renderer.Finish(cliui.Result{OK: false, Label: phase + " failed"})
		return project.Project{}, typesys.Index{}, err
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: phase, Label: "Loading metadata", Current: 1, Total: 3})
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		index := typesys.Build(p, gladeschema.Schema{})
		index.Diagnostics = append(index.Diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESCHEMA001",
			Message:  fmt.Sprintf("metadata schema load failed: %v", err),
		})
		renderer.Render(cliui.Event{Kind: cliui.EventWarn, Phase: phase, Label: "metadata load failed", Detail: err.Error(), Current: 1, Total: 3})
		return p, index, nil
	}
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseTick, Phase: phase, Label: "Indexing Apex symbols", Current: 2, Total: 3})
	index := typesys.Build(p, s)
	renderer.Render(cliui.Event{Kind: cliui.EventPhaseEnd, Phase: phase, Label: "Index ready", Current: 3, Total: 3})
	return p, index, nil
}

type execProjectLoad struct {
	project   project.Project
	index     typesys.Index
	artifacts *typesys.BuildArtifacts
	org       storage.OrgState
	orgErr    error
	// automation is set with org.
	automation *automation.Index
	err        error
}

func loadExecProject(root string, loadOrg bool) execProjectLoad {
	p, err := project.Load(root)
	if err != nil {
		return execProjectLoad{err: err}
	}
	index, artifacts := buildProjectIndexWithArtifacts(p)
	load := execProjectLoad{project: p, index: index, artifacts: &artifacts}
	if loadOrg {
		load.automation = new(automation.Index)
		load.org, load.orgErr = orgStateFromIndexWithSpread(root, p, index, true, load.automation)
	}
	return load
}

// In the depth-trigger captures an inline insert points at new when the
// constructor names a declared custom field hidden from the anonymous user.
func hiddenInsertConstructorDiagnostic(d diagnostic.Diagnostic, hidden map[string][]string, prepared apextest.PreparedAnonymousSource) bool {
	if len(hidden) == 0 || d.NativePosition == nil || d.Code != "GLADESEMA027" ||
		(prepared.APIVersion != "62.0" && prepared.APIVersion != "67.0") {
		return false
	}
	name, ctor := strings.CutPrefix(d.NativeMessage, "Field does not exist: ")
	field, object, _ := strings.Cut(name, " on ")
	if !ctor || !strings.HasSuffix(strings.ToLower(object), "__c") {
		return false
	}
	for owner, fields := range hidden {
		if strings.EqualFold(owner, object) && slices.ContainsFunc(fields, func(f string) bool { return strings.EqualFold(f, field) }) {
			program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: prepared.APIVersion, PrefixStatementCandidates: true})
			return err == nil && slices.ContainsFunc(program.Instructions, func(inst ir.Instruction) bool {
				return inst.Op == ir.OpDML && inst.Name == "insert" && inst.DMLMode == ir.DMLModeDefault &&
					strings.EqualFold(inst.Expr.Callee, "new:"+object) && inst.Expr.Pos == d.NativePosition.Offset
			})
		}
	}
	return false
}

func anonymousBodyDiagnosticError(d diagnostic.Diagnostic, source string) error {
	missingObjectMethod := d.Code == "GLADESEMA008" && d.NativeMessage == "Method does not exist or incorrect signature: void addDays(Integer) from the type Object"
	missingField := d.Code == "GLADESEMA027" && strings.HasPrefix(d.NativeMessage, "Variable does not exist: ")
	missingConstructorField := d.Code == "GLADESEMA019" && strings.HasPrefix(d.NativeMessage, "Field does not exist: ")
	if d.Range != nil && d.HasNativeTokenRange && (missingObjectMethod || missingField || missingConstructorField || d.Code == "GLADESEMA006") {
		at := d.Range.Start
		return fmt.Errorf("%s: %d:%d %s", d.Code, at.Line, at.Column, d.NativeMessage)
	}
	if d.NativeMessage != "" && d.Range != nil && strings.HasPrefix(d.Code, "GLADESEMA_QUERY_") {
		offset := d.Range.Start.Offset
		if d.HasNativeTokenRange || d.NativePosition != nil || (offset >= 0 && offset < len(source) && source[offset] == '[') {
			return errors.New(anonymousDiagnosticMessage(d))
		}
	}
	nativeCollectionCall := d.Code == "GLADESEMA023" && d.HasNativeTokenRange
	if d.Range != nil && d.NativeMessage != "" && (nativeCollectionCall || d.Message == d.NativeMessage &&
		(strings.HasPrefix(d.NativeMessage, "Operation instanceof is always true since an instance of List<") ||
			d.NativeMessage == sema.QueryWithBindsOverloadNativeMessage)) {
		at := d.Range.Start
		return fmt.Errorf("%s: line %d, column %d: %s", d.Code, at.Line, at.Column, d.NativeMessage)
	}
	if d.NativeMessage != "" && (d.NativeLine != nil || sema.CoalesceTypeRefusal(d.NativeMessage)) {
		return fmt.Errorf("%s: %s", d.Code, anonymousDiagnosticMessage(d))
	}
	if d.NativePosition != nil {
		missingVariable := strings.HasPrefix(cmp.Or(d.NativeMessage, d.Message), "Variable does not exist: ") &&
			(d.Code == "GLADESEMA_HISTORICAL_FIELD" || d.HasNativeTokenRange && (d.Code == "GLADESEMA021" || d.Code == "GLADESEMA027" || d.Code == "GLADESEMA028"))
		missingConstructorField := d.HasNativeTokenRange && d.Code == "GLADESEMA027" && strings.HasPrefix(d.NativeMessage, "Field does not exist: ")
		if missingVariable || missingConstructorField {
			return fmt.Errorf("%s: %s", d.Code, anonymousDiagnosticMessage(d))
		}
	}
	if d.Range != nil && d.HasNativeTokenRange && d.Code == "GLADESEMA019" &&
		(d.NativeMessage == "No type arguments provided for a parameterized type: System.Iterable" ||
			strings.HasPrefix(d.NativeMessage, "Operation instanceof is always true since an instance of ") &&
				strings.Contains(d.NativeMessage, " is always an instance of System.Iterable<")) {
		at := d.Range.Start
		return fmt.Errorf("%s: line %d, column %d: %s", d.Code, at.Line, at.Column, d.NativeMessage)
	}
	return fmt.Errorf("%s: %s", d.Code, d.Message)
}

// Execute Anonymous can use a local source tree that contains undeployable
// units. Report a saved unit's call errors only when execution reaches it.
func execProjectCallValidator(index typesys.Index, artifacts *typesys.BuildArtifacts) func(string) error {
	bodyDiagnostics := sema.RuntimeSourceBodyDiagnostics(apextest.SemanticAnalysisIndex(index), artifacts)
	checked := make(map[string]error)
	return func(file string) error {
		if err, ok := checked[file]; ok {
			return err
		}
		var err error
		for _, d := range bodyDiagnostics(file) {
			if d.Severity == diagnostic.Error && execProjectCallRejected(d) {
				err = anonymousBodyDiagnosticError(d, "")
				break
			}
		}
		checked[file] = err
		return err
	}
}

func execProjectCallRejected(d diagnostic.Diagnostic) bool {
	if d.Code == "GLADESEMA028" && (d.NativeMessage == "Argument must be a Platform Event sObject type." ||
		strings.HasPrefix(d.NativeMessage, "Method does not exist or incorrect signature: void publish(List<FileEvent>")) {
		return true
	}
	return d.Code == "GLADESEMA023" && d.Message == d.NativeMessage &&
		strings.HasPrefix(d.Message, "Method does not exist or incorrect signature: void add(") &&
		strings.Contains(d.Message, " from the type List<")
}

func runExec(ctx context.Context, args []string, w io.Writer) error {
	return runExecWithProjectLoader(ctx, args, w, io.Discard, loadExecProject)
}

// Pass the loader and optional debug sink per call so tests can synchronize
// concurrent execs without changing shared process state.
func runExecWithProjectLoader(ctx context.Context, args []string, w, stderr io.Writer, loader func(string, bool) execProjectLoad, debugSink ...func(vm.DebugEvent)) error {
	debug := false
	tracePath := ""
	debugLogPath := ""
	debugLogMode := "summary"
	limitMode := vm.LimitMode("")
	limitProfile := ""
	var limitCaps vm.LimitCaps
	limitCapsSet := false
	execParser := flagparse.New("glade exec").
		Bool("json", "j").
		Bool("debug", "").
		String("project", "p").
		String("db", "").
		Bool("dry-run", "").
		String("trace", "t").
		String("trace-limit", "").
		String("debug-log", "").
		String("log-out", "").
		String("limit-mode", "").
		String("limit-profile", "").
		AllowPositionals(true).
		String("limit-queries", "").
		String("limit-query-rows", "").
		String("limit-dml-statements", "").
		String("limit-dml-rows", "").
		String("limit-heap-size", "").
		String("limit-cpu-ms", "").
		String("limit-callouts", "").
		String("limit-email-invocations", "").
		String("limit-async-jobs", "").
		String("limit-future-calls", "").
		String("limit-queueable-jobs", "").
		String("limit-batch-jobs", "").
		String("limit-scheduled-jobs", "").
		String("limit-sosl-queries", "").
		String("limit-query-locator-rows", "").
		String("limit-run-as", "").
		String("limit-savepoints", "").
		String("limit-savepoint-rollbacks", "").
		String("limit-publish-immediate-dml", "")
	parsed, err := execParser.Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if err := ctx.Err(); err != nil {
		return err
	}
	visualforce.SetPersistentGateCache(apextest.ResolveDiskRuntimeCachePolicy(apextest.Options{}).Enabled)
	jsonOut := parsed.Bool("json")
	debug = parsed.Bool("debug")
	if jsonOut && debug {
		return flagparse.UsageError("--debug cannot be combined with --json")
	}
	projectRoot := strings.TrimSpace(parsed.String("project"))
	runtimeProjectRoot := projectRoot
	dbPath := strings.TrimSpace(parsed.String("db"))
	dryRun := parsed.Bool("dry-run")
	if dbPath != "" && projectRoot == "" {
		projectRoot = "."
	}
	if runtimeProjectRoot == "" && dbPath == "" && currentDirIsGladeProjectRoot() {
		projectRoot = "."
		runtimeProjectRoot = "."
	}
	tracePath = parsed.String("trace")
	traceLimit := 0
	if value := strings.TrimSpace(parsed.String("trace-limit")); value != "" {
		if traceLimit, err = strconv.Atoi(value); err != nil || traceLimit <= 0 {
			return flagparse.UsageError("--trace-limit must be a positive number of events")
		}
	}
	debugLogArg := strings.TrimSpace(parsed.String("debug-log"))
	logOutPath := strings.TrimSpace(parsed.String("log-out"))
	switch debugLogArg {
	case "", "summary":
		debugLogMode = "summary"
	case "raw":
		debugLogMode = "raw"
	case "-":
		debugLogMode = "raw"
		debugLogPath = "-"
	default:
		debugLogPath = debugLogArg
	}
	if logOutPath != "" {
		debugLogPath = logOutPath
	}
	if isCommandJSONDestination(w, debugLogPath) {
		debugLogPath = "-"
	}
	if err := rejectCommandJSONArtifactDestinations(w, cliArtifactDestination{Name: "--trace", Path: tracePath}); err != nil {
		return err
	}
	if parsed.String("limit-mode") != "" {
		mode, err := parseLimitMode(parsed.String("limit-mode"))
		if err != nil {
			return err
		}
		limitMode = mode
	}
	limitProfile = strings.TrimSpace(parsed.String("limit-profile"))
	limitCaps, limitCapsSet, err = parseLimitCapsFromFlags(limitProfile, parsed.String)
	if err != nil {
		return err
	}
	sourceParts := parsed.Positionals
	if len(sourceParts) == 0 {
		return flagparse.UsageError("usage: glade exec [--project <root>] [--db <path>] [--dry-run] [--json] [--trace <path>] [--debug-log <path>] [--limit-mode <mode>] '<anonymous apex>'")
	}

	anonymousSource := strings.Join(sourceParts, " ")

	// Project loading owns its index and org until the channel transfers them.
	// Only the immutable, sync.Once-protected platform tables are shared with
	// VM startup. Join the loader before returning, even on cancellation: the
	// underlying project loader does not support interrupting filesystem work.
	var projectLoad chan execProjectLoad
	if runtimeProjectRoot != "" {
		projectLoad = make(chan execProjectLoad, 1)
		go func(root string, loadOrg bool) {
			projectLoad <- loader(root, loadOrg)
		}(runtimeProjectRoot, dbPath == "")
	}

	stdout := w
	if jsonOut || debug || debugLogMode == "summary" || debugLogMode == "raw" || debugLogPath != "" {
		stdout = nil
	}
	// Build the shared analysis view early to keep its temporary allocations
	// out of the phase that retains the anonymous analysis model.
	// VM type and method indexes are built on their first lookup.
	_ = typesys.StandardPlatformSymbolView()
	machine := vm.New(stdout)
	if len(debugSink) > 0 {
		machine.SetDebugOutputSink(debugSink[0])
	}
	// glade exec runs anonymous Apex; native anonymous transactions keep their
	// own reflection boundary inside named helpers (reference_only_names).
	machine.SetToolingExecuteAnonymous(true)
	// Match sf apex run, which invokes SOAP executeAnonymous.
	machine.SetSOAPExecuteAnonymous(true)
	machine.EnableDeferredFutures()
	machine.SetTraceEnabled(tracePath != "" || debug || jsonOut || debugLogMode != "" || debugLogPath != "")
	machine.SetTraceEventLimit(traceLimit)
	defer vm.HeapBoundDump()
	if limitMode != "" {
		machine.SetLimitMode(limitMode)
	}
	if limitCapsSet {
		machine.SetLimitCaps(limitCaps)
	}
	var store *storage.SQLiteStore
	var unprojectedRecordTypes map[string][]storage.RecordTypeInfo
	var openedProject openedDBProject
	var execProject project.Project
	var projectIndex typesys.Index
	var requestedAPIVersion string
	var projectArtifacts *typesys.BuildArtifacts
	hasProjectRuntime := false
	var execAutomation *automation.Index
	if runtimeProjectRoot != "" {
		load := <-projectLoad
		// Preserve the serial loader's error precedence even if cancellation
		// arrived while loading. Org loading also finishes before this join.
		if load.err != nil {
			return load.err
		}
		if dbPath == "" && load.orgErr != nil {
			return load.orgErr
		}
		execProject = load.project
		projectIndex = load.index
		requestedAPIVersion = load.project.RequestedSourceVersion()
		projectArtifacts = load.artifacts
		hasProjectRuntime = true
		if load.project.Root != "" {
			visualforce.SetVMRenderEnvironment(machine, load.project)
			defer visualforce.ClearVMRenderEnvironment(machine)
		}
		if dbPath == "" {
			org := load.org
			execAutomation = load.automation
			machine.SetOrg(&org)
			machine.SetCurrentNamespace(org.Namespace)
		}
	}
	warn := newDBWarner(stderr)
	openDatabase := func() error {
		load := (*storage.SQLiteStore).LoadWithProjectBinding
		if !dryRun {
			load = (*storage.SQLiteStore).LoadForSaveWithProjectBinding
		}
		loadedStore, org, err := openDBStoreWithLoad(w, dbPath, projectRoot, load, &openedProject, dbOpenOptions{reading: dryRun, warn: warn})
		if err != nil {
			return err
		}
		store = loadedStore
		fileBacked, err := store.FileBacked()
		if err != nil {
			return err
		}
		if fileBacked {
			org.SetLocalJobClock(time.Now)
		}
		if openedProject.project.Root != "" {
			execProject = openedProject.project
		}
		machine.SetOrg(&org)
		if len(execProject.PermissionSetFiles) > 0 {
			unprojectedRecordTypes = apextest.ApplyExecPermissionSetRecordTypes(&org, &openedProject.org, execProject, machine.CurrentUserPermissionSetIDs())
			if len(unprojectedRecordTypes) > 0 {
				machine.SetOrg(&org)
			}
		}
		machine.SetCurrentNamespace(org.Namespace)
		return nil
	}
	defer func() {
		if store != nil {
			_ = store.Close()
		}
	}()
	if dbPath != "" {
		if sqliteDBNeedsInitialization(dbPath) {
			// Use the same initial schema for admission without creating the
			// database or its parent if compilation fails.
			var initialProject *project.Project
			if !hasProjectRuntime {
				initialProject = &execProject
			}
			org, _, _, err := loadDBProject(projectRoot, true, initialProject)
			if err != nil {
				return err
			}
			storage.EnsureDeterministicPlatformData(&org)
			machine.SetOrg(&org)
			machine.SetCurrentNamespace(org.Namespace)
		} else if err := openDatabase(); err != nil {
			return err
		}
		if !hasProjectRuntime {
			projectIndex = sema.WithAnonymousOrgSchema(projectIndex, machine.Org, false)
		}
	}
	writeFlowsNotRunNotice(stderr, execProject, execAutomation, dbPath != "")
	preparedAnonymous, err := apextest.PrepareAnonymousSource(anonymousSource, projectIndex, projectIndex.Project.SourceAPIVersion)
	if err != nil {
		var declaration *apextest.AnonymousDeclarationAnalysisError
		if errors.As(err, &declaration) {
			d := declaration.Diagnostic
			return fmt.Errorf("%s: %s", d.Code, anonymousDiagnosticMessage(d))
		}
		return err
	}
	defer preparedAnonymous.Close()
	analysisIndex := preparedAnonymous.Index
	var hiddenFields map[string][]string
	if machine.Org != nil {
		// Keep the fallback for field-only grants. A grant paired with record
		// type visibility follows the actual assignment for both.
		machine.SetAssumeDeployedPermissionSets(true)
		machine.SetDeployedFieldGrantExclusions(apextest.PermissionSetsWithRecordTypeGrants(machine.Org, execProject))
		hiddenFields = machine.AnonymousPolicyHiddenFields(preparedAnonymous.APIVersion, preparedAnonymous.Body)
	}
	analysisIndex, analysis := sema.AnalyzeAnonymousWithFieldVisibility(analysisIndex, preparedAnonymous.Body,
		cmp.Or(requestedAPIVersion, preparedAnonymous.APIVersion), hiddenFields, machine.AnonymousConstructorFieldHidden, machine.Org)
	if len(analysis.Diagnostics) > 0 {
		first := analysis.Diagnostics[0]
		if hiddenInsertConstructorDiagnostic(first, hiddenFields, preparedAnonymous) {
			return fmt.Errorf("%s: %s", first.Code, anonymousDiagnosticMessage(first))
		}
		return apextest.ExplainDependencyError(analysisIndex, preparedAnonymous.Body, anonymousBodyDiagnosticError(first, preparedAnonymous.Body))
	}
	if hasProjectRuntime {
		if err := apextest.CheckAnonymousProjectCompilation(machine, projectIndex, projectArtifacts, preparedAnonymous.Body, execProjectCallRejected); err != nil {
			return err
		}
		machine.SetSourceUnitValidator(execProjectCallValidator(projectIndex, projectArtifacts))
		var err error
		if dbPath == "" {
			// The exec VM already owns its project org; preparing a test-org
			// runtime here would materialize an unused second org.
			err = apextest.RegisterUncachedProjectRuntimeForRequest(machine, projectIndex)
		} else {
			err = apextest.RegisterProjectRuntimeForRequest(machine, projectIndex)
		}
		if err != nil {
			return err
		}
	}
	if err := preparedAnonymous.RegisterRuntime(machine); err != nil {
		return err
	}
	// Checker and runtime read the one version the project names.
	if requestedAPIVersion != preparedAnonymous.APIVersion {
		machine.AnonymousSavedAPIVersion = requestedAPIVersion
	}
	approved := sema.ApprovedAnonymousPrefixStatements(analysisIndex, preparedAnonymous.Body, preparedAnonymous.APIVersion)
	program, err := vm.CompileAnonymousWithOptions(preparedAnonymous.Body, vm.CompileOptions{APIVersion: preparedAnonymous.APIVersion, ApprovedPrefixStatements: approved})
	if err != nil {
		return err
	}
	if dbPath != "" && store == nil {
		if err := openDatabase(); err != nil {
			return err
		}
	}
	var committedOrg *storage.OrgState
	commitOrg := func(org *storage.OrgState, keepBaseline bool) error {
		if org == nil {
			return nil
		}
		// Criteria sharing grants become visible when the transaction commits.
		if err := dml.ReconcileCriteriaSharing(org); err != nil {
			return err
		}
		if store != nil {
			next := storage.SnapshotRuntimeOrg(org)
			for name, recordTypes := range unprojectedRecordTypes {
				state := next.Objects[name]
				state.Definition.RecordTypes = recordTypes
				next.Objects[name] = state
			}
			for name, rules := range openedProject.unprojectedProcessRules {
				state := next.Objects[name]
				state.Definition.FlowRules = rules
				next.Objects[name] = state
			}
			if committedOrg == nil {
				if err := store.SaveIfChanged(next); err != nil {
					return err
				}
			} else if err := store.SaveDelta(*committedOrg, next); err != nil {
				return err
			}
			if keepBaseline {
				// Callback job projections can update record fields in place.
				// Keep a detached baseline for the next SQLite commit.
				snapshot := next.CloneRuntimeFrozenDefinition()
				committedOrg = &snapshot
			}
		}
		return nil
	}
	var subscriberErr error
	var initial storage.OrgState
	if store != nil && !dryRun && machine.HasEventSubscribers() {
		initial = storage.SnapshotRuntimeOrg(machine.Org)
		machine.SetSubscriberSave(func(writes *storage.IsolationJournal) (bool, error) {
			base := &initial
			if committedOrg != nil {
				base = committedOrg
			}
			next := base.CloneCopyOnWrite()
			if !writes.ApplyIndependent(&next) {
				return false, nil
			}
			err := commitOrg(&next, true)
			if err != nil {
				subscriberErr = errors.Join(subscriberErr, err)
			}
			return true, err
		})
	}
	saveCallback := func() error {
		err := commitOrg(machine.Org, true)
		if err != nil && committedOrg != nil {
			machine.Org.Replace(committedOrg.CloneRuntimeFrozenDefinition())
		}
		return err
	}
	var result vm.Result
	// writeLateJobLogs writes the logs of jobs that ran after the caller's log
	// was written, none before that.
	writeLateJobLogs := func() error { return nil }
	rejectPublisher := func(cause error) error {
		if !machine.RestoreSubscriberJobs() {
			return cause
		}
		// A Flow publication may have no preceding record save.
		base := &initial
		if committedOrg != nil {
			base = committedOrg
		}
		machine.Org.Replace(base.CloneRuntimeFrozenDefinition())
		drainErr := machine.DrainAndPersistAsyncResult(&result, saveCallback)
		return errors.Join(cause, drainErr, writeLateJobLogs())
	}
	var execErr error
	result, execErr = machine.Execute(program)
	callerErr := execErr
	drainAsync := execErr == nil && !dryRun && machine.HasPendingCommittedAsyncWork()
	if drainAsync {
		if err := saveCallback(); err != nil {
			return rejectPublisher(err)
		}
		saveRejected := false
		execErr = machine.DrainCommittedAsync(&result, func() error {
			err := saveCallback()
			saveRejected = saveRejected || err != nil
			return err
		})
		if saveRejected {
			return rejectPublisher(execErr)
		}
	}
	execErr = apextest.ExplainDependencyError(analysisIndex, preparedAnonymous.Body, execErr)
	callerErr = apextest.ExplainDependencyError(analysisIndex, preparedAnonymous.Body, callerErr)
	// Deferred futures run after the caller and persist with it in one SQLite
	// transaction, so a failed write cannot strand a queued future. They run
	// before the debug log is written, which holds their lines too.
	var deferredErr error
	if execErr == nil && !dryRun {
		_, deferredErr = machine.DrainDeferredFutures(&result)
	}
	logPathForSummary := debugLogPath
	if debugLogMode == "raw" && logPathForSummary == "" {
		logPathForSummary = "-"
	}
	if !jsonOut && !debug && debugLogMode != "raw" && logPathForSummary == "" {
		logPathForSummary = defaultExecLogPath(projectRoot)
	}
	var jobLogPaths []string
	jobLogs := 0
	logWriter := w
	if jsonOut {
		logWriter = stderr
	}
	if logPathForSummary != "" {
		// A job's failure is in the job's log, not in the caller's.
		logErr := execErr
		if _, jobs := result.SplitJobLogs(); slices.ContainsFunc(jobs, func(job vm.JobLog) bool { return job.Err != nil }) {
			logErr = callerErr
		}
		if jobLogPaths, jobLogs, err = writeExecDebugLogs(logPathForSummary, result, logErr, logWriter, tracePath); err != nil {
			return rejectPublisher(err)
		}
		writeLateJobLogs = func() error {
			_, jobs := result.SplitJobLogs()
			paths, err := writeExecJobLogs(logPathForSummary, jobs, jobLogs, logWriter, tracePath)
			jobLogPaths, jobLogs = append(jobLogPaths, paths...), len(jobs)
			return err
		}
	}
	if execErr != nil {
		if fault, ok := execErr.(*vm.RuntimeError); ok {
			if qualified := fault.CapturedSOAPException(preparedAnonymous.APIVersion); qualified != nil {
				return rejectPublisher(qualified)
			}
		}
		return rejectPublisher(execErr)
	}
	if !dryRun {
		if deferredErr != nil {
			return rejectPublisher(deferredErr)
		}
		// The future and the caller share a save. A subscriber's jobs have
		// their own checkpoint, even if the future's save fails.
		if machine.RestoreSubscriberJobs() {
			if err := saveCallback(); err != nil {
				if committedOrg == nil {
					machine.Org.Replace(initial.CloneRuntimeFrozenDefinition())
				}
				drainErr := machine.DrainAndPersistAsyncResult(&result, saveCallback)
				return errors.Join(err, drainErr, writeLateJobLogs())
			}
			drainErr := machine.DrainAndPersistAsyncResult(&result, saveCallback)
			drainErr = errors.Join(drainErr, writeLateJobLogs())
			if drainErr != nil {
				return rejectPublisher(drainErr)
			}
		} else if err := commitOrg(machine.Org, false); err != nil {
			return err
		}
	}
	if subscriberErr != nil {
		return subscriberErr
	}
	if tracePath != "" {
		if err := writeTraceFile(tracePath, result.Trace); err != nil {
			return err
		}
	}
	if debug {
		return serveDAPSnapshot(dap.NewSnapshot(result.Trace, result.Vars), w)
	}

	summary := execSummary(result, logPathForSummary)
	if len(jobLogPaths) > 0 {
		summary["jobLogs"] = jobLogPaths
	}
	suggestions := []string{"glade debug profile --log " + defaultLogSuggestion(logPathForSummary), "glade db inspect"}
	if !dryRun && store != nil && machine.Org.LocalJobCount() > 0 {
		n := machine.Org.LocalJobCount()
		command := fmt.Sprintf("glade server --db %q", dbPath)
		if runtimeProjectRoot != "" {
			command += fmt.Sprintf(" --project %q", runtimeProjectRoot)
		}
		summary["waitingJobs"] = n
		suggestions = append(suggestions, command)
		if !jsonOut {
			noun := "jobs"
			if n == 1 {
				noun = "job"
			}
			dest := w
			if debugLogMode == "raw" && logPathForSummary == "-" {
				dest = stderr
			}
			defer fmt.Fprintf(dest, "%d %s waiting. Run %s to process them when due.\n", n, noun, command)
		}
	}
	if jsonOut {
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:     "exec",
			Status:      "passed",
			ExitCode:    0,
			Summary:     summary,
			Artifacts:   execArtifacts(logPathForSummary, tracePath, jobLogPaths...),
			Suggestions: suggestions,
			Data:        result,
		})
	}

	if debugLogMode == "raw" && logPathForSummary == "-" {
		return nil
	}
	return writeExecSummary(w, result, logPathForSummary, jobLogPaths...)
}

func defaultExecLogPath(root string) string {
	base := strings.TrimSpace(root)
	if base == "" {
		base = "."
	}
	return filepath.Join(base, ".glade", "logs", "exec-"+time.Now().UTC().Format("20060102T150405Z")+".apexlog")
}

func currentDirIsGladeProjectRoot() bool {
	for _, marker := range []string{"sfdx-project.json", "glade.yml"} {
		info, err := os.Stat(marker)
		if err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func defaultLogSuggestion(path string) string {
	if strings.TrimSpace(path) == "" {
		return "<log>"
	}
	return path
}

func execSummary(result vm.Result, logPath string) map[string]any {
	return map[string]any{
		"debugEvents": len(result.Debug),
		"soqlQueries": result.Limits.Queries,
		"dml":         result.Limits.DMLStatements,
		"cpuTimeMs":   result.Limits.CPUTimeMS,
		"log":         logPath,
	}
}

// writeExecDebugLogs writes the log of the anonymous transaction to path and,
// as Salesforce keeps one for each job, the log of job N beside it in a file
// with .job-N before the extension. A stream takes them all in turn.
func writeExecDebugLogs(path string, result vm.Result, execErr error, stdout io.Writer, tracePath string) ([]string, int, error) {
	caller, jobs := result.SplitJobLogs()
	if err := writeDebugLog(path, apexlog.Format(&caller, execErr, apexlog.Options{}), stdout); err != nil {
		return nil, 0, err
	}
	paths, err := writeExecJobLogs(path, jobs, 0, stdout, tracePath)
	return paths, len(jobs), err
}

// writeExecJobLogs writes the logs of the jobs after the first written ones.
// It overwrites no file: a name that is taken, by a file or by the trace that
// is still to be written, gets a further number.
func writeExecJobLogs(path string, jobs []vm.JobLog, written int, stdout io.Writer, tracePath string) ([]string, error) {
	stream := path == "-"
	if info, err := os.Stat(path); !stream && err == nil {
		stream = !info.Mode().IsRegular()
	}
	var paths []string
	for i, job := range jobs {
		if i < written {
			continue
		}
		options := apexlog.JobOptions(job)
		if job.UserID != "" {
			options.UserID = storage.IDIdentityKey(storage.ID(job.UserID)).String()
		}
		log := apexlog.Format(&job.Result, job.Err, options)
		if stream {
			if err := writeDebugLog(path, log, stdout); err != nil {
				return paths, err
			}
			continue
		}
		jobPath, err := createJobLog(path, i+1, log, tracePath)
		if err != nil {
			return paths, err
		}
		paths = append(paths, jobPath)
	}
	return paths, nil
}

// createJobLog creates the file of job number beside the caller's log.
func createJobLog(path string, number int, log, tracePath string) (string, error) {
	extension := filepath.Ext(path)
	stem := fmt.Sprintf("%s.job-%d", strings.TrimSuffix(path, extension), number)
	for again := 1; ; again++ {
		name := stem + extension
		if again > 1 {
			name = fmt.Sprintf("%s-%d%s", stem, again, extension)
		}
		file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) && again < 10000 {
			continue
		}
		if err != nil {
			return "", err
		}
		// The trace is written later. Its path can lead to the file just
		// made, through a link or a name that differs by case only.
		if tracePath != "" {
			made, madeErr := file.Stat()
			planned, plannedErr := os.Stat(tracePath)
			if madeErr == nil && plannedErr == nil && os.SameFile(made, planned) {
				if err := errors.Join(file.Close(), os.Remove(name)); err != nil {
					return "", err
				}
				continue
			}
		}
		_, err = io.WriteString(file, log)
		return name, errors.Join(err, file.Close())
	}
}

func execArtifacts(logPath, tracePath string, jobLogPaths ...string) []any {
	artifacts := []any{}
	if strings.TrimSpace(logPath) != "" && logPath != "-" {
		artifacts = append(artifacts, map[string]string{"kind": "debugLog", "path": logPath})
	}
	for _, path := range jobLogPaths {
		artifacts = append(artifacts, map[string]string{"kind": "debugLog", "path": path})
	}
	if strings.TrimSpace(tracePath) != "" {
		artifacts = append(artifacts, map[string]string{"kind": "trace", "path": tracePath})
	}
	return artifacts
}

func writeExecSummary(w io.Writer, result vm.Result, logPath string, jobLogPaths ...string) error {
	fmt.Fprintln(w, "Glade exec")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "✓ Anonymous Apex executed")
	if len(result.Debug) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Debug:")
		budget := cliui.OutputBudget{}
		visible := budget.VisibleCount(len(result.Debug))
		for _, line := range result.Debug[:visible] {
			fmt.Fprintln(w, "  USER_DEBUG "+line)
		}
		if omitted := budget.OmittedCount(len(result.Debug)); omitted > 0 {
			fmt.Fprintf(w, "  ... %d more debug lines omitted. See the debug log path below for complete output.\n", omitted)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Limits:")
	fmt.Fprintf(w, "  SOQL queries    %d / 100\n", result.Limits.Queries)
	fmt.Fprintf(w, "  DML statements  %d / 150\n", result.Limits.DMLStatements)
	fmt.Fprintf(w, "  CPU time        %dms / 10000ms\n", result.Limits.CPUTimeMS)
	if strings.TrimSpace(logPath) != "" && logPath != "-" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Log:")
		fmt.Fprintln(w, "  "+filepath.ToSlash(logPath))
		for _, path := range jobLogPaths {
			fmt.Fprintln(w, "  "+filepath.ToSlash(path))
		}
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Next:")
		fmt.Fprintf(w, "  glade debug profile --log %s\n", filepath.ToSlash(logPath))
		fmt.Fprintln(w, "  glade db inspect")
	}
	return nil
}

func serveDAPSnapshot(snapshot dap.Snapshot, w io.Writer) error {
	if file, ok := commandStdoutFile(w); ok && file.Fd() == os.Stdout.Fd() {
		return dap.Serve(os.Stdin, w, dap.NewHandler(snapshot))
	}
	return dap.Write(w, dap.NewHandler(snapshot).Handle(dap.Request{Seq: 1, Type: dap.MessageTypeRequest, Command: dap.CommandInitialize})[0])
}

func parseLimitMode(raw string) (vm.LimitMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "permissive":
		return vm.LimitModePermissive, nil
	case "strict":
		return vm.LimitModeStrict, nil
	default:
		return "", usageErrorf("unsupported limit mode %q", raw)
	}
}

type limitCapFlag struct {
	name  string
	apply func(*vm.LimitCaps, int)
}

var limitCapFlags = []limitCapFlag{
	{name: "limit-queries", apply: func(caps *vm.LimitCaps, value int) { caps.Queries = value }},
	{name: "limit-query-rows", apply: func(caps *vm.LimitCaps, value int) { caps.QueryRows = value }},
	{name: "limit-dml-statements", apply: func(caps *vm.LimitCaps, value int) { caps.DMLStatements = value }},
	{name: "limit-dml-rows", apply: func(caps *vm.LimitCaps, value int) { caps.DMLRows = value }},
	{name: "limit-heap-size", apply: func(caps *vm.LimitCaps, value int) { caps.HeapSize = value }},
	{name: "limit-cpu-ms", apply: func(caps *vm.LimitCaps, value int) { caps.CPUTimeMS = value }},
	{name: "limit-callouts", apply: func(caps *vm.LimitCaps, value int) { caps.Callouts = value }},
	{name: "limit-email-invocations", apply: func(caps *vm.LimitCaps, value int) { caps.EmailInvokes = value }},
	{name: "limit-async-jobs", apply: func(caps *vm.LimitCaps, value int) { caps.AsyncJobs = value }},
	{name: "limit-future-calls", apply: func(caps *vm.LimitCaps, value int) { caps.FutureCalls = value }},
	{name: "limit-queueable-jobs", apply: func(caps *vm.LimitCaps, value int) { caps.QueueableJobs = value }},
	{name: "limit-batch-jobs", apply: func(caps *vm.LimitCaps, value int) { caps.BatchJobs = value }},
	{name: "limit-scheduled-jobs", apply: func(caps *vm.LimitCaps, value int) { caps.ScheduledJobs = value }},
	{name: "limit-sosl-queries", apply: func(caps *vm.LimitCaps, value int) { caps.SOSLQueries = value }},
	{name: "limit-query-locator-rows", apply: func(caps *vm.LimitCaps, value int) { caps.QueryLocatorRows = value }},
	{name: "limit-run-as", apply: func(caps *vm.LimitCaps, value int) { caps.RunAs = value }},
	{name: "limit-savepoints", apply: func(caps *vm.LimitCaps, value int) { caps.Savepoints = value }},
	{name: "limit-savepoint-rollbacks", apply: func(caps *vm.LimitCaps, value int) { caps.SavepointRollbacks = value }},
	{name: "limit-publish-immediate-dml", apply: func(caps *vm.LimitCaps, value int) { caps.PublishImmediateDML = value }},
}

func isLimitCapFlag(name string) bool {
	for _, flag := range limitCapFlags {
		if flag.name == name {
			return true
		}
	}
	return false
}

func parseLimitCapsFromFlags(profile string, flagValue func(string) string) (vm.LimitCaps, bool, error) {
	profile = strings.TrimSpace(profile)
	capsSet := profile != ""
	caps, ok := vm.LimitCapsForProfile(profile)
	if !ok {
		return vm.LimitCaps{}, false, usageErrorf("unsupported limit profile %q", profile)
	}
	for _, flag := range limitCapFlags {
		raw := strings.TrimSpace(flagValue(flag.name))
		if raw == "" {
			continue
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return vm.LimitCaps{}, false, usageErrorf("--%s must be a non-negative integer", flag.name)
		}
		flag.apply(&caps, value)
		capsSet = true
	}
	return caps, capsSet, nil
}

func runLSP(ctx context.Context, args []string, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root := "."
	parsed, err := flagparse.New("glade lsp").
		String("project", "p").
		Bool("diagnostics-once", "").
		Bool("json", "j").
		Parse(args)
	if err != nil {
		return err
	}
	if parsed.Bool("json") {
		return jsonOutputConflict("lsp")
	}
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	if !parsed.Bool("diagnostics-once") {
		return serveLSPStdio(ctx, root, w)
	}
	index, err := loadIndex(root)
	if err != nil {
		return err
	}
	handler := lsp.NewHandler(index)
	defer handler.Close()
	for _, notification := range handler.PublishDiagnostics(sema.Analyze(index).Diagnostics) {
		if err := lsp.WriteMessage(w, notification); err != nil {
			return err
		}
	}
	return nil
}

func serveLSP(r io.Reader, w io.Writer, handler *lsp.Handler) error {
	if err := lsp.Serve(r, w, handler); err != nil {
		return err
	}
	// Acknowledged shutdown determines the exit status even if indexing failed.
	if handler.Shutdown() {
		return nil
	}
	return handler.LoadError()
}

func runProfile(ctx context.Context, args []string, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) == 0 || args[0] != "analyze" {
		return flagparse.UsageError("usage: glade profile analyze <trace.json> [--json] [--format text|markdown|pprof]")
	}
	tracePath := ""
	parsed, err := flagparse.New("glade profile analyze").
		Bool("json", "j").
		String("format", "").
		AllowPositionals(true).
		Parse(args[1:])
	if err != nil {
		return err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	if len(parsed.Positionals) > 1 {
		return usageErrorf("unexpected argument %q", parsed.Positionals[1])
	}
	if len(parsed.Positionals) == 1 {
		tracePath = parsed.Positionals[0]
	}
	if tracePath == "" {
		return flagparse.UsageError("usage: glade profile analyze <trace.json> [--json] [--format text|markdown|pprof]")
	}
	file, err := os.Open(tracePath)
	if err != nil {
		return err
	}
	defer file.Close()
	doc, err := profile.ReadTrace(file)
	if err != nil {
		return err
	}
	report := profile.Analyze(doc)
	if parsed.Bool("json") {
		return writeCLIJSONEnvelope(w, cliJSONEnvelope{
			Command:  "profile analyze",
			Status:   "passed",
			ExitCode: 0,
			Summary:  map[string]any{"events": report.Events, "limits": report.Limits},
			Data:     report,
			Suggestions: []string{
				"glade debug profile --log <apex.log>",
			},
		})
	}
	switch strings.ToLower(strings.TrimSpace(parsed.String("format"))) {
	case "", "text":
		return profile.WriteText(w, report, tracePath)
	case "markdown":
		return profile.WriteMarkdown(w, report)
	case "pprof":
		return profile.WritePprof(w, report)
	default:
		return usageErrorf("--format must be text, markdown, or pprof")
	}
}

func storageBaseline() storage.OrgState {
	org := storage.NewOrgState()
	org.APIVersion = "61.0"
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

func parseProjectFlags(args []string) (root string, jsonOut bool, err error) {
	root = "."
	parsed, err := flagparse.New("glade project").
		String("project", "p").
		Bool("json", "j").
		Parse(args)
	if err != nil {
		return "", false, err
	}
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	return root, parsed.Bool("json"), nil
}

func parseProjectProgressFlags(args []string) (root string, jsonOut bool, progressMode cliui.ProgressMode, err error) {
	root = "."
	parsed, err := flagparse.New("glade project progress").
		String("project", "p").
		Bool("json", "j").
		Bool("progress", "").
		Bool("progress-json", "").
		Bool("no-progress", "").
		Bool("quiet", "q").
		Parse(args)
	if err != nil {
		return "", false, cliui.ProgressOff, err
	}
	if parsed.String("project") != "" {
		root = parsed.String("project")
	}
	progressMode = progressModeForFlags(parsed.Bool("json"), parsed.Bool("progress"), parsed.Bool("progress-json"), parsed.Bool("no-progress") || parsed.Bool("quiet"))
	return root, parsed.Bool("json"), progressMode, nil
}

func expandApexPaths(paths []string) ([]string, error) {
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, path)
			continue
		}
		err = filepath.WalkDir(path, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".cls", ".trigger":
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}
