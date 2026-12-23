package sema

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func sameNameClassIndex(t *testing.T, api string, sources map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	var files []string
	for name, body := range sources {
		file := filepath.Join(root, name)
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	slices.Sort(files)
	return typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
}

// A relationship leads to an SObject, also when the project has a class with
// the name of that SObject.
func TestRelationshipIgnoresClassOfTheSameName(t *testing.T) {
	t.Parallel()
	forms := map[string]string{
		"variable":           `Object f(Schema.User u) { return u.UserRole.Name; }`,
		"safe field":         `Object f(Schema.User u) { return u.UserRole?.Name; }`,
		"safe root":          `Object f(Schema.User u) { return u?.UserRole.Name; }`,
		"safe both":          `Object f(Schema.User u) { return u?.UserRole?.Name; }`,
		"parentheses":        `Object f(Schema.User u) { return (u.UserRole).Name; }`,
		"safe class":         `Object f(Schema.AsyncApexJob j) { return j?.ApexClass.Name; }`,
		"call":               `Object f(List<Schema.AsyncApexJob> j) { return j.get(0).ApexClass.Name; }`,
		"index":              `Object f(List<Schema.AsyncApexJob> j) { return j[0].ApexClass.Name; }`,
		"map":                `Object f(Map<Id, Schema.AsyncApexJob> j) { return j.get(null).ApexClass.Name; }`,
		"cast":               `Object f(SObject j) { return ((Schema.AsyncApexJob) j).ApexClass.Name; }`,
		"ternary":            `Object f(Schema.AsyncApexJob j) { return (j == null ? j : j).ApexClass.Name; }`,
		"query":              `Object f() { return [SELECT ApexClass.Name FROM AsyncApexJob LIMIT 1].ApexClass.Name; }`,
		"two steps":          `Object f(List<Schema.User> u) { return u.get(0).Profile.UserLicense.Name; }`,
		"two steps safe":     `Object f(Schema.User u) { return u?.Profile?.UserLicense?.Name; }`,
		"account":            `Object f(List<Schema.Contact> c) { return c.get(0).Account.Industry; }`,
		"account safe":       `Object f(Schema.Contact c) { return c?.Account?.Name; }`,
		"account owner":      `Object f(Schema.Contact c) { return c?.Account?.Owner?.Name; }`,
		"contact":            `Object f(List<Schema.Case> c) { return c[0].Contact.Email; }`,
		"contact safe":       `Object f(Schema.Case c) { return c.Contact?.Email; }`,
		"case":               `Object f(List<Schema.CaseComment> c) { return c.get(0).Parent.CaseNumber; }`,
		"group":              `Object f(List<Schema.GroupMember> g) { return g.get(0).Group.DeveloperName; }`,
		"group safe":         `Object f(Schema.GroupMember g) { return g?.Group?.DeveloperName; }`,
		"user":               `Object f(List<Schema.Account> a) { return a.get(0).CreatedBy.Email; }`,
		"user safe":          `Object f(Schema.Account a) { return a?.CreatedBy?.Email; }`,
		"call on the field":  `Object f(Schema.User u) { return u.UserRole?.Name.length(); }`,
		"constructor":        `Object f() { return new Schema.AsyncApexJob().ApexClass.Name; }`,
		"custom":             `Object f(List<Widget__c> w) { return w.get(0).Ref__r.Name; }`,
		"custom safe":        `Object f(Widget__c w) { return w?.Ref__r?.Name; }`,
		"loop":               `Object f(List<Schema.AsyncApexJob> l) { for (Schema.AsyncApexJob j : l) { return j?.ApexClass?.Name; } return null; }`,
		"method result":      `Schema.AsyncApexJob one() { return null; } Object f() { return one().ApexClass.Name; }`,
		"get":                `Object f(Schema.Contact c) { return c.Account.get('Name'); }`,
		"safe get":           `Object f(Schema.Contact c) { return c.Account?.get('Name'); }`,
		"object type":        `Object f(Schema.Contact c) { return c.Account.getSObjectType(); }`,
		"put":                `void f(Schema.Account a) { a.Contacts[0].put('LastName', 'x'); }`,
		"child":              `Object f(Schema.Account a) { return a.Contacts[0].LastName; }`,
		"child safe":         `Object f(Schema.Account a) { return a.Contacts[0]?.LastName; }`,
		"child parent":       `Object f(Schema.Account a) { return a.Contacts.get(0).Account?.Name; }`,
		"child assigned":     `void f(Schema.Account a) { a.Contacts[0].LastName = 'x'; }`,
		"query row":          `Object f() { return [SELECT LastName FROM Contact][0]?.LastName; }`,
		"query row get":      `Object f() { return [SELECT LastName FROM Contact][0].get('LastName'); }`,
		"assigned to a text": `String f(List<Schema.AsyncApexJob> j) { String s = j.get(0).ApexClass.Name; return s; }`,
	}
	for name, form := range forms {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(name+"/"+api, func(t *testing.T) {
				t.Parallel()
				sources := map[string]string{"Reader.cls": "public class Reader {\n  " + form + "\n}\n"}
				for _, class := range []string{"User", "UserRole", "UserLicense", "ApexClass", "Profile", "Account", "Contact", "Ref"} {
					sources[class+".cls"] = "public class " + class + " {}\n"
				}
				if got := guessedFieldMessages(Analyze(sameNameClassIndex(t, api, sources))); len(got) != 0 {
					t.Errorf("problems = %q, want none", got)
				}
			})
		}
	}
}

