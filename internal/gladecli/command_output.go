package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/pluginhost"
)

type unknownCommandError string

func (e unknownCommandError) Error() string { return string(e) }

func usageErrorf(format string, args ...any) error {
	return flagparse.UsageError(fmt.Sprintf(format, args...))
}

// Run executes the glade CLI and returns a process exit code.
//
// A command's own flag parser selects JSON output: it calls
// requestJSONOutput where it reads the flag, so a token it reads as a flag
// value or an operand stays a value. A JSON option written before the
// command name is Run's own: it selects JSON for the whole line, and is also
// handed to the command so its parser applies its JSON checks. A line that no
// parser finished reading is read by commandLineSelectsJSON.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) (code int) {
	args = applySiblingDependenciesFlag(args)
	command := cliCommandName(args)
	var dispatchErr error
	if _, builtin := cliui.FindCommandHelp(command); !builtin && !isJSONOption(command) {
		// Installed command roots own their arguments and output streams.
		code, found, err := runInstalledPluginCommand(ctx, args, stdout, stderr, pluginhost.NewStore(pluginhost.DefaultRoot()))
		if found {
			if err != nil {
				return reportCommandError(stderr, command, err)
			}
			return code
		}
		dispatchErr = err
	}

	// Stdout passes through until a parser accepts the JSON option. From then
	// on it is staged and committed once the exit status is known: a command
	// may finish encoding a result before an artifact write or cleanup fails.
	output := commandJSONBuffer{destination: stdout}
	defer func() {
		output.testProgress.finish(code)
	}()
	defer func() {
		if output.followUp != nil {
			output.followUp()
		}
	}()
	route, leadingJSON := args, false
	for len(route) > 0 && isJSONOption(route[0]) {
		leadingJSON = true
		// The option before the command name is Run's own: it selects JSON
		// even when the command fails before its parser runs.
		output.staged = true
		if strings.Contains(route[0], "=") {
			dispatchErr = flagparse.UsageError("--json does not take a value")
		}
		route = route[1:]
	}
	command = cliCommandName(route)
	if leadingJSON {
		route = withCommandJSONFlag(route)
	}
	var commandErr error
	fail := func(err error) int {
		commandErr = err
		return reportCommandError(stderr, command, err)
	}
	if dispatchErr != nil {
		code = fail(dispatchErr)
	} else {
		code = runCommand(ctx, route, &output, stderr, fail)
	}

	if !output.staged {
		// A canceled line reports the mode its parser selected: a command
		// stopped before parsing has read nothing.
		rejected := dispatchErr != nil || (commandErr != nil && cliExitCode(commandErr) == 2)
		if !rejected || !commandLineSelectsJSON(route) {
			return code
		}
	}
	if errors.As(commandErr, new(stdoutArtifactError)) && stdoutOverwritesData(stdout) {
		return code
	}
	if err := writeCommandJSON(stdout, command, code, commandErr, output.staging.Bytes()); err != nil {
		return reportCommandError(stderr, command, err)
	}
	return code
}

// withCommandJSONFlag hands a JSON option written before the command name to
// the command, placed after the command and subcommand words where its
// parser reads it like any flag written there. An org subcommand takes an
// alias that may spell a flag, so org places the option itself.
func withCommandJSONFlag(route []string) []string {
	if len(route) == 0 {
		return []string{"help", "--json"}
	}
	at := 1
	for route[0] != "org" && at < len(route) && !strings.HasPrefix(route[at], "-") {
		at++
	}
	return slices.Concat(route[:at], []string{"--json"}, route[at:])
}

// commandLineSelectsJSON reports the output mode of a command line that no
// parser finished reading: a help request, or a line rejected before or while
// its parser read it. As for sf, a JSON option before "--" selects JSON, and
// a value flag refuses a token that starts with a dash, so a JSON option
// after it is still a flag. A token the command reads as a value whatever it
// spells selects nothing; commandLiteralArgs names those tokens.
func commandLineSelectsJSON(route []string) bool {
	found, withValue := commandLineJSONOption(route)
	return found || withValue
}

// commandLineJSONOption reports whether a command line holds a JSON option
// where its command reads a flag, and whether such an option has a value.
func commandLineJSONOption(route []string) (found, withValue bool) {
	literalFlags, operand := commandLiteralArgs(route)
	for i := 0; i < len(route); i++ {
		switch {
		case i == operand:
		case slices.Contains(literalFlags, route[i]):
			i++
		case route[i] == "--":
			return found, withValue
		case isJSONOption(route[i]):
			if strings.Contains(route[i], "=") {
				withValue = true
			} else {
				found = true
			}
		}
	}
	return found, withValue
}

