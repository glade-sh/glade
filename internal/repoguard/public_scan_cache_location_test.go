package repoguard

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func configurePublicScanGoCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	config := filepath.Join(dir, "goenv")
	configured := filepath.Join(dir, "configured cache")
	if err := os.WriteFile(config, []byte("GOCACHE="+configured+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", config)
	return configured
}

func TestPublicScanUsesConfiguredGoCache(t *testing.T) {
	configured := configurePublicScanGoCache(t)
	t.Setenv("GOCACHE", "")
	if got := publicScanCacheDir(); got != filepath.Join(configured, "glade-repoguard") {
		t.Fatal("findings cache did not follow the configured Go cache")
	}
	explicit := t.TempDir()
	t.Setenv("GOCACHE", explicit)
	if got := publicScanCacheDir(); got != filepath.Join(explicit, "glade-repoguard") {
		t.Fatal("findings cache did not follow the environment override")
	}
}

func TestPublicScanUsesRepoRelativeGoEnv(t *testing.T) {
	// The child runs in the package directory, as it would under go test.
	if want := os.Getenv("REPOGUARD_TEST_WANT_CACHE"); want != "" {
		if got := publicScanCacheDir(); got != filepath.Join(want, "glade-repoguard") {
			t.Fatalf("findings cache = %q, want it under %q", got, want)
		}
		return
	}

	root := t.TempDir()
	pkg := filepath.Join(root, "internal", "repoguard")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.org/guard\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, pkg} {
		if err := os.WriteFile(filepath.Join(dir, "goenv"), []byte("GOCACHE="+filepath.Join(dir, "cache")+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOENV", "goenv")
	t.Setenv("GOCACHE", "")
	t.Setenv("GOWORK", "off")
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, launch := range []struct {
		name, dir string
		pin       bool
	}{
		{"package", pkg, false},
		{"repository launcher", root, true},
	} {
		t.Run(launch.name, func(t *testing.T) {
			cmd := exec.Command(binary, "-test.run=^TestPublicScanUsesRepoRelativeGoEnv$")
			if launch.pin {
				bash, err := exec.LookPath("bash")
				if err != nil {
					t.Skip("repository launcher requires bash")
				}
				cmd = exec.Command(bash, "-ec", `source "$1"
if command -v python3 >/dev/null; then test "$GOCACHE" = "$REPOGUARD_TEST_WANT_CACHE"; fi
cd "$2"
shift 2
exec "$@"`, "bash",
					filepath.Join(canonicalRepoRoot, "scripts", "go-test-cache.sh"), pkg, binary, "-test.run=^TestPublicScanUsesRepoRelativeGoEnv$")
			}
			cmd.Dir = launch.dir
			cmd.Env = append(cmd.Environ(), "REPOGUARD_TEST_WANT_CACHE="+filepath.Join(launch.dir, "cache"))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
		})
	}
}

func TestPublicScanDefaultCacheWithoutGo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	checkPublicScanDefaultCache(t)
}

func TestPublicScanConfiguredCacheWithUnavailableToolchain(t *testing.T) {
	configured := configurePublicScanGoCache(t)
	t.Setenv("GOCACHE", "")
	t.Setenv("GOTOOLCHAIN", "go1.999.0+auto")
	t.Setenv("GOPROXY", "off")
	if got := publicScanCacheDir(); got != filepath.Join(configured, "glade-repoguard") {
		t.Fatalf("local toolchain did not resolve the configured cache: %q", got)
	}
}

func TestPublicScanDefaultCacheWithStalledGo(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("Go stand-in requires /bin/sh")
	}
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("Go stand-in requires sleep")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\nexec sleep 10\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	start := time.Now()
	checkPublicScanDefaultCache(t)
	if elapsed := time.Since(start); elapsed >= 4*time.Second {
		t.Fatalf("stalled cache lookup took %v", elapsed)
	}
}

func TestPublicScanDefaultCacheWithUnavailableToolchain(t *testing.T) {
	// The +path form fails locally without trying to download the toolchain.
	t.Setenv("GOTOOLCHAIN", "go1.999.0+path")
	checkPublicScanDefaultCache(t)
}

func checkPublicScanDefaultCache(t *testing.T) {
	t.Helper()
	t.Setenv("GOCACHE", "")
	t.Setenv("GOENV", "off")
	base, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if got := publicScanCacheDir(); got != filepath.Join(base, "go-build", "glade-repoguard") {
		t.Fatal("compiled guard did not resolve the default findings cache")
	}
}
