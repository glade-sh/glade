package vm

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"sort"
	"sync"
	"sync/atomic"
)

// GLADE_BOUND_STATS counts what ran in which tier, and what bound bodies still
// left to the interpreter. GLADE_BOUND_REPORT writes it to a file per method.

var (
	boundReportPath = os.Getenv("GLADE_BOUND_REPORT")
	boundStatsOn    = os.Getenv("GLADE_BOUND_STATS") != "" || boundReportPath != ""
)

// boundReport holds what GLADE_BOUND_REPORT writes: every bound unit, and the
// runs each method name was refused, by reason.
var boundReport struct {
	units   sync.Map // *bunit -> true
	refused sync.Map // boundRefusal -> *atomic.Int64
}

type boundRefusal struct{ method, why string }

func boundRefused(of *Method, why string) {
	method := of.Name
	if len(of.Program.Instructions) != 0 {
		boundStays.Store(&of.Program.Instructions[0], why)
	}
	countBound(&boundStats.refused, why, 1)
	if boundReportPath != "" {
		count, _ := boundReport.refused.LoadOrStore(boundRefusal{method, why}, new(atomic.Int64))
		count.(*atomic.Int64).Add(1)
	}
}

var boundStats struct {
	bound, interpreted atomic.Int64
	sync.Mutex
	bridges map[string]int64
	refused map[string]int64
	calls   map[string]int64 // of bound bodies to Apex methods, by how they were made
	stayed  map[string]int64 // statements the interpreter ran, by why
}

// boundStays names why a body stays in the interpreter, by its first statement.
var boundStays sync.Map

// countInterpreted counts a statement of the interpreter.
func (vm *VM) countInterpreted() {
	boundStats.interpreted.Add(1)
	why := "handed over by a bound body"
	if body := vm.currentMethod.Program.Instructions; len(body) == 0 {
		why = "no method"
	} else if stays, ok := boundStays.Load(&body[0]); ok {
		why = stays.(string)
	}
	countBound(&boundStats.stayed, why, 1)
}

var boundStatsNames = os.Getenv("GLADE_BOUND_STATS") == "names"

// CountBoundStatements counts statements by the tier that ran them, for tests
// and for GLADE_BOUND_STATS.
func CountBoundStatements() (counts func() (bound, interpreted int64), restore func()) {
	previous := boundStatsOn
	boundStatsOn = true
	bound, interpreted := boundStats.bound.Load(), boundStats.interpreted.Load()
	counts = func() (int64, int64) {
		return boundStats.bound.Load() - bound, boundStats.interpreted.Load() - interpreted
	}
	return counts, func() { boundStatsOn = previous }
}

// BoundRefusals returns, for a test, how often a body was kept from the tier
// and why.
func BoundRefusals() map[string]int64 {
	boundStats.Lock()
	defer boundStats.Unlock()
	return maps.Clone(boundStats.refused)
}

// BoundCalls returns, for a test, how bound bodies made their calls.
func BoundCalls() map[string]int64 {
	boundStats.Lock()
	defer boundStats.Unlock()
	return maps.Clone(boundStats.calls)
}

func countBound(counts *map[string]int64, what string, n int64) {
	boundStats.Lock()
	if *counts == nil {
		*counts = make(map[string]int64)
	}
	(*counts)[what] += n
	boundStats.Unlock()
}

// bridged counts what still goes through the interpreter.
func (f *bframe) bridged(what string) {
	if boundStatsOn {
		countBound(&boundStats.bridges, what, 1)
		if boundReportPath != "" {
			if _, known := f.unit.met.Load(what); !known {
				f.unit.met.Store(what, true)
			}
		}
	}
}

// missedName says why a name went to the interpreter, without a source name.
func (f *bframe) missedName(s *bstatic, constant *benum, root *Value, links []blink, fields []string) string {
	vm := f.vm
	if s != nil {
		return "static, " + vm.missedStatic(s)
	}
	if constant != nil {
		return "enum of a class not loaded"
	}
	if root.Kind == "" {
		return "static method, not kept"
	}
	v := root
	for i := range links {
		next := links[i].read(f, v, fields[i])
		if next == nil {
			return links[i].missed(vm, v)
		}
		v = next
	}
	return "readable"
}

