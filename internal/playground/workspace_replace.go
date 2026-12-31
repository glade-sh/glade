package playground

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// workspaceReplacement holds the files of a managed workspace that new ones
// took the place of, until commit removes them or undo brings them back.
type workspaceReplacement struct {
	workspace *Workspace
	parent    *os.Root // holds the workspace and the stage
	stage     string
	moved     [][2]string // renames done, in order
	exampleID string
	versions  map[string]int
	readOnly  map[string]bool
}

// replaceFiles puts files in the place of everything in the workspace. The new
// files are complete before the first old one moves, and after an error the
// workspace is as it was.
func (w *Workspace) replaceFiles(sourceID string, files map[string]string, readOnly bool) (_ *workspaceReplacement, err error) {
	if !w.Managed {
		return nil, errors.New("playground projects can only be loaded into the managed scratch workspace")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if strings.TrimSpace(w.Root) == "" {
		return nil, errors.New("workspace root is required")
	}
	workspace, err := w.openManagedRoot()
	if err != nil {
		return nil, err
	}
	defer workspace.Close()
	data, err := os.OpenRoot(w.DataRoot)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	parent, err := openVerifiedDirectory(data, "workspaces")
	if err != nil {
		return nil, err
	}
	r := &workspaceReplacement{
		workspace: w, parent: parent, stage: ".glade-load-" + rand.Text(),
		exampleID: w.ExampleID, versions: w.versions, readOnly: w.readOnly,
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, r.undoLocked())
		}
	}()
	versions, locked, err := r.stageFiles(files, readOnly)
	if err != nil {
		return nil, err
	}
	if err := checkScratch(workspace); err != nil {
		return nil, err
	}
	for _, step := range [][2]string{{w.ID, r.stage + "/old"}, {r.stage + "/new", w.ID}} {
		if err := r.moveEntries(step[0], step[1]); err != nil {
			return nil, err
		}
	}
	w.versions, w.readOnly, w.ExampleID = versions, locked, sourceID
	return r, nil
}

func (r *workspaceReplacement) stageFiles(files map[string]string, readOnly bool) (versions map[string]int, locked map[string]bool, err error) {
	for _, dir := range []string{r.stage, r.stage + "/old", r.stage + "/new"} {
		if err := r.parent.Mkdir(dir, 0o755); err != nil {
			return nil, nil, err
		}
	}
	root, err := r.parent.OpenRoot(r.stage + "/new")
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	versions, locked = make(map[string]int), make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		rel, err := normalizedWorkspacePath(name)
		if err != nil {
			return nil, nil, err
		}
		if err := root.MkdirAll(filepath.ToSlash(filepath.Dir(rel)), 0o755); err != nil {
			return nil, nil, err
		}
		if err := root.WriteFile(rel, []byte(files[name]), 0o644); err != nil {
			return nil, nil, err
		}
		versions[rel] = 1
		if readOnly && isProjectReferenceReadOnlyPath(rel) {
			locked[rel] = true
		}
	}
	if len(locked) == 0 {
		return versions, locked, nil
	}
	data, err := readOnlyManifest(locked)
	if err != nil {
		return nil, nil, err
	}
	return versions, locked, root.WriteFile(readOnlyManifestFile, data, 0o644)
}

func readOnlyManifest(readOnly map[string]bool) ([]byte, error) {
	data, err := json.MarshalIndent(slices.Sorted(maps.Keys(readOnly)), "", "  ")
	return append(data, '\n'), err
}

func (r *workspaceReplacement) moveEntries(from, to string) error {
	entries, err := fs.ReadDir(r.parent.FS(), from)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		move := [2]string{from + "/" + entry.Name(), to + "/" + entry.Name()}
		if err := r.parent.Rename(move[0], move[1]); err != nil {
			return err
		}
		r.moved = append(r.moved, move)
	}
	return nil
}

// undo brings the earlier files back.
func (r *workspaceReplacement) undo() error {
	r.workspace.mu.Lock()
	defer r.workspace.mu.Unlock()
	return r.undoLocked()
}

func (r *workspaceReplacement) undoLocked() error {
	defer r.parent.Close()
	var failed error
	for _, move := range slices.Backward(r.moved) {
		failed = errors.Join(failed, r.parent.Rename(move[1], move[0]))
	}
	if failed != nil {
		// Never remove the stage now: it holds files of the user.
		return fmt.Errorf("earlier workspace files are kept in %s: %w", filepath.Join(r.parent.Name(), r.stage, "old"), failed)
	}
	r.workspace.ExampleID, r.workspace.versions, r.workspace.readOnly = r.exampleID, r.versions, r.readOnly
	return r.parent.RemoveAll(r.stage)
}

// commit removes the earlier files. It leaves out a database that a program
// has opened since they were checked.
func (r *workspaceReplacement) commit() error {
	defer r.parent.Close()
	old, err := r.parent.OpenRoot(r.stage + "/old")
	if err != nil {
		return err
	}
	err = ClearScratch(nil, old, "")
	if err := errors.Join(err, old.Close()); err != nil {
		return err
	}
	return r.parent.RemoveAll(r.stage)
}
