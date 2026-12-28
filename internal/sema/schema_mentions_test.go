package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

// The mentions of a source, replayed, infer the same objects and fields as the
// scans of the source itself, whatever earlier sources added.
func TestSchemaMentionsReplayTheScans(t *testing.T) {
	var sources []string
	for _, root := range []string{"../../testdata", "../apextest/testdata", "testdata", "../vm/testdata"} {
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if ext := filepath.Ext(path); err == nil && !d.IsDir() && (ext == ".cls" || ext == ".trigger" || ext == ".apex") && len(sources) < 6000 {
				if data, err := os.ReadFile(path); err == nil {
					sources = append(sources, string(data))
				}
			}
			return nil
		})
	}
	if len(sources) < 200 {
		t.Fatalf("only %d sources", len(sources))
	}
	sources = append(sources,
		"List<lib__Item__c> items; lib__Thing__c rec; SObject item=new lib__Entry__c();",
		"ACCOUNT acc = new ACCOUNT(ParentId = other.Id); acc.Foo__c = 1; other__c x; account b; b.Region__c;",
		"Integer n = 1L; Foo__c f; f.Bar__c;", "9abc Foo__c f; f.Bar__c;",
		// A name that means an object only once a source has added it.
		"Lead first; LEAD.Zz1__c; Foo__c f = new Foo__c(Zz2__c = first.Id); LEAD.Zz1__c; new LEAD(Zz3__c = 1);",
		"new new Foo__c(Name='x'); for (Foo__c f : list) {}", "Foo__c[] many; many.Size__c;",
		"Schema.SObjectType.Foo__c.fields.Bar__c; Foo__c.SObjectType.fields.Baz__c.getDescribe();")
	inventories := [][]schema.Object{
		{{Name: "Thing__c"}},
		{{Name: "Account"}, {Name: "Contact", Partial: true}, {Name: "Foo__c"}, {Name: "ns__Bar__c", Partial: true}},
		{{Name: "Parent__c", Fields: []schema.Field{{Name: "Name", Type: "Text"}, {Name: "Child__c", Type: "Lookup", ReferenceTo: []string{"Child__c"}, RelationshipName: "Child__r", ChildRelationshipName: "Parents"}}}, {Name: "Child__c"}},
	}
	for i, inventory := range inventories {
		for _, namespace := range []string{"", "ns"} {
			t.Run(fmt.Sprint(i, namespace), func(t *testing.T) {
				want := newSemaProjectReferencedSchemaContext(slices.Clone(inventory), namespace)
				got := newSemaProjectReferencedSchemaContext(slices.Clone(inventory), namespace)
				names := semaSchemaMentionNames{newSemaProjectReferencedSchemaContext(slices.Clone(inventory), namespace)}
				held := make([]*semaSchemaMentions, len(sources))
				for k, source := range sources {
					held[k] = names.scan(newSourceFacts(source).schemaScanSource())
				}
				for k, source := range sources {
					semaProjectReferencedSchemaFieldsFromFacts(want, newSourceFacts(source))
					semaReplaySchemaMentions(got, held[k])
					if len(want.objects) != len(got.objects) {
						t.Fatalf("%d objects, want %d, after\n%.600s", len(got.objects), len(want.objects), source)
					}
				}
				if !reflect.DeepEqual(got.objects, want.objects) || !reflect.DeepEqual(got.ownedFields, want.ownedFields) {
					t.Fatal("inferred objects differ")
				}
				fields := 0
				for _, object := range want.objects {
					fields += len(object.Fields)
				}
				t.Logf("%d sources, %d objects, %d fields", len(sources), len(want.objects), fields)
			})
		}
	}
}

func TestPackageReturnTypeIsNotADeclaration(t *testing.T) {
	for _, typ := range []string{"lib__Note__c", "lib__Note__c[]", "List<lib__Note__c>", "List<lib__Note__c>[]", "Map<lib__Note__c, List<String>>", "Map<String,List<lib__Note__c>>"} {
		for _, tail := range []string{" run() { return null; }", " rows;", " run(Integer count);"} {
			got := PackageObjectDeclarations(typ + tail)
			var want []string
			if tail == " rows;" {
				want = []string{"lib__Note__c"}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s%s: declarations %v, want %v", typ, tail, got, want)
			}
		}
	}
}
