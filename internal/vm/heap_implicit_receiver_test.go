package vm_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Each method grows one object held by a static, reaching it by a different
// receiver spelling. The payload is built in the call, so only the static
// retains it afterwards.
var heapReceiverClasses = map[string]string{
	"HeapReceiverBase": `public virtual class HeapReceiverBase {
    public static HttpRequest baseReq = new HttpRequest();
    protected HttpRequest inherited = baseReq;
    private HttpRequest shadowed = baseReq;
    public void baseShadowed(Integer n) { shadowed.setBody('x'.repeat(n)); }
}`,
	"HeapReceiverBox": `public class HeapReceiverBox {
    public HttpRequest req = HeapReceiver.sreq;
    public HttpRequest prop { get { return HeapReceiver.sreq; } }
}`,
	"HeapReceiverException": `public class HeapReceiverException extends Exception {
    public static HeapReceiverException kept = new HeapReceiverException();
    public void bare(Integer n) { setMessage('x'.repeat(n)); }
}`,
	"HeapReceiverHelper": `public class HeapReceiverHelper {
    public HttpRequest shared = HeapReceiver.sreq;
    public Integer addOne(Integer n) { return n + 1; }
}`,
	"HeapReceiverNamesake": `public class HeapReceiverNamesake {
    public void setBody(String s) { }
}`,
	"HeapReceiver": `public class HeapReceiver extends HeapReceiverBase {
    public class Nested { public void outerStatic(Integer n) { sreq.setBody('x'.repeat(n)); } }
    public static HttpRequest sreq = new HttpRequest();
    public static HttpResponse sres = new HttpResponse();
    public static Messaging.SingleEmailMessage smail = new Messaging.SingleEmailMessage();
    public static JSONGenerator sgen = JSON.createGenerator(false);
    public static Account sacc = new Account(Name = 'a');
    public static List<String> slist = new List<String>{ 'b', 'a' };
    public static Set<String> sset = new Set<String>{ 'a' };
    public static Map<String, String> smap = new Map<String, String>{ 'a' => 'b' };
    public static RestRequest srest = new RestRequest();
    public static HttpRequest sprop { get { return sreq; } }
    public HttpRequest alias = sreq;
    public HttpResponse res = sres;
    public Messaging.SingleEmailMessage mail = smail;
    public JSONGenerator gen = sgen;
    public Account acc = sacc;
    public List<String> items = slist;
    public Set<String> names = sset;
    public Map<String, String> pairs = smap;
    public HeapReceiverBox box = new HeapReceiverBox();
    public HeapReceiverHelper helper = new HeapReceiverHelper();
    public HttpRequest HeapReceiverNamesake = sreq;
    private HttpRequest shadowed = new HttpRequest();
    public HttpRequest prop { get { return sreq; } }
    public HttpRequest autoProp { get; set; }
    public HeapReceiver() { autoProp = sreq; }
    public void implicitStatic(Integer n) { sreq.setBody('x'.repeat(n)); }
    public void qualifiedStatic(Integer n) { HeapReceiver.sreq.setBody('x'.repeat(n)); }
    public void implicitAlias(Integer n) { alias.setBody('x'.repeat(n)); }
    public void thisAlias(Integer n) { this.alias.setBody('x'.repeat(n)); }
    public void foldedAlias(Integer n) { ALIAS.setBody('x'.repeat(n)); }
    public void classNamedAlias(Integer n) { HeapReceiverNamesake.setBody('x'.repeat(n)); }
    public void safeAlias(Integer n) { alias?.setBody('x'.repeat(n)); }
    public void headerAlias(Integer n) { alias.setHeader('k', 'x'.repeat(n)); }
    public void headerStatic(Integer n) { sreq.setHeader('k', 'x'.repeat(n)); }
    public void headerGetter(Integer n) { sprop.setHeader('k', 'x'.repeat(n)); }
    public void responseAlias(Integer n) { res.setBody('x'.repeat(n)); }
    public void mailAlias(Integer n) { mail.setPlainTextBody('x'.repeat(n)); }
    public void generatorAlias(Integer n) { gen.writeString('x'.repeat(n)); }
    public void recordAlias(Integer n) { acc.put('Description', 'x'.repeat(n)); }
    public void listAlias(Integer n) { items.add('x'.repeat(n)); items.sort(); items.remove(0); }
    public void setAlias(Integer n) { names.add('x'.repeat(n)); names.remove('a'); }
    public void mapAlias(Integer n) { pairs.put('k', 'x'.repeat(n)); pairs.remove('a'); }
    public void boxField(Integer n) { box.req.setBody('x'.repeat(n)); }
    public void thisBoxField(Integer n) { this.box.req.setBody('x'.repeat(n)); }
    public void boxGetter(Integer n) { box.prop.setBody('x'.repeat(n)); }
    public void localBoxGetter(Integer n) { HeapReceiverBox b = box; b.prop.setBody('x'.repeat(n)); }
    public void getter(Integer n) { prop.setBody('x'.repeat(n)); }
    public void thisGetter(Integer n) { this.prop.setBody('x'.repeat(n)); }
    public void autoGetter(Integer n) { autoProp.setBody('x'.repeat(n)); }
    public void staticGetter(Integer n) { sprop.setBody('x'.repeat(n)); }
    public void qualifiedGetter(Integer n) { HeapReceiver.sprop.setBody('x'.repeat(n)); }
    public void inheritedField(Integer n) { inherited.setBody('x'.repeat(n)); }
    public void superField(Integer n) { super.inherited.setBody('x'.repeat(n)); }
    public void inheritedStatic(Integer n) { baseReq.setBody('x'.repeat(n)); }
    public void restContext(Integer n) { RestContext.request = srest; RestContext.request.addHeader('k', 'x'.repeat(n)); }
    public static void classStatic(Integer n) { sreq.setBody('x'.repeat(n)); }
    public static void classGetter(Integer n) { sprop.setBody('x'.repeat(n)); }
    public Integer helperLoop(Integer n) {
        Integer total = 0;
        for (Integer i = 0; i < n; i++) { total = helper.addOne(total); }
        return total;
    }
}`,
}

