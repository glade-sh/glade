package gladecli

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

const deployedComponentsFixture = "../apextest/testdata/conformance/deployed_components"

type deployedComponentRow struct {
	file, position, message string
}

// deployedComponentFile names the file a native row gives for a source file:
// every part of an object is in the object's own composed file.
func deployedComponentFile(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	if at := slices.Index(parts, "objects"); at >= 0 && at+1 < len(parts) {
		return strings.TrimSuffix(parts[at+1], ".object") + ".object"
	}
	if name := strings.TrimSuffix(parts[len(parts)-1], "-meta.xml"); !strings.HasSuffix(name, ".labels") {
		return name
	}
	return "CustomLabels.labels" // every label file deploys as this one
}

func deployedComponentRows(t *testing.T, root string) map[deployedComponentRow]int {
	t.Helper()
	result, err := runCheck(context.Background(), []string{"--project", root, "--json", "--no-progress", "--no-cache"}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[deployedComponentRow]int)
	for _, d := range result.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		var at diagnostic.Position
		if d.Range != nil {
			at = d.Range.Start
		}
		if d.NativePosition != nil {
			at = *d.NativePosition
		}
		if d.NativeLine != nil {
			at.Line = *d.NativeLine
		}
		message := d.Message
		if d.NativeMessage != "" {
			message = d.NativeMessage
		}
		if testing.Verbose() {
			t.Logf("%s %s %d:%d %s", d.Code, d.File, at.Line, at.Column, message)
		}
		rows[deployedComponentRow{deployedComponentFile(d.File), fmt.Sprintf("%d:%d", at.Line, at.Column), message}]++
	}
	return rows
}

func volatilePermissionRow(row deployedComponentRow) bool {
	return slices.ContainsFunc([]string{"apexClass", "apexPage", "customPermission"}, func(tag string) bool {
		return strings.HasPrefix(row.message, "In field: "+tag+" - no ")
	})
}

func compareDeployedComponents(t *testing.T, native, glade map[deployedComponentRow]int) {
	t.Helper()
	var differences []string
	for row, count := range native {
		if n := count - glade[row]; n > 0 {
			differences = append(differences, fmt.Sprintf("missing %d: %s %s %q", n, row.file, row.position, row.message))
		}
	}
	for row, count := range glade {
		if n := count - native[row]; n > 0 {
			differences = append(differences, fmt.Sprintf("extra %d: %s %s %q", n, row.file, row.position, row.message))
		}
	}
	slices.Sort(differences)
	if len(differences) > 200 {
		differences = append(differences[:200], fmt.Sprintf("and %d more", len(differences)-200))
	}
	if len(differences) != 0 {
		t.Errorf("%s", strings.Join(differences, "\n"))
	}
}

func writePlainDeveloperProject(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName":"default shape","edition":"Developer"}`)
	return root
}

func copyDeployedSources(t *testing.T, from, to, old, replacement string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		writeTestFile(t, filepath.Join(to, relative), strings.ReplaceAll(string(body), old, replacement))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A component that names something a plain Developer org does not have is
// rejected, and is missing for every component that names it.
//
// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestDeployedComponentsNativeRows(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(deployedComponentsFixture, "deploy.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	unescape := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t")
	native := make(map[string]map[deployedComponentRow]int)
	var order []string
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		cells := strings.Split(line, "\t")
		if len(cells) != 8 {
			t.Fatalf("deploy.tsv:%d has %d cells", i+1, len(cells))
		}
		if i == 0 {
			continue
		}
		key := cells[0] + "/" + cells[1]
		if native[key] == nil {
			native[key] = make(map[deployedComponentRow]int)
			order = append(order, key)
		}
		native[key][deployedComponentRow{filepath.Base(cells[4]), cells[5] + ":" + cells[6], unescape.Replace(cells[7])}]++
	}
	// A bundle without rows deploys without a problem.
	bundles, err := os.ReadDir(deployedComponentsFixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, bundle := range bundles {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			if key := bundle.Name() + "/" + api; bundle.IsDir() && native[key] == nil {
				order = append(order, key)
			}
		}
	}
	for _, key := range order {
		t.Run(key, func(t *testing.T) {
			bundle, api, _ := strings.Cut(key, "/")
			root := writePlainDeveloperProject(t, api)
			copyDeployedSources(t, filepath.Join(deployedComponentsFixture, bundle), root, "__API__", api)
			glade := deployedComponentRows(t, root)
			// The org names a missing class, page or custom permission in no
			// fixed order (RUN-FACTS.txt).
			for row := range native[key] {
				if !volatilePermissionRow(row) || glade[row] != 0 {
					continue
				}
				for _, other := range []string{"50.0", "62.0", "68.0"} {
					for alternative := range native[bundle+"/"+other] {
						if alternative.file == row.file && volatilePermissionRow(alternative) && glade[alternative] == 1 {
							delete(glade, alternative)
							glade[row] = 1
						}
					}
				}
			}
			compareDeployedComponents(t, native[key], glade)
		})
	}
}

