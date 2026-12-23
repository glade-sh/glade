package apextest

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestConfiguredPermissionFieldOverridesCatalog(t *testing.T) {
	const metadata = `<CustomObject>
		<fields>
			<fullName>PermissionsAcceptInboundBundling</fullName>
			<label>Configured Bundling</label>
			<type>Checkbox</type>
			<defaultValue>false</defaultValue>
		</fields>
	</CustomObject>`
	cases := []struct{ class, source string }{
		{"ConfiguredPermissionTest", `@IsTest private class ConfiguredPermissionTest {
					@IsTest static void describeProfile() { check(Profile.PermissionsAcceptInboundBundling); }
					@IsTest static void describePermissionSet() { check(PermissionSet.PermissionsAcceptInboundBundling); }
					static void check(Schema.SObjectField token) {
						System.assertEquals('Configured Bundling', token.getDescribe().getLabel());
						System.assertEquals(Schema.DisplayType.Boolean, token.getDescribe().getType());
					}
				}`},
		// The first profile is System Administrator, which has the permission.
		// NATIVE profile_creation_order/org.tsv:2 istest 50.0;
		// g2p_permission_inventory/org.tsv:141 istest 68.0.
		{"ConfiguredPermissionQueryTest", `@IsTest private class ConfiguredPermissionQueryTest {
					@IsTest static void queryProfile() { query('Profile', true); }
					@IsTest static void queryPermissionSet() { query('PermissionSet', false); }
					static void query(String objectName, Boolean expected) {
						List<SObject> rows = Database.query('SELECT PermissionsAcceptInboundBundling FROM ' + objectName + ' LIMIT 1');
						System.assertEquals(1, rows.size());
						System.assertEquals(expected, rows[0].get('PermissionsAcceptInboundBundling'));
					}
				}`},
	}
	t.Run("62.0/unconfigured", func(t *testing.T) {
		tc := cases[0]
		index := standardDescribeDeclaredBoundaryIndex(t, "62.0", map[string]string{tc.class: tc.source}, nil)
		var got []string
		for _, d := range sema.Analyze(index).Diagnostics {
			if d.Severity == "error" {
				got = append(got, d.NativeMessage)
			}
		}
		slices.Sort(got)
		want := []string{
			"Variable does not exist: PermissionSet.PermissionsAcceptInboundBundling",
			"Variable does not exist: Profile.PermissionsAcceptInboundBundling",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("unconfigured diagnostics = %q, want %q", got, want)
		}
	})
	for _, api := range []string{"50.0", "62.0", "67.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.class, func(t *testing.T) {
				index := standardDescribeDeclaredBoundaryIndex(t, api,
					map[string]string{tc.class: tc.source},
					map[string]string{"Profile": metadata, "PermissionSet": metadata})
				run := Run(index, Options{SelectedClasses: []string{tc.class}, Parallelism: 1, NoDiskCache: true})
				if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
					for _, suite := range run.Suites {
						for _, test := range suite.Cases {
							if test.Problem != nil {
								t.Logf("%s: %s", test.MethodName, test.Problem.Message)
							}
						}
					}
					t.Fatalf("configured permission field results: %+v", summary)
				}
			})
		}
	}
}
