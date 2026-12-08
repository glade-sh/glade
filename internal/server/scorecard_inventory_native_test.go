package server

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// standard_describe_profiles/{P0,P11}/api{62,67}/default/global.json
// lists Scorecard in both editions at both captured APIs. The P0 and PU
// describes.json.gz files record the direct describe child relationships.
func TestSourceSpreadScorecardNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/standard_describe_profiles/"
	for _, definition := range []struct{ name, path string }{
		{"P0", "profiles/P0.json"}, {"P1", "profiles/P1.json"}, {"P2", "profiles/P2.json"},
		{"P3", "profiles/P3.json"}, {"P4", "profiles/P4.json"}, {"P5", "profiles/P5.json"},
		{"P6", "profiles/P6.json"}, {"P7", "profiles/P7.json"}, {"P8", "profiles/P8.json"},
		{"P9", "profiles/P9.json"}, {"P10", "profiles/P10.json"}, {"P11", "profiles/P11.json"},
		{"P10/license-only", "P10/license-only/profile-definition.json"}, {"PU", "profiles/PU.json"},
	} {
		// Load each checked-in definition through the project loader, so the
		// settings-derived features match what a real project declares.
		shape := struct {
			name     string
			features []string
		}{definition.name, scorecardDefinitionFeatures(t, dir+definition.path)}
		if profile, captured := storage.StandardDescribeCaptureProfile(shape.features); !captured || profile != shape.name {
			t.Errorf("%s definition features %v select profile %q, captured %v", shape.name, shape.features, profile, captured)
		}
		for _, api := range []string{"62.0", "67.0"} {
			t.Run(shape.name+"/"+api, func(t *testing.T) {
				base := "/services/data/v" + api + "/sobjects"
				get := func(path string) *httptest.ResponseRecorder {
					org := storage.NewOrgState()
					org.EnableStandardSpreadSource()
					storage.ApplyProjectOrgShape(&org, shape.features)
					response := httptest.NewRecorder()
					New(&org).ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
					return response
				}
				if shape.name == "P0" || shape.name == "P11" {
					t.Run("inventory", func(t *testing.T) {
						response := get(base)
						if response.Code != http.StatusOK {
							t.Fatalf("inventory status = %d, want 200", response.Code)
						}
						var body struct {
							Objects []struct {
								Name string
							} `json:"sobjects"`
						}
						if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
							t.Fatal(err)
						}
						for _, object := range body.Objects {
							if object.Name == "Scorecard" {
								return
							}
						}
						t.Error("inventory omits Scorecard")
					})
				}
				if shape.name == "P0" || shape.name == "PU" {
					t.Run("describe", func(t *testing.T) {
						want := scorecardNativeDescribeRelationships(t, shape.name, api)
						got := readScorecardDescribeRelationships(t, get(base+"/Scorecard/describe"))
						if len(want["Scorecard"].Children) == 0 {
							t.Fatal("capture for Scorecard has no child relationships")
						}
						if !reflect.DeepEqual(got, want["Scorecard"].Children) {
							t.Errorf("Scorecard childRelationships = %+v, want native %+v", got, want["Scorecard"].Children)
						}
					})
				}
				t.Run("group", func(t *testing.T) {
					want := scorecardNativeDescribeRelationships(t, shape.name, api)
					got := readScorecardDescribeRelationships(t, get(base+"/Group/describe"))
					if !reflect.DeepEqual(scorecardChildRows(got), scorecardChildRows(want["Group"].Children)) {
						t.Errorf("Group childRelationships for Scorecard = %+v, want native %+v", scorecardChildRows(got), scorecardChildRows(want["Group"].Children))
					}
				})
				t.Run("user", func(t *testing.T) {
					want := scorecardChildRows(scorecardNativeDescribeRelationships(t, shape.name, api)["User"].Children)
					if len(want) != 3 {
						t.Fatalf("User capture has %d Scorecard relationships, want 3", len(want))
					}
					got := scorecardChildRows(readScorecardDescribeRelationships(t, get(base+"/User/describe")))
					if !reflect.DeepEqual(got, want) {
						t.Errorf("User childRelationships for Scorecard = %+v, want native %+v", got, want)
					}
				})
			})
		}
	}
}

func scorecardDefinitionFeatures(t *testing.T, definition string) []string {
	t.Helper()
	raw, err := os.ReadFile(definition)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config", "project-scratch-def.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return project.StandardFieldPolicyFeatures(p)
}

type scorecardDescribeRelationships struct {
	Children []scorecardDescribeChild `json:"childRelationships"`
}

type scorecardDescribeChild struct {
	Child            string          `json:"childSObject"`
	Field            string          `json:"field"`
	RelationshipName json.RawMessage `json:"relationshipName"`
	CascadeDelete    bool            `json:"cascadeDelete"`
	RestrictedDelete bool            `json:"restrictedDelete"`
	Deprecated       bool            `json:"deprecatedAndHidden"`
	JunctionFields   []string        `json:"junctionIdListNames"`
	JunctionTargets  []string        `json:"junctionReferenceTo"`
}

func scorecardNativeDescribeRelationships(t *testing.T, profile, api string) map[string]scorecardDescribeRelationships {
	t.Helper()
	path := filepath.Join("../apextest/testdata/conformance/standard_describe_profiles", profile, "api"+api[:2], "default", "describes.json.gz")
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var capture struct {
		Describes map[string]scorecardDescribeRelationships `json:"describes"`
	}
	if err := json.NewDecoder(reader).Decode(&capture); err != nil {
		t.Fatal(err)
	}
	if len(capture.Describes["Group"].Children) == 0 {
		t.Fatal("capture for Group has no child relationships")
	}
	return capture.Describes
}

func readScorecardDescribeRelationships(t *testing.T, response *httptest.ResponseRecorder) []scorecardDescribeChild {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("describe status = %d, want 200", response.Code)
	}
	var body scorecardDescribeRelationships
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Children
}

func scorecardChildRows(children []scorecardDescribeChild) []scorecardDescribeChild {
	var rows []scorecardDescribeChild
	for _, child := range children {
		if child.Child == "Scorecard" {
			rows = append(rows, child)
		}
	}
	return rows
}
