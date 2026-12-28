package apextest

import (
	"fmt"
	"strings"
	"testing"
)

func TestFlowModesAndObjectsNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_modes_and_objects") })
}

// The direct interview and every default child must make the same save.
// Check both a single Id and a scan, including a private record with the same name.
func TestFlowSubflowCriteriaDepth(t *testing.T) {
	for _, field := range []string{"Id", "Name"} {
		for _, op := range []string{"Update", "Delete"} {
			t.Run(field+op, func(t *testing.T) {
				files := criteriaWriteFiles(field)
				const dir = "force-app/main/default/flows/"
				child := "By" + field + op
				path := dir + child + ".flow-meta.xml"
				files[path] = strings.Replace(files[path], "<runInMode>UserMode</runInMode>", "", 1)
				for depth := 1; depth <= 4; depth++ {
					name := fmt.Sprintf("Relay%d", depth)
					mode := ""
					if depth == 4 {
						mode = "<runInMode>UserMode</runInMode>"
					}
					files[dir+name+".flow-meta.xml"] = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
                        <apiVersion>68.0</apiVersion><label>Relay</label><processType>AutoLaunchedFlow</processType>` + mode + `
                        <start><connector><targetReference>Forward</targetReference></connector></start><status>Active</status>
                        <subflows><name>Forward</name><label>Forward</label><flowName>` + child + `</flowName>
                        <inputAssignments><name>needle</name><value><elementReference>needle</elementReference></value></inputAssignments>
                        </subflows><variables><name>needle</name><dataType>String</dataType><isInput>true</isInput></variables></Flow>`
					child = name
				}
				needle := "'hit'"
				if field == "Id" {
					needle = "String.valueOf(own.Id)"
				}
				body := `@IsTest private class DepthTest {
                    @IsTest static void checkWrites() {
                        Account hidden = new Account(Name='hit');
                        insert hidden;
                        User reader = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,LastName='Reader');
                        System.runAs(reader) {
                            Account own = new Account(Name='hit');
                            insert own;
                            System.assertEquals(1, [SELECT count() FROM Account WHERE Name='hit' WITH USER_MODE]);
                            Integer statements = Limits.getDmlStatements();
                            Integer rows = Limits.getDmlRows();
                            Flow.Interview relay = new Flow.Interview.Relay4(new Map<String,Object>{'needle'=>` + needle + `});
                            relay.start();
                            System.assertEquals(new List<Id>{own.Id}, Observed.ids);
                            System.assertEquals(statements+1, Limits.getDmlStatements());
                            System.assertEquals(rows+1, Limits.getDmlRows());
                        }
                        System.assertEquals(null,[SELECT Description FROM Account WHERE Id=:hidden.Id].Description);
                    }
                }`
				index := flowRefsIndex(t, "67.0", map[string]string{"Observed": observedWrites, "DepthTest": body}, files)
				inBothTiers(t, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{"DepthTest"}, NoDiskCache: true, Parallelism: 1})
					if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
						t.Fatalf("%+v %s", s, firstRunProblem(run))
					}
				})
			})
		}
	}
}