type heapReceiverFixture struct {
	index typesys.Index
	org   storage.OrgState
}

func newHeapReceiverFixture(t *testing.T) *heapReceiverFixture {
	t.Helper()
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	root := t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("sfdx-project.json", `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for name, body := range heapReceiverClasses {
		path := "force-app/main/default/classes/" + name + ".cls"
		write(path, body)
		write(path+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>")
	}
	p, err := project.Load(root)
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
	org := apextest.OrgFromIndex(index)
	org.APIVersion = "67.0"
	return &heapReceiverFixture{index: index, org: org}
}

// run executes source in strict mode and returns the VM and the error text.
// With verify set, every heap check is compared with a full walk; a mismatch
// is returned as an internal VM panic.
func (f *heapReceiverFixture) run(t *testing.T, source string, cap int, verify bool) (*vm.VM, vm.Result, string) {
	t.Helper()
	defer vm.SetHeapFullWalkVerification(verify, false)()
	machine := vm.New(nil)
	org := f.org.CloneRuntimeForApexTest()
	machine.SetOrg(&org)
	if err := apextest.RegisterProjectRuntime(machine, f.index); err != nil {
		t.Fatal(err)
	}
	machine.SetLimitMode(vm.LimitModeStrict)
	caps, _ := vm.LimitCapsForProfile("default")
	caps.HeapSize = cap
	machine.SetLimitCaps(caps)
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		return machine, result, err.Error()
	}
	return machine, result, ""
}

// A native call that grows an object held by a static is priced the same for
// every spelling of its receiver.
func TestStrictHeapNativeCallReceiverSpellings(t *testing.T) {
	fixture := newHeapReceiverFixture(t)
	method := func(name string) string {
		return "HeapReceiver h = new HeapReceiver(); h." + name + "(300000); Integer done = 1;"
	}
	cases := map[string]string{
		"baseShadowed":    method("baseShadowed"),
		"classStatic":     "HeapReceiver.classStatic(300000); Integer done = 1;",
		"classGetter":     "HeapReceiver.classGetter(300000); Integer done = 1;",
		"outerStatic":     "HeapReceiver.Nested h = new HeapReceiver.Nested(); h.outerStatic(300000); Integer done = 1;",
		"exceptionBare":   "HeapReceiverException.kept.bare(300000); Integer done = 1;",
		"localField":      "HeapReceiver h = new HeapReceiver(); h.alias.setBody('x'.repeat(300000)); Integer done = 1;",
		"localGetter":     "HeapReceiver h = new HeapReceiver(); h.prop.setBody('x'.repeat(300000)); Integer done = 1;",
		"localPathGetter": "HeapReceiver h = new HeapReceiver(); h.box.prop.setBody('x'.repeat(300000)); Integer done = 1;",
		"anonymousOuter":  "HttpRequest r = HeapReceiver.sreq; void grow() { r.setBody('x'.repeat(300000)); } grow(); Integer done = 1;",
	}
	for _, name := range strings.Fields(`implicitStatic qualifiedStatic implicitAlias thisAlias
		foldedAlias classNamedAlias safeAlias headerAlias headerStatic headerGetter responseAlias mailAlias
		generatorAlias recordAlias listAlias setAlias mapAlias boxField thisBoxField boxGetter
		localBoxGetter getter thisGetter autoGetter staticGetter qualifiedGetter inheritedField
		superField inheritedStatic restContext`) {
		cases[name] = method(name)
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := fixture.run(t, source, 10000000, true); err != "" {
				t.Errorf("uncapped run: %s", err)
			}
			if _, result, err := fixture.run(t, source, 100000, false); !strings.Contains(err, "System.LimitException: Too many heapSize: 30") || len(result.LimitViolations) != 1 {
				t.Errorf("capped run: err = %q, violations = %v, want the heap LimitException", err, result.LimitViolations)
			}
		})
	}

	_, wantResult, want := fixture.run(t, method("qualifiedStatic"), 100000, false)
	for _, name := range []string{"implicitStatic", "implicitAlias", "thisAlias"} {
		_, result, err := fixture.run(t, method(name), 100000, false)
		if err != want || result.Limits != wantResult.Limits {
			t.Errorf("%s: err = %q limits = %+v, want %q %+v as qualifiedStatic", name, err, result.Limits, want, wantResult.Limits)
		}
	}
}

// An Apex call through an implicit field reports its own writes, so it keeps
// the static snapshot even when the receiver can reach a static.
func TestStrictHeapImplicitApexReceiverKeepsStaticSnapshot(t *testing.T) {
	fixture := newHeapReceiverFixture(t)
	walks := func(calls string) int {
		machine, _, err := fixture.run(t, "HeapReceiver h = new HeapReceiver(); Integer total = h.helperLoop("+calls+");", 10000000, false)
		if err != "" {
			t.Fatal(err)
		}
		return machine.HeapChecksWalkedForTest()
	}
	if few, many := walks("10"), walks("500"); many > few+5 {
		t.Fatalf("500 helper calls walked the heap %d times, 10 calls %d times", many, few)
	}
}
