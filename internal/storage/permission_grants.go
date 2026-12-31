package storage

import (
	"slices"
	"strings"
	"time"
)

// Which permission sets count for a user now. This file is the only place that
// decides it: a deleted, expired or revoked assignment gives nothing, nor does
// one that waits for a session, and what a group mutes is not given by that
// group. In a test, a member that is taken out of a group counts until the group
// is calculated again (Test.calculatePermissionSetGroup); an org does that itself. Apex, the DML engine, pages, REST and
// the other requests ask here. What a route does about a missing grant is its
// own matter.
//
// NATIVE apextest/testdata/conformance/muted_and_expired_grants/org.tsv, grants-org.tsv istest 50.0, 62.0; versions-org.tsv istest 49.0, 50.0, 62.0
// NATIVE apextest/testdata/conformance/muted_and_expired_grants/access-org.tsv rest 50.0, 62.0
// NATIVE apextest/testdata/conformance/activity_assignment_expiry/org.tsv istest 50.0, 62.0, 67.0, 68.0

// GrantSource is a permission set that an assignment gives a user, with the
// muting sets of the group that supplied it. A mute takes away from its own
// group only: the same set assigned directly, or through another group, counts.
type GrantSource struct {
	ID         string
	Mutes      []string
	Assignment ID
	Grouped    bool
	// Uncaptured: the assignment ends at this very moment, or cannot be read. It
	// counts, but a caller that answers only captured states can tell.
	Uncaptured bool
}

// UserGrants is the answer of UserGrantsAt.
type UserGrants struct {
	Sources []GrantSource
	// Groups counts the assignments of permission set groups.
	Groups int
	// TestMade reports an assignment that the running test made, for anybody.
	TestMade bool
	// The answer holds after the last end that is past, up to the next one.
	after, until time.Time
}

// HoldsAt reports whether the rows that gave the answer give the same at now.
func (g *UserGrants) HoldsAt(now time.Time) bool {
	return (g.after.IsZero() || now.After(g.after)) && (g.until.IsZero() || !now.After(g.until))
}

// Span names the time in which the answer holds, for a key.
func (g *UserGrants) Span() (span [2]int64) {
	if !g.after.IsZero() {
		span[0] = g.after.UnixNano()
	}
	if !g.until.IsZero() {
		span[1] = g.until.UnixNano()
	}
	return span
}

// UserGrantsQuestion names whose grants count, and when.
type UserGrantsQuestion struct {
	User ID
	// Now is the clock of the caller. Without it the clock of the org counts.
	Now func() time.Time
	// Hidden reports an assignment that is not in force yet for the caller.
	Hidden func(Record) bool
	// Waits reports an assignment that waits for a session. Without it
	// PermissionAssignmentNeedsActivation decides.
	Waits func(Record) bool
	// InTest: only the test calculates a group that it changed.
	InTest bool
}

func orgClock(org *OrgState) func() time.Time {
	if org != nil && org.Now != nil {
		return org.Now
	}
	return time.Now
}

// UserGrantsAt reads the assignments of the user.
func UserGrantsAt(org *OrgState, question UserGrantsQuestion) *UserGrants {
	grants := &UserGrants{}
	if org == nil || question.User == "" {
		return grants
	}
	clock := question.Now
	if clock == nil {
		clock = orgClock(org)
	}
	now := clock()
	for assignmentID, assignment := range org.Objects["PermissionSetAssignment"].Records {
		if assignment.System.IsDeleted {
			continue
		}
		grants.TestMade = grants.TestMade || assignment.TestAssigned
		assignee, ok := assignment.GetField("AssigneeId")
		if !ok || !IDsEqual(permissionID(assignee), question.User) || question.Hidden != nil && question.Hidden(assignment) {
			continue
		}
		if question.Waits != nil && question.Waits(assignment) || question.Waits == nil && PermissionAssignmentNeedsActivation(org, assignment) {
			continue
		}
		grants.keepUntil(assignment, now)
		active, known := PermissionAssignmentState(assignment, func() time.Time { return now })
		if known && !active {
			continue
		}
		if group, _ := assignment.GetField("PermissionSetGroupId"); permissionID(group) != "" {
			grants.Groups++
		}
		for _, source := range assignmentSources(org, assignmentID, assignment, question.InTest) {
			source.Uncaptured = !known
			grants.Sources = append(grants.Sources, source)
		}
	}
	return grants
}

