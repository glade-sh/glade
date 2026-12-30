package vm

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unsafe"

	"github.com/glade-sh/glade/internal/storage"
)

// verifyPermissionSources scans the rows again for every kept answer. It goes
// with the checks of the kept describes, whose keys name these sets.
var verifyPermissionSources = verifyKeptDescribes

// permissionSourceObjects lists the objects storage.UserGrantsAt reads.
var permissionSourceObjects = [...]string{
	"PermissionSetAssignment", "PermissionSet", "PermissionSetGroup",
	"PermissionSetGroupComponent", "MutingPermissionSet", "SessionPermSetActivation",
}

// keptUserGrants is the last answer of storage.UserGrantsAt. A describe asks
// for the permission sets of the user with every flag and every name it looks
// up, and each question read all assignments of the org.
//
// Where a test made an assignment, for whomever, the key names the runAs block.
// Without one the answer is the same in every block.
type keptUserGrants struct {
	storage.UserGrants
	key userGrantsKey
	// names is assignedPermissionSetNames' text of the sets.
	names      string
	namesKnown bool
}

// userGrantsKey holds everything the answer depends on but the time: whose
// sets, the rows as they are, whether a test or a job asks, which runs in no
// session, and which assignments of the running test are not in force yet
// (hidesTestAssignments). UserGrants.HoldsAt answers for the time; only the key
// of a kept describe names the span too (describeGrantsOf).
type userGrantsKey struct {
	user    string
	job     bool
	inTest  bool
	hides   bool
	visible unsafe.Pointer // of the map, which no code changes once it is set
	rows    [len(permissionSourceObjects)]rowsState
	span    [2]int64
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

// grantClock is the clock that ends an assignment: that of the test, of the
// job or of the request.
func (vm *VM) grantClock() time.Time { return vm.fakeNow }

func (vm *VM) readUserGrants(userID string) storage.UserGrants {
	question := storage.UserGrantsQuestion{User: storage.ID(userID), Now: vm.grantClock, InTest: vm.testContext != nil, Waits: func(assignment storage.Record) bool {
		// Most sets lack the flag, which the VM keeps; only the others ask the sessions.
		return vm.permissionAssignmentRequiresActivation(assignment) &&
			(vm.outsideSession() || storage.PermissionAssignmentNeedsActivation(vm.Org, assignment))
	}}
	if vm.hidesTestAssignments(userID) {
		question.Hidden = func(assignment storage.Record) bool { return vm.hidesAssignment(assignment, userID) }
	}
	return *storage.UserGrantsAt(vm.Org, question)
}

// noUserGrants is the answer without a user. Its text is known, so nobody writes to it.
var noUserGrants = keptUserGrants{namesKnown: true}

// userGrants returns which permission sets count for the user now.
func (vm *VM) userGrants(userID string) *keptUserGrants {
	if userID == "" || vm.Org == nil {
		return &noUserGrants
	}
	key := userGrantsKey{user: userID, job: vm.outsideSession(), inTest: vm.testContext != nil}
	for i, object := range permissionSourceObjects {
		rows, counted := vm.rowsOf(object)
		if !counted {
			return &keptUserGrants{UserGrants: vm.readUserGrants(userID)}
		}
		key.rows[i] = rows
	}
	inBlock := func() userGrantsKey {
		key := key
		if vm.hidesTestAssignments(userID) {
			key.hides, key.visible = true, *(*unsafe.Pointer)(unsafe.Pointer(&vm.permAssignVisible))
		}
		return key
	}
	if kept := vm.permissionSources; kept != nil && kept.HoldsAt(vm.fakeNow) &&
		(!kept.TestMade && kept.key == key || kept.TestMade && kept.key == inBlock()) {
		if verifyPermissionSources {
			vm.verifyKeptUserGrants(kept)
		}
		return kept
	}
	read := &keptUserGrants{UserGrants: vm.readUserGrants(userID), key: key}
	if read.TestMade {
		read.key = inBlock()
	}
	vm.permissionSources = read
	return read
}

// assignedPermissionSetNames is the sorted text of the sets a describe key
// holds, each with what its group mutes.
func (vm *VM) assignedPermissionSetNames(userID string) string {
	held := vm.userGrants(userID)
	if !held.namesKnown {
		names := make([]string, 0, len(held.Sources))
		for _, source := range held.Sources {
			name := strings.ToLower(strings.TrimSpace(source.ID))
			for _, mute := range slices.Sorted(slices.Values(source.Mutes)) {
				name += "-" + strings.ToLower(mute)
			}
			names = append(names, name)
		}
		slices.Sort(names)
		held.names, held.namesKnown = strings.Join(names, ","), true
	}
	return held.names
}

func (vm *VM) verifyKeptUserGrants(kept *keptUserGrants) {
	count := func(sources []permissionGrantSource) map[string]int {
		counts := make(map[string]int, len(sources))
		for _, source := range sources {
			mutes := slices.Sorted(slices.Values(source.Mutes))
			counts[string(source.Assignment)+" grants "+source.ID+" without "+strings.Join(mutes, " ")]++
		}
		return counts
	}
	again := vm.readUserGrants(kept.key.user)
	if again.TestMade != kept.TestMade || again.Groups != kept.Groups || !maps.Equal(count(kept.Sources), count(again.Sources)) {
		panic(verificationFault(fmt.Sprintf("permission sets of %s: kept %v, the rows say %v", kept.key.user, kept.Sources, again.Sources)))
	}
}
