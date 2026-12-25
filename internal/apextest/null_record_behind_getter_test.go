package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// The null record of a static getter throws when a field of it is read. The
// captured rows are OneT.nullRecords and OneT.nullRecordsInInstance of
// getter_that_throws. These are null records on other ways, which stay: an empty
// lookup of a queried or a new record reads as null, also behind a static getter.
func TestFieldOfNullRecordBehindStaticGetter(t *testing.T) {
	const class = `public class Shelf {
	public static Account none { get { return null; } }
	public static Contact found { get { return [SELECT Id, AccountId, Account.Name, Account.Owner.Name FROM Contact LIMIT 1]; } }
	public static Contact made { get { return new Contact(LastName = 'a'); } }
}`
	forms := []struct{ name, expression, want string }{
		{"staticGetter", "Shelf.none.Name", "thrown"},
		{"staticGetterParent", "Shelf.none.Owner.Name", "thrown"},
		{"staticGetterSafe", "Shelf.none?.Name", "null"},
		{"queriedParent", "Shelf.found.Account.Name", "null"},
		{"queriedGrandparent", "Shelf.found.Account.Owner.Name", "null"},
		{"newRecordParent", "Shelf.made.Account.Name", "null"},
		{"queriedParentOfVariable", "c.Account.Name", "null"},
		{"queriedParentOfList", "[SELECT Id, Account.Name FROM Contact][0].Account.Name", "null"},
	}
	test := "@IsTest private class ShelfTest {\n\t@TestSetup static void seed() { insert new Contact(LastName = 'a'); }\n"
	for _, form := range forms {
		test += "\t@IsTest static void " + form.name + "() { Contact c = Shelf.found; String out; try { out = '' + " + form.expression + "; } catch (NullPointerException e) { out = 'thrown'; } System.debug(out); }\n"
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for name, source := range map[string]string{"Shelf": class, "ShelfTest": test + "}\n"} {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			said := map[string]string{}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			if got := run.Summary(); got.Passed != len(forms) {
				t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
			}
			for _, form := range forms {
				if said[form.name] != form.want {
					t.Errorf("%s: got %s, want %s", form.name, said[form.name], form.want)
				}
			}
		})
	}
}

