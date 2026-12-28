package server

import (
	"fmt"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// restQueryOrg exposes platform-only User rows before filtering on the direct
// REST query routes at APIs 50.0–68.0 and on older captured filtered requests.
func (s *Server) restQueryOrg(query soql.Query, version, nextPath string) storage.OrgState {
	if nextPath == "tooling/query" && strings.EqualFold(query.Object, "FieldDefinition") && s.hasFinanceInventory(version) {
		return s.financeToolingInventoryOrg()
	}
	org := *s.Org
	if nextPath == "query" && strings.EqualFold(query.Object, "ListView") && len(s.Source.Project.ListViewFiles) != 0 {
		view := org.CloneObjectsShallow(1)
		if _, err := s.projectViews.Stage(&view, s.Source.Project.ListViewFiles); err == nil {
			return view
		}
	}
	if !strings.EqualFold(query.Object, "User") {
		return org
	}
	directREST := nextPath == "query" && capturedRESTMajor(version) != 0
	if !directREST && !automatedProcessUserFilter(query.Where) {
		return org
	}
	return s.restUserOrg(directREST && s.plainDeveloperRESTUsers())
}

// REST exposes platform-managed identities alongside the stored users.
// Keep the read view separate from the records that user DML can change.
func (s *Server) restUserOrg(includeServiceUsers bool) storage.OrgState {
	org := *s.Org
	stored, ok := org.Objects["User"]
	if !ok {
		return org
	}
	view := org.CloneObjectsShallow(0)
	users := storage.ObjectState{Definition: stored.Definition}
	users.SetRecords(stored.Records)
	forPlatformUser(stored, func(record storage.Record) { users.PutRecord(record.ID, record) })
	if !includeServiceUsers {
		view.Objects["User"] = users
		storage.RebuildObjectIndexes(&view, "User")
		return view
	}

	profiles := storage.ObjectState{Definition: org.Objects["Profile"].Definition}
	profiles.SetRecords(org.Objects["Profile"].Records)
	profileIDs := make(map[string]storage.ID)
	for id, record := range profiles.Records {
		name, _ := record.GetField("Name")
		profileIDs[name.String] = id
	}
	for _, actor := range []struct {
		id                  storage.ID
		name, kind, profile string
		profileID           storage.ID
	}{
		{"005000000000lo3", "Chatter Expert", "CsnOnly", "Chatter Free User", "00e000000000lo3"},
		{"005000000000lo4", "Integration User", "Standard", "Analytics Cloud Integration User", "00e000000000lo4"},
		{"005000000000lo5", "Platform Integration User", "CloudIntegrationUser", "", "00e000000000lo5"},
		{"005000000000lo6", "Security User", "Standard", "Analytics Cloud Security User", "00e000000000lo6"},
	} {
		if _, _, occupied := storage.LookupRecordByID(users.Records, actor.id); occupied {
			continue
		}
		profileID := actor.profileID
		if actor.profile != "" {
			if existing := profileIDs[actor.profile]; existing != "" {
				profileID = existing
			} else {
				if _, _, occupied := storage.LookupRecordByID(profiles.Records, profileID); occupied {
					continue
				}
				profiles.PutRecord(profileID, storage.Record{ID: profileID, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue(actor.profile)}})
			}
		}
		users.PutRecord(actor.id, storage.Record{ID: actor.id, Object: "User", Fields: map[string]storage.Value{
			"Name": storage.StringValue(actor.name), "UserType": storage.StringValue(actor.kind), "ProfileId": storage.IDValue(profileID),
		}})
	}
	view.Objects["User"] = users
	storage.RebuildObjectIndexes(&view, "User")
	view.Objects["Profile"] = profiles
	storage.RebuildObjectIndexes(&view, "Profile")
	return view
}

func projectedEventSubscriber(users storage.ObjectState) storage.Record {
	var actor storage.Record
	forPlatformUser(users, func(user storage.Record) {
		// An unidentified import does not say which of the two it is.
		if stored, found := users.Records[user.ID]; userString(user, "Name", "") == "Automated Process" && (!found || !unnamedAutomatedUser(stored) || storedProcessID(users) == user.ID) {
			actor = user
		}
	})
	return actor
}

