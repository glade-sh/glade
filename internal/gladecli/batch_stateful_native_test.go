package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A Database.Stateful batch outside a test whose second scope fails keeps what
// that scope changed in its members; its statics start again in every execute.
//
// NATIVE batch_stateful internal/gladecli/testdata/conformance/batch_stateful/org.tsv control,throws,replaced,dml,limit 62.0,68.0
func TestExecStatefulBatchAfterAFailedScopeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/batch_stateful/"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	// What each execute and finish saw, then the job, by org, API and kind.
	native := map[[3]string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) < 7 {
			t.Fatalf("invalid org.tsv row %q", line)
		}
		kind, at, _ := strings.Cut(cells[1], ".")
		key := [3]string{cells[0], cells[2], kind}
		if at == "AsyncApexJob" {
			var job struct {
				Status, JobType                                  string
				TotalJobItems, JobItemsProcessed, NumberOfErrors int
				ExtendedStatus, MethodName                       *string
			}
			if err := json.Unmarshal([]byte(cells[6]), &job); err != nil {
				t.Fatal(err)
			}
			text := func(value *string) string {
				if value == nil {
					return "null"
				}
				return *value
			}
			native[key] = append(native[key], fmt.Sprintf("job|%s|%d|%d|%d|%s|%s|%s", job.Status, job.TotalJobItems, job.JobItemsProcessed, job.NumberOfErrors, text(job.ExtendedStatus), text(job.MethodName), job.JobType))
			continue
		}
		if number, ok := strings.CutPrefix(at, "scope"); ok {
			at = "scope " + number
		}
		native[key] = append(native[key], at+"|"+cells[6])
	}
	if len(native) != 20 {
		t.Fatalf("%d cases", len(native))
	}
	for key, want := range native {
		org, api, kind := key[0], key[1], key[2]
		// The two orgs agree; B checks the table, A runs.
		if org != "A" {
			other := native[[3]string{"A", api, kind}]
			sorted, otherSorted := slices.Sorted(slices.Values(want)), slices.Sorted(slices.Values(other))
			if !slices.Equal(sorted, otherSorted) {
				t.Errorf("%s %s: the orgs differ", api, kind)
			}
			continue
		}
		t.Run(api+"/"+kind, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			meta := filepath.Join(root, "force-app/main/default")
			writeTestFile(t, filepath.Join(meta, "classes/BsBatch.cls"), read("BsBatch.cls"))
			writeTestFile(t, filepath.Join(meta, "classes/BsBatch.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			writeTestFile(t, filepath.Join(meta, "objects/BsLog__c/BsLog__c.object-meta.xml"), "<CustomObject><label>BsLog</label><nameField><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>")
			for field, kind := range map[string]string{"Kind__c": "<label>Kind</label><type>Text</type><length>80</length>", "At__c": "<label>At</label><type>Text</type><length>80</length>", "Text__c": "<label>Text</label><type>LongTextArea</type><length>4000</length><visibleLines>3</visibleLines>"} {
				writeTestFile(t, filepath.Join(meta, "objects/BsLog__c/fields", field+".field-meta.xml"), "<CustomField><fullName>"+field+"</fullName>"+kind+"</CustomField>")
			}
			db := filepath.Join(root, "state.sqlite")
			run := func(source string) []string {
				t.Helper()
				var out bytes.Buffer
				if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", "--limit-mode", "strict", source}, &out); err != nil {
					t.Fatal(err)
				}
				var result struct{ Debug []string }
				decodeCLIEnvelopeData(t, out.Bytes(), "exec", &result)
				return result.Debug
			}
			// As in the capture, the running user gets the fields by permission set.
			writeTestFile(t, filepath.Join(meta, "permissionsets/BsUse.permissionset-meta.xml"), read("BsUse.permissionset-meta.xml"))
			run(`insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'BsUse'].Id);`)
			run(fmt.Sprintf(`for (Integer i = 1; i <= 3; i++) { insert new BsLog__c(Name = 'seed', Kind__c = '%s', At__c = String.valueOf(i)); }
				Database.executeBatch(new BsBatch('%[1]s'), 1);`, kind))
			got := run(`for (BsLog__c row : [SELECT At__c, Text__c FROM BsLog__c WHERE Name = 'out']) { System.debug(row.At__c + '|' + row.Text__c); }
				AsyncApexJob j = [SELECT Status, TotalJobItems, JobItemsProcessed, NumberOfErrors, ExtendedStatus, MethodName, JobType FROM AsyncApexJob WHERE JobType = 'BatchApex'];
				System.debug('job|' + j.Status + '|' + j.TotalJobItems + '|' + j.JobItemsProcessed + '|' + j.NumberOfErrors + '|' + j.ExtendedStatus + '|' + j.MethodName + '|' + j.JobType);`)
			// The capture ran every case twice.
			expected := slices.Clone(want)
			slices.Sort(expected)
			expected = slices.Compact(expected)
			slices.Sort(got)
			if !slices.Equal(got, expected) {
				t.Errorf("Glade:\n  %s\nSalesforce:\n  %s", strings.Join(got, "\n  "), strings.Join(expected, "\n  "))
			}
		})
	}
}
