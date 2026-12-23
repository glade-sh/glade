package gladecli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

const (
	foreignNamespaceRows    = "../apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv"
	foreignNamespaceRowsRef = "internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv"
	foreignNamespaceCode    = "GLADEPROJECT009"
	foreignNamespaceDefault = `{"orgName":"default shape","edition":"Developer"}`
	foreignNamespaceObjects = "force-app/main/default/objects/"
)

func foreignNamespaceMessage(namespace string) string {
	return "Cannot create a new component with the namespace: " + namespace +
		".  Only components in the same namespace as the organization can be created through the API"
}

func foreignNamespaceObjectFile(object string) string {
	return foreignNamespaceObjects + object + "/" + object + ".object-meta.xml"
}

func foreignNamespaceFieldFile(object, field string) string {
	return foreignNamespaceObjects + object + "/fields/" + field + ".field-meta.xml"
}

func foreignNamespaceObjectXML() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Twin</label><pluralLabel>Twins</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`
}

func foreignNamespaceTextFieldXML(name string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + name + `</fullName><label>Value</label><type>Text</type><length>80</length></CustomField>`
}

func foreignNamespaceLookupFieldXML(name string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + name + `</fullName><label>Contact</label><type>Lookup</type><referenceTo>Contact</referenceTo><relationshipName>Twins</relationshipName><relationshipLabel>Twins</relationshipLabel><deleteConstraint>SetNull</deleteConstraint></CustomField>`
}

type foreignNamespaceProject struct {
	api        string
	project    string            // sfdx-project.json; "" writes the default without a namespace
	scratchDef string            // "" omits config/project-scratch-def.json
	files      map[string]string // relative path -> content
	// wantRejects maps a rejected source file to the namespace the native
	// message names. Empty means the merge-base result: a clean check.
	wantRejects map[string]string
}

func writeForeignNamespaceProject(t *testing.T, tc foreignNamespaceProject) string {
	t.Helper()
	root := t.TempDir()
	sfdx := tc.project
	if sfdx == "" {
		sfdx = `{"sourceApiVersion":"` + tc.api + `","packageDirectories":[{"path":"force-app","default":true}]}`
	}
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), sfdx)
	if tc.scratchDef != "" {
		writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), tc.scratchDef)
	}
	for path, content := range tc.files {
		writeTestFile(t, filepath.Join(root, path), content)
	}
	return root
}

func runForeignNamespaceCheck(t *testing.T, tc foreignNamespaceProject) {
	t.Helper()
	root := writeForeignNamespaceProject(t, tc)
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	var errs []diagnostic.Diagnostic
	var got []string
	for _, d := range report.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		errs = append(errs, d)
		if d.Code == foreignNamespaceCode {
			position := "no-position"
			if d.Range != nil {
				position = fmt.Sprintf("%d:%d", d.Range.Start.Line, d.Range.Start.Column)
			}
			got = append(got, fmt.Sprintf("%s|%s|%s", filepath.ToSlash(d.File), position, d.Message))
		}
	}
	if len(tc.wantRejects) == 0 {
		if code != 0 || len(errs) != 0 {
			t.Fatalf("merge-base shape must check clean: exit=%d errors=%+v", code, errs)
		}
		return
	}
	var want []string
	for file, namespace := range tc.wantRejects {
		want = append(want, fmt.Sprintf("%s|no-position|%s", file, foreignNamespaceMessage(namespace)))
	}
	sort.Strings(want)
	sort.Strings(got)
	if code != 1 || len(errs) != len(want) || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("native deploy rejects\n%s\nGlade exit=%d rejected\n%s\nerrors=%+v", strings.Join(want, "\n"), code, strings.Join(got, "\n"), errs)
	}
}

// foreignNamespaceSubscriberFiles is the metadata of the captured bundle: a
// custom object and a Contact field, each named with a namespace prefix, and
// the object's own lookup field, which has no component result in any row.
func foreignNamespaceSubscriberFiles(object, contactField string) map[string]string {
	namespace := object[:strings.Index(object, "__")]
	return map[string]string{
		foreignNamespaceObjectFile(object):                          foreignNamespaceObjectXML(),
		foreignNamespaceFieldFile(object, namespace+"__Contact__c"): foreignNamespaceLookupFieldXML(namespace + "__Contact__c"),
		foreignNamespaceFieldFile("Contact", contactField):          foreignNamespaceTextFieldXML(contactField),
	}
}

// TestForeignNamespaceComponentNativeRows replays every native receipt. In a
// default Developer scratch org with an empty namespace and no package, a
// custom object and a Contact custom field whose names carry a namespace
// prefix each fail to deploy with the namespace message, at every source API
// 50.0 through 68.0.
func TestForeignNamespaceComponentNativeRows(t *testing.T) {
	file, err := os.Open(foreignNamespaceRows)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	type receipt struct {
		lines             []int
		object, field     string
		objectNS, fieldNS string
	}
	receipts := map[string]*receipt{} // bundle|api
	var order []string
	scanner := bufio.NewScanner(file)
	var header []string
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		cells := strings.Split(scanner.Text(), "\t")
		if header == nil {
			header = cells
			continue
		}
		row := map[string]string{}
		for i, name := range header {
			if i < len(cells) {
				row[name] = cells[i]
			}
		}
		key := row["bundle"] + "|" + row["api"]
		r := receipts[key]
		if r == nil {
			r = &receipt{}
			receipts[key] = r
			order = append(order, key)
		}
		r.lines = append(r.lines, lineNo)
		namespace, _, found := strings.Cut(strings.TrimPrefix(row["full_name"], "Contact."), "__")
		if !found || row["deploy_success"] != "false" || row["problem"] != foreignNamespaceMessage(namespace) {
			t.Fatalf("org.tsv:%d is not a captured namespace rejection: %v", lineNo, row)
		}
		switch {
		case row["component_type"] == "CustomObject" && r.object == "":
			r.object, r.objectNS = row["full_name"], namespace
		case row["component_type"] == "CustomField" && r.field == "" && strings.HasPrefix(row["full_name"], "Contact."):
			r.field, r.fieldNS = strings.TrimPrefix(row["full_name"], "Contact."), namespace
		default:
			t.Fatalf("org.tsv:%d has an unexpected component: %v", lineNo, row)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	apis := map[string]map[string]bool{}
	for _, key := range order {
		r := receipts[key]
		bundle, api, _ := strings.Cut(key, "|")
		if apis[bundle] == nil {
			apis[bundle] = map[string]bool{}
		}
		apis[bundle][api] = true
		t.Run(bundle+"/"+api, func(t *testing.T) {
			t.Logf("NATIVE foreign-namespace-component %s:%v %s %s", foreignNamespaceRowsRef, r.lines, map[string]string{"subscriber": "deploy", "object-only": "deploy-check-only"}[bundle], api)
			tc := foreignNamespaceProject{api: api, scratchDef: foreignNamespaceDefault}
			switch bundle {
			case "subscriber":
				if r.object == "" || r.field == "" {
					t.Fatalf("subscriber receipt lacks a component: %+v", r)
				}
				tc.files = foreignNamespaceSubscriberFiles(r.object, r.field)
				tc.wantRejects = map[string]string{
					foreignNamespaceObjectFile(r.object):          r.objectNS,
					foreignNamespaceFieldFile("Contact", r.field): r.fieldNS,
				}
			case "object-only":
				if r.object == "" || r.field != "" {
					t.Fatalf("object-only receipt has other components: %+v", r)
				}
				tc.files = map[string]string{
					foreignNamespaceObjectFile(r.object):                           foreignNamespaceObjectXML(),
					foreignNamespaceFieldFile(r.object, r.objectNS+"__Contact__c"): foreignNamespaceLookupFieldXML(r.objectNS + "__Contact__c"),
				}
				tc.wantRejects = map[string]string{foreignNamespaceObjectFile(r.object): r.objectNS}
			default:
				t.Fatalf("unknown bundle %q", bundle)
			}
			runForeignNamespaceCheck(t, tc)
		})
	}
	for _, bundle := range []string{"subscriber", "object-only"} {
		if len(apis[bundle]) != 19 {
			t.Fatalf("org.tsv bundle %s covers %d APIs; want 19 (50.0-68.0)", bundle, len(apis[bundle]))
		}
	}
}

// TestForeignNamespaceComponentConditions has one case per condition of the
// rule. The org shapes no receipt shows check clean.
func TestForeignNamespaceComponentConditions(t *testing.T) {
	const (
		object       = "gladens003__ParentRouteTwin__c"
		contactField = "gladens001__ParentRouteValue__c"
	)
	objectFile := foreignNamespaceObjectFile(object)
	fieldFile := foreignNamespaceFieldFile("Contact", contactField)
	subscriber := foreignNamespaceSubscriberFiles(object, contactField)
	both := map[string]string{objectFile: "gladens003", fieldFile: "gladens001"}
	with := func(base map[string]string, extra map[string]string) map[string]string {
		merged := map[string]string{}
		for k, v := range base {
			merged[k] = v
		}
		for k, v := range extra {
			merged[k] = v
		}
		return merged
	}
	namespaced := func(api, namespace string) string {
		return `{"sourceApiVersion":"` + api + `","namespace":"` + namespace + `","packageDirectories":[{"path":"force-app","default":true}]}`
	}
	for _, tc := range []struct {
		name string
		foreignNamespaceProject
	}{
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:36 deploy 67.0
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:37 deploy 67.0
		{"rejected/subscriber-bundle", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault, files: subscriber, wantRejects: both}},
		// Adjacent and edge APIs.
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:2 deploy 50.0
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:34 deploy 66.0
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:38 deploy 68.0
		{"rejected/api50", foreignNamespaceProject{api: "50.0", scratchDef: foreignNamespaceDefault, files: subscriber, wantRejects: both}},
		{"rejected/api66", foreignNamespaceProject{api: "66.0", scratchDef: foreignNamespaceDefault, files: subscriber, wantRejects: both}},
		{"rejected/api68", foreignNamespaceProject{api: "68.0", scratchDef: foreignNamespaceDefault, files: subscriber, wantRejects: both}},
		// One component: the object and its lookup field alone.
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:57 deploy-check-only 67.0
		{"rejected/object-only", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{
				objectFile: foreignNamespaceObjectXML(),
				foreignNamespaceFieldFile(object, "gladens003__Contact__c"): foreignNamespaceLookupFieldXML("gladens003__Contact__c"),
			},
			wantRejects: map[string]string{objectFile: "gladens003"}}},
		// Each rejected component names its own namespace next to components
		// that deploy (two namespaces in one receipt, next to three
		// accepted-or-dependent classes).
		// NATIVE foreign-namespace-component internal/apextest/testdata/conformance/foreign_namespace_component_deploy/org.tsv:36 deploy 67.0
		{"rejected/beside-local-components", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: with(subscriber, map[string]string{
				foreignNamespaceObjectFile("LocalTwin__c"):           foreignNamespaceObjectXML(),
				foreignNamespaceFieldFile("LocalTwin__c", "Note__c"): foreignNamespaceTextFieldXML("Note__c"),
				foreignNamespaceFieldFile("Contact", "LocalNote__c"): foreignNamespaceTextFieldXML("LocalNote__c"),
			}), wantRejects: both}},

		// Condition: org shape. The same sources deploy and run in an org
		// with namespace gladens003 and the gladens001 package installed.
		// NATIVE standard-parent-managed internal/apextest/testdata/conformance/standard_parent_routes/managed/org.tsv:2 anonymous,isTest 62.0,67.0
		{"merge-base/no-scratch-definition", foreignNamespaceProject{api: "67.0", files: subscriber}},
		{"merge-base/no-scratch-definition-api62", foreignNamespaceProject{api: "62.0", files: subscriber}},
		{"merge-base/unreadable-definition", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":`, files: subscriber}},
		{"merge-base/enterprise-edition", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Enterprise"}`, files: subscriber}},
		{"merge-base/definition-without-edition", foreignNamespaceProject{api: "67.0", scratchDef: `{"orgName":"default shape"}`, files: subscriber}},
		{"merge-base/definition-with-features", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Developer","features":["MultiCurrency"]}`, files: subscriber}},
		{"merge-base/definition-with-settings", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Developer","settings":{"caseSettings":{"systemUserEmail":"probe@example.com"}}}`, files: subscriber}},
		// The receipts' definition has orgName and edition only.
		{"merge-base/definition-with-description", foreignNamespaceProject{api: "67.0", scratchDef: `{"orgName":"default shape","edition":"Developer","description":"probe"}`, files: subscriber}},
		{"merge-base/definition-with-country", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Developer","country":"US"}`, files: subscriber}},
		{"merge-base/definition-with-password-feature", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Developer","features":["EnableSetPasswordInApi"]}`, files: subscriber}},
		{"merge-base/definition-with-orders", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Developer","settings":{"orderSettings":{"enableOrders":true}}}`, files: subscriber}},
		{"merge-base/glade-org-features", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: with(subscriber, map[string]string{"glade.yml": "org:\n  features: [MultiCurrency]\n"})}},

		// Condition: the org has no namespace and no package. No receipt
		// shows a namespaced org or a declared package rejecting a component.
		{"merge-base/project-namespace-own", foreignNamespaceProject{api: "67.0", project: namespaced("67.0", "gladens003"), scratchDef: foreignNamespaceDefault, files: subscriber}},
		{"merge-base/project-namespace-other", foreignNamespaceProject{api: "67.0", project: namespaced("67.0", "gladens009"), scratchDef: foreignNamespaceDefault, files: subscriber}},
		{"merge-base/external-namespaces-declared", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: with(subscriber, map[string]string{"glade.yml": "project:\n  externalNamespaces: [gladens001, gladens003]\n"})}},
		{"merge-base/external-namespace-unrelated", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: with(subscriber, map[string]string{"glade.yml": "project:\n  externalNamespaces: [gladens009]\n"})}},

		// Condition: source API 50.0-68.0.
		{"merge-base/api49", foreignNamespaceProject{api: "49.0", scratchDef: foreignNamespaceDefault, files: subscriber}},

		// Condition: the component name carries a namespace prefix.
		{"merge-base/unprefixed-components", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{
				foreignNamespaceObjectFile("ParentRouteTwin__c"):              foreignNamespaceObjectXML(),
				foreignNamespaceFieldFile("ParentRouteTwin__c", "Contact__c"): foreignNamespaceLookupFieldXML("Contact__c"),
				foreignNamespaceFieldFile("Contact", "ParentRouteValue__c"):   foreignNamespaceTextFieldXML("ParentRouteValue__c"),
			}}},

		// Every component kind, parent and set.
		// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/deploy.tsv (namespaced-kinds) deploy 50.0, 62.0, 68.0
		{"rejected/field-on-other-standard-object", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{foreignNamespaceFieldFile("Account", contactField): foreignNamespaceTextFieldXML(contactField)}, wantRejects: map[string]string{foreignNamespaceFieldFile("Account", contactField): "gladens001"}}},
		{"rejected/field-on-local-custom-object", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{
				foreignNamespaceObjectFile("LocalTwin__c"):              foreignNamespaceObjectXML(),
				foreignNamespaceFieldFile("LocalTwin__c", contactField): foreignNamespaceTextFieldXML(contactField),
			}, wantRejects: map[string]string{foreignNamespaceFieldFile("LocalTwin__c", contactField): "gladens001"}}},
		{"merge-base/unprefixed-contact-field", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{foreignNamespaceFieldFile("Contact", "ParentRouteValue__c"): foreignNamespaceTextFieldXML("ParentRouteValue__c")}}},

		{"rejected/contact-field-without-object", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{foreignNamespaceFieldFile("Contact", contactField): foreignNamespaceTextFieldXML(contactField)}, wantRejects: map[string]string{fieldFile: "gladens001"}}},
		{"rejected/two-namespaced-objects", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: with(subscriber, map[string]string{foreignNamespaceObjectFile("gladens003__ParentRouteOther__c"): foreignNamespaceObjectXML()}), wantRejects: with(both, map[string]string{foreignNamespaceObjectFile("gladens003__ParentRouteOther__c"): "gladens003"})}},
		{"rejected/two-namespaced-contact-fields", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: with(subscriber, map[string]string{foreignNamespaceFieldFile("Contact", "gladens001__ParentRouteOther__c"): foreignNamespaceTextFieldXML("gladens001__ParentRouteOther__c")}), wantRejects: with(both, map[string]string{foreignNamespaceFieldFile("Contact", "gladens001__ParentRouteOther__c"): "gladens001"})}},
		{"rejected/custom-metadata-type", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{foreignNamespaceObjectFile("gladens003__ParentRouteTwin__mdt"): `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Twin</label><pluralLabel>Twins</pluralLabel><visibility>Public</visibility></CustomObject>`}, wantRejects: map[string]string{foreignNamespaceObjectFile("gladens003__ParentRouteTwin__mdt"): "gladens003"}}},
		{"rejected/platform-event", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			files: map[string]string{foreignNamespaceObjectFile("gladens003__ParentRouteTwin__e"): `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>StandardVolume</eventType><label>Twin</label><pluralLabel>Twins</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`}, wantRejects: map[string]string{foreignNamespaceObjectFile("gladens003__ParentRouteTwin__e"): "gladens003"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runForeignNamespaceCheck(t, tc.foreignNamespaceProject)
		})
	}
}

