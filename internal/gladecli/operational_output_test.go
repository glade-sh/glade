package gladecli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/glade-sh/glade/internal/redact"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const operationalFixtureValue = "fixture-operational-value-0123456789"

func installTestUpdateHelper(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake installer requires a shell")
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "sh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GLADE_UPDATE_ALLOW_SHELL", "1")
}

func TestUpdateMasksInstallerTokens(t *testing.T) {
	for _, name := range []string{"GLADE_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"} {
		t.Run(name, func(t *testing.T) {
			// The helper prints the bare value, with no key to recognize it by.
			installer := "#!/bin/sh\nprintf '%s\\n' \"$" + name + "\" >&2\nprintf 'done\\n'\n"
			installTestUpdateHelper(t, installer)
			for _, other := range []string{"GLADE_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN"} {
				t.Setenv(other, "")
			}
			t.Setenv(name, operationalFixtureValue)
			var stdout, stderr bytes.Buffer
			if err := runUpdate(context.Background(), nil, &stdout, &stderr); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(stdout.String()+stderr.String(), operationalFixtureValue) {
				t.Error("installer output kept the configured token")
			}
			if !strings.HasSuffix(stdout.String(), "done\n") || strings.TrimSpace(stderr.String()) == "" {
				t.Errorf("installer output was lost: stdout %q stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestOrgAuthMasksIssuedTokenInCapturedOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake helper requires a shell")
	}
	root := t.TempDir()
	// The saved identity contains a credential already registered before login.
	t.Setenv("GH_TOKEN", "fixture-login")
	const identity = "fixture-login-identity"
	const organization = "fixture-login-organization"
	const mockSF = `#!/bin/sh
printf 'token %s\n' "$SF_ACCESS_TOKEN"
printf 'account %s %s\n' "` + identity + `" "` + organization + `" >&2
printf '%s' '{"username":"` + identity + `","orgId":"` + organization + `"}' > "$SF_CONFIG_DIR/account.json"
`
	installCase340LoginHelper(t, root, t.TempDir(), mockSF)
	var out bytes.Buffer
	if err := runOrgAuth(context.Background(), []string{"demo", "--project", root}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "token [REDACTED]\naccount [REDACTED] [REDACTED]\n" {
		t.Error("captured sf output did not mask both the issued token and the newly saved identity")
	}
}

func TestLoginKeepsCompleteMessageMasking(t *testing.T) {
	// A closed, unregistered credential assignment follows the complete-message
	// rules while the result fits in memory. Force any accidental spool to fail.
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	input := "password={" + strings.Repeat("a", 70<<10) + "}\n"
	var out loginOutput
	if _, err := out.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	var dest bytes.Buffer
	if err := out.flush(&dest, redact.New()); err != nil {
		t.Fatal(err)
	}
	if dest.String() != input {
		t.Error("login changed complete-message masking for a short result")
	}
}

func TestOversizedLoginOutputOmitsPartialIdentity(t *testing.T) {
	var out loginOutput
	for _, piece := range []string{"early\nsplit\n", strings.Repeat("a", 1<<20), "partial identity", "suffix"} {
		if n, err := out.Write([]byte(piece)); err != nil || n != len(piece) {
			t.Fatal("login output did not drain the helper")
		}
	}
	if err := out.CloseTruncated(); err != nil {
		t.Fatal(err)
	}
	var dest bytes.Buffer
	if err := out.flush(&dest, redact.New("split\nidentity")); err != nil {
		t.Fatal(err)
	}
	if dest.String() != "early\n[REDACTED]\nsf login output was truncated\n" {
		t.Fatal("oversized login output retained part of the response")
	}
}

func TestLoginSpillRemovedOnProcessExit(t *testing.T) {
	const child = "GLADE_TEST_SPILL_EXIT_DIR"
	if dir := os.Getenv(child); dir != "" {
		for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
			t.Setenv(key, dir)
		}
		var out loginOutput
		if _, err := out.Write(bytes.Repeat([]byte("x"), maxLoginOutput+1)); err != nil {
			t.Fatal(err)
		}
		os.Exit(19) // Bypass normal flush and cleanup.
	}
	dir := t.TempDir()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLoginSpillRemovedOnProcessExit$")
	cmd.Env = append(os.Environ(), child+"="+dir)
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 19 {
		t.Fatalf("spill child: %v", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatal("spill survived process termination")
	}
}

func TestHelperReturnsWhenItExitsWhileAChildHoldsItsOutput(t *testing.T) {
	installer := "#!/bin/sh\nsleep 20 &\nprintf 'installed\\n'\n"
	installTestUpdateHelper(t, installer)
	file, err := os.Create(filepath.Join(t.TempDir(), "update.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var buffer bytes.Buffer
	for name, out := range map[string]io.Writer{"file": file, "buffer": &buffer} {
		start := time.Now()
		if err := runUpdate(context.Background(), nil, out, out); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Errorf("%s: update waited %s for a background child", name, elapsed.Round(time.Millisecond))
		}
	}
	data, err := os.ReadFile(file.Name())
	if err != nil || !strings.HasSuffix(string(data), "installed\n") || !strings.HasSuffix(buffer.String(), "installed\n") {
		t.Errorf("installer output was lost: file %q buffer %q", data, buffer.String())
	}
}

func TestHelperDeliversFinalOutputToSlowWriter(t *testing.T) {
	installer := "#!/bin/sh\nprintf 'downloading\\n'\nsleep 0.2\nprintf 'installed\\n'\n"
	installTestUpdateHelper(t, installer)
	out := &slowWriter{delay: 2 * helperOutputDelay}
	if err := runUpdate(context.Background(), nil, out, out); err != nil {
		t.Fatal(err)
	}
	if got := out.out.String(); !strings.HasSuffix(got, "\ndownloading\ninstalled\n") {
		t.Errorf("installer output = %q", got)
	}
}

func TestOrgAuthStartFailureMasksConfigDirValue(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake helper requires a shell")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SF_CONFIG_DIR", "")
	configDir := t.TempDir()
	writeTestFile(t, filepath.Join(configDir, "fixture.json"), `{"username":"`+operationalFixtureValue+`"}`)
	root := t.TempDir()
	// exec reports a start error when this fixture's interpreter is missing.
	bin := filepath.Join(t.TempDir(), operationalFixtureValue)
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	installCase340LoginHelper(t, root, bin, "#!"+filepath.Join(bin, "missing-interpreter")+"\n")
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"org", "auth", "demo", "--project", root, "--sf-config-dir", configDir}, &stdout, &stderr); code == 0 {
		t.Fatal("org auth succeeded with a helper that cannot start")
	}
	out := stdout.String() + stderr.String()
	if strings.Contains(out, operationalFixtureValue) || !strings.Contains(out, "[REDACTED]") {
		t.Errorf("start failure:\n%s", strings.ReplaceAll(out, operationalFixtureValue, "<value>"))
	}
}

func TestHelperReturnsWhileAChildKeepsWritingItsOutput(t *testing.T) {
	installer := "#!/bin/sh\n(i=0; while [ $i -lt 40 ]; do printf 'tick\\n'; sleep 0.1; i=$((i+1)); done) &\nprintf 'installed\\n'\n"
	installTestUpdateHelper(t, installer)
	var out bytes.Buffer
	start := time.Now()
	if err := runUpdate(context.Background(), nil, &out, &out); err != nil {
		t.Fatal(err)
	}
	// The child writes for four seconds after the helper exits.
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("update waited %s for a child that keeps writing", elapsed.Round(time.Millisecond))
	}
	if !strings.Contains(out.String(), "installed\n") {
		t.Errorf("installer output was lost: %q", out.String())
	}
}

type slowWriter struct {
	out   bytes.Buffer
	delay time.Duration
}

func (w *slowWriter) Write(data []byte) (int, error) {
	time.Sleep(w.delay)
	return w.out.Write(data)
}

func TestLoginCanceledHelperDropsPartialRecord(t *testing.T) {
	const marker = "GLADE_TEST_CANCEL_LOGIN"
	if ready := os.Getenv(marker); ready != "" {
		fmt.Fprint(os.Stdout, "complete record\npartial identity")
		if os.WriteFile(ready, nil, 0600) != nil {
			os.Exit(17)
		}
		time.Sleep(time.Minute)
		os.Exit(18)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLoginCanceledHelperDropsPartialRecord$")
	cmd.Env = append(os.Environ(), marker+"="+ready)
	var output, diagnostic loginOutput
	var dest bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- runCapturedHelperWith(ctx, cmd, &dest, io.Discard, &output, &diagnostic) }()
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("helper stopped before signaling readiness: %v", err)
		case <-ctx.Done():
			t.Fatal("helper did not signal readiness")
		case <-time.After(5 * time.Millisecond):
		}
	}
	cancel()
	if <-done == nil {
		t.Fatal("cancellation accepted as a successful exit")
	}
	if err := output.flush(&dest, redact.New()); err != nil {
		t.Fatal(err)
	}
	if got := dest.String(); got != "complete record\nsf login output was truncated\n" {
		t.Fatal("cancellation published a partial login record or lost its complete predecessor")
	}
}

