package storage

import "testing"

// Native profile_permissions_system_administrator/subscriber-query/inventory.json
// captures the Developer API 68.0 inventories for both record types.
func TestDeveloperAPI68PermissionFieldMembership(t *testing.T) {
	for _, object := range []string{"Profile", "PermissionSet"} {
		t.Run(object, func(t *testing.T) {
			added := make(map[string]Field)
			AddStandardAPI68PermissionFields(added, "P0", object)
			for _, name := range []string{"PermissionsWorkCalibrationUser", "PermissionsFieldServiceDispatcher", "PermissionsAccessDispatchConsoleMap"} {
				field, found := added[name]
				if !found || field.APIName != name || field.Type != FieldBoolean {
					t.Errorf("%s.%s delta = %+v, want a Boolean field", object, name, field)
				}
				if StandardAPI68PermissionFieldHidden("P0", object, name) {
					t.Errorf("%s.%s was present in the captured inventory", object, name)
				}
			}
			const omitted = "PermissionsCanManageMaps"
			if !StandardAPI68PermissionFieldHidden("P0", object, omitted) {
				t.Errorf("%s.%s was absent from the captured inventory", object, omitted)
			}
		})
	}
	if !StandardAPI68PermissionFieldHidden("P0", "PermissionSet", "PermissionsManageProfilesAndPerms") {
		t.Error("PermissionsManageProfilesAndPerms was absent from the captured PermissionSet inventory")
	}
}

// The 51.0 through 53.0 work-plan-parent native rows reject explicit
// ParentRecordId access. The 58.0 lineOnOrderParent row uses that field and
// reaches DML validation. Salesforce's WorkPlan reference lists 54.0 as the
// introduction version for ParentRecordId.
func TestWorkPlanParentRecordSourceVersion(t *testing.T) {
	for _, tc := range []struct {
		api  string
		want bool
	}{
		{"51.0", false},
		{"52.0", false},
		{"53.0", false},
		{"54.0", true},
		{"58.0", true},
	} {
		t.Run(tc.api, func(t *testing.T) {
			visible, known := StandardFeatureFieldVersion("WorkPlan", "ParentRecordId", tc.api)
			if !known || visible != tc.want {
				t.Errorf("ParentRecordId visibility = %t (known %t), want %t", visible, known, tc.want)
			}
		})
	}
}

// In nulls_order_existing_lookup/org.tsv the saved SYSTEM_MODE query is
// rejected at 62.0 and reaches record selection at 67.0.
func TestOutboundEngagementContentSystemModeQueryVersion(t *testing.T) {
	for _, tc := range []struct {
		api  string
		want bool
	}{
		{"62.0", false},
		{"67.0", true},
	} {
		t.Run(tc.api, func(t *testing.T) {
			got, known := StandardFeatureApexSystemModeQueryObjectVersion("OutboundEngmtContentRsrc", tc.api)
			if !known || got != tc.want {
				t.Errorf("SYSTEM_MODE availability = %t (known %t), want %t", got, known, tc.want)
			}
		})
	}
}

// The successful @IsTest runs in testdata/knowledge_picklist_test_route
// assert these four labels on a Knowledge-enabled Developer org.
func TestKnowledgePicklistTestRouteNativeLabels(t *testing.T) {
	for _, tc := range []struct {
		object string
		labels map[string]string
	}{
		{"ListView", map[string]string{"Knowledge__ka": "", "Knowledge__kav": ""}},
		{"RecordType", map[string]string{"Knowledge__kav": ""}},
		{"ObjectPermissions", map[string]string{"Knowledge__kav": "Knowledge"}},
	} {
		t.Run(tc.object, func(t *testing.T) {
			definition := ObjectDefinition{APIName: tc.object}
			EnsureStandardObjectFieldsForFeatures(&definition, []string{"Knowledge", "KnowledgeEnabled"})
			name, ok := ResolveFieldName(definition, "", "SobjectType")
			if !ok {
				t.Fatal("missing SobjectType")
			}
			field := definition.Fields[name]
			values := StandardFeaturePicklistTestDescribeValues(definition, field, field.PicklistValues)
			seen := make(map[string]bool)
			for _, entry := range values {
				want, captured := tc.labels[entry.Value]
				if !captured {
					continue
				}
				isNull := StandardPicklistLabelIsNull(definition, field, entry.Value)
				if seen[entry.Value] || entry.Label != want || isNull != (want == "") {
					t.Errorf("%s label = %q (null=%t, duplicate=%t), want %q (null=%t)", entry.Value, entry.Label, isNull, seen[entry.Value], want, want == "")
				}
				seen[entry.Value] = true
			}
			if len(seen) != len(tc.labels) {
				t.Errorf("found %v, want every native entry in %v", seen, tc.labels)
			}
		})
	}
}
