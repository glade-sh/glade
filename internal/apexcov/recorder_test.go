package apexcov

import "testing"

func TestRecorderIgnoresInvalidEvents(t *testing.T) {
	r := NewRecorder()
	r.CoverStatement("", 1, 1)
	r.CoverStatement("A.cls", 0, 1)
	r.CoverIteration("", 1, 1)
	r.CoverIteration("A.cls", -1, 1)
	r.CoverClassInit("", true)
	r.CoverProperty("", "p")
	r.CoverProperty("C", "")
	if len(r.files) != 0 || len(r.inits) != 0 || len(r.props) != 0 {
		t.Fatalf("invalid events were recorded: files=%d inits=%d props=%d", len(r.files), len(r.inits), len(r.props))
	}
}

func TestRecorderRecordsAndDeduplicatesEvents(t *testing.T) {
	r := NewRecorder()
	r.CoverStatement("A.cls", 3, 5)
	r.CoverStatement("A.cls", 3, 5)
	r.CoverStatement("B.cls", 1, 1)
	r.CoverStatement("A.cls", 4, 1)
	r.CoverIteration("A.cls", 3, 5)
	r.CoverClassInit("Outer.Inner", true)
	r.CoverClassInit("OUTER.inner", true)
	r.CoverClassInit("Outer.Inner", false)
	r.CoverProperty("Cls", "Prop")
	r.CoverProperty("CLS", "prop")
	if got := len(r.files["A.cls"].at); got != 2 {
		t.Errorf("A.cls statements = %d", got)
	}
	if got := len(r.files["A.cls"].iter); got != 1 {
		t.Errorf("A.cls iterations = %d", got)
	}
	if len(r.files["B.cls"].at) != 1 {
		t.Errorf("B.cls statements = %d", len(r.files["B.cls"].at))
	}
	if len(r.inits) != 2 || len(r.props) != 1 {
		t.Errorf("inits=%d props=%d", len(r.inits), len(r.props))
	}
	if _, ok := r.props["cls#prop"]; !ok {
		t.Errorf("property key = %v", r.props)
	}
}

func TestRecorderMerge(t *testing.T) {
	a := NewRecorder()
	a.CoverStatement("A.cls", 1, 1)
	b := NewRecorder()
	b.CoverStatement("A.cls", 2, 1)
	b.CoverStatement("B.cls", 5, 2)
	b.CoverIteration("A.cls", 2, 1)
	b.CoverClassInit("C", true)
	b.CoverProperty("C", "p")
	a.Merge(nil)
	a.Merge(b)
	if len(a.files["A.cls"].at) != 2 || len(a.files["B.cls"].at) != 1 || len(a.files["A.cls"].iter) != 1 {
		t.Fatalf("merged files = %+v", a.files)
	}
	if len(a.inits) != 1 || len(a.props) != 1 {
		t.Fatalf("merged inits=%d props=%d", len(a.inits), len(a.props))
	}
	if len(b.files["A.cls"].at) != 1 {
		t.Fatal("merge must not modify the source recorder")
	}
}

func TestNewProjectIndexesComponentsByFile(t *testing.T) {
	first := &Component{Name: "A", Kind: KindClass, File: "A.cls"}
	second := &Component{Name: "T", Kind: KindTrigger, File: "T.trigger"}
	p := NewProject([]*Component{first, second})
	if len(p.Components) != 2 || p.byFile["A.cls"] != first || p.byFile["T.trigger"] != second {
		t.Fatalf("project = %+v", p)
	}
	if len(p.byClass) != 0 {
		t.Fatalf("components without plans must not index classes: %v", p.byClass)
	}
	if _, ok := p.class("a", NewRecorder()); ok {
		t.Fatal("unknown classes must not resolve")
	}
}

// A projected trigger body has no class initialization of its own.
func TestTriggerMemberCoverageKeepsSameNamedClass(t *testing.T) {
	class := &Component{Name: "Stamp", Kind: KindClass, File: "Stamp.cls"}
	trigger := &Component{Name: "Stamp", Kind: KindTrigger, File: "Stamp.trigger"}
	class.Plan = NewPlan(class.File, "public class Stamp { Integer count = 1; }")
	trigger.Plan = NewPlan(trigger.File, `trigger Stamp on Account (before insert) {
		class Counter { Integer count = 1; }
		new Counter();
	}`)
	project := NewProject([]*Component{class, trigger})
	recorder := NewRecorder()
	for name, want := range map[string]*Component{"stamp": class, "stamp.counter": trigger} {
		ref, ok := project.class(name, recorder)
		if !ok || ref.component != want {
			t.Errorf("%s: want %s, got %+v", name, want.File, ref)
		}
	}
}
