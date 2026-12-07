package server

import (
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// restQueryOrg exposes platform-only User rows before filtering on the direct
// REST query routes at APIs 62.0–68.0 and on older captured filtered requests.
func (s *Server) restQueryOrg(query soql.Query, version, nextPath string) storage.OrgState {
	if nextPath == "tooling/query" && strings.EqualFold(query.Object, "FieldDefinition") && s.hasFinanceInventory(version) {
		return s.financeToolingInventoryOrg()
	}
	org := *s.Org
	if !strings.EqualFold(query.Object, "User") {
		return org
	}
	directREST := nextPath == "query" && capturedRESTMajor(version) >= 62
	if !directREST && !automatedProcessUserFilter(query.Where) {
		return org
	}
	storedUsers, ok := org.Objects["User"]
	if !ok {
		return org
	}
	view := org.CloneObjectsShallow(0)
	users := storage.ObjectState{Definition: storedUsers.Definition}
	users.SetRecords(storedUsers.Records)

	forPlatformUser(storedUsers, func(record storage.Record) { users.PutRecord(record.ID, record) })
	view.Objects["User"] = users
	storage.RebuildObjectIndexes(&view, "User")
	return view
}

// Keep synthetic users and their nonstandard profile keys stable across reads.
// Stored platform users stand in for these rows and always retain their IDs.
func forPlatformUser(users storage.ObjectState, yield func(storage.Record)) {
	present := make(map[string]bool, 2)
	automated := 0
	for _, row := range users.Records {
		userType, _ := row.GetField("UserType")
		if userType.Kind == storage.ValueString && strings.EqualFold(userType.String, "AutomatedProcess") {
			automated++
			name, _ := row.GetField("Name")
			present[strings.ToLower(name.String)] = true
		}
	}
	for _, platformUser := range []struct {
		id, profileID storage.ID
		name          string
	}{
		{"005000000000lo1", "00e000000000lo1", "Automated Process"},
		{"005000000000lo2", "00e000000000lo2", "Data.com Clean"},
	} {
		if _, _, occupied := storage.LookupRecordByID(users.Records, platformUser.id); occupied || present[strings.ToLower(platformUser.name)] {
			continue
		}
		// Salesforce has exactly two platform users. Rows already stored with
		// that type stand in for them, whatever their names.
		if automated >= 2 {
			break
		}
		automated++
		yield(storage.Record{
			ID:     platformUser.id,
			Object: "User",
			Fields: map[string]storage.Value{
				"Name":      storage.StringValue(platformUser.name),
				"UserType":  storage.StringValue("AutomatedProcess"),
				"ProfileId": storage.IDValue(platformUser.profileID),
			},
		})
	}
}

func automatedProcessUserFilter(where *soql.Condition) bool {
	if where == nil || where.Not {
		return false
	}
	if strings.EqualFold(where.Field, "UserType") && where.Op == "=" &&
		where.Value.Kind == storage.ValueString && strings.EqualFold(where.Value.String, "AutomatedProcess") {
		return true
	}
	for _, condition := range where.And {
		if automatedProcessUserFilter(&condition) {
			return true
		}
	}
	return false
}

func capturedUserRESTQuery(query soql.Query) bool {
	return strings.EqualFold(query.Object, "User") && len(query.Fields) == 2 &&
		strings.EqualFold(query.Fields[0], "Name") && strings.EqualFold(query.Fields[1], "Profile.Name") &&
		automatedProcessUserFilter(query.Where)
}