// The class can also be an interface or a class inside the reader, and the
// reader a trigger or anonymous Apex.
func TestRelationshipIgnoresTypeOfTheSameNameEverywhere(t *testing.T) {
	t.Parallel()
	const reads = `Object o = c.Account?.Name; o = c?.Account.Name; o = xs[0].Account.Name; o = xs.get(0).Account.Name;
		o = ((Contact) x).Account.Name; o = c.Account.get('Name'); o = c.Account.getSObjectType();
		o = [SELECT Account.Name FROM Contact][0].Account.Name;`
	const reader = "public class Reader {\n  %DECLARED%\n  void run(Contact c, List<Contact> xs, SObject x) { " + reads + " }\n}\n"
	for name, sources := range map[string]map[string]string{
		"interface":       {"Account.cls": "public interface Account { void run(); }\n", "Reader.cls": strings.ReplaceAll(reader, "%DECLARED%", "")},
		"inner class":     {"Reader.cls": strings.ReplaceAll(reader, "%DECLARED%", "class Account { String foo; }")},
		"inner interface": {"Reader.cls": strings.ReplaceAll(reader, "%DECLARED%", "interface Account { void run(); }")},
		"trigger": {"Account.cls": "public class Account {}\n",
			"Reader.trigger": "trigger Reader on Contact (before update) {\n  List<Contact> xs = Trigger.new; Contact c = xs[0]; SObject x = c;\n  " + reads + "\n  o = Trigger.new[0].Account.Name;\n}\n"},
	} {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			if got := guessedFieldMessages(Analyze(sameNameClassIndex(t, api, sources))); len(got) != 0 {
				t.Errorf("%s at %s: problems = %q, want none", name, api, got)
			}
		}
	}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		index := sameNameClassIndex(t, api, map[string]string{"Account.cls": "public class Account {}\n"})
		source := `List<Contact> xs = new List<Contact>(); Contact c = new Contact(); SObject x = c; ` + reads
		if got := guessedFieldMessages(AnalyzeAnonymous(index, source, api)); len(got) != 0 {
			t.Errorf("anonymous at %s: problems = %q, want none", api, got)
		}
	}
}

