package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestMain(m *testing.M) {
	SetRecordsTokenVerification(true)
	code := m.Run()
	if stale := StaleSharedDefinition(); stale != "" {
		fmt.Fprintf(os.Stderr, "storage: a test changed the shared definition %s\n", stale)
		code = 1
	}
	for _, fault := range TakeRecordsTokenFaults() {
		fmt.Fprintf(os.Stderr, "storage: %s\n", fault)
		code = 1
	}
	os.Exit(code)
}

var sharedRefreshShapes = map[string][]string{
	"none":           {},
	"unspecified":    {project.UnspecifiedStandardFieldShape},
	"plainDeveloper": {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape},
	"developer":      {project.StandardFieldEditionDeveloper, "OrdersEnabled", "Quotes"},
	"enterprise":     {project.StandardFieldEditionEnterprise, "Communities", "NetworksEnabled", "Sites"},
	"persons":        {"PersonAccounts", "ContactsToMultipleAccounts", "StateAndCountryPicklist"},
	"currencies":     {project.StandardFieldEditionDeveloper, "MultiCurrency", "Territory2"},
	"commerce":       {"B2BCommerce", "CommerceEnabled", "OrderManagement", "KnowledgeEnabled", "ServiceCloud"},
}

// sharedRefreshOrgs returns two lazy orgs that hold the same objects. The
// definitions of the second belong to it alone, so every one is refreshed on
// its own, as all were before refreshed templates were shared.
func sharedRefreshOrgs() (shared, private OrgState) {
	shared = NewOrgState()
	shared.OrgID = DefaultOrgID
	shared.EnableStandardSpreadSource()
	private = NewOrgState()
	private.OrgID = DefaultOrgID
	private.EnableStandardSpreadSource()
	for name, object := range private.Objects {
		object.Definition = object.Definition.Clone()
		private.Objects[name] = object
	}
	return shared, private
}

// One org's shape must give the same org whether its refreshed definitions
// come from the shared templates or not, on the first use of a shape and on
// the next.
func TestSharedRefreshMatchesPrivateRefresh(t *testing.T) {
	for shape, features := range sharedRefreshShapes {
		for _, pass := range []string{"first", "again"} {
			shared, private := sharedRefreshOrgs()
			for step := range 2 {
				ApplyProjectOrgShape(&shared, features)
				ApplyProjectOrgShape(&private, features)
				if len(shared.Objects) != len(private.Objects) {
					t.Fatalf("%s %s step %d: %d objects, want %d", shape, pass, step, len(shared.Objects), len(private.Objects))
				}
				for name, want := range private.Objects {
					got, ok := shared.Objects[name]
					if !ok {
						t.Fatalf("%s %s step %d: %s is missing", shape, pass, step, name)
					}
					if !reflect.DeepEqual(got.Definition, want.Definition) {
						t.Fatalf("%s %s step %d: %s differs from its own refresh", shape, pass, step, name)
					}
				}
				left, err := json.Marshal(shared)
				if err != nil {
					t.Fatal(err)
				}
				right, err := json.Marshal(private)
				if err != nil {
					t.Fatal(err)
				}
				if string(left) != string(right) {
					t.Fatalf("%s %s step %d: the orgs differ", shape, pass, step)
				}
			}
		}
	}
}

// Each run of a small project prepares hundreds of standard objects. The
// second org with a shape must take them from the first.
func TestSecondOrgTakesRefreshedDefinitions(t *testing.T) {
	features := []string{project.StandardFieldEditionDeveloper, "Quotes", "Sites"}
	orgs := [2]OrgState{NewOrgState(), NewOrgState()}
	for i := range orgs {
		orgs[i].EnableStandardSpreadSource()
		ApplyProjectOrgShape(&orgs[i], features)
	}
	own := 0
	for name, object := range orgs[0].Objects {
		if !sameMapInstance(object.Definition.Fields, orgs[1].Objects[name].Definition.Fields) {
			own++
		}
	}
	if total := len(orgs[0].Objects); own*10 > total {
		t.Fatalf("%d of %d objects were refreshed again for the second org", own, total)
	}
}

