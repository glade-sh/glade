package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Each body meets a refusal that is new after Glade 0.5.4. Code saved at 41.0
// keeps running; the same code saved at 50.0 is refused.
func TestNewRuntimeRefusalsStartAtTheFloor(t *testing.T) {
	for name, source := range map[string]string{
		"a null error message":     "String none; Account a = new Account(); a.addError(none);",
		"a locked user query":      "List<User> users = [SELECT Id FROM User LIMIT 1 FOR UPDATE];",
		"a quoted datetime filter": "List<Account> rows = [SELECT Id FROM Account WHERE CreatedDate > '2020-01-01T00:00:00Z'];",
		"an empty map put":         "Map<String, Account> accounts = new Map<String, Account>(); Map<String, SObject> view = accounts; view.putAll(new Map<String, Object>());",
		"a null datetime in JSON":  "Object o = JSON.deserialize('null', Datetime.class);",
	} {
		t.Run(name, func(t *testing.T) {
			for _, api := range []string{"41.0", "50.0"} {
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "50.0"})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				org := testDataOrg()
				org.Objects["User"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "User"}}
				org.Objects["Account"].Definition.Fields["CreatedDate"] = storage.Field{APIName: "CreatedDate", Type: storage.FieldDateTime}
				machine.SetOrg(&org)
				machine.AnonymousSavedAPIVersion = api
				_, err = machine.Execute(program)
				if (err != nil) != (api == "50.0") {
					t.Errorf("%s: %v", api, err)
				}
			}
		})
	}
}

// Glade 0.5.4 answers these collection and exception calls, so code saved
// before 50.0 still gets its answer.
func TestEarlierCollectionAnswersBelowTheFloor(t *testing.T) {
	const text = "String text = 'broken'; Map<Id, String> names = new Map<Id, String>{'001000000000001AAA' => 'one'}; Set<Id> ids = new Set<Id>{'001000000000001AAA'};"
	for name, source := range map[string]string{
		"Map.get":          text + "System.assertEquals(null, names.get(text)); System.assertEquals('one', names.get('001000000000001'));",
		"Map.containsKey":  text + "System.assertEquals(false, names.containsKey(text)); System.assertEquals(true, names.containsKey('001000000000001'));",
		"Map.remove":       text + "System.assertEquals(null, names.remove(text)); System.assertEquals('one', names.remove('001000000000001'));",
		"Set.remove":       text + "System.assertEquals(false, ids.remove(text)); System.assertEquals(true, ids.remove('001000000000001'));",
		"DML field names":  "Boolean failed = false; try { insert new Account(); } catch (DmlException e) { failed = true; List<String> fields = e.getDmlFieldNames(0); System.assertEquals(1, fields.size()); fields.clear(); System.assertEquals(0, fields.size()); fields.add('Name'); fields.addAll(new List<String>{'Phone'}); fields.remove(0); System.assertEquals(1, fields.size()); } System.assert(failed);",
		"a null exception": "Exception none; Account row = new Account(); row.addError(none);",
	} {
		t.Run(name, func(t *testing.T) {
			for _, api := range []string{"49.0", "50.0"} {
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "50.0"})
				if err != nil {
					t.Fatal(err)
				}
				machine := New(nil)
				org := testDataOrg()
				account := org.Objects["Account"]
				field := account.Definition.Fields["Name"]
				field.Required = true
				account.Definition.Fields["Name"] = field
				org.Objects["Account"] = account
				machine.SetOrg(&org)
				machine.AnonymousSavedAPIVersion = api
				_, err = machine.Execute(program)
				if (err != nil) != (api == "50.0") {
					t.Errorf("%s: %v", api, err)
				}
			}
		})
	}
}

// In Glade 0.5.4 a null record behind an instance getter reads as null.
func TestEarlierNullRecordBehindAGetter(t *testing.T) {
	getter, err := CompileAnonymous("return null;")
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"49.0", "50.0"} {
		machine := childLookupProbeMachine("50.0")
		if err := machine.RegisterClass(Class{Name: "Holder", Fields: map[string]Field{"made": {
			Name: "made", Type: "Account", Access: "public", Property: true, HasGetter: true,
			Getter: &Method{Name: "Holder.made.get", ClassName: "Holder", ReturnType: "Account", Program: getter}}}}); err != nil {
			t.Fatal(err)
		}
		err := runSavedProbe(t, machine, "50.0", api, false, "System.assertEquals(null, new Holder().made.Id);")
		if (err != nil) != (api == "50.0") {
			t.Errorf("%s: %v", api, err)
		}
	}
}

