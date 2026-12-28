package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestObjectNameLookupNativeConformance(t *testing.T) {
	const dir = "testdata/object_name_lookup/"
	source, err := os.ReadFile(dir + "probe.apex")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(raw)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const firstAPI, lastAPI, casesPerAPI = 50, 68, 4
	if len(rows) != 1+(lastAPI-firstAPI+1)*casesPerAPI || strings.Join(rows[0], ",") != "source_api,row,observation" {
		t.Fatal("incomplete native matrix")
	}
	for version := firstAPI; version <= lastAPI; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			var want []string
			seen := map[string]bool{}
			for _, row := range rows[1:] {
				if len(row) != 3 {
					t.Fatalf("invalid row: %v", row)
				}
				if row[0] == api {
					if seen[row[1]] {
						t.Fatalf("duplicate row: %v", row)
					}
					seen[row[1]] = true
					want = append(want, "ROW\t"+row[1]+"\t"+row[2])
				}
			}
			if len(want) != casesPerAPI {
				t.Fatal("missing native observations")
			}
			org := describeShareOrg()
			machine := New(nil)
			machine.SetOrg(&org)
			machine.currentMethod = Method{APIVersion: api, SourceContextBound: true}
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(result.Debug, "\n"); got != strings.Join(want, "\n") {
				t.Fatalf("Glade:\n%s\nnative:\n%s", got, strings.Join(want, "\n"))
			}
		})
	}
}

// The individual flag values come from g2p_write_facets/org.tsv and
// g2p_approval_write_facets/org.tsv. API 64 exercises the local
// ApprovalSubmission fallback on both sides of a warm cache lookup.
func TestDescribeWriteFacetsWarmSourceVersion(t *testing.T) {
	type observation struct {
		api   string
		flags [3]bool
	}
	for _, tc := range []struct {
		object   string
		features []string
		warmAPI  string
		checks   []observation
	}{
		{
			object:   "WebStoreNetwork",
			features: []string{"B2BCommerce", "Communities", "NetworksEnabled", "CommerceEnabled"},
			warmAPI:  "56.0",
			checks: []observation{
				{"57.0", [3]bool{true, true, true}},
				{"56.0", [3]bool{false, false, false}},
			},
		},
		{
			object:   "ApprovalSubmission",
			features: []string{project.StandardFieldEditionDeveloper},
			warmAPI:  "64.0",
			checks: []observation{
				{"64.0", [3]bool{false, true, false}},
				{"62.0", [3]bool{false, true, true}},
			},
		},
		{
			object:   "ApprovalSubmission",
			features: []string{project.StandardFieldEditionDeveloper},
			warmAPI:  "62.0",
			checks: []observation{
				{"62.0", [3]bool{false, true, true}},
				{"64.0", [3]bool{false, true, false}},
			},
		},
	} {
		t.Run(tc.object+"/warm-"+tc.warmAPI, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, tc.features)
			storage.EnsureStandardObject(&org, tc.object)
			machine := New(nil)
			machine.SetOrg(&org)
			describeAt := func(api string) [3]bool {
				machine.currentMethod = Method{APIVersion: api, SourceContextBound: true}
				name, definition, ok := machine.describeObjectDefinition(tc.object)
				if !ok {
					t.Fatalf("API %s: %s unavailable", api, tc.object)
				}
				fields := machine.describeSObjectValue(name, definition).Fields
				return [3]bool{fields["createable"].Bool, fields["updateable"].Bool, fields["deletable"].Bool}
			}
			describeAt(tc.warmAPI)
			for _, check := range tc.checks {
				if got := describeAt(check.api); got != check.flags {
					t.Errorf("API %s after warming at %s: write flags = %v, want %v", check.api, tc.warmAPI, got, check.flags)
				}
			}
		})
	}
}

func describeKeyMachine() *VM {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	machine.executionUser = Object("User")
	machine.executionUser.Fields["Id"] = String("005000000000001aaa")
	machine.executionUser.Fields["ProfileId"] = String("00e000000000001aaa")
	return machine
}

