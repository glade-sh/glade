package vm

// What was refused for missing rights, kept so that a failed test can say which
// right and for whom (package permhint). Nothing here changes what Apex sees.
// A refusal keeps only the check that refused, its inputs and the state that it
// ran in. What was missing is worked out when a failure is reported, so a test
// that expects a refusal and passes never pays for the search.
//
// The search (missingRights) runs the check again and lets it take a grant for
// given until it passes. A refusal that the check does not repeat, or that no
// grant would lift, is left without advice.

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/permhint"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

const (
	// maxRefusals bounds the refusals kept for one test.
	maxRefusals = 40
	// maxProbedRights bounds the rights that one refusal is searched for.
	maxProbedRights = 100
)

type permissionRefusal struct {
	// explain works out who lacked what. It returns no rights when it cannot
	// show that they would lift the refusal.
	explain func(live *VM) (permhint.User, []permhint.Refused)
	// refs has the Ref of the exception that this refusal raised and of those
	// made from it. A refused row gets its exception from the statement, so
	// its first Ref comes with the catch.
	refs []uint64
	// texts are parts of the message of that exception. A refusal that raised
	// none (a stripped field, a false isAccessible) has none.
	texts []string
	// caught says that an Apex catch clause took the exception.
	caught bool
	// userID and right name a describe that answered false.
	userID string
	right  permhint.Right
}

type permissionTrail struct {
	refusals []permissionRefusal
}

// rightsProbe lets the checks that refused run again under assumed grants.
type rightsProbe struct {
	granted map[permissionCheckKey]bool
	denied  []permissionCheckKey
}

func probeKey(object, field, method string) permissionCheckKey {
	return permissionCheckKey{object: strings.ToLower(object), field: strings.ToLower(field), method: method}
}

// assumesGrant stands where a check looks at the assigned permission sets, and
// answers like a set with the grant. What a check decides without the sets
// stays as it is, so a refusal that no set could lift is never explained.
func (vm *VM) assumesGrant(object, field, method string) bool {
	return vm != nil && vm.rightsProbe != nil && vm.rightsProbe.granted[probeKey(object, field, method)]
}

// asked notes the answer no of a permission check during the search.
func (vm *VM) asked(allowed bool, object, field, method string) bool {
	if !allowed && vm != nil && vm.rightsProbe != nil {
		vm.rightsProbe.denied = append(vm.rightsProbe.denied, probeKey(object, field, method))
	}
	return allowed
}

// missingRights returns the rights without which refused reports a refusal and
// with which it reports none; no right in needed can be left out. considered
// has every right that refused asked for in vain. needed is empty when refused
// does not repeat the refusal or grants do not lift it. refused may only read.
func (vm *VM) missingRights(refused func() bool) (needed, considered []permissionCheckKey) {
	probe := &rightsProbe{granted: make(map[permissionCheckKey]bool)}
	vm.rightsProbe = probe
	defer func() { vm.rightsProbe = nil }()
	ask := func() bool {
		vm.permissionChecks, vm.recordAccess = nil, nil // Kept answers would hide the check.
		probe.denied = probe.denied[:0]
		return refused()
	}
	for ask() {
		before := len(considered)
		for _, key := range probe.denied {
			if !probe.granted[key] {
				probe.granted[key] = true
				considered = append(considered, key)
			}
		}
		if len(considered) == before || len(considered) > maxProbedRights {
			return nil, nil
		}
	}
	// A check can ask for rights that it does not need. The later ones go first:
	// the first is the one that the operation names.
	needed = slices.Clone(considered)
	for i := len(needed) - 1; i >= 0 && len(needed) > 1; i-- {
		key := needed[i]
		delete(probe.granted, key)
		if ask() {
			probe.granted[key] = true
		} else {
			needed = slices.Delete(needed, i, i+1)
		}
	}
	return needed, considered
}

// rightsOf words the keys. It returns nothing when no grant could give one of
// them, since the others would not help.
func (vm *VM) rightsOf(keys []permissionCheckKey, source string) []permhint.Right {
	var rights []permhint.Right
	for _, key := range keys {
		right := permhint.Right{Object: key.object, Source: source}
		if object, ok := vm.resolveObjectName(key.object); ok {
			right.Object = object
		}
		switch key.method {
		case "isAccessible":
			right.Access = permhint.Read
		case "isCreateable":
			right.Access = permhint.Create
		case "isUpdateable":
			right.Access = permhint.Edit
		case "isDeletable":
			right.Access = permhint.Delete
		default:
			return nil
		}
		if key.field != "" {
			_, field, ok := vm.sObjectFieldDefinition(right.Object, key.field)
			if !ok || !storage.FieldFlagValue(field.Permissionable, true) || right.Access != permhint.Read && !fieldTakesWrites(field, right.Access) {
				return nil
			}
			right.Field = field.APIName
			if right.Access == permhint.Create {
				// A field has no create right: setting it takes edit access.
				right.Access = permhint.Edit
			}
		} else if strings.EqualFold(right.Object, "Organization") || strings.EqualFold(right.Object, "Profile") {
			// Neither has object permissions.
			if right.UserPermission = vm.opensWithUserPermission(right); !right.UserPermission {
				return nil
			}
		}
		if !slices.Contains(rights, right) {
			rights = append(rights, right)
		}
	}
	return rights
}

