package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A variable of a for or a catch ends with its statement, and the field of the
// same name is bound after it.
//
// NATIVE soql_bind_types internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestSOQLBindHeaderVariableScope(t *testing.T) {
	const query = "List<Account> a = [SELECT Id FROM Account LIMIT :n];"
	for _, test := range []struct{ body, want string }{
		{"for (Long n : ls) { } " + query, "Integer"},
		{"for (Long n = 0; n < 1; n++) { } " + query, "Integer"},
		{"for (Long i = 0, n = f(1); n < 1; n++) { if (true) { } } " + query, "Integer"},
		{"for (Long n : ls) System.debug(n); " + query, "Integer"},
		{"for (Long n : ls) if (n > 1) { } " + query, "Integer"},
		{"try { } catch (Exception n) { } " + query, "Integer"},
		{"for (Long n : ls) " + query, "Long"},
		{"for (Long n : ls) { " + query + " }", "Long"},
		{"for (Long n : ls) { for (String s : new List<String>()) { } " + query + " }", "Long"},
		{"for (Long n : ls) if (n > 1) { } else " + query, "Long"},
		{"for (Long n : ls) if (n > 1) f(n); else " + query, "Long"},
		{"Set<Long> x; for (Long n : ls) if (n > 1) x = new Set<Long>{ n }; else " + query, "Long"},
		{"Long[] x; for (Long n : ls) if (n > 1) x = new Long[]{ n }; else " + query, "Long"},
		{"for (Long n : ls) if (n > 1) do { } while (n > 1); else " + query, "Long"},
		{"for (Long n : ls) if (n > 1) try { } catch (Exception e) { } finally { } else " + query, "Long"},
		{"for (Long n : ls) if (n > 1) System.runAs(u) { } else " + query, "Long"},
		{"for (Long n : ls) if (n > 1) switch on n { when 1 { } } else " + query, "Long"},
		{"for (Long n : ls) switch on new List<Long>{ n }.size() { when 1 { } when else { " + query + " } }", "Long"},
		{"for (Long n : ls) switch on f(new List<Long>{ n }) { when 1 { " + query + " } }", "Long"},
		{"for (Long n : ls) switch on n { when 1 { } } " + query, "Integer"},
		{"for (Long n : ls) do { } while ([SELECT count() FROM Account LIMIT :n] > 0);", "Long"},
		{"for (Long n : ls) do { } while (n > 1); " + query, "Integer"},
		{"for (Long n : ls) while (n > 1) { } " + query, "Integer"},
		{"for (Long n : ls) if (n > 1) { } else if (n > 2) { } " + query, "Integer"},
		{"for (Long n : ls) x = new Set<Long>{ n }; " + query, "Integer"},
		{"if (true) for (Long n : ls) { } else " + query, "Integer"},
		{"try { } catch (Exception n) { } finally { " + query + " }", "Integer"},
	} {
		source := "public class Probe {\n  Integer n = 5;\n  public void m(List<Long> ls) {\n    " + test.body + "\n  }\n}\n"
		got := newSemaBindingResolver(source, newSemaCodeSpans(source)).bindingsAt(strings.Index(source, ":n"))["n"]
		if got != test.want {
			t.Errorf("%s: n is %q, want %q", test.body, got, test.want)
		}
	}
}

// The type of a declared custom field is known in every project. That of an
// undeclared one is a guess from its use.
func TestSOQLBindDeclaredCustomField(t *testing.T) {
	object := schema.Object{Name: "Account", Fields: []schema.Field{{Name: "Num__c", Type: "Number"}}}
	source := "public class Probe {\n  public void m(String s) {\n    List<Account> a = [SELECT Id FROM Account WHERE Num__c = :s];\n  }\n}\n"
	const want = "Invalid bind expression type of String for column of type Decimal"
	for _, declared := range []bool{true, false} {
		var objects []schema.Object
		if declared {
			objects = append(objects, object)
		}
		found := false
		for _, d := range newQuerySemanticsChecker(typesys.Index{Objects: []schema.Object{object}}, objects...).checkFile("Probe.cls", source) {
			found = found || d.NativeMessage == want
		}
		if found != declared {
			t.Errorf("declared %v: reported %v", declared, found)
		}
	}
}

// A static member may have a type that a superclass of its class nests. No
// problem is reported for it. A nested class of its own class is known.
//
// NATIVE soql_bind_types internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestSOQLBindStaticMemberNestedType(t *testing.T) {
	class := func(name, super string, members ...typesys.MemberSymbol) typesys.TypeSymbol {
		return typesys.TypeSymbol{SourceBacked: true, Name: name, Kind: apexast.DeclarationClass, SuperClass: super, Members: members}
	}
	static := func(name, typeName string) typesys.MemberSymbol {
		return typesys.MemberSymbol{Kind: apexast.DeclarationField, Name: name, Type: typeName, Modifiers: []string{"static"}}
	}
	c := querySemanticsChecker{bindingTypes: []typesys.TypeSymbol{
		class("Base", ""), class("Base.Names", ""), class("Names", ""),
		class("Sub", "Base", static("names", "Names"), static("list", "List<Names>"), static("text", "String"), static("own", "Mine")), class("Sub.Mine", ""),
		class("Far", "Elsewhere", static("names", "Names"), static("text", "String")),
		class("Alone", "", static("names", "Names"), static("other", "Nobody")),
	}}
	for _, test := range []struct{ owner, name, want string }{
		{"Sub", "names", ""}, {"Sub", "list", ""}, {"Sub", "text", "String"}, {"Sub", "own", "Sub.Mine"},
		{"Far", "text", "String"}, {"Alone", "names", "Names"}, {"Alone", "other", ""},
	} {
		if got := c.soqlBindStaticType(test.owner, test.name, false, 0); got != test.want {
			t.Errorf("%s.%s is %q, want %q", test.owner, test.name, got, test.want)
		}
	}
}
