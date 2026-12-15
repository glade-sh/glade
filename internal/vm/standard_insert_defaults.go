package vm

import (
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Native saved tests in a plain Developer org load these values through
// newSObject(null, true). Only some loaded fields take part in the user-mode
// insert check. Explicit assignments continue through the ordinary checks.
type standardInsertDefault struct {
	name        string
	value       Value
	since       int
	checkAccess bool
}

// These keys dispatch on records whose object type has already been resolved.
type materializedDMLObject string

var standardInsertDefaults = map[materializedDMLObject][]standardInsertDefault{
	"Asset": {
		{"HasLifecycleManagement", Bool(false), 50, true},
		{"SumDowntime", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
		{"SumUnplannedDowntime", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
		{"AverageUptimePerDay", vmValueFromStorage(storage.DecimalValue("24.00")), 50, false},
	},
	"Case": {
		{"IsClosed", Bool(false), 50, true},
	},
	"Contact": {
		{"IsEmailBounced", Bool(false), 50, true},
	},
	"ContentVersion": {
		{"NegativeRatingCount", Int(0), 50, true},
		{"ContentSize", Int(0), 50, true},
		{"IsLatest", Bool(false), 50, true},
		{"PositiveRatingCount", Int(0), 50, true},
		{"RatingCount", Int(0), 50, true},
		{"ContentSizeLong", longIntValue(0), 66, true},
		{"PublishStatus", String("U"), 50, true},
	},
	"Lead": {
		{"DoNotCall", Bool(false), 50, false},
		{"HasOptedOutOfEmail", Bool(false), 50, false},
		{"HasOptedOutOfFax", Bool(false), 50, false},
	},
	"OperatingHours": {
		{"TimeZone", String("America/Los_Angeles"), 50, false},
	},
	"Opportunity": {
		{"HasOpenActivity", Bool(false), 50, true},
		{"HasOpportunityLineItem", Bool(false), 50, true},
		{"IsWon", Bool(false), 50, true},
		{"HasOverdueTask", Bool(false), 50, true},
		{"IsClosed", Bool(false), 50, true},
	},
	"PermissionSet": {
		{"PermissionsRunReports", Bool(false), 50, false},
		{"Type", String("Regular"), 50, true},
		{"IsOwnedByProfile", Bool(false), 50, true},
		{"IsCustom", Bool(false), 50, true},
	},
	"Pricebook2": {
		{"IsArchived", Bool(false), 50, true},
		{"IsStandard", Bool(false), 50, true},
	},
	"PricebookEntry": {
		{"IsArchived", Bool(false), 50, true},
	},
	"Product2": {
		{"IsArchived", Bool(false), 50, true},
	},
	"ProductServiceCampaign": {
		{"StatusCategory", String("None"), 50, true},
	},
	"ProductServiceCampaignItem": {
		{"Status", String("New"), 51, false},
		{"StatusCategory", String("None"), 51, true},
	},
	"ReturnOrderLineItem": {
		{"QuantityReturned", vmValueFromStorage(storage.DecimalValue("0.00")), 50, false},
	},
	"ServiceAppointment": {
		{"StatusCategory", String("None"), 50, true},
		{"ParentRecordStatusCategory", String("None"), 50, true},
	},
	"User": {
		{"HasUserVerifiedPhone", Bool(false), 63, true},
		{"HasUserVerifiedEmail", Bool(false), 63, true},
		{"IsExtIndicatorVisible", Bool(false), 50, true},
		{"IsProfilePhotoActive", Bool(false), 50, true},
	},
	"UserRole": {
		{"MayForecastManagerShare", Bool(false), 50, true},
		{"ContactAccessForAccountOwner", String("Edit"), 50, true},
	},
	"WorkOrderLineItem": {
		{"IsGeneratedFromMaintenancePlan", Bool(false), 50, true},
		{"IsClosed", Bool(false), 50, true},
		{"StatusCategory", String("None"), 50, true},
	},
}

const capturedInsertDefaultSource = "capturedInsert"

func (vm *VM) loadStandardInsertDefaults(record *Value, definition storage.ObjectDefinition) {
	defaults := standardInsertDefaults[materializedDMLObject(record.Type)]
	if len(defaults) == 0 {
		return
	}
	api, ok := apexversion.Major(vm.plainDeveloperApexInventoryAPI())
	if !ok || api > 68 {
		return
	}
	for _, def := range defaults {
		if api < def.since {
			continue
		}
		if name, current, exists := objectFieldValue(*record, def.name); exists {
			// The catalog may already have supplied the captured value. Only
			// apply its DML behavior when the pre-overlay snapshot proves
			// the field came from the catalog and still has that value.
			field := definition.Fields[name]
			configured, recorded := storage.StandardAPI68ConfiguredField(definition, name)
			if !recorded || configured || definition.CompleteFieldSnapshot || field.DefaultValueFromMetadata ||
				field.PicklistValuesConfigured || !current.Equal(def.value) {
				continue
			}
		} else {
			putVMFieldPath(*record, def.name, def.value)
		}
		markLoadedSObjectDefaultSource(record, def.name, String(capturedInsertDefaultSource))
	}
}

// A User constructed with defaults keeps its loaded access checks when
// a saved test enters runAs to insert the setup record.
func (vm *VM) appliesLoadedInsertDefaults(objectName string) bool {
	if vm.plainDeveloperApexInventoryAPI() != "" {
		return true
	}
	return objectName == "User" && vm != nil && vm.testContext != nil &&
		vm.testContext.RunAsDepth > 0 && vm.plainDeveloperFieldOrderTest()
}

func implicitStandardInsertDefault(record Value, objectName, field string) (standardInsertDefault, bool) {
	for _, def := range standardInsertDefaults[materializedDMLObject(objectName)] {
		if field == def.name && isImplicitCapturedInsertDefault(record, field) {
			return def, true
		}
	}
	return standardInsertDefault{}, false
}
