package gladecli

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// devOrgOutcome is what a reload did to the org of the running server.
type devOrgOutcome struct {
	taken   bool // the org follows the project
	done    bool // and nothing is left for a later reload
	problem string
	binding storage.ProjectBinding
	// apexRows are the classes and triggers that the org has from the project.
	apexRows map[string]bool
}

// devMemoryOrg builds the org of a dev server without a database. The marks
// tell a later reload which rows the project owns.
func devMemoryOrg(index typesys.Index) storage.OrgState {
	org := apextest.OrgFromIndex(withRecordFiles(index.Project.Root, index))
	storage.MarkProjectMetadata(&org, org)
	markProjectFlowSources(&org)
	return org
}

// withRecordFiles names the file of every custom metadata record as its source
// unit. Two source projects can have records of one name, and each keeps its ID
// by its file. The path is relative to the project, whose folder a database is
// bound to.
func withRecordFiles(root string, index typesys.Index) typesys.Index {
	index.CustomMetadataRecords = slices.Clone(index.CustomMetadataRecords)
	for i, record := range index.CustomMetadataRecords {
		if record.SourceUnit != "" || record.File == "" {
			continue
		}
		path := record.File
		if relative, err := filepath.Rel(root, path); err == nil {
			path = relative
		}
		index.CustomMetadataRecords[i].SourceUnit = storage.ProjectMetadataSource + ":" + filepath.ToSlash(path)
	}
	return index
}

func memoryProjectBinding(root string, projectOrg storage.OrgState) storage.ProjectBinding {
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	return storage.ProjectBinding{
		ProjectRoot:       root,
		Namespace:         projectOrg.Namespace,
		ProjectFeatures:   append([]string{}, projectOrg.Features...),
		CustomAppCount:    len(projectOrg.Objects["CustomApplication"].Records),
		HasCustomAppCount: true,
	}
}

// orgRefresh prepares everything that needs no request to wait. The server
// calls the returned function between two requests.
func (r *devReloader) orgRefresh(state devProjectState, outcome *devOrgOutcome) (server.ProjectOrgRefresh, error) {
	p, index := state.source.Project, state.index
	root := p.Root
	if root == "" {
		root = r.root
	}
	if r.dbPath == "" {
		projectOrg := devMemoryOrg(index)
		fault, err := memoryFault(p, index, projectOrg)
		if err != nil {
			return nil, err
		}
		binding := memoryProjectBinding(root, projectOrg)
		return func(live server.ProjectOrg) (storage.OrgState, bool, error) {
			if err := r.checkFolder(root, live); err != nil {
				return storage.OrgState{}, false, err
			}
			if err := fault.blocks(live.Org, projectOrg); err != nil {
				*outcome = devOrgOutcome{problem: r.refreshProblem(err)}
				return storage.OrgState{}, false, nil
			}
			org, err := refreshMemoryOrg(root, p, index, r.binding, binding, live.Org, projectOrg, r.apexRows)
			if err != nil {
				*outcome = devOrgOutcome{problem: r.refreshProblem(err)}
				return storage.OrgState{}, false, nil
			}
			// Rows of removed classes wait for a project without errors.
			rows := storage.ProjectApexRows(projectOrg)
			if apexFault(index) {
				maps.Copy(rows, r.apexRows)
			}
			*outcome = devOrgOutcome{taken: true, done: !apexFault(index), binding: binding, apexRows: rows}
			return org, true, nil
		}, nil
	}
	projectOrg, fault, err := dbProjectOrg(root, p, index)
	if err != nil {
		return nil, errors.New(namedFault(p, err.Error()))
	}
	binding, err := bindDBProject(root, p, index, &projectOrg, fault)
	if err != nil {
		return nil, err
	}
	markProjectFlowSources(&projectOrg)
	return func(live server.ProjectOrg) (storage.OrgState, bool, error) {
		store, ok := live.Store.(*storage.SQLiteStore)
		if !ok {
			return storage.OrgState{}, false, nil
		}
		// Nothing of another project may run on these records.
		if err := r.checkFolder(root, live); err != nil {
			return storage.OrgState{}, false, err
		}
		if stored, bound, err := store.ProjectBinding(); err != nil {
			return storage.OrgState{}, false, err
		} else if bound && stored.ProjectRoot != "" && !sameCleanPath(stored.ProjectRoot, binding.ProjectRoot) {
			return storage.OrgState{}, false, dbProjectMismatchError(r.dbPath, root, stored)
		}
		if !boundProjectIdentityMatches(binding.ProjectRoot, live.Org) {
			return storage.OrgState{}, false, flowProjectIdentityError(r.dbPath)
		}
		if live.Unsaved != "" {
			*outcome = devOrgOutcome{problem: fmt.Sprintf("Objects, fields and labels of the last save are not loaded, because %s. Restart %s to load them. Records that are not saved are lost then.", live.Unsaved, r.command)}
			return storage.OrgState{}, false, nil
		}
		org, problem, usable := refreshLiveDB(store, r.dbPath, root, binding, projectOrg)
		*outcome = devOrgOutcome{taken: problem == nil, done: problem == nil}
		if problem != nil {
			outcome.problem = r.refreshProblem(problem)
		}
		return org, usable, nil
	}, nil
}

