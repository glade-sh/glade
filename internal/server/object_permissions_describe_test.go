package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTObjectPermissionsParentDescribe(t *testing.T) {
	file, err := os.Open("../apextest/testdata/conformance/case174_object_permissions_describe/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := []string{"api", "shape", "evidence", "object", "field", "referenceTo", "polymorphicForeignKey", "relationshipName", "referenceToInfosPresent"}
	if len(rows) != 20 || !slices.Equal(rows[0], header) {
		t.Fatalf("want a header and 19 native rows, got %d lines", len(rows))
	}
	for i, row := range rows[1:] {
		api := fmt.Sprintf("%d.0", 50+i)
		if !slices.Equal(row[:5], []string{api, "P0", "NATIVE", "ObjectPermissions", "ParentId"}) {
			t.Fatalf("line %d: unexpected native describe row %v", i+2, row)
		}
		polymorphic, err := strconv.ParseBool(row[6])
		if err != nil {
			t.Fatal(err)
		}
		infosPresent, err := strconv.ParseBool(row[8])
		if err != nil {
			t.Fatal(err)
		}
		t.Run(api+"/P0", func(t *testing.T) {
			assertRESTObjectPermissionsParentDescribe(t, api, project.StandardFieldEditionDeveloper,
				strings.Split(row[5], ";"), polymorphic, row[7], infosPresent)
		})
	}

	// Keep the existing Enterprise expectation as a control outside the capture shape.
	t.Run("67.0/Enterprise", func(t *testing.T) {
		assertRESTObjectPermissionsParentDescribe(t, "67.0", project.StandardFieldEditionEnterprise,
			[]string{"PermissionSet", "Profile"}, true, "Parent", true)
	})
}

func assertRESTObjectPermissionsParentDescribe(t *testing.T, api, edition string, targets []string, polymorphic bool, relationship string, infosPresent bool) {
	t.Helper()
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{edition})
	storage.EnsureDeterministicPlatformData(&org)
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "org.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	org, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}

	host := NewWithStore(&org, store)
	defer host.Close()
	rec := httptest.NewRecorder()
	host.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/ObjectPermissions/describe", nil))
	var body struct {
		Fields []struct {
			Name                  string
			ReferenceTo           []string
			PolymorphicForeignKey *bool
			RelationshipName      string
			ReferenceToInfos      json.RawMessage
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("describe status = %d, decode error = %v", rec.Code, err)
	}
	for _, field := range body.Fields {
		if field.Name == "ParentId" {
			if !slices.Equal(field.ReferenceTo, targets) {
				t.Errorf("ParentId referenceTo = %v, want %v", field.ReferenceTo, targets)
			}
			if field.PolymorphicForeignKey == nil {
				t.Error("ParentId missing polymorphicForeignKey")
			} else if *field.PolymorphicForeignKey != polymorphic {
				t.Errorf("ParentId polymorphicForeignKey = %t, want %t", *field.PolymorphicForeignKey, polymorphic)
			}
			if field.RelationshipName != relationship {
				t.Errorf("ParentId relationshipName = %q, want %q", field.RelationshipName, relationship)
			}
			if got := field.ReferenceToInfos != nil; got != infosPresent {
				t.Errorf("ParentId referenceToInfos present = %t, want %t", got, infosPresent)
			}
			return
		}
	}
	t.Fatal("ParentId missing from describe")
}