// A class that shares its name with no SObject keeps its refusals.
func TestOrdinaryClassStillLacksUnknownMembers(t *testing.T) {
	t.Parallel()
	index := sameNameClassIndex(t, "68.0", map[string]string{
		"Shelf.cls":  "public class Shelf { public String foo; }\n",
		"Reader.cls": "public class Reader {\n  Object a(List<Shelf> l) { return l[0].bar; }\n  void b(Shelf s) { s.none(); }\n}\n",
	})
	want := []string{"Variable does not exist: bar", "Method does not exist or incorrect signature: void none() from the type Shelf"}
	if got := guessedFieldMessages(Analyze(index)); !slices.Equal(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
}

// The class can have a member with the name of the SObject's field: the path
// behind the relationship still runs through the SObject.
func TestRelationshipIgnoresMembersOfTheSameNamedClass(t *testing.T) {
	t.Parallel()
	const steps = `Object o = c.Account?.Owner?.Name; o = xs[0].Account.Owner.Name; o = xs.get(0).Account.Owner.Name; o = c.Account?.Name;
		o = [SELECT Account.Owner.Name FROM Contact][0].Account.Owner.Name; o = [SELECT Name FROM Account][0].Name; o = xs[0].Account.Contacts[0].LastName;
		o = xs[0].CreatedBy.Profile.Name; o = (o == null ? c.Account : xs[0].Account).Owner?.Name; o = (xs[0].Account ?? c.Account).Owner?.Name;
		xs[0].Account.Owner.LastName = 'x'; xs[0].Account.Name = 'x'; o = xs[0].Account.Phone.length(); o = c.Account.Phone.length();`
	const reader = "public class Reader {\n  void f(Schema.Contact c, List<Schema.Contact> xs) { " + steps + " }\n}\n"
	const users = "public class User { public String Profile; public String LastName; }\n"
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		for name, account := range map[string]string{
			"public":  "public class Account { public String Name; public String Owner; public Nm Phone; public List<Nm> Contacts; public class Nm { public String v; } }\n",
			"private": "public class Account { private String Name; private String Owner; private Nm Phone; private List<Nm> Contacts; public class Nm { public String v; } }\n",
		} {
			index := sameNameClassIndex(t, api, map[string]string{"Account.cls": account, "User.cls": users, "Reader.cls": reader})
			if got := guessedFieldMessages(Analyze(index)); len(got) != 0 {
				t.Errorf("%s at %s: problems = %q, want none", name, api, got)
			}
		}
		index := sameNameClassIndex(t, api, map[string]string{
			"Account.cls": "public class Account { public String Name; public String Owner; private String Site; }\n",
			"Reader.cls":  "public class Reader {\n  void f(List<Account> l) { Object o = l[0].Owner.Name; o = l[0].Site; o = new Account().Phone; }\n}\n",
		})
		want := []string{"Variable does not exist: Name", "Variable is not visible: Account.Site", "Variable does not exist: Phone"}
		if got := guessedFieldMessages(Analyze(index)); !slices.Equal(got, want) {
			t.Errorf("written names at %s: problems = %q, want %q", api, got, want)
		}
	}
}

