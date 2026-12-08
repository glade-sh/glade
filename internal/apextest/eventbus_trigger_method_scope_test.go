package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A method declared in a trigger runs in trigger scope, as its body does
// (inner_type_scope/org.tsv, same_named_trigger_publish). A class that shares
// the trigger's name does not lend the method a nested EventBus publisher.
// The trigger_helper_declarations rows record the invoked helper shape.
func TestEventBusPublishInTriggerMethodIgnoresSameNamedClass(t *testing.T) {
	const eventObject = `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
  <deploymentStatus>Deployed</deploymentStatus>
  <eventType>HighVolume</eventType>
  <label>Event Bus Scope Event</label>
  <pluralLabel>Event Bus Scope Events</pluralLabel>
  <publishBehavior>PublishImmediately</publishBehavior>
</CustomObject>
`
	classes := map[string]string{
		"OtherTrigger": `public class OtherTrigger {
    public class EventBus extends CollisionPublisher {}
}`,
		"CollisionPublisher": `public virtual class CollisionPublisher {
    public static Database.SaveResult publish(Evt__e message) { return null; }
}`,
	}
	triggers := map[string]string{
		"OtherTrigger": `trigger OtherTrigger on Account (before insert) {
    private void publishFor(Account row) {
        Database.SaveResult result = EventBus.publish(new Evt__e());
        System.assertEquals(true, result.isSuccess());
        row.Description = 'published';
    }
    publishFor(Trigger.new[0]);
}`,
	}
	const body = `Account row = new Account(Name='EventBus scope probe');
insert row;
System.assertEquals('published', [SELECT Description FROM Account WHERE Id = :row.Id].Description);`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, map[string]string{"Evt__e": eventObject}, nil, nativeBoundaryMetadata{triggers: triggers})
			program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			compiled, failures := compileProjectTriggers(index)
			if len(failures) != 0 {
				t.Fatalf("compile project triggers: %v", failures)
			}
			if len(compiled) != 1 || compiled[0].LocalMethods["publishfor"].Name == "" {
				t.Fatalf("trigger method was not compiled: %+v", compiled)
			}
			for _, trigger := range compiled {
				if err := runner.base.RegisterTrigger(trigger); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := runner.execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
