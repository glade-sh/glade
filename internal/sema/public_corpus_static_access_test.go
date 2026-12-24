package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

// A public project holds this code, but Salesforce does not deploy it: a static
// method cannot be called through a variable, whatever the letter case.
//
// NATIVE LowCall LowCallField ../apextest/testdata/conformance/variable-over-type/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestPublicCorpusStaticMethodCallThroughInstance(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSemaFile(t, filepath.Join(root, "StaticThroughInstance.cls"), `
public class StaticThroughInstance {
  public List<Contact> run(Set<Id> accountIds) {
    ContactSelector contactSelector = new ContactSelector();
    List<Contact> contacts = contactSelector.getContactAddressFieldsForContactAccountsIn(accountIds);
    return contacts;
  }
}
`)
	writeSemaFile(t, filepath.Join(root, "ContactSelector.cls"), `
public class ContactSelector {
  public static List<Contact> getContactAddressFieldsForContactAccountsIn(Set<Id> householdAccountIds) {
    return new List<Contact>();
  }
}
`)
	result := analyzePublicCorpusFiles(t, root, "StaticThroughInstance.cls", "ContactSelector.cls")
	want := "Static method cannot be referenced from a non static context: List<Contact> ContactSelector.getContactAddressFieldsForContactAccountsIn(Set<Id>)"
	if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != want {
		t.Fatalf("want only %q: %#v", want, result.Diagnostics)
	}
}

func TestPublicCorpusAllowsDocumentInstanceFieldAssignmentsRegardlessOfWarmup(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files []string
	}{
		{"writer alone", []string{"DocumentWriter.cls"}},
		{"warmup before writer", []string{"Document.cls", "DocumentWriter.cls"}},
		{"writer before warmup", []string{"DocumentWriter.cls", "Document.cls"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSemaFile(t, filepath.Join(root, "DocumentWriter.cls"), `
public class DocumentWriter {
  public static void write(Id folderId, Blob body) {
    Document document = new Document();
    document.FolderId = folderId;
    document.Body = body;
  }
}
`)
			writeSemaFile(t, filepath.Join(root, "Document.cls"), `
public class Document {
  public String description;
}
`)
			result := analyzePublicCorpusWithSchema(t, root, schema.Schema{Objects: []schema.Object{{Name: "Archive__c"}}}, tc.files...)
			assertNoDiagnosticContaining(t, result, "GLADESEMA027", "static fields cannot be accessed through an instance")
		})
	}
}