// Only a test class or an anonymous body met the alias fault in Glade 0.5.4, on
// the Contacts of an Account in an inline query.
func TestEarlierChildAliasFaultBelowTheFloor(t *testing.T) {
	const (
		contacts      = "List<Account> rows = [SELECT Id, (SELECT Id, toLabel(LeadSource) AccountId FROM Contacts) FROM Account WHERE Id = :parentId];"
		opportunities = "List<Account> rows = [SELECT Id, (SELECT Id, toLabel(StageName) AccountId FROM Opportunities) FROM Account WHERE Id = :parentId];"
		dynamic       = "List<Account> rows = Database.query('SELECT Id, (SELECT Id, toLabel(LeadSource) AccountId FROM Contacts) FROM Account WHERE Id = :parentId WITH USER_MODE');"
	)
	for _, tc := range []struct {
		name, body    string
		test, earlier bool
	}{
		{"class", contacts, false, false},
		{"test class", contacts, true, true},
		{"test class opportunities", opportunities, true, false},
		{"test class dynamic", dynamic, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, api := range []string{"49.0", "50.0"} {
				err := runSavedChildLookupProbe(t, "50.0", api, tc.test, tc.body)
				assertChildLookupProbeResult(t, err, api == "50.0" || tc.earlier)
			}
		})
	}
}

// Glade 0.5.4 built a child relationship name for an owner or audit lookup.
func TestEarlierOwnerChildNamesBelowTheFloor(t *testing.T) {
	for name, body := range map[string]string{
		"getSObjects": "System.assertEquals(null, new User().getSObjects('Contacts'));",
		"JSON":        `Object row = JSON.deserializeStrict('{"Contacts":null}', User.class);`,
		"subquery":    "List<SObject> rows = Database.query('SELECT Id, (SELECT Id FROM Contacts) FROM User LIMIT 1');",
	} {
		t.Run(name, func(t *testing.T) {
			// Both orders: neither version may read what the other one kept.
			for _, order := range [][]string{{"49.0", "50.0"}, {"50.0", "49.0"}} {
				machine := childLookupProbeMachine("50.0")
				for _, api := range order {
					err := runSavedProbe(t, machine, "50.0", api, false, body)
					if (err != nil) != (api == "50.0") {
						t.Errorf("%v at %s: %v", order, api, err)
					}
				}
			}
		})
	}
}

func childLookupProbeMachine(api string) *VM {
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, name := range []string{"User", "Account", "Contact", "Opportunity"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	return machine
}

func runSavedChildLookupProbe(t *testing.T, api, saved string, test bool, body string) error {
	t.Helper()
	return runSavedProbe(t, childLookupProbeMachine(api), api, saved, test, childLookupProbeSeed+body)
}

func runSavedProbe(t *testing.T, machine *VM, api, saved string, test bool, body string) error {
	t.Helper()
	program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine.EnableTestContext()
	name := "Probe" + strings.ReplaceAll(saved, ".", "")
	method := Method{Name: name + ".observe", ClassName: name, APIVersion: api, SavedAPIVersion: saved, SourceContextBound: true, IsStatic: true, Program: program}
	if test {
		method.Modifiers = []string{"IsTest"}
	}
	if err := machine.RegisterClass(Class{Name: name, APIVersion: api, IsTest: test, Methods: map[string]Method{"observe": method}}); err != nil {
		t.Fatal(err)
	}
	_, err = machine.callMethod(method, nil, &Result{})
	return err
}

// Glade 0.5.4 refused this cast in a class of any version, and no row below 50
// accepts it.
func TestAListOfObjectsIsNoListOfStringsBeforeTheFloor(t *testing.T) {
	program, err := CompileAnonymousWithOptions("Object o = new List<Object>(); List<String> s = (List<String>) o;", CompileOptions{APIVersion: "50.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	machine.AnonymousSavedAPIVersion = "41.0"
	if _, err := machine.Execute(program); err == nil || err.Error() != "System.TypeException: Invalid conversion from runtime type List<ANY> to List<String>" {
		t.Fatal(err)
	}
}
