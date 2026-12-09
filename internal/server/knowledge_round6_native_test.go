package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// A decoded source-backed org can lack both a feature profile and the
// Organization object. Resolving the profile must not install Organization:
// installation asks for the same profile again and overflowed the stack.
func TestKnowledgeDescribeProfilelessSourceSpreadDoesNotRecurse(t *testing.T) {
	org := storage.NewOrgState()
	org.EnableStandardSpreadSource()
	storage.EnsureLazyStandardObject(&org, "KnowledgeArticleVersion")
	if _, ok := org.Objects["KnowledgeArticleVersion"]; !ok {
		t.Fatal("KnowledgeArticleVersion must be materialized")
	}
	delete(org.Objects, "Organization")
	org.Features = nil
	if got := org.ResolvedFeaturesReadOnly(); len(got) != 0 {
		t.Fatalf("resolved profile = %q, want none", got)
	}
	code, _ := knowledgeEntries(t, &org, "KnowledgeArticleVersion", "ArticleType")
	if code != http.StatusOK {
		t.Fatalf("status=%d, want 200 for the materialized object", code)
	}
	if org.Features != nil {
		t.Error("describe initialized the feature profile")
	}
	if _, ok := org.Objects["Organization"]; ok {
		t.Error("describe installed Organization")
	}
}

// NATIVE standard_describe_profiles/P11/api{62,67}/{default,granted}/describes.json.gz:
// Enterprise describes KnowledgeArticleVersion with one ArticleType entry.
// The unspecified shape can describe the object. Developer control and
// currency shapes (P0, P1) return the captured 404.
func TestKnowledgeArticleVersionAbsenceNeedsCapturedDeveloperShape(t *testing.T) {
	for _, shape := range []struct {
		name        string
		features    []string
		status      int
		articleType bool
	}{
		{"P11-enterprise", []string{project.StandardFieldEditionEnterprise}, http.StatusOK, true},
		{"unspecified", []string{project.UnspecifiedStandardFieldShape}, http.StatusOK, false},
		{"P0-developer", []string{project.StandardFieldEditionDeveloper}, http.StatusNotFound, false},
		{"P1-developer-currency", []string{project.StandardFieldEditionDeveloper, "MultiCurrency"}, http.StatusNotFound, false},
	} {
		for _, api := range []string{"62.0", "67.0"} {
			t.Run(shape.name+"/"+api, func(t *testing.T) {
				org := storage.NewOrgState()
				storage.ApplyOrgShape(&org, shape.features)
				definition, ok := storage.StandardObjectDefinition("KnowledgeArticleVersion")
				if !ok {
					t.Fatal("no catalog definition")
				}
				storage.EnsureStandardObjectFieldsForFeatures(&definition, org.Features)
				org.Objects["KnowledgeArticleVersion"] = storage.ObjectState{Definition: definition}
				request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/KnowledgeArticleVersion/describe", nil)
				request.Header.Set("Content-Type", "application/json")
				response := httptest.NewRecorder()
				New(&org).ServeHTTP(response, request)
				if response.Code != shape.status {
					t.Fatalf("status=%d, native %d", response.Code, shape.status)
				}
				if !shape.articleType {
					return
				}
				var body struct {
					Fields []struct {
						Name   string                       `json:"name"`
						Values []map[string]json.RawMessage `json:"picklistValues"`
					} `json:"fields"`
				}
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				for _, field := range body.Fields {
					if field.Name != "ArticleType" {
						continue
					}
					if len(field.Values) != 1 {
						t.Fatalf("ArticleType has %d entries, native 1", len(field.Values))
					}
					entry := field.Values[0]
					for facet, want := range map[string]string{
						"value":        `"Knowledge__kav"`,
						"label":        "null",
						"active":       "true",
						"defaultValue": "false",
						"validFor":     "null",
					} {
						if got := string(entry[facet]); got != want {
							t.Errorf("ArticleType %s=%q, native %q", facet, got, want)
						}
					}
					return
				}
				t.Fatal("describe lacks ArticleType")
			})
		}
	}
}

// NATIVE standard_describe_profiles global.json: Developer P0 at API 62.0
// omits OutboundEngmtContentRsrc (first present at 63.0), and Enterprise P11
// at API 67.0 omits AssignedResource, PrivacyRTBFRequest and WorkType. A source-backed org must
// not install them up front and advertise them.
func TestSourceSpreadInventoryOmitsComparisonOnlyObjects(t *testing.T) {
	for _, tc := range []struct {
		name, api string
		features  []string
		absent    []string
	}{
		// Native GET /sobjects inventories in standard_describe_profiles/{P0,P11}/api{62,67}/default/global.json.
		{"P0", "62.0", []string{project.StandardFieldEditionDeveloper}, []string{
			"OutboundEngmtContentRsrc", "AssessmentTask", "AssessmentTaskDefinition", "OrderDeliveryMethod", "SignatureTask",
		}},
		{"P11", "67.0", []string{project.StandardFieldEditionEnterprise}, []string{
			"AssignedResource", "PrivacyRTBFRequest", "WorkType", "AssessmentTask", "AssessmentTaskDefinition",
			"AssetAttribute", "AttributePicklistValue", "OrderDeliveryMethod", "ProductServiceCampaignItemStatus",
			"ProductServiceCampaignStatus", "SignatureTask", "WorkAccess",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			org.EnableStandardSpreadSource()
			storage.ApplyProjectOrgShape(&org, tc.features)
			response := httptest.NewRecorder()
			New(&org).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/services/data/v"+tc.api+"/sobjects", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("inventory status %d", response.Code)
			}
			var body struct {
				Objects []struct {
					Name string `json:"name"`
				} `json:"sobjects"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if len(body.Objects) == 0 {
				t.Fatal("empty inventory")
			}
			listed := map[string]bool{}
			for _, object := range body.Objects {
				listed[object.Name] = true
			}
			if !listed["Account"] {
				t.Error("inventory omits Account, present in both native captures")
			}
			for _, name := range tc.absent {
				if listed[name] {
					t.Errorf("inventory lists %s, native omits it", name)
				}
			}
		})
	}
}

func TestKnowledgeDescribeAccept(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	definition, ok := storage.StandardObjectDefinition("KnowledgeArticleVersion")
	if !ok {
		t.Fatal("missing definition")
	}
	org.Objects[definition.APIName] = storage.ObjectState{Definition: definition}
	h := New(&org)
	for _, accept := range []string{"application/json", "*/*"} {
		req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/KnowledgeArticleVersion/describe", nil)
		req.Header.Set("Accept", accept)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("Accept %q: status %d", accept, rec.Code)
		}
	}
}
