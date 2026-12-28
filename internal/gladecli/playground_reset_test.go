package gladecli

import (
	"bytes"
	"database/sql"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/playground"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPlaygroundResetKeepsOpenDatabase(t *testing.T) {
	for _, owner := range []string{"playground", "server", "transaction"} {
		t.Run(owner, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, "org.sqlite")
			var closeOwner func()
			switch owner {
			case "playground":
				ws, err := playground.OpenWorkspace(playground.WorkspaceOptions{DataRoot: root, ID: "default"})
				if err != nil {
					t.Fatal(err)
				}
				s := playground.NewServer(ws, playground.ServerOptions{DBPath: db})
				closeOwner = s.Close
			case "server":
				h := newForeignCommitServer(t, nil)
				h.mustInsert("Account", `{"Name":"Keep"}`)
				db = h.db
				closeOwner = func() { _ = h.handler.Close() }
			case "transaction":
				conn, err := sql.Open("sqlite", db)
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				if _, err := conn.Exec("create table example(n); begin immediate; insert into example values(1)"); err != nil {
					t.Fatal(err)
				}
				closeOwner = func() {
					if _, err := conn.Exec("commit"); err != nil {
						t.Fatal(err)
					}
					if err := conn.Close(); err != nil {
						t.Fatal(err)
					}
				}
			}

			workspace := filepath.Join(root, "workspaces", "default", "prior.apex")
			cache := filepath.Join(root, "cache", "prior.json")
			writeTestFile(t, workspace, "keep")
			writeTestFile(t, cache, "keep")
			// Closing any descriptor of this file would drop the transaction's
			// POSIX locks before the child gets to test them.
			view, err := os.Open(db)
			if err != nil {
				t.Fatal(err)
			}
			before, err := io.ReadAll(view)
			if err != nil || len(before) == 0 {
				t.Fatalf("open database: %d bytes, %v", len(before), err)
			}
			reset := func() ([]byte, error) {
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCommandJSONStdoutPipeHelper$", "--",
					"playground", "--reset-on-start", "--once", "--data-root", root, "--db", db)
				cmd.Env = append(os.Environ(), "GLADE_TEST_JSON_STDOUT_PIPE=1")
				return cmd.CombinedOutput()
			}
			if out, err := reset(); err == nil || !bytes.Contains(out, []byte("in use")) {
				t.Errorf("reset while open = %v, %s; want database in use", err, out)
			}
			if err := view.Close(); err != nil {
				t.Fatal(err)
			}
			for file, want := range map[string][]byte{db: before, workspace: []byte("keep"), cache: []byte("keep")} {
				if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, want) {
					t.Errorf("reset changed %s: %d bytes, %v", filepath.Base(file), len(got), err)
				}
			}
			closeOwner()
			if t.Failed() {
				return
			}
			if out, err := reset(); err != nil {
				t.Fatalf("reset after close = %v, %s", err, out)
			}
			for _, file := range []string{db, workspace, cache} {
				if _, err := os.Stat(file); !os.IsNotExist(err) {
					t.Errorf("reset left %s: %v", filepath.Base(file), err)
				}
			}
		})
	}
}

// Closing one view must not release another view of the same file.
func TestPlaygroundResetWaitsForLastClose(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "open org.sqlite")
	first, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := storage.OpenSQLite("file:" + filepath.ToSlash(path) + "?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	other := filepath.Join(root, "other.sqlite")
	writeTestFile(t, other, "scratch")
	if err := resetPlaygroundState(root, "default", other); err != nil {
		t.Fatalf("reset unrelated file: %v", err)
	}
	if err := resetPlaygroundState(root, "default", path); err == nil {
		t.Fatal("reset removed the database of a read-only connection")
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	if err := resetPlaygroundState(root, "default", path); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(root)
	if err != nil || len(files) != 0 {
		t.Fatalf("after reset: %v, %v", files, err)
	}
}
