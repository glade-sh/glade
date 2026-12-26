package apextest

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Generated programs over many holders of a few collections, against a small
// model: a collection is one object, an assignment copies the reference, and
// only new and clone make another. A holder is a local, a static, a field, a
// property, a map value or a list element, declared as the type, as Object or as
// Iterable. After every statement a row lists the content of each holder and how
// many pairs of them are the same object.
//
// NATIVE internal/apextest/testdata/conformance/one_collection_many_holders/org.tsv istest 45.0, 50.0, 62.0, 67.0, 68.0

// modelCollection is a collection of the model. The kind says which part is used.
type modelCollection struct {
	list []int
	set  []int // in order of insertion, compared sorted
	keys []int
	vals map[int]int
}

type modelRecord struct {
	f, any, it, p *modelCollection
	next          *modelRecord
}

type holderWorld struct {
	r     *rand.Rand
	kind  string // List, Set, Map
	keyed bool   // elements and keys are objects of HolderKey
	out   strings.Builder
	want  []string
	sa    *modelCollection
	sb    *modelCollection
	so    *modelCollection
	la    *modelCollection
	lb    *modelCollection
	lo    *modelCollection
	ra    *modelRecord
	rb    *modelRecord
	keep  *modelRecord // a record held by a static
	byKey map[string]*modelCollection
	outer []*modelCollection
	objs  []*modelCollection
	n     int
}

func (w *holderWorld) typ() string {
	t := map[string]string{"List": "List<Integer>", "Set": "Set<Integer>", "Map": "Map<Integer, Integer>"}[w.kind]
	if w.keyed {
		t = strings.ReplaceAll(t, "Integer", "HolderKey")
	}
	return t
}

// el is an element or key: a number, or an object that equals another of its number.
func (w *holderWorld) el(n int) string {
	if w.keyed {
		return fmt.Sprintf("new HolderKey(%d)", n)
	}
	return strconv.Itoa(n)
}

func (w *holderWorld) line(format string, args ...any) {
	fmt.Fprintf(&w.out, "        "+format+"\n", args...)
}

// holderPlace is one holder: how Apex reads and writes it, and its value in the model.
type holderPlace struct {
	read  string // an expression of the concrete type
	write string // assignment with %s; empty when it can not be assigned
	get   func() *modelCollection
	set   func(*modelCollection)
}

func (w *holderWorld) places() []holderPlace {
	t := w.typ()
	c := func(e string) string { return "((" + t + ") " + e + ")" }
	recs := []struct {
		name string
		rec  *modelRecord
	}{{"ra", w.ra}, {"rb", w.rb}, {"Holders.keep", w.keep}, {"ra.next", w.ra.next}}
	out := []holderPlace{
		{"Holders.sa", "Holders.sa = %s;", func() *modelCollection { return w.sa }, func(x *modelCollection) { w.sa = x }},
		{"Holders.sb", "Holders.sb = %s;", func() *modelCollection { return w.sb }, func(x *modelCollection) { w.sb = x }},
		{c("Holders.so"), "Holders.so = %s;", func() *modelCollection { return w.so }, func(x *modelCollection) { w.so = x }},
		{"la", "la = %s;", func() *modelCollection { return w.la }, func(x *modelCollection) { w.la = x }},
		{"lb", "lb = %s;", func() *modelCollection { return w.lb }, func(x *modelCollection) { w.lb = x }},
		{c("lo"), "lo = %s;", func() *modelCollection { return w.lo }, func(x *modelCollection) { w.lo = x }},
		{"Holders.byKey.get('k')", "Holders.byKey.put('k', %s);", func() *modelCollection { return w.byKey["k"] }, func(x *modelCollection) { w.byKey["k"] = x }},
		{"byKey.get('q')", "byKey.put('q', %s);", func() *modelCollection { return w.byKey["q"] }, func(x *modelCollection) { w.byKey["q"] = x }},
		{"Holders.nested[0]", "Holders.nested[0] = %s;", func() *modelCollection { return w.outer[0] }, func(x *modelCollection) { w.outer[0] = x }},
		{"nested.get(1)", "nested.set(1, %s);", func() *modelCollection { return w.outer[1] }, func(x *modelCollection) { w.outer[1] = x }},
		{c("objs[0]"), "objs[0] = %s;", func() *modelCollection { return w.objs[0] }, func(x *modelCollection) { w.objs[0] = x }},
		{c("Holders.objs.get(1)"), "Holders.objs[1] = %s;", func() *modelCollection { return w.objs[1] }, func(x *modelCollection) { w.objs[1] = x }},
	}
	for _, it := range recs {
		name, rec := it.name, it.rec
		out = append(out,
			holderPlace{name + ".f", name + ".f = %s;", func() *modelCollection { return rec.f }, func(x *modelCollection) { rec.f = x }},
			holderPlace{c(name + ".o"), name + ".o = %s;", func() *modelCollection { return rec.any }, func(x *modelCollection) { rec.any = x }},
			holderPlace{name + ".p", name + ".p = %s;", func() *modelCollection { return rec.p }, func(x *modelCollection) { rec.p = x }})
		if w.kind == "List" {
			out = append(out, holderPlace{c(name + ".it"), name + ".it = %s;", func() *modelCollection { return rec.it }, func(x *modelCollection) { rec.it = x }})
		}
	}
	return out
}