// The two users share a profile ID but have no visible Profile relationship
// (g2p_rest_query/org.tsv:1258-1333). Fill omissions in the read view only.
func forPlatformUser(users storage.ObjectState, yield func(storage.Record)) {
	process, clean, count := storage.AutomatedUserInventory(users)
	profile := storage.ID("00e000000000lo1")
	for _, row := range []storage.Record{process, clean} {
		if value, _ := row.GetField("ProfileId"); value.ID != "" {
			profile = value.ID
			break
		}
	}
	// An import can omit both Name and Alias. It takes one of the two places
	// and keeps its Id. A lone one is the event user and already has its place.
	var unnamed []storage.ID
	for key, row := range users.Records {
		if key != process.ID && !row.System.IsDeleted && unnamedAutomatedUser(row) {
			unnamed = append(unnamed, key)
		}
	}
	slices.Sort(unnamed)
	project := func(row storage.Record, id storage.ID, name, alias string) {
		if row.ID == "" && len(unnamed) > 0 {
			row = users.Records[unnamed[0]].Clone()
			row.ID, unnamed = unnamed[0], unnamed[1:]
		} else if row.ID == "" {
			if count >= 2 {
				return
			}
			count++
			// An imported record can occupy either local key.
			for n := 1; users.HasRecordID(id); n++ {
				id = storage.ID(fmt.Sprintf("005%09d%s", n, id[12:]))
			}
			row = storage.Record{ID: id, Object: "User", Fields: map[string]storage.Value{}}
		} else {
			row = row.Clone()
		}
		for field, value := range map[string]storage.Value{
			"Name":           storage.StringValue(name),
			"Alias":          storage.StringValue(alias),
			"UserType":       storage.StringValue("AutomatedProcess"),
			"ProfileId":      storage.IDValue(profile),
			"IsActive":       storage.BooleanValue(true),
			"TimeZoneSidKey": storage.StringValue("America/Los_Angeles"),
			"LocaleSidKey":   storage.StringValue("en_US"),
		} {
			if _, ok := row.GetField(field); !ok && !row.HasExplicitNull(field) {
				row.Fields[field] = value
			}
		}
		yield(row)
	}
	project(process, "005000000000lo1", storage.AutomatedProcessName, storage.AutomatedProcessAlias)
	project(clean, "005000000000lo2", storage.DataCleanName, storage.DataCleanAlias)
}

func unnamedAutomatedUser(row storage.Record) bool {
	kind, _ := row.GetField("UserType")
	_, named := row.GetField("Name")
	_, aliased := row.GetField("Alias")
	return strings.EqualFold(kind.String, "AutomatedProcess") && !named && !aliased && !row.HasExplicitNull("Name") && !row.HasExplicitNull("Alias")
}

func storedProcessID(users storage.ObjectState) storage.ID {
	process, _ := storage.StoredAutomatedUsers(users)
	return process.ID
}

func (s *Server) capturedHistoricalUserRoutes() bool {
	return s.Source.Project.Root != "" && s.plainDeveloperRESTUsers()
}

func (s *Server) plainDeveloperRESTUsers() bool {
	if s.Org == nil {
		return false
	}
	profile, _ := storage.StandardDescribeCaptureProfile(s.Org.ResolvedFeaturesReadOnly())
	return profile == "P0"
}

func platformUserByID(users storage.ObjectState, id storage.ID) (storage.Record, bool) {
	if user, ok := users.Records[id]; ok {
		userType, _ := user.GetField("UserType")
		return user, !user.System.IsDeleted && userType.Kind == storage.ValueString && strings.EqualFold(userType.String, "AutomatedProcess")
	}
	var record storage.Record
	forPlatformUser(users, func(user storage.Record) {
		if storage.IDsEqual(user.ID, id) {
			record = user
		}
	})
	return record, record.ID != ""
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
