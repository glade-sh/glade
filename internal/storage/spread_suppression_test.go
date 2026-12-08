package storage

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestSpreadSuppressionConcurrentAccess(t *testing.T) {
	registry := newSpreadSuppression()
	org := NewOrgState()
	org.StandardSpreadSuppressed = registry
	other := org
	other.StandardSpreadSuppressed = newSpreadSuppression()
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			if len(canonicalStandardSpreadNames()) == 0 {
				t.Error("missing canonical spread names")
			}
			for i := 0; i < 40; i++ {
				name := fmt.Sprintf("object-%d-%d", worker, i)
				registry.put(name, "fingerprint")
				if got, ok := registry.lookup(name); !ok || got != "fingerprint" {
					t.Errorf("missing registry entry %s", name)
				}
				if _, err := json.Marshal(registry); err != nil {
					t.Error(err)
				}
				if org.PersistedFieldsIdentical(other) {
					t.Error("different registries compared equal")
				}
			}
		}(worker)
	}
	wg.Wait()
	if got := len(registry.snapshot()); got != 160 {
		t.Fatalf("registry entries %d, want 160", got)
	}
}

func TestSpreadSuppressionIsolatedAcrossRuntimeClones(t *testing.T) {
	org := NewOrgState()
	org.EnableStandardSpreadSource()
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := ResolveObjectName(org, "CareProgram"); !ok {
		t.Fatal("inventory object did not resolve")
	}
	before, ok := org.StandardSpreadSuppressed.lookup("CareProgram")
	if !ok {
		t.Fatal("by-value lookup lost suppression state")
	}
	for name, clone := range map[string]OrgState{
		"clone": org.Clone(), "runtime": org.CloneRuntime(), "frozen": org.CloneRuntimeFrozenDefinition(), "shared": org.CloneRuntimeFrozenShared(), "shallow": org.CloneObjectsShallow(0),
	} {
		t.Run(name, func(t *testing.T) {
			clone.StandardSpreadSuppressed.put("CareProgram", "changed")
			if got, _ := org.StandardSpreadSuppressed.lookup("CareProgram"); got != before {
				t.Fatal("clone changed original suppression")
			}
		})
	}
}

func TestOrgStateInvalidJSONRetainsDecodeError(t *testing.T) {
	org := NewOrgState()
	err := json.Unmarshal([]byte(`{"features":5}`), &org)
	const want = "json: cannot unmarshal number into Go struct field OrgState.features of type []string"
	if err == nil || err.Error() != want {
		t.Fatalf("decode error %v, want %q", err, want)
	}
}

func TestSpreadSuppressionRestoresLegacyFingerprint(t *testing.T) {
	const objectName = "CareProgram"
	// Product v0.3.16 fingerprint for a definition with only the API name.
	const fingerprint = "9137587cf9c248c08e11e3da829f1bdf5e6489236f9e755d82efeafdec267d3f"
	org := NewOrgState()
	org.StandardSpreadCapturedPlain = true
	org.StandardSpreadSuppressed = newSpreadSuppression()
	org.StandardSpreadSuppressed.put(objectName, fingerprint)
	org.Objects[objectName] = ObjectState{Definition: ObjectDefinition{APIName: objectName}}
	data, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	var restored OrgState
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if !restored.SuppressesSpreadObject(objectName) {
		t.Fatal("the persisted suppression did not recognize the legacy field inventory")
	}

	object := restored.Objects[objectName]
	object.Definition.CompleteFieldSnapshot = true
	restored.Objects[objectName] = object
	if restored.SuppressesSpreadObject(objectName) {
		t.Fatal("a complete field snapshot should invalidate the legacy suppression")
	}
}

func TestSpreadSuppressionRestoresLegacyPicklistFingerprint(t *testing.T) {
	const fingerprint = "efa3b1e323406f96227137db9388bbe5576199c23ed27677046053608a096201"
	restored := restoreSuppressedPicklistOrg(t, fingerprint)
	if !restored.SuppressesSpreadObject("CareProgram") {
		t.Fatal("loading a legacy picklist exposed a suppressed object")
	}
	object := restored.Objects["CareProgram"]
	value := &object.Definition.Fields["Status"].PicklistValues[0]
	value.CatalogSynthesized = true
	if restored.SuppressesSpreadObject("CareProgram") {
		t.Fatal("editing picklist provenance should invalidate the suppression")
	}
	value.CatalogSynthesized = false
	value.GroupingString = "New group"
	if restored.SuppressesSpreadObject("CareProgram") {
		t.Fatal("editing picklist grouping should invalidate the suppression")
	}
}

