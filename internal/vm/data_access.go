package vm

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/sosl"
	"github.com/glade-sh/glade/internal/storage"
)

// DataAccess shares Apex permissions and sharing for one read or DML batch.
// The permission memo and record access pass must not survive a mutation.
type DataAccess struct {
	machine                        *VM
	userID                         string
	links                          contentDocumentLinkLookup
	profile, profileID, profileSet string
	deployed                       bool
	fields                         map[permissionCheckKey]bool
}

// DataAccessIndexes shares only versioned permission rows. Each request
// resolves its own principal, grants and sharing against those rows.
type DataAccessIndexes struct {
	permissions fieldPermissionShare
}

func (indexes *DataAccessIndexes) ForUser(org storage.OrgState, user storage.Record, api string) *DataAccess {
	m := New(nil)
	view := org.CloneObjectsShallow(0)
	m.Org = &view
	m.ensureMetadataCacheGeneration()
	m.fieldPermissionShare = &indexes.permissions
	m.SetCurrentUser(user)
	m.SetRequestAccess(true)
	m.currentMethod.APIVersion = api
	now := org.Now
	if now == nil {
		now = time.Now
	}
	m.fakeNow = now()
	m.beginPermissionCheckMemo()
	// One clock and one set of live grants for the entire request.
	m.permissionChecks.actor = string(user.ID)
	m.permissionChecks.active = slices.Clip(m.userGrants(string(user.ID)).Sources)
	m.beginRecordAccessPass()
	m.beginCaseShareLookup()
	m.beginPartnerLeadReadPass()
	profileID := stringField(m.executionUser, "ProfileId")
	profile := m.currentProfileName(profileID)
	a := &DataAccess{machine: m, userID: string(user.ID), profile: profile, profileID: profileID}
	if !storage.IsSeededProfile(profile) && m.profileHasLicense(profileID, "Salesforce") {
		a.deployed = true
		a.profileSet = m.profileOwnedPermissionSetID(profileID)
	}
	return a
}

// Refuses reports an explicit "no" of the user's grants to read an object, or a
// field of it: a permission row says no and none says yes. Without a row there
// is no refusal, unlike Object and ReadField, which ask for a grant. It is for
// records that profiles cannot give rights to, as the fields of ApexLog.
func (a *DataAccess) Refuses(object, field string) bool {
	m := a.machine
	sources := append([]permissionGrantSource{{ID: a.profileID}, {ID: m.profileOwnedPermissionSetID(a.profileID)}}, m.assignedPermissionSources(a.userID)...)
	refused := false
	for _, source := range sources {
		if source.ID == "" {
			continue
		}
		var allowed, stated bool
		if field == "" {
			_, stated = m.explicitObjectPermission(source.ID, object, "isAccessible")
			allowed = m.sourceObjectPermission(source, object, "isAccessible")
		} else {
			_, stated = m.explicitFieldPermission(source.ID, object, field, "isAccessible")
			allowed = m.sourceFieldPermission(source, object, field, "isAccessible")
		}
		if allowed {
			return false
		}
		refused = refused || stated
	}
	return refused
}

func (a *DataAccess) UserID() storage.ID {
	return storage.ID(a.userID)
}

// UserPermission reports a user permission, such as ManageDataIntegrations,
// from the user's profile or permission sets.
func (a *DataAccess) UserPermission(name string) bool {
	m, field := a.machine, "Permissions"+name
	if m.recordHasAnyBooleanPermission("Profile", a.profileID, field) {
		return true
	}
	for _, source := range m.assignedPermissionSources(a.userID) {
		if m.sourceUserPermission(source, field) {
			return true
		}
	}
	return false
}

func (a *DataAccess) Object(object, method string) bool {
	return a.machine.currentUserObjectPermissionWithScope(object, method, "") && (method == "isAccessible" || a.activityWrite(object))
}

func (a *DataAccess) Field(object, field, method string) bool {
	key := permissionCheckKey{object: object, field: field, method: method}
	if allowed, ok := a.fields[key]; ok {
		return allowed
	}
	allowed := a.machine.currentUserFieldPermission(object, field, method) &&
		(method == "isAccessible" || a.activityWrite(object)) && a.standardFieldAllowed(object, field, method)
	if a.fields == nil {
		a.fields = make(map[permissionCheckKey]bool)
	}
	a.fields[key] = allowed
	return allowed
}

