package vm

import (
	"fmt"
	"io"
	"maps"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// platformMembersToAsk lists every platform type with its own members, and
// types that are in no catalog.
func platformMembersToAsk() map[string][]string {
	members := map[string][]string{}
	types := generatedPlatformTypeIndexCache.Get(buildGeneratedPlatformTypeIndex)
	for key, slot := range types.slots {
		names := []string{"get"}
		for name := range lookupGeneratedPlatformMethods(key) {
			names = append(names, name)
		}
		members[generatedPlatformRuntimeName(types.view[slot.position])] = names
	}
	for _, name := range storage.KnownStandardObjectNames() {
		members[name] = append(members[name], "put")
	}
	members["System.JweToken"] = []string{"getAlgorithm"}
	for _, name := range []string{"Thing__c", "ns__Thing__c", "Thing", "Outer.Inner", "ns.Outer.Inner", "Flow.Interview.Thing", "Iterator<String>", "Database.QueryLocatorIterator",
		"WidgetMemberBadges", "EventManagementBudgetApi", "GetInventoryPricing", "component.apex.pageblock", "Database.UnitOfWork"} {
		members[name] = append(members[name], "size")
	}
	return members
}

// askEarlyFamilies reports whether an early family decides about the call when
// all of them are asked. A handler that fails on the null arguments was reached.
func askEarlyFamilies(machine *VM, route platformMemberRoute, typeName, method string, count int) (decided bool) {
	defer func() {
		if recover() != nil {
			decided = true
		}
	}()
	route.surfaces, route.provisioning, decided = true, true, true
	machine.callEarlyPlatformObjectMember(route, Object(typeName), method, []Value{Null, Null}[:count], &Result{}, &decided)
	return decided
}

// Where the route says that no early family answers, none may. Every entry of
// the lists is needed: some type has a member that an early family answers and
// that only this entry lets through, so the test fails when it is left out.
func TestMemberRouteKnowsWhatEarlyFamiliesDecideBy(t *testing.T) {
	typesys.SetPlatformGateDisabled(true) // Slack and ConnectApi are in the catalog too.
	defer typesys.SetPlatformGateDisabled(false)
	members := platformMembersToAsk()
	if len(members) < 3000 {
		t.Fatalf("only %d types", len(members))
	}
	common := []string{"get", "getName", "getType", "getId", "getErrors", "isSuccess", "toString", "hashCode", "clone", "call", "invoke", "invokeMethod", "execute", "describe", "next", "hasNext"}
	machine := New(io.Discard)
	lists := []struct {
		names     map[string]bool
		namespace bool
	}{{surfaceNamespaces, true}, {earlyNamespaces, true}, {surfaceTypes, false}, {earlyTypes, false}}
	needed := map[string]bool{}
	for typeName, names := range members {
		lower := strings.ToLower(typeName)
		namespace, _, _ := strings.Cut(lower, ".")
		seen := func() bool {
			for _, list := range lists {
				if list.names[namespace] && list.namespace && !needed[namespace] || list.names[lower] && !list.namespace && !needed[lower] {
					return false
				}
			}
			return true
		}
		for i, method := range append(names[:len(names):len(names)], common...) {
			spellings := []string{typeName, strings.ToUpper(typeName), lower}
			if i != 0 {
				spellings = spellings[:1]
			}
			for _, spelled := range spellings {
				route := findPlatformMemberRoute(spelled, method)
				if route.early && seen() {
					continue
				}
				if route.method != "" {
					method = route.method
				}
				for count := 0; count <= 2; count++ {
					if !askEarlyFamilies(machine, route, spelled, method, count) {
						continue
					}
					if !route.early {
						t.Fatalf("an early family decides about %s.%s with %d arguments, the route says none does", spelled, method, count)
					}
					for _, list := range lists {
						entry := lower
						if list.namespace {
							entry = namespace
						}
						if !list.names[entry] || needed[entry] {
							continue
						}
						delete(list.names, entry)
						needed[entry] = !findPlatformMemberRoute(spelled, method).early
						list.names[entry] = true
					}
				}
			}
		}
	}
	for _, list := range lists {
		for name := range list.names {
			if !needed[name] {
				t.Errorf("leaving out %s would go unnoticed: no early family was seen to answer a call that only this entry lets through", name)
			}
		}
	}
}

// The surfaces are left out on their own, also for a type that another early
// family may answer. So the types they decide by have to be in their own lists.
func TestMemberRouteKnowsWhatSurfacesDecideBy(t *testing.T) {
	typesys.SetPlatformGateDisabled(true)
	defer typesys.SetPlatformGateDisabled(false)
	common := []string{"get", "getName", "getErrors", "isSuccess", "toString", "clone", "call", "invoke", "invokeMethod", "execute", "describe", "next", "hasNext", "start", "finish"}
	machine := New(io.Discard)
	// A handler that fails on the null arguments was reached.
	reached := func(surface platformObjectMemberSurface, typeName, method string, count int) (decided bool) {
		defer func() {
			if recover() != nil {
				decided = true
			}
		}()
		_, _, _, handled, err := surface.call(machine, Object(typeName), method, []Value{Null, Null}[:count], &Result{})
		return handled || err != nil
	}
	// An entry is needed when a surface answers a call that only it lets through.
	unseen := map[string]map[string]bool{}
	for _, list := range []map[string]bool{surfaceNamespaces, surfaceTypes} {
		for name := range list {
			unseen[name] = list
		}
	}
	// The surface for UserProvisioning only has members of provisioningMembers,
	// which no type is kept from. The entry is for a handler outside the surfaces.
	delete(unseen, "userprovisioning")
	for typeName, names := range platformMembersToAsk() {
		lower := strings.ToLower(typeName)
		namespace, _, _ := strings.Cut(lower, ".")
		for _, method := range append(names[:len(names):len(names)], common...) {
			route := findPlatformMemberRoute(typeName, method)
			if route.surfaces && unseen[namespace] == nil && unseen[lower] == nil {
				continue
			}
			if route.method != "" {
				method = route.method
			}
			for count := 0; count <= 2; count++ {
				for _, surface := range platformObjectMemberSurfaces() {
					if !reached(surface, typeName, method, count) {
						continue
					}
					if !route.surfaces {
						t.Fatalf("the surface %s answers %s.%s, the route says none does", surface.name, typeName, method)
					}
					for _, entry := range []string{namespace, lower} {
						if list := unseen[entry]; list != nil {
							delete(list, entry)
							if !findPlatformMemberRoute(typeName, method).surfaces {
								delete(unseen, entry)
							}
							list[entry] = true
						}
					}
				}
			}
		}
	}
	for name := range unseen {
		t.Errorf("no surface was seen to answer a call that only %s lets through: in another list it would go unnoticed", name)
	}
}

// A project class can extend a UserProvisioning base and inherit its members,
// so its name says nothing. The route knows them by the member's name.
func TestMemberRouteKnowsInheritedProvisioningMembers(t *testing.T) {
	machine := New(io.Discard)
	inherited := map[string]bool{}
	for class, base := range map[string]string{"MyFlow": "UserProvisioning.FlowProvisionBase", "MyPlugin": "UserProvisioning.UserProvisioningPlugin", "MyBatch": "UserProvisioning.PluginBatchable"} {
		if err := machine.RegisterClass(Class{Name: class, SuperClass: base}); err != nil {
			t.Fatal(err)
		}
		// Written out here as well: the catalog does not have all of them.
		methods := []string{"start", "execute", "finish", "flowInputPreProcessing", "flowPostProcessing", "postBatchProcessing",
			"getEventPrefix", "getFlowName", "getFlowNamespace", "getPerBatchUpl", "getPerBatchUpr", "getUprToNewUplMap",
			"hasFlow", "hasFlowOrApex", "buildDescribeCall", "describe", "getPluginClassName"}
		for name := range provisioningMembers {
			methods = append(methods, name)
		}
		for name := range lookupGeneratedPlatformMethods(strings.ToLower(base)) {
			methods = append(methods, name)
		}
		for _, method := range methods {
			for count := 0; count <= 2; count++ {
				if !askEarlyFamilies(machine, platformMemberRoute{}, class, method, count) {
					continue
				}
				inherited[strings.ToLower(method)] = true
				if !findPlatformMemberRoute(class, method).early {
					t.Errorf("%s inherits %s from %s, the route says no early family answers", class, method, base)
				}
			}
		}
	}
	for name := range provisioningMembers {
		if !inherited[name] {
			t.Errorf("no class was seen to inherit %s: leaving it out would go unnoticed", name)
		}
	}
}

// A handler can keep the name it was called by. The heap model counts a text
// once per address, so the name has to be the caller's own text and not one
// that another call, perhaps of another test, brought along.
func TestMemberRouteLeavesTheCallersText(t *testing.T) {
	call := func(typeName string, args ...Value) (written, kept string) {
		receiver := Object(typeName)
		written = strings.Clone("invoke")
		if _, _, _, handled, err := New(io.Discard).callPlatformObjectMember(receiver, written, args, &Result{}); !handled || err != nil {
			t.Fatalf("%s.%s: handled %v, %v", typeName, written, handled, err)
		}
		return written, receiver.Fields["lastMethod"].Text
	}
	for round := 0; round < 3; round++ {
		written, kept := call("Slack.ActionDispatcher", Null, Null)
		if kept != "invoke" || heapStringKeyOf(kept) != heapStringKeyOf(written) {
			t.Errorf("round %d: the dispatcher keeps %q, not the text of its own call", round, kept)
		}
	}
	for _, method := range []string{"invoke", "setSomething", "ADDTHING"} {
		if route := platformMemberRouteOf("Slack.ActionDispatcher", method); route.method != "" {
			t.Errorf("the route hands out a kept %q for a member no list names", route.method)
		}
	}
	for _, method := range []string{"getName", "GETNAME"} {
		if route := platformMemberRouteOf("Slack.ActionDispatcher", method); heapStringKeyOf(route.method) != heapStringKeyOf(canonicalStdlibMemberName(method, "getName")) {
			t.Errorf("the route names %s with other bytes than the constant of the handlers", method)
		}
	}
}

func TestMemberRouteReachesTheHandlerDirectly(t *testing.T) {
	defer SetMemberRouteVerification(false)()
	machine := New(io.Discard)
	exception := Object("System.DmlException")
	exception.Fields["message"] = String("no")
	for _, call := range []struct {
		receiver Value
		method   string
	}{
		{newHttpRequest(), "getMethod"}, {newHttpRequest(), "GETMETHOD"}, {newHttpResponse(), "getStatusCode"}, {exception, "getMessage"},
	} {
		run := func() {
			if _, _, _, handled, err := machine.callPlatformObjectMember(call.receiver, call.method, nil, nil); !handled || err != nil {
				t.Fatalf("%s.%s: handled %v, %v", call.receiver.Type, call.method, handled, err)
			}
		}
		run()
		run()
		if allocs := testing.AllocsPerRun(100, run); allocs > 1 {
			t.Errorf("%s.%s allocates %.0f times on the way to a field", call.receiver.Type, call.method, allocs)
		}
	}
}

// The questions about special types were asked one after another. One of them
// decides for a type exactly when the kept answer says so.
func TestObjectTypeRouteJoinsTheQuestions(t *testing.T) {
	machine := New(io.Discard)
	types := generatedPlatformTypeIndexCache.Get(buildGeneratedPlatformTypeIndex)
	names := []string{"Account", "Thing__c", "Builder", "component.apex.pageblock", "flow.interview.Thing", "auth.AuthConfiguration"}
	for _, slot := range types.slots {
		names = append(names, generatedPlatformRuntimeName(types.view[slot.position]))
	}
	for _, typeName := range names {
		route := objectTypeRouteOf(typeName)
		if route.cart {
			continue
		}
		for _, method := range []string{"size", "get", "add", "getStatus", "isCheckoutStarted", "getItems", "getCustomField", "setCustomField"} {
			for count := 0; count <= 2; count++ {
				if _, handled, err := machine.callCartObjectMember(Object(typeName), method, []Value{Null, Null}[:count]); handled || err != nil {
					t.Fatalf("a cart answers %s.%s, the kept answer says none does", typeName, method)
				}
			}
		}
	}
	for typeName, want := range map[string]objectTypeRoute{
		"Account": {}, "HttpRequest": {}, "System.DmlException": {exception: true}, "MyException": {exception: true}, "Builder": {queueableSignature: true},
		"QueueableDuplicateSignature": {queueableSignature: true}, "QueueableDuplicateSignature.Builder": {queueableSignature: true},
		"System.QueueableDuplicateSignature.Builder": {queueableSignature: true},
		"Cache.OrgPartition":                         {platformFirst: true}, "Flow.Interview.Thing": {platformFirst: true}, "Auth.JWT": {platformFirst: true},
		"component.apex.pageblock": {platformFirst: true}, "VisualEditor.DataRow": {platformFirst: true}, "Metadata.DeployContainer": {platformFirst: true},
		"Auth.AuthConfiguration": {platformFirst: true}, "CartExtension.Cart": {cart: true},
	} {
		if got := objectTypeRouteOf(typeName); got != want {
			t.Errorf("%s: %+v, want %+v", typeName, got, want)
		}
	}
}

// StaleKeptRoute works out again every answer that the tests of this package
// have left in the tables, and names one that has changed. TestMain asks for
// it: the names alone decide, whatever org, API version or test came first.
func StaleKeptRoute() string {
	if stale := staleKeptAnswer(&platformMemberRoutes, findPlatformMemberRoute); stale != "" {
		return stale
	}
	return staleKeptAnswer(&objectTypeRoutes, findObjectTypeRoute)
}

func staleKeptAnswer[V comparable](table *keptByName[V], find func(first, second string) V) string {
	table.mu.Lock()
	defer table.mu.Unlock()
	answers := maps.Clone(table.fresh)
	if kept := table.kept.Load(); kept != nil {
		answers = maps.Clone(*kept)
		maps.Copy(answers, table.fresh)
	}
	for names, answer := range answers {
		if again := find(names.first, names.second); again != answer {
			return fmt.Sprintf("%s.%s: kept %+v, now %+v", names.first, names.second, answer, again)
		}
	}
	return ""
}

func TestStaleKeptAnswerIsNoticed(t *testing.T) {
	version := "62.0"
	find := func(first, second string) string { return first + second + version }
	for asked := 1; asked <= 3; asked++ {
		var table keptByName[string]
		for i := 0; i < asked; i++ {
			table.get("type", fmt.Sprint("member", i), find)
		}
		if stale := staleKeptAnswer(&table, find); stale != "" {
			t.Errorf("%d answers, none changed: %s", asked, stale)
		}
		version = "45.0"
		if stale := staleKeptAnswer(&table, find); stale == "" {
			t.Errorf("%d answers, all changed, none was noticed", asked)
		}
		version = "62.0"
	}
}

func TestKeptByNameFindsAnAnswerOnce(t *testing.T) {
	var table keptByName[string]
	found := map[namePair]int{}
	find := func(first, second string) string { found[namePair{first, second}]++; return first + "/" + second }
	for round := 0; round < 4; round++ {
		for i := 0; i < 500; i++ {
			first, second := fmt.Sprint("t", i%50), fmt.Sprint("m", i)
			if got := table.get(first, second, find); got != first+"/"+second {
				t.Fatalf("%s %s: %s", first, second, got)
			}
		}
	}
	for name, count := range found {
		if count != 1 {
			t.Errorf("%v was worked out %d times", name, count)
		}
	}
	if kept := table.kept.Load(); kept == nil || len(*kept) != 500 {
		t.Error("the answers are not all in the table that is read without the lock")
	}
	for i := 0; i < 2*maxKeptByName; i++ {
		table.get("many", fmt.Sprint(i), func(_, second string) string { return second })
	}
	if size := len(*table.kept.Load()); size != maxKeptByName || len(table.fresh) != 0 {
		t.Errorf("%d answers are kept and %d wait, the bound is %d", size, len(table.fresh), maxKeptByName)
	}
	if got := table.get("one", "more", find); got != "one/more" {
		t.Errorf("a full table answers %q", got)
	}
}

func TestKeptByNameAnswersManyAtOnce(t *testing.T) {
	var table keptByName[string]
	var group sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for i := 0; i < 5000; i++ {
				name := fmt.Sprint((i*7 + worker) % 900)
				if got := table.get(name, "m", func(first, second string) string { return first + second }); got != name+"m" {
					t.Errorf("%s: %s", name, got)
					return
				}
			}
		}()
	}
	group.Wait()
}