// The ways to an SObject, every place of a class with its name and every kind
// of member in it: none of them refuses the SObject's fields and methods.
func TestSObjectIgnoresEveryClassOfItsName(t *testing.T) {
	t.Parallel()
	const members = " String Name; % String Owner; % String Manager; % String Phone; public void addError(String s) { }"
	places := map[string]func(name, body string) (declared, base string, classes map[string]string){
		"top level": func(name, body string) (string, string, map[string]string) {
			return "", "", map[string]string{name + ".cls": "public class " + name + " {" + body + "}\n"}
		},
		"inner": func(name, body string) (string, string, map[string]string) {
			return "public class " + name + " {" + body + "}", "", nil
		},
		"inherited": func(name, body string) (string, string, map[string]string) {
			return "", " extends Base", map[string]string{"Base.cls": "public virtual class Base { public class " + name + " {" + body + "} }\n"}
		},
		"interface": func(name, _ string) (string, string, map[string]string) {
			return "", "", map[string]string{name + ".cls": "public interface " + name + " { }\n"}
		},
		"enum": func(name, _ string) (string, string, map[string]string) {
			return "public enum " + name + " { Name, Owner }", "", nil
		},
	}
	for _, object := range []struct{ name, parent, field, deep string }{
		{"Account", "Contact", "Account", "Owner"}, {"Contact", "Case", "Contact", "Owner"}, {"User", "Account", "Owner", "Manager"},
	} {
		uses := func(value string) string {
			return strings.NewReplacer("$", value, "%", object.deep).Replace("o = $.Name; o = $.%.Name; $.Phone = 'x'; $.%.Phone = 'x'; $.addError('x'); o = $.get('Name'); $.put('Phone', 'x'); o = $.getSObjectType(); $.%.addError('x');\n")
		}
		var body, trigger strings.Builder
		for _, value := range []string{"p", "ps[0]", "ps.get(0)", "((" + object.parent + ") x)", "m.get('x')", "m.values()[0]", "parent()", "this.fp", "[SELECT Id FROM " + object.parent + "][0]", "(o == null ? p : ps[0])"} {
			body.WriteString(uses(value + "." + object.field))
		}
		body.WriteString(uses("[SELECT Id FROM " + object.name + "][0]"))
		body.WriteString("o = p?." + object.field + ".Name; o = p." + object.field + "?." + object.deep + "?.Name; o = [SELECT Id FROM " + object.name + "].Name;\n")
		for _, value := range []string{"Trigger.new[0]", "Trigger.old.get(0)", "Trigger.newMap.get(null)", "Trigger.oldMap.values()[0]"} {
			trigger.WriteString(uses(value))
		}
		for place, build := range places {
			for _, visibility := range []string{"", "public", "private"} {
				t.Run(object.name+"/"+place+"/"+visibility, func(t *testing.T) {
					t.Parallel()
					content := ""
					if visibility != "" {
						content = strings.ReplaceAll("%"+members, "%", visibility)
					}
					declared, base, sources := build(object.name, content)
					if sources == nil {
						sources = make(map[string]string)
					}
					sources["Reader.cls"] = "public class Reader" + base + " {\n" + declared + "\n" + object.parent + " fp; " + object.parent + " parent() { return fp; }\n" +
						"void f(" + object.parent + " p, List<" + object.parent + "> ps, Map<String, " + object.parent + "> m, SObject x, Object o) {\n" + body.String() + "}\n}\n"
					sources["Reads.trigger"] = "trigger Reads on " + object.name + " (before update) {\nObject o;\n" + trigger.String() + "}\n"
					for _, api := range []string{"50.0", "68.0"} {
						if got := guessedFieldMessages(Analyze(sameNameClassIndex(t, api, sources))); len(got) != 0 {
							t.Errorf("%s: %d problems = %.900q, want none", api, len(got), got)
						}
					}
				})
			}
		}
	}
}

