package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A packaged object without metadata is another object than the project's own
// object of the same local name. The project's own prefix names the same object.
func TestSemiJoinPackagedObjectIsNotItsLocalTwin(t *testing.T) {
	quote := schema.Object{Name: "Quote__c", Fields: []schema.Field{
		{Name: "Pkg_Quote__c", Type: "Lookup", ReferenceTo: []string{"SBQQ__Quote__c"}, RelationshipName: "Pkg"},
		{Name: "Parent__c", Type: "Lookup", ReferenceTo: []string{"Quote__c"}, RelationshipName: "Parents"},
		{Name: "Code__c", Type: "Text"},
	}}
	declared := map[string]bool{"quote__c.pkg_quote__c": true, "quote__c.parent__c": true, "quote__c.code__c": true}
	for _, tc := range []struct {
		namespace, query string
		refused          bool
	}{
		{"", "SELECT Id FROM Quote__c WHERE Pkg_Quote__c IN (SELECT Id FROM SBQQ__Quote__c)", false},
		{"", "SELECT Id FROM Quote__c WHERE Id IN (SELECT Local__c FROM SBQQ__Quote__c)", false},
		{"", "SELECT Id FROM SBQQ__Quote__c WHERE Id IN (SELECT Pkg_Quote__c FROM Quote__c)", false},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Parent__c FROM SBQQ__Quote__c)", false},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Code__c FROM SBQQ__Quote__c)", false},
		{"", "SELECT Id FROM SBQQ__Quote__c WHERE Code__c IN (SELECT Id FROM Account)", false},
		{"", "SELECT Id FROM Quote__c WHERE Code__c IN (SELECT Id FROM Account)", true},
		{"", "SELECT Id FROM Quote__c WHERE Parent__c IN (SELECT Id FROM Quote__c)", true},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Code__c FROM Quote__c)", true},
		{"own", "SELECT Id FROM Quote__c WHERE Parent__c IN (SELECT Id FROM own__Quote__c)", true},
		{"own", "SELECT Id FROM Quote__c WHERE Pkg_Quote__c IN (SELECT Id FROM SBQQ__Quote__c)", false},
	} {
		index := typesys.Index{Project: typesys.ProjectInfo{Namespace: tc.namespace, DeclaredPackages: "SBQQ"}, Objects: []schema.Object{quote, {Name: "Account"}}}
		checker := newQuerySemanticsChecker(index)
		checker.declaredCustomFields = declared
		refused := ""
		for _, item := range checker.checkFile("", "public class Q { public static void run() { List<SObject> r = ["+tc.query+"]; } }") {
			if strings.Contains(item.Message, "same object type") || strings.Contains(item.Message, "semi join") || strings.Contains(item.Message, "The left operand field") {
				refused = item.Message
			}
		}
		if (refused != "") != tc.refused {
			t.Errorf("namespace %q: %s\nrefused = %q, want refused %t", tc.namespace, tc.query, refused, tc.refused)
		}
	}
}
