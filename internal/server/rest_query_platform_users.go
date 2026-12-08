package server

import (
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
	forPlatformUser(stored, includeServiceUsers, func(record storage.Record) { users.PutRecord(record.ID, record) })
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

// Stored platform users stand in for the synthetic rows and retain their IDs.
func forPlatformUser(users storage.ObjectState, shareProfile bool, yield func(storage.Record)) {
	present := make(map[string]bool, 2)
	automated := 0
	automatedProfile := storage.ID("00e000000000lo1")
	for _, row := range users.Records {
		userType, _ := row.GetField("UserType")
		if userType.Kind == storage.ValueString && strings.EqualFold(userType.String, "AutomatedProcess") {
			automated++
			name, _ := row.GetField("Name")
			present[strings.ToLower(name.String)] = true
			if shareProfile && strings.EqualFold(name.String, "Automated Process") {
				if profile, _ := row.GetField("ProfileId"); profile.ID != "" {
					automatedProfile = profile.ID
				}
			}
		}
	}
	for _, user := range []struct {
		id, profile storage.ID
		name        string
	}{
		{"005000000000lo1", "00e000000000lo1", "Automated Process"},
		{"005000000000lo2", "00e000000000lo2", "Data.com Clean"},
	} {
		if automated >= 2 {
			break
		}
		if _, _, occupied := storage.LookupRecordByID(users.Records, user.id); occupied || present[strings.ToLower(user.name)] {
			continue
		}
		automated++
		profile := user.profile
		if shareProfile {
			profile = automatedProfile
		}
		yield(storage.Record{
			ID:     user.id,
			Object: "User",
			Fields: map[string]storage.Value{
				"Name":      storage.StringValue(user.name),
				"UserType":  storage.StringValue("AutomatedProcess"),
				"ProfileId": storage.IDValue(profile),
			},
		})
	}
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
	forPlatformUser(users, false, func(user storage.Record) {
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
