package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

const recordTypeParentObjectFixture = "testdata/conformance/record_type_parent_object"

const recordTypeParentDeveloperDef = `{"orgName":"parent probe","edition":"Developer"}`

// recordTypeParentProject writes a synthetic project: one record type under
// objects/<object>/recordTypes/RT, an optional scratch definition, extra
// files and one @IsTest class that inserts an Account.
func recordTypeParentProject(t *testing.T, api, definition, object string, extra map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if definition != "" {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
	}
	base := filepath.Join(root, "force-app/main/default")
	if object != "" {
		writeFile(t, filepath.Join(base, "objects", object, "recordTypes/RT.recordType-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>RT</fullName><active>true</active><label>RT</label></RecordType>
`)
	}
	for rel, body := range extra {
		writeFile(t, filepath.Join(root, rel), body)
	}
	writeFile(t, filepath.Join(base, "classes/ParentProbeTest.cls"), "@IsTest private class ParentProbeTest { @IsTest static void probe() { insert new Account(Name='a'); System.assertEquals(1, [SELECT COUNT() FROM Account]); } }\n")
	writeFile(t, filepath.Join(base, "classes/ParentProbeTest.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>
`)
	return root
}

type recordTypeParentOutcome struct {
	orgErr       error
	runtimeErr   error
	total, pass  int
	runRejection string
}

func runRecordTypeParentProject(t *testing.T, root string) recordTypeParentOutcome {
	t.Helper()
	InvalidateRuntimeCaches()
	index := loadTestIndex(t, root)
	var out recordTypeParentOutcome
	_, out.orgErr = orgFromIndexWithError(index)
	_, _, out.runtimeErr = runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), true)
	run := Run(index, Options{SelectedClasses: []string{"ParentProbeTest"}, NoDiskCache: true, Parallelism: 1})
	summary := run.Summary()
	out.total, out.pass = summary.Total, summary.Passed
	var messages []string
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				messages = append(messages, c.Problem.Message)
			}
		}
	}
	out.runRejection = strings.Join(messages, "\n")
	return out
}

func requireRecordTypeParentRejected(t *testing.T, got recordTypeParentOutcome, want string) {
	t.Helper()
	for route, err := range map[string]error{"org": got.orgErr, "runtime": got.runtimeErr} {
		if err == nil || err.Error() != want {
			t.Errorf("%s: setup error = %v, want %q", route, err, want)
		}
	}
	if got.pass != 0 || !strings.Contains(got.runRejection, want) {
		t.Errorf("test runner: passed=%d of %d, problems=%q, want the rejection %q", got.pass, got.total, got.runRejection, want)
	}
}

// Merge-base behavior: the project loads and the selected test passes.
func requireRecordTypeParentAccepted(t *testing.T, got recordTypeParentOutcome) {
	t.Helper()
	if got.orgErr != nil || got.runtimeErr != nil {
		t.Errorf("setup errors: org=%v runtime=%v", got.orgErr, got.runtimeErr)
	}
	if got.total != 1 || got.pass != 1 {
		t.Errorf("test runner: passed=%d of %d, problems=%q", got.pass, got.total, got.runRejection)
	}
}

// NATIVE record-type-parent-missing internal/apextest/testdata/conformance/record_type_parent_object/org.tsv:2-20 metadata-deploy 50.0-68.0
// NATIVE record-type-parent-present internal/apextest/testdata/conformance/record_type_parent_object/org.tsv:21-39 metadata-deploy 50.0-68.0
// Routes: org construction, runtime construction (the cache path used by
// glade test, exec on the runtime and the debugger) and the @IsTest runner.
func TestRecordTypeParentObjectNativeConformance(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(recordTypeParentObjectFixture, "org.tsv"))
	if len(rows) != 38 {
		t.Fatalf("native rows = %d; want 38", len(rows))
	}
	restore := EnableDiskCacheForTesting()
	t.Cleanup(restore)
	t.Cleanup(InvalidateRuntimeCaches)
	seen := map[string]bool{}
	for line, row := range rows {
		api, bundle, status, component, problem := row["api"], row["bundle"], row["deployment_status"], row["component"], row["problem"]
		object, _, _ := strings.Cut(component, ".")
		t.Run(fmt.Sprintf("org.tsv:%d/%s/%s", line+2, bundle, api), func(t *testing.T) {
			if row["route"] != "metadata-deploy" || row["component_type"] != "RecordType" || !strings.HasSuffix(component, ".RT") {
				t.Fatalf("unexpected native row: %v", row)
			}
			got := runRecordTypeParentProject(t, recordTypeParentProject(t, api, recordTypeParentDeveloperDef, object, nil))
			switch status {
			case "Failed":
				requireRecordTypeParentRejected(t, got, problem)
			case "Succeeded":
				if problem != "" {
					t.Fatalf("succeeded row has a problem: %v", row)
				}
				requireRecordTypeParentAccepted(t, got)
			default:
				t.Fatalf("unexpected status: %v", row)
			}
		})
		seen[bundle+"/"+api] = true
	}
	for major := 50; major <= 68; major++ {
		for _, bundle := range []string{"recordtype", "rtcontrol"} {
			if !seen[fmt.Sprintf("%s/%d.0", bundle, major)] {
				t.Errorf("no native %s row at %d.0", bundle, major)
			}
		}
	}
}