func (a *DataAccess) ReadField(object, field string) bool {
	return a.Field(object, field, "isAccessible")
}

func (a *DataAccess) Visible(object string, row storage.Record) bool {
	if parent, stored, ok := a.machine.generatedShareParentRecord(object, row); ok {
		read, _, _ := a.machine.masterAccess(parent, stored, a.userID, 1)
		return read
	}
	return a.machine.userModeRecordVisibleWithFileLinks(object, row, a.userID, true, &a.links)
}

func (a *DataAccess) CanReference(row storage.Record) bool {
	return !a.machine.insertReferenceDenied(row, a.userID, true) && !a.machine.manualCaseShareCreateDenied(row, a.userID)
}

func (a *DataAccess) CanUpdateReferences(stored, changes storage.Record) bool {
	allowed, _ := a.machine.updateReferenceAccess(stored, changes, a.userID)
	return allowed
}

func (a *DataAccess) Writable(object string, row storage.Record, operation string) bool {
	return a.machine.currentUserCanWriteRecord(object, row, a.userID, operation)
}

// LookupParent checks the row in the query's table, including schema overlays.
// A miss in one possible target must not scan it again for every child. A
// parent that sharing hides is found: the query shows its name (ParentVisible).
func (a *DataAccess) LookupParent(name string, table storage.ObjectState, id storage.ID) (storage.Record, bool) {
	if len(table.Records) == 0 || id == "" {
		return storage.Record{}, false
	}
	row, found := table.Records[id]
	if !found {
		if other, ok := storage.AlternateID(id); ok {
			row, found = table.Records[other]
		}
	}
	if !found {
		if original, ok := a.machine.sharingRecord(name, id); ok {
			row, found = table.Records[original.ID]
		}
	}
	return row, found && !row.System.IsDeleted && a.Object(name, "isAccessible")
}

// RestrictQuery reports the first denied object or field and installs sharing
// filters before SOQL selects candidates for aggregation and paging.
func (a *DataAccess) RestrictQuery(org *storage.OrgState, q *soql.Query, ctx *soql.ExecutionContext) (object, field string) {
	org.ParentAccess = a
	var denied func(*soql.Query, string) bool
	denied = func(query *soql.Query, name string) bool {
		canonical, ok := storage.ResolveObjectName(*org, name)
		if !ok {
			return false
		}
		if !a.Object(canonical, "isAccessible") {
			object = name
			return true
		}
		if query.FieldsFunctionOffset != 0 {
			for f := range org.Objects[canonical].Definition.Fields {
				if !a.ReadField(canonical, f) {
					query.ExplicitOnlyFields = append(query.ExplicitOnlyFields, f)
				}
			}
		}
		check := func(path string) bool {
			if prefix, rest, ok := strings.Cut(path, "."); ok && a.machine.soqlFieldQualifierMatchesObject(canonical, prefix) {
				path = rest
			}
			soql.CanReadParentProjection(*org, canonical, path, func(target, key string) bool {
				if !a.Object(target, "isAccessible") || !a.ReadField(target, key) {
					object, field = target, key
					return false
				}
				return true
			})
			return object != ""
		}
		local := *query
		local.ChildQueries, local.Typeofs = nil, nil
		if local.ReferencesFieldPathWithSubqueries(check, func(inner soql.Query) bool {
			return denied(&inner, inner.Object)
		}) {
			return true
		}
		for _, spec := range query.Typeofs {
			if check(spec.Relationship + ".Id") {
				return true
			}
		}
		for i := range query.ChildQueries {
			child := &query.ChildQueries[i]
			if target, ok := a.machine.soqlChildRelationshipObject(canonical, child.Relationship); ok {
				if a.machine.childRelationshipLookupUnreadable(canonical, target, child.Relationship) {
					object, field = canonical, child.Relationship
					return true
				}
				if denied(&child.Query, target) {
					return true
				}
			}
		}
		return false
	}
	if denied(q, q.Object) {
		return object, field
	}
	m := a.machine
	sharing := m.querySharing("USER_MODE")
	links := &a.links
	ctx.UserID, ctx.FormulaUserID = storage.ID(a.userID), storage.ID(a.userID)
	ctx.PermissionUserFields = m.currentUserPermissionFields()
	filter := func(query soql.Query) func(storage.Record) bool {
		if name, ok := storage.ResolveObjectName(*org, query.Object); ok && storage.IsGeneratedShareObject(org.Objects[name].Definition) {
			return func(row storage.Record) bool { return a.Visible(name, row) }
		}
		return sharing.filter(m, query, links)
	}
	ctx.RecordVisible = filter(*q)
	ctx.SemiJoinFilter = filter
	ctx.ChildRecordVisible = a.Visible
	ctx.ParentVisible = a.Visible
	ctx.UserRecordAccess = m.userRecordAccessForRecord
	ctx.NestedUserRecordAccess = m.userRecordAccessForRecord
	ctx.AttachmentViewSourceVisible = func(name string, row storage.Record) bool {
		return m.attachmentViewSourceVisible(name, row, a.userID)
	}
	ctx.ChildFieldReadable = a.ReadField
	ctx.CatalogFieldReadable = a.ReadField
	return "", ""
}