func TestSpreadSuppressionRestoresPinnedPicklistFingerprint(t *testing.T) {
	// Fingerprint persisted for this definition by 9ac0d7e264.
	const fingerprint = "46e30f3585031da8c118f73183221feef019b7001904e521f0c2248d5dcc93d9"
	restored := restoreSuppressedPicklistOrg(t, fingerprint)
	t.Run("load", func(t *testing.T) {
		if !restored.SuppressesSpreadObject("CareProgram") {
			t.Fatal("loading the integration base marker exposed a suppressed object")
		}
	})
	t.Run("JSON save", func(t *testing.T) {
		data, err := json.Marshal(restored)
		if err != nil {
			t.Fatal(err)
		}
		var saved OrgState
		if err := json.Unmarshal(data, &saved); err != nil {
			t.Fatal(err)
		}
		if !saved.SuppressesSpreadObject("CareProgram") {
			t.Fatal("saving the integration base marker to JSON exposed a suppressed object")
		}
	})
	t.Run("gob save", func(t *testing.T) {
		saved := restored
		saved.StandardSpreadSuppressed = restored.SpreadSuppressionForGob()
		saved.RebaseDecodedSpreadSuppression()
		if !saved.SuppressesSpreadObject("CareProgram") {
			t.Fatal("rebasing the integration base marker for gob exposed a suppressed object")
		}
	})
	t.Run("edit", func(t *testing.T) {
		object := restored.Objects["CareProgram"]
		value := &object.Definition.Fields["Status"].PicklistValues[0]
		value.CatalogSynthesized = true
		if restored.SuppressesSpreadObject("CareProgram") {
			t.Fatal("editing picklist provenance should invalidate the suppression")
		}
		value.CatalogSynthesized = false
		value.GroupingString = "New group"
		if restored.SuppressesSpreadObject("CareProgram") {
			t.Fatal("editing picklist grouping should invalidate the suppression")
		}
	})
}

func restoreSuppressedPicklistOrg(t *testing.T, fingerprint string) OrgState {
	t.Helper()
	const saved = `{
		"standardSpreadCapturedPlain": true,
		"standardSpreadSuppressed": {
			"CareProgram": "%s"
		},
		"objects": {
			"CareProgram": {"definition": {"apiName": "CareProgram", "fields": {
				"Status": {"apiName": "Status", "type": "PICKLIST", "picklistValues": [
					{"value": "Active", "active": true}
				]}
			}}}
		}
	}`
	var restored OrgState
	if err := json.Unmarshal([]byte(fmt.Sprintf(saved, fingerprint)), &restored); err != nil {
		t.Fatal(err)
	}
	return restored
}

func TestSuppressedSpreadVisibilityStampInputs(t *testing.T) {
	org := NewOrgState()
	org.StandardSpreadCapturedPlain = true
	org.StandardSpreadSuppressed = newSpreadSuppression()
	org.StandardSpreadSuppressed.put("CareProgram", "original")
	object := ObjectState{Definition: ObjectDefinition{APIName: "CareProgram"}}
	org.Objects["CareProgram"] = object
	baseline := org.SuppressedSpreadVisibilityStamp()
	if baseline == "" {
		t.Fatal("missing captured shape stamp")
	}
	check := func(label string) {
		t.Helper()
		if org.SuppressedSpreadVisibilityStamp() == baseline {
			t.Fatalf("%s did not invalidate the visibility stamp", label)
		}
	}
	org.StandardSpreadCapturedPlain = false
	check("shape")
	org.StandardSpreadCapturedPlain = true
	org.StandardSpreadSuppressed.put("CareProgram", "changed")
	check("recorded fingerprint")
	org.StandardSpreadSuppressed.put("CareProgram", "original")
	org.StandardSpreadSuppressed.put("Other", "fingerprint")
	check("registry membership")
	org.StandardSpreadSuppressed.replace(map[string]string{"CareProgram": "original"})
	delete(org.Objects, "CareProgram")
	check("object existence")
	org.Objects["CareProgram"] = object
	object.Definition.Label = "edited"
	org.Objects["CareProgram"] = object
	check("definition content")
	object.Definition.Label = ""
	object.SetRecords(map[ID]Record{"a00000000000001": {ID: "a00000000000001"}})
	org.Objects["CareProgram"] = object
	check("record presence")
}