// commandLiteralArgs names the arguments that a command's parser reads as
// values whatever they spell: the flags that take the next token as their
// value, such as a path named --json, and the index of an operand read by
// position, the org alias. They are declared here rather than where each
// parser runs, so a line the parser never reads, such as a help request or a
// line stopped before parsing, is read by the same rules.
func commandLiteralArgs(route []string) (flags []string, operand int) {
	operand = -1
	if len(route) < 2 {
		return nil, operand
	}
	// debug and org read a JSON option written before the subcommand with
	// the subcommand's flags.
	sub := 1
	for sub < len(route)-1 && (route[sub] == "--json" || route[sub] == "-j") {
		sub++
	}
	switch route[0] {
	case "dap":
		flags = []string{"--project", "--db"}
	case "editor":
		if route[1] == "install" {
			flags = []string{"--vsix"}
		}
	case "plugins":
		if route[1] == "link" {
			flags = []string{"--exec"}
		}
	case "toolchain":
		if route[1] == "install" {
			flags = []string{"--from"}
		}
	case "dev":
		if route[1] == "vf" {
			flags = []string{"--port", "--addr", "--project", "--ready-file"}
		}
	case "debug":
		flags = debugLiteralValueFlags(route[sub])
	case "org":
		switch route[sub] {
		case "create", "status", "start", "auth", "token":
			if sub+1 < len(route) {
				operand = sub + 1
			}
		}
	}
	return flags, operand
}

// parseCommandHelpFlags reads the output mode of a help request written
// among a command's arguments, by the command's own value rules.
func parseCommandHelpFlags(args []string, w io.Writer) error {
	found, withValue := commandLineJSONOption(args)
	if withValue {
		return flagparse.UsageError("--json does not take a value")
	}
	requestJSONOutput(w, found)
	return nil
}

// parseHelpFlags reads the flags of a help request. Help takes every token
// before "--" as a flag or a topic word, and its only flag selects JSON.
func parseHelpFlags(args []string, w io.Writer) ([]string, error) {
	out := make([]string, 0, len(args))
	for i, arg := range args {
		if arg == "--" {
			return append(out, args[i:]...), nil
		}
		switch {
		case arg == "--json" || arg == "-j":
			requestJSONOutput(w, true)
		case isJSONOption(arg):
			return nil, flagparse.UsageError("--json does not take a value")
		default:
			out = append(out, arg)
		}
	}
	return out, nil
}

// groupHelpRequested reports a line of a command group that names no
// subcommand, for which the group prints its help. The JSON option is the
// only flag read there, and it selects JSON help.
func groupHelpRequested(args []string, w io.Writer) (bool, error) {
	if len(args) == 0 || isHelpArg(args[0]) {
		return true, nil
	}
	if !slices.ContainsFunc(args, func(arg string) bool { return !isJSONOption(arg) }) {
		_, err := parseHelpFlags(args, w)
		return err == nil, err
	}
	return false, nil
}

// commandStdoutFile returns the file behind a command's stdout while output
// passes straight through to it.
func commandStdoutFile(w io.Writer) (*os.File, bool) {
	if output, ok := w.(*commandJSONBuffer); ok && !output.staged {
		w = output.destination
	}
	file, ok := w.(*os.File)
	return file, ok
}

// requestJSONOutput records that a command's flag parser accepted the JSON
// option. It returns requested so parsers can call it where they read the flag.
func requestJSONOutput(w io.Writer, requested bool) bool {
	if output, ok := w.(*commandJSONBuffer); ok && requested {
		output.staged = true
	}
	return requested
}

// unsupportedCommandError refuses a command Glade does not provide. The
// refused command reads no values, so a JSON option among its arguments
// before "--" still selects the JSON error envelope.
func unsupportedCommandError(w io.Writer, args []string, err error) error {
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--json" || arg == "-j" {
			requestJSONOutput(w, true)
		}
	}
	return err
}

// parseJSONOnlyFlags parses the operands of a command whose only option
// selects JSON output.
func parseJSONOnlyFlags(command string, args []string, w io.Writer) ([]string, error) {
	parsed, err := flagparse.New(command).
		Bool("json", "j").
		AllowPositionals(true).
		Parse(args)
	if err != nil {
		return nil, err
	}
	requestJSONOutput(w, parsed.Bool("json"))
	return parsed.Positionals, nil
}

// stagedJSONOutput returns the staging buffer when w is the stdout of a
// command that produces JSON output.
func stagedJSONOutput(w io.Writer) (*commandJSONBuffer, bool) {
	output, ok := w.(*commandJSONBuffer)
	if !ok || !output.staged {
		return nil, false
	}
	return output, true
}

// jsonOutputConflict rejects the JSON option for a route that streams or
// serves on stdout.
func jsonOutputConflict(route string) error {
	return flagparse.UsageError(route + " cannot be combined with --json")
}

func isJSONOption(arg string) bool {
	name, _, _ := strings.Cut(arg, "=")
	return name == "--json" || name == "-j"
}

