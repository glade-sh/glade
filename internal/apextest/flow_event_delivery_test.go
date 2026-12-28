package apextest

import (
	"os"
	"testing"
)

// NATIVE flow_batch_faults/org.tsv:2-5 istest 50.0 62.0 67.0 68.0.
// Check the rollback and number of inputs independently of the call sizes.
func TestFlowEventDeliveryEffects(t *testing.T) {
	files := map[string]string{}
	for _, name := range []string{"flows/EventBatch.flow-meta.xml", "objects/FwxApex__e/FwxApex__e.object-meta.xml", "objects/FwxApex__e/fields/Note__c.field-meta.xml"} {
		path := "force-app/main/default/" + name
		b, err := os.ReadFile("testdata/conformance/flow_batch_faults/" + path)
		if err != nil {
			t.Fatal(err)
		}
		files[path] = string(b)
	}
	classes := map[string]string{
		"EventMark": `public class EventMark {
            public class Input { @InvocableVariable public String word; }
            public static Integer inputs = 0;
            @InvocableMethod public static void count(List<Input> rows) {
                inputs += rows.size();
                if (rows[0].word == 'stop') throw new IllegalArgumentException('stop');
                insert new Account(Name='mark');
            }
        }`,
		"DeliveryTest": `@IsTest private class DeliveryTest {
            static void deliver(String word) {
                EventBus.publish(new List<FwxApex__e>{new FwxApex__e(Note__c=word), new FwxApex__e(Note__c=word)});
                Test.getEventBus().deliver();
            }
            @IsTest static void unhandled() {
                deliver(null);
                System.assertEquals(0, [SELECT count() FROM Account]);
            }
            @IsTest static void handled() {
                deliver('stop');
                System.assertEquals(2, EventMark.inputs);
                System.assertEquals(2, [SELECT count() FROM Task WHERE Subject='recover']);
            }
        }`,
	}
	index := flowRefsIndex(t, "67.0", classes, files)
	inBothTiers(t, func(t *testing.T) {
		for _, method := range []string{"unhandled", "handled"} {
			t.Run(method, func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"DeliveryTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v %s", s, firstRunProblem(run))
				}
			})
		}
	})
}
