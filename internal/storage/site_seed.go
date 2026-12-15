package storage

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// SeedInitialProjectVisualforceSite replaces the transient fallback when
// constructing a fresh project org with a deployed Site.
func SeedInitialProjectVisualforceSite(org *OrgState, name, label, pathPrefix string, active bool) {
	if fallback, exists := org.Objects["Site"].Records[localSiteID]; exists &&
		fallback.Fields["Name"].String == "LocalSite" && fallback.Fields["SiteType"].String == "ChatterNetwork" {
		sites := mutableSeedObject(org, "Site")
		sites.DeleteRecord(localSiteID)
		org.Objects["Site"] = sites
	}
	SeedProjectVisualforceSite(org, name, label, pathPrefix, active, false, false, nil, "")
}

// SeedProjectVisualforceSite installs the deployed Site and its guest
// principal as setup data without enabling a hosted Site request. It resolves
// the guest by identity and always links the Site to it, so a link left by an
// earlier seed never survives.
func SeedProjectVisualforceSite(org *OrgState, name, label, pathPrefix string, active, repair, deploying bool, projectOrg *OrgState, projectGuestID ID) ID {
	licenseID := putDefaultSetupRecord(org, "UserLicense", "LicenseDefinitionKey", 4, map[string]Value{
		"Name": StringValue("Guest User License"), "LicenseDefinitionKey": StringValue("PID_Guest_User"),
	})
	profile := profileSeedFieldsWithUserType(label+" Profile", licenseID, "Guest")
	profile["PermissionsViewAllData"] = BooleanValue(false)
	// A profile declared with another license only shares the name.
	reusedProfile := false
	profileID := putDefaultSetupRecordMatching(org, "Profile", 1, profile, func(record Record) bool {
		userType, license := record.Fields["UserType"].String, record.Fields["UserLicenseId"].ID
		reusedProfile = strings.EqualFold(record.Fields["Name"].String, label+" Profile") &&
			(userType == "" || userType == "Guest") && (license == "" || IDsEqual(license, licenseID))
		return reusedProfile
	})
	splitCollision := deploying && active && !reusedProfile

	// Usernames are unique, and a user of another type can hold this one.
	const domain = "@site-guest.example.invalid"
	local := strings.ToLower(name)
	login := local + domain
	sameSite := func(site Record) bool {
		return site.Fields["SiteType"].String == "Visualforce" && strings.EqualFold(site.Fields["Name"].String, name)
	}
	if splitCollision {
		for _, user := range org.Objects["User"].Records {
			if strings.EqualFold(user.Fields["Username"].String, local+"2"+domain) {
				splitCollision = false
				break
			}
		}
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
			if !repair && !splitCollision {
				continue
			}
			for _, site := range org.Objects["Site"].Records {
				if IDsEqual(site.Fields["GuestUserId"].ID, id) && !sameSite(site) &&
					(repair || site.Fields["SiteType"].String == "Visualforce" && site.Fields["IsActive"].Boolean &&
						user.Fields["IsActive"].Boolean && hasSiteGuestSeedFields(user, guestFields) &&
						hasSiteGuestInventory(org, user.Fields["ProfileId"].ID, id, licenseID)) {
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
	// A guest found by username keeps the profile it already has.
	guestProfileID := org.Objects["User"].Records[userID].Fields["ProfileId"].ID
	if repair || reusedProfile || !IDsEqual(guestProfileID, profileID) {
		projectOrg = nil
	}
	seedSiteGuestPermissionInventory(org, guestProfileID, userID, licenseID, projectOrg, projectGuestID)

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

// A saved guest with incomplete setup data is outside the collision capture.
func hasSiteGuestInventory(org *OrgState, profileID, userID, licenseID ID) bool {
	_, profile, found := LookupRecordByID(org.Objects["Profile"].Records, profileID)
	if !found || profile.Fields["UserType"].String != "Guest" || !IDsEqual(profile.Fields["UserLicenseId"].ID, licenseID) {
		return false
	}
	for _, assignment := range org.Objects["PermissionSetAssignment"].Records {
		if !IDsEqual(assignment.Fields["AssigneeId"].ID, userID) || assignment.Fields["PermissionSetGroupId"].ID != "" {
			continue
		}
		setID, set, found := LookupRecordByID(org.Objects["PermissionSet"].Records, assignment.Fields["PermissionSetId"].ID)
		if !found || !set.Fields["IsOwnedByProfile"].Boolean || !IDsEqual(set.Fields["ProfileId"].ID, profileID) ||
			!hasSiteGuestSeedFields(set, siteGuestPermissionSetFields(profileID, licenseID)) {
			continue
		}
		fields := make(map[string]bool)
		for _, field := range org.Objects["FieldPermissions"].Records {
			if IDsEqual(field.Fields["ParentId"].ID, setID) && field.Fields["SobjectType"].String != "" &&
				field.Fields["PermissionsRead"].Kind == ValueBoolean && field.Fields["PermissionsEdit"].Kind == ValueBoolean {
				fields[strings.ToLower(field.Fields["Field"].String)] = true
			}
		}
		for _, grant := range loadStandardProfileFieldPermissions() {
			if siteGuestFieldGrant(grant) && !fields[strings.ToLower(grant.Field)] {
				return false
			}
		}
		return true
	}
	return false
}

func siteGuestFieldGrant(grant capturedProfileFieldPermission) bool {
	return grant.Profile == "System Administrator" && (grant.Object == "Account" || grant.Object == "Contact")
}

func hasSiteGuestSeedFields(record Record, defaults map[string]Value) bool {
	for field := range defaults {
		if _, present := record.Fields[field]; !present {
			return false
		}
	}
	return true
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

// SeedSiteGuestPermissionInventory installs the setup rows for a Site guest's profile.
func SeedSiteGuestPermissionInventory(org *OrgState, profileID, userID, licenseID ID) {
	seedSiteGuestPermissionInventory(org, profileID, userID, licenseID, nil, "")
}

func seedSiteGuestPermissionInventory(org *OrgState, profileID, userID, licenseID ID, projectOrg *OrgState, projectGuestID ID) {
	setID := putDefaultSetupRecordMatching(org, "PermissionSet", 1, siteGuestPermissionSetFields(profileID, licenseID), func(record Record) bool {
		return record.Fields["IsOwnedByProfile"].Boolean && IDsEqual(record.Fields["ProfileId"].ID, profileID)
	})
	putDefaultSetupRecordMatching(org, "PermissionSetAssignment", 1, map[string]Value{
		"AssigneeId": IDValue(userID), "PermissionSetId": IDValue(setID),
	}, func(record Record) bool {
		return IDsEqual(record.Fields["AssigneeId"].ID, userID) && IDsEqual(record.Fields["PermissionSetId"].ID, setID) &&
			record.Fields["PermissionSetGroupId"].ID == ""
	})

	// Cold load applies profile metadata before adding the Site defaults.
	if projectOrg != nil {
		seedProjectSiteGuestGrants(org, projectOrg, projectGuestID, setID)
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
			return IDsEqual(record.Fields["ParentId"].ID, setID) && strings.EqualFold(record.Fields["Field"].String, grant.Field)
		})
	}
}

// Resolve the project Site guest's profile before copying its grants to the saved set.
func seedProjectSiteGuestGrants(org, projectOrg *OrgState, projectGuestID, setID ID) {
	_, guest, _ := LookupRecordByID(projectOrg.Objects["User"].Records, projectGuestID)
	sourceProfileID := guest.Fields["ProfileId"].ID
	if sourceProfileID == "" {
		return
	}
	for sourceSetID, set := range projectOrg.Objects["PermissionSet"].Records {
		if !set.Fields["IsOwnedByProfile"].Boolean || !IDsEqual(set.Fields["ProfileId"].ID, sourceProfileID) {
			continue
		}
		for _, grant := range []struct{ object, key string }{
			{"ObjectPermissions", "SobjectType"},
			{"FieldPermissions", "Field"},
		} {
			rows := projectOrg.Objects[grant.object].Records
			var grantIDs []ID
			for id, row := range rows {
				if IDsEqual(row.Fields["ParentId"].ID, sourceSetID) {
					grantIDs = append(grantIDs, id)
				}
			}
			slices.Sort(grantIDs)
			for _, id := range grantIDs {
				fields := maps.Clone(rows[id].Fields)
				fields["ParentId"] = IDValue(setID)
				putDefaultSetupRecordMatching(org, grant.object, 1, fields, func(record Record) bool {
					return IDsEqual(record.Fields["ParentId"].ID, setID) &&
						strings.EqualFold(record.Fields[grant.key].String, fields[grant.key].String)
				})
			}
		}
		return
	}
}