func (w *holderWorld) fresh() (string, *modelCollection) {
	c := &modelCollection{}
	n := w.r.Intn(3)
	var parts []string
	for range n {
		w.n++
		if w.kind == "Map" {
			parts = append(parts, w.el(w.n)+" => "+w.el(w.n))
		} else {
			parts = append(parts, w.el(w.n))
		}
		c.add(w.kind, w.n)
	}
	if n == 0 {
		return "new " + w.typ() + "()", c
	}
	return "new " + w.typ() + "{ " + strings.Join(parts, ", ") + " }", c
}

func (c *modelCollection) add(kind string, n int) {
	switch kind {
	case "List":
		c.list = append(c.list, n)
	case "Set":
		if !slices.Contains(c.set, n) {
			c.set = append(c.set, n)
		}
	case "Map":
		if c.vals == nil {
			c.vals = map[int]int{}
		}
		if _, ok := c.vals[n]; !ok {
			c.keys = append(c.keys, n)
		}
		c.vals[n] = n
	}
}

func (c *modelCollection) copyOf() *modelCollection {
	out := &modelCollection{list: slices.Clone(c.list), set: slices.Clone(c.set), keys: slices.Clone(c.keys), vals: map[int]int{}}
	for k, v := range c.vals {
		out.vals[k] = v
	}
	return out
}

func (c *modelCollection) size() int { return len(c.list) + len(c.set) + len(c.keys) }

func (c *modelCollection) text(kind string) string {
	var parts []string
	switch kind {
	case "List":
		for _, n := range c.list {
			parts = append(parts, strconv.Itoa(n))
		}
	case "Set":
		s := slices.Clone(c.set)
		sort.Ints(s)
		for _, n := range s {
			parts = append(parts, strconv.Itoa(n))
		}
	case "Map":
		s := slices.Clone(c.keys)
		sort.Ints(s)
		for _, k := range s {
			parts = append(parts, strconv.Itoa(k)+"="+strconv.Itoa(c.vals[k]))
		}
	}
	return strings.Join(parts, " ")
}

func (c *modelCollection) removeAt(i int) {
	c.list = append(append([]int(nil), c.list[:i]...), c.list[i+1:]...)
}

func (c *modelCollection) drop(kind string, n int) {
	if i := slices.Index(c.set, n); kind == "Set" && i >= 0 {
		c.set = append(append([]int(nil), c.set[:i]...), c.set[i+1:]...)
	}
	if i := slices.Index(c.keys, n); kind == "Map" && i >= 0 {
		c.keys = append(append([]int(nil), c.keys[:i]...), c.keys[i+1:]...)
		delete(c.vals, n)
	}
}