// Lowercase identifiers isolate cache-key construction from name folding,
// which has its own implementation and allocation tests.
func TestDescribeCacheKeyWarmAllocations(t *testing.T) {
	defer withoutPermissionSourceChecks()()
	for _, withUser := range []bool{false, true} {
		machine := describeKeyMachine()
		maxAllocs := float64(2)
		context := "with-user/"
		if !withUser {
			machine.executionUser = Null
			maxAllocs = 0
			context = "without-user/"
		}
		t.Run(context+"object", func(t *testing.T) {
			want := machine.describeSObjectCacheKey("account")
			allocs := testing.AllocsPerRun(100, func() {
				if got := machine.describeSObjectCacheKey("account"); got != want {
					t.Fatal("unstable object key")
				}
			})
			t.Logf("warm object key allocations = %.0f", allocs)
			if allocs > maxAllocs {
				t.Fatalf("warm object key allocated %.0f times; want <=%.0f", allocs, maxAllocs)
			}
		})
		t.Run(context+"field", func(t *testing.T) {
			want := machine.fieldDescribeCacheKey("account", "name")
			allocs := testing.AllocsPerRun(100, func() {
				if got := machine.fieldDescribeCacheKey("account", "name"); got != want {
					t.Fatal("unstable field key")
				}
			})
			t.Logf("warm field key allocations = %.0f", allocs)
			if allocs > maxAllocs {
				t.Fatalf("warm field key allocated %.0f times; want <=%.0f", allocs, maxAllocs)
			}
		})
	}
}

func TestDescribeCacheKeyScopeControls(t *testing.T) {
	machine := describeKeyMachine()
	object := machine.describeSObjectCacheKey("Account")
	field := machine.fieldDescribeCacheKey("Account", "Name")
	if object != machine.describeSObjectCacheKey(" account ") || field != machine.fieldDescribeCacheKey(" ACCOUNT ", " name ") {
		t.Fatal("case or whitespace changed describe identity")
	}
	if object == machine.describeSObjectCacheKey("Contact") || field == machine.fieldDescribeCacheKey("Account", "Id") || field == machine.fieldDescribeCacheKey("Contact", "Name") {
		t.Fatal("distinct describe targets share a key")
	}
	machine.executionUser.Fields["ProfileId"] = String("00e000000000002aaa")
	if object == machine.describeSObjectCacheKey("Account") || field == machine.fieldDescribeCacheKey("Account", "Name") {
		t.Fatal("profile change reused key")
	}
	machine.executionUser.Fields["ProfileId"] = String("00e000000000001aaa")
	machine.executionUser.Fields["Id"] = String("005000000000002aaa")
	if object == machine.describeSObjectCacheKey("Account") {
		t.Fatal("user change reused key")
	}
	machine.EnableTestContext()
	machine.testContext.CurrentUser = Object("User")
	machine.testContext.CurrentUser.Fields["Id"] = String("005000000000001aaa")
	machine.testContext.CurrentUser.Fields["ProfileId"] = String("00e000000000001aaa")
	if object != machine.describeSObjectCacheKey("Account") {
		t.Fatal("test user did not override execution user")
	}
	machine.testContext.CurrentUser = Value{}
	if object == machine.describeSObjectCacheKey("Account") {
		t.Fatal("execution user did not resume")
	}
}

func TestDescribeCacheKeySeparatesLegacyDirectAdministratorRoute(t *testing.T) {
	machine := describeKeyMachine()
	machine.currentMethod = Method{ClassName: "FieldDescribeProbe", APIVersion: "53.0"}
	machine.EnableTestContext()

	customField := machine.fieldDescribeCacheKey("AccessNote__c", "Detail__c")
	standardField := machine.fieldDescribeCacheKey("AccessNote__c", "Name")
	machine.testContext.RunAsDepth++
	if customField == machine.fieldDescribeCacheKey("AccessNote__c", "Detail__c") {
		t.Fatal("same-user runAs reused a direct administrator field describe")
	}
	if standardField != machine.fieldDescribeCacheKey("AccessNote__c", "Name") {
		t.Fatal("same-user runAs changed an unaffected field describe key")
	}
}

