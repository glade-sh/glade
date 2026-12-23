package sema

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

var sharedStandardShapes = map[string][]string{
	"developer":  {project.StandardFieldEditionDeveloper, "OrdersEnabled", "Quotes"},
	"plain":      {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape},
	"enterprise": {project.StandardFieldEditionEnterprise, "Communities", "NetworksEnabled"},
	"persons":    {"PersonAccounts", "ContactsToMultipleAccounts"},
	"currencies": {project.StandardFieldEditionDeveloper, "MultiCurrency", "Territory2"},
	"service":    {"ServiceCloud", "KnowledgeEnabled", "FieldService", "WorkOrders"},
}

var sharedStandardProjects = map[string][]schema.Object{
	"no objects": nil,
	"custom object": {{Name: "Widget__c", Label: "Widget", Fields: []schema.Field{
		{Name: "Size__c", Type: "Number"},
		{Name: "Account__c", Type: "Lookup", ReferenceTo: []string{"Account"}, RelationshipName: "Account__r", ChildRelationshipName: "Widgets__r"},
		{Name: "Order__c", Type: "Lookup", ReferenceTo: []string{"Order"}, RelationshipName: "Order__r", ChildRelationshipName: "Widgets__r"},
	}}},
	"extended standard objects": {
		{Name: "Account", Partial: true, Fields: []schema.Field{{Name: "Tier__c", Type: "Text"}}},
		{Name: "Contact", Partial: true, SharingModel: "ReadWrite", Fields: []schema.Field{{Name: "Badge__c", Type: "Text"}}},
		{Name: "Order", Partial: true},
		{Name: "Product2", Partial: true, RecordTypes: []schema.RecordType{{DeveloperName: "Kit"}}},
	},
}

func sharedStandardIndex(features []string, namespace string, objects []schema.Object) typesys.Index {
	features = slices.Clone(features)
	slices.Sort(features)
	index := typesys.Index{OrgShapeFeatures: features, Objects: slices.Clone(objects)}
	index.Project.Namespace = namespace
	return index
}

// An analysis must see the same fields, members and lookups whether it takes
// the standard objects of a shape from the shared views or builds its own.
func TestSharedStandardObjectsMatchPrivateOnes(t *testing.T) {
	type view struct {
		index   typesys.Index
		members map[string]typeMembers
		fields  map[string]schema.Field
	}
	read := func(index typesys.Index) view {
		enriched := prepareAnalysisIndex(index)
		out := view{index: enriched, fields: map[string]schema.Field{}}
		out.members = buildTypeMemberLayerWithSources(enriched, newSemaSources(nil, nil), semaPlatformTypeMemberModel()).members
		checker := newQuerySemanticsChecker(enriched, index.Objects...)
		for _, object := range enriched.Objects {
			for _, field := range object.Fields {
				if found, ok := checker.field(object.Name, field.Name); ok {
					out.fields[object.Name+"."+field.Name] = found
				}
			}
		}
		return out
	}
	defer semaPrivateStandardObjects.Store(false)
	for shape, features := range sharedStandardShapes {
		for name, objects := range sharedStandardProjects {
			for _, namespace := range []string{"", "acme"} {
				for _, pass := range []string{"first", "again"} {
					semaPrivateStandardObjects.Store(true)
					want := read(sharedStandardIndex(features, namespace, objects))
					semaPrivateStandardObjects.Store(false)
					got := read(sharedStandardIndex(features, namespace, objects))
					where := fmt.Sprintf("%s, %s, namespace %q, %s", shape, name, namespace, pass)
					if len(want.index.Objects) == 0 || len(want.fields) == 0 {
						t.Fatalf("%s: the shape adds nothing to compare", where)
					}
					if !reflect.DeepEqual(got.index.Objects, want.index.Objects) {
						t.Fatalf("%s: prepared objects differ", where)
					}
					if len(got.members) != len(want.members) {
						t.Fatalf("%s: %d types, want %d", where, len(got.members), len(want.members))
					}
					for key, members := range want.members {
						if !reflect.DeepEqual(got.members[key], members) {
							t.Fatalf("%s: members of %s differ", where, key)
						}
					}
					if !reflect.DeepEqual(got.fields, want.fields) {
						t.Fatalf("%s: field lookups differ", where)
					}
				}
			}
		}
	}
}

