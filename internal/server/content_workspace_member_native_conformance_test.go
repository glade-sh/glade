package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestContentWorkspaceMemberRESTNativeConformance(t *testing.T) {
	data, err := os.Open("testdata/conformance/content_workspace_members/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	reader := csv.NewReader(data)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "api,case,group_type,status,errors" {
		t.Fatal("missing or invalid workspace member observations")
	}
	for _, row := range rows[1:] {
		api, name, groupType := row[0], row[1], row[2]
		t.Run(api+"/"+name, func(t *testing.T) {
			wantStatus, err := strconv.Atoi(row[3])
			if err != nil {
				t.Fatal(err)
			}
			var wantErrors []salesforceError
			if err := json.Unmarshal([]byte(row[4]), &wantErrors); err != nil {
				t.Fatal(err)
			}

			org := testOrg()
			for _, object := range []string{"ContentWorkspace", "ContentWorkspacePermission", "ContentWorkspaceMember", "Group"} {
				storage.EnsureStandardObject(&org, object)
			}
			for _, parent := range []storage.Record{
				{Object: "ContentWorkspace", ID: "058000000000001"},
				{Object: "ContentWorkspacePermission", ID: "05P000000000001"},
				{Object: "Group", ID: "00G000000000001", Fields: map[string]storage.Value{"Type": storage.StringValue(groupType)}},
			} {
				state := org.Objects[parent.Object]
				state.PutRecord(parent.ID, parent)
				org.Objects[parent.Object] = state
			}
			permission := ""
			switch name {
			case "null":
				permission = `,"ContentWorkspacePermissionId":null`
			case "control":
				permission = `,"ContentWorkspacePermissionId":"05P000000000001"`
			}
			body := fmt.Sprintf(`{"ContentWorkspaceId":"058000000000001","MemberId":"00G000000000001"%s}`, permission)
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/services/data/v"+api+"/sobjects/ContentWorkspaceMember", strings.NewReader(body))
			New(&org).ServeHTTP(response, request)
			if response.Code != wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, wantStatus, response.Body.String())
			}

			var got []salesforceError
			if wantStatus == http.StatusCreated {
				var created struct {
					ID      storage.ID
					Success bool
					Errors  []salesforceError
				}
				if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
					t.Fatal(err)
				}
				if !created.Success || created.ID == "" {
					t.Fatalf("missing populated control result: %s", response.Body.String())
				}
				got = created.Errors
			} else if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(got, wantErrors, func(got, want salesforceError) bool {
				return got.ErrorCode == want.ErrorCode && got.Message == want.Message &&
					(got.Fields == nil) == (want.Fields == nil) && slices.Equal(got.Fields, want.Fields)
			}) {
				t.Fatalf("errors = %s, want %s", response.Body.String(), row[4])
			}
		})
	}
}
