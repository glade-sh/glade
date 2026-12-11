package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// Replay the three captured metadata states through project org construction.
func TestProfilePermissionRowsNativeDeployment(t *testing.T) {
	const fixture = "testdata/conformance/profile_permission_rows"
	read := func(t *testing.T, p string) string {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(fixture, "source", p))
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	captures := readProfilePermissionObservations(t)
	for _, api := range captures.apis {
		for _, stage := range []string{"s0", "s1", "s2"} {
			for _, route := range []string{"anonymous", "test"} {
				t.Run(api+"/"+stage+"/"+route, func(t *testing.T) {
					root := t.TempDir()
					base := filepath.Join(root, "force-app/main/default")
					writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api+".0"))
					for _, name := range []string{"SynthFlsParent__c", "SynthFlsChild__c"} {
						writeFile(t, filepath.Join(base, "objects", name, name+".object-meta.xml"), read(t, "stages/S0/objects/"+name+".object"))
					}
					if stage != "s0" {
						writeFile(t, filepath.Join(base, "profiles/Admin.profile-meta.xml"), read(t, "stages/S1/profiles/Admin.profile"))
					}
					if stage == "s2" {
						writeFile(t, filepath.Join(base, "permissionsets/SynthFlsUnassigned.permissionset-meta.xml"), read(t, "stages/S2/permissionsets/SynthFlsUnassigned.permissionset"))
					}
					index := loadTestIndex(t, root)
					org := OrgFromIndex(index)
					fieldData, err := captures.payload(fixture, fmt.Sprintf("%s-%s-%s-fields", stage, api, route))
					if err != nil {
						t.Fatal(err)
					}
					var native []struct {
						Kind string `json:"kind"`
						Row  struct {
							Object string `json:"SobjectType"`
							Field  string `json:"Field"`
							Read   bool   `json:"PermissionsRead"`
							Edit   bool   `json:"PermissionsEdit"`
							Parent struct {
								Name    string `json:"Name"`
								Profile *struct {
									Name string `json:"Name"`
								} `json:"Profile"`
							} `json:"Parent"`
						} `json:"row"`
					}
					if err := json.Unmarshal(fieldData, &native); err != nil {
						t.Fatal(err)
					}
					wanted := map[string][2]bool{}
					for _, v := range native {
						if v.Kind != "permissionRow" || v.Row.Object != "SynthFlsParent__c" {
							continue
						}
						name := v.Row.Parent.Name
						if v.Row.Parent.Profile != nil {
							name = v.Row.Parent.Profile.Name
						}
						wanted[name+"/"+v.Row.Field] = [2]bool{v.Row.Read, v.Row.Edit}
					}
					parents := map[storage.ID]string{}
					for _, set := range org.Objects["PermissionSet"].Records {
						name := set.Fields["Name"].String
						if set.Fields["IsOwnedByProfile"].Boolean {
							name = org.Objects["Profile"].Records[set.Fields["ProfileId"].ID].Fields["Name"].String
						}
						parents[set.ID] = name
					}
					result, err := soql.Execute(org, soql.Query{Object: "FieldPermissions", Fields: []string{"ParentId", "SobjectType", "Field", "PermissionsRead", "PermissionsEdit"}})
					if err != nil {
						t.Fatal(err)
					}
					got := map[string][2]bool{}
					for _, r := range result.Records {
						if r.Fields["SobjectType"].String != "SynthFlsParent__c" {
							continue
						}
						name := parents[r.Fields["ParentId"].ID]
						if name != "System Administrator" && name != "Standard User" && name != "SynthFlsUnassigned" {
							continue
						}
						got[name+"/"+r.Fields["Field"].String] = [2]bool{r.Fields["PermissionsRead"].Boolean, r.Fields["PermissionsEdit"].Boolean}
					}
					if len(got) != len(wanted) {
						t.Errorf("custom field rows native=%v Glade=%v", wanted, got)
					}
					for k, v := range wanted {
						if x, ok := got[k]; !ok || x != v {
							t.Errorf("%s native=%v Glade=%v present=%t", k, v, x, ok)
						}
					}
					for _, a := range org.Objects["PermissionSetAssignment"].Records {
						if parents[a.Fields["PermissionSetId"].ID] == "SynthFlsUnassigned" {
							t.Error("native unassigned set acquired an assignment")
						}
					}
					objectFile := fmt.Sprintf("%s-%s-%s-objects", stage, api, route)
					if stage == "s0" && api == "67" {
						objectFile += "-nullguard"
					}
					objectData, err := captures.payload(fixture, objectFile)
					if err != nil {
						t.Fatal(err)
					}
					var objects []struct {
						Kind string `json:"kind"`
						Row  struct {
							Object    string `json:"SobjectType"`
							Read      bool   `json:"PermissionsRead"`
							Create    bool   `json:"PermissionsCreate"`
							Edit      bool   `json:"PermissionsEdit"`
							Delete    bool   `json:"PermissionsDelete"`
							ViewAll   bool   `json:"PermissionsViewAllRecords"`
							ModifyAll bool   `json:"PermissionsModifyAllRecords"`
							Parent    struct {
								Name    string `json:"Name"`
								Profile *struct {
									Name string `json:"Name"`
								} `json:"Profile"`
							} `json:"Parent"`
						} `json:"row"`
					}
					if err := json.Unmarshal(objectData, &objects); err != nil {
						t.Fatal(err)
					}
					wantObjects := map[string][6]bool{}
					for _, v := range objects {
						if v.Kind != "permissionRow" || (v.Row.Object != "SynthFlsParent__c" && v.Row.Object != "SynthFlsChild__c") {
							continue
						}
						name := v.Row.Parent.Name
						if v.Row.Parent.Profile != nil {
							name = v.Row.Parent.Profile.Name
						}
						if name != "System Administrator" && name != "Standard User" && name != "SynthFlsUnassigned" {
							continue
						}
						wantObjects[name+"/"+v.Row.Object] = [6]bool{v.Row.Read, v.Row.Create, v.Row.Edit, v.Row.Delete, v.Row.ViewAll, v.Row.ModifyAll}
					}
					objectResult, err := soql.Execute(org, soql.Query{Object: "ObjectPermissions", Fields: []string{"ParentId", "SobjectType", "PermissionsRead", "PermissionsCreate", "PermissionsEdit", "PermissionsDelete", "PermissionsViewAllRecords", "PermissionsModifyAllRecords"}})
					if err != nil {
						t.Fatal(err)
					}
					gotObjects := map[string][6]bool{}
					for _, v := range objectResult.Records {
						object := v.Fields["SobjectType"].String
						if object != "SynthFlsParent__c" && object != "SynthFlsChild__c" {
							continue
						}
						name := parents[v.Fields["ParentId"].ID]
						if name != "System Administrator" && name != "Standard User" && name != "SynthFlsUnassigned" {
							continue
						}
						gotObjects[name+"/"+object] = [6]bool{v.Fields["PermissionsRead"].Boolean, v.Fields["PermissionsCreate"].Boolean, v.Fields["PermissionsEdit"].Boolean, v.Fields["PermissionsDelete"].Boolean, v.Fields["PermissionsViewAllRecords"].Boolean, v.Fields["PermissionsModifyAllRecords"].Boolean}
					}
					if len(gotObjects) != len(wantObjects) {
						t.Errorf("custom object rows native=%v Glade=%v", wantObjects, gotObjects)
					}
					for k, v := range wantObjects {
						if got, ok := gotObjects[k]; !ok || got != v {
							t.Errorf("%s native=%v Glade=%v present=%t", k, v, got, ok)
						}
					}
				})
			}
		}
	}
}

