package server

import (
	"github.com/glade-sh/glade/internal/storage"
	"strings"
	"sync"
)

// Developer User describe and record links use the same ordered projection.
// The API 67 catalog supplies the base order. Registration and retirement
// boundaries below come from the API 50–68 native User describe sweep.
var userRESTFieldIntroductions = map[string]int{
	"UserPreferencesSendListEmailThroughExternalService":     52,
	"UserPreferencesReverseOpenActivitiesView":               53,
	"UserPreferencesShowTerritoryTimeZoneShifts":             53,
	"UserPreferencesHasSentWarningEmail":                     54,
	"UserPreferencesShowForecastingChangeSignals":            54,
	"UserPreferencesHasSentWarningEmail238":                  55,
	"UserPreferencesHasSentWarningEmail240":                  56,
	"UserPreferencesLiveAgentMiawSetupDeflection":            59,
	"UserPreferencesShowForecastingRoundedAmounts":           59,
	"UserPreferencesActionLauncherEinsteinGptConsent":        62,
	"UserPreferencesAssistiveActionsEnabledInActionLauncher": 62,
	"HasUserVerifiedEmail":                                   63,
	"HasUserVerifiedPhone":                                   63,
	"UserPreferencesDismissPersonalSpaceLegalMessage":        64,
	"UserPreferencesHideManagedEcaMobilePubModal":            64,
	"UserPreferencesDismissRecordChannelsSuggestedObjects":   65,
	"UserPreferencesDismissReuseUpdateReminderModal":         65,
	"UserPreferencesEnableLwrLexPilot":                       65,
}

func standardUserRESTFieldNames(version string) []string {
	major := capturedRESTMajor(version)
	if major == 0 {
		return nil
	}
	var names []string
	storage.VisitStandardRESTDescribeFields("User", "67.0", nil, func(name string) {
		if major < 58 && name == "UserPreferencesJigsawListUser" {
			names = append(names, "UserPreferencesHideLegacyRetirementModal")
		}
		if major >= userRESTFieldIntroductions[name] {
			names = append(names, name)
		}
	})
	return names
}

// A few REST fields are absent from the Apex catalog. Their descriptors come
// from Developer P0 api67/default/describes.json.gz and the API 50 retired
// preference descriptor, both captured through sobjects/User/describe.
var restUserCatalog = sync.OnceValue(func() map[string]storage.Field {
	definition, _ := storage.StandardObjectDefinition("User")
	for name, label := range map[string]string{
		"UserPermissionsJigsawProspectingUser":               "Data.com User",
		"UserPermissionsSiteforceContributorUser":            "Site.com Contributor User",
		"UserPermissionsSiteforcePublisherUser":              "Site.com Publisher User",
		"UserPermissionsWorkDotComUserFeature":               "WDC User",
		"UserPreferencesJigsawListUser":                      "JigsawListUser",
		"UserPreferencesSendListEmailThroughExternalService": "SendListEmailThroughExternalService",
		"UserPreferencesHideLegacyRetirementModal":           "HideLegacyRetirementModal",
	} {
		definition.Fields[name] = storage.Field{APIName: name, Label: label, Type: storage.FieldBoolean, DisplayType: "BOOLEAN", Nillable: storage.BoolFlag(false)}
	}
	definition.Fields["JigsawImportLimitOverride"] = storage.Field{APIName: "JigsawImportLimitOverride", Label: "Data.com Monthly Addition Limit", Type: storage.FieldInteger, DisplayType: "INTEGER", Nillable: storage.BoolFlag(true)}
	return definition.Fields
})

func restUserDefinition(definition storage.ObjectDefinition, version string) storage.ObjectDefinition {
	names := standardUserRESTFieldNames(version)
	if len(names) == 0 {
		return definition
	}
	fields := make(map[string]storage.Field, len(names))
	for _, name := range names {
		field, exists := definition.Fields[name]
		if !exists {
			field = restUserCatalog()[name]
		}
		fields[name] = field
	}
	for name, field := range definition.Fields {
		if strings.HasSuffix(name, "__c") || storage.StandardFieldPolicyPreservesConfiguredField(definition, name) {
			fields[name] = field
		}
	}
	definition.Fields = fields
	return definition
}
