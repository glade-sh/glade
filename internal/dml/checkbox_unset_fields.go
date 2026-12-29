// Code generated from the Boolean fields of standard_schema_generated.go that are
// not createable or not updateable, less those the engine derives or stores and
// those a caller can still write. Do not edit by hand.

package dml

// checkboxUnsetFields lists, by object, the checkboxes that Salesforce computes
// and the engine never sets. Their stored value says nothing.
var checkboxUnsetFields = map[string]map[string]bool{
	"CampaignMember": {
		"DoNotCall":          true,
		"HasOptedOutOfEmail": true,
		"HasOptedOutOfFax":   true,
		"HasResponded":       true,
	},
	"Case": {
		"HasCommentsUnreadByOwner": true,
		"HasSelfServiceComments":   true,
		"IsClosedOnCreate":         true,
	},
	"Contact": {
		"IsEmailBounced":   true,
		"IsPersonAccount":  true,
		"IsPriorityRecord": true,
	},
	"Document": {
		"IsBodySearchable": true,
	},
	"EmailTemplate": {
		"IsBuilderContent": true,
	},
	"Event": {
		"IsArchived":             true,
		"IsChild":                true,
		"IsGroupEvent":           true,
		"IsRecurrence2":          true,
		"IsRecurrence2Exception": true,
		"IsRecurrence2Exclusion": true,
	},
	"Lead": {
		"IsPriorityRecord": true,
	},
	"Opportunity": {
		"HasOpenActivity":        true,
		"HasOpportunityLineItem": true,
		"HasOverdueTask":         true,
	},
	"Organization": {
		"IsReadOnly":                    true,
		"UsesStartDateAsFiscalYearName": true,
	},
	"PermissionSetAssignment": {
		"IsActive": true,
	},
	"Pricebook2": {
		"IsArchived": true,
	},
	"Product2": {
		"IsArchived": true,
	},
	"Quote": {
		"IsSyncing": true,
	},
	"Task": {
		"IsArchived": true,
	},
	"User": {
		"HasUserVerifiedEmail":  true,
		"HasUserVerifiedPhone":  true,
		"IsExtIndicatorVisible": true,
		"IsProfilePhotoActive":  true,
	},
	"UserRole": {
		"MayForecastManagerShare": true,
	},
}
