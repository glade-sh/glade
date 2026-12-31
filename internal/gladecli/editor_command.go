package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/redact"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/gladehome"
)

type editorCommandDeps struct {
	lookPath     func(string) (string, error)
	run          func(context.Context, string, ...string) ([]byte, error)
	getenv       func(string) string
	userShareDir func() string
	executable   func() (string, error)
	getwd        func() (string, error)
}

func runEditorCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

func runEditor(ctx context.Context, args []string, w io.Writer) error {
	return runEditorWithCommandDeps(ctx, args, w, editorCommandDeps{
		lookPath:     exec.LookPath,
		run:          runEditorCommand,
		getenv:       os.Getenv,
		userShareDir: gladehome.UserShareDir,
		executable:   os.Executable,
		getwd:        os.Getwd,
	})
}

func runEditorWithCommandDeps(ctx context.Context, args []string, w io.Writer, deps editorCommandDeps) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) < 2 {
		return flagparse.UsageError("usage: glade editor <install|doctor> vscode [--vsix <path>] [--editor <code|cursor|windsurf>] [--force] [--json]")
	}
	command := args[0]
	target := args[1]
	if target != "vscode" {
		return usageErrorf("unsupported editor target %q", target)
	}
	switch command {
	case "install":
		return runEditorInstall(ctx, args[2:], w, deps)
	case "doctor":
		return runEditorDoctor(args[2:], w, deps)
	default:
		return usageErrorf("unknown editor command %q", command)
	}
}

func runEditorInstall(ctx context.Context, args []string, w io.Writer, deps editorCommandDeps) error {
	editor := "code"
	vsix := ""
	force := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--editor":
			value, err := takeFlagValue(args, &i, "--editor requires a value")
			if err != nil {
				return err
			}
			editor = value
		case "--vsix":
			value, err := takePathFlagValue(args, &i, "--vsix requires a value")
			if err != nil {
				return err
			}
			vsix = value
		case "--force":
			force = true
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	if vsix == "" {
		resolved, err := resolveBundledVSIX(deps)
		if err != nil {
			return fmt.Errorf("--vsix is required when no bundled VS Code extension is available: %w", err)
		}
		vsix = resolved
	} else {
		resolved, err := existingVSIX(vsix)
		if err != nil {
			return err
		}
		vsix = resolved
	}
	editorPath, err := resolveEditorCommand(editor, deps)
	if err != nil {
		return err
	}
	installArgs := []string{"--install-extension", vsix}
	if force {
		installArgs = append(installArgs, "--force")
	}
	out, err := deps.run(ctx, editorPath, installArgs...)
	if err != nil {
		// The editor's own diagnostic belongs with the error on stderr.
		if detail := strings.TrimSpace(string(out)); detail != "" {
			return fmt.Errorf("%s --install-extension failed: %w: %s", editorPath, err, detail)
		}
		return fmt.Errorf("%s --install-extension failed: %w", editorPath, err)
	}
	fmt.Fprintf(w, "installed vscode extension: %s\n", vsix)
	return nil
}