// Whatever one org changes afterwards stays its own.
func TestSharedRefreshIsNotWrittenByAnOrg(t *testing.T) {
	features := []string{project.StandardFieldEditionDeveloper, "Quotes"}
	var orgs [3]OrgState
	for i := range orgs {
		orgs[i] = NewOrgState()
		orgs[i].EnableStandardSpreadSource()
		ApplyProjectOrgShape(&orgs[i], features)
	}
	want, err := json.Marshal(orgs[2])
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	for i := range orgs[:2] {
		wait.Add(1)
		go func() {
			defer wait.Done()
			org := &orgs[i]
			names := make([]string, 0, len(org.Objects))
			for name := range org.Objects {
				names = append(names, name)
			}
			for _, name := range names {
				object := org.Objects[name]
				// Lists have no room for another entry, so an append moves them.
				object.Definition.Relations = append(object.Definition.Relations, Relationship{Field: fmt.Sprint("Org", i)})
				object.Definition.RecordTypes = append(object.Definition.RecordTypes, RecordTypeInfo{DeveloperName: fmt.Sprint("Org", i)})
				org.Objects[name] = object
				definition, ok := EnsureMutableObjectDefinition(org, name)
				if !ok {
					t.Errorf("%s is missing", name)
					continue
				}
				definition.Fields["Own__c"] = Field{APIName: "Own__c", Label: fmt.Sprint(i), Type: FieldString}
			}
			ApplyProjectOrgShape(org, features)
			EnsureDeterministicPlatformData(org)
			ApplyProjectOrgShape(org, []string{project.StandardFieldEditionDeveloper, "Quotes", "MultiCurrency", "PersonAccounts"})
		}()
	}
	wait.Wait()
	got, err := json.Marshal(orgs[2])
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatal("an untouched org changed with its neighbors")
	}
	if stale := StaleSharedDefinition(); stale != "" {
		t.Fatalf("shared definition %s changed", stale)
	}
}

// A definition counts as the template only while every part of it is.
func TestSameTemplateDefinitionReadsEveryPart(t *testing.T) {
	base := ObjectDefinition{Fields: map[string]Field{"Id": {APIName: "Id"}}}
	if !sameTemplateDefinition(base, base) {
		t.Fatal("a definition is not itself")
	}
	parts := reflect.TypeFor[ObjectDefinition]()
	for i := range parts.NumField() {
		changed := base
		part := reflect.ValueOf(&changed).Elem().Field(i)
		switch part.Kind() {
		case reflect.String:
			part.SetString("other")
		case reflect.Bool:
			part.SetBool(true)
		case reflect.Int:
			part.SetInt(1)
		case reflect.Slice:
			part.Set(reflect.MakeSlice(part.Type(), 1, 1))
		case reflect.Map:
			part.Set(reflect.MakeMap(part.Type()))
		default:
			t.Fatalf("%s has kind %s: compare it in sameTemplateDefinition", parts.Field(i).Name, part.Kind())
		}
		if sameTemplateDefinition(changed, base) {
			t.Errorf("a definition with another %s passes for the template", parts.Field(i).Name)
		}
	}
}

// The checker reads its own small org. What it installs must equal the
// ordinary install for every catalog object.
func TestStandardObjectForReadingMatchesInstall(t *testing.T) {
	shared := 0
	for _, name := range KnownStandardObjectNames() {
		ordinary, reading := NewOrgState(), NewOrgState()
		EnsureStandardObject(&ordinary, name)
		EnsureStandardObjectForReading(&reading, name)
		if len(ordinary.Objects) != len(reading.Objects) {
			t.Fatalf("%s: %d objects, want %d", name, len(reading.Objects), len(ordinary.Objects))
		}
		for object, want := range ordinary.Objects {
			got := reading.Objects[object]
			if !reflect.DeepEqual(got.Definition, want.Definition) || len(got.Records) != len(want.Records) || (got.Records == nil) != (want.Records == nil) || (got.Indexes == nil) != (want.Indexes == nil) {
				t.Fatalf("%s: %s differs from an ordinary install", name, object)
			}
		}
		again := NewOrgState()
		EnsureStandardObjectForReading(&again, name)
		canonical, _ := ResolveKnownStandardObjectName(name)
		if sameMapInstance(again.Objects[canonical].Definition.Fields, reading.Objects[canonical].Definition.Fields) {
			shared++
		}
	}
	if total := len(KnownStandardObjectNames()); shared*10 < total*8 {
		t.Fatalf("only %d of %d objects are shared", shared, total)
	}
}

