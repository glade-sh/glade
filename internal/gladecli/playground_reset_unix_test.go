//go:build unix

package gladecli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func runScratchReset(t *testing.T, root, db string) ([]byte, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCommandJSONStdoutPipeHelper$", "--",
		"playground", "--reset-on-start", "--once", "--data-root", root, "--db", db)
	cmd.Env = append(os.Environ(), "GLADE_TEST_JSON_STDOUT_PIPE=1")
	return cmd.CombinedOutput()
}

func TestPlaygroundResetReaderAccess(t *testing.T) {
	for _, view := range []string{"read-only directory", "private sidecar", "hard link"} {
		t.Run(view, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, "org.sqlite")
			owner, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			defer owner.Close()
			name := db
			switch view {
			case "read-only directory":
				if err := owner.Close(); err != nil {
					t.Fatal(err)
				}
				// Deny file creation at open, then reset from a writable view.
				if err := os.Chmod(root, 0555); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(root, 0700)
			case "private sidecar":
				// The reader can read the database but not the owner's lock.
				lock := db + ".glade-open"
				if err := os.WriteFile(lock, []byte("private"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(lock, 0); err != nil {
					t.Fatal(err)
				}
			case "hard link":
				name = filepath.Join(root, "view.sqlite")
				if err := os.Link(db, name); err != nil {
					t.Fatal(err)
				}
			}
			reader, err := storage.OpenSQLite("file:" + name + "?mode=ro")
			if err != nil {
				t.Fatalf("open readable database: %v", err)
			}
			defer reader.Close()
			if err := owner.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(root, 0700); err != nil {
				t.Fatal(err)
			}
			if out, err := runScratchReset(t, root, db); err == nil || !bytes.Contains(out, []byte("in use")) {
				t.Fatalf("reset with reader: %v, %s", err, out)
			}
			if _, err := os.Stat(db); err != nil {
				t.Fatal(err)
			}
			if err := reader.Close(); err != nil {
				t.Fatal(err)
			}
			if out, err := runScratchReset(t, root, db); err != nil {
				t.Fatalf("reset after close: %v, %s", err, out)
			}
		})
	}
}

func TestPlaygroundResetClosedReadOnly(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, "org.sqlite")
	writeTestFile(t, db, "scratch")
	if err := os.Chmod(db, 0444); err != nil {
		t.Fatal(err)
	}
	if out, err := runScratchReset(t, root, db); err != nil {
		t.Fatalf("reset: %v, %s", err, out)
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatalf("database after reset: %v", err)
	}
}

func TestPlaygroundResetCleanupFailure(t *testing.T) {
	for _, tree := range []string{"workspaces/default", "cache"} {
		t.Run(tree, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, "org.sqlite")
			writeTestFile(t, db, "saved")
			blocked := filepath.Join(root, tree, "locked")
			writeTestFile(t, filepath.Join(blocked, "keep"), "blocked")
			if err := os.Chmod(blocked, 0555); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(blocked, 0700)
			if out, err := runScratchReset(t, root, db); err == nil {
				t.Fatalf("reset succeeded with locked directory: %s", out)
			}
			if got, err := os.ReadFile(db); err != nil || string(got) != "saved" {
				t.Fatalf("database after failed reset: %q, %v", got, err)
			}
		})
	}
}

// A URI or a query string never removes a database, open or closed. The
// scratch workspace and cache are still cleared.
func TestPlaygroundResetConnectionOptions(t *testing.T) {
	for _, form := range []string{"query", "uri", "uri query", "localhost uri", "relative uri"} {
		t.Run(form, func(t *testing.T) {
			root := t.TempDir()
			dir := t.TempDir()
			t.Chdir(dir)
			db := filepath.Join(dir, "team.db")
			dsn := map[string]string{
				"query":         db + "?_pragma=busy_timeout(5000)",
				"uri":           "file:" + db,
				"uri query":     "file:" + db + "?cache=private#view",
				"localhost uri": "file://localhost" + db,
				"relative uri":  "file:team.db",
			}[form]
			store, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			for _, open := range []bool{true, false} {
				if !open {
					if err := store.Close(); err != nil {
						t.Fatal(err)
					}
				}
				before, err := os.ReadFile(db)
				if err != nil || len(before) == 0 {
					t.Fatalf("read database: %v", err)
				}
				workspace := filepath.Join(root, "workspaces", "default", "prior.apex")
				writeTestFile(t, workspace, "saved")
				if err := resetPlaygroundState(root, "default", dsn); err != nil {
					t.Fatalf("reset (open %t): %v", open, err)
				}
				if got, err := os.ReadFile(db); err != nil || !bytes.Equal(got, before) {
					t.Fatalf("database after reset (open %t): %v", open, err)
				}
				if _, err := os.Stat(workspace); !os.IsNotExist(err) {
					t.Errorf("workspace after reset: %v", err)
				}
			}
		})
	}
}

