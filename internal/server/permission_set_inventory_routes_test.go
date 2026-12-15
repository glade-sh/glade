package server

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE all eight assignment particles false for IsComponent and IsPermissionable
// internal/apextest/testdata/conformance/standard_describe_profiles/{P0..P11,PU}/api{62,67}/entity-particles.json.gz Tooling 62.0, 67.0
// NATIVE IsActive visible and read-only internal/server/testdata/conformance/permission_assignment_state/org.tsv:246 tooling-describe 67.0
func TestPermissionSetAssignmentActiveMetadata(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)
	defer handler.Close()
	const tooling = "tooling/query"
	const particles = "SELECT QualifiedApiName, Label, IsComponent, IsPermissionable FROM EntityParticle WHERE EntityDefinitionId = 'PermissionSetAssignment'"
	native := capturedEntityParticles(t, "P0", "67")["PermissionSetAssignment"]
	if len(native) != 8 {
		t.Fatalf("assignment particle capture contains %d rows, want 8", len(native))
	}
	rows := neighborRESTQueryRows(t, handler, "/services/data/v67.0", tooling, particles)
	served := map[string]bool{}
	for _, row := range rows {
		name, _ := row["QualifiedApiName"].(string)
		want, captured := native[name]
		if !captured {
			t.Errorf("Tooling returned uncaptured assignment particle %v", row)
			continue
		}
		served[name] = true
		if row["IsComponent"] != want.IsComponent || row["IsPermissionable"] != want.IsPermissionable {
			t.Errorf("Tooling %s row = %v, want %+v", name, row, want)
		}
		if name == "IsActive" && row["Label"] != "Is Active" {
			t.Errorf("Tooling IsActive label = %v", row["Label"])
		}
	}
	for _, name := range []string{"AssigneeId", "PermissionSetId", "PermissionSetGroupId", "ExpirationDate", "IsActive", "IsRevoked"} {
		if !served[name] {
			t.Errorf("Tooling omitted assignment particle %s from %v", name, rows)
		}
	}
	for _, facet := range []string{"IsComponent", "IsPermissionable"} {
		for _, wrong := range []string{"null", "true"} {
			if matches := neighborRESTQueryRows(t, handler, "/services/data/v67.0", tooling, particles+" AND "+facet+" = "+wrong); len(matches) != 0 {
				t.Errorf("Tooling %s = %s matched %v", facet, wrong, matches)
			}
		}
	}
}

// Particle facets of other objects are not replayed. A filter on the value
// Salesforce does not record must still return no row, in every captured
// profile and at both captured versions.
func TestEntityParticleFacetFiltersMatchNoUncapturedValue(t *testing.T) {
	for _, profile := range []string{"P0", "P8", "PU"} {
		shaped := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&shaped, scorecardDefinitionFeatures(t, "../apextest/testdata/conformance/standard_describe_profiles/profiles/"+profile+".json"))
		storage.EnsureDeterministicPlatformData(&shaped)
		entities := []string{"User", "Lead", "Individual", "ServiceContract", "WorkOrder", "Location", "PermissionSetAssignment"}
		for _, entity := range entities {
			storage.EnsureStandardObject(&shaped, entity)
		}
		handler := New(&shaped)
		native := capturedEntityParticles(t, profile, "67")
		for _, entity := range entities {
			for _, facet := range []string{"IsComponent", "IsPermissionable"} {
				for _, value := range []bool{false, true} {
					query := "SELECT QualifiedApiName FROM EntityParticle WHERE EntityDefinitionId='" + entity + "' AND " + facet + "=" + strconv.FormatBool(value)
					for _, row := range neighborRESTQueryRows(t, handler, "/services/data/v67.0", "tooling/query", query) {
						name, _ := row["QualifiedApiName"].(string)
						want, captured := native[entity][name]
						got := want.IsComponent
						if facet == "IsPermissionable" {
							got = want.IsPermissionable
						}
						if captured && got != value {
							t.Errorf("%s %s.%s matched %s=%t, native records %t", profile, entity, name, facet, value, got)
						}
					}
				}
			}
		}
		handler.Close()
	}
}

type capturedParticle struct{ IsComponent, IsPermissionable bool }

func capturedEntityParticles(t *testing.T, profile, api string) map[string]map[string]capturedParticle {
	t.Helper()
	file, err := os.Open("../apextest/testdata/conformance/standard_describe_profiles/" + profile + "/api" + api + "/entity-particles.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	var rows map[string][]struct {
		QualifiedApiName              string
		IsComponent, IsPermissionable bool
	}
	if err := json.NewDecoder(gz).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	out := make(map[string]map[string]capturedParticle, len(rows))
	for entity, particles := range rows {
		out[entity] = make(map[string]capturedParticle, len(particles))
		for _, particle := range particles {
			out[entity][particle.QualifiedApiName] = capturedParticle{particle.IsComponent, particle.IsPermissionable}
		}
	}
	return out
}

func TestPermissionSetInventoryRESTRoutes(t *testing.T) {
	type permissionSet struct {
		Name, Label      string
		IsOwnedByProfile bool
	}
	const query = "SELECT Name, Label FROM PermissionSet WHERE IsOwnedByProfile = true"
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			data, err := os.ReadFile("../apextest/testdata/conformance/permission_set_inventory/profile-links/permissions-" + api + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var native struct {
				Result struct{ Records []permissionSet }
			}
			if err := json.Unmarshal(data, &native); err != nil {
				t.Fatal(err)
			}
			earlier := make(map[string]string)
			for _, row := range native.Result.Records {
				if row.IsOwnedByProfile && row.Name != "X"+row.Label {
					earlier[row.Name] = row.Label
				}
			}
			if len(earlier) != 31 {
				t.Fatalf("earlier native REST rows = %d, want 31", len(earlier))
			}
			for _, inventory := range []string{"earlier", "later"} {
				t.Run(inventory, func(t *testing.T) {
					org := storage.NewOrgState()
					org.APIVersion = api + ".0"
					storage.EnsureDeterministicPlatformData(&org)
					if inventory == "later" {
						storage.ApplyProfilePermissionSetNameLabels(&org)
					}
					handler := New(&org)
					request := httptest.NewRequest(http.MethodGet, "/services/data/v"+org.APIVersion+"/query?q="+url.QueryEscape(query), nil)
					recorder := httptest.NewRecorder()
					handler.ServeHTTP(recorder, request)
					if recorder.Code != http.StatusOK {
						t.Fatalf("REST query status = %d", recorder.Code)
					}
					var response struct{ Records []permissionSet }
					if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
						t.Fatal(err)
					}
					if len(response.Records) != 38 {
						t.Fatalf("profile-owned sets = %d, want 38", len(response.Records))
					}
					checked := 0
					for _, row := range response.Records {
						want, fixedName := earlier[row.Name]
						if inventory == "later" {
							if row.Name != "X"+row.Label {
								t.Error("profile permission set name does not match its label")
							}
						} else if fixedName && row.Label != want {
							t.Error("profile permission set label differs from earlier native REST")
						}
						if fixedName {
							checked++
						}
					}
					if checked != len(earlier) {
						t.Fatalf("checked %d stock sets, want %d", checked, len(earlier))
					}
				})
			}
		})
	}
}