// Every place that can hold a null record, and every kind of field. The place
// behind an object reads as null, except the Id; every other place throws. A
// getter runs once, also in the bind of a query. Salesforce gives these answers in
// two orgs at API 50.0, 62.0, 67.0 and 68.0 (capture null_record_behind_a_getter).
// gaps holds the answers of Glade that differ.
func TestFieldOfNullRecordByPlace(t *testing.T) {
	fields := map[string]string{"Id": ".Id", "Name": ".Name", "ParentId": ".Parent.Id", "ParentName": ".Parent.Name", "Custom": ".Extra__c"}
	places := []struct {
		name, in, expression string // in is the method of Cellar that reads it, "" for another class
		asked                string
		behindObject         bool
	}{
		{"staticGetter", "", "Cellar.none", "1", false},
		{"staticAuto", "", "Cellar.noneAuto", "0", false},
		{"staticField", "", "Cellar.noneField", "0", false},
		{"method", "", "Cellar.getNone()", "1", false},
		{"local", "", "a", "0", false},
		{"element", "", "all[0]", "0", false},
		{"mapGet", "", "byName.get('x')", "0", false},
		{"bareStaticGetter", "static", "none", "1", false},
		{"bareStaticGetterInInstance", "instance", "none", "1", false},
		{"bareOwnGetter", "instance", "ownNone", "1", false},
		{"bareOwnAuto", "instance", "ownAuto", "0", false},
		{"bareOwnField", "instance", "ownField", "0", false},
		{"ownGetterOfVariable", "", "o.ownNone", "1", true},
		{"ownAutoOfVariable", "", "o.ownAuto", "0", true},
		{"ownFieldOfVariable", "", "o.ownField", "0", true},
		{"ownGetterOfThis", "instance", "this.ownNone", "1", true},
		{"ownGetterOfStaticObject", "", "Cellar.good.ownNone", "1", true},
	}
	// The getter of a member marks its null as the null of an empty lookup.
	gaps := map[string]string{
		"bareOwnGetterId": "null 1", "bareOwnGetterName": "null 1", "bareOwnGetterParentId": "null 1", "bareOwnGetterParentName": "null 1", "bareOwnGetterCustom": "null 1",
		"ownGetterOfVariableId": "null 1", "ownGetterOfThisId": "null 1", "ownGetterOfStaticObjectId": "null 1",
	}
	const thrown = "System.NullPointerException Attempt to de-reference a null object"
	want := map[string]string{}
	methods, tests := "", ""
	add := func(name, in, expression, answer string) {
		want[name] = answer
		body := "String out; asked = 0; Account a; List<Account> all = new List<Account>{ null }; Map<String, Account> byName = new Map<String, Account>(); try { out = '' + " + expression + "; } catch (Exception e) { out = e.getTypeName() + ' ' + e.getMessage(); } "
		switch in {
		case "":
			tests += "\t@IsTest static void " + name + "() { Cellar o = new Cellar(); " + strings.ReplaceAll(body, "asked = 0", "Cellar.asked = 0") + "System.debug(out + ' ' + Cellar.asked); }\n"
			return
		case "static":
			methods += "\tpublic static String " + name + "() { " + body + "return out + ' ' + asked; }\n"
			tests += "\t@IsTest static void " + name + "() { System.debug(Cellar." + name + "()); }\n"
		case "instance":
			methods += "\tpublic String " + name + "() { " + body + "return out + ' ' + asked; }\n"
			tests += "\t@IsTest static void " + name + "() { System.debug(new Cellar()." + name + "()); }\n"
		}
	}
	for _, place := range places {
		for field, path := range fields {
			answer := thrown
			if place.behindObject && field != "Id" {
				answer = "null"
			}
			add(place.name+field, place.in, place.expression+path, answer+" "+place.asked)
		}
	}
	add("bindStaticId", "", "[SELECT COUNT() FROM Account WHERE Id = :Cellar.none.Id]", thrown+" 1")
	add("bindStaticName", "", "[SELECT COUNT() FROM Account WHERE Name = :Cellar.none.Name]", thrown+" 1")
	add("bindBareStatic", "static", "[SELECT COUNT() FROM Account WHERE Name = :none.Name]", thrown+" 1")
	add("bindOwnOfVariable", "", "[SELECT COUNT() FROM Account WHERE Site = :o.ownNone.Site]", "1 1")
	add("nullObject", "", "Cellar.noneObject.text", thrown+" 1")
	class := `public class Cellar {
	public static Integer asked = 0;
	public String text = 'text';
	public static Account none { get { asked++; return null; } }
	public static Account noneAuto { get; set; }
	public static Account noneField;
	public static Account getNone() { asked++; return null; }
	public static Cellar good = new Cellar();
	public static Cellar noneObject { get { asked++; return null; } }
	public Account ownNone { get { asked++; return null; } }
	public Account ownAuto { get; set; }
	public Account ownField;
` + methods + "}\n"
	test := "@IsTest private class CellarTest {\n\t@TestSetup static void seed() { insert new Account(Name = 'a'); }\n" + tests + "}\n"
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/Extra__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Extra__c</fullName><label>Extra</label><length>20</length><type>Text</type></CustomField>`)
			for name, source := range map[string]string{"Cellar": class, "CellarTest": test} {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			said := map[string]string{}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			if got := run.Summary(); got.Passed != len(want) {
				t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
			}
			for name, answer := range want {
				gap, listed := gaps[name]
				switch got := said[name]; {
				case listed && got == answer:
					t.Errorf("%s is listed as a gap and answers like Salesforce", name)
				case listed && got != gap || !listed && got != answer:
					t.Errorf("DIFFERS\t%s\t%s\t%s", name, answer, got)
				}
			}
		})
	}
}
