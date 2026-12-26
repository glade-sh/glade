package vm_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// inGatedProcess runs the calling test in a process of its own and reports
// whether this is that process. The first bind of a stub class opens the gate
// for the whole process, and a test before this one may have done that.
func inGatedProcess(t *testing.T) bool {
	t.Helper()
	const own = "GLADE_GATED_PLATFORM_TEST"
	if os.Getenv(own) == t.Name() {
		return true
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), own+"="+t.Name())
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
		t.Fatalf("%v\n%s", err, out)
	}
	return false
}

// gatedNamesIndex is a project with a field called like a stub type of the
// ConnectApi namespace. It never names the namespace itself.
func gatedNamesIndex(t *testing.T) typesys.Index {
	return gatedIndex(t, `private List<String> topic = new List<String>{ 'a', 'b', 'c' };
        Integer size() { return topic.size(); }`, nil)
}

// gatedIndex is a project of three classes with three tests each. All of them
// call size, one of the given members, and want 3.
func gatedIndex(t *testing.T, members string, classes map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`,
	}
	for name, source := range classes {
		files["force-app/main/default/classes/"+name+".cls"] = source
		files["force-app/main/default/classes/"+name+".cls-meta.xml"] = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	}
	for _, name := range []string{"GatedOneTest", "GatedTwoTest", "GatedThreeTest"} {
		files["force-app/main/default/classes/"+name+".cls"] = `@IsTest
private class ` + name + ` {
    private class Holder {
        ` + members + `
    }
    @IsTest static void first() { System.assertEquals(3, new Holder().size()); }
    @IsTest static void second() { System.assertEquals(3, new Holder().size()); }
    @IsTest static void third() { System.assertEquals(3, new Holder().size()); }
}`
		files["force-app/main/default/classes/"+name+".cls-meta.xml"] = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	}
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	return typesys.Build(p, s)
}

// A simple name that also belongs to a gated stub class has that class bound.
// The bind copies the class table and takes the machine off the shared lookup
// index, so it should not happen in every test method again.
func TestGatedPlatformClassesAreBoundOncePerRun(t *testing.T) {
	if !inGatedProcess(t) {
		return
	}
	// A bound body knows its locals and does not look for a class of that name.
	defer vm.SetBoundTier(false)()
	stubs := typesys.GatedPlatformStubRuntimeNames("topic")
	if len(stubs) == 0 {
		t.Fatal("no gated stub type is called Topic")
	}
	passed, bound := gatedRun(t, gatedNamesIndex(t))
	// The first method binds, and so do the machine its class shares and the
	// one the run shares.
	if passed != 9 || bound == 0 || bound > int64(3*len(stubs)) {
		t.Errorf("%d methods bound %d stub classes, want at most %d", passed, bound, 3*len(stubs))
	}
}

// gatedRun runs all tests and tells how many there were and how many stub classes
// they had bound.
func gatedRun(t *testing.T, index typesys.Index) (tests int, bound int64) {
	t.Helper()
	before := vm.GatedPlatformBindsForTest()
	report := apextest.Run(index, apextest.Options{NoDiskCache: true, Parallelism: 1})
	bound = vm.GatedPlatformBindsForTest() - before
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Status != testreport.StatusPass {
				t.Errorf("%s.%s: %s %+v", c.ClassName, c.MethodName, c.Status, c.Problem)
			}
			tests++
		}
	}
	return tests, bound
}

// In the bound tier a name that a body knows as its local or field needs no stub
// class; new, instanceof and a static call find the project's class at once. A call
// on an object of a project class with the name does, once per run and not each
// time.
func TestBoundBodiesBindGatedPlatformClassesOncePerRun(t *testing.T) {
	topic := map[string]string{"Topic": `public virtual class Topic {
    public Integer n = 3;
    public Integer three() { return n; }
    public static Integer made() { return 3; }
}`}
	for _, use := range []struct {
		name, members string
		classes       map[string]string
		binds         bool
	}{
		{"field", `private List<String> topic = new List<String>{ 'a', 'b', 'c' }; Integer size() { return topic.size(); }`, nil, false},
		{"local", `Integer size() { List<String> topic = new List<String>{ 'a', 'b', 'c' }; return topic.size(); }`, nil, false},
		{"parameter", `Integer size() { return of(new List<String>{ 'a', 'b', 'c' }); } Integer of(List<String> topic) { return topic.size(); }`, nil, false},
		{"call", `Integer size() { Integer sum = 0; for (Integer i = 0; i < 3; i++) { sum += new Topic().three(); } return sum / 3; }`, topic, true},
		{"static", `Integer size() { Integer sum = 0; for (Integer i = 0; i < 3; i++) { sum += Topic.made(); } return sum / 3; }`, topic, false},
		{"cast", `Integer size() { Object given = new Topic(); return ((Topic) given).three(); }`, topic, true},
		{"instanceof", `Integer size() { Object given = new Topic(); return given instanceof Topic ? 3 : 0; }`, topic, false},
	} {
		t.Run(use.name, func(t *testing.T) {
			if !inGatedProcess(t) {
				return
			}
			defer vm.SetBoundTier(true)()
			stubs := int64(len(typesys.GatedPlatformStubRuntimeNames("topic")))
			tests, bound := gatedRun(t, gatedIndex(t, use.members, use.classes))
			t.Logf("%d stub classes bound", bound)
			if tests != 9 || use.binds != (bound != 0) || bound > 3*stubs {
				t.Errorf("%d methods bound %d stub classes, want some: %v, at most %d", tests, bound, use.binds, 3*stubs)
			}
		})
	}
}

// A machine that starts with the stub classes answers like one that binds each
// of them when a search needs it.
func TestGatedPlatformClassesAnswerTheSameFromTheStart(t *testing.T) {
	if !inGatedProcess(t) {
		return
	}
	index := gatedNamesIndex(t)
	base := vm.New(nil)
	if err := apextest.RegisterProjectRuntime(base, index); err != nil {
		t.Fatal(err)
	}
	base.FreezeClassLookup()
	var names []string
	for i, runtimeName := range typesys.GatedPlatformStubRuntimeNamesInNamespace("ConnectApi") {
		if i%5 == 0 {
			names = append(names, runtimeName[strings.LastIndexByte(runtimeName, '.')+1:])
		}
	}
	if len(names) < 100 {
		t.Fatalf("only %d stub names", len(names))
	}
	names = append(names, "Holder", "GatedOneTest", "Account", "String", "Status", "topic", "TOPIC", "NoSuchType")
	binds := base.CloneRuntimeFrozenShared(nil)
	base.LearnGatedPlatformClasses()
	teacher := base.CloneRuntimeFrozenShared(nil)
	for _, name := range names {
		teacher.ClassAnswersForTest(name)
	}
	before := vm.GatedPlatformBindsForTest()
	starts := base.CloneRuntimeFrozenShared(nil)
	built := vm.GatedPlatformBindsForTest()
	if built == before {
		t.Fatal("no layer was built")
	}
	for _, name := range names {
		if got, want := starts.ClassAnswersForTest(name), binds.ClassAnswersForTest(name); got != want {
			t.Errorf("%s:\n starts with it %s\n binds it       %s", name, got, want)
		}
	}
	next := base.CloneRuntimeFrozenShared(nil)
	bound := vm.GatedPlatformBindsForTest()
	for _, name := range names {
		next.ClassAnswersForTest(name)
	}
	if again := vm.GatedPlatformBindsForTest() - bound; again != 0 {
		t.Errorf("a later clone bound %d stub classes again", again)
	}
}