// A field means the type that its own class sees. The reader's inner class of
// the same name is another type, for an SObject and for a top-level class.
func TestFieldTypeIsReadInItsOwnClass(t *testing.T) {
	t.Parallel()
	const hold = "public class Hold { public % one; public List<%> all; public static % st; public static List<%> sts; public % prop { get; set; } public % get() { return one; } public Hold() { } public Hold(% one) { } public void take(% one) { } public static % pass(% one) { return one; } }\n"
	const base = "public virtual class Base { public % own; public List<%> owns; public void keep(% one) { } public % give() { return own; } }\n"
	const calls = "h.take(null); h.take(h.one); Hold.pass(null); o = Hold.pass(Hold.st); o = new Hold(null); h.get(); h.one = null; h.one = h.get(); keep(null); keep(own); super.keep(null); o = give(); own = give();\n"
	values := []string{"h.one", "h.all[0]", "h.all.get(0)", "h.prop", "h.get()", "Hold.st", "Hold.sts[0]", "new Hold().one", "((Hold) x).one", "mk().one", "hs[0].one",
		"(x == null ? h.one : h.all[0])", "(h.one ?? h.all[0])", "own", "owns[0]", "this.own", "this.owns[0]"}
	for name, forms := range map[string]struct{ typ, uses, class string }{
		"SObject":         {"Account", "o = ($).Name; o = $?.Phone; o = $.Owner.Name; $.Phone = 'x'; $.addError('x'); o = $.get('Name');", ""},
		"top-level class": {"Foo", "o = ($).nm; o = $?.nm; o = $.next.nm; $.nm = 'x'; $.go(); o = $.nm.length();", "public class Foo { public String nm; public Foo next; public void go() { } }\n"},
		"platform class":  {"HttpRequest", "o = $.getBody(); $.setBody('x'); o = $.getBody().length();", ""},
	} {
		var body strings.Builder
		body.WriteString(calls)
		for _, value := range values {
			body.WriteString(strings.ReplaceAll(forms.uses, "$", value) + "\n")
		}
		for _, inner := range []string{"class % { }", "class % { public String code; }", "interface % { }", "enum % { A }"} {
			for _, place := range []string{"own", "inherited public", "inherited private"} {
				own, middle := inner, ""
				if visibility, inherited := strings.CutPrefix(place, "inherited "); inherited {
					own, middle = "", visibility+" "+inner
				}
				sources := map[string]string{
					"Hold.cls": strings.ReplaceAll(hold, "%", forms.typ), "Base.cls": strings.ReplaceAll(base, "%", forms.typ),
					"Middle.cls": "public virtual class Middle extends Base { " + strings.ReplaceAll(middle, "%", forms.typ) + " }\n",
					"Reader.cls": "public class Reader extends Middle {\n" + strings.ReplaceAll(own, "%", forms.typ) + "\nHold mk() { return null; }\nvoid f(Hold h, List<Hold> hs, Object x) {\nObject o;\n" + body.String() + "}\n}\n",
				}
				if forms.class != "" {
					sources[forms.typ+".cls"] = forms.class
				}
				for _, api := range []string{"50.0", "68.0"} {
					if got := guessedFieldMessages(Analyze(sameNameClassIndex(t, api, sources))); len(got) != 0 {
						t.Errorf("%s, %s %s at %s: %d problems = %.900q, want none", name, place, inner, api, len(got), got)
					}
				}
			}
		}
	}
	// The names of one meaning keep their refusals beside the ambiguous one.
	index := sameNameClassIndex(t, "68.0", map[string]string{
		"Foo.cls":  "public class Foo { public String nm; }\n",
		"Hold.cls": "public class Hold { public Foo one; public static Foo st; public List<Hold> all; }\n",
		"Base.cls": "public virtual class Base { public Foo own; private class Hid { } public Hid hid; public Hid hide() { return null; } }\n",
		"Reader.cls": "public class Reader extends Base {\n  class Foo { public String code; }\n  Foo mine;\n  void f(Hold h, List<Foo> l) { Object o = h.all[0].none; o = l[0].nm; o = new Foo().nm;\n" +
			"    o = h.one.code; o = Hold.st.code; o = own.code; o = this.own.code; o = mine.nm; o = mine.code; o = hid; hide(); }\n}\n",
	})
	want := []string{
		"Variable does not exist: none", "Variable does not exist: nm", "Variable does not exist: nm",
		"Variable does not exist: code", "Variable does not exist: code", "Variable does not exist: code", "Variable does not exist: code",
		"Variable does not exist: nm", "Type is not visible: Base.Hid", "Method return type Base.Hid is not visible for: Base.Hid Base.hide()",
	}
	if got := guessedFieldMessages(Analyze(index)); !slices.Equal(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
}
