package vm

import (
	"strings"
	"testing"
)

// NATIVE required_picklists/org.tsv:2,28,66-69,104,137-140,293,397,400.
// A field returned by the map must itself describe, even on a catalog-only type.
func TestRequiredPicklistsFromGlobalFieldMaps(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			machine := plainDeveloperSavedInventoryMachine(t, api)
			view := machine.globalDescribeMapValue()
			for _, tc := range []struct {
				object, field, since string
				defaulted            bool
			}{
				{"AccountShare", "AccountAccessLevel", "50.0", true},
				{"ConsumptionRate", "PricingMethod", "50.0", false},
				{"ConsumptionSchedule", "Type", "50.0", false},
				{"CustomReportType", "Category", "50.0", false},
				{"WorkloadShare", "AccessLevel", "50.0", false},
				{"SchedulingObjectiveParameter", "ParameterKey", "53.0", false},
				{"ApprovalWorkItemShare", "AccessLevel", "62.0", false},
				{"FieldMappingConfigItem", "SourceFieldId", "63.0", false},
			} {
				token, ok := machine.specialMapLookup(view, String(tc.object))
				if ok != (api >= tc.since) {
					t.Errorf("%s present %v", tc.object, ok)
				}
				if !ok {
					continue
				}
				desc, _, _, _, err := machine.callSObjectTypeDescribe(token, nil, &Result{}, false)
				if err != nil {
					t.Errorf("%s: %v", tc.object, err)
					continue
				}
				fields := fieldMapGet(t, machine, desc.Fields["fields"])
				found := false
				for _, key := range fields.Coll.GetMapOrder() {
					f := fields.Coll.GetMap()[key]
					d, _, _, _, err := machine.callSObjectFieldDescribe(f, nil, &Result{}, false)
					if err != nil {
						t.Errorf("%s.%s: %v", tc.object, f.Fields["field"].Text, err)
						break
					}
					if !strings.EqualFold(d.Fields["name"].Text, tc.field) {
						continue
					}
					found = true
					kind := d.Fields["type"].Text
					create, nullable, defaulted := d.Fields["createable"].Bool, d.Fields["nillable"].Bool, d.Fields["defaultedOnCreate"].Bool
					if !strings.EqualFold(kind, "PICKLIST") || !create || nullable || defaulted != tc.defaulted {
						t.Errorf("%s.%s: type %s createable %v nullable %v defaulted %v", tc.object, tc.field, kind, create, nullable, defaulted)
					}
				}
				if !found {
					t.Errorf("missing %s.%s", tc.object, tc.field)
				}
			}
		})
	}
}