// fieldTakesWrites reports whether any right could make the field writable: a
// describe of a system or calculated field answers false for every user.
func fieldTakesWrites(field storage.Field, access permhint.Access) bool {
	if isSObjectSystemField(field.APIName) {
		return false
	}
	if access == permhint.Create {
		return storage.FieldFlagValue(field.Createable, true)
	}
	return storage.FieldFlagValue(field.Updateable, true)
}

// opensWithUserPermission reports the objects that a custom profile reads once
// its user holds View Setup and Configuration (profileObjectDefault).
func (vm *VM) opensWithUserPermission(right permhint.Right) bool {
	user := vm.permissionHolder()
	return right.Access == permhint.Read && !storage.IsSeededProfile(vm.currentUserProfileName(user)) && vm.profileHasLicense(stringField(user, "ProfileId"), "Salesforce") &&
		!vm.currentUserHasAnyPermission("PermissionsViewSetup")
}

func (vm *VM) refusedUser() permhint.User {
	value := vm.fieldPermissionPrincipal()
	id := stringField(value, "Id")
	user := permhint.User{Name: stringField(value, "Username"), Profile: vm.currentUserProfileName(value)}
	if user.Name == "" && id != "" {
		if _, record, ok := storage.LookupRecordByID(vm.Org.Objects["User"].Records, storage.ID(id)); ok {
			user.Name = record.Fields["Username"].String
		}
	}
	for _, source := range vm.assignedPermissionSources(id) {
		_, record, ok := storage.LookupRecordByID(vm.Org.Objects["PermissionSet"].Records, storage.ID(source.ID))
		if !ok || record.Fields["IsOwnedByProfile"].Boolean {
			continue
		}
		if name := record.Fields["Name"].String; name != "" && !slices.Contains(user.PermissionSets, name) {
			user.PermissionSets = append(user.PermissionSets, name)
		}
	}
	slices.Sort(user.PermissionSets)
	return user
}

// grantTables hold the grants that the checks read.
var grantTables = [...]string{"ObjectPermissions", "FieldPermissions", "PermissionSet", "SetupEntityAccess", "Profile"}

// grantRows names the content of grantTables. It reports false for rows whose
// writes nothing counts.
func (vm *VM) grantRows() (rows [len(grantTables)]rowsState, counted bool) {
	for i, table := range grantTables {
		if rows[i], counted = vm.rowsOf(table); !counted {
			return rows, false
		}
	}
	return rows, true
}

// explainLater keeps the state that the refused check ran in: the user, the
// running code and its modes. The records stay those of the org. If the grants
// or the user's assignments have changed when the explanation is asked for, the
// check could only tell what is missing now, so there is no explanation.
func (vm *VM) explainLater(find func(then *VM) []permhint.Right) func(live *VM) (permhint.User, []permhint.Refused) {
	then := new(VM)
	// Any field may decide a check, so all are taken. The copy runs only after
	// the test has ended and never holds the locks.
	reflect.ValueOf(then).Elem().Set(reflect.ValueOf(vm).Elem())
	then.staticValueRefsMu = sync.Mutex{}
	then.permissionTrail, then.permissionChecks, then.recordAccess, then.caseShares, then.runAsFieldReads = nil, nil, nil, nil, nil
	if vm.testContext != nil {
		context := *vm.testContext
		then.testContext = &context
	}
	then.callStack = slices.Clone(vm.callStack)
	assigned := func() []permissionGrantSource {
		return then.assignedPermissionSources(stringField(then.fieldPermissionPrincipal(), "Id"))
	}
	// Not every assignment that a test makes is in force in the running block.
	made := func() []permissionGrantSource {
		defer func(all bool) { then.permAssignAll = all }(then.permAssignAll)
		then.permAssignAll = true
		return assigned()
	}
	rows, counted := then.grantRows()
	sources := assigned()
	return func(live *VM) (user permhint.User, refused []permhint.Refused) {
		then.Org = live.Org
		if now, ok := then.grantRows(); !counted || !ok || now != rows || !sameSources(assigned(), sources) || !sameSources(made(), sources) {
			return user, nil
		}
		rights := find(then)
		if len(rights) == 0 {
			return user, nil
		}
		user = then.refusedUser()
		for i, right := range rights {
			refused = append(refused, permhint.Refused{Right: right})
			if i < permhint.MaxRights {
				then.findGrantors(&refused[i], user)
			}
		}
		return user, refused
	}
}

// sameSources compares two lists, which come in the order of a map.
func sameSources(a, b []permissionGrantSource) bool {
	names := func(sources []permissionGrantSource) []string {
		var names []string
		for _, source := range sources {
			mutes := slices.Sorted(slices.Values(source.Mutes))
			names = append(names, source.ID+" "+strings.Join(mutes, " "))
		}
		slices.Sort(names)
		return names
	}
	return slices.Equal(names(a), names(b))
}