// An object file in metadata format holds what a source deployment composes, so
// its parts are declared, and rejected, like the parts in files of their own.
//
// NATIVE composed_object_positions internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestDeployedMetadataFormatObject(t *testing.T) {
	const namespace = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	text := func(name string) string {
		return "    <fields>\n        <fullName>" + name + "</fullName>\n        <label>L</label>\n        <length>40</length>\n        <type>Text</type>\n    </fields>\n"
	}
	grant := func(field string) string {
		return `<PermissionSet ` + namespace + `><fieldPermissions><editable>false</editable><field>` + field + `</field><readable>true</readable></fieldPermissions><label>L</label></PermissionSet>`
	}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := writePlainDeveloperProject(t, api)
			base := filepath.Join(root, "force-app")
			writeTestFile(t, filepath.Join(base, "objects", "Leg__c.object"), "<?xml version=\"1.0\"?>\n<CustomObject "+namespace+">\n    <deploymentStatus>Deployed</deploymentStatus>\n"+text("T__c")+text("zork__N__c")+
				"    <label>L</label>\n    <nameField>\n        <label>Name</label>\n        <type>Text</type>\n    </nameField>\n    <pluralLabel>L</pluralLabel>\n    <sharingModel>ReadWrite</sharingModel>\n</CustomObject>\n")
			writeTestFile(t, filepath.Join(base, "objects", "Account.object"), "<?xml version=\"1.0\"?>\n<CustomObject "+namespace+">\n"+text("T__c")+"</CustomObject>\n")
			writeTestFile(t, filepath.Join(base, "permissionsets", "Good.permissionset"), grant("Account.T__c"))
			writeTestFile(t, filepath.Join(base, "permissionsets", "GoodLeg.permissionset"), grant("Leg__c.T__c"))
			writeTestFile(t, filepath.Join(base, "permissionsets", "Bad.permissionset"), grant("Account.No__c"))
			writeTestFile(t, filepath.Join(base, "classes", "Use.cls"), "public class Use {\n  static void run() {\n    Leg__c a = new Leg__c(T__c = 'x');\n    a.No__c = 'x';\n    insert a;\n  }\n}\n")
			compareDeployedComponents(t, map[deployedComponentRow]int{
				{"Leg__c.object", "10:13", "Cannot create a new component with the namespace: zork.  Only components in the same namespace as the organization can be created through the API"}: 1,
				{"Bad.permissionset", "0:0", "In field: field - no CustomField named Account.No__c found"}:                                                                                      1,
				{"Use.cls", "4:7", "Variable does not exist: No__c"}:                                                                                                                            1,
			}, deployedComponentRows(t, root))
		})
	}
}

// The other captured deployments to a plain Developer org give the same rows
// when the project proves the org plain.
//
// NATIVE deployed_missing_types internal/apextest/testdata/conformance/deployed_missing_types/deploy.tsv deploy 50.0, 62.0, 68.0
// NATIVE soql_query_problem internal/apextest/testdata/conformance/soql_query_problem/deploy.tsv deploy 50.0, 62.0, 68.0
// NATIVE user_portal_fields_plain_developer internal/apextest/testdata/conformance/user_portal_fields_plain_developer/deploy.tsv deploy 50.0-68.0
func TestPlainDeveloperDeploymentNativeRows(t *testing.T) {
	unescape := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t")
	for _, behavior := range []string{"deployed_missing_types", "soql_query_problem", "user_portal_fields_plain_developer"} {
		directory := filepath.Join("..", "apextest", "testdata", "conformance", behavior)
		data, err := os.ReadFile(filepath.Join(directory, "deploy.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(behavior+"/"+api, func(t *testing.T) {
				native := make(map[deployedComponentRow]int)
				for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
					cells := strings.Split(line, "\t")
					if cells[0] == api {
						native[deployedComponentRow{filepath.Base(cells[3]), cells[4] + ":" + cells[5], unescape.Replace(cells[6])}]++
					}
				}
				root := writePlainDeveloperProject(t, api)
				copyDeployedSources(t, filepath.Join(directory, "project", "force-app"), filepath.Join(root, "force-app"), "<apiVersion>67.0<", "<apiVersion>"+api+"<")
				compareDeployedComponents(t, native, deployedComponentRows(t, root))
			})
		}
	}
}

