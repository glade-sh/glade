package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRestrictedWireSchema(t *testing.T) {
	for _, profile := range []string{"Standard Platform User", "Standard User"} {
		t.Run(profile, func(t *testing.T) {
			f := signedInServer(t, profile, "68.0", 1)
			org := f.s.Org
			f.s.Source.ListViews = map[string][]listViewMetadata{"Account": {{ObjectName: "Account", DeveloperName: "Sample", Label: "Sample", Columns: []string{"Name", "Secret__c"}}}}
			child := org.Objects["Entry__c"]
			child.Definition = child.Definition.Clone()
			lookup := child.Definition.Fields["Visible__c"]
			lookup.Type, lookup.ReferenceTo, lookup.RelationshipName = storage.FieldReference, []string{"Account"}, "Visible__r"
			child.Definition.Fields["Visible__c"] = lookup
			child.Definition.Relations = append(child.Definition.Relations, storage.Relationship{Field: "Visible__c", ParentObjects: []string{"Account"}, ChildRelationship: "Entries__r", ParentRelationship: "Visible__r"})
			org.Objects["Entry__c"] = child
			account := org.Objects["Account"]
			gen := storage.NewRuntimeIDGeneratorForOrg(org)
			id, err := gen.NextUnoccupied("Account", account.Records)
			if err != nil {
				t.Fatal(err)
			}
			account.PutRecord(id, storage.Record{ID: id, Object: "Account", System: storage.SystemFields{OwnerID: f.actor}, Fields: map[string]storage.Value{"Name": storage.StringValue("Sample")}})
			org.Objects["Account"] = account
			child.Records[f.visible].Fields["Visible__c"] = storage.IDValue(id)
			var desc struct {
				Fields []struct {
					Name        string
					ReferenceTo []string
				}
				ChildRelationships []struct{ ChildSObject, Field, RelationshipName string }
			}
			w := f.request("GET", "sobjects/Account/describe", "")
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &desc) != nil || len(desc.Fields) == 0 {
				t.Fatalf("REST describe HTTP %d", w.Code)
			}
			fields, children := map[string]bool{}, map[string]bool{}
			for _, field := range desc.Fields {
				fields[field.Name] = true
			}
			for _, rel := range desc.ChildRelationships {
				if rel.RelationshipName != "" {
					children[rel.RelationshipName] = true
				}
			}
			if children["Cases"] != (profile == "Standard User") || profile == "Standard User" && !children["Entries__r"] {
				t.Fatalf("REST children Cases=%t Entries=%t", children["Cases"], children["Entries__r"])
			}
			var check func(string, any)
			check = func(op string, raw any) {
				switch data := raw.(type) {
				case []any:
					for _, v := range data {
						check(op, v)
					}
				case map[string]any:
					if data["apiName"] == "Account" {
						if fs, ok := data["fields"].(map[string]any); ok {
							for field := range fs {
								if !fields[field] {
									t.Errorf("%s exposed field %s", op, field)
								}
							}
						}
						if data["label"] != nil {
							if fs, ok := data["fields"].(map[string]any); ok {
								for name := range fields {
									if fs[name] == nil {
										t.Errorf("%s missing %s", op, name)
									}
								}
							}
						}
					}
					if data["componentType"] == "Field" {
						if key, _ := data["apiName"].(string); key != "" && !fields[key] {
							t.Errorf("%s exposed layout field %s", op, key)
						}
					}
					for key, v := range data {
						if key == "picklistFieldValues" {
							for field := range v.(map[string]any) {
								if !fields[field] {
									t.Errorf("%s exposed picklist %s", op, field)
								}
							}
						}
						if (key == "childRelationships" && data["apiName"] == "Account") || key == "relatedLists" {
							if _, list := v.(map[string]any); list && (op == "getListRecordsByName" || op == "getListUi") {
								continue
							}
							got := map[string]bool{}
							for _, entry := range v.([]any) {
								rel := entry.(map[string]any)
								name, _ := rel["relationshipName"].(string)
								if key == "relatedLists" {
									name, _ = rel["relatedListId"].(string)
								}
								if name != "" {
									got[name] = true
								}
							}
							for _, name := range []string{"Cases", "Entries__r"} {
								if got[name] != children[name] {
									t.Errorf("%s %s %s=%t, REST=%t", op, key, name, got[name], children[name])
								}
							}
							if key == "childRelationships" && data["label"] != nil {
								for name := range got {
									if !children[name] {
										t.Errorf("%s added child %s", op, name)
										break
									}
								}
								for name := range children {
									if !got[name] {
										t.Errorf("%s dropped child %s", op, name)
										break
									}
								}
							}
						}
						check(op, v)
					}
				}
			}
			for _, op := range []string{"getObjectInfo", "getObjectInfos", "getRecordCreateDefaults", "getLayout", "getPicklistValuesByRecordType", "getPicklistValues", "getRecord", "getRecords", "getRecordUi", "getRelatedListsInfo", "getRelatedListInfo", "getRelatedListInfoBatch", "getRelatedListCount", "getRelatedListRecords", "getRelatedListRecordsBatch", "getListInfosByObjectName", "getListInfoByName", "getListInfosByName", "getListRecordsByName", "getListPreferences", "getListUi", "recordPickerSearch"} {
				body := fmt.Sprintf(`{"objectApiName":"Account","objectApiNames":["Account"],"listViewApiName":"Sample","names":["Account.Sample"],"recordId":%q,"recordIds":[%q],"records":[{"recordIds":[%q],"fields":["Account.Name"]}],"parentRecordId":%q,"parentObjectApiName":"Account","relatedListNames":["Cases"],"relatedListId":"Cases","relatedListParameters":[{"relatedListId":"Cases"}],"fields":["Account.Name"],"fieldApiName":"Account.Type","searchTerm":"Sample"}`, id, id, id, id)
				if strings.HasPrefix(op, "getRelatedList") {
					body = strings.ReplaceAll(body, `"fields":["Account.Name"]`, `"fields":["Case.Id"]`)
				}
				w := f.request("POST", "/lightning/wire/"+op, body)
				var res map[string]any
				if json.Unmarshal(w.Body.Bytes(), &res) != nil || w.Code != 200 {
					t.Errorf("%s HTTP %d", op, w.Code)
					continue
				}
				if strings.Contains(w.Body.String(), "Secret__c") {
					t.Errorf("%s exposed a denied field", op)
				}
				if strings.HasPrefix(op, "getRelatedList") && op != "getRelatedListsInfo" {
					if children["Cases"] && res["data"] == nil {
						t.Errorf("%s lost a permitted list", op)
					}
					if !children["Cases"] && (strings.Contains(w.Body.String(), `"objectApiName":"Case"`) || strings.Contains(w.Body.String(), `"count":`)) {
						t.Errorf("%s restored denied related list", op)
					}
					continue
				}
				if res["data"] == nil && !(op == "getPicklistValues" && !fields["Type"]) {
					t.Errorf("%s missing data", op)
				}
				check(op, res)
			}
			if profile == "Standard User" {
				w := f.request("POST", "/lightning/wire/getRecordCreateDefaults", `{"objectApiName":"Entry__c"}`)
				var res struct {
					Data struct{ ObjectInfos map[string]any }
				}
				if json.Unmarshal(w.Body.Bytes(), &res) != nil || res.Data.ObjectInfos["Account"] == nil || strings.Contains(w.Body.String(), "Secret__c") {
					t.Error("lookup target missing or denied field exposed")
				}
			}
		})
	}
}