type foreignNamespaceTestReport struct {
	Status string `json:"status"`
	Tests  []struct {
		MethodName string `json:"methodName"`
		Status     string `json:"status"`
	} `json:"tests"`
}

// foreignNamespaceRouteFiles adds one @IsTest class to files, saved at api.
func foreignNamespaceRouteFiles(api string, files map[string]string) map[string]string {
	const classes = "force-app/main/default/classes/"
	merged := map[string]string{
		classes + "ForeignNamespaceRouteTest.cls":          "@IsTest private class ForeignNamespaceRouteTest { @IsTest static void observe() { System.assertEquals('Parent', new Contact(LastName='Parent').LastName); } }",
		classes + "ForeignNamespaceRouteTest.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`,
	}
	for path, content := range files {
		merged[path] = content
	}
	return merged
}

func runForeignNamespaceTestRoute(t *testing.T, root string) (int, foreignNamespaceTestReport, string) {
	t.Helper()
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"test", "--project", root, "--class", "ForeignNamespaceRouteTest", "--json", "--no-progress", "--read-only", "--no-cache", "--parallelism", "1"}, &out, &stderr)
	var report foreignNamespaceTestReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode test report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	return code, report, out.String() + stderr.String()
}

// TestForeignNamespaceComponentTestRouteNativeRows replays the subscriber
// receipts on the test route. Each one deployed the namespaced custom object,
// the namespaced Contact field and an @IsTest class together; the deploy
// failed on both components at every source API 50.0 through 68.0, so the
// test method was not reached. Glade fails every selected test with the
// component errors.
func TestForeignNamespaceComponentTestRouteNativeRows(t *testing.T) {
	file, err := os.Open(foreignNamespaceRows)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := map[string][]int{}
	var apis []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		cells := strings.Split(scanner.Text(), "\t")
		if lineNo == 1 || len(cells) < 3 || cells[2] != "subscriber" {
			continue
		}
		if cells[1] != "deploy" {
			t.Fatalf("org.tsv:%d: subscriber receipt on route %q", lineNo, cells[1])
		}
		if lines[cells[0]] == nil {
			apis = append(apis, cells[0])
		}
		lines[cells[0]] = append(lines[cells[0]], lineNo)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(apis) != 19 {
		t.Fatalf("org.tsv subscriber receipts cover %d APIs; want 19 (50.0-68.0)", len(apis))
	}
	const (
		object       = "gladens003__ParentRouteTwin__c"
		contactField = "gladens001__ParentRouteValue__c"
	)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE foreign-namespace-component %s:%v deploy+isTest %s", foreignNamespaceRowsRef, lines[api], api)
			root := writeForeignNamespaceProject(t, foreignNamespaceProject{api: api, scratchDef: foreignNamespaceDefault,
				files: foreignNamespaceRouteFiles(api, foreignNamespaceSubscriberFiles(object, contactField))})
			code, report, output := runForeignNamespaceTestRoute(t, root)
			if code == 0 || len(report.Tests) != 1 || report.Tests[0].Status != "compile_error" {
				t.Fatalf("native deploy failure: test not reached; Glade exit=%d report=%+v\n%s", code, report, output)
			}
			for _, want := range []string{
				filepath.FromSlash(foreignNamespaceObjectFile(object)) + ": " + foreignNamespaceCode + ": " + foreignNamespaceMessage("gladens003"),
				filepath.FromSlash(foreignNamespaceFieldFile("Contact", contactField)) + ": " + foreignNamespaceCode + ": " + foreignNamespaceMessage("gladens001"),
			} {
				if !strings.Contains(output, jsonText(t, want)) {
					t.Fatalf("test report lacks %q\n%s", want, output)
				}
			}
		})
	}
}

