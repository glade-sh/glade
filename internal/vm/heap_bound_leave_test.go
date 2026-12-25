package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// The figure of a skipped statement check is worked out for a caller that reads
// it, and near the point where a text could go over the native limit. Far below
// that point the bound answers for it. A cap that a caller set is never compared
// with the length of a text, so there nothing asks for the figure.
func TestSkippedHeapFigureIsLeftOutOnlyFarFromTheLimit(t *testing.T) {
	defer SetHeapFullWalkVerification(false, false)()
	for _, c := range []struct {
		name           string
		estimate       int
		unread, capped bool
		source         string // the code of the running test class
		method         string // the code of a test method of that class
		wantWorkedOut  bool
	}{
		{name: "read", estimate: 5_000, wantWorkedOut: true},
		{name: "unread", estimate: 5_000, unread: true},
		{name: "unread, the last bound that is far", estimate: heapFarBelowEdge, unread: true},
		{name: "unread, near the limit", estimate: heapFarBelowEdge + 1, unread: true, wantWorkedOut: true},
		{name: "unread, a cap of the caller", estimate: heapFarBelowEdge + 1, unread: true, capped: true},
		{name: "unread, a test class without repeat", estimate: 5_000, unread: true, source: "text = text + 'x';"},
		{name: "unread, a test class that repeats", estimate: 5_000, unread: true, source: "text = text.Repeat(2);", wantWorkedOut: true},
		{name: "unread, a test method that repeats", estimate: 5_000, unread: true, source: "return 1;", method: "text = 'x'.REPEAT(2);", wantWorkedOut: true},
		{name: "unread, a test method without repeat", estimate: 5_000, unread: true, source: "return 1;", method: "text = 'x';"},
	} {
		machine := New(nil)
		machine.SetLimitMode(LimitModeStrict)
		if c.capped {
			caps, _ := LimitCapsForProfile("default")
			caps.HeapSize = 60_000_000
			machine.SetLimitCaps(caps)
		}
		if c.unread {
			machine.IgnoreFinalHeapSize(Method{Program: ir.Program{Source: c.method}})
		}
		if c.source != "" {
			class := Class{Name: "Case", APIVersion: "67.0", Methods: map[string]Method{"build": {IsStatic: true, Program: ir.Program{Source: c.source}}}}
			if err := machine.RegisterClass(class); err != nil {
				t.Fatal(err)
			}
			machine.testExecutionEntry = &testExecutionEntry{heapClass: "Case", className: "Case"}
		}
		machine.Globals["text"] = String("0123456789")
		machine.hb.pending, machine.hb.estimate, machine.hb.scope = true, c.estimate, machine.Globals
		machine.heapBoundLeave()
		if machine.hb.pending || machine.hb.scope != nil {
			t.Errorf("%s: the figure is still asked for", c.name)
		}
		if got := machine.limits.HeapSize; c.wantWorkedOut != (got < 5_000) || !c.wantWorkedOut && got != c.estimate {
			t.Errorf("%s: figure %d with a bound of %d, worked out: want %t", c.name, got, c.estimate, c.wantWorkedOut)
		}
	}
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		for _, entry := range []*testExecutionEntry{nil, {heapClass: "Case", className: "Case"}, {heapClass: "Case", className: "Case", depth: -1}} {
			machine := New(nil)
			machine.anonymousEntry, machine.testExecutionEntry, machine.currentClass = entry == nil, entry, "Case"
			machine.currentMethod = Method{APIVersion: api}
			// A text has at most ten million characters of three bytes.
			if edge := min(anonymousHeapThreshold, machine.heapEnforcementThreshold()); heapFarBelowEdge+3*apexStringAllocationLimit > edge {
				t.Errorf("API %s, entry %+v: a text on top of %d reaches %d", api, entry, heapFarBelowEdge, edge)
			}
		}
	}
}

func TestTestClassNamesRepeatInAnyMember(t *testing.T) {
	named, other := Method{Program: ir.Program{Source: "return 'x'.repeat(3);"}}, Method{Program: ir.Program{Source: "return 'x';"}}
	for name, class := range map[string]Class{
		"method":               {Methods: map[string]Method{"a": other, "b": named}},
		"constructor":          {Constructors: []Method{other, named}},
		"static initializer":   {StaticInitializers: []Method{named}},
		"instance initializer": {InstanceInitializers: []Method{other, named}},
		"getter":               {Fields: map[string]Field{"a": {Getter: &named}}},
		"static setter":        {StaticFields: map[string]Field{"a": {Getter: &other, Setter: &named}}},
	} {
		if !classNamesRepeat(class) {
			t.Errorf("repeat in a %s was not found", name)
		}
	}
	if classNamesRepeat(Class{Methods: map[string]Method{"a": other}, Constructors: []Method{other}, StaticFields: map[string]Field{"a": {Getter: &other}}}) {
		t.Error("repeat was found where nobody names it")
	}
}

// The check that adds the source of a repeated text to its result runs only in
// the code of the running test class. testClassRepeats relies on that: it looks
// at no other class.
func TestRepeatedTextIsCheckedOnlyInTheTestClass(t *testing.T) {
	for _, c := range []struct {
		name, class string
		job         string
		trigger     bool
		want        bool
	}{
		{name: "helper of the test class", class: "CaseTest", want: true},
		{name: "helper spelled in another case", class: "casetest", want: true},
		{name: "helper class", class: "Helper"},
		{name: "inner class of the test class", class: "CaseTest.Inner"},
		{name: "trigger", class: "", trigger: true},
		{name: "job of the test class", class: "CaseTest", job: "Queueable"},
	} {
		machine := New(nil)
		machine.SetLimitMode(LimitModeStrict)
		machine.testExecutionEntry = &testExecutionEntry{heapClass: "CaseTest", className: "CaseTest", depth: 1}
		machine.callStack = make([]callFrame, 2)
		machine.currentMethod = Method{ClassName: c.class, APIVersion: "67.0"}
		machine.currentAsyncKind, machine.currentTrigger = c.job, c.trigger
		if got := machine.inUnsampledSavedHeapHelper(); got != c.want {
			t.Errorf("%s: repeated texts checked %t, want %t", c.name, got, c.want)
		}
	}
}
