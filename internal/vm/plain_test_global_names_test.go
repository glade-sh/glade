package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestPlainDeveloperSavedGlobalInventoryLookup(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	machine := New(nil)
	machine.SetOrg(&org)
	user, profile := Object("User"), Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	machine.executionUser = user
	machine.EnableTestContext()
	machine.currentClass = "InventoryProbe"

	base := Map()
	base.Type = globalDescribeMapType
	base.Runtime = globalDescribeMapType
	for _, name := range []string{"Account", "AttributeDefinition", "Owned__c", "Owned__ChangeEvent"} {
		base.Coll.GetMap()[mapKey(String(strings.ToLower(name)))] = sObjectTypeToken(name)
	}
	base.Fields = map[string]Value{globalDescribeOmittedObjectPrefix + "privacyrtbfrequest": Bool(true)}
	fillDescribeMapStoredKeys(&base)

	// AttributeDefinition is absent in the native API 50 test inventory and
	// present at 55. Read the first view again after constructing the second.
	view := func(api string) Value {
		machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: api, SourceContextBound: true}
		projected, _ := machine.withPlainDeveloperTestInventory(base, base)
		return projected
	}
	old, current := view("50.0"), view("55.0")
	if !old.Fields[globalDescribeOmittedObjectPrefix+"privacyrtbfrequest"].Bool {
		t.Fatal("inventory projection lost the source availability marker")
	}
	for _, tc := range []struct {
		view   Value
		name   string
		exists bool
	}{
		{current, "AttributeDefinition", true},
		{old, "AttributeDefinition", false},
		{old, "Account", true},
		{old, "Owned__c", true},
		{old, "Owned__ChangeEvent", true},
	} {
		key := String(tc.name)
		_, present := tc.view.Coll.GetMap()[mapKey(String(strings.ToLower(tc.name)))]
		token, found := machine.specialMapLookup(tc.view, key)
		if present != tc.exists || found != tc.exists || machine.specialMapContainsKey(tc.view, key) != tc.exists {
			t.Errorf("%s lookup disagrees with membership %t", tc.name, tc.exists)
		} else if found && token.Fields["object"].Text != tc.name {
			t.Errorf("lookup(%s) returned %s", tc.name, token.Fields["object"].Text)
		}
	}
	machine.SetTestSeeAllData(true)
	if all := view("50.0"); !sameMapBacking(all.Coll.GetMap(), base.Coll.GetMap()) {
		t.Fatal("a SeeAllData caller acquired the isolated-test inventory")
	}
	machine.SetTestSeeAllData(false)
	machine.currentMethod = Method{APIVersion: "50.0"}
	if anon, applied := machine.withPlainDeveloperTestInventory(base, base); applied || !sameMapBacking(anon.Coll.GetMap(), base.Coll.GetMap()) {
		t.Fatal("an anonymous caller acquired the saved-test inventory")
	}
}

func plainDeveloperSavedInventoryMachine(t *testing.T, api string) *VM {
	t.Helper()
	org := describeShareOrg()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	base, template := describeSharePrimedBaseWithOrg(t, org)
	machine := describeShareClone(base, template)
	user, profile := Object("User"), Object("Profile")
	profile.Fields["Name"] = String("System Administrator")
	user.Fields["Profile"] = profile
	machine.testContext.CurrentUser = user
	machine.currentClass = "InventoryProbe"
	machine.currentMethod = Method{ClassName: machine.currentClass, APIVersion: api, SourceContextBound: true}
	return machine
}

func TestPlainDeveloperSavedGlobalInventoryKeySetIsolation(t *testing.T) {
	machine := plainDeveloperSavedInventoryMachine(t, "59.0")
	call := func(method string) Value {
		t.Helper()
		value, handled, err := machine.callValueMember("", machine.globalDescribeMapValue(), method, nil, &Result{})
		if !handled || err != nil {
			t.Fatalf("%s: handled=%t, err=%v", method, handled, err)
		}
		return value
	}
	savedSize := globalDescribeCanonicalSize(machine.globalDescribeMapValue())
	outer := call("keySet")
	machine.testContext.RunAsDepth++
	runAsSize := globalDescribeCanonicalSize(machine.globalDescribeMapValue())
	if savedSize == runAsSize {
		t.Fatalf("expected different inventories, both had %d keys", savedSize)
	}
	inner := call("keySet")
	if got := len(inner.currentMapKeySet().Coll.GetSet()); got != runAsSize {
		t.Errorf("runAs key set has %d keys, want %d", got, runAsSize)
	}
	call("clear")
	if got := len(outer.currentMapKeySet().Coll.GetSet()); got != savedSize {
		t.Errorf("clearing the runAs view changed the outer key set to %d keys, want %d", got, savedSize)
	}
	machine.testContext.RunAsDepth--
	call("clear")
	if got := len(outer.currentMapKeySet().Coll.GetSet()); got != savedSize {
		t.Errorf("clearing another saved view changed the outer key set to %d keys, want %d", got, savedSize)
	}
}

