package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseCheckUsesOneAuthoritativeLocalGoRelease(t *testing.T) {
	data, err := os.ReadFile("release-check.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		`export GOMAXPROCS="${GOMAXPROCS:-2}"`,
		"scripts/ci-go-test.sh local-release",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("release check missing resource bound %q:\n%s", want, script)
		}
	}
	for _, forbidden := range []string{
		"go test ./...",
		"go test -count=1 -p=1 ./...",
		"go test ./internal/repoguard",
		"go test ./internal/gladecli ./internal/cliui",
	} {
		if strings.Contains(script, forbidden) {
			t.Fatalf("release check retains duplicate Go gate %q:\n%s", forbidden, script)
		}
	}
	for _, want := range []string{"git diff --check", "npm run release:check --prefix site", "scripts/ci-dataweave.sh missing", "scripts/ci-dataweave.sh installed", "scripts/smoke.sh"} {
		if !strings.Contains(script, want) {
			t.Fatalf("release check dropped existing gate %q:\n%s", want, script)
		}
	}
	for _, forbidden := range []string{"npm test --prefix site", "npm run build --prefix site"} {
		if strings.Contains(script, forbidden) {
			t.Fatalf("release check retains duplicate site gate %q:\n%s", forbidden, script)
		}
	}
}

func TestReleaseLicenseInventoryIsCurrent(t *testing.T) {
	cmd := exec.Command("python3", "release-licenses.py")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("release license inventory: %v\n%s", err, output)
	}
}

func TestReleaseLicenseInventoryRejectsMissingPlaygroundNotice(t *testing.T) {
	root := t.TempDir()
	script := filepath.Join(root, "scripts", "release-licenses.py")
	writeReleaseFixtureFile(t, script, string(mustReadFile(t, "release-licenses.py")))
	for _, name := range []string{"go.mod", "internal", "contrib", "lwcruntime", "third_party/lwc", "third_party/glade-apex-parser"} {
		source, err := filepath.Abs(filepath.Join("..", name))
		if err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(source, link); err != nil {
			t.Fatal(err)
		}
	}
	writeReleaseFixtureFile(t, filepath.Join(root, "THIRD_PARTY_NOTICES.md"), string(mustReadFile(t, "../THIRD_PARTY_NOTICES.md")))
	for _, name := range []string{"go.tsv", "overview.md", "playground.txt"} {
		rel := filepath.Join("third_party", "licenses", name)
		writeReleaseFixtureFile(t, filepath.Join(root, rel), string(mustReadFile(t, filepath.Join("..", rel))))
	}

	notice := filepath.Join(root, "third_party", "licenses", "react-remove-scroll-bar-2.3.8.txt")
	t.Run("missing", func(t *testing.T) {
		cmd := exec.Command("python3", script)
		output, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(output), "missing playground notice for react-remove-scroll-bar@2.3.8") {
			t.Fatalf("missing playground notice: err %v, output %s", err, output)
		}
	})
	t.Run("truncated", func(t *testing.T) {
		writeReleaseFixtureFile(t, notice, "MIT License\n")
		cmd := exec.Command("python3", script, "--write")
		output, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(output), "invalid playground notice for react-remove-scroll-bar@2.3.8") {
			t.Fatalf("truncated playground notice: err %v, output %s", err, output)
		}
	})
}