// One custom field and one record type on every standard object.
//
// NATIVE deployed_components internal/gladecli/plain_developer_objects.tsv deploy 50.0, 62.0, 68.0
// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/missing_standard_objects.txt deploy 50.0, 62.0, 68.0
func TestDeployedStandardObjectPartsNativeRows(t *testing.T) {
	missing, err := os.ReadFile(filepath.Join(deployedComponentsFixture, "missing_standard_objects.txt"))
	if err != nil {
		t.Fatal(err)
	}
	fieldText := map[string]string{
		"cannot-add":      "Cannot add custom fields to entity: %s",
		"entity-picklist": "Entity Enumeration Or ID: bad value for restricted picklist field: %s",
		"maximum":         "reached maximum number of custom fields: You have reached the maximum number of custom fields. See Purge Deleted Custom Fields in Salesforce Help to learn how to free up any deleted custom fields.",
		"missing":         "Entity '%s' not found.",
	}
	recordTypeText := map[string]string{
		"type-picklist":    "SObject Type Name: bad value for restricted picklist field: %s",
		"not-allowed":      "You are not allowed to modify record types on %s",
		"business-process": "Required field is missing: businessProcess",
		"missing":          "Unable to find the SObject type for the record type '%s.Mc'",
	}
	parts := []struct {
		name, directory, suffix, body, column string
		text                                  map[string]string
		cell                                  int
	}{
		{"fields", "fields", "Mc__c.field-meta.xml", `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Mc__c</fullName><label>L</label><length>80</length><type>Text</type></CustomField>`, "3:13", fieldText, 1},
		{"recordTypes", "recordTypes", "Mc.recordType-meta.xml", `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Mc</fullName><active>true</active><label>L</label></RecordType>`, "3:18", recordTypeText, 2},
	}
	rows := strings.Split(strings.TrimSpace(plainDeveloperObjects), "\n")[1:]
	for _, name := range strings.Fields(string(missing)) {
		rows = append(rows, name+"\tmissing\tmissing\tmissing")
	}
	for _, api := range []string{"50.0", "68.0"} {
		for _, part := range parts {
			t.Run(part.name+"/"+api, func(t *testing.T) {
				root := writePlainDeveloperProject(t, api)
				native := make(map[deployedComponentRow]int)
				for _, row := range rows {
					cells := strings.Split(row, "\t")
					writeTestFile(t, filepath.Join(root, "force-app", "main", "default", "objects", cells[0], part.directory, part.suffix), part.body)
					if cells[part.cell] == "+" {
						continue
					}
					text, ok := part.text[cells[part.cell]]
					if !ok {
						t.Fatalf("%s has no message for %q", cells[0], cells[part.cell])
					}
					native[deployedComponentRow{cells[0] + ".object", part.column, strings.Replace(text, "%s", cells[0], 1)}]++
				}
				compareDeployedComponents(t, native, deployedComponentRows(t, root))
			})
		}
	}
}