func TestDescribeCacheKeyAssignmentMutation(t *testing.T) {
	machine := describeKeyMachine()
	before := machine.describeSObjectCacheKey("Account")
	permissionIdentityPut(machine, "PermissionSet", "0ps000000000001", nil)
	permissionIdentityPut(machine, "PermissionSet", "0ps000000000002", nil)
	permissionIdentityPut(machine, "PermissionSetAssignment", "0pa000000000001", map[string]storage.Value{
		"AssigneeId":      storage.IDValue("005000000000001aaa"),
		"PermissionSetId": storage.IDValue("0ps000000000001"),
	})
	assigned := machine.describeSObjectCacheKey("Account")
	if before == assigned {
		t.Fatal("assignment insertion reused key")
	}
	row := machine.Org.Objects["PermissionSetAssignment"].Records["0pa000000000001"]
	row.Fields["PermissionSetId"] = storage.IDValue("0ps000000000002")
	if got := machine.describeSObjectCacheKey("Account"); got == assigned || got == before {
		t.Fatal("same-count assignment update reused key")
	}
	delete(machine.Org.Objects["PermissionSetAssignment"].Records, "0pa000000000001")
	if got := machine.describeSObjectCacheKey("Account"); got != before {
		t.Fatal("assignment deletion did not restore key")
	}
}

func TestDescribeCacheKeyProfileVersionAndCaptureScope(t *testing.T) {
	machine := describeKeyMachine()
	machine.Org.Features = []string{project.PlainDeveloperObjectShape}
	machine.EnableTestContext()
	machine.currentMethod = Method{ClassName: "ProfileProbe", APIVersion: "52.0", SourceContextBound: true}
	legacy := machine.fieldDescribeCacheKey("Profile", "Description")
	if legacy.CapturedSchemaAPI != "52.0" || !legacy.LegacyProfileFieldCreateDenied {
		t.Fatalf("API 52 key is missing its captured schema or createability scope: %+v", legacy)
	}

	machine.currentMethod.APIVersion = "53.0"
	current := machine.fieldDescribeCacheKey("Profile", "Description")
	if current.CapturedSchemaAPI != "53.0" || current.LegacyProfileFieldCreateDenied {
		t.Fatalf("API 53 key has the wrong schema or createability scope: %+v", current)
	}

	machine.currentMethod.APIVersion = "52.0"
	machine.currentMethod.ClassName = ""
	machine.testContext = nil
	anonymous := machine.fieldDescribeCacheKey("Profile", "Description")
	if anonymous.CapturedSchemaAPI != "" || anonymous == legacy {
		t.Fatalf("anonymous describe reused the saved source's captured schema: %+v", anonymous)
	}

	machine.currentMethod.ClassName = "ProfileProbe"
	machine.EnableTestContext()
	machine.Org.Features = nil
	unconfigured := machine.fieldDescribeCacheKey("Profile", "Description")
	if unconfigured.CapturedSchemaAPI != "" || unconfigured == legacy {
		t.Fatalf("unconfigured describe reused the captured Developer schema: %+v", unconfigured)
	}
}

func BenchmarkDescribeCacheKey(b *testing.B) {
	machine := describeKeyMachine()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine.fieldDescribeCacheKey("account", "name")
	}
}

func TestDescribeCacheKeyWarmFieldLookupAllocations(t *testing.T) {
	defer withoutPermissionSourceChecks()()
	machine := describeKeyMachine()
	machine.fieldDescribeCache[machine.fieldDescribeCacheKey("account", "name")] = Int(7)
	allocs := testing.AllocsPerRun(100, func() {
		value, ok := machine.lookupFieldDescribeCache("account", "name")
		if !ok || value.Kind != ValueInt || value.Int != 7 {
			t.Fatal("cached field describe changed")
		}
	})
	t.Logf("warm field cache lookup allocations = %.0f", allocs)
	if allocs > 2 {
		t.Fatalf("warm field cache lookup allocated %.0f times; want <=2", allocs)
	}
}

func BenchmarkDescribeFieldCacheLookup(b *testing.B) {
	machine := describeKeyMachine()
	machine.fieldDescribeCache[machine.fieldDescribeCacheKey("account", "name")] = Int(7)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine.lookupFieldDescribeCache("account", "name")
	}
}