// keepRefusal adds a refusal to the trail.
func (vm *VM) keepRefusal(refusal permissionRefusal, find func(then *VM) []permhint.Right) {
	if vm.permissionTrail == nil {
		vm.permissionTrail = &permissionTrail{}
	}
	trail := vm.permissionTrail
	if len(trail.refusals) >= maxRefusals {
		if len(refusal.texts) == 0 {
			return
		}
		// The refusal that ends the test is the last one: keep it, and drop
		// what ended nothing.
		at := max(0, slices.IndexFunc(trail.refusals, func(r permissionRefusal) bool { return len(r.texts) == 0 || r.caught }))
		trail.refusals = slices.Delete(trail.refusals, at, at+1)
	}
	refusal.explain = vm.explainLater(find)
	trail.refusals = append(trail.refusals, refusal)
}

// skipsQuietRefusal reports a refusal without an exception that would add
// nothing: the list is full or has the describe already.
func (vm *VM) skipsQuietRefusal(right permhint.Right, userID string) bool {
	if vm.Org == nil || vm.rightsProbe != nil {
		return true
	}
	if vm.permissionTrail == nil {
		return false
	}
	return len(vm.permissionTrail.refusals) >= maxRefusals || userID != "" &&
		slices.ContainsFunc(vm.permissionTrail.refusals, func(r permissionRefusal) bool { return r.userID == userID && r.right == right })
}

// noteCaught marks the refusal whose exception an Apex catch clause takes. It
// explains a later failure only if that is the same exception.
func (vm *VM) noteCaught(exception Value) {
	if vm.permissionTrail == nil {
		return
	}
	refusals := vm.permissionTrail.refusals
	for i := range refusals {
		if slices.Contains(refusals[i].refs, exception.Ref) {
			refusals[i].caught = true
			return
		}
	}
	// The exception of a statement, or one that carries another: that of the
	// last refusal still on its way.
	message := exception.Fields["message"].Text
	for i := len(refusals) - 1; i >= 0; i-- {
		if !refusals[i].caught && refusals[i].carriedBy(message) {
			refusals[i].caught, refusals[i].refs = true, append(refusals[i].refs, exception.Ref)
			return
		}
	}
}

func (r permissionRefusal) raised(message string) bool {
	return slices.ContainsFunc(r.texts, func(text string) bool { return strings.Contains(message, text) })
}

// carriedBy reports the message of an exception made from this refusal. An
// exception of its own with the same message is that of another refusal.
func (r permissionRefusal) carriedBy(message string) bool {
	return r.raised(message) && (len(r.refs) == 0 || message != r.texts[0])
}

// exceptionRefs lists the exception and its causes.
func exceptionRefs(exception Value) []uint64 {
	var refs []uint64
	for exception.Kind == ValueObject && exception.Ref != 0 && !slices.Contains(refs, exception.Ref) {
		refs = append(refs, exception.Ref)
		exception = exception.Fields["__cause"]
	}
	return refs
}

// PermissionHint returns what explains a failure, to be worded by
// permhint.Text: the refusal that raised the failure's exception or its cause,
// else the last one that an exception carries and no Apex caught. If there is
// none, the report has the refusals that may be related.
func (vm *VM) PermissionHint(err error) permhint.Report {
	if vm == nil || vm.Org == nil || vm.permissionTrail == nil || err == nil {
		return permhint.Report{}
	}
	failure := thrownText(err)
	var refs []uint64
	var runtimeErr *RuntimeError
	var thrown *apexThrowError
	if errors.As(err, &runtimeErr) {
		refs = runtimeErr.exceptionRefs
		if runtimeErr.exceptionMessage != nil {
			failure = *runtimeErr.exceptionMessage
		}
	} else if errors.As(err, &thrown) {
		refs = exceptionRefs(thrown.value)
	}
	refusals := vm.permissionTrail.refusals
	last := func(match func(permissionRefusal) bool) []permissionRefusal {
		for i := len(refusals) - 1; i >= 0; i-- {
			if match(refusals[i]) {
				return refusals[i : i+1]
			}
		}
		return nil
	}
	picked := last(func(r permissionRefusal) bool {
		return slices.ContainsFunc(r.refs, func(ref uint64) bool { return slices.Contains(refs, ref) })
	})
	if picked == nil {
		picked = last(func(r permissionRefusal) bool { return !r.caught && r.carriedBy(failure) })
	}
	report := permhint.Report{Quiet: picked == nil}
	if picked == nil {
		// The failure repeats the text of a refusal that Apex caught.
		picked = last(func(r permissionRefusal) bool { return r.raised(failure) })
	}
	if picked == nil {
		for _, refusal := range refusals {
			if len(refusal.texts) == 0 {
				picked = append(picked, refusal)
			}
		}
	}
	for _, refusal := range picked {
		user, rights := refusal.explain(vm)
		if len(rights) == 0 {
			continue
		}
		at := slices.IndexFunc(report.Groups, func(group permhint.Group) bool {
			return group.User.Name == user.Name && group.User.Profile == user.Profile && slices.Equal(group.User.PermissionSets, user.PermissionSets)
		})
		if at < 0 {
			at = len(report.Groups)
			report.Groups = append(report.Groups, permhint.Group{User: user})
		}
		group := &report.Groups[at]
		for _, right := range rights {
			if !slices.ContainsFunc(group.Rights, func(known permhint.Refused) bool { return known.Right == right.Right }) {
				group.Rights = append(group.Rights, right)
			}
		}
	}
	return report
}

