package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The owner of a Case or custom record can be a user or a queue. A query takes
// the fields of a user through it also in user mode, and a formula field reads
// Owner:User.Email.
//
// NATIVE owner_fields/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestOwnerFieldsNative(t *testing.T) {
	dir := "testdata/conformance/owner_fields"
	want := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if want[row["api"]] == nil {
			want[row["api"]] = map[string]string{}
		}
		want[row["api"]][row["id"]] = strings.ReplaceAll(row["outcome"], `\n`, "\n")
	}
	if len(want) != 4 {
		t.Fatalf("rows of %d versions", len(want))
	}
	for api, methods := range want {
		root := ownerFieldsProject(t, dir, api, "test:\n  permissionSets: [OfUse]\n")
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := map[string]string{}
				for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 2}).Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							got[c.ClassName+"."+c.MethodName] = c.Problem.Message
						}
					}
				}
				for id, native := range methods {
					answer := strings.TrimPrefix(got[id], "Assertion Failed: ")
					if !strings.HasPrefix(answer, "OBS\n") {
						t.Errorf("%s: %q", id, got[id])
						continue
					}
					if strings.HasPrefix(id, "OfTest.formula") {
						// The capture hides the address of the made user.
						if answer = strings.ReplaceAll(answer, "made@example.invalid", "USER"); answer != native {
							t.Errorf("%s:\n%s\nwant\n%s", id, answer, native)
						}
						continue
					}
					if strings.Contains(native, "=> !") {
						t.Fatalf("%s: Salesforce refused a query: %s", id, native)
					}
					if strings.Contains(answer, "=> !") {
						t.Errorf("%s: a query is refused\n%s", id, answer)
					}
				}
			})
		}
	}
}

