package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPlainSavedFieldNamesNative(t *testing.T) {
	// The configured sweep supplies the original method roster. The plain
	// Developer capture supplies the expected fields without a schema snapshot.
	roster := savedFieldDebugRows(t)["68.0"]
	var objects []string
	for entry := range roster {
		if _, object, ok := strings.Cut(entry, ".fields"); ok {
			objects = append(objects, object)
		}
	}
	slices.Sort(objects)
	if len(objects) != 175 {
		t.Fatalf("got %d field-list targets, want 175", len(objects))
	}
	rows := tier2NativeRows(t, "testdata/conformance/lookup_shape/inventory.tsv")
	// A later capture replaces the inventory of an object that gained fields.
	rows = append(rows, tier2NativeRows(t, "testdata/conformance/standard_catalog_additions/field-inventory.tsv")...)
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		native := make(map[string][]string)
		for _, row := range rows {
			if row[0] != api {
				continue
			}
			var fields []string
			if err := json.Unmarshal([]byte(row[2]), &fields); err != nil {
				t.Fatalf("API %s %s: %v", api, row[1], err)
			}
			native[row[1]] = fields
		}
		classes := map[string]string{
			"OracleDescribeFields": readTestFile(t, "testdata/conformance/saved_field_names/OracleDescribeFields.cls"),
			"FieldListControl": `@IsTest private class FieldListControl {
				@IsTest static void absent() { OracleDescribeFields.probe('AbsentFieldListControl__c'); }
			}`,
		}
		want := map[string][]string{"FieldListControl.absent": {`FIELD-NAMES|"absent"`}}
		for i, object := range objects {
			if api != "68.0" && object != "Account" && object != "AccountPartner" && object != "ApexTestResult" {
				continue
			}
			class := fmt.Sprintf("OracleDescribeFields%02d", i/24)
			if classes[class] == "" {
				classes[class] = "@IsTest(SeeAllData=false) private class " + class + " {\n"
			}
			classes[class] += fmt.Sprintf("@IsTest static void fields%s() { OracleDescribeFields.probe('%s'); }\n", object, object)
			entry := class + ".fields" + object
			fields, found := native[object]
			if !found {
				t.Fatalf("missing native inventory for API %s %s", api, object)
			}
			if fields == nil {
				want[entry] = []string{`FIELD-NAMES|"absent"`}
				continue
			}
			slices.Sort(fields)
			want[entry] = []string{fmt.Sprintf("FIELD-NAMES|%d", len(fields))}
			for chunk := range slices.Chunk(fields, 20) {
				encoded, err := json.Marshal(chunk)
				if err != nil {
					t.Fatal(err)
				}
				want[entry] = append(want[entry], "FIELD-NAMES|"+string(encoded))
			}
		}
		for class := range classes {
			if strings.HasPrefix(class, "OracleDescribeFields") && class != "OracleDescribeFields" {
				classes[class] += "}"
			}
		}
		t.Run(api, func(t *testing.T) {
			root := savedDebugRecordProject(t, api, classes)
			writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: []\n")
			assertSavedDebugRecords(t, root, want)
		})
	}
}
