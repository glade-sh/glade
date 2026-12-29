package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// checkboxSetByEngine lists, by object, the standard checkboxes that a caller cannot
// fully write and whose stored value can be trusted all the same: the engine derives
// or stores it, a caller writes what there is to write, or the stored false is right.
// "*" stands for every object. IsClosed and IsWon of a case, task and opportunity are
// taken from the status when they are compared (storage.WithStatusFlags).
var checkboxSetByEngine = map[string][]string{
	"*":                       {"IsDeleted"},
	"Account":                 {"IsPersonAccount", "IsCustomerPortal"},
	"AccountContactRelation":  {"IsDirect"},
	"Case":                    {"IsClosed"},
	"ContentDocument":         {"IsArchived", "IsInternalOnly"},
	"ContentVersion":          {"IsLatest", "IsAssetEnabled", "IsMajorVersion"},
	"Event":                   {"IsArchived", "IsChild", "IsGroupEvent", "IsRecurrence"},
	"Lead":                    {"IsConverted"},
	"Opportunity":             {"IsClosed", "IsWon"},
	"Order":                   {"IsReductionOrder"},
	"Organization":            {"IsSandbox"},
	"PermissionSet":           {"IsCustom", "IsOwnedByProfile"},
	"PermissionSetAssignment": {"IsRevoked"},
	"Pricebook2":              {"IsStandard", "IsArchived"},
	"Product2":                {"IsArchived"},
	"RecordType":              {"IsPersonType", "IsActive"},
	"Task":                    {"IsClosed", "IsHighPriority", "IsArchived", "IsRecurrence"},
	"User":                    {"IsPortalEnabled", "IsPortalSelfRegistered"},
	"UserRole":                {"MayForecastManagerShare"},
}

// checkboxAnswersAsBefore reports a checkbox of a standard object whose stored value
// is not known to mean anything: the schema says that it cannot be created or cannot
// be updated, and it is not in checkboxSetByEngine. A comparison with true or false
// then answers as in 0.5.4. Where the schema says neither, a name that begins with Is
// or Has is taken for such a field. Custom objects and fields are never affected.
func checkboxAnswersAsBefore(definition storage.ObjectDefinition, name string) bool {
	field, ok := definition.Fields[name]
	object := definition.APIName
	if !ok || field.Type != storage.FieldBoolean || object == "" || strings.Contains(object, "__") || strings.Contains(name, "__") {
		return false
	}
	for trusted, names := range checkboxSetByEngine {
		if trusted != "*" && !strings.EqualFold(trusted, object) {
			continue
		}
		for _, candidate := range names {
			if strings.EqualFold(candidate, name) {
				return false
			}
		}
	}
	if field.Createable == nil && field.Updateable == nil {
		return strings.HasPrefix(name, "Is") || strings.HasPrefix(name, "Has")
	}
	return field.Createable != nil && !*field.Createable || field.Updateable != nil && !*field.Updateable
}
