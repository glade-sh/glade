package storage

import (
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
	SeedProjectVisualforceSite(org, name, label, pathPrefix, active, false)
}

// SeedProjectVisualforceSite installs the deployed Site and its guest
// principal as setup data without enabling a hosted Site request. It resolves
// the guest by identity and always links the Site to it, so a link left by an
// earlier seed never survives.
func SeedProjectVisualforceSite(org *OrgState, name, label, pathPrefix string, active, repair bool) ID {
	licenseID := putDefaultSetupRecord(org, "UserLicense", "LicenseDefinitionKey", 4, map[string]Value{
		"Name": StringValue("Guest User License"), "LicenseDefinitionKey": StringValue("PID_Guest_User"),
	})
	profile := profileSeedFieldsWithUserType(label+" Profile", licenseID, "Guest")
	profile["PermissionsViewAllData"] = BooleanValue(false)
	// A profile declared with another license only shares the name.
	profileID := putDefaultSetupRecordMatching(org, "Profile", 1, profile, func(record Record) bool {
		userType, license := record.Fields["UserType"].String, record.Fields["UserLicenseId"].ID
		return strings.EqualFold(record.Fields["Name"].String, label+" Profile") &&
			(userType == "" || userType == "Guest") && (license == "" || IDsEqual(license, licenseID))
	})

	// Usernames are unique, and a user of another type can hold this one.
	const domain = "@site-guest.example.invalid"
	login := strings.ToLower(name) + domain
	sameSite := func(site Record) bool {
		return site.Fields["SiteType"].String == "Visualforce" && strings.EqualFold(site.Fields["Name"].String, name)
	}
	held := func() bool {
		for id, user := range org.Objects["User"].Records {
			if !strings.EqualFold(user.Fields["Username"].String, login) {
				continue
			}
			if user.Fields["UserType"].String != "Guest" {
				return true
			}
			if !repair {
				continue
			}
			for _, site := range org.Objects["Site"].Records {
				if IDsEqual(site.Fields["GuestUserId"].ID, id) && !sameSite(site) {
					return true
				}
			}
		}
		return false
	}
	for suffix := 2; held(); suffix++ {
		login = strings.ToLower(name) + strconv.Itoa(suffix) + domain
	}
	userID := putDefaultSetupRecordMatching(org, "User", 1, map[string]Value{
		"Username": StringValue(login), "Email": StringValue(login), "Alias": StringValue("guest"),
		"LastName": StringValue(label + " Site Guest User"), "ProfileId": IDValue(profileID),
		"UserType": StringValue("Guest"), "IsActive": BooleanValue(active),
		"LocaleSidKey": StringValue("en_US"), "LanguageLocaleKey": StringValue("en_US"),
		"TimeZoneSidKey": StringValue("UTC"), "EmailEncodingKey": StringValue("UTF-8"),
	}, func(record Record) bool {
		return record.Fields["UserType"].String == "Guest" && strings.EqualFold(record.Fields["Username"].String, login)
	})
	// A guest found by username keeps the profile it already has.
	SeedSiteGuestPermissionInventory(org, org.Objects["User"].Records[userID].Fields["ProfileId"].ID, userID, licenseID)

	siteID := putDefaultSetupRecordMatching(org, "Site", 1, map[string]Value{
		"Name": StringValue(name), "MasterLabel": StringValue(label), "SiteType": StringValue("Visualforce"),
		"UrlPathPrefix": StringValue(pathPrefix), "AdminId": IDValue(ID(DefaultUserID)),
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

// SeedSiteGuestPermissionInventory installs the setup rows for a Site guest's profile.
func SeedSiteGuestPermissionInventory(org *OrgState, profileID, userID, licenseID ID) {
	profileKey := ID18(string(profileID))
	setID := putDefaultSetupRecordMatching(org, "PermissionSet", 1, map[string]Value{
		"Name": StringValue("X" + profileKey), "Label": StringValue(profileKey),
		"Type": StringValue("Profile"), "IsCustom": BooleanValue(true),
		"IsOwnedByProfile": BooleanValue(true), "ProfileId": IDValue(profileID), "LicenseId": IDValue(licenseID),
		"PermissionsViewAllData": BooleanValue(false), "PermissionsModifyAllData": BooleanValue(false),
	}, func(record Record) bool {
		return record.Fields["IsOwnedByProfile"].Boolean && IDsEqual(record.Fields["ProfileId"].ID, profileID)
	})
	putDefaultSetupRecordMatching(org, "PermissionSetAssignment", 1, map[string]Value{
		"AssigneeId": IDValue(userID), "PermissionSetId": IDValue(setID),
	}, func(record Record) bool {
		return IDsEqual(record.Fields["AssigneeId"].ID, userID) && IDsEqual(record.Fields["PermissionSetId"].ID, setID) &&
			record.Fields["PermissionSetGroupId"].ID == ""
	})

	// The captured Site guest has the same Account and Contact field grants
	// as the built-in administrator, with zero explicit object grants.
	for _, grant := range loadStandardProfileFieldPermissions() {
		if grant.Profile != "System Administrator" || (grant.Object != "Account" && grant.Object != "Contact") {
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
