package storage

import "strings"

// LicenseObjectPermission is one default object permission row of a license.
type LicenseObjectPermission struct {
	Object                     string
	Read, Create, Edit, Delete bool
}

// licenseDefaultObjectPermissions are the ObjectPermissions rows a deployed
// profile owns from its user license alone, whatever the profile file lists
// (custom_profile_unlisted_object_access, API 62.0 and 67.0). A row the
// profile file lists is never replaced.
var licenseDefaultObjectPermissions = map[string][]LicenseObjectPermission{
	"salesforce platform": {
		{"Account", true, true, true, true}, {"AuthorizationForm", true, true, true, true},
		{"AuthorizationFormDataUse", true, true, true, true}, {"AuthorizationFormText", true, true, true, true},
		{"BusinessBrand", true, true, true, true}, {"CommSubscription", true, true, true, true},
		{"CommSubscriptionChannelType", true, true, true, true}, {"CommSubscriptionTiming", true, true, true, true},
		{"Contact", true, true, true, true}, {"ContactPointEmail", true, true, true, true},
		{"ContactPointPhone", true, true, true, true}, {"ContactPointTypeConsent", true, false, true, false},
		{"Customer", true, true, true, true}, {"DandBCompany", true, false, false, false},
		{"DataUseLegalBasis", true, true, true, true}, {"DataUsePurpose", true, true, true, true},
		{"Document", true, true, true, true}, {"EngagementChannelType", true, true, true, true},
		{"Idea", true, true, false, false}, {"Individual", true, true, true, true},
		{"PartyConsent", true, false, true, false}, {"PushTopic", true, true, true, true},
		{"Seller", true, true, true, true}, {"StreamingChannel", true, true, true, true},
		{"UserDefinedLabel", true, true, true, true}, {"UserExternalCredential", true, true, true, true},
	},
	"salesforce": {
		{"ContractLineItem", true, false, false, false}, {"QuickText", true, false, false, false},
		{"ServiceContract", true, false, false, false},
	},
}

// LicenseDefaultObjectPermissions returns the default rows of a user license.
func LicenseDefaultObjectPermissions(license string) []LicenseObjectPermission {
	return licenseDefaultObjectPermissions[strings.ToLower(strings.TrimSpace(license))]
}