func cliCommandName(args []string) string {
	if len(args) == 0 {
		return "help"
	}
	switch args[0] {
	case "-h", "--help":
		return "help"
	case "--version":
		return "version"
	default:
		return args[0]
	}
}

func reportCommandError(stderr io.Writer, command string, err error) int {
	var unknown unknownCommandError
	switch {
	case errors.As(err, &unknown):
		report := diagnostic.Report{Diagnostics: []diagnostic.Diagnostic{{
			Severity: diagnostic.Error,
			Code:     "GLADECLI001",
			Message:  err.Error(),
		}}}
		_ = report.WriteText(stderr)
		fmt.Fprintln(stderr)
		_ = cliui.WriteHelp(stderr)
	default:
		switch command {
		case "version", "update", "completion", "doctor", "toolchain":
			_ = cliui.WriteCLIError(stderr, err)
		default:
			writeCommandError(stderr, command, err)
		}
	}
	return cliExitCode(err)
}

type commandJSONBuffer struct {
	staging      bytes.Buffer
	destination  io.Writer
	staged       bool
	testProgress *cliTestProgressReporter
	// followUp is what a command has left to say on stderr once its staged
	// result is written.
	followUp func()
}

// Unwrap returns the real stdout while output passes straight through to it,
// so terminal detection sees the same writer with or without the wrapper.
func (b *commandJSONBuffer) Unwrap() io.Writer {
	if b.staged {
		return nil
	}
	return b.destination
}

func (b *commandJSONBuffer) Write(p []byte) (int, error) {
	if !b.staged {
		return b.destination.Write(p)
	}
	return b.staging.Write(p)
}

// Detect paths that would bypass staging and write directly to stdout.
func isCommandJSONDestination(w io.Writer, path string) bool {
	buffer, ok := stagedJSONOutput(w)
	if !ok || path == "" {
		return false
	}
	file, ok := buffer.destination.(*os.File)
	if !ok {
		return false
	}
	stdout, err := file.Stat()
	if err != nil {
		return false
	}
	artifact, err := os.Stat(path)
	return err == nil && os.SameFile(stdout, artifact)
}

func rejectCommandJSONArtifactDestinations(w io.Writer, destinations ...cliArtifactDestination) error {
	for _, destination := range destinations {
		if isCommandJSONDestination(w, destination.Path) {
			return stdoutArtifactError{usageErrorf("%s cannot write to stdout with --json", destination.Name)}
		}
	}
	return nil
}

// stdoutArtifactError refuses a command whose stdout is one of its own
// artifact files.
type stdoutArtifactError struct{ error }

func (e stdoutArtifactError) Unwrap() error { return e.error }

// stdoutOverwritesData reports whether a write to stdout would replace bytes
// already in the file it is open on, as for a database opened read-write.
// The refusal then stays on stderr so the existing file is kept intact.
func stdoutOverwritesData(stdout io.Writer) bool {
	file, ok := stdout.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	offset, err := file.Seek(0, io.SeekCurrent)
	return err == nil && offset < info.Size()
}

func writeCommandJSON(w io.Writer, command string, code int, commandErr error, output []byte) error {
	env := cliJSONEnvelope{Command: command, Status: statusForOK(code == 0), ExitCode: code}
	if json.Valid(output) {
		var result struct {
			SchemaVersion string `json:"schemaVersion"`
			Command       string `json:"command"`
			ExitCode      *int   `json:"exitCode"`
			OK            *bool  `json:"ok"`
		}
		_ = json.Unmarshal(output, &result)
		versioned := result.SchemaVersion == cliJSONSchemaVersion && result.Command != "" && result.ExitCode != nil
		if (versioned && *result.ExitCode == code) ||
			(!versioned && (commandErr == nil || (result.OK != nil && !*result.OK))) {
			return writeBoundedChunks(w, output)
		}
		// Retain the result if a later failure changed the command exit code.
		env.Data = json.RawMessage(output)
	} else if code == 0 && len(output) != 0 {
		env.Data = map[string]string{"output": string(output)}
	}
	if code != 0 {
		message := "command failed"
		if commandErr != nil {
			message = commandErrorMessage(command, commandErr)
		}
		env.Diagnostics = diagnosticsJSON("", []diagnostic.Diagnostic{{
			Severity: diagnostic.Error,
			Message:  message,
		}})
	}
	return writeCLIJSONEnvelope(w, env)
}

// writeBoundedChunks commits staged output in bounded writes so a large
// result does not reach a pipe as one allocation-sized write.
func writeBoundedChunks(w io.Writer, data []byte) error {
	const maxWrite = 8 << 10
	for len(data) > 0 {
		n := min(len(data), maxWrite)
		if _, err := w.Write(data[:n]); err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}