func ownerFieldsProject(t *testing.T, dir, api, config string) string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(filepath.Join(dir, "force-app"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), string(body))
		if kind := map[string]string{".cls": "ApexClass", ".trigger": "ApexTrigger"}[filepath.Ext(path)]; kind != "" {
			writeFile(t, filepath.Join(root, rel+"-meta.xml"), `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	if config != "" {
		writeFile(t, filepath.Join(root, "glade.yml"), config)
	}
	return root
}

// nameFieldAnswers reads "answer <= item, item" lines into an answer for each
// item.
func nameFieldAnswers(outcome string) map[string]string {
	answers := map[string]string{}
	outcome = strings.TrimPrefix(strings.ReplaceAll(outcome, `\n`, "\n"), "Assertion Failed: ")
	for line := range strings.SplitSeq(outcome, "\n") {
		if answer, items, ok := strings.Cut(line, " <= "); ok {
			for item := range strings.SplitSeq(items, ", ") {
				answers[item] = answer
			}
		}
	}
	return answers
}

// Behind a lookup to several objects a query reads the entity Name. In user
// mode the user needs the lookup, and for a profile, role or record type the
// right to read that object. gaps.tsv lists the answers of Glade that differ.
//
// A is the administrator, B a Standard User, C and D have Minimum Access.
//
// NATIVE owner_name_fields/org.tsv istest 62.0, 67.0, 68.0
func TestNameFieldsNative(t *testing.T) {
	dir := "testdata/conformance/owner_name_fields"
	type item struct{ id, api, item string }
	gaps := map[item][2]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
			for api := range strings.FieldsSeq(row["apis"]) {
				gaps[item{row["id"], api, row["item"]}] = [2]string{row["native"], row["glade"]}
			}
		}
	}
	// Data that a user may not read is never shown: in user mode no listed gap may
	// give a value where Salesforce gives none, nor take a query of a restricted
	// user that Salesforce refuses. Glade lets the administrator (A) read a custom
	// field that nobody was granted: docs/KNOWN-ISSUES.md.
	administrator := map[string]bool{"Case Account.Secret__c": true, "Case Contact.Secret__c": true}
	for key, gap := range gaps {
		if key.api == "62.0" && !strings.Contains(key.id, ".user_") {
			continue // system mode
		}
		admin := strings.HasPrefix(key.id, "OfpTestA.")
		if gap[1] == "ok, value" && gap[0] != gap[1] && !(admin && strings.HasSuffix(key.id, "_controls") && administrator[key.item]) {
			t.Errorf("%s %s %s: Glade shows a value, Salesforce %s", key.id, key.api, key.item, gap[0])
		}
		if !admin && strings.HasPrefix(gap[0], "!") && !strings.HasPrefix(gap[1], "!") {
			t.Errorf("%s %s %s: Glade takes what Salesforce refuses", key.id, key.api, key.item)
		}
	}
	want := map[string]map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if want[row["api"]] == nil {
			want[row["api"]] = map[string]map[string]string{}
		}
		want[row["api"]][row["id"]] = nameFieldAnswers(row["outcome"])
	}
	for api, methods := range want {
		root := ownerFieldsProject(t, dir, api, "")
		t.Run(api, func(t *testing.T) {
			got := map[string]string{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						got[c.ClassName+"."+c.MethodName] = c.Problem.Message
					}
				}
			}
			for id, items := range methods {
				answers := nameFieldAnswers(got[id])
				if len(answers) == 0 {
					t.Errorf("%s: no answers: %.400q", id, got[id])
					continue
				}
				for name, native := range items {
					key := item{id, api, name}
					gap, listed := gaps[key]
					switch {
					case listed && answers[name] == native:
						t.Errorf("%s %s: listed in gaps.tsv and answers like Salesforce", id, name)
					case listed && gap != [2]string{native, answers[name]}, !listed && answers[name] != native:
						t.Errorf("DIFFERS\t%s\t%s\t%s\t%s\t%s", id, api, name, native, answers[name])
					}
				}
			}
		})
	}
}

// Behind Who the e-mail address, phone and title of a contact are null in user
// mode, for a user with the right to them as for one without it. No clause tells
// them, and neither does a locator, which reads its rows later.
//
// NATIVE owner_name_fields/org.tsv OfpTestB, OfpTestE user_TaskWho and user_clauses istest 62.0, 67.0, 68.0
func TestPersonColumnsBehindWho(t *testing.T) {
	const main = "force-app/main/default"
	const grants = `<fieldPermissions><editable>false</editable><field>Task.WhoId</field><readable>true</readable></fieldPermissions><userPermissions><enabled>true</enabled><name>ActivitiesAccess</name></userPermissions>` +
		`<objectPermissions><allowCreate>false</allowCreate><allowDelete>false</allowDelete><allowEdit>false</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>Account</object><viewAllRecords>false</viewAllRecords></objectPermissions>` +
		`<objectPermissions><allowCreate>false</allowCreate><allowDelete>false</allowDelete><allowEdit>false</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>Contact</object><viewAllRecords>false</viewAllRecords></objectPermissions>` +
		`<objectPermissions><allowCreate>false</allowCreate><allowDelete>false</allowDelete><allowEdit>false</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>Lead</object><viewAllRecords>false</viewAllRecords></objectPermissions>`
	const fields = `<fieldPermissions><editable>false</editable><field>Contact.Email</field><readable>true</readable></fieldPermissions><fieldPermissions><editable>false</editable><field>Lead.Email</field><readable>true</readable></fieldPermissions>`
	for _, api := range []string{"62.0", "67.0"} {
		mode := ""
		if api == "62.0" {
			mode = " WITH USER_MODE"
		}
		root := deployedProfileProject(t, "", nil, strings.ReplaceAll(`
 static void probe(String setName) {
     User actor;
     System.runAs(me()) { actor = mk('Minimum Access - Salesforce'); }
     System.runAs(me()) { insert new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id); }
     Contact c = new Contact(LastName='c', Email='secret@example.invalid', Title='t', Phone='1', OwnerId=actor.Id); insert c;
     insert new Task(Subject='s', WhoId=c.Id, OwnerId=actor.Id);
     List<String> r = new List<String>();
     System.runAs(actor) {
         for (Task t : Database.query('SELECT Who.Email, Who.Title, Who.Phone, Who.LastName FROM TaskMODE')) {
             r.add(t.Who.Email + '/' + t.Who.Title + '/' + t.Who.Phone + '/' + t.Who.LastName);
         }
         for (String filter : new List<String>{ 'Who.Email != null', 'Who.Email = \'secret@example.invalid\'', 'Who.Email LIKE \'s%\'', 'Who.Phone = \'1\'' }) {
             r.add(String.valueOf(Database.query('SELECT Id FROM Task WHERE ' + filter + 'MODE').size()));
         }
         r.add(String.valueOf(Database.query('SELECT Id, (SELECT Id FROM Tasks WHERE Who.Email != null) FROM ContactMODE')[0].getSObjects('Tasks') == null));
         Database.QueryLocatorIterator rows = Database.getQueryLocator('SELECT Who.Email, Who.LastName FROM TaskMODE').iterator();
         while (rows.hasNext()) { Task t = (Task) rows.next(); r.add(t.Who.Email + '/' + t.Who.LastName); }
         for (AggregateResult a : Database.query('SELECT MAX(Who.Email) m, COUNT(Who.Email) n FROM TaskMODE')) r.add(a.get('m') + '/' + a.get('n'));
     }
     System.assert(false, String.join(r, ' '));
 }
 @IsTest static void without() { probe('PwLess'); }
 @IsTest static void withRight() { probe('PwMore'); }
`, "MODE", mode))
		for name, body := range map[string]string{"PwLess": grants, "PwMore": grants + fields} {
			writeFile(t, filepath.Join(root, main, "permissionsets", name+".permissionset-meta.xml"),
				`<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+name+`</label>`+body+`</PermissionSet>`)
		}
		writeFile(t, filepath.Join(root, main, "classes/DpAcc.cls-meta.xml"), fmt.Sprintf(nullOrderMeta, api))
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				const none = "null/null/null/c 0 0 0 0 true null/c null/0"
				compareMessages(t, deployedProfileMessages(t, root), map[string]string{"without": none, "withRight": none})
			})
		}
	}
}