func TestPlainDeveloperSavedGlobalInventoryTokenWriteback(t *testing.T) {
	machine := plainDeveloperSavedInventoryMachine(t, "59.0")
	inventoryOnly := "AsyncOperationEvent"
	if _, present := machine.schemaGlobalDescribe().Coll.GetMap()[mapKey(String(strings.ToLower(inventoryOnly)))]; present {
		t.Fatalf("%s must be provided by the inventory projection", inventoryOnly)
	}
	lookup := func(name string) Value {
		t.Helper()
		token, handled, err := machine.callValueMember("", machine.globalDescribeMapValue(), "get", []Value{String(strings.ToLower(name))}, &Result{})
		if !handled || err != nil || token.Kind != ValueObject {
			t.Fatalf("no token for %s: handled=%t, err=%v", name, handled, err)
		}
		return token
	}
	check := func(name, want string, ref uint64) {
		t.Helper()
		token := lookup(name)
		if got := token.Fields["object"].Text; got != want || token.Ref != ref {
			t.Errorf("%s token = %q (ref %d), want %q (ref %d)", name, got, token.Ref, want, ref)
		}
	}
	if view := machine.globalDescribeMapValue(); !view.mapEntriesShared {
		t.Fatal("expected copy-on-write inventory backing")
	}
	supplemental := lookup(inventoryOnly)
	if err := machine.assignPath(supplemental, []string{"object"}, String(inventoryOnly+"X")); err != nil {
		t.Fatal(err)
	}
	check(inventoryOnly, inventoryOnly+"X", supplemental.Ref)

	account := lookup("Account")
	if err := machine.assignPath(account, []string{"object"}, String("AccountX")); err != nil {
		t.Fatal(err)
	}
	check("Account", "AccountX", account.Ref)
	check(inventoryOnly, inventoryOnly+"X", supplemental.Ref)

	machine.currentMethod.APIVersion = "60.0"
	lookup(inventoryOnly)
	machine.currentMethod.APIVersion = "59.0"
	check(inventoryOnly, inventoryOnly+"X", supplemental.Ref)
}

func TestPlainDeveloperSavedInventoryStoredDescribeType(t *testing.T) {
	machine := plainDeveloperSavedInventoryMachine(t, "59.0")
	const name = "AsyncOperationEvent"
	token, found := machine.specialMapLookup(machine.globalDescribeMapValue(), String(name))
	if !found {
		t.Fatalf("missing inventory token %s", name)
	}
	describe, _, _, _, err := machine.callSObjectTypeDescribe(token, nil, &Result{}, false)
	if err != nil {
		t.Fatal(err)
	}
	stored, _, _, _, err := machine.callSObjectTypeDescribe(describe.Fields["sObjectType"], nil, &Result{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.Fields["name"].Text; got != name {
		t.Errorf("stored type describes as %q, want %q", got, name)
	}
}

func TestPlainDeveloperSavedGlobalInventoryDescribeEveryToken(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			machine := plainDeveloperSavedInventoryMachine(t, api)
			view := machine.globalDescribeMapValue()
			for _, name := range []string{"AsyncOperationEvent", "ActivityRecurrence2", "ActivityRecurrence2Exception"} {
				if _, present := view.Coll.GetMap()[mapKey(String(strings.ToLower(name)))]; !present {
					t.Fatalf("inventory missing expected token %s", name)
				}
			}
			for key, token := range view.Coll.GetMap() {
				describe, _, _, _, err := machine.callSObjectTypeDescribe(token, nil, &Result{}, false)
				if err != nil {
					t.Errorf("%s: %v", key, err)
				} else if !strings.EqualFold(describe.Fields["name"].Text, mapStoredKey(view, key).Text) {
					t.Errorf("%s described as %q", key, describe.Fields["name"].Text)
				}
			}
		})
	}
}

func TestPlainDeveloperSavedGlobalInventoryRawWrites(t *testing.T) {
	machine := plainDeveloperSavedInventoryMachine(t, "62.0")
	raw := machine.schemaGlobalDescribe()
	put := []Value{String("invalid"), String("not a type token")}
	if _, _, err := machine.callValueMember("", raw, "put", put, &Result{}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.coerceAssignable("Map<String,Schema.SObjectType>", machine.globalDescribeMapValue()); err == nil {
		t.Error("typed binding accepted an invalid raw map value")
	}

	raw = machine.schemaGlobalDescribe()
	for _, key := range []string{"account", "invalid"} {
		if _, _, err := machine.callValueMember("", raw, "remove", []Value{String(key)}, &Result{}); err != nil {
			t.Fatal(err)
		}
		raw = machine.schemaGlobalDescribe()
	}
	view := machine.globalDescribeMapValue()
	if machine.specialMapContainsKey(view, String("account")) {
		t.Error("projection restored a captured raw map key")
	}
	if !machine.specialMapContainsKey(view, String("asyncoperationevent")) {
		t.Error("projection lost an untouched inventory token")
	}
}

func TestPlainDeveloperSavedGlobalInventoryVerifiedKeyMemo(t *testing.T) {
	for _, api := range []string{"59.0", "60.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			machine := plainDeveloperSavedInventoryMachine(t, api)
			// Prime the non-inventory key cache before returning to the
			// saved-test view. Its change-event keys must not replace the
			// verified inventory keys during a warm lookup.
			machine.testContext.RunAsDepth++
			machine.globalDescribeMapValue()
			machine.testContext.RunAsDepth--
			first := machine.globalDescribeMapValue()
			if !first.Fields[globalDescribeTestInventoryField].Bool || !first.mapEntriesShared {
				t.Fatal("expected a shared saved-test inventory")
			}
			if len(first.Coll.GetMapKeys()) != len(first.Coll.GetMap()) || len(first.Coll.GetMapOrder()) != len(first.Coll.GetMap()) {
				t.Fatal("stored keys do not cover the inventory")
			}
			for i := 0; i < 3; i++ {
				next := machine.globalDescribeMapValue()
				if !sameMapBacking(first.Coll.GetMap(), next.Coll.GetMap()) || !sameMapBacking(first.Coll.GetMapKeys(), next.Coll.GetMapKeys()) {
					t.Fatalf("warm lookup %d rebuilt the inventory or its verified keys", i+1)
				}
			}
		})
	}
}