func TestDescribeCacheKeySeparatesContactPreferenceGrantAPIs(t *testing.T) {
	machine := describeKeyMachine()
	storage.ApplyProjectOrgShape(machine.Org, []string{project.StandardFieldEditionDeveloper})
	machine.currentMethod.APIVersion = "61.0"
	legacy := machine.fieldDescribeCacheKey("Contact", "HasOptedOutOfEmail")
	control := machine.fieldDescribeCacheKey("Contact", "Email")
	machine.currentMethod.APIVersion = "62.0"
	if current := machine.fieldDescribeCacheKey("Contact", "HasOptedOutOfEmail"); current == legacy {
		t.Fatal("describe cache key crosses the field grant API boundary")
	}
	if current := machine.fieldDescribeCacheKey("Contact", "Email"); current != control {
		t.Fatal("unrelated Contact field describe key changed")
	}
}

// NATIVE qualified_members/org.tsv:14-25 and standard_catalog_additions/org.tsv:17-18.
// Ordinary saved callers share both the root describe and the field token cache.
func TestChangeEventInventoryCacheKeys(t *testing.T) {
	machine := describeKeyMachine()
	const event = "TimeSheetEntryChangeEvent"
	machine.currentMethod = Method{ClassName: "Earlier", APIVersion: "65.0"}
	object := machine.describeSObjectCacheKey(event)
	field := machine.fieldDescribeCacheKey(event, "ReferenceRecordId")
	machine.currentMethod = Method{ClassName: "Later", APIVersion: "66.0"}
	if object == machine.describeSObjectCacheKey(event) {
		t.Error("change event field maps share a key across the lookup's introduction")
	}
	if field == machine.fieldDescribeCacheKey(event, "ReferenceRecordId") {
		t.Error("field describes share a key across the lookup's introduction")
	}
	machine.currentMethod.APIVersion = "65.0"
	if object != machine.describeSObjectCacheKey(event) || field != machine.fieldDescribeCacheKey(event, "ReferenceRecordId") {
		t.Error("callers at the same API cannot reuse the describe")
	}
}

// NATIVE lookup_parent_create_loaded/org.tsv:9 runAsSelf and
// lookup_child_insert_routes/org.tsv:4 seeAllSwarm istest 67.0.
// Versioned picklists do not imply that the whole field inventory is shared.
func TestDescribeCacheSeparatesSavedInventoryFromPicklistInputs(t *testing.T) {
	for _, object := range []string{"Swarm", "EmailTemplate"} {
		t.Run(object, func(t *testing.T) {
			machine := plainDeveloperSavedInventoryMachine(t, "67.0")
			fields, _ := machine.savedTestFieldInventory(object)
			if len(fields) == 0 {
				t.Fatal("missing saved field inventory")
			}
			saved := machine.describeSObjectCacheKey(object)
			machine.testContext.RunAsDepth++
			if saved == machine.describeSObjectCacheKey(object) {
				t.Error("runAs reused the isolated field map")
			}
			machine.testContext.RunAsDepth--
			machine.testContext.SeeAllData = true
			if saved == machine.describeSObjectCacheKey(object) {
				t.Error("SeeAllData reused the isolated field map")
			}
			machine.testContext.SeeAllData = false
			if saved != machine.describeSObjectCacheKey(object) {
				t.Error("returning to the same inventory lost its cache key")
			}
		})
	}
}

// The Workload row in plain_developer_apex_fields.tsv measured only
// createability. Its input fields still depend on the source API.
func TestDescribeCachePicklistsWithoutSavedInventory(t *testing.T) {
	machine := plainDeveloperSavedInventoryMachine(t, "67.0")
	if names, _ := machine.savedTestFieldInventory("Workload"); names != nil {
		t.Fatal("unexpected saved Workload field list")
	}
	key := machine.describeSObjectCacheKey("Workload")
	machine.currentMethod.APIVersion = "68.0"
	if key == machine.describeSObjectCacheKey("Workload") {
		t.Fatal("picklist inputs lost the source API")
	}
}
