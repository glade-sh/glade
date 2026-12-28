package vm

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Outside a test the subscribers of an immediate event commit on their own. They
// start when the attempt stands, in order, and not at all when it is taken back.
func TestFlowAttemptHoldsLocalPublications(t *testing.T) {
	for _, keep := range []bool{true, false} {
		org := testDataOrg()
		event := storage.ObjectDefinition{APIName: "Re__e", KeyPrefix: "e01", Metadata: map[string]string{"publishBehavior": "PublishImmediately"}, Fields: map[string]storage.Field{"Name__c": {APIName: "Name__c", Type: storage.FieldString}}}
		org.Objects["Re__e"] = storage.ObjectState{Definition: event, Records: map[storage.ID]storage.Record{}}
		machine := New(nil)
		machine.SetOrg(&org)
		var seen []string
		machine.ObserveLocalPlatformEvents(func(row storage.Record) { seen = append(seen, row.Fields["Name__c"].String) })
		result := &Result{Debug: []string{"before"}}
		publish := func(name string) {
			if err := machine.publishFlowCreatedEvents([]storage.Record{{Object: "Re__e", Fields: map[string]storage.Value{"Name__c": storage.StringValue(name)}}}, result); err != nil {
				t.Fatal(err)
			}
		}
		end, _ := machine.beginFlowAttempt(result)
		inner, _ := machine.beginFlowAttempt(result)
		publish("one")
		inner(true)
		publish("two")
		result.Debug = append(result.Debug, "inside")
		machine.limits.QueueableJobs++
		if len(seen) != 0 {
			t.Fatalf("published %q inside the attempt", seen)
		}
		end(keep)
		want, lines, jobs := []string(nil), 1, 0
		if keep {
			want, lines, jobs = []string{"one", "two"}, 2, 1
		}
		if !slices.Equal(seen, want) || len(result.Debug) != lines || machine.limits.QueueableJobs != jobs {
			t.Errorf("keep=%t: events %q, log %q, jobs %d", keep, seen, result.Debug, machine.limits.QueueableJobs)
		}
		publish("after")
		if seen[len(seen)-1] != "after" {
			t.Error("the attempt still holds publications")
		}
	}
}