// jsonText is s as it appears inside a JSON string.
func jsonText(t *testing.T, s string) string {
	t.Helper()
	encoded, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Trim(string(encoded), `"`)
}

// TestForeignNamespaceComponentTestRouteConditions pins each test-route shape
// no receipt shows at merge-base behavior: the test runs and passes. Only the
// subscriber component set was deployed beside a test class; the object-only
// receipts are check-only deploys with no test.
func TestForeignNamespaceComponentTestRouteConditions(t *testing.T) {
	const (
		object       = "gladens003__ParentRouteTwin__c"
		contactField = "gladens001__ParentRouteValue__c"
	)
	subscriber := foreignNamespaceSubscriberFiles(object, contactField)
	with := func(extra map[string]string) map[string]string {
		merged := map[string]string{}
		for k, v := range subscriber {
			merged[k] = v
		}
		for k, v := range extra {
			merged[k] = v
		}
		return merged
	}
	for _, tc := range []struct {
		name string
		foreignNamespaceProject
	}{
		{"object-only", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault, files: map[string]string{
			foreignNamespaceObjectFile(object):                               foreignNamespaceObjectXML(),
			foreignNamespaceFieldFile(object, "gladens003__Contact__c"):      foreignNamespaceLookupFieldXML("gladens003__Contact__c"),
			foreignNamespaceFieldFile("Contact", "LocalParentRouteValue__c"): foreignNamespaceTextFieldXML("LocalParentRouteValue__c"),
		}}},
		{"contact-field-without-object", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault, files: map[string]string{
			foreignNamespaceFieldFile("Contact", contactField): foreignNamespaceTextFieldXML(contactField),
		}}},
		{"two-namespaced-contact-fields", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault, files: with(map[string]string{
			foreignNamespaceFieldFile("Contact", "gladens001__ParentRouteOther__c"): foreignNamespaceTextFieldXML("gladens001__ParentRouteOther__c"),
		})}},
		{"two-namespaced-objects", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault, files: with(map[string]string{
			foreignNamespaceObjectFile("gladens003__ParentRouteOther__c"): foreignNamespaceObjectXML(),
		})}},
		{"no-scratch-definition", foreignNamespaceProject{api: "67.0", files: subscriber}},
		{"definition-with-features", foreignNamespaceProject{api: "67.0", scratchDef: `{"edition":"Developer","features":["MultiCurrency"]}`, files: subscriber}},
		{"project-namespace", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault,
			project: `{"sourceApiVersion":"67.0","namespace":"gladens003","packageDirectories":[{"path":"force-app","default":true}]}`, files: subscriber}},
		{"external-namespaces-declared", foreignNamespaceProject{api: "67.0", scratchDef: foreignNamespaceDefault, files: with(map[string]string{
			"glade.yml": "project:\n  externalNamespaces: [gladens001, gladens003]\n",
		})}},
		{"api49", foreignNamespaceProject{api: "49.0", scratchDef: foreignNamespaceDefault, files: subscriber}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.files = foreignNamespaceRouteFiles(tc.api, tc.files)
			code, report, output := runForeignNamespaceTestRoute(t, writeForeignNamespaceProject(t, tc.foreignNamespaceProject))
			if code != 0 || report.Status != "passed" || len(report.Tests) != 1 || report.Tests[0].Status != "pass" {
				t.Fatalf("merge-base test route: exit=%d report=%+v\n%s", code, report, output)
			}
		})
	}
}

// TestForeignNamespaceComponentAnonymousRouteKeepsMergeBase pins the
// anonymous route. No receipt executed an anonymous block beside these
// components, so `glade exec` keeps its merge-base result.
func TestForeignNamespaceComponentAnonymousRouteKeepsMergeBase(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := foreignNamespaceSubscriberFiles("gladens003__ParentRouteTwin__c", "gladens001__ParentRouteValue__c")
			root := writeForeignNamespaceProject(t, foreignNamespaceProject{api: api, scratchDef: foreignNamespaceDefault, files: files})
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, "System.debug('OBS ' + new Contact(LastName='Parent').LastName);"}, &out, &stderr)
			if code != 0 || !strings.Contains(out.String()+stderr.String(), "OBS Parent") {
				t.Fatalf("merge-base anonymous route: exit=%d\n%s\n%s", code, out.String(), stderr.String())
			}
		})
	}
}
