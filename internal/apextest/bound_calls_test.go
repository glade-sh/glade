package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A place that calls for the first time watches which method it reaches. A save
// reaches none itself, but the trigger below it calls its handlers.
func TestCallsBelowASaveKeepTheirMethods(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "triggers/AccountCount.trigger"), `trigger AccountCount on Account (before insert) { AccountCounter.run(); }`)
	writeFile(t, filepath.Join(base, "classes/AccountCounter.cls"), `public class AccountCounter {
	public static Integer total = 0;
	public Integer n = 0;
	public Integer add(Integer i) { n += i; return n; }
	public static void run() { AccountCounter counter = new AccountCounter(); for (Integer i = 0; i < 200; i++) { total = counter.add(1); } }
}`)
	writeFile(t, filepath.Join(base, "classes/AccountCounterTest.cls"), `@IsTest private class AccountCounterTest {
	@IsTest static void saves() { Database.insert(new Account(Name = 'One')); System.assertEquals(200, AccountCounter.total); }
}`)
	before := vm.BoundCalls()
	_, restore := vm.CountBoundStatements()
	defer restore()
	if run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}); run.Summary().Passed != 1 {
		t.Fatalf("%+v", run.Summary())
	}
	calls := vm.BoundCalls()
	if n := calls["kept"] - before["kept"]; n < 190 {
		t.Errorf("%d calls below the save were kept: %v, before %v", n, calls, before)
	}
}

// Several catch clauses can have one variable name. A local or a loop variable of
// that name keeps the body in the interpreter.
func TestOnlyCatchVariablesShareAName(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/CatchNamesTest.cls"), `@IsTest private class CatchNamesTest {
	static String several() {
		String out = '';
		try { Integer zero = 0; zero = 1 / zero; } catch (MathException e) { out += 'a'; } catch (Exception e) { out += 'b'; }
		try { String none; none.length(); } catch (Exception e) { out += 'c'; }
		return out;
	}
	static String loop() {
		String out = '';
		try { Integer zero = 0; zero = 1 / zero; } catch (Exception e) { out += 'a'; }
		for (Integer e = 0; e < 2; e++) { out += e; }
		return out;
	}
	@IsTest static void one() { System.assertEquals('ac', several()); }
	@IsTest static void two() { System.assertEquals('a01', loop()); }
}`)
	_, restore := vm.CountBoundStatements()
	defer restore()
	const why = "name of a catch variable"
	for _, c := range []struct {
		method string
		refuse bool
	}{{"one", false}, {"two", true}} {
		before := vm.BoundRefusals()[why]
		if run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"CatchNamesTest"}, SelectedMethod: c.method}); run.Summary().Passed != 1 {
			t.Fatalf("%s: %+v", c.method, run.Summary())
		}
		if refused := vm.BoundRefusals()[why] != before; refused != c.refuse {
			t.Errorf("%s: refused %t, want %t", c.method, refused, c.refuse)
		}
	}
}
