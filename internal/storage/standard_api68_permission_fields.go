package storage

import (
	"strings"
	"sync"
)

// The API 68 Developer captures in subscriber-query/org.tsv establish these
// permission field membership changes relative to the shared describe catalog.
// The two objects have the same delta except for a legacy PermissionSet alias.
var developerAPI68PermissionFieldsAdded = []string{
	"PermissionsAccessDispatchConsoleMap",
	"PermissionsAgentforceSchedulingSupervisorView",
	"PermissionsAllowEmailIC",
	"PermissionsBillingInvoiceSuperUser",
	"PermissionsBotManageBots",
	"PermissionsBotManageBotsTrainingData",
	"PermissionsCreateWorkBadgeDefinition",
	"PermissionsCustomSidebarOnAllPages",
	"PermissionsEmbeddedMessagingAgent",
	"PermissionsEnterpriseAiHarnessSignupUser",
	"PermissionsFieldServiceCopilotActions",
	"PermissionsFieldServiceDispatcher",
	"PermissionsFieldServiceLastMile",
	"PermissionsFieldServiceMobileApp",
	"PermissionsFieldServiceScheduling",
	"PermissionsFieldServiceVoiceToForm",
	"PermissionsFieldServiceVoiceToRecordEdit",
	"PermissionsGISMapsEnabled",
	"PermissionsLifecycleManagementAPIUser",
	"PermissionsLightningOnFSMobile",
	"PermissionsManageC2CHighVolumePriming",
	"PermissionsManageDataMaskPolicies",
	"PermissionsManageSALifecycle",
	"PermissionsManageSecurityCommandCenter",
	"PermissionsModifyTransactionSecurityPolicies",
	"PermissionsOptOutGeoLocationTracking",
	"PermissionsProductAdmin",
	"PermissionsRebookWithAgentforceFromDispatchConsole",
	"PermissionsRunGlobalOptimization",
	"PermissionsRunInDayOptimization",
	"PermissionsRunResourceScheduleOptimization",
	"PermissionsSendExternalEmailAvailable",
	"PermissionsSetAdvancedOptimizationFilters",
	"PermissionsShowExplanationsForCandidateResults",
	"PermissionsShowPlannedRoute",
	"PermissionsShowPreWorkBriefGA",
	"PermissionsViewSALifecycle",
	"PermissionsWorkCalibrationUser",
	"PermissionsWorkDotComUserPerm",
}

var developerAPI68PermissionFieldsHidden = map[string]struct{}{
	"permissionsaddanalyticsremoteconnections":    {},
	"permissionsaddwavenotificationrecipients":    {},
	"permissionsautomaticactivitycapture":         {},
	"permissionscaneditdatapreprecipe":            {},
	"permissionscanmanagemaps":                    {},
	"permissionscanviewdatapreprecipe":            {},
	"permissionscontactinspectoruser":             {},
	"permissionsdelegatedportaluseradmin":         {},
	"permissionseditrepricing":                    {},
	"permissionsinsightsappadmin":                 {},
	"permissionsinsightsappdashboardeditor":       {},
	"permissionsinsightsappelteditor":             {},
	"permissionsinsightsappuploaduser":            {},
	"permissionsinsightsappuser":                  {},
	"permissionsinsightscreateapplication":        {},
	"permissionsleadinspectoruser":                {},
	"permissionsmanagecssusers":                   {},
	"permissionsmanagemobileappsecurity":          {},
	"permissionsmanagemyexternalusers":            {},
	"permissionsmanagepartners":                   {},
	"permissionsmanagestores":                     {},
	"permissionsmanagetemplatedapp":               {},
	"permissionsmicrobatching":                    {},
	"permissionsmobileappsecurity":                {},
	"permissionsmoderatenetworkfeeds":             {},
	"permissionsmoderatenetworkfiles":             {},
	"permissionsmoderatenetworkmessages":          {},
	"permissionsportalsuperuser":                  {},
	"permissionssalesforceiqinbox":                {},
	"permissionssalesforceiqinternal":             {},
	"permissionssharefileswithnetworks":           {},
	"permissionsstdautomaticactivitycapture":      {},
	"permissionsuseaddadjustment":                 {},
	"permissionsuseaddorderitemsummary":           {},
	"permissionsuseaddorderitemsummaryapis":       {},
	"permissionsuseadvanceddeliveryestimationapi": {},
	"permissionsusedeliveryestimationapis":        {},
	"permissionsuseexchangesapis":                 {},
	"permissionsusefulfillmentapis":               {},
	"permissionsuseinboxschedulingonbehalfof":     {},
	"permissionsuseomanalytics":                   {},
	"permissionsuseorderentry":                    {},
	"permissionsusepaymentcreditapis":             {},
	"permissionsuseregisterguestbuyerapi":         {},
	"permissionsuserepricing":                     {},
	"permissionsusereturnorder":                   {},
	"permissionsusereturnorderapis":               {},
	"permissionsuserouting":                       {},
	"permissionsusesubscriptionemails":            {},
	"permissionsusetemplatedapp":                  {},
	"permissionsviewcustomersentiment":            {},
	"permissionsviewglobalheader":                 {},
	"permissionsviewonlyembeddedappuser":          {},
	"permissionswavecommunityuser":                {},
	"permissionswavemanageprivateassetsuser":      {},
	"permissionswavetabulardownload":              {},
}

// AddStandardAPI68PermissionFields extends the caller's describe delta with
// permission field membership observed on the Developer inventory routes.
func AddStandardAPI68PermissionFields(fields map[string]Field, profile, object string) {
	if !StandardAPI68HasPermissionInventory(profile, object) {
		return
	}
	for name, field := range developerAPI68PermissionFieldDefinitions()[strings.ToLower(object)] {
		fields[name] = cloneField(field)
	}
}

// StandardAPI68PermissionFieldHidden reports a captured omission on the
// Profile or PermissionSet describe surface.
func StandardAPI68PermissionFieldHidden(profile, object, field string) bool {
	if !StandardAPI68HasPermissionInventory(profile, object) {
		return false
	}
	// The plain Developer baseline already omits this field; the Person
	// Accounts baseline retains it before the API 68 inventory projection.
	if profile == "P2" && strings.EqualFold(field, "PermissionsViewProductLimits") {
		return true
	}
	if strings.EqualFold(object, "PermissionSet") && strings.EqualFold(field, "PermissionsManageProfilesAndPerms") {
		return true
	}
	_, hidden := developerAPI68PermissionFieldsHidden[strings.ToLower(field)]
	return hidden
}

// StandardAPI68HasPermissionInventory reports an exact captured shape.
func StandardAPI68HasPermissionInventory(profile, object string) bool {
	return (profile == "P0" || profile == "P2") && (strings.EqualFold(object, "Profile") || strings.EqualFold(object, "PermissionSet"))
}

var developerAPI68PermissionFieldDefinitions = sync.OnceValue(func() map[string]map[string]Field {
	objects := make(map[string]map[string]Field, 2)
	for _, object := range []string{"Profile", "PermissionSet"} {
		fields := make(map[string]Field, len(developerAPI68PermissionFieldsAdded))
		for _, name := range developerAPI68PermissionFieldsAdded {
			if captured, known := standardDescribeFieldForName(object, name); known {
				fields[name] = describeField(captured)
				continue
			}
			// The Apex inventory observes non-null Boolean values for these
			// fields. No more detailed describe facets were captured.
			fields[name] = Field{APIName: name, Type: FieldBoolean, DisplayType: "BOOLEAN", Nillable: BoolFlag(false)}
		}
		objects[strings.ToLower(object)] = fields
	}
	return objects
})
