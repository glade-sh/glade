package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

const bulkWriteEvidence = "testdata/conformance/bulk_write_results/"

func readBulkWriteEvidence(t *testing.T, file string, columns int) [][]string {
	t.Helper()
	data, err := os.ReadFile(bulkWriteEvidence + file)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != columns {
			t.Fatalf("%s: want %d columns, got %d", file, columns, len(row))
		}
		rows = append(rows, row)
	}
	return rows
}

func TestBulkWriteResultsNativeConformance(t *testing.T) {
	runs := map[string][][]string{}
	for _, row := range readBulkWriteEvidence(t, "org.tsv", 13) {
		if strings.HasPrefix(row[0], "cleanup-") {
			continue
		}
		switch row[0] {
		case "normalized-key-upsert", "workflow-key-upsert", "insert-invalid":
			continue
		}
		k := strings.Join(row[:4], "/")
		runs[k] = append(runs[k], row)
	}
	cases := readBulkWriteEvidence(t, "cases.tsv", 6)
	// Each of the 32 probe/object pairs has two independent jobs at every
	// version in the matrix. Retain the three older single-column controls.
	const pairs = 32
	if len(cases) != pairs*19+3 || len(runs) != 2*len(cases) {
		t.Fatalf("incomplete capture: %d cases, %d runs", len(cases), len(runs))
	}
	versions := make(map[[2]string]map[string]bool)
	for _, row := range cases {
		pair := [2]string{row[0], row[2]}
		if versions[pair] == nil {
			versions[pair] = map[string]bool{}
		}
		if versions[pair][row[1]] {
			t.Fatalf("duplicate case %v at %s", pair, row[1])
		}
		versions[pair][row[1]] = true
	}
	if len(versions) != pairs {
		t.Fatalf("captured %d probe/object pairs, want %d", len(versions), pairs)
	}
	for pair, apis := range versions {
		floor := 50
		if pair == [2]string{"query-single", "Shift"} {
			floor = 47
		}
		for major := floor; major <= 68; major++ {
			if !apis[strconv.Itoa(major)+".0"] {
				t.Errorf("missing %s on %s at %d.0", pair[0], pair[1], major)
			}
		}
	}
	for _, scenario := range cases {
		for _, rep := range []string{"1", "2"} {
			k := strings.Join(scenario[:3], "/") + "/" + rep
			t.Run(k, func(t *testing.T) {
				rows := runs[k]
				if len(rows) == 0 {
					t.Fatal("missing run")
				}
				replayBulkWriteResults(t, scenario[2], rows)
			})
		}
	}
}

func TestBulkIngestCleanupNativeConformance(t *testing.T) {
	runs := map[string][][]string{}
	for _, row := range readBulkWriteEvidence(t, "org.tsv", 13) {
		if strings.HasPrefix(row[0], "cleanup-") {
			k := strings.Join(row[:3], "/")
			runs[k] = append(runs[k], row)
		}
	}
	for major := 50; major <= 68; major++ {
		for _, object := range []string{"Shift", "WorkOrderLineItem"} {
			for _, operation := range []string{"update", "upsert", "delete"} {
				k := fmt.Sprintf("cleanup-%s/%d.0/%s", operation, major, object)
				t.Run(k, func(t *testing.T) {
					rows := runs[k]
					if len(rows) != 4 {
						t.Fatalf("got %d native steps, want 4", len(rows))
					}
					replayBulkWriteResults(t, object, rows)
				})
			}
		}
	}
}

func TestBulkWorkOrderLineItemNormalizedKeyNativeConformance(t *testing.T) {
	runs := map[string][][]string{}
	for _, row := range readBulkWriteEvidence(t, "org.tsv", 13) {
		if row[0] == "normalized-key-upsert" {
			k := row[1] + "/" + row[3]
			runs[k] = append(runs[k], row)
		}
	}
	for _, version := range []string{"62.0", "67.0"} {
		for _, rep := range []string{"1", "2"} {
			k := version + "/" + rep
			t.Run(k, func(t *testing.T) {
				rows := runs[k]
				if len(rows) != 8 {
					t.Fatalf("got %d native steps, want 8", len(rows))
				}
				replayBulkWriteResults(t, "WorkOrderLineItem", rows)
			})
		}
	}
}

