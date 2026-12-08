package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseGateFrontendUnitFailuresStopBuilds(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "npm-calls")
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gate, err := os.ReadFile("release-gate.sh")
	if err != nil {
		t.Fatal(err)
	}
	write("scripts/release-gate.sh", string(gate))
	write("bin/git", "#!/bin/bash\nprintf 'fixture-base\\n'\n")
	for _, tool := range []string{"go", "codeql", "uname"} {
		write("bin/"+tool, "#!/bin/bash\nexit 1\n")
	}
	write("bin/npm", `#!/bin/bash
if [[ $1 != audit ]]; then
  printf '%s: %s\n' "${PWD##*/}" "$*" >>"$NPM_CALLS"
fi
[[ $1 != test ]]
`)
	if err := os.MkdirAll(filepath.Join(dir, "contrib", "vscode-glade"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "scripts/release-gate.sh")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"NPM_CALLS="+log, "TMPDIR="+dir)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("gate passed despite failing frontend unit tests")
	}
	for _, lane := range []string{"site", "playground-drift", "vscode-package"} {
		if !strings.Contains(string(out), "FAIL "+lane+" (exit 1)") {
			t.Errorf("unit failure must fail the %s lane: %s", lane, out)
		}
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Base(dir)
	want := root + ": ci --prefix site\n" +
		root + ": test --prefix site\n" +
		root + ": ci --prefix internal/playground/web\n" +
		root + ": test --prefix internal/playground/web\n" +
		"vscode-glade: ci\nvscode-glade: test\n"
	if string(calls) != want {
		t.Errorf("want each frontend lane to install and stop at its failing unit test\nwant:\n%s\ngot:\n%s", want, calls)
	}
}

func TestReleaseGatePlaygroundDriftPreservesStaticFiles(t *testing.T) {
	dir := t.TempDir()
	const static = "internal/playground/static"
	write := func(name, body string, mode os.FileMode) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	gate, err := os.ReadFile("release-gate.sh")
	if err != nil {
		t.Fatal(err)
	}
	write("scripts/release-gate.sh", string(gate), 0o755)
	write(static+"/index.html", "committed\n", 0o644)
	runGit(t, dir, "init", "-q", "--template=")
	runGit(t, dir, "add", "--", static)
	runGit(t, dir, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
		"-c", "commit.gpgsign=false", "commit", "-qm", "committed playground")
	for _, tool := range []string{"go", "codeql", "uname"} {
		write("bin/"+tool, "#!/bin/bash\nexit 1\n", 0o755)
	}
	write("bin/npm", `#!/bin/bash
if [[ $1 == run && $2 == build && $4 == internal/playground/web ]]; then
  out=internal/playground/static
  if [[ $5 == -- && $6 == --outDir ]]; then
    out=$7
  fi
  mkdir -p -- "$out" &&
    rm -f -- "$out/extra.txt" &&
    printf '%s\n' "$PLAYGROUND_BUILD" > "$out/index.html"
fi
`, 0o755)
	check := func(build, want string) {
		t.Helper()
		cmd := exec.Command("bash", "scripts/release-gate.sh", "HEAD")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
			"TMPDIR="+dir, "PLAYGROUND_BUILD="+build)
		out, err := cmd.CombinedOutput()
		if !strings.Contains(string(out), want+" playground-drift") {
			t.Errorf("want %s playground-drift: %v\n%s", want, err, out)
		}
	}
	check("committed", "PASS")

	write(static+"/index.html", "edited\n", 0o644)
	write(static+"/extra.txt", "untracked\n", 0o644)
	check("committed", "FAIL")
	for _, file := range []struct{ name, want string }{
		{"index.html", "edited\n"},
		{"extra.txt", "untracked\n"},
	} {
		data, err := os.ReadFile(filepath.Join(dir, static, file.name))
		if err != nil || string(data) != file.want {
			t.Errorf("%s changed during the gate: got %q, error %v", file.name, data, err)
		}
	}
	runGit(t, dir, "restore", "--", static+"/index.html")
	if err := os.Remove(filepath.Join(dir, static, "extra.txt")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	check("drifted", "FAIL")
	runGit(t, dir, "diff", "--exit-code", "--", static)
}
