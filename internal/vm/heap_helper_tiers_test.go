package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

// helperReadings runs a test three times that measures around paint of a class,
// in the interpreter and in the bound tier. The second and third run use what
// the bound body has learned.
func helperReadings(t *testing.T, helperAPI, owner, helper string) (plain, bound [3]int) {
	t.Helper()
	// The check of a kept answer asks the interpreter, which counts for both.
	defer func(verify bool) { typeContextVerify = verify }(typeContextVerify)
	typeContextVerify = false
	compile := func(source, api string) ir.Program {
		t.Helper()
		p, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	static := func(api, returns, source string) Method {
		return Method{IsStatic: true, APIVersion: api, ReturnType: returns, Program: compile(source, api)}
	}
	read := func(tier bool) (sizes [3]int) {
		defer SetBoundTier(tier)()
		m := New(nil)
		m.SetTraceEnabled(false)
		m.SetOrg(strictHeapChildLoopOrg(t))
		m.SetLimitMode(LimitModeStrict)
		m.EnableTestContext()
		paint := static(helperAPI, "Integer", helper)
		for _, class := range []Class{
			{Name: "Shade", APIVersion: helperAPI, EnumValues: []string{"DARK", "PALE"}},
			{Name: "Painter", APIVersion: helperAPI, Methods: map[string]Method{"paint": paint}},
			{Name: "PaintException", APIVersion: helperAPI, SuperClass: "Exception"},
			{Name: "Meter", APIVersion: helperAPI, Methods: map[string]Method{"read": static(helperAPI, "Integer", "return Limits.getHeapSize();")}},
			{Name: "PainterTest", IsTest: true, APIVersion: "68.0", savedClassHeap: savedClassHeap{SavedLineBytes: 1}, Methods: map[string]Method{
				"paint":   paint,
				"measure": static("68.0", "void", "Integer before = Limits.getHeapSize(); Integer inside = "+owner+".paint(); Integer after = Limits.getHeapSize(); System.debug((inside == null ? after : inside) - before);"),
			}},
		} {
			if err := m.RegisterClass(class); err != nil {
				t.Fatal(err)
			}
		}
		for i := range sizes {
			m.ResetLimits()
			result, err := m.ExecuteTestInClass(compile("measure();", "68.0"), "PainterTest")
			sizes[i] = heapDebugSample(t, result, err)
		}
		ran := false
		for _, ctx := range m.typeContexts {
			for _, unit := range ctx.units {
				ran = ran || unit.reason == ""
			}
		}
		if ran != tier {
			t.Fatalf("the helper has a bound body: %t, want %t", ran, tier)
		}
		return sizes
	}
	return read(false), read(true)
}

// The first use of an enum loads its constants, in every test and also in a
// helper that was saved with another API version than the test.
func TestEnumLoadInHelperIsTheSameInBothTiers(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		plain, bound := helperReadings(t, api, "Painter", "Object used = Shade.DARK; return null;")
		none, _ := helperReadings(t, api, "Painter", "Object used = null; return null;")
		if plain != bound || plain[0] != plain[2] || plain[0] != none[0]+40 {
			t.Errorf("helper at %s: interpreter %v, bound %v, without the enum %v", api, plain, bound, none)
		}
	}
}

// The rows of heap_object_lifetime hold a caught exception in the frame that
// reads the heap. For a frame between the test and the reading there is no row,
// so nothing of it is kept.
func TestCaughtExceptionOfARelayIsNotKept(t *testing.T) {
	for _, body := range []string{
		"try { Integer none = 0; Integer x = 1 / none; } catch (Exception e) { }",
		"try { throw new PaintException('t0'); } catch (Exception e) { }",
	} {
		plain, bound := helperReadings(t, "68.0", "PainterTest", body+" return Meter.read();")
		if plain != bound || plain[0] != plain[2] {
			t.Errorf("%s: interpreter %v, bound %v", body, plain, bound)
		}
	}
}
