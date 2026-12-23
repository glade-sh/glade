package vm

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestObjectWriteEligibilityNativeConformance(t *testing.T) {
	rows := objectWriteCaptureRows(t, "org.tsv")
	for _, row := range rows {
		if row[3] != "exception" {
			continue
		}
		var observation []struct{ Message string }
		if err := json.Unmarshal([]byte(row[5]), &observation); err != nil {
			t.Fatal(err)
		}
		if len(observation) != 1 {
			t.Fatalf("%s: expected exactly one observation", row[0])
		}
		_, payload, ok := strings.Cut(observation[0].Message, "CAPTURE|")
		objectName, payload, hasFields := strings.Cut(payload, "|")
		var fields map[string]struct{ Skip string }
		if !ok || !hasFields {
			t.Fatalf("%s: malformed capture", row[0])
		}
		if err := json.Unmarshal([]byte(payload), &fields); err != nil {
			t.Fatal(err)
		}
		for _, field := range fields {
			want, ok := strings.CutPrefix(field.Skip, "EXC ")
			if !ok {
				t.Fatalf("%s: expected insert rejection, got %q", row[0], field.Skip)
			}
			assertObjectInsertRejection(t, objectName, row[1], want)
		}
	}
	for _, row := range objectWriteCaptureRows(t, "insert-org.tsv") {
		assertObjectInsertRejection(t, row[0], row[1], row[2])
	}
}

func assertObjectInsertRejection(t *testing.T, objectName, api, want string) {
	t.Helper()
	t.Run(objectName+"/"+api, func(t *testing.T) {
		source := fmt.Sprintf(`
			SObject record = Schema.getGlobalDescribe().get('%s').newSObject();
			try { insert as system new List<SObject>{record}; System.debug('inserted'); }
			catch (Exception e) { System.debug(e.getTypeName() + ': ' + e.getMessage()); }
		`, objectName)
		if got := objectWriteEligibilityProbe(t, api, source, objectName); got != want {
			t.Fatalf("insert = %q, want %q", got, want)
		}
	})
}

func TestObjectWritePartialInsertNativeConformance(t *testing.T) {
	for _, capture := range []struct{ file, parent string }{
		{"privacy-org.tsv", "PrivacyPolicyDefinition"},
		{"prompt-org.tsv", "Prompt"},
	} {
		for _, row := range objectWriteCaptureRows(t, capture.file) {
			var want struct {
				Parents                         []string
				ExceptionType, ExceptionMessage string
			}
			if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
				t.Fatal(err)
			}
			t.Run(capture.parent+"/"+row[0]+"/list", func(t *testing.T) {
				source := fmt.Sprintf(`
					Schema.SObjectType parent = Schema.getGlobalDescribe().get('%s');
					List<SObject> records = new List<SObject>{parent.newSObject(), parent.newSObject()};
					List<String> outcomes = new List<String>();
					for (Database.SaveResult result : Database.insert(records, false, AccessLevel.SYSTEM_MODE)) {
						outcomes.add(result.isSuccess() ? 'inserted' :
							result.getErrors()[0].getStatusCode() + ':' + result.getErrors()[0].getMessage());
					}
					System.debug(String.join(outcomes, '|'));
				`, capture.parent)
				if got := objectWriteEligibilityProbe(t, row[0], source, capture.parent); got != strings.Join(want.Parents, "|") {
					t.Fatalf("partial insert = %q, want %v", got, want.Parents)
				}
			})
			if want.ExceptionType != "" {
				t.Run(capture.parent+"/"+row[0]+"/single", func(t *testing.T) {
					source := `
						SObject record = Schema.getGlobalDescribe().get('PromptVersion').newSObject();
						try {
							Database.SaveResult result = Database.insert(record, false, AccessLevel.SYSTEM_MODE);
							System.debug(String.valueOf(result.isSuccess()));
						} catch (Exception e) { System.debug(e.getTypeName() + ': ' + e.getMessage()); }
					`
					if got, expected := objectWriteEligibilityProbe(t, row[0], source, "PromptVersion"), want.ExceptionType+": "+want.ExceptionMessage; got != expected {
						t.Fatalf("partial insert = %q, want %q", got, expected)
					}
				})
			}
		}
	}
}

