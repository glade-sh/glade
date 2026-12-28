package storage

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// OrderSiteGuestsLast keeps the order within each group. Site guests have
// fixed or counter-based IDs that sort before the users they were added to.
// The local guest survives replacement of the fallback Site.
func OrderSiteGuestsLast(org *OrgState, users []Record) {
	if len(users) < 2 {
		return
	}
	sites := org.Objects["Site"].Records
	guestIDs := make(map[ID]bool, len(sites)+1)
	guestIDs[localSiteGuestID] = true
	for _, site := range sites {
		if id := site.Fields["GuestUserId"].ID; id != "" {
			guestIDs[IDIdentityKey(id)] = true
		}
	}
	var guests []Record
	for i, user := range users {
		if guestIDs[IDIdentityKey(user.ID)] && strings.EqualFold(user.Fields["UserType"].String, "Guest") {
			guests = append(guests, user)
		} else if len(guests) != 0 {
			users[i-len(guests)] = user
		}
	}
	copy(users[len(users)-len(guests):], guests)
}

// SeedInitialProjectVisualforceSite replaces the transient fallback when
// constructing a fresh project org with a deployed Site.
func SeedInitialProjectVisualforceSite(org *OrgState, name, label, pathPrefix string, active bool) {
	if fallback, exists := org.Objects["Site"].Records[localSiteID]; exists &&
		fallback.Fields["Name"].String == "LocalSite" && fallback.Fields["SiteType"].String == "ChatterNetwork" {
		sites := mutableSeedObject(org, "Site")
		sites.DeleteRecord(localSiteID)
		org.Objects["Site"] = sites
	}
	SeedProjectVisualforceSite(org, name, label, pathPrefix, active, false, nil, "")
}

// SeedProjectVisualforceSite installs the deployed Site and its guest
// principal as setup data without enabling a hosted Site request. It resolves
// the guest by identity and always links the Site to it, so a link left by an
// earlier seed never survives.
func SeedProjectVisualforceSite(org *OrgState, name, label, pathPrefix string, active, repair bool, projectOrg *OrgState, projectGuestID ID) ID {
	profileID, licenseID := seedSiteGuestProfile(org, label)

	// Usernames are unique, and a user of another type can hold this one.
	const domain = "@site-guest.example.invalid"
	local := strings.ToLower(name)
	login := local + domain
	sameSite := func(site Record) bool {
		return site.Fields["SiteType"].String == "Visualforce" && strings.EqualFold(site.Fields["Name"].String, name)
	}
	guestFields := map[string]Value{
		"Username": StringValue(login), "Email": StringValue(login), "Alias": StringValue("guest"),
		"LastName": StringValue(label + " Site Guest User"), "ProfileId": IDValue(profileID),
		"UserType": StringValue("Guest"), "IsActive": BooleanValue(active),
		"LocaleSidKey": StringValue("en_US"), "LanguageLocaleKey": StringValue("en_US"),
		"TimeZoneSidKey": StringValue("UTC"), "EmailEncodingKey": StringValue("UTF-8"),
	}
	held := func() bool {
		for id, user := range org.Objects["User"].Records {
			if !strings.EqualFold(user.Fields["Username"].String, login) {
				continue
			}
			if user.Fields["UserType"].String != "Guest" {
				return true
			}
			// A live Site owns its guest even when its login has changed.
			for _, site := range org.Objects["Site"].Records {
				if !site.System.IsDeleted && IDsEqual(site.Fields["GuestUserId"].ID, id) && !sameSite(site) {
					return true
				}
			}
		}
		return false
	}
	for suffix := 2; held(); suffix++ {
		login = local + strconv.Itoa(suffix) + domain
	}
	guestFields["Username"], guestFields["Email"] = StringValue(login), StringValue(login)
	userID := putDefaultSetupRecordMatching(org, "User", 1, guestFields, func(record Record) bool {
		return record.Fields["UserType"].String == "Guest" && strings.EqualFold(record.Fields["Username"].String, login)
	})
	if repair {
		RepairSiteGuestSetup(org, userID, label, projectOrg, projectGuestID)
	} else {
		// A guest found by username keeps the profile it already has.
		guestProfileID := org.Objects["User"].Records[userID].Fields["ProfileId"].ID
		seedSiteGuestPermissionInventory(org, guestProfileID, userID, licenseID, projectOrg, projectGuestID)
	}

	prefix := NullValue()
	if pathPrefix != "" {
		prefix = StringValue(pathPrefix)
	}
	siteID := putDefaultSetupRecordMatching(org, "Site", 1, map[string]Value{
		"Name": StringValue(name), "MasterLabel": StringValue(label), "SiteType": StringValue("Visualforce"),
		"UrlPathPrefix": prefix, "AdminId": IDValue(ID(DefaultUserID)),
		"GuestUserId": IDValue(userID), "IsActive": BooleanValue(active),
	}, sameSite)
	sites := mutableSeedObject(org, "Site")
	if site := sites.Records[siteID]; !IDsEqual(site.Fields["GuestUserId"].ID, userID) {
		site.Fields["GuestUserId"] = IDValue(userID)
		delete(site.ExplicitNulls, "GuestUserId")
		sites.PutRecord(siteID, site)
		org.Objects["Site"] = sites
	}
	return userID
}

