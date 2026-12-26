package vm

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

var fieldMapPlanObjects = []string{
	"Account", "Contact", "Lead", "Case", "Opportunity", "Order", "OrderItem", "Task", "Event", "User", "Profile", "PermissionSet",
	"ObjectPermissions", "MessagingSession", "DynamicDataCapture", "Idea", "Solution", "PrivacyRTBFRequest", "AccountCleanInfo",
	"ContactCleanInfo", "Network", "AuthProvider", "ApexClass", "WorkCapacityLimit", "Campaign", "Product2", "Quote",
	"Thing__c", "pkg__Part__c", "Setting__mdt", "Thing__Share", "Thing__History",
}

func fieldMapPlanMachine(t *testing.T, namespace string, features []string) *VM {
	t.Helper()
	org := storage.NewOrgState()
	org.Namespace = namespace
	storage.ApplyProjectOrgShape(&org, features)
	storage.EnsureDeterministicPlatformData(&org)
	text := func(names ...string) map[string]storage.Field {
		fields := map[string]storage.Field{}
		for _, name := range names {
			fields[name] = storage.Field{APIName: name, Label: name, Type: storage.FieldString}
		}
		return fields
	}
	custom := map[string]map[string]storage.Field{
		"Thing__c": text("Size__c", "pkg__Size__c", "Name"), "pkg__Part__c": text("Note__c", "pkg__Note__c", "pkg__Kind__c"),
		"Setting__mdt": text("Value__c"), "Thing__Share": text("AccessLevel"), "Thing__History": text("Field"),
	}
	custom["Thing__c"]["Place__c"] = storage.Field{APIName: "Place__c", Type: storage.FieldLocation}
	custom["Thing__c"]["Owner__c"] = storage.Field{APIName: "Owner__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Owner"}
	for _, name := range fieldMapPlanObjects {
		if fields, ok := custom[name]; ok {
			org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name, Label: name, Fields: fields}}
		} else {
			storage.EnsureStandardObject(&org, name)
		}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	registerAll(t, machine, []Class{
		{Name: "Ordinary", APIVersion: "62.0"}, {Name: "Saved", APIVersion: "62.0", IsTest: true}, {Name: "Packaged", Namespace: "pkg", APIVersion: "62.0"},
	})
	return machine
}

type fieldMapRoute struct {
	class, namespace, async string
	trigger                 bool
}

func (r fieldMapRoute) enter(machine *VM, api string) {
	machine.currentMethod = Method{Name: r.class + ".run", ClassName: r.class, APIVersion: api, SourceContextBound: true, Namespace: r.namespace}
	machine.currentClass, machine.currentNamespace = r.class, r.namespace
	machine.currentTrigger, machine.currentAsyncKind = r.trigger, r.async
}

// fieldMapText is everything a field map holds, in order.
func fieldMapText(value Value) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s policy %v entries %d keys %d\n", value.Type, value.Runtime, value.sobjectFieldMapPolicy, len(value.Coll.GetMap()), len(value.Coll.GetMapKeys()))
	for _, key := range value.Coll.GetMapOrder() {
		token := value.Coll.GetMap()[key]
		names := make([]string, 0, len(token.Fields))
		for name, item := range token.Fields {
			names = append(names, name+"="+item.String())
		}
		slices.Sort(names)
		fmt.Fprintf(&b, "%s %s %s %v\n", key, value.Coll.GetMapKeys()[key].Text, token.Type, names)
	}
	return b.String()
}

