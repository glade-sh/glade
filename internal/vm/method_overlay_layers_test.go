package vm

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// overlayModel is the copy-everything reference for the layered overlay: each
// clone owns full copies of the three method tables.
type overlayModel struct {
	methods   map[string]Method
	overloads map[string][]Method
	folded    map[string][]Method
}

func (m *overlayModel) clone() *overlayModel {
	out := &overlayModel{methods: map[string]Method{}, overloads: map[string][]Method{}, folded: map[string][]Method{}}
	for name, method := range m.methods {
		out.methods[name] = method
	}
	for name, list := range m.overloads {
		out.overloads[name] = append([]Method(nil), list...)
	}
	for name, list := range m.folded {
		out.folded[name] = append([]Method(nil), list...)
	}
	return out
}

func (m *overlayModel) register(method Method) {
	m.methods[method.Name] = method
	m.overloads[method.Name] = append(m.overloads[method.Name], method)
	foldedName := strings.ToLower(method.Name)
	m.folded[foldedName] = append(m.folded[foldedName], method)
}

func overlayMethodKeys(methods []Method) []string {
	out := make([]string, 0, len(methods))
	for _, method := range methods {
		out = append(out, fmt.Sprintf("%s/%d", method.Name, method.Line))
	}
	return out
}

func checkOverlayAgainstModel(t *testing.T, label string, machine *VM, model *overlayModel, names []string) {
	t.Helper()
	for _, name := range names {
		got, ok := machine.registeredMethod(name)
		want, wantOK := model.methods[name]
		if ok != wantOK || (ok && (got.Name != want.Name || got.Line != want.Line)) {
			t.Fatalf("%s: registeredMethod(%q) = %s/%d %t, want %s/%d %t", label, name, got.Name, got.Line, ok, want.Name, want.Line, wantOK)
		}
		if got, want := overlayMethodKeys(machine.registeredOverloads(name)), overlayMethodKeys(model.overloads[name]); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: registeredOverloads(%q) = %v, want %v", label, name, got, want)
		}
		foldedName := strings.ToLower(name)
		if got, want := overlayMethodKeys(machine.registeredFolded(foldedName)), overlayMethodKeys(model.folded[foldedName]); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: registeredFolded(%q) = %v, want %v", label, foldedName, got, want)
		}
	}
	var visited []string
	machine.RangeRegisteredMethods(func(method Method) {
		visited = append(visited, fmt.Sprintf("%s/%d", method.Name, method.Line))
	})
	sort.Strings(visited)
	want := make([]string, 0, len(model.methods))
	for _, method := range model.methods {
		want = append(want, fmt.Sprintf("%s/%d", method.Name, method.Line))
	}
	sort.Strings(want)
	if !reflect.DeepEqual(visited, want) {
		t.Fatalf("%s: RangeRegisteredMethods = %v, want %v", label, visited, want)
	}
}