// findGrantors looks for the right in the permission rows of the org, with the
// match that enforcement uses. The org has the metadata the test ran with.
func (vm *VM) findGrantors(right *permhint.Refused, user permhint.User) {
	if vm.Org == nil || right.UserPermission {
		return
	}
	method := objectMethod(right.Access)
	var allData []string
	if right.Field == "" && right.RecordID == "" {
		allData = vm.allDataPermissions(right.Object, method)
	}
	var entity []storage.ID
	if canonical, ok := vm.resolveObjectName(right.Object); ok && right.Field == "" && right.RecordID == "" && right.Access == permhint.Read {
		entity = vm.customEntityParents(canonical)
	}
	grants := func(id string) bool {
		switch {
		case right.Field != "":
			allowed, _ := vm.explicitFieldPermission(id, right.Object, right.Field, method)
			return allowed
		case right.RecordID != "":
			all, _ := vm.explicitObjectPermissionField(id, right.Object, "PermissionsModifyAllRecords")
			if !all && right.Access == permhint.Read {
				all, _ = vm.explicitObjectPermissionField(id, right.Object, "PermissionsViewAllRecords")
			}
			return all
		}
		allowed, _ := vm.explicitObjectPermission(id, right.Object, method)
		return allowed || len(allData) != 0 && vm.recordHasAnyBooleanPermission("PermissionSet", id, allData...) || slices.ContainsFunc(entity, func(parent storage.ID) bool { return storage.IDsEqual(parent, storage.ID(id)) })
	}
	for id, record := range vm.Org.Objects["PermissionSet"].Records {
		if record.System.IsDeleted || !grants(string(id)) {
			continue
		}
		if !record.Fields["IsOwnedByProfile"].Boolean {
			name := record.Fields["Name"].String
			if slices.Contains(user.PermissionSets, name) {
				name += " (already assigned)"
			}
			right.PermissionSets = append(right.PermissionSets, name)
			continue
		}
		profile, _ := record.GetField("ProfileId")
		if _, owner, ok := storage.LookupRecordByID(vm.Org.Objects["Profile"].Records, storage.ID(storageValueIDText(profile))); ok {
			if name := owner.Fields["Name"].String; storage.IsSeededProfile(name) {
				right.StandardProfiles = append(right.StandardProfiles, name)
			} else {
				right.Profiles = append(right.Profiles, name)
			}
		}
	}
	// Some standard profiles have a grant for nearly everything.
	if len(right.PermissionSets)+len(right.Profiles) > 0 {
		right.StandardProfiles = nil
	}
	slices.Sort(right.StandardProfiles)
	slices.Sort(right.PermissionSets)
	slices.Sort(right.Profiles)
}

func objectMethod(access permhint.Access) string {
	switch access {
	case permhint.Create:
		return "isCreateable"
	case permhint.Edit:
		return "isUpdateable"
	case permhint.Delete:
		return "isDeletable"
	}
	return "isAccessible"
}

func thrownText(err error) string {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		return thrown.value.Fields["message"].Text
	}
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.Message
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

// refusedFields is the text of the rows of a DML exception: it names the
// fields, which the message of the exception leaves out.
func refusedFields(err error) string {
	var thrown *apexThrowError
	if !errors.As(err, &thrown) {
		return ""
	}
	var names strings.Builder
	details := thrown.value.Fields["__dmlErrors"]
	if details.Kind != ValueList {
		return ""
	}
	for _, detail := range details.Coll.GetList() {
		names.WriteString(detail.Fields["message"].Text)
	}
	return names.String()
}

// noteThrown keeps a refusal that raised err. check is what raised it, and
// must raise the same again to count. narrow, if any, settles which of the
// rights that the check asked for the operation needs.
func (vm *VM) noteThrown(source string, err error, check func(then *VM) error, narrow func(needed, considered []permissionCheckKey) []permissionCheckKey) {
	if vm.Org == nil || vm.rightsProbe != nil {
		return
	}
	refusal := permissionRefusal{texts: []string{thrownText(err)}}
	if refusal.texts[0] == "" {
		return
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		refusal.refs = []uint64{thrown.value.Ref}
	}
	vm.keepRefusal(refusal, func(then *VM) []permhint.Right {
		first := true
		needed, considered := then.missingRights(func() bool {
			repeated := check(then)
			if first {
				first = false
				if repeated == nil || thrownText(repeated) != refusal.texts[0] || refusedFields(repeated) != refusedFields(err) {
					return false
				}
			}
			return repeated != nil
		})
		if narrow != nil {
			needed = narrow(needed, considered)
		}
		return then.rightsOf(needed, source)
	})
}

// noteRows keeps the refusal of the rows of a partial save. check is what
// refused them.
func (vm *VM) noteRows(source string, results []dml.Result, check func(then *VM) []dml.Result, narrow func(needed, considered []permissionCheckKey) []permissionCheckKey) {
	if vm.skipsQuietRefusal(permhint.Right{}, "") {
		return
	}
	at, text := firstFailure(results)
	vm.keepRefusal(permissionRefusal{}, func(then *VM) []permhint.Right {
		first := true
		needed, considered := then.missingRights(func() bool {
			row, repeated := firstFailure(check(then))
			if first {
				first = false
				return row == at && repeated == text
			}
			return repeated != ""
		})
		if narrow != nil {
			needed = narrow(needed, considered)
		}
		return then.rightsOf(needed, source)
	})
}

