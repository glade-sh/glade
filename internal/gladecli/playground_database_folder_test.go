package gladecli

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// runPlaygroundUntilStarted starts the playground, waits for its startup
// summary, checks readiness when a check is asked for, and stops it.
func runPlaygroundUntilStarted(t *testing.T, ready bool, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	defer cancel()
	reader, writer := io.Pipe()
	var stderr strings.Builder
	done := make(chan int, 1)
	go func() {
		code := Run(ctx, append([]string{"playground", "--addr", "127.0.0.1:0", "--no-progress"}, args...), writer, &stderr)
		_ = writer.Close()
		done <- code
	}()
	var baseURL, credentials string
	lines := bufio.NewScanner(reader)
	started := false
	for !started && lines.Scan() {
		label, value, _ := strings.Cut(lines.Text(), "  ")
		switch label {
		case "URL":
			baseURL = strings.TrimSpace(value)
		case "Owner credentials":
			credentials = strings.TrimSpace(value)
		case "Database":
			started = true
		}
	}
	if !started {
		cancel()
		t.Fatalf("playground %v ended before startup: exit=%d stderr=%s", args, <-done, stderr.String())
	}
	if ready {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(baseURL, "/playground/")+"/readyz", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.SetBasicAuth("glade", readTestListenerCredential(t, credentials).Capability)
		req.Header.Set("X-Glade-Client", "1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("playground %v readyz = %d %s", args, resp.StatusCode, body)
		}
	}
	cancel()
	_, _ = io.Copy(io.Discard, reader)
	if code := <-done; code != 0 {
		t.Errorf("playground %v exit=%d stderr=%s", args, code, stderr.String())
	}
}

// A project that never ran the playground has no database folder. The
// playground must create it and load.
func TestPlaygroundCreatesItsDatabaseFolder(t *testing.T) {
	database := filepath.Join(".glade", "playground", "org.sqlite")
	for _, absolute := range []bool{false, true} {
		t.Run(map[bool]string{false: "project dot", true: "absolute project"}[absolute], func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			project, cwd := ".", root
			if absolute {
				project, cwd = root, t.TempDir()
			}
			t.Chdir(cwd)
			runPlaygroundUntilStarted(t, true, "--project", project)
			if _, err := os.Stat(database); err != nil {
				t.Fatalf("database: %v", err)
			}
			if runtime.GOOS != "windows" {
				info, err := os.Stat(filepath.Dir(database))
				if err != nil || info.Mode().Perm() != 0o700 {
					t.Fatalf("database folder mode: %v %v", info, err)
				}
			}
			runPlaygroundUntilStarted(t, true, "--project", project)
		})
	}
}

func TestPlaygroundModesWithoutADatabaseWriteNoFolder(t *testing.T) {
	for _, mode := range []string{"--no-db", "--once", "--wizard", "--public"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			t.Chdir(root)
			if mode == "--once" || mode == "--wizard" {
				var stdout, stderr strings.Builder
				if code := Run(t.Context(), []string{"playground", "--project", ".", mode}, &stdout, &stderr); code != 0 {
					t.Fatalf("exit=%d stderr=%s", code, stderr.String())
				}
			} else {
				runPlaygroundUntilStarted(t, false, "--project", ".", mode)
			}
			if _, err := os.Lstat(filepath.Join(root, ".glade", "playground")); !os.IsNotExist(err) {
				t.Fatalf("playground %s wrote its database folder: %v", mode, err)
			}
		})
	}
}

// Creating the folder must not follow a link that leaves the project.
func TestPlaygroundDoesNotCreateItsDatabaseFolderThroughALink(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	writeTestProject(t, root)
	if err := os.Symlink(outside, filepath.Join(root, ".glade")); err != nil {
		t.Skipf("symlink: %v", err)
	}
	t.Chdir(root)
	var stdout, stderr strings.Builder
	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	defer cancel()
	if code := Run(ctx, []string{"playground", "--project", ".", "--addr", "127.0.0.1:0", "--no-progress"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatalf("wrote outside the project: %v %v", entries, err)
	}
}
