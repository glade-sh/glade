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

	"github.com/glade-sh/glade/internal/storage"
)

func TestRESTOrderQuoteDescribeNativeGrant(t *testing.T) {
	const profiles = "../apextest/testdata/conformance/standard_describe_profiles"
	type describe struct {
		Fields []map[string]any
		scorecardDescribeRelationships
	}
	findField := func(d describe, name string) map[string]any {
		for _, field := range d.Fields {
			if field["name"] == name {
				return field
			}
		}
		return nil
	}
	findEdge := func(d describe, child, field string) *scorecardDescribeChild {
		for _, edge := range d.Children {
			if edge.Child == child && edge.Field == field {
				return &edge
			}
		}
		return nil
	}
	const reader, other, set storage.ID = "005000000000981", "005000000000982", "0PS000000000981"
	for _, profile := range []string{"P5", "PU"} {
		org := storage.NewOrgState()
		storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, filepath.Join(profiles, "profiles", profile+".json")))
		put := func(object string, id storage.ID, fields map[string]storage.Value) {
			storage.EnsureStandardObject(&org, object)
			state := org.Objects[object]
			state.PutRecord(id, storage.Record{ID: id, Object: object, Fields: fields})
			org.Objects[object] = state
		}
		put("User", reader, nil)
		put("User", other, nil)
		put("PermissionSet", set, map[string]storage.Value{"Name": storage.StringValue("QuoteReferenceRead")})
		put("PermissionSetAssignment", "0Pa000000000981", map[string]storage.Value{
			"PermissionSetId": storage.IDValue(set), "AssigneeId": storage.IDValue(reader),
		})
		objects := []struct {
			object, reference, parent string
			permission                storage.ID
		}{
			{"Order", "QuoteId", "Quote", "0FP000000000981"},
			{"OrderItem", "QuoteLineItemId", "QuoteLineItem", "0FP000000000982"},
		}
		for _, target := range objects {
			storage.EnsureStandardObject(&org, target.object)
			storage.EnsureStandardObject(&org, target.parent)
			if profile == "PU" {
				storage.EnsureChangeEventObject(&org, storage.ChangeEventAPIName(target.object))
			}
			put("FieldPermissions", target.permission, map[string]storage.Value{
				"ParentId": storage.IDValue(set), "SObjectType": storage.StringValue(target.object),
				"Field": storage.StringValue(target.object + "." + target.reference), "PermissionsRead": storage.BooleanValue(true),
			})
		}
		handler := New(&org)
		t.Cleanup(func() { _ = handler.Close() })
		for _, api := range []string{"62", "67"} {
			t.Run(profile+"/"+api+"/metadata", func(t *testing.T) {
				for _, target := range objects {
					for _, table := range []string{"EntityParticle", "FieldDefinition"} {
						for _, route := range []string{"query", "tooling/query"} {
							query := "SELECT QualifiedApiName FROM " + table + " WHERE EntityDefinitionId = '" + target.object + "'"
							rows := neighborRESTQueryRows(t, handler, "/services/data/v"+api+".0", route, query)
							fields := map[string]bool{}
							for _, row := range rows {
								fields[row["QualifiedApiName"].(string)] = true
							}
							if !fields["Id"] || fields[target.reference] {
								t.Errorf("%s %s %s: Id=%t %s=%t", route, table, target.object, fields["Id"], target.reference, fields[target.reference])
							}
						}
					}
				}
			})
			for _, principal := range []struct {
				capture string
				user    storage.ID
			}{{"default", other}, {"granted", reader}} {
				t.Run(profile+"/"+api+"/"+principal.capture, func(t *testing.T) {
					path := filepath.Join(profiles, profile, "api"+api, principal.capture, "describes.json.gz")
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
					var capture struct{ Describes map[string]describe }
					if err := json.NewDecoder(reader).Decode(&capture); err != nil {
						t.Fatal(err)
					}
					read := func(handler http.Handler, object string) (describe, describe) {
						t.Helper()
						native := capture.Describes[object]
						if findField(native, "Id") == nil {
							t.Fatalf("missing %s in %s", object, path)
						}
						req := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+".0/sobjects/"+object+"/describe", nil)
						req.Header.Set("X-GLADE-User-Id", string(principal.user))
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, req)
						var got describe
						if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || findField(got, "Id") == nil {
							t.Fatalf("%s describe HTTP %d, %d fields, decode %v", object, rec.Code, len(got.Fields), err)
						}
						return got, native
					}
					for _, target := range objects {
						children := []string{target.object}
						if profile == "PU" {
							children = append(children, storage.ChangeEventAPIName(target.object))
						}
						for _, child := range children {
							got, native := read(handler, child)
							actual, expected := findField(got, target.reference), findField(native, target.reference)
							if !reflect.DeepEqual(actual, expected) {
								t.Errorf("%s.%s = %v (%d properties), native %v (%d properties)", child, target.reference, actual, len(actual), expected, len(expected))
							}
						}
						got, native := read(handler, target.parent)
						expected := findEdge(native, target.object, target.reference)
						if actual := findEdge(got, target.object, target.reference); !reflect.DeepEqual(actual, expected) {
							t.Errorf("%s child relationship %s.%s = %+v, native %+v (%s)", target.parent, target.object, target.reference, actual, expected, path)
						}
						cold := org.CloneObjectsShallow(0)
						delete(cold.Objects, target.object)
						cold.EnableLazyStandardSpread()
						coldHandler := New(&cold)
						t.Cleanup(func() { _ = coldHandler.Close() })
						got, _ = read(coldHandler, target.parent)
						if actual := findEdge(got, target.object, target.reference); !reflect.DeepEqual(actual, expected) {
							t.Errorf("%s unloaded child relationship %s.%s = %+v, native %+v (%s)", target.parent, target.object, target.reference, actual, expected, path)
						}
						if _, loaded := cold.Objects[target.object]; loaded {
							t.Errorf("%s describe loaded %s in the shared org", target.parent, target.object)
						}
					}
				})
			}
		}
	}
}