func firstFailure(results []dml.Result) (int, string) {
	for i, result := range results {
		if !result.Success && result.Error != "" {
			return i, result.Error
		}
	}
	return -1, ""
}

// upsertRight settles a check that either Create or Edit would pass. The save
// of an existing record needs Edit. Whether a record without an Id exists is
// not known here, so there is no advice for it.
func upsertRight(op string, value Value) func(needed, considered []permissionCheckKey) []permissionCheckKey {
	if op != "upsert" {
		return nil
	}
	return func(needed, considered []permissionCheckKey) []permissionCheckKey {
		for i, key := range needed {
			other := key
			switch key.method {
			case "isCreateable":
				other.method = "isUpdateable"
			case "isUpdateable":
				other.method = "isCreateable"
			default:
				continue
			}
			if key.field != "" || !slices.Contains(considered, other) || slices.Contains(needed, other) {
				continue
			}
			if slices.ContainsFunc(dmlAccessRecords(value), func(record Value) bool { return sObjectIDFromFields(record.Fields) == "" }) {
				return nil
			}
			needed[i].method = "isUpdateable"
		}
		return needed
	}
}

// The functions below make the check to repeat. They are apart from their
// callers so that a save or query without a refusal allocates nothing.

func (vm *VM) noteDefaultRunAsDML(op string, value Value, err error) {
	vm.noteThrown("DML "+op, err, func(then *VM) error { return then.defaultRunAsDMLDenialUnnoted(op, value) }, upsertRight(op, value))
}

func (vm *VM) noteExplicitRunAsDML(op string, value Value, legacyUndeleteInput bool, err error) {
	vm.noteThrown("DML "+op+" in user mode", err, func(then *VM) error {
		return then.explicitRunAsObjectDMLDenialUnnoted(op, value, legacyUndeleteInput)
	}, upsertRight(op, value))
}

func (vm *VM) noteDatabaseAccess(op string, value, accessLevel Value, explicitAllOrNoneIDList bool, err error) {
	vm.noteThrown("DML "+op+" in user mode", err, func(then *VM) error {
		return then.databaseAccessLevelDenialUnnoted(op, value, accessLevel, explicitAllOrNoneIDList)
	}, upsertRight(op, value))
}

func (vm *VM) noteUserModeDML(op string, value, accessLevel Value, deferFieldRows, fieldErrorAtZero bool, refused []dml.Result, externalKey []string, err error) {
	vm.noteThrown("DML "+op+" in user mode", err, func(then *VM) error {
		return then.enforceUserModeDMLAccessUnnoted(op, value, accessLevel, deferFieldRows, fieldErrorAtZero, refused, externalKey...)
	}, upsertRight(op, value))
}

func (vm *VM) noteUserModeFieldRows(op string, targets []*Value, scope string, explicitScope bool, externalKey []string, results []dml.Result) {
	vm.noteRows("DML "+op+" in user mode", results, func(then *VM) []dml.Result {
		return then.userModeDMLFieldFailuresUnnoted(op, targets, scope, explicitScope, externalKey...)
	}, nil)
}

func (vm *VM) noteExplicitRunAsRows(op string, value Value, explicitAllOrNoneIDList bool, results []dml.Result) {
	vm.noteRows("DML "+op+" in user mode", results, func(then *VM) []dml.Result {
		rows, _ := then.explicitRunAsPartialFailuresUnnoted(op, value, explicitAllOrNoneIDList)
		return rows
	}, upsertRight(op, value))
}

func (vm *VM) noteDefaultInsertRows(value Value, results []dml.Result) {
	vm.noteRows("DML insert", results, func(then *VM) []dml.Result {
		rows, _ := then.defaultRunAsInsertFailuresUnnoted(value)
		return rows
	}, nil)
}

func (vm *VM) noteDefaultDeleteRows(value Value, results []dml.Result) {
	vm.noteRows("DML delete", results, func(then *VM) []dml.Result {
		rows, _ := then.defaultRunAsDeleteFailuresUnnoted(value)
		return rows
	}, nil)
}

func (vm *VM) noteSearchRefusal(objectName string, spec sosl.ReturningObject, accessLevel Value, suggestion bool, err error) {
	vm.noteThrown("search in user mode", err, func(then *VM) error {
		return then.enforceSOSLAccessUnnoted(objectName, spec, accessLevel, suggestion)
	}, nil)
}

// noteHiddenSearchParent keeps a parent field that a user-mode search leaves
// out of its rows.
func (vm *VM) noteHiddenSearchParent(object, path, permissionSetID string) {
	if vm.skipsQuietRefusal(permhint.Right{}, "") {
		return
	}
	vm.keepRefusal(permissionRefusal{}, func(then *VM) []permhint.Right {
		needed, _ := then.missingRights(func() bool { return !then.searchReadsParent(object, path, permissionSetID) })
		return then.rightsOf(needed, "left out by the search in user mode")
	})
}

