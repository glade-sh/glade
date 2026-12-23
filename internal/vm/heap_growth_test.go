package vm_test

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const heapBoundProject = "testdata/heap_bound/project"

func heapBoundIndex(t testing.TB) typesys.Index {
	t.Helper()
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	p, err := project.Load(heapBoundProject)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, s)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("project diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	return index
}

func heapBoundFixture(t testing.TB) *heapReceiverFixture {
	t.Helper()
	index := heapBoundIndex(t)
	org := apextest.OrgFromIndex(index)
	org.APIVersion = "67.0"
	return &heapReceiverFixture{index: index, org: org}
}

// The strict heap check may measure what the frame can reach a fixed number
// of times in a loop, not once per pass: a walk per statement beside a growing
// heap is quadratic, and one public test took two minutes instead of a second.
// The loops cover receivers that are only known at dispatch (an implicit
// field, a static of another class), platform calls that write nothing, and a
// static graph written on every pass. The counts do not depend on the host.
func TestStrictHeapLoopsDoNotMeasurePerPass(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	for _, shape := range []string{
		"implicitFields", "otherClassStatics", "staticMapWrites", "describeReads", "immutableReceivers",
		"recordReads", "keySetUpdates", "platformReceiver", "helperFrames",
	} {
		few, many := heapGrowthMeasured(t, fixture, shape, 40), heapGrowthMeasured(t, fixture, shape, 640)
		if many > few+2 {
			t.Errorf("%s: 40 passes measured the heap %d times, 640 passes %d times", shape, few, many)
		}
	}
}

// heapGrowthMeasured runs one loop of HeapGrowthShapes and returns how often
// strict mode measured the heap.
func heapGrowthMeasured(t *testing.T, fixture *heapReceiverFixture, shape string, passes int) int {
	t.Helper()
	machine := vm.New(nil)
	org := fixture.org.CloneRuntimeForApexTest()
	machine.SetOrg(&org)
	if err := apextest.RegisterProjectRuntime(machine, fixture.index); err != nil {
		t.Fatal(err)
	}
	machine.SetLimitMode(vm.LimitModeStrict)
	source := fmt.Sprintf("HeapGrowthShapes shapes = new HeapGrowthShapes().fill(200); Integer total = shapes.%s(%d);", shape, passes)
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatalf("%s: %v", shape, err)
	}
	return machine.HeapMeasuredForTest()
}

// A logging helper that reads Limits.getHeapSize() on every call must not put
// the statements between its calls back on the exact path. A loop that reads
// the heap for every row keeps the account it reads from.
func TestStrictHeapOccasionalReadsDoNotMeasurePerStatement(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(false, false)()
	fixture := heapBoundFixture(t)
	for _, shape := range []string{"occasionalReads", "readsPerRow"} {
		few, many := heapGrowthMeasured(t, fixture, shape, 40), heapGrowthMeasured(t, fixture, shape, 640)
		if perPass := float64(many-few) / 600; perPass > 1.5 {
			t.Errorf("%s: %.1f measurements for every pass", shape, perPass)
		}
	}
}
