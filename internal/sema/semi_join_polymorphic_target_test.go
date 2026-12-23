package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// MERGE-BASE PIN: a polymorphic reference names no object that a semi-join
// could be compared with, so these queries compile as they did before the
// target check. A reference with a known target is still compared.
func TestSemiJoinPolymorphicTargetsStaySilent(t *testing.T) {
	zed := schema.Object{Name: "Zed__c", Fields: []schema.Field{
		{Name: "OwnerId", Type: "Lookup", ReferenceTo: []string{"Name"}, RelationshipName: "Owner"},
		{Name: "Account__c", Type: "Lookup", ReferenceTo: []string{"Account"}, RelationshipName: "Zeds"},
	}}
	checker := newQuerySemanticsChecker(typesys.Index{Objects: []schema.Object{zed, {Name: "User"}, {Name: "Account"}, {Name: "Group"}}})
	// Only a declared custom field has a certain type.
	checker.declaredCustomFields = map[string]bool{"zed__c.account__c": true}
	refused := func(query string) bool {
		for _, source := range []string{
			"List<SObject> r=[" + query + "];",
			"public class Q { public static void run() { List<SObject> r = [" + query + "]; } }",
		} {
			for _, item := range checker.checkFile("", source) {
				if strings.Contains(item.Message, "should point to the same object type") {
					return true
				}
			}
		}
		return false
	}
	for _, query := range []string{
		"SELECT Id FROM Zed__c WHERE OwnerId IN (SELECT Id FROM User WHERE IsActive = true)",
		"SELECT Id FROM Zed__c WHERE OwnerId IN (SELECT Id FROM Group)",
		"SELECT Id FROM User WHERE Id IN (SELECT OwnerId FROM Zed__c)",
		"SELECT Id FROM AccountShare WHERE UserOrGroupId IN (SELECT Id FROM User)",
		"SELECT Id, (SELECT Id FROM Zeds__r WHERE OwnerId IN (SELECT Id FROM User)) FROM Account",
	} {
		if refused(query) {
			t.Errorf("refused: %s", query)
		}
	}
	if query := "SELECT Id FROM User WHERE Id IN (SELECT Account__c FROM Zed__c)"; !refused(query) {
		t.Errorf("accepted: %s", query)
	}
}