// searchReadsParent reports whether a user-mode search may return the field
// behind a parent relationship.
func (vm *VM) searchReadsParent(object, path, permissionSetID string) bool {
	return soql.CanReadParentProjection(*vm.Org, object, path, func(objectName, field string) bool {
		return vm.currentUserObjectPermissionWithScope(objectName, "isAccessible", permissionSetID) &&
			vm.soslFieldReadable(objectName, field, permissionSetID)
	})
}

// refusalTexts are the parts of the messages Salesforce refuses queries with.
var refusalTexts = []string{"No such column", "No such relation", "Insufficient permissions", "Access to entity", "is not supported", "Didn't understand relationship", "Invalid field"}

func (vm *VM) noteQueryRefusal(raw, accessLevelMode, permissionSetID string, accounting soqlHandleAccounting, options soqlExecutionOptions, err error) {
	message := thrownText(err)
	if vm.Org == nil || vm.rightsProbe != nil || !slices.ContainsFunc(refusalTexts, func(text string) bool { return strings.Contains(message, text) }) {
		return
	}
	vm.noteThrown(querySource(raw, accessLevelMode), err, func(then *VM) error {
		return then.repeatQueryChecks(raw, accessLevelMode, permissionSetID, accounting, options)
	}, nil)
}

func querySource(raw, accessLevelMode string) string {
	switch text := strings.ToUpper(strings.Join(strings.Fields(raw), " ")); {
	case strings.Contains(text, " WITH SECURITY_ENFORCED"):
		return "query WITH SECURITY_ENFORCED"
	case strings.Contains(text, " WITH USER_MODE") || strings.EqualFold(accessLevelMode, "USER_MODE"):
		return "query in user mode"
	}
	return "query"
}

// repeatQueryChecks makes the permission checks of a query again. The mode is
// found as in executeSOQLRowsChecked.
func (vm *VM) repeatQueryChecks(raw, accessLevelMode, permissionSetID string, accounting soqlHandleAccounting, options soqlExecutionOptions) error {
	query, err := vm.parseSOQLForExecution(raw, accessLevelMode, options)
	if err != nil {
		return nil
	}
	defaultMode := strings.TrimSpace(query.SecurityMode) == "" && strings.TrimSpace(accessLevelMode) == ""
	if strings.TrimSpace(accessLevelMode) == "" {
		accessLevelMode = vm.defaultAccessLevelMode()
	}
	explicitUserMode := strings.EqualFold(query.SecurityMode, "USER_MODE")
	details := options.denialDetails && accounting == soqlOrdinaryAccounting && explicitUserMode
	if strings.TrimSpace(query.SecurityMode) == "" {
		query.SecurityMode = accessLevelMode
	}
	savedRoute := vm.adminStandardFLSRoute
	vm.adminStandardFLSRoute = savedRoute || defaultMode
	defer func() { vm.adminStandardFLSRoute = savedRoute }()
	if explicitUserMode {
		if err := vm.countClauseDenial(query); err != nil {
			return err
		}
	}
	return vm.queryDenial(query, permissionSetID, details, defaultMode && accounting == soqlOrdinaryAccounting)
}

// queryDenial makes the permission checks of executeSOQLRowsChecked in their
// order. The first answer is compared with the error of the query, so a check
// that is missing here costs the hint and never makes a wrong one.
func (vm *VM) queryDenial(query soql.Query, permissionSetID string, details, ordinaryDefault bool) error {
	if details {
		if err := vm.userModeInaccessibleDenial(query, permissionSetID); err != nil {
			return err
		}
	}
	hiddenSetting := func() bool { return vm.hierarchyCustomSettingQueryDenied(query.Object, permissionSetID) }
	if ordinaryDefault {
		if query.Count && vm.runAsSecureDefaults() && hiddenSetting() {
			return newExceptionError("SecurityException", "Access to entity '"+query.Object+"' denied")
		}
		for _, check := range []func(soql.Query) error{vm.defaultRunAsSOQLDenial, vm.defaultStandardSOQLFieldDenial, vm.defaultAccountSetupFormulaSOQLDenial, vm.guestUserColumnDenial} {
			if err := check(query); err != nil {
				return err
			}
		}
	}
	if strings.EqualFold(query.SecurityMode, "USER_MODE") && hiddenSetting() {
		object, _ := vm.resolveObjectName(query.Object)
		return newExceptionError("QueryException", vm.deniedObjectMessage(query.Object, object))
	}
	return vm.enforceSOQLSecurity(query, permissionSetID)
}

// hiddenReference is the lookup that lookupReferenceDenied last refused.
type hiddenReference struct {
	field, object string
	id            storage.ID
}

