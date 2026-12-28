package vm

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMetadataDeploymentKeepsStoredIdentities(t *testing.T) {
	const source = `
Metadata.DeployContainer batch = new Metadata.DeployContainer();
for (String name : new List<String>{'Alpha__c','Beta__c','Zebra__c'}) {
    Metadata.CustomObject obj = new Metadata.CustomObject();
    obj.fullName = name;
    batch.addMetadata(obj);
}
for (String name : new List<String>{'Alpha.First','Beta.Second','Zebra.Next'}) {
    Metadata.CustomMetadata row = new Metadata.CustomMetadata();
    row.fullName = name;
    batch.addMetadata(row);
}
Id job = Metadata.Operations.enqueueDeployment(batch, null);
System.assert(Metadata.Operations.checkDeployStatus(job,true).success);
SObject added = Schema.getGlobalDescribe().get('Alpha__c').newSObject();
added.put('Name', 'New');
insert added;
`
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer SetBoundTier(tier == "bound")()
			org := storage.NewOrgState()
			prefixes := storage.AssignDeterministicPrefixes([]string{"Zebra__c", "Zebra__mdt"}, nil)
			saved := map[string]storage.ID{}
			for _, name := range []string{"Zebra__c", "Zebra__mdt"} {
				state := storage.NewObjectState(storage.ObjectDefinition{APIName: name, KeyPrefix: prefixes[name]})
				id := storage.ID(storage.ID18(prefixes[name] + "000000000001"))
				saved[name] = id
				state.PutRecord(id, storage.Record{ID: id, Object: name, Fields: map[string]storage.Value{
					"Name": storage.StringValue("Kept"), "DeveloperName": storage.StringValue("Kept"),
				}})
				org.Objects[name] = state
			}
			store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "data.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			org, err = store.Load()
			if err != nil {
				t.Fatal(err)
			}
			runStoredMethod(t, &org, source, tier)
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			org, err = store.Load()
			if err != nil {
				t.Fatal(err)
			}
			for name, id := range saved {
				state := org.Objects[name]
				if state.Definition.KeyPrefix != prefixes[name] || state.Records[id].Fields["Name"].String != "Kept" {
					t.Errorf("deployment displaced %s", name)
				}
			}
			owners := map[string]string{}
			for _, name := range []string{"Zebra__c", "Alpha__c", "Beta__c", "Zebra__mdt", "Alpha__mdt", "Beta__mdt"} {
				state := org.Objects[name]
				prefix := state.Definition.KeyPrefix
				if len(prefix) != 3 || owners[prefix] != "" {
					t.Errorf("%s shares prefix %q with %s", name, prefix, owners[prefix])
				}
				owners[prefix] = name
				for id := range state.Records {
					if string(id[:3]) != prefix {
						t.Errorf("wrong record prefix for %s", name)
					}
				}
			}
			if len(org.Objects["Alpha__c"].Records) != 1 {
				t.Error("missing new object row")
			}
			metadata := org.Objects["Zebra__mdt"].Records
			if len(metadata) != 2 || metadata[saved["Zebra__mdt"][:15]].ID != "" {
				t.Error("metadata insert reused an occupied 18-character identity")
			}
		})
	}
}

func TestMetadataDeploymentReservesImportedPrefixes(t *testing.T) {
	org := storage.NewOrgState()
	add := func(name, prefix string, ids ...storage.ID) {
		state := storage.NewObjectState(storage.ObjectDefinition{APIName: name, KeyPrefix: prefix})
		for _, id := range ids {
			state.PutRecord(id, storage.Record{ID: id, Object: name})
		}
		org.Objects[name] = state
	}
	add("Saved__c", "a0Z", "a00000000000001")
	add("Mixed__c", "a0Y", "a01000000000001", "a02000000000001")
	add("Empty__c", "a03")
	machine := New(nil)
	machine.SetOrg(&org)
	prefixFor := storage.DeploymentKeyPrefixes(&org)
	for _, name := range []string{"Alpha__c", "Earlier__c", "Alpha__c"} {
		if err := machine.applyCustomObjectDeployment(metadataDeployItem("Metadata.CustomObject", map[string]string{"fullName": name}), prefixFor); err != nil {
			t.Fatal(err)
		}
		prefix := org.Objects[name].Definition.KeyPrefix
		if prefix == "a00" || prefix == "a01" || prefix == "a02" || prefix == "a03" || len(prefix) != 3 {
			t.Errorf("%s received occupied prefix %q", name, prefix)
		}
	}
	if org.Objects["Saved__c"].Definition.KeyPrefix != "a00" || org.Objects["Mixed__c"].Definition.KeyPrefix != "a0Y" || org.Objects["Empty__c"].Definition.KeyPrefix != "a03" {
		t.Error("unambiguous imported rows should own their prefix and mixed rows should keep their definition")
	}
}

func runStoredMethod(t *testing.T, org *storage.OrgState, source, tier string) {
	t.Helper()
	machine := New(nil)
	machine.SetTraceEnabled(false)
	machine.SetOrg(org)
	body, err := CompileAnonymous(source)
	if err != nil {
		t.Fatal(err)
	}
	body.Source = source
	method := Method{Name: "LocalWriter.save", ClassName: "LocalWriter", IsStatic: true, ReturnType: "void", APIVersion: "68.0", Program: body}
	if err := machine.RegisterClass(Class{Name: "LocalWriter", Methods: map[string]Method{"save": method}}); err != nil {
		t.Fatal(err)
	}
	machine.FreezeClassLookup()
	call, err := CompileAnonymous("LocalWriter.save();")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(call); err != nil {
		t.Fatal(err)
	}

	if (len(machine.boundFrames) > 0) != (tier == "bound") {
		t.Fatalf("method did not run in the %s tier", tier)
	}
}