// Each condition of the rule, with every other condition held at the
// rejected shape. A shape the native rows do not show keeps merge-base
// behavior (the project loads and the test passes).
func TestRecordTypeParentObjectBoundaries(t *testing.T) {
	restore := EnableDiskCacheForTesting()
	t.Cleanup(restore)
	t.Cleanup(InvalidateRuntimeCaches)
	const missing = "BusinessLicenseApplication"
	const want = "Unable to find the SObject type for the record type 'BusinessLicenseApplication.RT'"
	objectMeta := `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"></CustomObject>
`
	fieldMeta := `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Note__c</fullName><label>Note</label><type>Text</type><length>20</length></CustomField>
`
	for _, tc := range []struct {
		name, api, definition, object string
		extra                         map[string]string
		rejected                      bool
	}{
		// Native at 67.0 (org.tsv:19); repeated here as the reference cell.
		{name: "all conditions", api: "67.0", definition: recordTypeParentDeveloperDef, object: missing, rejected: true},
		// Condition: source API 50.0-68.0. No native row below 50.0.
		{name: "api 49.0", api: "49.0", definition: recordTypeParentDeveloperDef, object: missing},
		// Condition: captured plain Developer shape.
		{name: "no scratch definition", api: "67.0", object: missing},
		{name: "PublicSectorAccess", api: "67.0", definition: `{"orgName":"parent probe","edition":"Developer","features":["PublicSectorAccess"]}`, object: missing},
		{name: "Enterprise edition", api: "67.0", definition: `{"orgName":"parent probe","edition":"Enterprise"}`, object: missing},
		{name: "unrelated feature", api: "67.0", definition: `{"orgName":"parent probe","edition":"Developer","features":["MultiCurrency"]}`, object: missing},
		// Condition: the parent is a catalog standard object absent from the
		// plain Developer describe. Account is native (org.tsv:38).
		{name: "present standard parent", api: "67.0", definition: recordTypeParentDeveloperDef, object: "Account"},
		{name: "undeclared custom parent", api: "67.0", definition: recordTypeParentDeveloperDef, object: "Probe__c"},
		// PersonAccount is absent from the plain describe, but its record
		// types belong to Account. No native row for this shape.
		{name: "PersonAccount parent", api: "67.0", definition: recordTypeParentDeveloperDef, object: "PersonAccount"},
		// Quote is also absent from the plain describe. Its record type
		// deploy has no native row.
		{name: "uncaptured absent parent", api: "67.0", definition: recordTypeParentDeveloperDef, object: "Quote"},
		// The rows name the parent folder exactly as the catalog spells it.
		// A differently cased folder has no native row.
		{name: "parent folder case", api: "67.0", definition: recordTypeParentDeveloperDef, object: "businesslicenseapplication"},
		// Condition: the project declares nothing else for the parent.
		{name: "parent object declared", api: "67.0", definition: recordTypeParentDeveloperDef, object: missing,
			extra: map[string]string{"force-app/main/default/objects/" + missing + "/" + missing + ".object-meta.xml": objectMeta}},
		{name: "parent field declared", api: "67.0", definition: recordTypeParentDeveloperDef, object: missing,
			extra: map[string]string{"force-app/main/default/objects/" + missing + "/fields/Note__c.field-meta.xml": fieldMeta}},
		// Condition: no package dependency. The captured projects declare none.
		// A glade.yml dependency already leaves the plain shape; an sfdx
		// packaged dependency does not, so the rule checks it.
		{name: "package dependency", api: "67.0", definition: recordTypeParentDeveloperDef, object: missing,
			extra: map[string]string{
				"glade.yml":                  "project:\n  managedPackageDependencies: [\"probe:provider\"]\n",
				"provider/sfdx-project.json": `{"namespace":"probe","sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`,
				"provider/force-app/main/default/classes/ProbeUtil.cls":          "global class ProbeUtil { global static Integer one() { return 1; } }\n",
				"provider/force-app/main/default/classes/ProbeUtil.cls-meta.xml": "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>\n",
			}},
		{name: "packaged dependency", api: "67.0", definition: recordTypeParentDeveloperDef, object: missing,
			extra: map[string]string{
				"sfdx-project.json": `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"ProbePackage","versionNumber":"1.0.0.LATEST"}]}]}`,
			}},
		// Condition: a source-format record type. No record type at all.
		{name: "no record type", api: "67.0", definition: recordTypeParentDeveloperDef},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runRecordTypeParentProject(t, recordTypeParentProject(t, tc.api, tc.definition, tc.object, tc.extra))
			if tc.rejected {
				requireRecordTypeParentRejected(t, got, want)
				return
			}
			requireRecordTypeParentAccepted(t, got)
		})
	}
}