// noteReferenceRefusal keeps the refusal of a row for a parent that sharing
// hides. stored is the zero record for an insert. The record itself needs no
// other access, so the hint names the parent or nothing.
func (vm *VM) noteReferenceRefusal(record, stored storage.Record, userID string, thrown bool) {
	vm.noteSharing(thrown, func(then *VM) []permhint.Right {
		if object, parent, ok := then.generatedShareParentRecord(record.Object, record); ok && stored.ID == "" {
			return then.parentRight(object, parent, userID, false, "the share")
		}
		rights := then.hiddenMasters(record, stored, userID)
		if _, junction := then.junctionMasterAccess(record.Object, stored, userID); junction && stored.ID != "" {
			// A junction needs its old masters too.
			for _, right := range then.hiddenMasters(stored, storage.Record{}, userID) {
				if !slices.Contains(rights, right) {
					right.Via += " before the change"
					rights = append(rights, right)
				}
			}
		}
		if then.lookupReferenceDenied(record, stored, userID) {
			hidden := then.hiddenReference
			if parent, found := then.sharingRecord(hidden.object, hidden.id); found {
				rights = append(rights, then.parentRight(hidden.object, parent, userID, false, record.Object+"."+hidden.field)...)
			}
		}
		return rights
	})
}

// parentRight returns the access to a parent that the user lacks, if its owner
// has it: then it is a matter of sharing. User records and others that follow
// rules of their own stay without advice.
func (vm *VM) parentRight(object string, parent storage.Record, userID string, edit bool, via string) []permhint.Right {
	has := func(row storage.Record) (has, known bool) {
		read, write, known := vm.masterAccess(object, row, userID, 0)
		return write || read && !edit, known
	}
	if now, known := has(parent); now || !known {
		return nil
	}
	parent.System.OwnerID = storage.ID(userID)
	if owned, known := has(parent); !owned || !known {
		return nil
	}
	access := permhint.Read
	if edit {
		access = permhint.Edit
	}
	return []permhint.Right{recordRight(object, parent.ID, access, via)}
}

func recordRight(object string, id storage.ID, access permhint.Access, via string) permhint.Right {
	return permhint.Right{Object: object, RecordID: apexIDTo18(string(id)), Access: access, Via: via, Source: "sharing"}
}

// hiddenMasters lists the masters of a detail that lack the access the save
// asks of them, as in detailMasterAccess and updateMasterAccess.
func (vm *VM) hiddenMasters(record, stored storage.Record, userID string) []permhint.Right {
	object, ok := vm.resolveObjectName(record.Object)
	if !ok || !vm.recordsHaveNoOwner(object) {
		return nil
	}
	definition := vm.Org.Objects[object].Definition
	var rights []permhint.Right
	for name, field := range definition.Fields {
		if !field.MasterDetail || len(field.ReferenceTo) != 1 {
			continue
		}
		master, ok := vm.resolveObjectName(field.ReferenceTo[0])
		if !ok {
			continue
		}
		given, found := record.GetField(name)
		if !found {
			given, _ = stored.GetField(name)
		}
		parent, found := vm.sharingRecord(master, storage.ID(storageValueIDText(given)))
		if !found || parent.System.IsDeleted {
			continue
		}
		rights = append(rights, vm.parentRight(master, parent, userID, !field.WriteRequiresMasterRead, object+"."+name)...)
	}
	slices.SortFunc(rights, func(a, b permhint.Right) int { return strings.Compare(a.Via, b.Via) })
	return rights
}

// noteRecordRefusal keeps the refusal of a write to a record that sharing does
// not let the user change. A detail follows its masters.
func (vm *VM) noteRecordRefusal(op string, stored storage.Record, userID string, thrown bool) {
	vm.noteSharing(thrown, func(then *VM) []permhint.Right {
		if then.currentUserCanWriteRecord(stored.Object, stored, userID, op) {
			return nil // It was refused for the change of its owner.
		}
		if then.recordsHaveNoOwner(stored.Object) {
			return then.hiddenMasters(stored, storage.Record{}, userID)
		}
		// Only what its owner may do is a matter of sharing.
		owned := stored
		owned.System.OwnerID = storage.ID(userID)
		if !then.currentUserCanWriteRecord(stored.Object, owned, userID, op) {
			return nil
		}
		access := permhint.Edit
		if op == "delete" || op == "undelete" {
			access = permhint.Delete
		}
		return []permhint.Right{recordRight(stored.Object, stored.ID, access, "")}
	})
}

func (vm *VM) noteSharing(thrown bool, find func(then *VM) []permhint.Right) {
	if vm.Org == nil || vm.rightsProbe != nil {
		return
	}
	var refusal permissionRefusal
	if thrown {
		// The exception of the statement gives the row one of these texts.
		refusal.texts = []string{"insufficient access rights on", "INSUFFICIENT_ACCESS", "Access to record '"}
	} else if vm.skipsQuietRefusal(permhint.Right{}, "") {
		return
	}
	vm.keepRefusal(refusal, find)
}

// noteStripped keeps the fields stripInaccessible removed.
func (vm *VM) noteStripped(accessType string, removed Value, scope string) {
	if removed.Kind != ValueMap || len(removed.Coll.GetMap()) == 0 || vm.skipsQuietRefusal(permhint.Right{}, "") {
		return
	}
	vm.keepRefusal(permissionRefusal{}, func(then *VM) []permhint.Right { return then.strippedRights(accessType, removed, scope) })
}