// keepUntil narrows the time in which the answer holds.
func (g *UserGrants) keepUntil(assignment Record, now time.Time) {
	value, ok := assignment.GetField("ExpirationDate")
	if !ok || value.Kind != ValueDateTime {
		return
	}
	end, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return
	}
	if end.Before(now) {
		if end.After(g.after) {
			g.after = end
		}
	} else if g.until.IsZero() || end.Before(g.until) {
		g.until = end
	}
}

// assignmentSources lists the sets of one assignment. PermissionSetId of a group
// assignment is the group's own set, which the members and mutes make up, so it
// counts only where the org does not hold the members.
func assignmentSources(org *OrgState, id ID, assignment Record, inTest bool) []GrantSource {
	sets := org.Objects["PermissionSet"].Records
	source := func(set ID) (GrantSource, bool) {
		if set == "" {
			return GrantSource{}, false
		}
		// An assignment and a group can spell a stored Id differently.
		stored, row, found := LookupRecordByID(sets, set)
		if !found {
			stored = set
		}
		return GrantSource{ID: string(stored), Assignment: id}, !row.System.IsDeleted
	}
	direct, _ := assignment.GetField("PermissionSetId")
	groupValue, _ := assignment.GetField("PermissionSetGroupId")
	group := permissionID(groupValue)
	if group == "" {
		if set, ok := source(permissionID(direct)); ok {
			return []GrantSource{set}
		}
		return nil
	}
	_, groupRow, found := LookupRecordByID(org.Objects["PermissionSetGroup"].Records, group)
	if found && groupRow.System.IsDeleted {
		return nil
	}
	outdated := inTest && groupRow.Fields["Status"].String == "Outdated"
	muting := org.Objects["MutingPermissionSet"].Records
	var members []GrantSource
	var mutes []string
	memberKnown := false
	for _, component := range org.Objects["PermissionSetGroupComponent"].Records {
		of, ok := component.GetField("PermissionSetGroupId")
		if !ok || !IDsEqual(permissionID(of), group) {
			continue
		}
		// The calculation of a group empties the reference of a removed member.
		value, _ := component.GetField("PermissionSetId")
		set := permissionID(value)
		counts := !component.System.IsDeleted || outdated && set != ""
		if key, mute, isMute := LookupRecordByID(muting, set); isMute {
			if counts && !mute.System.IsDeleted {
				mutes = append(mutes, string(key))
			}
			continue
		}
		// NATIVE activity_group_members/org.tsv:2-9. The assignment survives
		// the removal of a member, but its grant does not.
		memberKnown = true
		if !counts {
			continue
		}
		if member, ok := source(set); ok {
			members = append(members, member)
		}
	}
	if set, ok := source(permissionID(direct)); ok && !memberKnown {
		members = append(members, set)
	}
	for i := range members {
		members[i].Mutes, members[i].Grouped = mutes, true
	}
	return members
}

// GivesUserPermission reports whether the source gives one of the user
// permissions, named as fields of PermissionSet (PermissionsViewAllData). A
// mute takes away the permission that it names.
func (s GrantSource) GivesUserPermission(org *OrgState, fields ...string) bool {
	if org == nil {
		return false
	}
	_, set, found := LookupRecordByID(org.Objects["PermissionSet"].Records, ID(s.ID))
	if !found {
		return false
	}
	for _, field := range fields {
		if value, _ := set.GetField(field); value.Kind == ValueBoolean && value.Boolean && !s.mutesUserPermission(org, field) {
			return true
		}
	}
	return false
}

// GivesListed reports whether one of the sources gives what the permission sets in
// listedBy list in rows of their own: an app, a tab, or access to a class, a page, a
// custom setting or a metadata type. The rows of a muting set are what it takes away.
//
// NATIVE apextest/testdata/conformance/muted_setup_access/org.tsv istest 49.0, 50.0, 67.0
func GivesListed(sources []GrantSource, listedBy []ID) bool {
	lists := func(set string) bool {
		return set != "" && slices.ContainsFunc(listedBy, func(id ID) bool { return IDsEqual(id, ID(set)) })
	}
	return slices.ContainsFunc(sources, func(source GrantSource) bool {
		return lists(source.ID) && !slices.ContainsFunc(source.Mutes, lists)
	})
}

func (s GrantSource) mutesUserPermission(org *OrgState, field string) bool {
	for _, id := range s.Mutes {
		_, mute, _ := LookupRecordByID(org.Objects["MutingPermissionSet"].Records, ID(id))
		if value, _ := mute.GetField(field); value.Kind == ValueBoolean && value.Boolean {
			return true
		}
	}
	return false
}

