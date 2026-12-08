package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// standard_describe_profiles captures Group, User, and Scorecard at API 62.0
// and 67.0. The owned describe catalog is the API 66.0 response.
func TestRESTGroupScorecardOwnerNativeConformance(t *testing.T) {
	for _, version := range []string{"v62.0", "v66.0", "v67.0"} {
		t.Run(version, func(t *testing.T) {
			org := storage.NewOrgState()
			org.EnableStandardSpreadSource()
			if _, ok := org.Objects["Scorecard"]; !ok {
				t.Fatal("Scorecard was not preloaded")
			}
			handler := New(&org)
			defer handler.Close()

			describe := func(object string, payload any) {
				t.Helper()
				rec := httptest.NewRecorder()
				path := "/services/data/" + version + "/sobjects/" + object + "/describe"
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("%s describe status = %d, want 200", object, rec.Code)
				}
				if err := json.Unmarshal(rec.Body.Bytes(), payload); err != nil {
					t.Fatal(err)
				}
			}

			type relationshipDescribe struct {
				ChildRelationships []struct {
					Child      string          `json:"childSObject"`
					Field      string          `json:"field"`
					Name       json.RawMessage `json:"relationshipName"`
					Cascade    bool            `json:"cascadeDelete"`
					Restricted bool            `json:"restrictedDelete"`
					Hidden     bool            `json:"deprecatedAndHidden"`
				} `json:"childRelationships"`
			}
			var group relationshipDescribe
			describe("Group", &group)
			for _, relationship := range group.ChildRelationships {
				if relationship.Child == "Scorecard" && relationship.Field == "OwnerId" {
					t.Error("Group describe includes the Scorecard.OwnerId reverse relationship omitted natively")
				}
			}

			var user relationshipDescribe
			describe("User", &user)
			var userFields []string
			for _, relationship := range user.ChildRelationships {
				if relationship.Child == "Scorecard" {
					userFields = append(userFields, relationship.Field)
					if string(relationship.Name) != "null" {
						t.Errorf("User describe Scorecard.%s relationshipName = %s, want null", relationship.Field, relationship.Name)
					}
				}
			}
			slices.Sort(userFields)
			if !slices.Equal(userFields, []string{"CreatedById", "LastModifiedById", "OwnerId"}) {
				t.Errorf("User describe Scorecard child fields = %v", userFields)
			}

			var scorecard struct {
				relationshipDescribe
				Fields []struct {
					Name        string   `json:"name"`
					ReferenceTo []string `json:"referenceTo"`
				} `json:"fields"`
			}
			describe("Scorecard", &scorecard)
			wantChildren := map[[2]string]struct {
				name    string
				cascade bool
			}{
				{"AIInsightValue", "SobjectLookupValueId"}:     {`null`, true},
				{"AIRecordInsight", "TargetId"}:                {`null`, false},
				{"FlowExecutionErrorEvent", "ContextRecordId"}: {`null`, false},
				{"FlowRecordRelation", "RelatedRecordId"}:      {`null`, false},
				{"ScorecardAssociation", "ScorecardId"}:        {`"ScorecardAssociations"`, true},
				{"ScorecardMetric", "ScorecardId"}:             {`"ScorecardMetrics"`, true},
				{"ScorecardShare", "ParentId"}:                 {`"Shares"`, true},
			}
			unloadedChildren := make([][2]string, 0, len(wantChildren))
			for key := range wantChildren {
				unloadedChildren = append(unloadedChildren, key)
			}
			wantChildren[[2]string{"RecordAction", "RecordId"}] = struct {
				name    string
				cascade bool
			}{`"RecordActions"`, true}
			wantChildren[[2]string{"RecordActionHistory", "ParentRecordId"}] = struct {
				name    string
				cascade bool
			}{`"RecordActionHistories"`, false}
			routing := [2]string{"PendingServiceRoutingInteractionInfo", "TargetObjectId"}
			if version == "v66.0" {
				wantChildren[routing] = struct {
					name    string
					cascade bool
				}{`null`, true}
			}
			counts := make(map[[2]string]int)
			total := 0
			for _, relationship := range scorecard.ChildRelationships {
				total++
				key := [2]string{relationship.Child, relationship.Field}
				want, wanted := wantChildren[key]
				if !wanted {
					if key == routing {
						t.Errorf("Scorecard describe includes %s.%s omitted natively", key[0], key[1])
					}
					continue
				}
				counts[key]++
				if string(relationship.Name) != want.name || relationship.Cascade != want.cascade || relationship.Restricted || relationship.Hidden {
					t.Errorf("Scorecard describe %s.%s = %+v, want name %s, cascadeDelete %t, restrictedDelete false, deprecatedAndHidden false", key[0], key[1], relationship, want.name, want.cascade)
				}
			}
			for _, key := range unloadedChildren {
				if _, loaded := org.Objects[key[0]]; loaded {
					t.Errorf("Scorecard describe loaded the %s object", key[0])
				}
			}
			for key := range wantChildren {
				if count := counts[key]; count != 1 {
					t.Errorf("Scorecard describe %s.%s appears %d times, want once", key[0], key[1], count)
				}
			}
			if total != len(wantChildren) {
				t.Errorf("Scorecard describe has %d child relationships, want %d", total, len(wantChildren))
			}
			for _, field := range scorecard.Fields {
				if field.Name != "OwnerId" {
					continue
				}
				if !slices.Equal(field.ReferenceTo, []string{"Group", "User"}) {
					t.Errorf("Scorecard.OwnerId references %v, want Group and User", field.ReferenceTo)
				}
				return
			}
			t.Fatal("Scorecard describe omitted OwnerId")
		})
	}
}