// FoundRecord is a row of a search with only its selected, readable fields and,
// by alias, the values that the search computed for toLabel, convertCurrency
// and format.
type FoundRecord struct {
	storage.Record
	Functions map[string]storage.Value
}

// Search checks and runs a search as Apex Search.query does, with the same
// index, sharing pass, ordering and windows. api is the version of the caller.
// An error holds the message of the exception alone.
func (a *DataAccess) Search(source, api string, view storage.OrgState) (rows [][]FoundRecord, err error) {
	defer func() {
		var thrown *apexThrowError
		var fault *RuntimeError
		if errors.As(err, &thrown) {
			err = errors.New(exceptionMessage(thrown.value))
		} else if errors.As(err, &fault) {
			err = errors.New(fault.ExceptionMessage())
		}
	}()
	var m *VM
	mode := "SYSTEM_MODE"
	if a == nil {
		m = New(nil)
		m.Org = &view
		m.currentMethod.APIVersion = api
		m.unrestrictedSearch = true
	} else {
		mode = "USER_MODE"
		m = a.machine
		prior := m.Org
		org := view.CloneObjectsShallow(0)
		m.Org = &org
		m.requestFieldReadable = a.ReadField
		defer func() { m.Org, m.requestFieldReadable = prior, nil }()
	}
	_, query, err := m.parseSOSLQuery(source)
	if err != nil {
		return nil, err
	}
	if err := m.countedSOSLError(query); err != nil {
		return nil, err
	}
	groups, err := m.executeSOSLQuery(query, soslAccessLevel(mode))
	if err != nil {
		return nil, err
	}
	out := make([][]FoundRecord, len(groups))
	for i, group := range groups {
		for _, value := range group.Rows.Coll.GetList() {
			record, err := m.convertSObjectRecord(&value, false)
			if err != nil {
				return nil, err
			}
			found := FoundRecord{Record: a.selectedSearchFields(m, group.ObjectName, record, query.Returning[i])}
			for _, expr := range query.Returning[i].Fields {
				if expr.Func == "" {
					continue
				}
				// What the search did not compute is null, whatever the record holds.
				computed := storage.NullValue()
				if value, ok := group.Functions[value.Ref][expr.Alias]; ok {
					if computed, err = storageValueFromVM(value); err != nil {
						return nil, err
					}
				}
				if found.Functions == nil {
					found.Functions = make(map[string]storage.Value)
				}
				found.Functions[expr.Alias] = computed
			}
			out[i] = append(out[i], found)
		}
	}
	return out, nil
}

// selectedSearchFields is the found record with only the selected fields that
// the user may read. A search row carries the whole stored record.
func (a *DataAccess) selectedSearchFields(m *VM, objectName string, record storage.Record, spec sosl.ReturningObject) storage.Record {
	selected := storage.Record{ID: record.ID, Object: record.Object, Fields: make(map[string]storage.Value)}
	for _, expr := range spec.Fields {
		if expr.Func != "" || strings.Contains(expr.Field, ".") {
			continue
		}
		name := expr.Field
		if canonical, ok := storage.ResolveQueryFieldName(m.Org, m.Org.Objects[objectName].Definition, name); ok {
			name = canonical
		}
		if value, ok := record.Fields[name]; ok && (a == nil || a.ReadField(objectName, name)) {
			selected.Fields[name] = value
		}
	}
	return selected
}
