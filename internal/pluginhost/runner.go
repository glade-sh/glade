package pluginhost

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func RunPlugin(ctx context.Context, plugin InstalledPlugin, args []string, stdout, stderr io.Writer) (int, error) {
	return RunPluginWithInput(ctx, plugin, args, os.Stdin, stdout, stderr)
}

func RunPluginWithInput(ctx context.Context, plugin InstalledPlugin, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	env := pluginSubprocessEnv(os.Environ())
	// Linux can briefly reject exec while another process holds the executable
	// open for writing. Retry only a failed start; a plugin that ran is never rerun.
	const attempts = 5
	var err error
	for attempt := 0; ; attempt++ {
		cmd := exec.CommandContext(ctx, plugin.Executable, args...)
		cmd.Stdin = stdin
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		cmd.Env = env
		err = cmd.Run()
		if !errors.Is(err, syscall.ETXTBSY) || attempt == attempts-1 {
			break
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return 1, ctx.Err()
		case <-timer.C:
		}
	}
	if err == nil {
		return 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return 1, err
}

func pluginSubprocessEnv(environ []string) []string {
	allowedNames := map[string]bool{
		"HOME":                            true,
		"PATH":                            true,
		"TMPDIR":                          true,
		"TEMP":                            true,
		"TMP":                             true,
		"SYSTEMROOT":                      true,
		"WINDIR":                          true,
		"COMSPEC":                         true,
		"PATHEXT":                         true,
		"GLADE_PDF_COMMAND":               true,
		"GLADE_VISUALFORCE_HTML_USER_ID":  true,
		"GLADE_HOME":                      true,
		"GLADE_ROOT":                      true,
		"GLADE_LWC_DEPS_DIR":              true,
		"GLADE_SIBLING_DEPENDENCIES":      true,
		"GLADE_STANDARD_DUPLICATE_RULES":  true,
		"GLADE_ALLOW_PROJECT_TOOLCHAIN":   true,
		"GLADE_DATAWEAVE_APEX_TEST_HOME":  true,
		"GLADE_CORPUS_PACKAGE_CONFIG":     true,
		"GLADE_SHARD_COUNT":               true,
		"GLADE_SHARD_INDEX":               true,
		"GLADE_SALESFORCE_DOCS_SOURCE":    true,
		"GLADE_LWC_DOCS_SOURCE":           true,
		"GLADE_LWC_PLAYWRIGHT_MODULE_DIR": true,
	}
	out := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if runtime.GOOS == "windows" {
			name = strings.ToUpper(name)
		}
		if allowedNames[name] {
			out = append(out, entry)
		}
	}
	// Supply host identity values even when the parent defines its own.
	return append(out,
		"GLADE_PLUGIN_HOST=glade",
		"GLADE_PLUGIN_API_VERSION="+APIVersion,
	)
}
