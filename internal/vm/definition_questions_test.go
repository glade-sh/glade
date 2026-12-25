package vm

import (
	"runtime"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The kept answers of a shared schema are those of a private one, whatever the
// spelling, the namespace and the order of the questions.
func TestDefinitionQuestionsOnASharedSchema(t *testing.T) {
	build := func(namespace string) storage.OrgState {
		org := testDataOrg()
		org.Namespace = namespace
		org.Objects["Visit__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: "Visit__c",
			Fields: map[string]storage.Field{
				"Site__c":      {APIName: "Site__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
				"ns__Host__c":  {APIName: "ns__Host__c", Type: storage.FieldReference, ReferenceTo: []string{"Contact"}},
				"Old__c":       {APIName: "Old__c", Type: "Lookup"},
				"OwnerId":      {APIName: "OwnerId", Type: storage.FieldReference, ReferenceTo: []string{"User"}},
				"Notes__c":     {APIName: "Notes__c", Type: storage.FieldString},
				"Another__c":   {APIName: "Another__c", Type: storage.FieldReference, ReferenceTo: []string{"Account", "Contact"}},
				"ns2__Twin__c": {APIName: "ns2__Twin__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}},
				"ns3__Twin__c": {APIName: "ns3__Twin__c", Type: storage.FieldReference, ReferenceTo: []string{"Contact"}},
			},
			Relations: []storage.Relationship{
				{Field: "", ParentRelationship: "Loose__r"},
				{Field: "Site__c", ParentObjects: []string{"Account"}, ParentRelationship: "Place__r"},
				{Field: "Site__c", ParentObjects: []string{"Contact"}, ParentRelationship: "Site__r"},
			},
		}}
		return org
	}
	names := []string{"Site__r", "site__R", "Place__r", "Loose__r", "Host__r", "ns__Host__r", "Old__r", "Owner", "owner", "OwnerId",
		"Notes__c", "Notes__r", "Another__r", "Twin__r", "Missing__r", "Missing", "Site", "Site__c", "UserRecordAccess"}
	for _, namespace := range []string{"", "ns"} {
		private := New(nil)
		org := build(namespace)
		private.SetOrg(&org)
		template := storage.NewRuntimeTemplate(build(namespace))
		PrimeRuntimeTemplateSchema(&template)
		shared := New(nil)
		sharedOrg := template.CloneRuntimeOrg()
		shared.SetOrg(&sharedOrg)
		definition := sharedOrg.Objects["Visit__c"].Definition
		for range 3 {
			for _, name := range names {
				type answers struct {
					object, field, parent, synthetic string
					objectOK, fieldOK, parentOK, ok  bool
					named                            bool
				}
				ask := func(machine *VM) (out answers) {
					definition := machine.Org.Objects["Visit__c"].Definition
					out.object, out.objectOK = machine.parentRelationshipObjectType("Visit__c", name)
					out.field, out.fieldOK = machine.parentRelationshipField("Visit__c", name)
					parent, ok := machine.parentRelationshipMetadata("Visit__c", name)
					out.parent, out.parentOK = parent.Field, ok
					synthetic, ok := machine.syntheticParentRelationship(definition, name)
					out.synthetic, out.ok = synthetic.Field, ok
					out.named = machine.isParentRelationshipField(definition, name)
					return out
				}
				if want, got := ask(private), ask(shared); want != got {
					t.Fatalf("namespace %q, %s: %+v, want %+v", namespace, name, got, want)
				}
			}
		}
		asked, restore := 0, storage.SetNameVerification(false)
		for range 2 {
			storage.AskDefinition(&definition, 200, namespace, "x", func() storage.DefinitionAnswer {
				asked++
				return storage.DefinitionAnswer{}
			})
		}
		restore()
		runtime.KeepAlive(&template)
		if asked != 1 {
			t.Fatalf("the shared definition was asked %d times", asked)
		}
	}
}

// A field that Apex deploys while the tests of a run share the answers about
// names: the test that deploys it sees it, also in place of a field with the
// same name, and the others do not.
func TestDeployedFieldIsKnownByName(t *testing.T) {
	org := testDataOrg()
	org.Objects["Visit__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Visit__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
		"Name": {APIName: "Name", Type: storage.FieldString}, "Site__c": {APIName: "Site__c", Type: storage.FieldString},
	}}}
	base, template := describeSharePrimedBaseWithOrg(t, org)
	deploying, other := describeShareClone(base, template), describeShareClone(base, template)
	type answers struct{ site, host, spelled string }
	ask := func(machine *VM) (out answers) {
		out.site, _ = machine.parentRelationshipField("Visit__c", "Site__r")
		out.host, _ = machine.parentRelationshipField("Visit__c", "Host__r")
		if _, field, ok := machine.sObjectFieldDefinition("Visit__c", "HOST__c"); ok {
			out.spelled = field.APIName
		}
		return out
	}
	if definition := deploying.Org.Objects["Visit__c"].Definition; !storage.KeepsDefinitionNames(&definition) {
		t.Fatal("the answers about the shared schema are not kept")
	}
	before := ask(deploying)
	if again := ask(other); again != before || before.site != "" || before.host != "" {
		t.Fatalf("before the deployment: %+v and %+v", before, again)
	}
	for _, name := range []string{"Visit__c.Site__c", "Visit__c.Host__c"} {
		if err := deploying.applyCustomFieldDeployment(metadataDeployItem("Metadata.CustomField", map[string]string{"fullName": name, "type": "Lookup", "referenceTo": "Account"})); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if got, want := ask(deploying), (answers{"Site__c", "Host__c", "Host__c"}); got != want {
			t.Fatalf("after the deployment: %+v, want %+v", got, want)
		}
		if got := ask(other); got != before {
			t.Fatalf("another test sees the deployed fields: %+v", got)
		}
	}
	runtime.KeepAlive(template)
}

// A table without a counter switches off everything that is kept by its token.
func TestEveryTableOfATestOrgCountsItsWrites(t *testing.T) {
	org := testDataOrg()
	org.Objects["Visit__c"] = storage.ProjectObjectState(storage.ObjectDefinition{APIName: "Visit__c", KeyPrefix: "a01"})
	_, template := describeSharePrimedBaseWithOrg(t, org)
	clone := template.CloneRuntimeOrg()
	for name, state := range clone.Objects {
		if state.Records == nil {
			continue // The first write brings the counter.
		}
		if _, ok := state.RecordsToken(); !ok {
			t.Errorf("%s has no token", name)
		}
	}
}