// A tree of clones that register and shadow methods at every level reads the
// same tables as full copies would, before and after the tables are owned.
func TestMethodOverlayLayersMatchCopiedTables(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	names := []string{"Base.run", "base.RUN", "A.one", "a.ONE", "B.two", "C.three", "D.four", "E.five"}
	template := New(nil)
	model := &overlayModel{methods: map[string]Method{}, overloads: map[string][]Method{}, folded: map[string][]Method{}}
	line := 0
	register := func(machine *VM, reference *overlayModel) {
		line++
		method := Method{Name: names[rng.Intn(len(names))], ClassName: "C", IsStatic: true, Line: line}
		if err := machine.RegisterMethod(method); err != nil {
			t.Fatal(err)
		}
		reference.register(method)
	}
	register(template, model)
	register(template, model)

	type node struct {
		machine *VM
		model   *overlayModel
	}
	nodes := []node{{template, model}}
	for step := 0; step < 400; step++ {
		pick := nodes[rng.Intn(len(nodes))]
		switch rng.Intn(3) {
		case 0:
			nodes = append(nodes, node{pick.machine.CloneRuntime(nil), pick.model.clone()})
		default:
			register(pick.machine, pick.model)
		}
		if step%20 == 0 {
			for i, n := range nodes {
				checkOverlayAgainstModel(t, fmt.Sprintf("step %d node %d", step, i), n.machine, n.model, names)
			}
		}
	}
	for i, n := range nodes {
		checkOverlayAgainstModel(t, fmt.Sprintf("final node %d", i), n.machine, n.model, names)
	}
	for i, n := range nodes {
		n.machine.ensureRuntimeArtifactsOwned()
		if n.machine.methodOverlay != nil {
			t.Fatalf("node %d kept an overlay after owning its tables", i)
		}
		if len(n.machine.Methods) != len(n.model.methods) {
			t.Fatalf("node %d owns %d methods, want %d", i, len(n.machine.Methods), len(n.model.methods))
		}
		for name, want := range n.model.overloads {
			if got := overlayMethodKeys(n.machine.MethodOverloads[name]); !reflect.DeepEqual(got, overlayMethodKeys(want)) {
				t.Fatalf("node %d owned overloads %q = %v, want %v", i, name, got, overlayMethodKeys(want))
			}
		}
		for name, want := range n.model.folded {
			if got := overlayMethodKeys(n.machine.MethodFolded[name]); !reflect.DeepEqual(got, overlayMethodKeys(want)) {
				t.Fatalf("node %d owned folded %q = %v, want %v", i, name, got, overlayMethodKeys(want))
			}
		}
		checkOverlayAgainstModel(t, fmt.Sprintf("owned node %d", i), n.machine, n.model, names)
	}
}

// A long clone-then-register chain keeps lookups bounded: the chain merges
// once it reaches methodOverlayMaxDepth, and every level stays readable.
func TestMethodOverlayChainDepthIsBounded(t *testing.T) {
	template := New(nil)
	if err := template.RegisterMethod(Method{Name: "Base.run", ClassName: "Base", IsStatic: true}); err != nil {
		t.Fatal(err)
	}
	machine := template.CloneRuntime(nil)
	var names []string
	for i := 0; i < 4*methodOverlayMaxDepth; i++ {
		name := fmt.Sprintf("Step%d.run", i)
		names = append(names, name)
		if err := machine.RegisterMethod(Method{Name: name, ClassName: "Step", IsStatic: true}); err != nil {
			t.Fatal(err)
		}
		machine = machine.CloneRuntime(nil)
		depth := 0
		for layer := machine.methodOverlay.parent; layer != nil; layer = layer.parent {
			depth++
		}
		if depth > methodOverlayMaxDepth {
			t.Fatalf("overlay chain depth = %d after %d clones, want at most %d", depth, i+1, methodOverlayMaxDepth)
		}
		for _, registered := range names {
			if _, ok := machine.registeredMethod(registered); !ok {
				t.Fatalf("clone %d lost %s", i, registered)
			}
		}
	}
}

// Registering on a clone must not copy the source overlay: the cost of one
// registration is the same for a source overlay of 4 and of 4000 methods.
func TestMethodOverlayCloneRegistrationCostIndependentOfOverlaySize(t *testing.T) {
	measure := func(n int) float64 {
		source := overlayCloneSource(t, n)
		const runs = 20
		clones := make([]*VM, runs+1)
		for i := range clones {
			clones[i] = source.CloneRuntime(nil)
		}
		next := 0
		return testing.AllocsPerRun(runs, func() {
			machine := clones[next]
			next++
			if err := machine.RegisterMethod(Method{Name: "Late.run", ClassName: "Late", IsStatic: true}); err != nil {
				t.Fatal(err)
			}
		})
	}
	small, large := measure(4), measure(4000)
	if large > small || large > 16 {
		t.Fatalf("clone registration allocs = %.0f (4000 methods), %.0f (4 methods); want no growth and at most 16", large, small)
	}
}