func (w *holderWorld) mutate(read string, c *modelCollection) {
	w.n++
	n := w.n
	switch w.kind {
	case "List":
		switch w.r.Intn(9) {
		case 0:
			// Glade refuses an insert at the size of the list, also into an empty one.
			if c.size() > 0 {
				w.line("%s.add(0, %s);", read, w.el(n))
				c.list = append([]int{n}, c.list...)
				return
			}
			w.line("%s.add(%s);", read, w.el(n))
			c.add("List", n)
		case 1:
			if c.size() > 0 {
				w.line("%s.remove(0);", read)
				c.removeAt(0)
				return
			}
			w.line("%s.add(%s);", read, w.el(n))
			c.add("List", n)
		case 2:
			w.line("%s.clear();", read)
			c.list = nil
		case 3:
			if c.size() > 0 {
				i := w.r.Intn(c.size())
				w.line("%s[%d] = %s;", read, i, w.el(n))
				c.list[i] = n
				return
			}
			w.line("%s.add(%s);", read, w.el(n))
			c.add("List", n)
		case 4:
			if c.size() > 0 {
				i := w.r.Intn(c.size())
				w.line("%s.set(%d, %s);", read, i, w.el(n))
				c.list[i] = n
				return
			}
			w.line("%s.add(%s);", read, w.el(n))
			c.add("List", n)
		case 5:
			w.line("%s.sort();", read)
			sort.Ints(c.list)
		default:
			w.line("%s.add(%s);", read, w.el(n))
			c.add("List", n)
		}
	case "Set":
		switch w.r.Intn(6) {
		case 0:
			w.line("%s.clear();", read)
			c.set = nil
		case 1, 2:
			if c.size() > 0 {
				m := c.set[w.r.Intn(c.size())]
				w.line("%s.remove(%s);", read, w.el(m))
				c.drop("Set", m)
				return
			}
			fallthrough
		default:
			w.line("%s.add(%s);", read, w.el(n))
			c.add("Set", n)
		}
	case "Map":
		switch w.r.Intn(7) {
		case 0:
			w.line("%s.clear();", read)
			c.keys, c.vals = nil, nil
		case 1, 2:
			if c.size() > 0 {
				m := c.keys[w.r.Intn(c.size())]
				w.line("%s.remove(%s);", read, w.el(m))
				c.drop("Map", m)
				return
			}
			fallthrough
		case 3:
			if c.size() > 0 {
				m := c.keys[w.r.Intn(c.size())]
				w.line("%s.keySet().remove(%s);", read, w.el(m))
				c.drop("Map", m)
				return
			}
			fallthrough
		default:
			w.line("%s.put(%s, %s);", read, w.el(n), w.el(n))
			c.add("Map", n)
		}
	}
}

func (w *holderWorld) addAll(to, from *modelCollection) {
	other := from.copyOf()
	switch w.kind {
	case "List":
		to.list = append(to.list, other.list...)
	case "Set":
		for _, n := range other.set {
			to.add("Set", n)
		}
	case "Map":
		for _, k := range other.keys {
			if _, ok := to.vals[k]; !ok {
				to.keys = append(to.keys, k)
			}
			if to.vals == nil {
				to.vals = map[int]int{}
			}
			to.vals[k] = other.vals[k]
		}
	}
}

// step writes one statement and does the same to the model.
func (w *holderWorld) step() {
	ps := w.places()
	a, b := ps[w.r.Intn(len(ps))], ps[w.r.Intn(len(ps))]
	all := map[string]string{"List": "addAll", "Set": "addAll", "Map": "putAll"}[w.kind]
	w.n++
	n := w.n
	put := map[string]string{"List": "add(%s)", "Set": "add(%s)", "Map": "put(%[1]s, %[1]s)"}[w.kind]
	switch w.r.Intn(22) {
	case 0, 1, 2, 3, 4, 5: // another holder
		w.line(b.write, a.read)
		b.set(a.get())
	case 6:
		text, c := w.fresh()
		w.line(b.write, text)
		b.set(c)
	case 7:
		w.line(b.write, a.read+".clone()")
		b.set(a.get().copyOf())
	case 8:
		w.line(b.write, "new "+w.typ()+"("+a.read+")")
		b.set(a.get().copyOf())
	case 9, 10, 11:
		w.mutate(a.read, a.get())
	case 12:
		if a.get().size()+b.get().size() < 40 {
			w.line("%s.%s(%s);", a.read, all, b.read)
			w.addAll(a.get(), b.get())
		}
	case 13:
		w.line("Holders.mut%s(%s, %d);", w.kind, a.read, n)
		a.get().add(w.kind, n)
	case 14:
		w.line("Holders.viaStatic(%d);", n)
		w.sa.add(w.kind, n)
	case 15:
		w.line("Holders.viaObject(%d);", n)
		w.so.add(w.kind, n)
	case 16:
		w.line("Holders.swap(%s, %d);", a.read, n)
		a.get().add(w.kind, n)
	case 17:
		w.line("Holders.back(%s).%s;", a.read, fmt.Sprintf(put, w.el(n)))
		a.get().add(w.kind, n)
	case 18:
		w.line("try { Holders.thenThrow(%s, %d); } catch (Exception e) { Holders.sb = %s; }", a.read, n, a.read)
		a.get().add(w.kind, n)
		w.sb = a.get()
	case 19:
		w.line("rb = new HolderRecord(%s, rb); rb.addTo(%d);", a.read, n)
		c := a.get()
		w.rb = &modelRecord{f: c, any: c, it: c, p: c, next: w.rb}
		c.add(w.kind, n)
	case 20:
		switch w.r.Intn(4) {
		case 0:
			w.line("Holders.keep = rb;")
			w.keep = w.rb
		case 1:
			w.line("rb = ra;")
			w.rb = w.ra
		case 2:
			w.line("Holders.store(ra, %s, %d);", a.read, n)
			w.ra.f = a.get()
			w.ra.f.add(w.kind, n)
		default:
			w.line("ra.next = Holders.keep.copyRec();")
			w.ra.next = &modelRecord{f: w.keep.f, any: w.keep.any, it: w.keep.it, p: w.keep.p, next: w.keep.next}
		}
	case 21:
		if w.kind == "List" && a.get() != b.get() && a.get().size()+b.get().size() < 40 {
			w.line("for (%s i : %s) { Holders.mutList(%s, %s); }", map[bool]string{false: "Integer", true: "HolderKey"}[w.keyed], a.read, b.read, map[bool]string{false: "i", true: "i.n"}[w.keyed])
			b.get().list = append(b.get().list, a.get().list...)
		} else {
			w.mutate(a.read, a.get())
		}
	}
	w.line("Holders.snap(new List<Object>{ %s });", strings.Join(func() []string {
		var out []string
		for _, p := range w.places() {
			out = append(out, p.read)
		}
		return out
	}(), ", "))
	var row []string
	for _, p := range w.places() {
		row = append(row, p.get().text(w.kind))
	}
	same := 0
	for i, p := range w.places() {
		for j, q := range w.places() {
			if i < j && p.get() == q.get() {
				same++
			}
		}
	}
	w.want = append(w.want, strings.Join(row, ",")+" same "+strconv.Itoa(same))
}