// A describe result shows what the code that asked for it was entitled to, at
// its API version and under its namespace, whoever reads the fields first. Each
// map is compared with one built on the spot.
func TestFieldMapReadLaterIsTheOneOfTheDescribe(t *testing.T) {
	routes := []fieldMapRoute{{class: "Saved"}, {class: "Ordinary"}, {class: "Ordinary", trigger: true}, {class: "Packaged", namespace: "pkg"}}
	elsewhere := []fieldMapRoute{{class: "Packaged", namespace: "pkg", async: "Queueable"}, {class: "Ordinary", trigger: true}, {}}
	shapes := map[string][]string{
		"developer":   {project.StandardFieldEditionDeveloper},
		"plain":       {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape},
		"unspecified": {project.UnspecifiedStandardFieldShape},
		"quotes":      {project.StandardFieldEditionDeveloper, "Quotes"},
		"orders":      {project.StandardFieldEditionDeveloper, project.DeveloperOrdersShape, "OrdersEnabled"},
	}
	for shape, features := range shapes {
		for _, namespace := range []string{"", "pkg"} {
			t.Run(shape+"/"+namespace, func(t *testing.T) {
				machine := fieldMapPlanMachine(t, namespace, features)
				other := Object("User")
				other.Fields["Id"], other.Fields["ProfileId"] = String("005000000000099AAA"), String("00e000000000099AAA")
				texts, waited := map[string]bool{}, 0
				for _, api := range []string{"50.0", "53.0", "56.0", "57.0", "60.0", "62.0", "64.0", "67.0", "68.0"} {
					for _, route := range routes {
						for i, object := range fieldMapPlanObjects {
							route.enter(machine, api)
							name, definition, ok := machine.describeObjectDefinition(object)
							if !ok {
								continue
							}
							prepared := machine.projectStandardAPI68Fields(name, machine.describePreparedDefinition(name, definition), definition)
							want := fieldMapText(machine.describeSObjectFieldMap(name, prepared))
							clear(machine.describeCache)
							wrapper := machine.describeSObjectValue(name, definition).Fields["fields"]
							if wrapper.Fields["map"].pendingFieldMap() != nil {
								waited++
							}
							user := machine.testContext.CurrentUser
							elsewhere[i%len(elsewhere)].enter(machine, map[bool]string{true: "68.0", false: "50.0"}[api < "60.0"])
							machine.testContext.CurrentUser = other
							method, trigger := machine.currentMethod.Name, machine.currentTrigger
							got, ok := machine.privateDescribeFieldMap(wrapper)
							if !ok || machine.currentMethod.Name != method || machine.currentTrigger != trigger {
								t.Fatalf("%s: found %v; the reader's own context changed to %q, %v", object, ok, machine.currentMethod.Name, machine.currentTrigger)
							}
							machine.testContext.CurrentUser = user
							if text := fieldMapText(got); text != want {
								t.Fatalf("%s described at %s on %+v, read later:\n%s\nread at once:\n%s", object, api, route, text, want)
							}
							texts[want] = true
						}
					}
				}
				if waited < 500 || len(texts) < 5*len(fieldMapPlanObjects)/4 {
					t.Errorf("%d maps waited, %d differ: the cases do not tell routes apart", waited, len(texts))
				}
			})
		}
	}
}

// Labels, prefixes, permissions and record types of an object cost no field
// map. Whoever reads the fields gets one map, however the result was passed on.
func TestDescribeBuildsFieldMapForItsFirstReader(t *testing.T) {
	base, template := describeSharePrimedBase(t)
	machine := describeShareClone(base, template)
	builds := func(source string) uint64 {
		t.Helper()
		before := sObjectFieldMapBuilds.Load()
		describeShareRunApex(t, machine, source)
		return sObjectFieldMapBuilds.Load() - before
	}
	if n := builds(`List<Schema.DescribeSObjectResult> held = new List<Schema.DescribeSObjectResult>();
for (Schema.SObjectType t : Schema.getGlobalDescribe().values()) {
	Schema.DescribeSObjectResult d = t.getDescribe();
	held.add(d);
	System.assertNotEquals(null, d.getName());
	Boolean flags = d.isAccessible() && d.isCreateable() && d.isCustom();
	String prefix = d.getKeyPrefix() + d.getLabel() + d.getRecordTypeInfos().size();
}
System.assert(held.size() > 3);`); n != 0 {
		t.Errorf("%d field maps built for code that reads none", n)
	}
	if n := builds(`Schema.DescribeSObjectResult a = Account.SObjectType.getDescribe();
Schema.DescribeSObjectResult b = a;
Map<String, Schema.SObjectField> first = a.fields.getMap(), second = b.fields.getMap();
System.assertEquals(first.size(), second.size());
System.assertEquals('Name', first.get('name').getDescribe().getName());
System.assertEquals(first.keySet(), Schema.SObjectType.Account.fields.getMap().keySet());`); n != 1 {
		t.Errorf("%d field maps built for one object, want 1", n)
	}
	sibling := describeShareClone(base, template)
	before := sObjectFieldMapBuilds.Load()
	describeShareRunApex(t, sibling, `System.assert(Account.SObjectType.getDescribe().fields.getMap().containsKey('name'));`)
	if n := sObjectFieldMapBuilds.Load() - before; n != 0 {
		t.Errorf("another VM of the run built %d maps although this one holds the map", n)
	}
}