func runEditorDoctor(args []string, w io.Writer, deps editorCommandDeps) error {
	editor := "code"
	jsonOut := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--editor":
			value, err := takeFlagValue(args, &i, "--editor requires a value")
			if err != nil {
				return err
			}
			editor = value
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	report := editorDoctorReport{Target: "vscode"}
	report.Editor.Command = editorCommandName(editor)
	editorPath, err := resolveEditorCommand(editor, deps)
	if err != nil {
		report.Editor.Error = redact.New().DiagnosticText(err.Error())
	} else {
		report.Editor.Path = editorPath
		report.Editor.OK = true
	}
	report.Glade.Command = "glade"
	if gladePath, err := deps.lookPath("glade"); err != nil {
		report.Glade.Error = redact.New().DiagnosticText(err.Error())
	} else {
		report.Glade.Path = gladePath
		report.Glade.OK = true
	}
	if vsix, err := resolveBundledVSIX(deps); err == nil {
		report.BundledVSIX.Path = vsix
		report.BundledVSIX.Exists = true
	}
	report.OK = report.Editor.OK && report.Glade.OK
	if jsonOut {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	if report.Editor.OK {
		fmt.Fprintf(w, "editor: %s (%s)\n", editorCommandName(editor), report.Editor.Path)
	} else {
		fmt.Fprintf(w, "editor: %s (missing: %s)\n", redact.New().DiagnosticText(editor), report.Editor.Error)
	}
	if report.Glade.OK {
		fmt.Fprintf(w, "glade: %s\n", report.Glade.Path)
	} else {
		fmt.Fprintf(w, "glade: missing (%s)\n", report.Glade.Error)
	}
	return nil
}

type editorDoctorReport struct {
	Target      string              `json:"target"`
	Editor      editorDoctorCommand `json:"editor"`
	Glade       editorDoctorCommand `json:"glade"`
	BundledVSIX editorBundledVSIX   `json:"bundledVsix"`
	OK          bool                `json:"ok"`
}

type editorDoctorCommand struct {
	Command string `json:"command,omitempty"`
	Path    string `json:"path,omitempty"`
	Error   string `json:"error,omitempty"`
	OK      bool   `json:"ok"`
}

type editorBundledVSIX struct {
	Path   string `json:"path,omitempty"`
	Exists bool   `json:"exists"`
}

func resolveEditorCommand(editor string, deps editorCommandDeps) (string, error) {
	name := editorCommandName(editor)
	if name == "" {
		return "", usageErrorf("unsupported editor %q", editor)
	}
	path, err := deps.lookPath(name)
	if err != nil {
		return "", fmt.Errorf("editor command %q not found on PATH: %w", name, err)
	}
	return path, nil
}

func editorCommandName(editor string) string {
	switch editor {
	case "", "code", "vscode":
		return "code"
	case "cursor":
		return "cursor"
	case "windsurf":
		return "windsurf"
	default:
		return ""
	}
}

func resolveBundledVSIX(deps editorCommandDeps) (string, error) {
	if fromEnv := strings.TrimSpace(deps.getenv("GLADE_VSCODE_VSIX")); fromEnv != "" {
		return existingVSIX(fromEnv)
	}
	for _, candidate := range bundledVSIXCandidates(deps) {
		if vsix, err := existingVSIX(candidate); err == nil {
			return vsix, nil
		}
	}
	return "", fmt.Errorf("vscode-glade.vsix not found; from a source checkout run `npm --prefix contrib/vscode-glade install && npm --prefix contrib/vscode-glade run package`, then retry")
}

func bundledVSIXCandidates(deps editorCommandDeps) []string {
	if root := gladehome.HomebrewRoot(); root != "" {
		if override := strings.TrimSpace(deps.getenv("GLADE_ROOT")); override != "" {
			root = override
		}
		return []string{filepath.Join(root, "editor", "vscode-glade.vsix")}
	}
	candidates := []string{}
	if home := strings.TrimSpace(deps.getenv("GLADE_HOME")); home != "" {
		candidates = append(candidates, filepath.Join(home, "editor", "vscode-glade.vsix"))
	}
	if root := gladehome.PackagedRoot(); root != "" {
		candidates = append(candidates, filepath.Join(root, "editor", "vscode-glade.vsix"))
	}
	// A source checkout package should not be hidden by an older global bundle.
	candidates = append(candidates, sourceCheckoutVSIXCandidates(deps)...)
	candidates = append(candidates, filepath.Join(deps.userShareDir(), "editor", "vscode-glade.vsix"))
	exe, err := deps.executable()
	if err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "share", "glade", "editor", "vscode-glade.vsix"),
			filepath.Join(exeDir, "..", "share", "glade", "editor", "vscode-glade.vsix"),
		)
	}
	return candidates
}

func sourceCheckoutVSIXCandidates(deps editorCommandDeps) []string {
	cwd, err := deps.getwd()
	if err != nil {
		return nil
	}
	var candidates []string
	seen := make(map[string]bool)
	for _, root := range editorSourceCheckoutRoots(cwd) {
		if seen[root] {
			continue
		}
		seen[root] = true
		pattern := filepath.Join(root, "contrib", "vscode-glade", "dist", "vscode-glade-*.vsix")
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		sort.Sort(sort.Reverse(sort.StringSlice(matches)))
		candidates = append(candidates, matches...)
	}
	return candidates
}

func editorSourceCheckoutRoots(start string) []string {
	var roots []string
	dir := filepath.Clean(start)
	for {
		if isEditorSourceCheckout(dir) {
			roots = append(roots, dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return roots
}

func isEditorSourceCheckout(root string) bool {
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return false
	}
	if _, err := os.Stat(filepath.Join(root, "contrib", "vscode-glade", "package.json")); err != nil {
		return false
	}
	return true
}

func existingVSIX(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("vsix %q: %w", path, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("vsix %q is a directory", path)
	}
	return path, nil
}