// The second analysis of a shape must not build the standard objects again.
func TestSecondAnalysisTakesStandardObjectViews(t *testing.T) {
	features := sharedStandardShapes["developer"]
	first := prepareAnalysisIndex(sharedStandardIndex(features, "", nil))
	second := prepareAnalysisIndex(sharedStandardIndex(features, "", nil))
	own, views := 0, 0
	for i, object := range second.Objects {
		if len(object.Fields) == 0 || &object.Fields[0] != &first.Objects[i].Fields[0] {
			own++
		}
		if view := semaSharedStandardViewFor("", object); view != nil && view == semaSharedStandardViewFor("", first.Objects[i]) {
			views++
		}
	}
	if total := len(second.Objects); own*10 > total || views*10 < total*9 {
		t.Fatalf("of %d objects, %d fields lists were built again and only %d views were taken", total, own, views)
	}
}

// Analyses run side by side and add members of their own.
func TestSharedStandardObjectsStayUnchanged(t *testing.T) {
	features := sharedStandardShapes["enterprise"]
	bare := func() map[string]typeMembers {
		index := prepareAnalysisIndex(sharedStandardIndex(features, "", nil))
		return buildTypeMemberLayerWithSources(index, newSemaSources(nil, nil), semaPlatformTypeMemberModel()).members
	}
	want := bare()
	var wait sync.WaitGroup
	for i := range 4 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			target := []string{"Account", "Contact", "Order", "Product2"}[i]
			index := prepareAnalysisIndex(sharedStandardIndex(features, "", []schema.Object{{Name: fmt.Sprintf("Widget%d__c", i), Fields: []schema.Field{
				{Name: "Parent__c", Type: "Lookup", ReferenceTo: []string{target}, RelationshipName: "Parent__r", ChildRelationshipName: fmt.Sprintf("Widgets%d__r", i)},
			}}}))
			state := buildSemaTypeMemberState(index, nil)
			for _, object := range index.Objects {
				members, ok := state.base.members[normalizeName(object.Name)]
				if !ok {
					continue
				}
				members.fields["own"] = typesys.MemberSymbol{Name: "Own"}
			}
			checker := newQuerySemanticsChecker(index)
			for _, object := range index.Objects {
				for _, field := range object.Fields {
					if found, ok := checker.field(object.Name, field.Name); ok && len(found.ReferenceTo) != 0 {
						found.ReferenceTo[0] = "Changed__c"
					}
				}
			}
		}()
	}
	wait.Wait()
	if got := bare(); !reflect.DeepEqual(got, want) {
		t.Fatal("the shared members changed with the analyses that read them")
	}
}

// An object that carries anything besides the shared list keeps a provider
// and members of its own.
func TestSharedStandardViewNeedsABareObject(t *testing.T) {
	index := prepareAnalysisIndex(sharedStandardIndex(sharedStandardShapes["developer"], "", nil))
	i := slices.IndexFunc(index.Objects, func(object schema.Object) bool { return semaSharedStandardViewFor("", object) != nil })
	if i < 0 {
		t.Fatal("the shape shares no object")
	}
	bare := index.Objects[i]
	parts := reflect.TypeFor[schema.Object]()
	for p := range parts.NumField() {
		changed := bare
		part := reflect.ValueOf(&changed).Elem().Field(p)
		switch part.Kind() {
		case reflect.String:
			part.SetString("Other")
		case reflect.Bool:
			part.SetBool(!part.Bool())
		case reflect.Int:
			part.SetInt(1)
		case reflect.Slice:
			part.Set(reflect.MakeSlice(part.Type(), 1, 1))
		case reflect.Map:
			part.Set(reflect.MakeMap(part.Type()))
		case reflect.Pointer:
			part.Set(reflect.New(part.Type().Elem()))
		case reflect.Struct:
			part.Field(0).SetString("Other")
		default:
			t.Fatalf("%s has kind %s", parts.Field(p).Name, part.Kind())
		}
		if semaSharedStandardViewFor("", changed) != nil {
			t.Errorf("an object with another %s takes the shared view", parts.Field(p).Name)
		}
	}
	shorter := bare
	shorter.Fields = bare.Fields[:len(bare.Fields)-1]
	if len(shorter.Fields) != 0 && semaSharedStandardViewFor("", shorter) != nil {
		t.Error("an object with a part of the list takes the shared view")
	}
}