// refreshLiveDB reads the database again and brings it to the project, as a
// start does. After an error it returns the state that is saved now: another
// process can have saved since the server read it, and the next save of this
// server builds on that revision.
func refreshLiveDB(store *storage.SQLiteStore, path, root string, binding storage.ProjectBinding, projectOrg storage.OrgState) (_ storage.OrgState, problem error, usable bool) {
	org, stored, bound, err := store.LoadWithProjectBinding()
	if err != nil {
		return storage.OrgState{}, err, false
	}
	var opened openedDBProject
	org, err = refreshOpenedDB(store, path, root, org, projectOrg, stored, bound, binding, &opened, false)
	if err == nil {
		return org, opened.keptDefinitions, true
	}
	org, _, _, loadErr := store.LoadWithProjectBinding()
	return org, errors.Join(err, loadErr), loadErr == nil
}

// refreshMemoryOrg is refreshOpenedDB for an org without a database. A failed
// refresh leaves current as it was.
func refreshMemoryOrg(root string, p project.Project, index typesys.Index, stored, expected storage.ProjectBinding, current, projectOrg storage.OrgState, apexRows map[string]bool) (storage.OrgState, error) {
	current = current.Clone()
	// Rows in the recycle bin do not keep an object that the project gave up.
	for name, object := range current.Objects {
		if _, declared := projectOrg.Objects[name]; declared || storage.IsKnownStandardObject(name) || storage.IsFixturePlaceholderDefinition(object.Definition) {
			continue
		}
		live := false
		for _, row := range object.Records {
			live = live || !row.System.IsDeleted
		}
		if !live {
			storage.DeleteObject(&current, name)
		}
	}
	org, err := reconcileDBProjectBinding("", root, stored, expected, current, projectOrg, true, false, true)
	if err != nil {
		return storage.OrgState{}, err
	}
	org.CopySourceNamespaces(projectOrg)
	// The classes come first, so that their grants find them.
	if err := storage.SyncProjectApexRows(&org, projectOrg, apexRows, !apexFault(index)); err != nil {
		return storage.OrgState{}, err
	}
	if err := apextest.RefreshProjectSetup(&org, p, index); err != nil {
		return storage.OrgState{}, err
	}
	keep := func(storage.OrgState) error { return nil }
	return settleOpenedDB(keep, root, org, projectOrg, openedDBProject{}, nil)
}

// refreshProblem says what the server left out and how to get it.
func (r *devReloader) refreshProblem(err error) string {
	const left = "Objects, fields and labels of the last save are not loaded: "
	var lost destructiveSchemaRefresh
	if errors.As(err, &lost) {
		advice := "delete their records and save a metadata file again."
		if r.dbPath != "" {
			advice = "start " + r.command + " with a new database file."
		}
		return left + "the project no longer has objects that still have records: " + lost.objects() + ". Put them back, or " + advice
	}
	var fault *projectFault
	if errors.As(err, &fault) {
		return left + strings.TrimRight(fault.message, ".") + ". The last good version stays until you correct the file."
	}
	if r.dbPath != "" {
		return left + err.Error() + ". Correct this and save again, or restart " + r.command + "."
	}
	return left + err.Error() + ". Correct this and save again, or restart " + r.command + ". A restart drops the records entered since the start."
}