func (vm *VM) strippedRights(accessType string, removed Value, scope string) []permhint.Right {
	access := strings.ToUpper(strings.TrimSpace(accessType))
	methods := []string{"isAccessible"}
	switch access {
	case "CREATABLE":
		methods = []string{"isCreateable"}
	case "UPDATABLE":
		methods = []string{"isUpdateable"}
	case "UPSERTABLE":
		methods = []string{"isCreateable", "isUpdateable"}
	}
	var rights []permhint.Right
	keys := removed.Coll.GetMapKeys()
	for key, fields := range removed.Coll.GetMap() {
		object, ok := vm.resolveObjectName(keys[key].Text)
		if !ok {
			continue
		}
		for _, field := range fields.Coll.GetSet() {
			if len(rights) >= maxRefusals {
				break
			}
			needed, _ := vm.missingRights(func() bool {
				if access == "READABLE" && !vm.currentUserObjectPermissionWithScope(object, "isAccessible", scope) {
					return true
				}
				return slices.ContainsFunc(methods, func(method string) bool {
					return !vm.currentUserFieldPermissionWithScope(object, field.Text, method, scope)
				})
			})
			rights = append(rights, vm.rightsOf(needed, "removed by stripInaccessible")...)
		}
	}
	slices.SortFunc(rights, func(a, b permhint.Right) int {
		return strings.Compare(a.Object+"."+a.Field, b.Object+"."+b.Field)
	})
	return slices.Compact(rights)
}

// noteStripDenial keeps the object stripInaccessible refused outright.
func (vm *VM) noteStripDenial(accessType string, record Value, scope string, err error) {
	object, ok := vm.resolveObjectName(record.Type)
	text := thrownText(err)
	if !ok || !strings.HasPrefix(text, "No access to entity") {
		return
	}
	upsert := strings.EqualFold(strings.TrimSpace(accessType), "UPSERTABLE") && scope == ""
	vm.noteThrown("stripInaccessible", err, func(then *VM) error {
		if !then.currentUserObjectPermissionWithScope(object, stripInaccessibleObjectPermission(accessType), scope) ||
			upsert && !then.currentUserObjectPermissionWithScope(object, "isCreateable", scope) {
			return newExceptionError("NoAccessException", text)
		}
		return nil
	}, nil)
}

// tookDescribe reports whether the running user took a describe result, with
// the permission sets of now. The answers for a custom object are of the user
// who took it: asked by another one they say nothing about who asks. A result
// that is no longer kept has no known user.
func (vm *VM) tookDescribe(taken map[string]Value, object, field string) bool {
	if !hasSuffixFold(object, "__c") && !hasSuffixFold(object, "__mdt") || storage.IsCustomSettingDefinition(vm.Org.Objects[object].Definition) {
		return true
	}
	// Apex gets a copy of a kept object describe, with the same field list, and
	// a kept field describe as it is.
	kept, same := vm.describeCache, func(value Value) bool {
		list := value.Fields["fields"].Ref
		return list != 0 && list == taken["fields"].Ref
	}
	if field != "" {
		kept, same = vm.fieldDescribeCache, func(value Value) bool { return sameMap(value.Fields, taken) }
	}
	now := vm.describePermissionCacheKey(strings.ToLower(object), field)
	for key, value := range kept {
		if same(value) && key.UserID == now.UserID && key.ProfileID == now.ProfileID && key.PermissionSets == now.PermissionSets {
			return true
		}
	}
	return false
}

// noteDescribeRefusal keeps a describe check that answers false for rights.
func (vm *VM) noteDescribeRefusal(receiver Value, method string) {
	var right permhint.Right
	switch method {
	case "isCreateable":
		right.Access = permhint.Create
	case "isUpdateable":
		right.Access = permhint.Edit
	case "isDeletable":
		right.Access = permhint.Delete
	case "isAccessible":
		right.Access = permhint.Read
	default:
		return // The other getters say no for no right, and cost only the read.
	}
	if vm.Org == nil || vm.rightsProbe != nil {
		return
	}
	right.Source = method + "() returned false"
	name, owner := receiver.Fields["name"].Text, receiver.Fields["sObjectName"].Text
	field := owner != ""
	if !field {
		owner = name
	}
	object, ok := vm.resolveObjectName(owner)
	if !ok {
		return
	}
	right.Object = object
	if field {
		_, definition, ok := vm.sObjectFieldDefinition(object, name)
		if !ok || right.Access != permhint.Read && !fieldTakesWrites(definition, right.Access) {
			return
		}
		if right.Field = definition.APIName; right.Access == permhint.Create {
			right.Access = permhint.Edit
		}
	}
	userID := stringField(vm.fieldPermissionPrincipal(), "Id")
	// The kept describes of a runAs block end with it, so who took this one is
	// asked now. A describe of another user gives nothing.
	if vm.skipsQuietRefusal(right, userID) || !vm.tookDescribe(receiver.Fields, object, right.Field) {
		return
	}
	// The describe route can refuse what other routes allow.
	vm.keepRefusal(permissionRefusal{userID: userID, right: right}, func(then *VM) []permhint.Right {
		needed, _ := then.missingRights(func() bool {
			if field {
				return !then.currentUserDescribeFieldPermission(object, right.Field, method)
			}
			return !then.currentUserObjectPermission(object, method)
		})
		return then.rightsOf(needed, right.Source)
	})
}
