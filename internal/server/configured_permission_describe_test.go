package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestEnterpriseDescribeKeepsConfiguredPermissionField(t *testing.T) {
	const name = "PermissionsFieldServiceAccess"
	const label = "Configured Field Service Access"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			features := []string{project.StandardFieldEditionEnterprise}
			storage.ApplyProjectOrgShape(&org, features)
			definition := storage.ObjectDefinition{APIName: "Profile", Fields: map[string]storage.Field{
				name: {APIName: name, Type: storage.FieldBoolean, Label: label},
			}}
			storage.EnsureStandardObjectFieldsForFeatures(&definition, features)
			state := org.Objects["Profile"]
			state.Definition = definition
			org.Objects["Profile"] = state

			for _, route := range []struct{ name, token string }{
				{"ApexToken", "Profile." + name},
				{"ApexMap", "Profile.SObjectType.getDescribe().fields.getMap().get('" + name + "')"},
			} {
				t.Run(route.name, func(t *testing.T) {
					program, err := vm.CompileAnonymousWithOptions("System.assertEquals('"+label+"', "+route.token+".getDescribe().getLabel());", vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					machine := vm.New(nil)
					machine.SetOrg(&org)
					if _, err := machine.Execute(program); err != nil {
						t.Fatal(err)
					}
				})
			}
			t.Run("REST", func(t *testing.T) {
				version := "v" + api
				recorder := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, "/services/data/"+version+"/sobjects/Profile/describe", nil)
				server := New(&org)
				if api == "62.0" {
					// API 62 is outside ServeHTTP's REST version window.
					server.handleObject(recorder, req, version, []string{"Profile", "describe"})
				} else {
					server.ServeHTTP(recorder, req)
				}
				if recorder.Code != http.StatusOK {
					t.Fatalf("Profile describe HTTP %d", recorder.Code)
				}
				var payload struct {
					Fields []struct{ Name, Label string }
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				for _, field := range payload.Fields {
					if field.Name == name {
						if field.Label != label {
							t.Fatalf("%s label = %q, want %q", name, field.Label, label)
						}
						return
					}
				}
				t.Fatalf("Profile describe omitted configured %s", name)
			})
		})
	}
}
