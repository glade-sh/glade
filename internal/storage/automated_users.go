package storage

import (
	"reflect"
	"strings"
)

// Both platform identities have the same user type. A partial import may
// carry the name or just the alias (g2p_rest_query/org.tsv:1258-1295).
const (
	AutomatedProcessName  = "Automated Process"
	AutomatedProcessAlias = "autoproc"
	DataCleanName         = "Data.com Clean"
	DataCleanAlias        = "autocln"
)

// StoredAutomatedUsers returns the event principal and the cleaning user.
// Prefer an imported identity to the generated key, then use stable ID order.
func StoredAutomatedUsers(users ObjectState) (process, clean Record) {
	process, clean, _ = AutomatedUserInventory(users)
	return process, clean
}

// AutomatedUserInventory counts incomplete imports without assigning a role
// to an unidentified user. Only a recognized principal can run event code.
func AutomatedUserInventory(users ObjectState) (process, clean Record, count int) {
	for _, row := range users.Records {
		kind, _ := row.GetField("UserType")
		if row.System.IsDeleted || !strings.EqualFold(kind.String, "AutomatedProcess") {
			continue
		}
		count++
		name, _ := row.GetField("Name")
		alias, _ := row.GetField("Alias")
		// Older seeds filled the process name on alias-only cleaning users.
		if strings.EqualFold(alias.String, DataCleanAlias) && strings.EqualFold(name.String, AutomatedProcessName) {
			row = row.Clone()
			name = StringValue(DataCleanName)
			row.Fields["Name"] = name
		}
		var selected *Record
		switch {
		case strings.EqualFold(name.String, AutomatedProcessName), name.String == "" && strings.EqualFold(alias.String, AutomatedProcessAlias):
			selected = &process
		case strings.EqualFold(name.String, DataCleanName), name.String == "" && strings.EqualFold(alias.String, DataCleanAlias):
			selected = &clean
		default:
			continue
		}
		if selected.ID != "" && selected.ID != defaultAutomatedProcessUserID &&
			(row.ID == defaultAutomatedProcessUserID || row.ID >= selected.ID) {
			continue
		}
		*selected = row
	}
	if process.ID == "" {
		process = loneUnnamedAutomatedUser(users)
	}
	return process, clean, count
}

// A fixture may give the event user by its type alone. It is the process user
// when no other automated row lacks a name and an alias.
func loneUnnamedAutomatedUser(users ObjectState) (found Record) {
	for key, row := range users.Records {
		kind, _ := row.GetField("UserType")
		if row.System.IsDeleted || !strings.EqualFold(kind.String, "AutomatedProcess") {
			continue
		}
		_, named := row.GetField("Name")
		_, aliased := row.GetField("Alias")
		if !named && !aliased && !row.HasExplicitNull("Name") {
			if found.ID != "" {
				return Record{}
			}
			found = row
			found.ID = key
		}
	}
	return found
}

func ensureAutomatedProcess(org *OrgState, orgID ID) {
	users := org.Objects["User"]
	process, clean, count := AutomatedUserInventory(users)
	id := process.ID
	if id == "" {
		if count >= 2 || users.HasRecordID(defaultAutomatedProcessUserID) {
			return
		}
		id = defaultAutomatedProcessUserID
	} else if id != defaultAutomatedProcessUserID {
		RemoveSeededAutomatedProcessUser(org)
	}
	seed := automatedProcessSeed(id, orgID)
	if profile, _ := clean.GetField("ProfileId"); profile.ID != "" && id != defaultAutomatedProcessUserID {
		seed.Fields["ProfileId"] = profile
	}
	putSeedRecord(org, "User", seed)
	ensureAutomatedProcessLogin(org, id, clean.ID, true)
}

// RebindAutomatedProcessLogin updates only an untouched generated login.
// HTTP imports leave omitted user and login fields unset.
func RebindAutomatedProcessLogin(org *OrgState) {
	process, clean := StoredAutomatedUsers(org.Objects["User"])
	if process.ID != "" {
		ensureAutomatedProcessLogin(org, process.ID, clean.ID, false)
	}
}

func ensureAutomatedProcessLogin(org *OrgState, id, clean ID, seed bool) {
	login := Record{ID: "0Yw000000000002", Object: "UserLogin", Fields: map[string]Value{
		"UserId": IDValue(id), "IsFrozen": BooleanValue(false),
	}}
	// Only redirect a login still matching the old generated row.
	if old, ok := org.Objects["UserLogin"].Records[login.ID]; ok {
		previous := old.Fields["UserId"].ID
		if previous != id && (previous == defaultAutomatedProcessUserID || previous != "" && previous == clean) {
			expected := login.Clone()
			expected.Fields["UserId"] = IDValue(previous)
			stampSeedSystemFields(&expected)
			if reflect.DeepEqual(old, expected) {
				logins, _ := EnsureMutableObjectRecords(org, "UserLogin")
				logins.DeleteRecord(login.ID)
				org.Objects["UserLogin"] = *logins
				seed = true
			}
		}
	}
	if seed {
		putSeedRecord(org, "UserLogin", login)
	}
}
