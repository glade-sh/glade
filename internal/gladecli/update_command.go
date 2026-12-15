package gladecli

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/flagparse"
	"github.com/glade-sh/glade/internal/redact"
)

//go:embed update_installer.sh
var updateInstaller string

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

	cmd := exec.CommandContext(ctx, "sh", "-c", updateInstaller)
	cmd.Env = append(os.Environ(), "GLADE_INSTALL_DIR="+filepath.Dir(executable))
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

func updateInstallCommandForExecutable(executable string) string {
	return fmt.Sprintf("env GLADE_UPDATE_ALLOW_SHELL=1 %s update", shellQuote(executable))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}
