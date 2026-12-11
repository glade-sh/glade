package dml

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestG3RequiredFieldsNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/conformance/g3_required_fields/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 6)
		if len(row) != 6 {
			t.Fatalf("invalid native row %q", line)
		}
		t.Run(row[4]+"/"+row[1], func(t *testing.T) {
			var observations []struct{ Message string }
			if err := json.Unmarshal([]byte(row[5]), &observations); err != nil || len(observations) != 1 {
				t.Fatalf("invalid native observation: %v, %s", err, row[5])
			}
			native := observations[0].Message
			org := storage.NewOrgState()
			org.APIVersion = row[1]
			switch row[4] {
			case "WorkPlanProbe67.probe":
				storage.EnsureStandardObject(&org, "MessagingSession")
				engine := NewEngine(&org)
				result := engine.Insert([]storage.Record{{
					Object: "MessagingSession",
					Fields: map[string]storage.Value{"Status": storage.StringValue("Waiting")},
				}})[0]
				if !strings.Contains(native, `"sessionCount":0`) || result.Success || len(org.Objects["MessagingSession"].Records) != 0 {
					t.Errorf("native sessionCount=0, got %+v and %d saved sessions", result, len(org.Objects["MessagingSession"].Records))
				}
				if row[1] == "68.0" {
					assertG3Required(t, result, []string{"MessagingChannelId", "MessagingEndUserId"})
				}
			case "NullProbe62_06.m04":
				// The saved probe can populate ParentRecordId starting at API 54.
				// TestWorkPlanParentRecordNativeConformance checks its full result.
				if visible, _ := storage.StandardFeatureFieldVersion("WorkPlan", "ParentRecordId", row[1]); !visible &&
					!strings.Contains(native, "Required fields are missing: [ParentRecordId]") {
					t.Fatalf("missing native WorkPlan observation: %s", native)
				}
				storage.EnsureStandardObject(&org, "WorkPlan")
				engine := NewEngine(&org)
				result := engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
					"Name": storage.StringValue("Probe Work Plan"),
				}}})[0]
				assertG3Required(t, result, []string{"ParentRecordId"})
			default:
				t.Fatalf("unhandled native row %s", row[4])
			}
		})
	}
}

func assertG3Required(t *testing.T, result Result, fields []string) {
	t.Helper()
	want := "Required fields are missing: [" + strings.Join(fields, ", ") + "]"
	if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "REQUIRED_FIELD_MISSING" ||
		result.Errors[0].Message != want || !slices.Equal(result.Errors[0].Fields, fields) {
		t.Errorf("got %+v, want REQUIRED_FIELD_MISSING %s", result, want)
	}
}

// These focused controls exercise the examples identified in AUDIT.md.
func TestG3StubRequiredFields(t *testing.T) {
	for _, tc := range []struct {
		object string
		fields []string
	}{
		{"MessagingEndUser", []string{"MessagingChannelId"}},
		{"Shift", []string{"StartTime", "EndTime"}},
	} {
		t.Run(tc.object, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, tc.object)
			engine := NewEngine(&org)
			result := engine.Insert([]storage.Record{{Object: tc.object}})[0]
			// Native captures (shift-time-bounds) report each missing bound as a
			// separate error rather than one combined field list.
			for _, name := range tc.fields {
				found := false
				for _, e := range result.Errors {
					found = found || e.StatusCode == "REQUIRED_FIELD_MISSING" && slices.Contains(e.Fields, name)
				}
				if result.StatusCode != "REQUIRED_FIELD_MISSING" || !found {
					t.Errorf("got %+v, want REQUIRED_FIELD_MISSING for %s", result, name)
				}
			}
		})
	}
}

// return-order-line-item native capture: a missing parent is a cross-reference error.
func TestG3ReturnOrderLineItemMissingParentNative(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "ReturnOrderLineItem")
	engine := NewEngine(&org)
	result := engine.Insert([]storage.Record{{Object: "ReturnOrderLineItem"}})[0]
	if result.StatusCode != "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" {
		t.Errorf("got %+v", result)
	}
}

// A required-field failure on a stub row leaves the next insert and its side effects intact.
func TestG3ContentVersionCompatibility(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"WorkPlan", "ContentVersion", "ContentDocument", "ContentDocumentLink"} {
		storage.EnsureStandardObject(&org, object)
	}
	storage.EnsureDeterministicPlatformData(&org)
	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{
		{Object: "WorkPlan", Fields: map[string]storage.Value{
			"Name": storage.StringValue("Probe Work Plan"),
		}},
		{Object: "ContentVersion", Fields: map[string]storage.Value{
			"Title":        storage.StringValue("G3 differential"),
			"PathOnClient": storage.StringValue("g3.txt"),
			"VersionData":  storage.BlobValue("G3"),
		}},
	})
	assertG3Required(t, results[0], []string{"ParentRecordId"})
	documents := len(org.Objects["ContentDocument"].Records)
	if !results[1].Success || documents != 1 {
		t.Fatalf("got %+v and %d documents", results[1], documents)
	}
}