// holderProgram returns the body of a test method and the row expected after each step.
func holderProgram(kind string, keyed bool, seed int64, steps int) (string, []string) {
	w := &holderWorld{r: rand.New(rand.NewSource(seed)), kind: kind, keyed: keyed}
	mk := func() (string, *modelCollection) { return w.fresh() }
	t := w.typ()
	assign := func(decl string, set func(*modelCollection)) {
		text, c := mk()
		w.line(decl, text)
		set(c)
	}
	w.byKey = map[string]*modelCollection{}
	w.outer, w.objs = make([]*modelCollection, 2), make([]*modelCollection, 2)
	w.line("Holders.log = new List<String>();")
	assign("Holders.sa = %s;", func(c *modelCollection) { w.sa = c })
	assign("Holders.sb = %s;", func(c *modelCollection) { w.sb = c })
	assign("Holders.so = %s;", func(c *modelCollection) { w.so = c })
	assign(t+" la = %s;", func(c *modelCollection) { w.la = c })
	assign(t+" lb = %s;", func(c *modelCollection) { w.lb = c })
	assign("Object lo = %s;", func(c *modelCollection) { w.lo = c })
	w.line("Map<String, %s> byKey = new Map<String, %s>{ 'k' => la, 'q' => Holders.sa };", t, t)
	w.line("Holders.byKey = byKey;")
	w.byKey["k"], w.byKey["q"] = w.la, w.sa
	w.line("List<%s> nested = new List<%s>{ lb, la };", t, t)
	w.line("Holders.nested = nested;")
	w.outer[0], w.outer[1] = w.lb, w.la
	w.line("List<Object> objs = new List<Object>{ Holders.sb, lo };")
	w.line("Holders.objs = objs;")
	w.objs[0], w.objs[1] = w.sb, w.lo
	rec := func(c *modelCollection, next *modelRecord) *modelRecord {
		return &modelRecord{f: c, any: c, it: c, p: c, next: next}
	}
	w.line("HolderRecord ra = new HolderRecord(la, new HolderRecord(Holders.sa, null));")
	w.ra = rec(w.la, rec(w.sa, nil))
	w.line("HolderRecord rb = new HolderRecord(Holders.sb, null);")
	w.rb = rec(w.sb, nil)
	w.line("Holders.keep = new HolderRecord(lb, null);")
	w.keep = rec(w.lb, nil)
	for range steps {
		w.step()
	}
	return w.out.String(), w.want
}

