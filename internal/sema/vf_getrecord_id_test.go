package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardControllerGetRecordAllowsIdButRejectsUnknownFields(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"WidgetExt.cls": `
public class WidgetExt {
  public Id recordId;
  public WidgetExt(ApexPages.StandardController ctl) {
    recordId = (ctl.getRecord()).Id;
  }
  public static Object bad(ApexPages.StandardController ctl) { return (ctl.getRecord()).NoSuchThing__c; }
}
`,
	})
	var vf []string
	for _, diag := range result.Diagnostics {
		if diag.Code == "GLADESEMA_VF001" {
			vf = append(vf, diag.Message)
		}
	}
	joined := strings.Join(vf, "\n")
	if strings.Contains(joined, "Variable does not exist: Id") {
		t.Fatalf("getRecord().Id was rejected: %s", joined)
	}
	if !strings.Contains(joined, "NoSuchThing__c") {
		t.Fatalf("unknown getRecord() field was accepted: %#v", result.Diagnostics)
	}
}

func TestStandardControllerRecordFieldNativeMetadata(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/standard_controller_record_field"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		if row[2] != "metadata-deploy" {
			continue
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			var name string
			switch row[1] {
			case "id":
				name = "CaptureControllerGood67.cls"
			case "unknown":
				name = "CaptureControllerBad67.cls"
			default:
				t.Fatalf("unrecognized native case: %v", row)
			}
			body, err := os.ReadFile(filepath.Join(fixture, "project", "classes", name))
			if err != nil {
				t.Fatal(err)
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{name: string(body)}, row[0])
			if row[3] == "Pass" {
				if result.HasErrors() {
					t.Fatalf("native deployed; Glade diagnostics: %v", result.Diagnostics)
				}
				return
			}
			for _, diagnostic := range result.Diagnostics {
				if diagnostic.Code == "GLADESEMA_VF001" && diagnostic.Message == row[3] {
					return
				}
			}
			t.Fatalf("native %q; Glade diagnostics: %v", row[3], result.Diagnostics)
		})
	}
}