func TestNonListeningCommandsKeepConfiguredAddress(t *testing.T) {
	t.Setenv("GLADE_SERVER_PUBLIC", "")
	root := t.TempDir()
	writeTestProject(t, root)
	for _, args := range [][]string{
		{"org", "create", "fixture", "--project", root},
		{"playground", "--once", "--no-db", "--project", root, "--data-root", t.TempDir()},
	} {
		t.Run(args[0], func(t *testing.T) {
			var stderr bytes.Buffer
			run := func(host string) int {
				return Run(t.Context(), append(slices.Clone(args), "--addr", host+":unconfigured-fixture-service"), io.Discard, &stderr)
			}
			if run("localhost") != 0 {
				t.Fatal("preparing a workspace tried to resolve its future listener port")
			}
			if run("0.0.0.0") == 0 || !strings.Contains(stderr.String(), "GLADE_SERVER_PUBLIC=1") {
				t.Fatal("non-listening command bypassed the public bind policy")
			}
		})
	}
}

func TestMalformedLoopbackAddrMasksRegisteredSecret(t *testing.T) {
	t.Setenv("SF_ACCESS_TOKEN", operationalFixtureValue)
	t.Setenv("GLADE_SERVER_PUBLIC", "")
	t.Chdir(t.TempDir())
	for _, addr := range []string{"127.0.0.1:" + operationalFixtureValue, "localhost:" + operationalFixtureValue} {
		t.Run(addr[:9], func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"server", "--addr", addr}, &stdout, &stderr); code == 0 {
				t.Fatal("server accepted a malformed address")
			}
			out := stdout.String() + stderr.String()
			if strings.Contains(out, operationalFixtureValue) || !strings.Contains(stderr.String(), "[REDACTED]") {
				t.Errorf("server output:\n%s", strings.ReplaceAll(out, operationalFixtureValue, "<value>"))
			}
		})
	}
}
