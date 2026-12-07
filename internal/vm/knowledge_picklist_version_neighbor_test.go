package vm

import (
	"fmt"
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

// APIs outside the observed 50-68 interval retain the origin/main catalog.
func TestKnowledgePicklistUncapturedVersionKeepsBaseline(t *testing.T) {
	for _, api := range []string{"49.0", "69.0"} {
		for _, enabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/enabled=%t", api, enabled), func(t *testing.T) {
				var features []string
				if enabled {
					features = []string{"Knowledge", "KnowledgeEnabled"}
				}
				org := testDataOrg()
				for _, name := range []string{"ListView", "RecordType"} {
					d := storage.ObjectDefinition{APIName: name}
					storage.EnsureStandardObjectFieldsForFeatures(&d, features)
					org.Objects[name] = storage.ObjectState{Definition: d}
				}
				org.APIVersion = api
				machine := New(nil)
				machine.SetOrg(&org)
				source := `Integer seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) if(e.getValue()=='Knowledge__kav'||e.getValue()=='Knowledge__ka') seen++; System.assertEquals(0,seen); seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.RecordType.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) if(e.getValue()=='Knowledge__kav') {System.assertEquals('Knowledge__kav',e.getLabel()); seen++;} System.assertEquals(1,seen);`
				p, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err = machine.Execute(p); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// One VM must not reuse an entry across the captured-version boundary.
func TestKnowledgePicklistDescribeCacheVersionTransitions(t *testing.T) {
	org := testDataOrg()
	for _, name := range []string{"ListView", "RecordType"} {
		d := storage.ObjectDefinition{APIName: name}
		storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
		org.Objects[name] = storage.ObjectState{Definition: d}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		api      string
		captured bool
	}{{"49.0", false}, {"50.0", true}, {"51.0", true}, {"69.0", false}, {"68.0", true}, {"49.0", false}} {
		want := 0
		label := "'Knowledge__kav'"
		if tc.captured {
			want = 2
			label = "null"
		}
		source := fmt.Sprintf(`Integer seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) if(e.getValue()=='Knowledge__kav'||e.getValue()=='Knowledge__ka') seen++; System.assertEquals(%d,seen); seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.RecordType.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) if(e.getValue()=='Knowledge__kav') {System.assertEquals(%s,e.getLabel()); seen++;} System.assertEquals(1,seen);`, want, label)
		p, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: tc.api})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = machine.Execute(p); err != nil {
			t.Fatalf("API %s: %v", tc.api, err)
		}
	}
}

func TestKnowledgePicklistQualifiedCacheKeyVersionTransitions(t *testing.T) {
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "49.0"}
	before := machine.fieldDescribeCacheKey("ListView", "ListView.SobjectType")
	machine.currentMethod = Method{APIVersion: "50.0"}
	captured := machine.fieldDescribeCacheKey("ListView", "ListView.SobjectType")
	if before == captured {
		t.Fatal("qualified field cache key reused across the captured API boundary")
	}
	machine.currentMethod = Method{APIVersion: "69.0"}
	if after := machine.fieldDescribeCacheKey("ListView", "ListView.SobjectType"); after != before {
		t.Fatal("uncaptured version did not recover the baseline key")
	}
}

func TestKnowledgePicklistNamespacedCacheKeyVersionTransitions(t *testing.T) {
	org := testDataOrg()
	org.Namespace = "ns"
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "49.0"}
	before := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType")
	machine.currentMethod = Method{APIVersion: "50.0"}
	if captured := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType"); captured == before {
		t.Fatal("namespaced alias reused across the captured API boundary")
	}
}

// The native sweep captured whole API versions only. Direct VM callers can
// provide unnormalized versions, so these keep the baseline picklist.
func TestKnowledgePicklistUncapturedVersionSpellings(t *testing.T) {
	for _, api := range []string{"67.1", "050.0"} {
		t.Run(api, func(t *testing.T) {
			d := storage.ObjectDefinition{APIName: "ListView"}
			storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
			org := testDataOrg()
			org.Objects["ListView"] = storage.ObjectState{Definition: d}
			machine := New(nil)
			machine.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`Integer seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) if(e.getValue()=='Knowledge__kav'||e.getValue()=='Knowledge__ka') seen++; System.assertEquals(0,seen);`, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The execution frame takes precedence; an empty frame uses the org version.
func TestKnowledgePicklistVersionSource(t *testing.T) {
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		source, org string
		want        bool
	}{
		{" 67.0 ", "49.0", true}, {"49.0", "67.0", false},
		{"", "67.0", true}, {" ", "49.0", false},
		{"67.1", "67.0", false}, {"", " 67.0 ", false},
	} {
		machine.currentMethod.APIVersion = tc.source
		org.APIVersion = tc.org
		if got := machine.knowledgePicklistCapturedVersion(); got != tc.want {
			t.Errorf("source %q org %q: got %t, want %t", tc.source, tc.org, got, tc.want)
		}
	}
}

// Cache identity follows changes to the fallback version and namespace on one VM.
func TestKnowledgePicklistCacheOrgVersionAndNamespaceTransitions(t *testing.T) {
	org := testDataOrg()
	org.APIVersion = "49.0"
	machine := New(nil)
	machine.SetOrg(&org)
	baseline := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType")
	org.APIVersion = "50.0"
	if got := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType"); got != baseline {
		t.Fatal("an unrelated namespace alias changed cache identity")
	}
	org.Namespace = "ns"
	if got := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType"); got == baseline {
		t.Fatal("namespace change did not select the captured field key")
	}
	org.APIVersion = "49.0"
	if got := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType"); got != baseline {
		t.Fatal("org version change did not restore the baseline key")
	}
	org.APIVersion = "50.0"
	org.Namespace = "other"
	if got := machine.fieldDescribeCacheKey("ListView", "ns__SobjectType"); got != baseline {
		t.Fatal("namespace replacement did not restore the baseline key")
	}
}