// A plain name removes that file, however it is spelled. A link loses only
// itself.
func TestPlaygroundResetPlainNames(t *testing.T) {
	for _, form := range []string{"name", "dot name", "absolute", "read-only", "link"} {
		t.Run(form, func(t *testing.T) {
			root := t.TempDir()
			dir := t.TempDir()
			t.Chdir(dir)
			db := filepath.Join(dir, "team.db")
			writeTestFile(t, db, "saved")
			dsn := map[string]string{"name": "team.db", "dot name": "./team.db", "absolute": db, "read-only": db, "link": "link.db"}[form]
			switch form {
			case "read-only":
				if err := os.Chmod(db, 0444); err != nil {
					t.Fatal(err)
				}
			case "link":
				if err := os.Symlink(db, "link.db"); err != nil {
					t.Fatal(err)
				}
			}
			if err := resetPlaygroundState(root, "default", dsn); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(dsn); !os.IsNotExist(err) {
				t.Errorf("%s remains: %v", dsn, err)
			}
			if _, err := os.Stat(db); form == "link" && err != nil {
				t.Errorf("link target removed: %v", err)
			}
		})
	}
}

func TestSQLiteResetFile(t *testing.T) {
	for dsn, want := range map[string]string{
		"": "", ":memory:": "", "file:team.db": "", "file::memory:": "",
		"file:team.db?mode=ro": "", "team.db?_pragma=busy_timeout(5000)": "",
		"team.db?vfs=memdb": "", "file:///tmp/team.db": "", "file://host/team.db": "",
		"team.db": "team.db", "./TEAM.db": "./TEAM.db", "../a b/team#1.db": "../a b/team#1.db",
		"FILE:team.db": "FILE:team.db", "?odd": "?odd",
	} {
		if got := sqliteResetFile(dsn); got != want {
			t.Errorf("sqliteResetFile(%q) = %q, want %q", dsn, got, want)
		}
	}
}

func TestPlaygroundResetMemoryNames(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, name := range []string{":memory:", "file:other?mode=memory", "other", "file::memory:"} {
		writeTestFile(t, name, "unrelated")
	}
	for _, dsn := range []string{":memory:", "file:other?mode=memory", "file::memory:"} {
		if err := resetPlaygroundState(root, "default", dsn); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{":memory:", "file:other?mode=memory", "other", "file::memory:"} {
		if got, err := os.ReadFile(name); err != nil || string(got) != "unrelated" {
			t.Errorf("changed %s: %q, %v", name, got, err)
		}
	}
}

func TestPlaygroundResetNestedDatabase(t *testing.T) {
	for _, tree := range []string{"workspaces/default", "cache"} {
		t.Run(tree, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, tree, "data", "saved.sqlite")
			writeTestFile(t, db, "saved")
			blocked := filepath.Join(root, "cache", "locked")
			writeTestFile(t, filepath.Join(blocked, "keep"), "blocked")
			if err := os.Chmod(blocked, 0555); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(blocked, 0700)
			if err := resetPlaygroundState(root, "default", db); err == nil {
				t.Fatal("reset succeeded with locked directory")
			}
			if got, err := os.ReadFile(db); err != nil || string(got) != "saved" {
				t.Errorf("database after failed reset: %q, %v", got, err)
			}
			if err := os.Chmod(blocked, 0700); err != nil {
				t.Fatal(err)
			}
			if err := resetPlaygroundState(root, "default", db); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{filepath.Dir(db), filepath.Join(root, "cache")} {
				if _, err := os.Stat(name); !os.IsNotExist(err) {
					t.Errorf("reset left %s: %v", filepath.Base(name), err)
				}
			}
		})
	}
}

func TestURIDrivePath(t *testing.T) {
	for _, tc := range []struct{ name, goos, want string }{
		{"/C:/data/team.db", "windows", "C:/data/team.db"},
		{"/c:/team.db", "windows", "c:/team.db"},
		{"/C:/data/team.db", "linux", "/C:/data/team.db"},
		{"/data/team.db", "windows", "/data/team.db"},
		{"C:/team.db", "windows", "C:/team.db"},
		{"/1:/team.db", "windows", "/1:/team.db"},
		{"/", "windows", "/"},
	} {
		if got := uriDrivePath(tc.name, tc.goos); got != tc.want {
			t.Errorf("uriDrivePath(%q, %s) = %q, want %q", tc.name, tc.goos, got, tc.want)
		}
	}
}