// One lookup to, one permission set for and one object file of every standard
// object. The other answers of the org to those files (history tracking, a
// permission that needs another one) are not modeled.
//
// NATIVE deployed_components internal/gladecli/plain_developer_objects.tsv deploy 50.0, 68.0
func TestDeployedStandardObjectReferencesNativeRows(t *testing.T) {
	lookupText := map[string]string{
		"missing":         "referenceTo value of '%s' does not resolve to a valid sObject type",
		"domain-picklist": "Domain: bad value for restricted picklist field: %s",
		"interface":       "Cannot add a master/detail or lookup relationship child to entity interface %s",
	}
	const namespace = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := writePlainDeveloperProject(t, api)
			base := filepath.Join(root, "force-app", "main", "default")
			messages := func(rows map[deployedComponentRow]int) []string {
				var out []string
				for row := range rows {
					out = append(out, row.file+" "+row.message)
				}
				slices.Sort(out)
				return out
			}
			native := make(map[deployedComponentRow]int)
			add := func(file, message string) { native[deployedComponentRow{file: file, message: message}]++ }
			for i, row := range strings.Split(strings.TrimSpace(plainDeveloperObjects), "\n")[1:] {
				cells := strings.Split(row, "\t")
				name := cells[0]
				parent := fmt.Sprintf("Lk%d__c", i)
				writeTestFile(t, filepath.Join(base, "objects", parent, parent+".object-meta.xml"), `<CustomObject `+namespace+`><deploymentStatus>Deployed</deploymentStatus><label>L</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>L</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`)
				writeTestFile(t, filepath.Join(base, "objects", parent, "fields", "F__c.field-meta.xml"), `<CustomField `+namespace+`><fullName>F__c</fullName><label>L</label><referenceTo>`+name+`</referenceTo><relationshipName>R</relationshipName><type>Lookup</type></CustomField>`)
				writeTestFile(t, filepath.Join(base, "permissionsets", "Pp"+name+".permissionset-meta.xml"), `<PermissionSet `+namespace+`><label>L</label><objectPermissions><allowRead>true</allowRead><object>`+name+`</object></objectPermissions></PermissionSet>`)
				writeTestFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), `<CustomObject `+namespace+`><enableHistory>false</enableHistory></CustomObject>`)
				if text := lookupText[cells[3]]; text != "" {
					add(parent+".object", strings.Replace(text, "%s", name, 1))
				} else if cells[3] != "+" {
					t.Fatalf("%s has no message for %q", name, cells[3])
				}
				if cells[1] == "missing" {
					add("Pp"+name+".permissionset", "In field: object - no CustomObject named "+name+" found")
					add(name+".object", "'"+name+"' does not resolve to a valid sObject type, fullName must end with: __b, __c, __e, __kav, __mdt, __x")
				}
			}
			want, got := messages(native), messages(deployedComponentRows(t, root))
			for _, item := range want {
				if !slices.Contains(got, item) {
					t.Errorf("missing: %s", item)
				}
			}
			for _, item := range got {
				if !slices.Contains(want, item) {
					t.Errorf("extra: %s", item)
				}
			}
		})
	}
}

// Each row of field_grants.tsv is one permission set that grants one field, in
// a deployment with the objects of field-grants; each row of
// field_grant_order.tsv is one permission set with several grants. A name
// followed by =r, =w or = is readable, only editable or neither.
func TestDeployedFieldGrantsNativeRows(t *testing.T) {
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := writePlainDeveloperProject(t, api)
			copyDeployedSources(t, filepath.Join(deployedComponentsFixture, "field-grants"), root, "__API__", api)
			native := make(map[deployedComponentRow]int)
			for _, table := range []string{"field_grants", "field_grant_order"} {
				data, err := os.ReadFile(filepath.Join(deployedComponentsFixture, table+".tsv"))
				if err != nil {
					t.Fatal(err)
				}
				for i, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n")[1:] {
					grants, message, ok := strings.Cut(line, "\t")
					if !ok {
						t.Fatalf("%s.tsv:%d has no diagnostic column", table, i+2)
					}
					var body strings.Builder
					for _, grant := range strings.Fields(grants) {
						field, access, explicit := strings.Cut(grant, "=")
						readable := !explicit || strings.Contains(access, "r")
						fmt.Fprintf(&body, "<fieldPermissions><editable>%t</editable><field>%s</field><readable>%t</readable></fieldPermissions>", strings.Contains(access, "w"), field, readable)
					}
					name := fmt.Sprintf("%s%04d.permissionset", strings.ReplaceAll(table, "_", ""), i+2)
					writeTestFile(t, filepath.Join(root, "force-app", "main", "default", "permissionsets", name+"-meta.xml"),
						`<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">`+body.String()+`<label>L</label></PermissionSet>`)
					if message != "" {
						native[deployedComponentRow{name, "0:0", message}]++
					}
				}
			}
			compareDeployedComponents(t, native, deployedComponentRows(t, root))
		})
	}
}
