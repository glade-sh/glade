package vm

import (
	"strings"
	"testing"
)

// The exact observed API 62/67/68 cells are asserted by
// TestDynamicSOQLClosedScopeNativeConformance. These focused checks also retain
// uncaptured boundaries; only departed if-block String locals are admitted by
// the fallback. Anonymous Apex refuses AccessLevel.SYSTEM_MODE, so the access
// level here is USER_MODE.
// NATIVE anonymous system mode internal/apextest/testdata/conformance/anonymous_system_mode/org.tsv:20 anonymous 50.0,58.0,66.0,67.0,68.0
func TestExecDynamicSOQLClosedIfStringCandidate(t *testing.T) {
	program, err := CompileAnonymous(`
insert new Account(Name='Bound');
String query;
if(query==null){String wanted='Other';wanted='Bound';query='SELECT Id FROM Account WHERE Name=:wanted';}
System.assertEquals(1,Database.query(query).size());
System.assertEquals(1,Database.query('SELECT Id FROM Account WHERE Name=:WANTED',AccessLevel.USER_MODE).size());
System.assertEquals(1,Database.countQuery('SELECT count() FROM Account WHERE Name=:wanted'));
Database.QueryLocator locator=Database.getQueryLocator(query);
System.assert(locator.iterator().hasNext());
if(true){String missing=null;}
System.assertEquals(0,Database.query('SELECT Id FROM Account WHERE Name=:missing').size());
if(true){String wanted='Other';}
System.assertEquals(0,Database.query(query).size());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.lookup("wanted"); err == nil {
		t.Fatal("departed local leaked into lexical lookup")
	}
}

func TestExecDynamicSOQLClosedLocalCandidateIsolation(t *testing.T) {
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{Name: "BindFixture"}); err != nil {
		t.Fatal(err)
	}
	for _, method := range []struct{ name, source string }{
		{"query", "Database.query('SELECT Id FROM Account WHERE Name=:wanted');"},
		{"depart", "if(true){String wanted='Other';}"},
	} {
		program, err := CompileAnonymous(method.source)
		if err != nil {
			t.Fatal(err)
		}
		if err := machine.RegisterMethod(Method{Name: "BindFixture." + method.name, ClassName: "BindFixture", IsStatic: true, Program: program}); err != nil {
			t.Fatal(err)
		}
	}
	triggerProgram, err := CompileAnonymous(`
Boolean caught=false;
try{Database.query('SELECT Id FROM Account WHERE Name=:wanted');}catch(QueryException expected){caught=true;}
System.assert(caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterTrigger(Trigger{Name: "BindScopeTrigger", Object: "Account", Operation: "insert", Timing: triggerTimingBefore, Program: triggerProgram}); err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
if(true){String wanted='Bound';}
insert new Account(Name='Bound');
Boolean caught=false;
try{BindFixture.query();}catch(QueryException expected){caught=true;}
System.assert(caught);
BindFixture.depart();
System.assertEquals(1,Database.query('SELECT Id FROM Account WHERE Name=:wanted').size());
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	// Neither another top-level execution nor a clone inherits departed locals.
	for _, runtime := range []*VM{machine, machine.CloneRuntime(nil)} {
		query, err := CompileAnonymous("Database.query('SELECT Id FROM Account WHERE Name=:wanted');")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := runtime.Execute(query); err == nil || !strings.Contains(err.Error(), "Variable does not exist: wanted") {
			t.Fatalf("frame leak: %v", err)
		}
	}
}

func TestExecDynamicSOQLClosedLocalCandidateBoundaries(t *testing.T) {
	program, err := CompileAnonymous(`
insert new Account(Name='Bound');
String wanted='Bound';
if(true){String wanted='Other';}
// Native rows p02/p13 (loop_scope_dynamic_binds): the ended block's local
// outranks the same-named top-level local, so the bind is 'Other'.
System.assertEquals(0,Database.query('SELECT Id FROM Account WHERE Name=:wanted').size());
if(true){String departed='Bound';}
Boolean mapCaught=false;
try{Database.queryWithBinds('SELECT Id FROM Account WHERE Name=:departed',new Map<String,Object>(),AccessLevel.USER_MODE);}catch(QueryException expected){mapCaught=true;}
System.assert(mapCaught);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	// The candidate does not extend the unprobed type or inline-SOQL
	// boundaries. Bare blocks are covered by the loop_scope_dynamic_binds
	// rows (d04, p01), which show the local still binds.
	for _, source := range []string{
		"if(true){Integer wanted=17;}Database.query('SELECT Id FROM Account WHERE NumberOfEmployees=:wanted');",
		"if(true){String wanted='Bound';}List<Account> rows=[SELECT Id FROM Account WHERE Name=:wanted];",
	} {
		runtime := New(nil)
		runtime.SetOrg(&org)
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := runtime.Execute(program); err == nil || !strings.Contains(err.Error(), "Variable does not exist: wanted") {
			t.Fatalf("unexpected boundary for %s: %v", source, err)
		}
	}
}

func TestExecDynamicSOQLCountHavingClosedLocalCandidate(t *testing.T) {
	program, err := CompileAnonymous(`
if(true){String wanted='Bound';}
String failureMessage;
try{Database.countQuery('SELECT COUNT(Id) FROM Account GROUP BY Name HAVING Name=:wanted');}
catch(QueryException failure){failureMessage=failure.getMessage();}
System.assertEquals('Use query() for non-count queries',failureMessage);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

// Only Database.query follows the loop_scope_dynamic_binds rows. These ended
// String locals still throw for countQuery, as before those rows.
func TestExecDynamicSOQLCountQueryKeepsClosedLocalBoundaries(t *testing.T) {
	org := testDataOrg()
	for _, source := range []string{
		"for(String wanted : new List<String>{'Bound'}){}Database.countQuery('SELECT count() FROM Account WHERE Name=:wanted');",
		"{String wanted='Bound';}Database.countQuery('SELECT count() FROM Account WHERE Name=:wanted');",
		"try{String wanted='Bound';}catch(Exception e){}Database.countQuery('SELECT count() FROM Account WHERE Name=:wanted');",
		"for(Integer i=0;i<1;i++){String wanted='Bound';break;}Database.countQuery('SELECT count() FROM Account WHERE Name=:wanted');",
	} {
		runtime := New(nil)
		runtime.SetOrg(&org)
		program, err := CompileAnonymous(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := runtime.Execute(program); err == nil || !strings.Contains(err.Error(), "Variable does not exist: wanted") {
			t.Fatalf("countQuery boundary changed for %s: %v", source, err)
		}
	}
}
