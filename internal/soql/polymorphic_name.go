package soql

import (
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/storage"
)

// catalogNameFields caches the name field of standard objects that have no
// field called Name, by object name; queries ask once per row.
var catalogNameFields sync.Map

// NameColumn reports a field or relationship that a query reads through a lookup
// to several objects. It is one of the entity Name, also where none of the
// objects has it: What.Alias is null. It is false for MiddleName and Suffix,
// which come with the names of persons that an org switches on, and for a column
// that has a value which no row tells: IsActive and Username behind What, for
// example.
//
// NATIVE owner_name_fields/org.tsv OfpTestA.plain_TaskWhat, plain_TaskWho, plain_CaseOwner istest 62.0, 67.0, 68.0
func NameColumn(definition storage.ObjectDefinition, relation storage.Relationship, name string) bool {
	if len(relation.ParentObjects) < 2 || !storage.NameHasColumn(name) || !storage.LookupPointsToName(definition, relation.Field) {
		return false
	}
	user := slices.ContainsFunc(relation.ParentObjects, func(parent string) bool { return strings.EqualFold(parent, "User") })
	person := strings.EqualFold(relation.Field, "WhoId")
	switch strings.ToLower(name) {
	case "middlename", "suffix":
		return false
	case "isactive":
		return user
	case "username":
		return user || person
	case "nameoralias":
		return person
	}
	return true
}

// NameColumnOfUser reports a column that the entity Name fills from a user only.
// Behind Who and What it is null, whatever the contact, lead or account has and
// whatever the reader may see: Who.Email, What.Phone. A person has a first and
// last name of its own.
//
// NATIVE owner_name_fields/org.tsv OfpTestA, OfpTestB and OfpTestE user_TaskWho,
// user_TaskWhat, user_clauses istest 62.0, 67.0, 68.0
func NameColumnOfUser(relation storage.Relationship, name string) bool {
	person := strings.EqualFold(relation.Field, "WhoId")
	switch strings.ToLower(name) {
	case "title", "phone", "email", "alias", "lastvieweddate",
		"profileid", "profile", "userroleid", "userrole", "recordtypeid", "recordtype":
		return true
	case "username":
		return person || strings.EqualFold(relation.Field, "OwnerId")
	case "isactive":
		// A queue or calendar that owns a record is no user. Behind Who and What
		// Salesforce has a value, which no row tells: NameColumn refuses it.
		return strings.EqualFold(relation.Field, "OwnerId")
	case "nameoralias":
		return person
	case "firstname", "lastname":
		return !person
	}
	return false
}

// polymorphicTargetField returns the field of one target that a field read
// through a polymorphic lookup stands for. Such a lookup reads Salesforce's
// Name entity, whose Name is the target's own name field: ShiftNumber on
// Shift, AbsenceNumber on ResourceAbsence.
// NATIVE L2DriftQ.values internal/apextest/testdata/conformance/standard_catalog_additions/queries.tsv
func polymorphicTargetField(relation storage.Relationship, target storage.ObjectDefinition, field string) string {
	if !relation.Polymorphic || !strings.EqualFold(field, "Name") {
		return field
	}
	if _, ok := target.Fields["Name"]; ok {
		return field
	}
	name, ok := catalogNameFields.Load(target.APIName)
	if !ok {
		found := ""
		storage.VisitStandardFields(target.APIName, func(candidate string) {
			if flagged, known := storage.StandardFieldNameFlag(target, candidate); found == "" && known && flagged {
				found = candidate
			}
		})
		name, _ = catalogNameFields.LoadOrStore(target.APIName, found)
	}
	if name := name.(string); name != "" {
		if _, ok := target.Fields[name]; ok {
			return name
		}
	}
	return field
}

// readsOtherNameField reports that Name on a polymorphic lookup stands for a
// name field with another API name on one of its targets. The groupable flag of
// that field does not describe the lookup's Name, and no captured row refuses to
// group by such a lookup.
func readsOtherNameField(path string, fields []storage.Field) bool {
	dot := strings.LastIndexByte(path, '.')
	return dot >= 0 && strings.EqualFold(path[dot+1:], "Name") && slices.ContainsFunc(fields, func(field storage.Field) bool {
		return !strings.EqualFold(field.APIName, "Name")
	})
}