// PermissionAssignmentState evaluates the captured states of an assignment.
// Uncaptured or malformed states remain unknown, and such an assignment counts.
func PermissionAssignmentState(assignment Record, now func() time.Time) (active, known bool) {
	inactive := false
	if revoked, exists := assignment.GetField("IsRevoked"); exists && revoked.Kind != ValueNull {
		if revoked.Kind != ValueBoolean {
			return false, false
		}
		inactive = revoked.Boolean
	}
	if expiration, exists := assignment.GetField("ExpirationDate"); exists && expiration.Kind != ValueNull {
		if expiration.Kind != ValueDateTime || now == nil {
			return false, false
		}
		expires, err := time.Parse(time.RFC3339Nano, expiration.String)
		if err != nil {
			return false, false
		}
		current := now().UTC()
		if expires.Equal(current) {
			return false, false
		}
		if expires.Before(current) {
			inactive = true
		}
	}
	if stored, exists := assignment.GetField("IsActive"); exists && stored.Kind != ValueNull {
		if stored.Kind != ValueBoolean || (!stored.Boolean && !inactive) {
			return false, false
		}
	}
	return !inactive, true
}

// CustomPermissionGranted resolves both synthetic fixture grants and metadata
// grants for a user. extraUserFields carries an unsaved execution-user
// snapshot, and sources are the permission sets that count for the user.
func CustomPermissionGranted(org *OrgState, userID ID, extraUserFields map[string]Value, permission string, sources []GrantSource) bool {
	if permissionFieldsName(extraUserFields, permission, "Permissions", "PermissionSets") {
		return true
	}
	if org == nil || userID == "" {
		return false
	}
	if _, user, ok := LookupRecordByID(org.Objects["User"].Records, userID); ok && !user.System.IsDeleted && permissionFieldsName(user.Fields, permission, "Permissions", "PermissionSets") {
		return true
	}
	for _, source := range sources {
		if source.givesCustomPermission(org, permission) {
			return true
		}
	}
	return false
}

func permissionFieldsName(fields map[string]Value, permission string, names ...string) bool {
	record := Record{Fields: fields}
	for _, name := range names {
		if value, ok := record.GetField(name); ok && permissionValueMatches(value, permission) {
			return true
		}
	}
	return false
}

func (s GrantSource) givesCustomPermission(org *OrgState, permission string) bool {
	_, set, found := LookupRecordByID(org.Objects["PermissionSet"].Records, ID(s.ID))
	if !found || !listsCustomPermission(org, ID(s.ID), set, permission) {
		return false
	}
	return !slices.ContainsFunc(s.Mutes, func(id string) bool {
		_, mute, found := LookupRecordByID(org.Objects["MutingPermissionSet"].Records, ID(id))
		return found && listsCustomPermission(org, ID(id), mute, permission)
	})
}

// listsCustomPermission reports a set that names the custom permission, in its
// own fields or in a SetupEntityAccess row.
func listsCustomPermission(org *OrgState, setID ID, set Record, permission string) bool {
	if permissionFieldsName(set.Fields, permission, "Permissions", "PermissionSets", "CustomPermissions") {
		return true
	}
	for _, access := range org.Objects["SetupEntityAccess"].Records {
		if access.System.IsDeleted {
			continue
		}
		parent, ok := access.GetField("ParentId")
		if !ok || !IDsEqual(permissionID(parent), setID) {
			continue
		}
		entity, ok := access.GetField("SetupEntityId")
		if !ok {
			continue
		}
		_, custom, ok := LookupRecordByID(org.Objects["CustomPermission"].Records, permissionID(entity))
		if !ok || custom.System.IsDeleted {
			continue
		}
		if value, ok := custom.GetField("DeveloperName"); ok && permissionValueMatches(value, permission) {
			return true
		}
	}
	return false
}

func permissionID(value Value) ID {
	switch value.Kind {
	case ValueID:
		return value.ID
	case ValueString:
		return ID(value.String)
	}
	return ""
}

func permissionValueMatches(value Value, permission string) bool {
	if value.Kind == ValueString {
		return strings.EqualFold(strings.TrimSpace(value.String), strings.TrimSpace(permission))
	}
	if value.Kind == ValueList {
		for _, item := range value.List {
			if permissionValueMatches(item, permission) {
				return true
			}
		}
	}
	return false
}
