package apextest

import (
	"path/filepath"
	"testing"
)

// The declared types choose among the overloads of a trigger, as they do for a
// class: a trigger compiles as a type of its own, its methods as static methods
// (conformance/trigger-methods). A method that hands a variable of the trigger
// to a class hands on the declared type too.
//
// NATIVE PikLocalsT.narrow, PikClonesT.narrow, PikQueriesT.all, PikDynamicT.narrow, PikElementsT.narrow internal/apextest/testdata/conformance/overload_by_expression/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestTriggerMethodOverloadsByDeclaredType(t *testing.T) {
	for _, api := range triggerMethodsAPIs {
		root := t.TempDir()
		writeTriggerMethodsSource(t, root, "TmoPick.cls", `public class TmoPick { public static String f(Object a) { return 'Object'; } public static String f(Account a) { return 'Account'; } }`, api)
		writeTriggerMethodsSource(t, root, "TmoOver.trigger", `trigger TmoOver on Contact (before insert) {
  String f(Object a) { return 'Object'; }
  String f(Integer a) { return 'Integer'; }
  String f(Account a) { return 'Account'; }
  SObject give() { return sob; }
  String outer() { return f(sob) + ' ' + TmoPick.f(sob); }
  Account acc = new Account(Name = 'a');
  SObject sob = acc;
  List<SObject> sobs = new List<SObject>{ acc };
  Trigger.new[0].Description = f(acc) + ' ' + f(sob) + ' ' + f(sob.clone()) + ' ' + f(sobs[0]) + ' ' + f(give()) + ' ' + outer() + ' ' + f([SELECT COUNT() FROM Account]) + ' ' + f(JSON.deserialize('{"Name":"a"}', Account.class));
}`, api)
		writeTriggerMethodsSource(t, root, "TmoTest.cls", `@IsTest private class TmoTest { @IsTest static void one() {
  Contact c = new Contact(LastName = 'c'); insert c;
  System.assertEquals('Account Object Object Object Object Object Object Integer Object', [SELECT Description FROM Contact].Description);
} }`, api)
		run := Run(loadTestIndex(t, filepath.Clean(root)), Options{NoDiskCache: true})
		if !run.Summary().OK() || run.Summary().Total != 1 {
			t.Errorf("API %s: %s", api, firstRunProblem(run))
		}
	}
}

// The variable of a when clause hides a variable of the trigger as the one of a
// block or a loop does. That it compiles is captured (TmcNestSwitch); that the
// method still sees the variable of the trigger is the rule of the rows
// topBlockMethod and topLoopMethod, no row asks for it here.
func TestTriggerMethodSeesTheVariableThatAWhenClauseHides(t *testing.T) {
	root := t.TempDir()
	writeTriggerMethodsSource(t, root, "TmoWhen.trigger", `trigger TmoWhen on Contact (before insert) {
  Account a = new Account(Name = 'outer');
  String outer() { return a.Name; }
  SObject s = new Account(Name = 'inner');
  switch on s { when Account a { Trigger.new[0].Description = a.Name + ' ' + outer(); } }
  Trigger.new[0].Description += ' ' + a.Name;
}`, "62.0")
	writeTriggerMethodsSource(t, root, "TmoTest.cls", `@IsTest private class TmoTest { @IsTest static void one() {
  Contact c = new Contact(LastName = 'c'); insert c;
  System.assertEquals('inner outer outer', [SELECT Description FROM Contact].Description);
} }`, "62.0")
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
	if !run.Summary().OK() || run.Summary().Total != 1 {
		t.Error(firstRunProblem(run))
	}
}