func TestBulkWorkOrderLineItemWorkflowKeyNativeConformance(t *testing.T) {
	runs := map[string][][]string{}
	for _, row := range readBulkWriteEvidence(t, "org.tsv", 13) {
		if row[0] == "workflow-key-upsert" {
			key := row[1] + "/" + row[3]
			runs[key] = append(runs[key], row)
		}
	}
	for major := 50; major <= 68; major++ {
		for _, rep := range []string{"1", "2"} {
			key := fmt.Sprintf("%d.0/%s", major, rep)
			t.Run(key, func(t *testing.T) {
				rows := runs[key]
				if len(rows) == 0 {
					t.Fatal("missing native run")
				}
				replayBulkWriteResults(t, "WorkOrderLineItem", rows)
			})
		}
	}
}

func replayBulkWriteResults(t *testing.T, object string, rows [][]string) {
	t.Helper()
	org := testOrg()
	storage.EnsureStandardObject(&org, "WorkOrder")
	storage.EnsureStandardObject(&org, object)
	parent := storage.ID(storage.ID18("0WO000000000901"))
	orders := org.Objects["WorkOrder"]
	orders.PutRecord(parent, storage.Record{ID: parent, Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue("Result capture")}})
	org.Objects["WorkOrder"] = orders
	entity := org.Objects[object]
	entity.Definition.Fields = maps.Clone(entity.Definition.Fields)
	entity.Definition.Fields["CaptureKey__c"] = storage.Field{APIName: "CaptureKey__c", Type: storage.FieldString, ExternalID: true, Unique: true}
	if rows[0][0] == "workflow-key-upsert" {
		entity.Definition.WorkflowRules = []storage.WorkflowRule{{
			Name: "RenameFirst", Active: true, Formula: `Subject = "Glade First"`,
			FieldUpdates: []storage.WorkflowFieldUpdate{{Field: "CaptureKey__c", Formula: `CaptureKey__c & "-new"`}},
		}}
	}
	bindings := map[string]string{"<parent>": string(parent)}
	for i, label := range []string{"first", "second", "absent"} {
		id := storage.ID(storage.ID18(fmt.Sprintf("%s%012d", entity.Definition.KeyPrefix, 901+i)))
		bindings["<"+label+">"] = string(id)
		fields := map[string]storage.Value{"CaptureKey__c": storage.StringValue(label)}
		if object == "Shift" {
			fields["StartTime"] = storage.DateTimeValue("2027-01-04T13:00:00.000Z")
			fields["EndTime"] = storage.DateTimeValue("2027-01-04T14:00:00.000Z")
		} else {
			fields["WorkOrderId"] = storage.IDValue(parent)
			if rows[0][0] == "normalized-key-upsert" && label == "first" {
				fields["Subject"] = storage.StringValue("Before")
			} else if rows[0][0] == "workflow-key-upsert" && label == "first" {
				fields["Subject"] = storage.StringValue("Glade Seed")
			}
		}
		rec := storage.Record{ID: id, Object: object, Fields: fields}
		rec.System.IsDeleted = label == "absent"
		entity.PutRecord(id, rec)
	}
	org.Objects[object] = entity
	s := New(&org)
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	expand := func(v string) string {
		for k, b := range bindings {
			v = strings.ReplaceAll(v, k, b)
		}
		return v
	}
	seen := map[string]bool{}
	for _, r := range rows {
		step, method, path := r[4], r[5], expand(r[6])
		want := expand(r[12])
		// Salesforce can finish between polls. Compare the terminal snapshot.
		if step == "poll" && (strings.Contains(want, `"state":"UploadComplete"`) || strings.Contains(want, `"state":"InProgress"`)) {
			continue
		}
		seen[step] = true
		data := expand(r[7])
		content := "application/json"
		if step == "upload" {
			content = "text/csv"
			if err := json.Unmarshal([]byte(data), &data); err != nil {
				t.Fatal(err)
			}
		}
		if method == http.MethodGet || method == http.MethodDelete {
			data = ""
			content = ""
		}
		rec := fieldServiceRouteRequest(s, method, "/services/data/v"+r[1]+"/"+path, content, data)
		if strconv.Itoa(rec.Code) != r[8] {
			t.Fatalf("%s: HTTP %d, want %s: %s", step, rec.Code, r[8], rec.Body)
		}
		if step == "delete-aborted" && len(s.bulkIngestJobs) != 0 {
			t.Error("deleted job still occupies a slot")
		}
		if step == "create" {
			var job struct{ ID string }
			if json.Unmarshal(rec.Body.Bytes(), &job) != nil || job.ID == "" {
				t.Fatal("invalid job response", rec.Body)
			}
			bindings["<job>"] = job.ID
		}
		loc := rec.Header().Get("Sforce-Locator")
		if r[10] == "<locator>" {
			if loc == "" || loc == "null" {
				t.Fatalf("missing next page locator: %q", loc)
			}
			bindings["<locator>"] = url.QueryEscape(loc)
		} else if loc != r[10] {
			t.Errorf("%s locator %q, want %q", step, loc, r[10])
		}
		if got := rec.Header().Get("Sforce-NumberOfRecords"); got != r[11] {
			t.Errorf("%s record count %q, want %q", step, got, r[11])
		}
		if strings.HasPrefix(step, "stored") {
			// Read back the stored field independently of the Bulk result rendering.
			var got, wantFields map[string]any
			if json.Unmarshal(rec.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(want), &wantFields) != nil {
				t.Fatal("invalid stored record")
			}
			field := "CaptureKey__c"
			if step == "stored-subject" {
				field = "Subject"
			}
			if value, exists := got[field]; !exists || value != wantFields[field] {
				t.Errorf("%s %s: %#v, want %#v", step, field, value, wantFields[field])
			}
			continue
		}
		if ct := rec.Header().Get("Content-Type"); ct != r[9] {
			t.Errorf("%s Content-Type %q, want %q", step, ct, r[9])
		}
		if strings.HasPrefix(r[9], "application/json") {
			assertBulkWriteJSON(t, step, expand(r[12]), rec.Body.Bytes())
			continue
		}
		var body string
		if err := json.Unmarshal([]byte(r[12]), &body); err != nil {
			t.Fatal(err)
		}
		if step == "successfulResults" && strings.Contains(body, "<created") {
			lines, err := csv.NewReader(strings.NewReader(rec.Body.String())).ReadAll()
			if err != nil || len(lines) < 2 {
				t.Fatalf("missing successful rows: %q (%v)", rec.Body.String(), err)
			}
			for i, row := range lines[1:] {
				if len(row) > 1 && row[1] == "true" {
					if storage.ValidateID(storage.ID(row[0])) != nil {
						t.Fatalf("invalid created ID %q", row[0])
					}
					bindings[fmt.Sprintf("<created%d>", i+1)] = row[0]
				}
			}
		}
		if got := rec.Body.String(); got != expand(body) {
			t.Errorf("%s body %q, want %q", step, got, expand(body))
		}
	}
	required := []string{"create", "poll"}
	switch rows[0][0] {
	case "cleanup-update", "cleanup-upsert", "cleanup-delete":
		required = []string{"create", "delete-open", "abort", "delete-aborted"}
	case "query", "query-locator":
		required = append(required, "page1", "page2", "bad-locator")
	case "query-control", "query-single":
		required = append(required, "results")
	default:
		required = append(required, "upload", "close", "successfulResults", "failedResults", "unprocessedrecords")
	}
	switch rows[0][0] {
	case "normalized-key-upsert":
		required = append(required, "stored-subject")
	case "workflow-key-upsert":
		required = append(required, "stored-subject", "stored-key")
	}
	for _, step := range required {
		if !seen[step] {
			t.Errorf("missing native step %s", step)
		}
	}
}

