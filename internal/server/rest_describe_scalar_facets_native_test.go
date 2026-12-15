package server_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Types and lengths are from the P0 REST archives at APIs 62.0 and 67.0.
func TestRESTScalarDescribeFieldFacetsNativeConformance(t *testing.T) {
	for _, tc := range []struct {
		object, field, fieldType string
		length                   int
	}{
		{"Order", "Id", "id", 18},
		{"ContentDocumentLink", "LinkedEntityId", "reference", 18},
		{"ContentVersion", "FirstPublishLocationId", "reference", 18},
		{"Account", "BillingCity", "string", 40},
		{"Contact", "Email", "email", 80},
		{"AssetStatePeriodAttribute", "AttributeValue", "string", 255},
	} {
		for _, api := range []string{"62", "67"} {
			t.Run(api+"/"+tc.object+"."+tc.field, func(t *testing.T) {
				org := restDescribeProfileOrg(t, "P0")
				storage.EnsureStandardObject(&org, tc.object)
				var description restDescribeFields
				readRESTDescribe(t, &org, api, tc.object, &description)
				field := description.field(t, tc.field)
				if got, want := string(field["type"]), strconv.Quote(tc.fieldType); got != want {
					t.Errorf("type = %s, want %s", got, want)
				}
				if got, want := string(field["length"]), strconv.Itoa(tc.length); got != want {
					t.Errorf("length = %s, want %s", got, want)
				}
			})
		}
	}
	for _, api := range []string{"62", "67"} {
		t.Run(api+"/ApptBundleConfig", func(t *testing.T) {
			const object = "ApptBundleConfig"
			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, object)
			var native, actual restDescribeFields
			readNativeRESTDescribe(t, "P0", api, object, &native)
			readRESTDescribe(t, &org, api, object, &actual)
			compared := 0
			for _, want := range native.Fields {
				switch string(want["type"]) {
				case `"multipicklist"`:
					compared++
				case `"picklist"`:
				default:
					continue
				}
				name, err := strconv.Unquote(string(want["name"]))
				if err != nil {
					t.Fatal(err)
				}
				if got := actual.field(t, name)["type"]; string(got) != string(want["type"]) {
					t.Errorf("%s.type = %s, want %s", name, got, want["type"])
				}
			}
			if compared == 0 {
				t.Fatal("native capture has no catalog multiselects")
			}
		})
	}
}

func TestRESTAccountFieldFacetsNativeConformance(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		for _, profile := range []string{"P0", "P2"} {
			t.Run(api+"/"+profile, func(t *testing.T) {
				var native, actual restDescribeFields
				readNativeRESTDescribe(t, profile, api, "Account", &native)
				org := restDescribeProfileOrg(t, profile)
				storage.EnsureStandardObject(&org, "Account")
				readRESTDescribe(t, &org, api, "Account", &actual)
				actualByName := make(map[string]map[string]json.RawMessage)
				for _, field := range actual.Fields {
					actualByName[string(field["name"])] = field
				}
				compared := 0
				for _, want := range native.Fields {
					name := string(want["name"])
					if profile == "P2" && name != `"FirstName"` && name != `"LastName"` {
						continue
					}
					compared++
					got := actualByName[name]
					if got == nil {
						t.Errorf("missing captured Account field %s", name)
						continue
					}
					for _, facet := range []string{"type", "length", "extraTypeInfo", "nameField", "namePointing", "filterable", "sortable"} {
						if string(got[facet]) != string(want[facet]) {
							t.Errorf("Account.%s %s = %s, want %s", name, facet, got[facet], want[facet])
						}
					}
				}
				if (profile == "P2" && compared != 2) || (profile == "P0" && compared == 0) {
					t.Fatalf("incomplete native Account capture: %d field rows", compared)
				}
			})
		}
	}
}
