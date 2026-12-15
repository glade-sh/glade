package gladecli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func newFinanceInventoryProject(t *testing.T, shape string) *server.Server {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, root+"/sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, root+"/config/project-scratch-def.json", shape)
	const object = "/force-app/main/default/objects/DigestProbe__c/"
	writeTestFile(t, root+object+"DigestProbe__c.object-meta.xml", `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Digest Probe</label><pluralLabel>Digest Probes</pluralLabel><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel><nameField><type>Text</type><label>Name</label></nameField></CustomObject>`)
	writeTestFile(t, root+object+"fields/Amount__c.field-meta.xml", `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Amount__c</fullName><label>Amount</label><type>Currency</type><precision>16</precision><scale>2</scale></CustomField>`)
	org, err := orgForProject(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := serverSourceMetadata(root)
	if err != nil {
		t.Fatal(err)
	}
	h := server.NewWithSource(&org, source)
	t.Cleanup(func() { h.Close() })
	return h
}

func readFinanceInventory(t *testing.T, h *server.Server, path string, payload any) {
	t.Helper()
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", path, nil))
	if r.Code != 200 {
		t.Fatalf("GET %s returned %d", path, r.Code)
	}
	if err := json.Unmarshal(r.Body.Bytes(), payload); err != nil {
		t.Fatal(err)
	}
}

// Replay the global describe, field facets and FieldDefinition projection
// on a fresh project for each native scratch definition.
func TestWholeOrgInventoryNativeConformance(t *testing.T) {
	f, err := os.Open("../storage/testdata/whole_org_digest_facets/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for shape, definition := range map[string]string{
		"Developer":       `{"edition":"Developer"}`,
		"MultiCurrency":   `{"edition":"Developer","features":["MultiCurrency"]}`,
		"OrderManagement": `{"edition":"Developer","features":["OrderManagement"],"settings":{"orderManagementSettings":{"enableOrderManagement":true}}}`,
	} {
		t.Run(shape, func(t *testing.T) {
			h := newFinanceInventoryProject(t, definition)
			for major := 50; major <= 68; major++ {
				api := fmt.Sprintf("%d.0", major)
				base := "/services/data/v" + api
				var global struct{ SObjects []struct{ Name string } }
				readFinanceInventory(t, h, base+"/sobjects/", &global)
				for _, object := range []string{"Account", "Opportunity", "FinanceTransaction", "DigestProbe__c"} {
					t.Run(api+"/"+object, func(t *testing.T) {
						present := slices.ContainsFunc(global.SObjects, func(s struct{ Name string }) bool { return s.Name == object })
						var expected [][]string
						for _, row := range rows[1:] {
							if row[0] == api && row[1] == shape && row[2] == object {
								expected = append(expected, row)
							}
						}
						if len(expected) == 0 {
							t.Fatal("missing native rows")
						}
						var desc struct{ Fields []map[string]any }
						t.Run("REST", func(t *testing.T) {
							if present != (expected[0][4] == "true") {
								t.Errorf("global describe contains %s = %t, want %s", object, present, expected[0][4])
							}
							readFinanceInventory(t, h, base+"/sobjects/"+object+"/describe", &desc)
							for _, r := range expected {
								i := slices.IndexFunc(desc.Fields, func(f map[string]any) bool { return f["name"] == r[3] })
								if i < 0 {
									if r[5] != "-" {
										t.Errorf("missing %s", r[3])
									}
									continue
								}
								f := desc.Fields[i]
								choices, _ := f["picklistValues"].([]any)
								got := fmt.Sprint(f["type"], "/", f["nillable"], "/", f["createable"], "/", f["updateable"], "/", len(choices))
								want := r[5] + "/" + r[6] + "/" + r[7] + "/" + r[8] + "/" + r[9]
								if got != want {
									t.Errorf("%s = %s, want %s", r[3], got, want)
								}
							}
						})
						t.Run("Tooling", func(t *testing.T) {
							var query struct {
								Records []map[string]any
								Done    bool
							}
							q := "SELECT QualifiedApiName, DataType, IsNillable FROM FieldDefinition WHERE EntityDefinition.QualifiedApiName = '" + object + "'"
							readFinanceInventory(t, h, base+"/tooling/query?q="+url.QueryEscape(q), &query)
							if !query.Done {
								t.Fatal("incomplete field inventory")
							}
							for _, r := range expected {
								i := slices.IndexFunc(query.Records, func(f map[string]any) bool { return f["QualifiedApiName"] == r[3] })
								if i < 0 {
									if r[10] != "-" {
										t.Errorf("missing %s", r[3])
									}
									continue
								}
								f := query.Records[i]
								if f["DataType"] != r[10] || f["IsNillable"] != (r[11] == "true") {
									t.Errorf("%s = %v/%v, want %s/%s", r[3], f["DataType"], f["IsNillable"], r[10], r[11])
								}
							}
						})
					})
				}
			}
			t.Run("materialized", func(t *testing.T) {
				storage.EnsureStandardObject(h.Org, "FinanceTransaction")
				var desc struct{ Fields []struct{ Name, Type string } }
				readFinanceInventory(t, h, "/services/data/v67.0/sobjects/FinanceTransaction/describe", &desc)
				if !slices.ContainsFunc(desc.Fields, func(f struct{ Name, Type string }) bool {
					return f.Name == "TotalAmountWithTax" && f.Type == "currency"
				}) {
					t.Error("materialized TotalAmountWithTax has the wrong REST type")
				}
			})
		})
	}
}