func (vm *VM) missedStatic(s *bstatic) string {
	class, ok := vm.lookupClassRaw(s.owner)
	switch {
	case !ok || class.lazy != nil:
		return "class not built"
	case vm.staticInitState[s.owner] != staticInitDone:
		return "class not initialized"
	case class.StaticFields[s.key].Value.Kind == "":
		return "no value"
	}
	return "shared until it is read"
}

func (l *blink) missed(vm *VM, v *Value) string {
	at := l.at(v)
	switch {
	case v.Kind != ValueObject || !v.classInstance:
		return "field of " + vm.valueClass(v)
	case at == nil && l.learned.full():
		return "field of too many classes"
	case at == nil:
		return "field not learned yet"
	case at.none:
		return "field with " + at.name
	}
	return "field without a value"
}

func (f *bframe) missedStore(s *bstatic, target bref, links []blink, fields []string, stored *Value) string {
	if s != nil {
		return "static, " + f.vm.missedStatic(s)
	}
	if target == nil {
		return "no target"
	}
	v := target(f)
	last := len(links) - 1
	for i := 0; v != nil && i < last; i++ {
		next := links[i].read(f, v, fields[i])
		if next == nil {
			return links[i].missed(f.vm, v)
		}
		v = next
	}
	if v == nil {
		return "no this"
	}
	if at := links[last].at(v); at != nil && !at.none {
		switch {
		case !at.writable:
			return "field not writable"
		case at.final:
			return "final field"
		case stored.Ref != 0:
			return "same collection again"
		}
		return "value that does not fit"
	}
	return links[last].missed(f.vm, v)
}

// valueClass says what kind of value a construct went to the interpreter for.
// It names no source type.
func (vm *VM) valueClass(v *Value) string {
	switch {
	case v.Kind != ValueObject:
		return string(v.Kind)
	case v.classInstance:
		return "class instance"
	case vm.isSObjectLikeType(v.Type):
		return "sobject"
	}
	return "platform object"
}

// bridgedName adds the source's own name when GLADE_BOUND_STATS=names. The
// report keeps the kind alone.
func (f *bframe) bridgedName(what, name string) {
	if boundStatsOn {
		f.bridged(what)
		if boundStatsNames {
			countBound(&boundStats.bridges, what+" "+f.unit.name+": "+name, 1)
		}
	}
}

// boundDump prints how many statements ran bound and what still used a bridge.
// Bridge names are source names, so they need GLADE_BOUND_STATS=names.
func boundDump() {
	if !boundStatsOn {
		return
	}
	writeBoundReport()
	print := func(title string, counts map[string]int64, limit int) {
		names := make([]string, 0, len(counts))
		for name := range counts {
			names = append(names, name)
		}
		sort.Slice(names, func(i, j int) bool { return counts[names[i]] > counts[names[j]] })
		fmt.Fprintf(os.Stderr, "== %s (%d)\n", title, len(names))
		for i, name := range names {
			if i == limit {
				break
			}
			fmt.Fprintf(os.Stderr, "%12d %s\n", counts[name], name)
		}
	}
	fmt.Fprintf(os.Stderr, "== statements bound %d interpreted %d\n", boundStats.bound.Load(), boundStats.interpreted.Load())
	print("statements of the interpreter, by why", boundStats.stayed, 60)
	print("calls", boundStats.calls, 40)
	print("refused, by runs", boundStats.refused, 60)
	print("bridges", boundStats.bridges, 160)
}

// writeBoundReport writes one JSON line per unit and per refusal. It holds
// method names, so it stays where the sources are.
func writeBoundReport() {
	if boundReportPath == "" {
		return
	}
	file, err := os.Create(boundReportPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "GLADE_BOUND_REPORT:", err)
		return
	}
	defer file.Close()
	out := json.NewEncoder(file)
	boundReport.units.Range(func(key, _ any) bool {
		unit := key.(*bunit)
		var sites, met []string
		for site := range unit.sites {
			sites = append(sites, site)
		}
		unit.met.Range(func(what, _ any) bool {
			met = append(met, what.(string))
			return true
		})
		sort.Strings(sites)
		sort.Strings(met)
		_ = out.Encode(map[string]any{"method": unit.name, "reason": unit.reason, "sites": sites, "met": met, "runs": unit.runs.Load()})
		return true
	})
	boundReport.refused.Range(func(key, count any) bool {
		refusal := key.(boundRefusal)
		_ = out.Encode(map[string]any{"method": refusal.method, "refused": refusal.why, "runs": count.(*atomic.Int64).Load()})
		return true
	})
}
