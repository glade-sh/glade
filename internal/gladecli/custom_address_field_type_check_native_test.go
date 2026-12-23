package gladecli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

const (
	customAddressTypeRows    = "../apextest/testdata/conformance/custom_address_field_data_type/org.tsv"
	customAddressTypeMessage = "Invalid data type."
	customAddressTypeDefault = `{"orgName":"default shape","edition":"Developer"}`
	customAddressTypeField   = "force-app/main/default/objects/Account/fields/Venue__c.field-meta.xml"
)

type customAddressTypeProject struct {
	api         string
	scratchDef  string            // "" omits config/project-scratch-def.json
	fieldType   string            // type of Account.Venue__c; "" omits it
	extra       map[string]string // relative path -> content
	wantRejects []string          // field files reported with the native message
}

func customAddressFieldXML(name, fieldType string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>` + name + `</fullName><label>Venue</label><type>` + fieldType + `</type></CustomField>`
}

func runCustomAddressTypeCheck(t *testing.T, tc customAddressTypeProject) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+tc.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	if tc.scratchDef != "" {
		writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), tc.scratchDef)
	}
	if tc.fieldType != "" {
		writeTestFile(t, filepath.Join(root, customAddressTypeField), customAddressFieldXML("Venue__c", tc.fieldType))
	}
	for path, content := range tc.extra {
		writeTestFile(t, filepath.Join(root, path), content)
	}
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	var errs []diagnostic.Diagnostic
	var rejected []string
	for _, d := range report.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		errs = append(errs, d)
		if d.Message == customAddressTypeMessage && d.Code == "GLADEPROJECT008" {
			rejected = append(rejected, filepath.ToSlash(d.File))
		}
	}
	sort.Strings(rejected)
	if len(tc.wantRejects) == 0 {
		if code != 0 || len(errs) != 0 {
			t.Fatalf("merge-base shape must check clean: exit=%d errors=%+v", code, errs)
		}
		return
	}
	if code != 1 || len(errs) != len(tc.wantRejects) || strings.Join(rejected, ",") != strings.Join(tc.wantRejects, ",") {
		t.Fatalf("native deploy rejects %v with %q; Glade exit=%d rejected=%v errors=%+v", tc.wantRejects, customAddressTypeMessage, code, rejected, errs)
	}
}

// TestCustomAddressFieldTypeNativeRows replays every archived native deploy:
// an Address custom field on a standard object, in a default Developer scratch
// definition without the custom Address field setting, fails as a CustomField
// component with "Invalid data type." at every source API 50.0 through 68.0.
func TestCustomAddressFieldTypeNativeRows(t *testing.T) {
	file, err := os.Open(customAddressTypeRows)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var header []string
	seen := map[string]bool{}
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
		if row["component_type"] != "CustomField" || row["field_type"] != "Address" || row["address_setting"] != "absent" ||
			row["parent_object"] != "Account" || row["deploy_success"] != "false" || row["problem"] != customAddressTypeMessage {
			t.Fatalf("org.tsv:%d is not a captured default-shape rejection: %v", lineNo, row)
		}
		api := row["api"]
		if seen[api] {
			continue
		}
		seen[api] = true
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE custom-address-field-invalid-data-type internal/apextest/testdata/conformance/custom_address_field_data_type/org.tsv:%d deploy %s", lineNo, api)
			runCustomAddressTypeCheck(t, customAddressTypeProject{
				api: api, scratchDef: customAddressTypeDefault, fieldType: "Address",
				wantRejects: []string{customAddressTypeField},
			})
		})
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 19 {
		t.Fatalf("org.tsv covers %d APIs; want 19 (50.0-68.0)", len(seen))
	}
}

// TestCustomAddressFieldTypeConditions has one case per condition of the rule.
// The uncaptured shapes check clean.
func TestCustomAddressFieldTypeConditions(t *testing.T) {
	enabled := `{"edition":"Developer","settings":{"customAddressFieldSettings":{"enableCustomAddressField":true}}}`
	disabled := `{"edition":"Developer","settings":{"customAddressFieldSettings":{"enableCustomAddressField":false}}}`
	settingsSource := `<?xml version="1.0" encoding="UTF-8"?>
<CustomAddressFieldSettings xmlns="http://soap.sforce.com/2006/04/metadata"><enableCustomAddressField>true</enableCustomAddressField></CustomAddressFieldSettings>`
	customObject := `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Spot</label><pluralLabel>Spots</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`
	const customObjectField = "force-app/main/default/objects/Spot__c/fields/Venue__c.field-meta.xml"
	const secondField = "force-app/main/default/objects/Account/fields/Depot__c.field-meta.xml"
	for _, tc := range []struct {
		name string
		customAddressTypeProject
	}{
		// NATIVE custom-address-field-invalid-data-type internal/apextest/testdata/conformance/custom_address_field_data_type/org.tsv:19 deploy 67.0
		{"rejected/default-shape", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault, fieldType: "Address", wantRejects: []string{customAddressTypeField}}},
		// Adjacent APIs. NATIVE org.tsv:18 deploy 66.0 and org.tsv:20 deploy 68.0.
		{"rejected/api66", customAddressTypeProject{api: "66.0", scratchDef: customAddressTypeDefault, fieldType: "Address", wantRejects: []string{customAddressTypeField}}},
		{"rejected/api68", customAddressTypeProject{api: "68.0", scratchDef: customAddressTypeDefault, fieldType: "Address", wantRejects: []string{customAddressTypeField}}},
		// Each field is its own CustomField component in the deploy result.
		{"rejected/two-fields", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault, fieldType: "Address",
			extra:       map[string]string{secondField: customAddressFieldXML("Depot__c", "Address")},
			wantRejects: []string{secondField, customAddressTypeField}}}, // sorted,
		// Condition: setting. NATIVE address_location/org.tsv:14 anonymous 67.0
		// (enableCustomAddressField=true; the same field deploys and runs).
		{"accepted/setting-enabled", customAddressTypeProject{api: "67.0", scratchDef: enabled, fieldType: "Address"}},
		// NATIVE custom_address_fields/RUN-FACTS.txt deployment_success at 50.0-68.0 with CustomAddressField settings source.
		{"accepted/settings-source", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault, fieldType: "Address",
			extra: map[string]string{"force-app/main/default/settings/CustomAddressField.settings-meta.xml": settingsSource}}},
		// Any read definition that names the setting suppresses the rule.
		{"accepted/definition-file-enables", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault, fieldType: "Address",
			extra: map[string]string{
				"sfdx-project.json":       `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true,"definitionFile":"config/address-def.json"}]}`,
				"config/address-def.json": enabled,
			}}},
		// Condition: field type. Merge base: other types are unchanged.
		{"merge-base/text-type", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault, fieldType: "Text"}},
		// Uncaptured shapes keep merge-base behavior.
		{"merge-base/type-case", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault, fieldType: "address"}},
		{"merge-base/setting-explicit-false", customAddressTypeProject{api: "67.0", scratchDef: disabled, fieldType: "Address"}},
		{"merge-base/no-scratch-definition", customAddressTypeProject{api: "67.0", fieldType: "Address"}},
		{"merge-base/unreadable-definition", customAddressTypeProject{api: "67.0", scratchDef: `{"settings":`, fieldType: "Address"}},
		// Every parent object.
		// NATIVE deployed_components internal/apextest/testdata/conformance/deployed_components/deploy.tsv (address-order) deploy 50.0, 62.0, 68.0
		{"rejected/other-standard-object", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault,
			extra:       map[string]string{"force-app/main/default/objects/Contact/fields/Venue__c.field-meta.xml": customAddressFieldXML("Venue__c", "Address")},
			wantRejects: []string{"force-app/main/default/objects/Contact/fields/Venue__c.field-meta.xml"}}},
		{"rejected/custom-object-parent", customAddressTypeProject{api: "67.0", scratchDef: customAddressTypeDefault,
			wantRejects: []string{customObjectField},
			extra: map[string]string{
				"force-app/main/default/objects/Spot__c/Spot__c.object-meta.xml": customObject,
				customObjectField: customAddressFieldXML("Venue__c", "Address"),
			}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runCustomAddressTypeCheck(t, tc.customAddressTypeProject)
		})
	}
}
