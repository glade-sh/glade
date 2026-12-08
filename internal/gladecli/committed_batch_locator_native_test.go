package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestExecCommittedBatchLocatorFailureNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g10/batch_locator_fault_r3g6"
	read := func(name string) string {
		t.Helper()
		source, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(source)
	}
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		row := strings.SplitN(line, "\t", 3)
		if row[1] != "anonymous" {
			continue
		}
		api, observation := row[0], row[2]
		t.Run(api, func(t *testing.T) {
			version := strings.TrimSuffix(api, ".0")
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			meta := filepath.Join(root, "force-app/main/default")
			class := filepath.Join(meta, "classes/R3G6Locator"+version+".cls")
			writeTestFile(t, class, strings.ReplaceAll(read("R3G6LocatorVERSION.cls"), "VERSION", version))
			writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			trigger := filepath.Join(meta, "triggers/R3G6BatchIngress.trigger")
			writeTestFile(t, trigger, read("R3G6BatchIngress.trigger"))
			writeTestFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>")
			db := filepath.Join(root, "state.sqlite")
			run := func(source string) []string {
				t.Helper()
				var out bytes.Buffer
				if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &out); err != nil {
					t.Fatal(err)
				}
				var result struct{ Debug []string }
				decodeCLIEnvelopeData(t, out.Bytes(), "exec", &result)
				return result.Debug
			}
			run(strings.ReplaceAll("insert new Account(Name='R3G6 locator VERSION'); Database.executeBatch(new R3G6LocatorVERSION(), 1);", "VERSION", version))
			got := run(strings.ReplaceAll(`
				AsyncApexJob job = [SELECT Status, NumberOfErrors, TotalJobItems, JobItemsProcessed, ExtendedStatus
					FROM AsyncApexJob WHERE JobType = 'BatchApex'];
				Integer body = [SELECT COUNT() FROM Account WHERE Name='R3G6 body VERSION'];
				Integer finish = [SELECT COUNT() FROM Account WHERE Name='R3G6 finish VERSION'];
				Integer ingress = 0;
				for (Account row : [SELECT Description FROM Account WHERE Name='R3G6 ingress']) {
					if (row.Description == 'EXECUTE:R3G6 execute fault VERSION') ingress++;
				}
				System.debug(job.Status+'|'+job.NumberOfErrors+'|'+job.TotalJobItems+'|'+job.JobItemsProcessed
					+'|'+job.ExtendedStatus+'|'+body+'|'+finish+'|'+ingress);
			`, "VERSION", version))
			if !reflect.DeepEqual(got, []string{observation}) {
				t.Fatalf("SQLite readback = %v, native = %s", got, observation)
			}
		})
	}
}
