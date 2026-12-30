package gladecli

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/redact"
)

//go:embed update_installer.sh
var updateInstaller string

//go:embed update_installer.ps1
var updateInstallerWindows string

func runUpdate(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	parsed, err := flagparse.New("glade update").
		Bool("dry-run", "").
		Bool("json", "j").
		Parse(args)
	if err != nil {
		return err
	}
	requestJSONOutput(stdout, parsed.Bool("json"))

	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if isHomebrewUpdateExecutable(executable) {
		_, err := fmt.Fprintln(stdout, "brew upgrade glade-cli")
		return err
	}
	if command := windowsPackageUpdate(runtime.GOOS, executable); command != "" {
		_, err := fmt.Fprintln(stdout, command)
		return err
	}

	installCommand := updateInstallCommandForExecutable(executable)
	fmt.Fprintf(stdout, "glade %s\n", Version)
	fmt.Fprintln(stdout, "update command:")
	fmt.Fprintf(stdout, "  %s\n", installCommand)
	if parsed.Bool("dry-run") {
		return nil
	}

	if os.Getenv("GLADE_UPDATE_ALLOW_SHELL") != "1" {
		fmt.Fprintln(stdout, "Set GLADE_UPDATE_ALLOW_SHELL=1 to run this command from glade update.")
		return nil
	}

	cmd, cleanup, err := updateHelper(ctx, runtime.GOOS, executable)
	if err != nil {
		return err
	}
	defer cleanup()
	r := redact.New()
	return r.DiagnosticError(runCapturedHelperWith(ctx, cmd, stdout, stderr, r.DiagnosticStream(stdout), r.DiagnosticStream(stderr)))
}

func isHomebrewUpdateExecutable(executable string) bool {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil || filepath.Base(resolved) != "glade" {
		return false
	}
	bin := filepath.Dir(resolved)
	if filepath.Base(bin) != "bin" || filepath.Base(filepath.Dir(bin)) != "libexec" {
		return false
	}
	marker := filepath.Join(bin, "install-method")
	info, err := os.Stat(marker)
	if err != nil || !info.Mode().IsRegular() || info.Size() > int64(len("homebrew\n")) {
		return false
	}
	data, err := os.ReadFile(marker)
	return err == nil && strings.TrimSuffix(string(data), "\n") == "homebrew"
}

// updateHelper starts the embedded installer against the directory of the
// running executable. The caller runs the command and then the cleanup.
func updateHelper(ctx context.Context, goos, executable string) (*exec.Cmd, func(), error) {
	if goos != "windows" {
		cmd := exec.CommandContext(ctx, "sh", "-c", updateInstaller)
		cmd.Env = append(os.Environ(), "GLADE_INSTALL_DIR="+filepath.Dir(executable))
		return cmd, func() {}, nil
	}
	// The script is too long for a command line, so PowerShell reads a file.
	script, err := os.CreateTemp("", "glade-update-*.ps1")
	if err != nil {
		return nil, nil, fmt.Errorf("write update script: %w", err)
	}
	cleanup := func() { _ = os.Remove(script.Name()) }
	_, err = script.WriteString(updateInstallerWindows)
	if closeErr := script.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("write update script: %w", err)
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	powershell := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script.Name())
	// An update leaves the user PATH as it is.
	// Windows PowerShell started from PowerShell 7 inherits its module path and
	// then fails to load its own modules.
	environment := slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return strings.EqualFold(name, "PSModulePath")
	})
	// The installer replaces no program that it did not write. An update may run
	// from an unpacked archive, so it names the program to replace.
	cmd.Env = append(environment, "GLADE_INSTALL_DIR="+filepath.Dir(executable), "GLADE_UPDATE_EXECUTABLE="+executable,
		"GLADE_NO_MODIFY_PATH=1", "GLADE_UNINSTALL=")
	return cmd, cleanup, nil
}

// windowsPackageUpdate names the command that updates a glade.exe which a
// Windows package manager owns, or is empty.
func windowsPackageUpdate(goos, executable string) string {
	if goos != "windows" {
		return ""
	}
	path := strings.ToLower(strings.ReplaceAll(executable, `\`, "/"))
	switch {
	case strings.Contains(path, "/scoop/apps/glade/"):
		return "scoop update glade"
	case strings.Contains(path, "/winget/packages/glade.glade_"):
		return "winget upgrade --id Glade.Glade"
	}
	return ""
}

func updateInstallCommandForExecutable(executable string) string {
	return updateInstallCommand(runtime.GOOS, executable)
}

func updateInstallCommand(goos, executable string) string {
	if goos == "windows" {
		// PowerShell syntax. A quote in a quoted string is written twice.
		return fmt.Sprintf("$env:GLADE_UPDATE_ALLOW_SHELL='1'; & '%s' update", strings.ReplaceAll(executable, "'", "''"))
	}
	return fmt.Sprintf("env GLADE_UPDATE_ALLOW_SHELL=1 %s update", shellQuote(executable))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