func siteGuestLicense(record Record) bool {
	return !record.System.IsDeleted && strings.EqualFold(record.Fields["LicenseDefinitionKey"].String, "PID_Guest_User")
}

func seedSiteGuestProfile(org *OrgState, label string) (ID, ID) {
	licenseID := putDefaultSetupRecordMatching(org, "UserLicense", 4, map[string]Value{
		"Name": StringValue("Guest User License"), "LicenseDefinitionKey": StringValue("PID_Guest_User"),
	}, siteGuestLicense)
	profile := profileSeedFieldsWithUserType(label+" Profile", licenseID, "Guest")
	profile["PermissionsViewAllData"] = BooleanValue(false)
	// A profile declared with another license only shares the name.
	profileID := putDefaultSetupRecordMatching(org, "Profile", 1, profile, func(record Record) bool {
		userType, license := record.Fields["UserType"].String, record.Fields["UserLicenseId"].ID
		return !record.System.IsDeleted && strings.EqualFold(record.Fields["Name"].String, label+" Profile") &&
			(userType == "" || userType == "Guest") && (license == "" || IDsEqual(license, licenseID))
	})
	// Default seeding fills absent keys but preserves explicit nulls.
	saved := org.Objects["Profile"].Records[profileID]
	if saved.Fields["UserType"].String == "" || saved.Fields["UserLicenseId"].ID == "" ||
		saved.HasExplicitNull("UserType") || saved.HasExplicitNull("UserLicenseId") {
		saved = saved.Clone()
		saved.Fields["UserType"] = profile["UserType"]
		saved.Fields["UserLicenseId"] = profile["UserLicenseId"]
		for field := range saved.ExplicitNulls {
			if strings.EqualFold(field, "UserType") || strings.EqualFold(field, "UserLicenseId") {
				delete(saved.ExplicitNulls, field)
			}
		}
		profiles := mutableSeedObject(org, "Profile")
		profiles.PutRecord(profileID, saved)
		org.Objects["Profile"] = profiles
	}
	return profileID, licenseID
}

func siteGuestFieldGrant(grant capturedProfileFieldPermission) bool {
	return grant.Profile == "System Administrator" && (grant.Object == "Account" || grant.Object == "Contact")
}

func siteGuestPermissionSetFields(profileID, licenseID ID) map[string]Value {
	profileKey := ID18(string(profileID))
	return map[string]Value{
		"Name": StringValue("X" + profileKey), "Label": StringValue(profileKey),
		"Type": StringValue("Profile"), "IsCustom": BooleanValue(true),
		"IsOwnedByProfile": BooleanValue(true), "ProfileId": IDValue(profileID), "LicenseId": IDValue(licenseID),
		"PermissionsViewAllData": BooleanValue(false), "PermissionsModifyAllData": BooleanValue(false),
	}
}

// A linked guest can have a custom profile. Keep it if its license is valid.
func savedSiteGuestProfile(org *OrgState, guest Record) (ID, ID, bool) {
	profileID, profile, found := LookupRecordByID(org.Objects["Profile"].Records, guest.Fields["ProfileId"].ID)
	if !found || profile.System.IsDeleted || profile.Fields["UserType"].String != "Guest" ||
		profile.HasExplicitNull("UserType") || profile.HasExplicitNull("UserLicenseId") {
		return "", "", false
	}
	licenseID, license, found := LookupRecordByID(org.Objects["UserLicense"].Records, profile.Fields["UserLicenseId"].ID)
	return profileID, licenseID, found && siteGuestLicense(license)
}

