package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
)

func compileHeapReviewProbe(t *testing.T, api, source string) ir.Program {
	t.Helper()
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func checkSubscriberHeapMapLiteral(t *testing.T, api string, want int) {
	t.Helper()
	control := subscriberHeapAtDelivery(t, api, "deliver();")
	literal := subscriberHeapAtDelivery(t, api, "Map<Integer,Integer> data = new Map<Integer,Integer>{1 => 1, 2 => deliver()}; System.assertEquals(2, data.size());")
	if literal-control != want {
		t.Fatalf("subscriber heap with standalone delivery = %d B, with delivery in a map literal = %d B, want difference %d B", control, literal, want)
	}
}

func TestSubscriberHeapIndependentOfPublisherFrames(t *testing.T) {
	control := subscriberHeapAtDelivery(t, "67.0", "Test.getEventBus().deliver();")
	nested := subscriberHeapAtDelivery(t, "67.0", "deliver();")
	if control != nested {
		t.Fatalf("subscriber heap: direct delivery %d B, nested delivery %d B", control, nested)
	}
}

func subscriberHeapAtDelivery(t *testing.T, api, delivery string) int {
	t.Helper()
	machine := New(nil)
	org := testDataOrg()
	org.Objects["HeapPulse__e"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "HeapPulse__e", KeyPrefix: "e00",
			Metadata: map[string]string{"publishBehavior": "PublishImmediately"},
		},
		Records: map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	machine.EnableTestContext()
	if err := machine.RegisterTrigger(Trigger{
		Name: "HeapPulseTrigger", Object: "HeapPulse__e", APIVersion: api,
		Timing: triggerTimingAfter, Operation: "insert",
		Program: compileHeapReviewProbe(t, api, "Integer sample = Limits.getHeapSize(); System.debug(sample);"),
	}); err != nil {
		t.Fatal(err)
	}
	const name = "HeapPublisherTest"
	if err := machine.RegisterClass(Class{
		Name: name, IsTest: true, APIVersion: api,
		Methods: map[string]Method{
			"deliver": {IsStatic: true, APIVersion: api, ReturnType: "Integer", Program: compileHeapReviewProbe(t, api, "Test.getEventBus().deliver(); return 3;")},
			"run": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: compileHeapReviewProbe(t, api, `
Test.startTest();
System.assertEquals(true, EventBus.publish(new HeapPulse__e()).isSuccess());
`+delivery+"\nTest.stopTest();")},
		},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := machine.ExecuteTestInClass(compileHeapReviewProbe(t, api, "run();"), name)
	return heapDebugSample(t, result, err)
}

func checkLegacyHeapMapLiteral(t *testing.T, api, route string, want int) {
	t.Helper()
	measure := func(temp string) int {
		t.Helper()
		const legacyAPI = "61.0"
		machine := New(nil)
		if err := machine.RegisterClass(Class{
			Name: "HeapLegacy", APIVersion: legacyAPI,
			Methods: map[string]Method{
				"sample": {IsStatic: true, Access: "public", APIVersion: legacyAPI, ReturnType: "Integer",
					Params: []Param{{Name: "temp", Type: "Boolean"}},
					Program: compileHeapReviewProbe(t, legacyAPI, `
if (temp) { new Map<Integer,Integer>{1 => 2}.size(); }
return Limits.getHeapSize();
`)},
			},
		}); err != nil {
			t.Fatal(err)
		}
		body := compileHeapReviewProbe(t, api, `
Map<String,Integer> data = new Map<String,Integer>{'k'.repeat(10000) => HeapLegacy.sample(`+temp+`)};
Integer growth = data.values()[0];
System.assertEquals(1, data.size());
System.debug(growth);
`)
		if route == "anonymous" {
			result, err := machine.Execute(body)
			return heapDebugSample(t, result, err)
		}
		const name = "HeapCallerTest"
		machine.EnableTestContext()
		if err := machine.RegisterClass(Class{
			Name: name, IsTest: true, APIVersion: api,
			Methods: map[string]Method{"run": {IsStatic: true, APIVersion: api, ReturnType: "void", Program: body}},
		}); err != nil {
			t.Fatal(err)
		}
		result, err := machine.ExecuteTestInClass(compileHeapReviewProbe(t, api, "run();"), name)
		return heapDebugSample(t, result, err)
	}
	control, temporary := measure("false"), measure("true")
	if control < 10000 || temporary-control != want {
		t.Fatalf("caller key sample without legacy map = %d B, with legacy map = %d B, want difference %d B", control, temporary, want)
	}
}