// A result shows the schema of the time it was taken.
func TestFieldMapIsBuiltBeforeTheSchemaChanges(t *testing.T) {
	base, template := describeSharePrimedBase(t)
	machine := describeShareClone(base, template)
	name, definition, ok := machine.describeObjectDefinition("Widget__c")
	if !ok {
		t.Fatal("no Widget__c")
	}
	wrapper := machine.describeSObjectValue(name, definition).Fields["fields"]
	if wrapper.Fields["map"].pendingFieldMap() == nil {
		t.Fatal("the map did not wait")
	}
	field := Object("Metadata.CustomField")
	field.Fields["fullName"], field.Fields["type"] = String("Widget__c.Added__c"), String("Text")
	if err := machine.applyCustomFieldDeployment(field); err != nil {
		t.Fatal(err)
	}
	if len(machine.pendingFieldMaps) != 0 {
		t.Errorf("%d maps still wait after the schema changed", len(machine.pendingFieldMaps))
	}
	added := mapKey(String("added__c"))
	if old, _ := machine.privateDescribeFieldMap(wrapper); old.Coll.GetMap()[added].Kind != "" || len(old.Coll.GetMap()) == 0 {
		t.Errorf("the old result has %d entries and shows the new field: %v", len(old.Coll.GetMap()), old.Coll.GetMap()[added].Kind != "")
	}
	if fresh := describeShareFieldMapOf(t, machine, "Widget__c"); fresh.Coll.GetMap()[added].Kind == "" {
		t.Error("a new result lacks the new field")
	}
}

// Copies of a result that nothing has read, and readers that do not come through
// getMap, see the same map.
func TestUnreadFieldMapInCopiesAndText(t *testing.T) {
	base, template := describeSharePrimedBase(t)
	machine := describeShareClone(base, template)
	name, definition, _ := machine.describeObjectDefinition("Account")
	describe := func() Value {
		clear(machine.describeCache)
		return machine.describeSObjectValue(name, definition)
	}
	read := describeShareFieldMapOf(t, machine, "Account")
	want := fieldMapText(read)
	for label, got := range map[string]Value{
		"clone":            cloneValue(describe()).Fields["fields"].Fields["map"],
		"clone, refs kept": cloneValuePreserveRefs(describe()).Fields["fields"].Fields["map"],
		"detached":         cloneValueDetachedPreserveRefs(describe()).Fields["fields"].Fields["map"],
		"as it is":         describe().Fields["fields"].Fields["map"],
		"JSON budget":      describe().Fields["fields"].Fields["map"].JSONBudgetSnapshot(),
	} {
		if text := fieldMapText(got.currentMapKeySet()); text != want {
			t.Errorf("%s:\n%s\nwant\n%s", label, text, want)
		}
	}
	unread := describe().Fields["fields"]
	built := unread
	built.Fields = map[string]Value{"map": read}
	if unread.String() != built.String() {
		t.Errorf("text of an unread map:\n%s\nwant\n%s", unread.String(), built.String())
	}
	if !describe().Fields["fields"].Fields["map"].Equal(read) {
		t.Error("an unread map does not equal the one that was read")
	}
	if got, want := approxValueSize(describe().Fields["fields"]), approxValueSize(built); got != want {
		t.Errorf("an unread map costs %d bytes of heap, a built one %d", got, want)
	}
}
