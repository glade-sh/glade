package vm

import (
	"runtime"
	"slices"
	"testing"
	"weak"

	"github.com/glade-sh/glade/internal/storage"
)

func temporaryMapKeySet(t *testing.T, machine *VM) uint64 {
	t.Helper()
	source := Map()
	source.Coll.GetMap()[mapKey(String("first"))] = Int(1)
	keys, handled, err := machine.callMapValueMember("", source, "keySet", nil, &Result{})
	if err != nil || !handled || keys.mapKeySetSource == nil {
		t.Fatalf("key set: handled=%t err=%v", handled, err)
	}
	return source.Ref
}

func TestMapKeySetRegistryDoesNotRetainTemporaryMaps(t *testing.T) {
	machine := New(nil)
	ref := temporaryMapKeySet(t, machine)
	for i := 0; i < 3 && machine.mapKeySetBackings[ref].Value() != nil; i++ {
		runtime.GC()
	}
	if machine.mapKeySetBackings[ref].Value() != nil {
		t.Fatal("weak registry retained an unreachable map backing")
	}
	machine.mapKeySetBinds = 64
	temporaryMapKeySet(t, machine)
	if _, present := machine.mapKeySetBackings[ref]; present {
		t.Fatal("dead registry entry was not pruned")
	}
	runtime.KeepAlive(machine)
}

func TestGlobalDescribeKeySetRefreshesOnlyOnRead(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	for i, name := range []string{"ZebraReview__c", "AlphaReview__c"} {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: name, DeploymentOrdinal: i + 1,
		}}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	call := func(receiver Value, method string, args ...Value) Value {
		t.Helper()
		value, handled, err := machine.callValueMember("", receiver, method, args, &Result{})
		if err != nil || !handled {
			t.Fatalf("%s: handled=%t err=%v", method, handled, err)
		}
		return value
	}
	holder := call(machine.globalDescribeMapValue(), "clone")
	keys := call(holder, "keySet")
	backing := keys.mapKeySetSource
	if backing == nil {
		t.Fatal("expected a live key set")
	}

	projectedVersion := backing.membersVersion
	account := call(holder, "get", String("account"))
	for range 3 {
		call(holder, "put", String("account"), account)
	}
	if backing.membersVersion != projectedVersion || backing.version == projectedVersion {
		t.Fatal("map writes should invalidate the key set without rebuilding it")
	}

	// A VM-less read still uses the deployment order of the catalog at write time.
	machine.SetOrg(nil)
	current := keys.currentMapKeySet()
	var custom []string
	for _, key := range current.Coll.GetSet() {
		if key.Text == "zebrareview__c" || key.Text == "alphareview__c" {
			custom = append(custom, key.Text)
		}
	}
	if want := []string{"zebrareview__c", "alphareview__c"}; !slices.Equal(custom, want) {
		t.Fatalf("custom key order = %v, want %v", custom, want)
	}
	if backing.membersVersion != backing.version {
		t.Fatal("read did not cache the rebuilt key set")
	}
}

func TestGlobalDescribeKeySetOrderIgnoresReplacementValues(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	for i, name := range []string{"ZebraReview__c", "AlphaReview__c"} {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: name, DeploymentOrdinal: i + 1,
		}}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymous(`
Map<String, Schema.SObjectType> holder = Schema.getGlobalDescribe().clone();
Set<String> live = holder.keySet();
Integer sizeBefore = holder.size();
holder.put('AlphaReview__c', Account.SObjectType);
holder.put('alphareview__c', Account.SObjectType);
System.assertEquals(Account.SObjectType, holder.get('alphareview__c'));
System.assertEquals(sizeBefore, holder.size());
for (Set<String> keys : new List<Set<String>>{ live, holder.keySet() }) {
    List<String> filtered = new List<String>();
    for (String key : keys) {
        if (key == 'zebrareview__c' || key == 'alphareview__c') filtered.add(key);
    }
    System.assertEquals(new List<String>{ 'zebrareview__c', 'alphareview__c' }, filtered);
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestUnreadGlobalDescribeKeySetReleasesDetachedRecords(t *testing.T) {
	keys, recordData := func() (Value, weak.Pointer[storage.AssignmentRuleSelection]) {
		org := storage.NewOrgState()
		storage.EnsureStandardObject(&org, "Account")
		account := org.Objects["Account"]
		selection := &storage.AssignmentRuleSelection{UseDefault: true}
		account.Records = map[storage.ID]storage.Record{"001000000000001": {AssignmentRule: selection}}
		org.Objects["Account"] = account
		machine := New(nil)
		machine.SetOrg(&org)
		program, err := CompileAnonymous(`Map<String,Schema.SObjectType> holder = Schema.getGlobalDescribe().clone();
Set<String> keys = holder.keySet();
holder.put('account', holder.get('account'));`)
		if err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		keys := result.Vars["keys"]
		backing := keys.mapKeySetSource
		if backing == nil || backing.membersVersion == backing.version {
			t.Fatal("expected the source write to leave an unread key set")
		}
		machine.SetOrg(nil)
		return keys, weak.Make(selection)
	}()
	runtime.GC()
	if recordData.Value() != nil {
		t.Fatal("unread key set retained record data after SetOrg(nil)")
	}
	runtime.KeepAlive(keys)
}