func TestObjectWriteMixedPartialInsertNativeConformance(t *testing.T) {
	for _, row := range objectWriteCaptureRows(t, "org.tsv") {
		if row[3] != "partial-insert" {
			continue
		}
		t.Run(row[0]+"/"+row[2], func(t *testing.T) {
			var native struct {
				Object                         string
				CampaignFirst                  bool
				Results                        []string
				Stored, DMLStatements, DMLRows int
			}
			if err := json.Unmarshal([]byte(row[5]), &native); err != nil {
				t.Fatal(err)
			}
			inputs, campaignIndex := "denied, campaign", 1
			if native.CampaignFirst {
				inputs, campaignIndex = "campaign, denied", 0
			}
			source := fmt.Sprintf(`
				SObject denied = Schema.getGlobalDescribe().get('%s').newSObject();
				Campaign campaign = new Campaign(Name = 'Mixed partial insert');
				List<SObject> records = new List<SObject>{%s};
				Integer statementsBefore = Limits.getDmlStatements();
				Integer rowsBefore = Limits.getDmlRows();
				List<Database.SaveResult> results = Database.insert(records, false);
				Integer statements = Limits.getDmlStatements() - statementsBefore;
				Integer rows = Limits.getDmlRows() - rowsBefore;
				List<String> outcomes = new List<String>();
				for (Database.SaveResult result : results) {
					outcomes.add(result.isSuccess() ? 'saved' :
						result.getErrors()[0].getStatusCode() + ':' + result.getErrors()[0].getMessage());
				}
				Boolean hasCampaignId = campaign.Id != null &&
					campaign.Id == results[%d].getId() && campaign.Id == records[%d].Id;
				System.debug(String.join(outcomes, '~') + '|' +
					[SELECT count() FROM Campaign WHERE Name = 'Mixed partial insert'] + '|' +
					statements + '|' + rows + '|' + hasCampaignId + '|' + records.size());
			`, native.Object, inputs, campaignIndex, campaignIndex)
			want := fmt.Sprintf("%s|%d|%d|%d|true|%d", strings.Join(native.Results, "~"),
				native.Stored, native.DMLStatements, native.DMLRows, len(native.Results))
			if got := objectWriteEligibilityProbeOnRoute(t, row[1], row[2], source, "Campaign", native.Object); got != want {
				t.Fatalf("mixed partial insert = %q, want %q", got, want)
			}
		})
	}
}

func objectWriteCaptureRows(t *testing.T, file string) [][]string {
	t.Helper()
	f, err := os.Open("testdata/conformance/g1_object_write_eligibility/" + file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = file == "org.tsv" // Advisor briefs carry raw JSON in TSV.
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 {
		t.Fatalf("%s: no capture rows", file)
	}
	return rows[1:]
}

func TestObjectWriteDescribeNativeConformance(t *testing.T) {
	// Report and ContentDocument come from the native P0 standard describe
	// captures, which are REST. For BusinessHours Apex answers differently:
	// NATIVE limited_profile_baseline_access/org.tsv R2AccAdm admin, istest
	// 50.0, 62.0, 67.0, 68.0.
	rows := slices.DeleteFunc(objectWriteCaptureRows(t, "describe-org.tsv"), func(row []string) bool { return row[0] == "BusinessHours" })
	for _, row := range append(rows, objectWriteCaptureRows(t, "describe-apex-org.tsv")...) {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			source := fmt.Sprintf(`
				Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get('%s').getDescribe();
				System.debug(d.isCreateable() + ',' + d.isUpdateable() + ',' + d.isDeletable());
			`, row[0])
			if got, want := objectWriteEligibilityProbe(t, row[1], source, row[0]), strings.Join(row[2:], ","); got != want {
				t.Fatalf("describe CRUD = %q, want %q", got, want)
			}
		})
	}
}

func objectWriteEligibilityProbe(t *testing.T, api, source, object string) string {
	t.Helper()
	return objectWriteEligibilityProbeOnRoute(t, api, "istest", source, object)
}

func objectWriteEligibilityProbeOnRoute(t *testing.T, api, route, source string, objects ...string) string {
	t.Helper()
	org := storage.NewOrgState()
	for _, object := range objects {
		storage.EnsureStandardObject(&org, object)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	switch route {
	case "anonymous":
		result, err = machine.Execute(program)
	case "istest":
		machine.EnableTestContext()
		result, err = machine.ExecuteTestInClass(program, "ObjectWriteEligibilityProbe")
	default:
		t.Fatalf("unknown route %q", route)
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Debug) != 1 {
		t.Fatalf("debug = %v, want one observation", result.Debug)
	}
	return result.Debug[0]
}