// holderSupport is the Apex that every program uses.
func holderSupport(kind string, keyed bool) map[string]string {
	w := &holderWorld{kind: kind, keyed: keyed}
	t := w.typ()
	put := map[string]string{"List": "add(n)", "Set": "add(n)", "Map": "put(n, n)"}[kind]
	if keyed {
		put = map[string]string{"List": "add(new HolderKey(n))", "Set": "add(new HolderKey(n))", "Map": "put(new HolderKey(n), new HolderKey(n))"}[kind]
	}
	it := map[string]string{"List": "Iterable<Integer>"}[kind]
	if keyed && kind == "List" {
		it = "Iterable<HolderKey>"
	}
	if it == "" {
		it = "Object"
	}
	text := map[string]string{
		"List": "List<String> p = new List<String>(); for (Integer i : (List<Integer>) x) { p.add(String.valueOf(i)); } return String.join(p, ' ');",
		"Set":  "List<Integer> s = new List<Integer>((Set<Integer>) x); s.sort(); List<String> p = new List<String>(); for (Integer i : s) { p.add(String.valueOf(i)); } return String.join(p, ' ');",
		"Map":  "Map<Integer, Integer> m = (Map<Integer, Integer>) x; List<Integer> s = new List<Integer>(m.keySet()); s.sort(); List<String> p = new List<String>(); for (Integer i : s) { p.add(i + '=' + m.get(i)); } return String.join(p, ' ');",
	}[kind]
	if keyed {
		text = map[string]string{
			"List": "List<String> p = new List<String>(); for (HolderKey i : (List<HolderKey>) x) { p.add(String.valueOf(i.n)); } return String.join(p, ' ');",
			"Set":  "List<Integer> s = new List<Integer>(); for (HolderKey i : (Set<HolderKey>) x) { s.add(i.n); } s.sort(); List<String> p = new List<String>(); for (Integer i : s) { p.add(String.valueOf(i)); } return String.join(p, ' ');",
			"Map":  "Map<HolderKey, HolderKey> m = (Map<HolderKey, HolderKey>) x; List<Integer> s = new List<Integer>(); for (HolderKey i : m.keySet()) { s.add(i.n); } s.sort(); List<String> p = new List<String>(); for (Integer i : s) { p.add(i + '=' + m.get(new HolderKey(i)).n); } return String.join(p, ' ');",
		}[kind]
	}
	return map[string]string{
		"HolderKey": `public class HolderKey implements Comparable {
    public Integer n;
    public HolderKey(Integer n) { this.n = n; }
    public Boolean equals(Object o) { return o instanceof HolderKey && ((HolderKey) o).n == n; }
    public Integer hashCode() { return Math.mod(n, 5); }
    public Integer compareTo(Object o) { return n - ((HolderKey) o).n; }
}`,
		"HolderRecord": `public class HolderRecord {
    public ` + t + ` f;
    public Object o;
    public ` + it + ` it;
    public ` + t + ` p { get; set; }
    public HolderRecord next;
    public HolderRecord(` + t + ` c, HolderRecord next) { this.f = c; this.o = c; this.it = c; this.p = c; this.next = next; }
    public void addTo(Integer n) { f.` + put + `; }
    public HolderRecord copyRec() { HolderRecord out = new HolderRecord(f, next); out.o = o; out.it = it; out.p = p; return out; }
}`,
		"Holders": `public class Holders {
    public static List<String> log = new List<String>();
    public static ` + t + ` sa;
    public static ` + t + ` sb;
    public static Object so;
    public static HolderRecord keep;
    public static Map<String, ` + t + `> byKey;
    public static List<` + t + `> nested;
    public static List<Object> objs;
    public static void mut` + kind + `(` + t + ` c, Integer n) { c.` + put + `; }
    public static void viaStatic(Integer n) { sa.` + put + `; }
    public static void viaObject(Integer n) { ((` + t + `) so).` + put + `; }
    public static void swap(` + t + ` c, Integer n) { c.` + put + `; c = new ` + t + `(); c.` + put + `; }
    public static ` + t + ` back(` + t + ` c) { return c; }
    public static void thenThrow(` + t + ` c, Integer n) { mut` + kind + `(c, n); throw new IllegalArgumentException('x'); }
    public static void store(HolderRecord r, ` + t + ` c, Integer n) { r.f = c; r.addTo(n); }
    static String text(Object x) { ` + text + ` }
    public static void snap(List<Object> all) {
        List<String> row = new List<String>();
        for (Object x : all) { row.add(text(x)); }
        Integer same = 0;
        for (Integer i = 0; i < all.size(); i++) { for (Integer j = i + 1; j < all.size(); j++) { if (all[i] === all[j]) { same++; } } }
        log.add(String.join(row, ',') + ' same ' + same);
    }
}`,
	}
}

