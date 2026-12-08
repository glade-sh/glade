package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// An internal author's record post defaults to InternalUsers (AccountFeed,
// native API 62.0 and 67.0). Apply it at insert time so every read sees the
// saved visibility and imported rows keep their supplied values.
func (e *Engine) applyRecordFeedVisibilityDefault(definition storage.ObjectDefinition, record *storage.Record) {
	if record.Object != "FeedItem" || definition.Fields["Visibility"].APIName == "" || record.HasExplicitNull("Visibility") {
		return
	}
	if _, supplied := record.GetField("Visibility"); supplied {
		return
	}
	parent, _ := record.GetField("ParentId")
	parentID := idFromStorageValue(parent)
	for name, object := range e.Org.Objects {
		// User profiles and Chatter groups have their own feed audience.
		if name == "User" || name == "CollaborationGroup" || object.Definition.KeyPrefix == "" ||
			!strings.HasPrefix(string(parentID), object.Definition.KeyPrefix) || !storage.IsKnownStandardObject(name+"Feed") {
			continue
		}
		if !e.recordFeedAuthorIsExternal() {
			record.Fields["Visibility"] = storage.StringValue("InternalUsers")
		}
		return
	}
}

func (e *Engine) recordFeedAuthorIsExternal() bool {
	_, user, _ := storage.LookupRecordByID(e.Org.Objects["User"].Records, e.systemUserID())
	portal, _ := user.GetField("IsPortalEnabled")
	profileID, _ := user.GetField("ProfileId")
	_, profile, _ := storage.LookupRecordByID(e.Org.Objects["Profile"].Records, idFromStorageValue(profileID))
	userType, _ := user.GetField("UserType")
	if userType.String == "" {
		userType, _ = profile.GetField("UserType")
	}
	switch strings.ToLower(userType.String) {
	case "cspliteportal", "powercustomersuccess", "customersuccess", "powerpartner", "guest":
		return true
	}
	licenseID, _ := profile.GetField("UserLicenseId")
	_, license, _ := storage.LookupRecordByID(e.Org.Objects["UserLicense"].Records, idFromStorageValue(licenseID))
	licenseName, _ := license.GetField("Name")
	return portal.Boolean || strings.EqualFold(licenseName.String, "Chatter External")
}