func TestRESTOrderQuoteGrantLeavesColdChildUnloaded(t *testing.T) {
	const profiles = "../apextest/testdata/conformance/standard_describe_profiles/profiles"
	for _, target := range []struct{ parent, child string }{{"Quote", "Order"}, {"QuoteLineItem", "OrderItem"}} {
		t.Run(target.parent, func(t *testing.T) {
			org := storage.NewOrgState()
			features := scorecardDefinitionFeatures(t, filepath.Join(profiles, "P5.json"))
			storage.ApplyProjectOrgShape(&org, append(features, "OrdersEnabled"))
			for _, object := range []string{target.parent, "User", "FieldPermissions"} {
				storage.EnsureStandardObject(&org, object)
			}
			const profile, actor storage.ID = "00e000000000981", "005000000000981"
			org.Objects["User"].Records[actor] = storage.Record{ID: actor, Object: "User", Fields: map[string]storage.Value{"ProfileId": storage.IDValue(profile)}}
			const permission storage.ID = "0FP000000000981"
			org.Objects["FieldPermissions"].Records[permission] = storage.Record{ID: permission, Object: "FieldPermissions", Fields: map[string]storage.Value{
				"ParentId": storage.IDValue(profile), "SObjectType": storage.StringValue(target.child),
				"Field": storage.StringValue(target.child + ".Description"), "PermissionsRead": storage.BooleanValue(true),
			}}
			org.EnableLazyStandardSpread()
			handler := New(&org)
			t.Cleanup(func() { _ = handler.Close() })
			if _, ok := org.Objects[target.child]; ok {
				t.Fatalf("%s was already loaded", target.child)
			}
			req := httptest.NewRequest(http.MethodGet, "/services/data/v62.0/sobjects/"+target.parent+"/describe", nil)
			req.Header.Set("X-GLADE-User-Id", string(actor))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s describe returned HTTP %d", target.parent, rec.Code)
			}
			if _, ok := org.Objects[target.child]; ok {
				t.Fatalf("GET %s installed %s in the shared org", target.parent, target.child)
			}
		})
	}
}