// The profile sweep uses the scratch definitions from standard_describe_profiles.
func TestRESTScorecardProfileNativeConformance(t *testing.T) {
	type edge struct {
		Child      string          `json:"childSObject"`
		Field      string          `json:"field"`
		Name       json.RawMessage `json:"relationshipName"`
		Cascade    bool            `json:"cascadeDelete"`
		Restricted bool            `json:"restrictedDelete"`
		Hidden     bool            `json:"deprecatedAndHidden"`
	}
	data, err := os.ReadFile("testdata/conformance/scorecard_child_relationships/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 25 {
		t.Fatalf("capture has %d data rows, want 24", len(rows)-1)
	}
	for _, row := range rows[1:] {
		profile, api, features, relationships := parseScorecardProfileRow(t, row)
		var want []edge
		if err := json.Unmarshal([]byte(relationships), &want); err != nil {
			t.Fatal(err)
		}
		// The captured response does not depend on how the org was built or
		// which child definitions are already loaded.
		setups := map[string]func() storage.OrgState{
			"spread": func() storage.OrgState {
				org := storage.NewOrgState()
				org.EnableStandardSpreadSource()
				storage.ApplyProjectOrgShape(&org, strings.Split(features, ","))
				return org
			},
			"spread-loaded-children": func() storage.OrgState {
				org := storage.NewOrgState()
				org.EnableStandardSpreadSource()
				storage.ApplyProjectOrgShape(&org, strings.Split(features, ","))
				installStandardObjects(t, &org, "AIInsightValue", "AIRecordInsight", "ScorecardMetric")
				return org
			},
			"project": func() storage.OrgState {
				org := storage.NewOrgState()
				storage.ApplyProjectOrgShape(&org, strings.Split(features, ","))
				installStandardObjects(t, &org, "Scorecard")
				return org
			},
		}
		for setupName, setup := range setups {
			t.Run(profile+"/v"+api+"/"+setupName, func(t *testing.T) {
				org := setup()
				handler := New(&org)
				defer handler.Close()

				rec := httptest.NewRecorder()
				path := "/services/data/v" + api + "/sobjects/Scorecard/describe"
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("Scorecard describe status = %d, want 200", rec.Code)
				}
				var got struct {
					ChildRelationships []edge `json:"childRelationships"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got.ChildRelationships, want) {
					t.Errorf("Scorecard child relationships = %+v, want %+v", got.ChildRelationships, want)
				}
			})
		}
	}
}

func installStandardObjects(t *testing.T, org *storage.OrgState, names ...string) {
	t.Helper()
	for _, name := range names {
		definition, ok := storage.StandardObjectDefinition(name)
		if !ok {
			t.Fatalf("no standard definition for %s", name)
		}
		org.Objects[name] = storage.ObjectState{Definition: definition}
	}
}

func parseScorecardProfileRow(t *testing.T, row string) (profile, api, features, relationships string) {
	t.Helper()
	fields := strings.SplitN(row, "\t", 4)
	if len(fields) != 4 {
		t.Fatalf("malformed capture row %q", row)
	}
	return fields[0], fields[1], fields[2], fields[3]
}