type profilePermissionObservations struct {
	apis []string
	byID map[string]json.RawMessage
}

func readProfilePermissionObservations(t *testing.T) profilePermissionObservations {
	t.Helper()
	const fixture = "testdata/conformance/profile_permission_rows"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	captures := profilePermissionObservations{
		apis: []string{"62", "67"},
		byID: map[string]json.RawMessage{},
	}
	seen := make(map[string]int)
	for _, row := range rows[1:] {
		if row[13] != "inline:outcome_or_value" {
			continue // Earlier captures retain their existing payload files.
		}
		var native struct {
			Payload      string          `json:"payload"`
			Observations json.RawMessage `json:"observations"`
		}
		if err := json.Unmarshal([]byte(row[3]), &native); err != nil || native.Payload != "complete" || len(native.Observations) == 0 {
			t.Fatalf("missing native payload for %s: %v", row[0], err)
		}
		api := strings.TrimSuffix(row[1], ".0")
		key := strings.ToLower(row[5]) + "-" + api + "-" + row[2] + "-" + row[6]
		if key != row[0] || captures.byID[key] != nil {
			t.Fatalf("unexpected or duplicate native observation %s", key)
		}
		captures.byID[key] = native.Observations
		seen[api]++
	}
	for version := 50; version <= 67; version++ {
		if version == 62 || version == 67 {
			continue
		}
		api := fmt.Sprint(version)
		if seen[api] != 18 {
			t.Fatalf("incomplete native permission matrix for %s: %d", api, seen[api])
		}
		captures.apis = append(captures.apis, api)
	}
	if len(seen) != len(captures.apis)-2 {
		t.Fatal("unexpected permission capture API")
	}
	return captures
}

func (c profilePermissionObservations) payload(dir, id string) ([]byte, error) {
	if data, ok := c.byID[id]; ok {
		return data, nil
	}
	return os.ReadFile(filepath.Join(dir, "native-payload", id+".json"))
}