var bulkSupportID = regexp.MustCompile(`[0-9]+-[0-9]+ \(-?[0-9]+\)$`)

func assertBulkWriteJSON(t *testing.T, step, want string, raw []byte) {
	t.Helper()
	var got, expected any
	if json.Unmarshal(raw, &got) != nil || json.Unmarshal([]byte(want), &expected) != nil {
		t.Fatalf("%s invalid JSON: %s", step, raw)
	}
	if job, ok := got.(map[string]any); ok {
		for key, v := range job {
			switch key {
			case "createdById":
				if id, ok := v.(string); ok && strings.HasPrefix(id, "005") && storage.ValidateID(storage.ID(id)) == nil {
					job[key] = "<user>"
				}
			case "createdDate", "systemModstamp":
				if stamp, ok := v.(string); ok {
					if _, err := time.Parse("2006-01-02T15:04:05.000-0700", stamp); err == nil {
						job[key] = "<timestamp>"
					}
				}
			case "totalProcessingTime", "apiActiveProcessingTime", "apexProcessingTime":
				if ms, ok := v.(float64); ok && ms >= 0 && ms == float64(int(ms)) {
					job[key] = "<ms>"
				}
			}
		}
	} else if errors, ok := got.([]any); ok && len(errors) == 1 {
		if e, ok := errors[0].(map[string]any); ok {
			if msg, ok := e["message"].(string); ok {
				e["message"] = bulkSupportID.ReplaceAllString(msg, "<error-id>")
			}
		}
	}
	if !reflect.DeepEqual(got, expected) {
		t.Errorf("%s JSON %v, want %v", step, got, expected)
	}
}
