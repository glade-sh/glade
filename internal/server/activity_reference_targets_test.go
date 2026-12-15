package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestActivityDescribePreservesLegacyFeatureProfile(t *testing.T) {
	testRESTActivityWhatReferenceTargets(t, true)
}

// Compare the complete ordered reference lists on the server's supported
// Task/Event describe routes to the native REST rows for the same edition.
func TestRESTActivityWhatReferenceTargets(t *testing.T) {
	testRESTActivityWhatReferenceTargets(t, false)
}

func testRESTActivityWhatReferenceTargets(t *testing.T, legacy bool) {
	t.Helper()
	data, err := os.ReadFile("../apextest/testdata/native-capture/whatid_targets_fresh/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	var versions []string
	for major := 50; major <= 68; major++ {
		versions = append(versions, strconv.Itoa(major)+".0")
	}
	shapes := map[string]string{"P": project.StandardFieldEditionDeveloper, "E": project.StandardFieldEditionEnterprise, "R": project.StandardFieldEditionDeveloper}
	if legacy {
		versions = []string{"50.0", "67.0"}
		// The record type fixture's Lightning and password API settings exercise
		// recovery of the configured Developer profile from legacy overlays.
		delete(shapes, "P")
	}
	for shape, edition := range shapes {
		org := storage.NewOrgState()
		if shape == "R" {
			org = recordTypeNullOrg(t, "68.0", "profileDefault")
		} else {
			storage.ApplyProjectOrgShape(&org, []string{edition})
		}
		installStandardObjects(t, &org, "Task", "Event")
		handler := New(&org)
		defer handler.Close()
		if legacy {
			object := org.Objects["Task"]
			storage.EnsureStandardObjectFieldsForFeatures(&object.Definition, org.ResolvedFeaturesReadOnly())
			org.Objects["Task"] = object
			org.Features = nil
		}
		seen := map[string]bool{}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
			row := strings.Split(line, "\t")
			if row[0] != shape || row[2] != "restDescribe" || !slices.Contains(versions, row[1]) {
				continue
			}
			object := map[string]string{"task": "Task", "event": "Event"}[row[3]]
			key := row[1] + "/" + object
			if object == "" || seen[key] {
				t.Fatalf("invalid REST capture %s/%s", shape, key)
			}
			seen[key] = true
			t.Run(shape+"/"+key, func(t *testing.T) {
				var expected []string
				if err := json.Unmarshal([]byte(row[4]), &expected); err != nil {
					t.Fatal(err)
				}
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/sobjects/"+object+"/describe", nil))
				if legacy && org.Features != nil {
					t.Fatal("activity describe initialized the legacy feature profile")
				}
				if recorder.Code != http.StatusOK {
					t.Fatalf("describe returned %d", recorder.Code)
				}
				var payload struct {
					Fields []struct {
						Name        string
						ReferenceTo []string
					}
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				for _, field := range payload.Fields {
					if field.Name == "WhatId" {
						if !slices.Equal(field.ReferenceTo, expected) {
							t.Errorf("WhatId targets %v, native %v", field.ReferenceTo, expected)
						}
						return
					}
				}
				t.Fatal("WhatId missing from REST describe")
			})
		}
		if len(seen) != 2*len(versions) {
			t.Fatalf("missing native REST captures for %s: %v", shape, seen)
		}
	}
}
