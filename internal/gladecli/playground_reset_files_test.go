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

func TestPlaygroundResetMemoryVFS(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, dsn := range []string{"file:org.sqlite?vfs=memdb", "org.sqlite?vfs=memdb", "file:org.sqlite?cache=private&vfs=mem%64b"} {
		writeTestFile(t, "org.sqlite", "saved")
		if err := resetPlaygroundState(root, "default", dsn); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile("org.sqlite"); err != nil || string(got) != "saved" {
			t.Errorf("%s changed disk file: %q, %v", dsn, got, err)
		}
	}
}

func TestPlaygroundResetKeepsDatabaseOnParentFailure(t *testing.T) {
	for _, tree := range []string{"cache", "workspaces/default"} {
		t.Run(tree, func(t *testing.T) {
			root := t.TempDir()
			parent := filepath.Join(root, tree)
			db := filepath.Join(parent, "data", "sub", "saved.sqlite")
			writeTestFile(t, db, "saved")
			if err := os.Chmod(parent, 0555); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(parent, 0700)
			if err := resetPlaygroundState(root, "default", db); err == nil {
				t.Fatal("reset succeeded with an unwritable ancestor")
			}
			if got, err := os.ReadFile(db); err != nil || string(got) != "saved" {
				t.Fatalf("database after parent cleanup failed: %q, %v", got, err)
			}
			if err := os.Chmod(parent, 0700); err != nil {
				t.Fatal(err)
			}
			if err := resetPlaygroundState(root, "default", db); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(parent, "data")); !os.IsNotExist(err) {
				t.Fatalf("data after reset: %v", err)
			}
		})
	}
}

func TestPlaygroundResetChecksAllScratchFiles(t *testing.T) {
	for _, tree := range []string{"workspaces/default", "cache/nested"} {
		t.Run(tree, func(t *testing.T) {
			root := t.TempDir()
			peer := filepath.Join(root, tree, "peer")
			if err := os.MkdirAll(filepath.Dir(peer), 0700); err != nil {
				t.Fatal(err)
			}
			store, err := storage.OpenSQLite(peer)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			args := []string{"playground", "--reset-on-start", "--once", "--data-root", root}
			db := filepath.Join(root, "other.sqlite")
			if tree == "workspaces/default" {
				args = append(args, "--no-db")
			} else {
				args = append(args, "--db", db)
			}
			workspace := filepath.Join(root, "workspaces", "default", "prior.apex")
			cache := filepath.Join(root, "cache", "earlier.json")
			for _, file := range []string{db, workspace, cache} {
				writeTestFile(t, file, "keep")
			}
			reset := func() ([]byte, error) {
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCommandJSONStdoutPipeHelper$", "--")
				cmd.Args = append(cmd.Args, args...)
				cmd.Env = append(os.Environ(), "GLADE_TEST_JSON_STDOUT_PIPE=1")
				return cmd.CombinedOutput()
			}
			before, err := os.ReadFile(peer)
			if err != nil || len(before) == 0 {
				t.Fatalf("read peer: %v", err)
			}
			if out, err := reset(); err == nil || !bytes.Contains(out, []byte("in use")) {
				t.Errorf("reset with open peer: %v, %s", err, out)
			}
			for file, want := range map[string]string{peer: string(before), workspace: "keep", cache: "keep", db: "keep"} {
				if got, err := os.ReadFile(file); err != nil || string(got) != want {
					t.Errorf("changed %s: %v", filepath.Base(file), err)
				}
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if out, err := reset(); err != nil {
				t.Fatalf("reset after close: %v, %s", err, out)
			}
			if _, err := os.Stat(peer); !os.IsNotExist(err) {
				t.Errorf("closed peer remains: %v", err)
			}
		})
	}
}

func TestPlaygroundResetAfterFreshWrite(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, "fresh.sqlite")
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"db", "reset", "--db", db}, &stdout, &stderr); code != 0 {
		t.Fatalf("db reset: %d, %s", code, stderr.String())
	}
	if info, err := os.Stat(db); err != nil || info.Size() == 0 {
		t.Fatalf("fresh database: %v", err)
	}
	if err := resetPlaygroundState(root, "default", db); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatalf("database after reset: %v", err)
	}
}

func TestOpenDBStoreMemoryVFSLeavesNoFile(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, dsn := range []string{"file:session?vfs=memdb", "session?vfs=memdb"} {
		store, _, err := openDBStore(nil, dsn, writeDBPermissionsProject(t))
		if err != nil {
			t.Errorf("open %s: %v", dsn, err)
			continue
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat("session"); !os.IsNotExist(err) {
			t.Errorf("disk file for %s: %v", dsn, err)
		}
	}
}

func TestPlaygroundResetClosedAliases(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, "saved.sqlite")
	alias := filepath.Join(root, "cache", "copy")
	writeTestFile(t, db, "saved")
	if err := os.MkdirAll(filepath.Dir(alias), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(db, alias); err != nil {
		t.Fatal(err)
	}
	if err := resetPlaygroundState(root, "default", db); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{db, alias} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Errorf("alias remains: %v", err)
		}
	}
}

func TestPlaygroundResetReadOnlyURI(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, dsn := range []string{
		"file:org.sqlite?mode=ro",
		"file:org%2esqlite?cache=private&mode=r%6f#view",
		"file:org.sqlite?immutable=1",
	} {
		t.Run(dsn, func(t *testing.T) {
			writeTestFile(t, "org.sqlite", "saved")
			prior := filepath.Join(root, "cache", "prior.json")
			writeTestFile(t, prior, "scratch")
			if out, err := runScratchReset(t, root, dsn); err != nil {
				t.Fatalf("reset: %v, %s", err, out)
			}
			if got, err := os.ReadFile("org.sqlite"); err != nil || string(got) != "saved" {
				t.Errorf("read-only database after reset: %q, %v", got, err)
			}
			if _, err := os.Stat(prior); !os.IsNotExist(err) {
				t.Errorf("cache after reset: %v", err)
			}
		})
	}
}

func TestPlaygroundResetLinkToScratchDatabase(t *testing.T) {
	for _, tree := range []string{"workspaces/default", "cache/data"} {
		t.Run(tree, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(root, tree, "org.sqlite")
			if err := os.MkdirAll(filepath.Dir(db), 0700); err != nil {
				t.Fatal(err)
			}
			store, err := storage.OpenSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			link := filepath.Join(root, "alias.sqlite")
			if err := os.Symlink(db, link); err != nil {
				t.Fatal(err)
			}
			if out, err := runScratchReset(t, root, link); err == nil || !bytes.Contains(out, []byte("in use")) {
				t.Fatalf("reset with open target: %v, %s", err, out)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if out, err := runScratchReset(t, root, link); err != nil {
				t.Fatalf("reset after close: %v, %s", err, out)
			}
			for _, path := range []string{db, link} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Errorf("entry after reset: %v", err)
				}
			}
		})
	}
}
