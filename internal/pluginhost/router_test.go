package pluginhost

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFindByCommandRoot(t *testing.T) {
	state := InstalledState{Version: 1, Plugins: []InstalledPlugin{{
		Name: "compat", Commands: []string{"compat", "surface"},
	}}}

	plugin, ok := FindByCommandRoot(state, "surface")
	if !ok || plugin.Name != "compat" {
		t.Fatalf("expected compat plugin, got %#v ok=%t", plugin, ok)
	}
}

func TestPluginSubprocessEnvUsesExplicitAllowlist(t *testing.T) {
	home := t.TempDir()
	got := pluginSubprocessEnv([]string{
		"PATH=/usr/bin",
		"HOME=" + home,
		"TMPDIR=/tmp/plugin",
		"GLADE_SALESFORCE_DOCS_SOURCE=/docs/salesforce",
		"GLADE_LWC_DOCS_SOURCE=/docs/lwc",
		"GLADE_LWC_PLAYWRIGHT_MODULE_DIR=/modules/playwright",
		"GLADE_SIBLING_DEPENDENCIES=1",
		"GLADE_STANDARD_DUPLICATE_RULES=on",
		"GITHUB_TOKEN=github-secret",
		"SF_ACCESS_TOKEN=salesforce-secret",
		"AWS_SECRET_ACCESS_KEY=aws-secret",
		"GLADE_GITHUB_TOKEN=glade-secret",
		"GLADE_PLUGIN_REGISTRY_URL=https://registry.example.test",
		"GLADE_PLUGIN_HOST=spoofed",
		"malformed",
	})
	want := []string{
		"PATH=/usr/bin",
		"HOME=" + home,
		"TMPDIR=/tmp/plugin",
		"GLADE_SALESFORCE_DOCS_SOURCE=/docs/salesforce",
		"GLADE_LWC_DOCS_SOURCE=/docs/lwc",
		"GLADE_LWC_PLAYWRIGHT_MODULE_DIR=/modules/playwright",
		"GLADE_SIBLING_DEPENDENCIES=1",
		"GLADE_STANDARD_DUPLICATE_RULES=on",
		"GLADE_PLUGIN_HOST=glade",
		"GLADE_PLUGIN_API_VERSION=" + APIVersion,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("plugin environment = %q, want %q", got, want)
	}
}

func TestPluginSubprocessEnvUsesPlatformNameMatching(t *testing.T) {
	got := pluginSubprocessEnv([]string{
		"Path=C:\\Windows",
		"SystemRoot=C:\\Windows",
		"ComSpec=C:\\Windows\\System32\\cmd.exe",
		"Glade_Plugin_Host=ignored",
	})
	want := []string{
		"GLADE_PLUGIN_HOST=glade",
		"GLADE_PLUGIN_API_VERSION=" + APIVersion,
	}
	if runtime.GOOS == "windows" {
		want = append([]string{
			"Path=C:\\Windows",
			"SystemRoot=C:\\Windows",
			"ComSpec=C:\\Windows\\System32\\cmd.exe",
		}, want...)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("plugin environment = %q, want %q", got, want)
	}
}

func TestRunPluginStreamsOutputInputAndEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	t.Setenv("GITHUB_TOKEN", "github-secret")
	t.Setenv("SF_ACCESS_TOKEN", "00D000000000001!secret")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "aws-secret")
	t.Setenv("GLADE_GITHUB_TOKEN", "glade-secret")
	t.Setenv("GLADE_SIBLING_DEPENDENCIES", "1")
	t.Setenv("GLADE_STANDARD_DUPLICATE_RULES", "off")
	dir := t.TempDir()
	exe := writeShellPlugin(t, dir, "compat", `#!/bin/sh
printf "plugin stdout: %s\n" "$*"
printf "plugin stderr\n" >&2
read line
printf "stdin: %s\n" "$line"
printf "host=%s api=%s\n" "$GLADE_PLUGIN_HOST" "$GLADE_PLUGIN_API_VERSION"
printf "sibling dependencies=%s standard duplicate rules=%s\n" "$GLADE_SIBLING_DEPENDENCIES" "$GLADE_STANDARD_DUPLICATE_RULES"
if [ -n "$GITHUB_TOKEN" ] || [ -n "$SF_ACCESS_TOKEN" ] || [ -n "$AWS_SECRET_ACCESS_KEY" ] || [ -n "$GLADE_GITHUB_TOKEN" ]; then
  printf "secret leaked\n"
fi
`)
	var stdout, stderr bytes.Buffer

	code, err := RunPluginWithInput(context.Background(), InstalledPlugin{Executable: exe}, []string{"compat", "x"}, strings.NewReader("from host\n"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("exit=%d", code)
	}
	for _, want := range []string{
		"plugin stdout: compat x",
		"stdin: from host",
		"host=glade api=glade.plugin.v1",
		"sibling dependencies=1 standard duplicate rules=off",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("stdout missing %q:\n%s", want, stdout.String())
		}
	}
	if !strings.Contains(stderr.String(), "plugin stderr") {
		t.Fatalf("stderr not streamed: %q", stderr.String())
	}
	if strings.Contains(stdout.String(), "secret leaked") {
		t.Fatalf("plugin inherited an ambient credential:\n%s", stdout.String())
	}
}

func TestRunPluginReturnsExitCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell helper uses sh")
	}
	exe := filepath.Join(t.TempDir(), "glade-plugin-compat")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\nexit 23\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	code, err := RunPluginWithInput(context.Background(), InstalledPlugin{Executable: exe}, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if code != 23 {
		t.Fatalf("exit=%d, want 23", code)
	}
}