// Deleted assignments keep their IDs but cannot satisfy a live link.
func directGuestAssignment(row Record, guestID ID) bool {
	return !row.System.IsDeleted && IDsEqual(row.Fields["AssigneeId"].ID, guestID) && row.Fields["PermissionSetGroupId"].ID == ""
}

// SiteGuestNeedsRepair checks the setup links left by an older local seed.
func SiteGuestNeedsRepair(org *OrgState, guest Record) bool {
	profileID, licenseID, valid := savedSiteGuestProfile(org, guest)
	if !valid {
		return true
	}
	var assigned ID
	for _, row := range org.Objects["PermissionSetAssignment"].Records {
		if !directGuestAssignment(row, guest.ID) {
			continue
		}
		id, set, found := LookupRecordByID(org.Objects["PermissionSet"].Records, row.Fields["PermissionSetId"].ID)
		if !found || !set.Fields["IsOwnedByProfile"].Boolean {
			continue
		}
		if set.System.IsDeleted || assigned != "" ||
			!IDsEqual(set.Fields["ProfileId"].ID, profileID) || !IDsEqual(set.Fields["LicenseId"].ID, licenseID) {
			return true
		}
		assigned = id
	}
	// A grant deleted from an assigned set stays deleted.
	return assigned == ""
}

// RepairSiteGuestSetup keeps the guest and unrelated assignments. Only a
// direct assignment to a profile-owned set follows the guest's profile.
func RepairSiteGuestSetup(org *OrgState, userID ID, label string, projectOrg *OrgState, projectGuestID ID) {
	userID, guest, found := LookupRecordByID(org.Objects["User"].Records, userID)
	if !found || guest.Fields["UserType"].String != "Guest" {
		return
	}
	profileID, licenseID, valid := savedSiteGuestProfile(org, guest)
	if !valid {
		profileID, licenseID = seedSiteGuestProfile(org, label)
		users := mutableSeedObject(org, "User")
		guest = guest.Clone()
		guest.Fields["ProfileId"] = IDValue(profileID)
		delete(guest.ExplicitNulls, "ProfileId")
		users.PutRecord(userID, guest)
		org.Objects["User"] = users
	}
	// Grants come with a new assignment. An assigned set is left as saved.
	setID, added := seedSiteGuestAssignment(org, profileID, userID, licenseID)
	if added {
		seedSiteGuestGrants(org, profileID, setID, projectOrg, projectGuestID)
	}
	sets := mutableSeedObject(org, "PermissionSet")
	if set := sets.Records[setID]; !IDsEqual(set.Fields["LicenseId"].ID, licenseID) {
		set = set.Clone()
		set.Fields["LicenseId"] = IDValue(licenseID)
		delete(set.ExplicitNulls, "LicenseId")
		sets.PutRecord(setID, set)
		org.Objects["PermissionSet"] = sets
	}
	assignments := mutableSeedObject(org, "PermissionSetAssignment")
	kept := false
	for _, id := range slices.Sorted(assignments.RecordIDs()) {
		row := assignments.Records[id]
		if !directGuestAssignment(row, userID) {
			continue
		}
		otherID, set, found := LookupRecordByID(sets.Records, row.Fields["PermissionSetId"].ID)
		if !found || !set.Fields["IsOwnedByProfile"].Boolean {
			continue
		}
		if !kept && IDsEqual(otherID, setID) {
			kept = true
			continue
		}
		assignments.DeleteRecord(id)
	}
	org.Objects["PermissionSetAssignment"] = assignments
}

func seedSiteGuestPermissionInventory(org *OrgState, profileID, userID, licenseID ID, projectOrg *OrgState, projectGuestID ID) ID {
	setID, _ := seedSiteGuestAssignment(org, profileID, userID, licenseID)
	seedSiteGuestGrants(org, profileID, setID, projectOrg, projectGuestID)
	return setID
}

