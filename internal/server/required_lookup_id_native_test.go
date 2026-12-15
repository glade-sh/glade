package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRequiredLookupIDCreateNativeConformance(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/nulls_order_required_id_boundaries/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+4*19 || strings.Join(rows[0], ",") != "api,object,field,case,observation" {
		t.Fatal("invalid native create matrix")
	}
	for _, row := range rows[1:] {
		api, object, field, mode := row[0], row[1], row[2], row[3]
		t.Run(strings.Join(row[:4], "/"), func(t *testing.T) {
			var want struct {
				Accepted bool
				Messages []string
			}
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			org := testOrg()
			parents := map[string]string{}
			var controlObject, errorCode string
			switch object {
			case "ContentWorkspaceMember":
				parents["ContentWorkspaceId"] = "ContentWorkspace"
				parents["MemberId"] = "Group"
				controlObject, errorCode = "ContentWorkspacePermission", "REQUIRED_FIELD_MISSING"
			case "MobileSettingsAssignment":
				parents["FieldServiceMobileSettingsId"] = "FieldServiceMobileSettings"
				controlObject, errorCode = "Profile", "FIELD_INTEGRITY_EXCEPTION"
			default:
				t.Fatalf("unknown native object %q", object)
			}
			switch mode {
			case "control":
				parents[field] = controlObject
			case "null": // The native CLI omits this field.
			default:
				t.Fatalf("unknown native case %q", mode)
			}
			fields := map[string]storage.ID{}
			for field, parent := range parents {
				storage.EnsureStandardObject(&org, parent)
				ids := storage.NewRuntimeIDGeneratorForOrg(&org)
				id, err := ids.Next(parent)
				if err != nil {
					t.Fatal(err)
				}
				rec := storage.Record{Object: parent, ID: id}
				if parent == "Group" {
					rec.Fields = map[string]storage.Value{"Type": storage.StringValue("Regular")}
				}
				state := org.Objects[parent]
				state.PutRecord(id, rec)
				org.Objects[parent] = state
				fields[field] = id
			}
			if _, installed := org.Objects[object]; installed {
				t.Fatalf("lean org already contains %s", object)
			}
			body, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/services/data/v"+api+"/sobjects/"+object, strings.NewReader(string(body)))
			w := httptest.NewRecorder()
			New(&org).ServeHTTP(w, req)
			if want.Accepted {
				var created struct {
					Success bool
					ID      string
				}
				if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &created) != nil || !created.Success || created.ID == "" || len(want.Messages) != 0 {
					t.Fatalf("native accepted, got HTTP %d %s", w.Code, w.Body.String())
				}
				return
			}
			var problems []salesforceError
			if w.Code != http.StatusBadRequest || json.Unmarshal(w.Body.Bytes(), &problems) != nil || len(problems) != 1 {
				t.Fatalf("native rejected with %v, got HTTP %d %s", want.Messages, w.Code, w.Body.String())
			}
			// RUN-FACTS records the nested REST error for the 17 recaptured APIs.
			if api != "62.0" && api != "67.0" && (problems[0].ErrorCode != errorCode || !slices.Equal(problems[0].Fields, []string{field})) {
				t.Errorf("expected %s on [%s], got %s on %v", errorCode, field, problems[0].ErrorCode, problems[0].Fields)
			}
			// The CLI exposes the first REST error in both message and data.message.
			if got := problems[0].Message; !slices.Equal(want.Messages, []string{got, got}) {
				t.Fatalf("native messages %q, REST message %q", want.Messages, got)
			}
		})
	}
}