type holderOutcome struct{ name, message string }

func runHolderPrograms(t *testing.T, api string, classes map[string]string) []holderOutcome {
	t.Helper()
	root := t.TempDir()
	for name, body := range classes {
		path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	var out []holderOutcome
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}).Suites {
		for _, c := range suite.Cases {
			message := "passed"
			if c.Problem != nil {
				message = c.Problem.Type + ": " + c.Problem.ResultMessage()
			}
			out = append(out, holderOutcome{c.ClassName, message})
		}
	}
	slices.SortFunc(out, func(a, b holderOutcome) int { return strings.Compare(a.name, b.name) })
	return out
}

// Every program is made from its seed. To look at one again, or at many more,
// set the two constants.
const (
	firstHolderSeed    = 1
	holderProgramSteps = 18
)

func TestHoldersOfOneCollectionFollowTheModel(t *testing.T) {
	// Ten programs for each of the six groups; GLADE_HOLDER_PROGRAMS=40 asks for more,
	// for a run that has the time. The first of a group also run with the heap check
	// of this package, which walks everything after each statement: 0.7 instead of
	// 0.5 seconds for a program.
	programs, walked := 10, 4
	if text := os.Getenv("GLADE_HOLDER_PROGRAMS"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n <= walked {
			t.Fatalf("GLADE_HOLDER_PROGRAMS=%q, want a number above %d", text, walked)
		}
		programs = n
	}
	for _, kind := range []string{"List", "Set", "Map"} {
		for _, keyed := range []bool{false, true} {
			name := kind + " of Integer"
			if keyed {
				name = kind + " of objects with equals"
			}
			for _, part := range []struct {
				name        string
				first, last int
				walk        bool
			}{{"walked", 0, walked, true}, {"more", walked, programs, false}} {
				t.Run(name+"/"+part.name, func(t *testing.T) {
					if !part.walk {
						defer vm.SetHeapFullWalkVerification(false, false)()
					}
					classes := holderSupport(kind, keyed)
					want := map[string][]string{}
					for i := part.first; i < part.last; i++ {
						body, rows := holderProgram(kind, keyed, int64(firstHolderSeed+i), holderProgramSteps)
						name := fmt.Sprintf("HolderProgram%dTest", firstHolderSeed+i)
						want[name] = rows
						classes[name] = "@IsTest\nprivate class " + name + " {\n    @IsTest static void run() {\n        try {\n" + body +
							"        } catch (Exception e) { Holders.log.add('stopped by ' + e.getTypeName() + ' ' + e.getMessage() + ' ' + e.getStackTraceString()); }\n" +
							"        System.assert(false, 'ROWS\\n' + String.join(Holders.log, '\\n'));\n    }\n}"
					}
					outcomes := runHolderPrograms(t, "62.0", classes)
					if len(outcomes) != part.last-part.first {
						t.Fatalf("%d programs ran, want %d", len(outcomes), part.last-part.first)
					}
					shown := 0
					for _, c := range outcomes {
						_, got, ran := strings.Cut(c.message, "ROWS\n")
						rows := strings.Split(got, "\n")
						step := -1
						for i, row := range want[c.name] {
							if !ran || i >= len(rows) || strings.TrimRight(rows[i], " \r") != strings.TrimRight(row, " ") {
								step = i
								break
							}
						}
						if step < 0 {
							continue
						}
						if shown++; shown > 3 {
							t.Errorf("%s differs from the model too, at step %d", c.name, step)
							continue
						}
						seen := c.message
						if ran {
							seen = rows[min(step, len(rows)-1)]
						}
						t.Errorf("%s differs from the model at step %d\nholders %s\n    got %s\n   want %s\n%s", c.name, step, holderNames(kind, keyed), seen, want[c.name][step], classes[c.name])
					}
				})
			}
		}
	}
}

// holderNames lists the places in the order of a row.
func holderNames(kind string, keyed bool) string {
	w := &holderWorld{kind: kind, keyed: keyed, ra: &modelRecord{next: &modelRecord{}}, rb: &modelRecord{}, keep: &modelRecord{}}
	var names []string
	for _, p := range w.places() {
		names = append(names, p.read)
	}
	return strings.Join(names, ", ")
}
