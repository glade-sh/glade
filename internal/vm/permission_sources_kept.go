package vm

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unsafe"

	"github.com/glade-sh/glade/internal/storage"
)

// verifyPermissionSources scans the rows again for every kept answer. It goes
// with the checks of the kept describes, whose keys name these sets.
var verifyPermissionSources = verifyKeptDescribes

// permissionSourceObjects lists the objects scanPermissionSources reads.
var permissionSourceObjects = [...]string{
	"PermissionSetAssignment", "PermissionSet", "PermissionSetGroup",
	"PermissionSetGroupComponent", "MutingPermissionSet", "SessionPermSetActivation",
}

// keptPermissionSources is the last answer of scanPermissionSources. A describe
// asks for the permission sets of the user with every flag and every name it
// looks up, and each question read all assignments of the org.
type keptPermissionSources struct {
	key     permissionSourcesKey
	sources []permissionGrantSource
	// names is describePermissionCacheKey's text of the sets.
	names      string
	namesKnown bool
	// testMade reports an assignment the running test made. Without one the
	// answer is the same in every runAs block, and the key names none.
	testMade bool
}

// permissionSourcesKey holds everything the answer depends on: whose sets, the
// rows as they are, whether a job asks, which runs in no session, and which
// assignments of the running test are not in force yet (hidesTestAssignments).
// The state of an assignment on a date is not part of it, so an answer for
// active assignments only is never kept.
type permissionSourcesKey struct {
	user           string
	liveGroupsOnly bool
	job            bool
	hides          bool
	visible        unsafe.Pointer // of the map, which no code changes once it is set
	rows           [len(permissionSourceObjects)]rowsState
}

// rowsState names the rows of an object as they are. The token moves with every
// write through the store. The count shows a row put into the map or taken out
// of it beside the store, as some tests do.
type rowsState struct {
	token storage.RecordsToken
	count int
}

// rowsOf names the rows of an object. An object without rows has the zero name,
// whether the org holds it or not. It reports false for rows whose writes
// nothing counts.
func (vm *VM) rowsOf(object string) (rowsState, bool) {
	state := vm.Org.Objects[object]
	if len(state.Records) == 0 {
		return rowsState{}, true
	}
	token, counted := state.RecordsToken()
	return rowsState{token, len(state.Records)}, counted
}

func (vm *VM) permissionSourcesOf(userID string, liveGroupsOnly bool) *keptPermissionSources {
	key := permissionSourcesKey{user: userID, liveGroupsOnly: liveGroupsOnly, job: vm.outsideSession()}
	for i, object := range permissionSourceObjects {
		rows, counted := vm.rowsOf(object)
		if !counted {
			sources, testMade := vm.scanPermissionSources(userID, false, liveGroupsOnly)
			return &keptPermissionSources{sources: sources, testMade: testMade}
		}
		key.rows[i] = rows
	}
	kept := vm.permissionSources
	found := kept != nil && !kept.testMade && kept.key == key
	if !found {
		inBlock := key
		if vm.hidesTestAssignments(userID) {
			inBlock.hides, inBlock.visible = true, *(*unsafe.Pointer)(unsafe.Pointer(&vm.permAssignVisible))
		}
		if found = kept != nil && kept.testMade && kept.key == inBlock; !found {
			sources, testMade := vm.scanPermissionSources(userID, false, liveGroupsOnly)
			if testMade {
				key = inBlock
			}
			vm.permissionSources = &keptPermissionSources{key: key, sources: sources, testMade: testMade}
			return vm.permissionSources
		}
	}
	if verifyPermissionSources {
		vm.verifyKeptPermissionSources(kept)
	}
	return kept
}

// assignedPermissionSetNames is the sorted text of the sets a describe key holds.
func (vm *VM) assignedPermissionSetNames(userID string) string {
	if userID == "" || vm.Org == nil {
		return ""
	}
	held := vm.permissionSourcesOf(userID, false)
	if !held.namesKnown {
		ids := make([]string, 0, len(held.sources))
		for _, source := range held.sources {
			ids = append(ids, source.ID)
		}
		slices.Sort(ids)
		for i := range ids {
			ids[i] = strings.ToLower(strings.TrimSpace(ids[i]))
		}
		held.names, held.namesKnown = strings.Join(ids, ","), true
	}
	return held.names
}

func (vm *VM) verifyKeptPermissionSources(kept *keptPermissionSources) {
	count := func(sources []permissionGrantSource) map[string]int {
		counts := make(map[string]int, len(sources))
		for _, source := range sources {
			mutes := slices.Sorted(slices.Values(source.Mutes))
			counts[string(source.assignment)+" grants "+source.ID+" without "+strings.Join(mutes, " ")]++
		}
		return counts
	}
	again, testMade := vm.scanPermissionSources(kept.key.user, false, kept.key.liveGroupsOnly)
	if testMade != kept.testMade || !maps.Equal(count(kept.sources), count(again)) {
		panic(verificationFault(fmt.Sprintf("permission sets of %s: kept %v, the rows say %v", kept.key.user, kept.sources, again)))
	}
}
