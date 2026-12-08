package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestMetadataContainerWriteControlsNative(t *testing.T) {
	const file = "../apextest/testdata/conformance/g2p_metadata_container/org.tsv"
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.Comma = '\t'
	rows, err := rd.ReadAll()
	if err != nil || len(rows) != 7 {
		t.Fatalf("rows %d: %v", len(rows), err)
	}
	source, err := NewSourceMetadataFromProject(project.Project{})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	s := NewWithSource(&org, source)
	t.Cleanup(func() { s.Close() })
	var firstID string
	bodies := map[string]string{"missing": "{}", "empty": `{"Name":""}`, "unknown": `{"Bogus__c":42}`, "first": `{"Name":"GateContainerReplay"}`, "again": `{"Name":"GateContainerReplay"}`}
	for line, row := range rows[1:] {
		method, route, _ := strings.Cut(row[1], " ")
		t.Run(row[2], func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", row[2], file, line+2, row[1], row[0])
			req := httptest.NewRequest(method, "/services/data/v"+row[0]+"/"+route, strings.NewReader(bodies[row[2]]))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if strconv.Itoa(rec.Code) != row[3] {
				t.Fatalf("response %d, native %s", rec.Code, row[3])
			}
			var got, want any
			switch row[2] {
			case "createable fields":
				var b struct {
					KeyPrefix string
					Fields    []struct {
						Name       string
						Createable bool
					}
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
					t.Fatal(err)
				}
				fields := []any{}
				for _, field := range b.Fields {
					if field.Createable {
						fields = append(fields, field.Name)
					}
				}
				got = map[string]any{"keyPrefix": b.KeyPrefix, "fields": fields}
			case "first":
				var b map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
					t.Fatal(err)
				}
				firstID, _ = b["id"].(string)
				if firstID == "" {
					t.Fatal("create returned no id")
				}
				got = map[string]any{"success": b["success"], "errors": b["errors"]}
			default:
				text := rec.Body.String()
				if row[2] == "again" {
					if firstID == "" {
						t.Fatal("missing prior create")
					}
					text = strings.ReplaceAll(text, firstID, "<id>")
				}
				if err := json.Unmarshal([]byte(text), &got); err != nil {
					t.Fatal(err)
				}
			}
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("response %v, native %v", got, want)
			}
		})
	}
}