// seedSiteGuestAssignment gives the guest its profile's permission set and
// reports whether the assignment was missing.
func seedSiteGuestAssignment(org *OrgState, profileID, userID, licenseID ID) (ID, bool) {
	setID := putDefaultSetupRecordMatching(org, "PermissionSet", 1, siteGuestPermissionSetFields(profileID, licenseID), func(record Record) bool {
		return !record.System.IsDeleted && record.Fields["IsOwnedByProfile"].Boolean && IDsEqual(record.Fields["ProfileId"].ID, profileID)
	})
	assigned := func(record Record) bool {
		return directGuestAssignment(record, userID) && IDsEqual(record.Fields["PermissionSetId"].ID, setID)
	}
	added := true
	for _, row := range org.Objects["PermissionSetAssignment"].Records {
		if assigned(row) {
			added = false
			break
		}
	}
	putDefaultSetupRecordMatching(org, "PermissionSetAssignment", 1, map[string]Value{
		"AssigneeId": IDValue(userID), "PermissionSetId": IDValue(setID),
	}, assigned)
	return setID, added
}

func seedSiteGuestGrants(org *OrgState, profileID, setID ID, projectOrg *OrgState, projectGuestID ID) {
	// Cold load applies profile metadata before adding the Site defaults.
	for _, grant := range missingProjectSiteGuestGrants(org, projectOrg, profileID, projectGuestID, setID) {
		fields := maps.Clone(grant.row.Fields)
		fields["ParentId"] = IDValue(setID)
		putDefaultSetupRecordMatching(org, grant.object, 1, fields, func(record Record) bool {
			return !record.System.IsDeleted && IDsEqual(record.Fields["ParentId"].ID, setID) &&
				strings.EqualFold(record.Fields[grant.key].String, fields[grant.key].String)
		})
	}

	// The captured Site guest has the same Account and Contact field grants
	// as the built-in administrator, with zero explicit object grants.
	for _, grant := range loadStandardProfileFieldPermissions() {
		if !siteGuestFieldGrant(grant) {
			continue
		}
		putDefaultSetupRecordMatching(org, "FieldPermissions", 1, map[string]Value{
			"ParentId": IDValue(setID), "SobjectType": StringValue(grant.Object), "Field": StringValue(grant.Field),
			"PermissionsRead": BooleanValue(grant.Read), "PermissionsEdit": BooleanValue(grant.Edit),
		}, func(record Record) bool {
			return !record.System.IsDeleted && IDsEqual(record.Fields["ParentId"].ID, setID) &&
				strings.EqualFold(record.Fields["Field"].String, grant.Field)
		})
	}
}

type siteGuestGrant struct {
	object, key string
	row         Record
}

// Use the deployed profile only when it belongs to the saved guest.
// Match grants by their natural keys and leave existing edits alone.
func missingProjectSiteGuestGrants(org, projectOrg *OrgState, profileID, projectGuestID, setID ID) []siteGuestGrant {
	if projectOrg == nil {
		return nil
	}
	_, guest, _ := LookupRecordByID(projectOrg.Objects["User"].Records, projectGuestID)
	sourceProfileID, _, valid := savedSiteGuestProfile(projectOrg, guest)
	_, saved, found := LookupRecordByID(org.Objects["Profile"].Records, profileID)
	source := projectOrg.Objects["Profile"].Records[sourceProfileID]
	if !valid || !found || !strings.EqualFold(saved.Fields["Name"].String, source.Fields["Name"].String) {
		return nil
	}
	var missing []siteGuestGrant
	for sourceSetID, set := range projectOrg.Objects["PermissionSet"].Records {
		if set.System.IsDeleted || !set.Fields["IsOwnedByProfile"].Boolean || !IDsEqual(set.Fields["ProfileId"].ID, sourceProfileID) {
			continue
		}
		for _, grant := range []struct{ object, key string }{
			{"ObjectPermissions", "SobjectType"},
			{"FieldPermissions", "Field"},
		} {
			present := make(map[string]bool)
			for _, row := range org.Objects[grant.object].Records {
				if !row.System.IsDeleted && IDsEqual(row.Fields["ParentId"].ID, setID) {
					present[strings.ToLower(row.Fields[grant.key].String)] = true
				}
			}
			rows := projectOrg.Objects[grant.object].Records
			var grantIDs []ID
			for id, row := range rows {
				if !row.System.IsDeleted && IDsEqual(row.Fields["ParentId"].ID, sourceSetID) &&
					!present[strings.ToLower(row.Fields[grant.key].String)] {
					grantIDs = append(grantIDs, id)
				}
			}
			slices.Sort(grantIDs)
			for _, id := range grantIDs {
				missing = append(missing, siteGuestGrant{grant.object, grant.key, rows[id]})
			}
		}
		break
	}
	return missing
}