// The check the test packages run at their end must see a write to a shared
// definition.
func TestStaleSharedDefinitionReportsAWrite(t *testing.T) {
	resetSpreadMemos(t)
	features := []string{"Quotes"}
	org := NewOrgState()
	org.EnableStandardSpreadSource()
	ApplyProjectOrgShape(&org, features)
	if stale := StaleSharedDefinition(); stale != "" {
		t.Fatalf("%s is stale before any write", stale)
	}
	for _, object := range org.Objects {
		object.Definition.Fields["Wrong__c"] = Field{APIName: "Wrong__c"}
	}
	if StaleSharedDefinition() == "" {
		t.Fatal("a write to a shared definition went unnoticed")
	}
}

// A definition that one refresh leaves unfinished is written again by the next
// one, so it must not be shared. Every known shape settles in one refresh; the
// test makes one definition that does not.
func TestUnsettledRefreshIsNotShared(t *testing.T) {
	resetSpreadMemos(t)
	shaped := func(features []string) OrgState {
		org := NewOrgState()
		org.EnableStandardSpreadSource()
		ApplyProjectOrgShape(&org, features)
		return org
	}
	for _, features := range sharedRefreshShapes {
		shaped(features)
	}
	features := []string{"Quotes"}
	want := shaped(features)
	lookup := sharedDefinitionRefreshFor(want.Features, "")
	var unsettled *spreadTemplateCell
	spreadTemplates.Range(func(k, v any) bool {
		key, cell := k.(spreadTemplateKey), v.(*spreadTemplateCell)
		if key.phase != standardSpreadRefreshed {
			return true
		}
		if !cell.settled {
			t.Errorf("%s with %s does not settle in one refresh", key.object, key.signature)
		}
		if unsettled == nil && cell.changed && key.signature == lookup.key.signature {
			unsettled = &spreadTemplateCell{source: cell.source, ok: true, changed: true, group: cell.group}
			unsettled.state.Definition = cell.source.Clone()
			unsettled.done.Store(true)
			lookup.key.object = key.object
			spreadTemplates.Store(key, unsettled)
		}
		return true
	})
	if unsettled == nil {
		t.Fatal("no refreshed definition to try this with")
	}
	object := lookup.key.object
	got := shaped(features)
	if !reflect.DeepEqual(got.Objects[object].Definition, want.Objects[object].Definition) {
		t.Errorf("%s has another definition than in the first org", object)
	}
	if !reflect.DeepEqual(unsettled.state.Definition, unsettled.source) {
		t.Errorf("an org wrote to the shared definition of %s", object)
	}
}

// Dropping the plain templates also drops what holds on to them.
func TestRefreshedTemplatesFollowTheirPlainOnes(t *testing.T) {
	resetSpreadMemos(t)
	refreshed := func() (n int) {
		spreadTemplates.Range(func(k, _ any) bool {
			if k.(spreadTemplateKey).phase == standardSpreadRefreshed {
				n++
			}
			return true
		})
		return n
	}
	features := []string{"Quotes"}
	org := NewOrgState()
	org.EnableStandardSpreadSource()
	ApplyProjectOrgShape(&org, features)
	if refreshed() == 0 {
		t.Fatal("a shape left no refreshed template")
	}
	if _, ok := StandardSpreadObjectDefinition(&org, "WorkBadgeDefinition"); !ok {
		t.Fatal("no shaped template was built")
	}
	dropPlainSpreadTemplates()
	if n := refreshed(); n != 0 {
		t.Fatalf("%d refreshed templates outlived their plain ones", n)
	}
	// Under a small budget the group goes as a whole and leaves nothing behind.
	setSpreadBudget(t, 1)
	next := NewOrgState()
	next.EnableStandardSpreadSource()
	ApplyProjectOrgShape(&next, features)
	ApplyProjectOrgShape(&next, []string{"Sites"})
	groups := map[string]bool{}
	spreadTemplates.Range(func(k, v any) bool {
		if key := k.(spreadTemplateKey); key.phase == standardSpreadRefreshed {
			if v.(*spreadTemplateCell).evicted {
				t.Errorf("%s left a marker", key.object)
			}
			groups[key.signature] = true
		}
		return true
	})
	if len(groups) > 1 {
		t.Fatalf("%d refreshed groups are kept under a budget of one field", len(groups))
	}
}
