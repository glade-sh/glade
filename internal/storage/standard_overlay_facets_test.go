package storage

import (
	"crypto/sha256"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestOverlayFacetsMatchEveryStubCatalogMember(t *testing.T) {
	checked := 0
	for _, entry := range standardDescribeCatalogV2Index {
		if !standardSObjectStubHasFieldsExact(entry.Name) {
			continue
		}
		describe, err := decodeStandardDescribeCatalogV2Member(standardDescribeCatalogV2Pack, entry)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := catalogOverlayFacets(strings.ToLower(entry.Name))
		if !ok {
			t.Fatalf("no overlay facets for %s", entry.Name)
		}
		var references []Field
		var currency []string
		for _, f := range describe.Fields {
			if strings.EqualFold(f.Type, "currency") {
				currency = append(currency, f.Name)
			}
			if strings.EqualFold(f.Type, "reference") && !FieldFlagValue(f.DeprecatedAndHidden, false) {
				references = append(references, Field{APIName: f.Name, RelationshipName: f.RelationshipName, ReferenceTo: append([]string(nil), f.ReferenceTo...)})
			}
		}
		if !slices.EqualFunc(references, got.References, func(a, b Field) bool { return reflect.DeepEqual(a, b) }) || !slices.Equal(currency, got.Currency) {
			t.Fatalf("%s overlay fields differ from the describe member", entry.Name)
		}
		checked++
	}
	if checked == 0 || checked != len(overlayFacetRows()) {
		t.Fatalf("checked %d catalog entries, have %d overlay rows", checked, len(overlayFacetRows()))
	}
}

func TestOverlayFacetsRepairsTaskWithStaleProjection(t *testing.T) {
	const target = "PrivacyRTBFRequest"
	withoutTarget := func(targets []string) []string {
		return slices.DeleteFunc(slices.Clone(targets), func(name string) bool { return name == target })
	}

	definition := enrichedStandardOverlayDefinition("Task", nil)
	what := definition.Fields["WhatId"]
	if !slices.Contains(what.ReferenceTo, target) {
		t.Fatalf("Task.WhatId catalog definition is missing %s", target)
	}
	what.ReferenceTo = withoutTarget(what.ReferenceTo)
	definition.Fields["WhatId"] = what
	if !legacyStandardStubReferenceFieldsNeedRepair(definition, nil) {
		t.Fatal("fold11 V2 lookup did not detect the missing target")
	}

	facets, ok := catalogOverlayFacets("Task")
	if !ok {
		t.Fatal("missing current Task projection")
	}
	for i := range facets.References {
		ref := &facets.References[i]
		if ref.APIName == "WhatId" {
			ref.ReferenceTo = withoutTarget(ref.ReferenceTo)
		}
	}
	stale, err := json.Marshal(facets)
	if err != nil {
		t.Fatal(err)
	}

	previousRows := overlayFacetRows
	previousPlans := standardOverlayCheckPlans.Load()
	for _, tc := range []struct {
		name string
		row  string
	}{
		{"legacy row without a digest", string(stale)},
		{"row with a stale digest", strings.Repeat("0", 2*sha256.Size) + "\t" + string(stale)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overlayFacetRows = func() map[string]string {
				return map[string]string{"Task": tc.row}
			}
			standardOverlayCheckPlans.Store(nil)
			t.Cleanup(func() {
				overlayFacetRows = previousRows
				standardOverlayCheckPlans.Store(previousPlans)
			})

			definition := definition.Clone()
			if !standardFieldsOverlayNeedsRefresh(definition, "") {
				t.Fatal("stale Task projection hid the missing WhatId target")
			}
			EnsureStandardObjectFields(&definition)
			if !slices.Contains(definition.Fields["WhatId"].ReferenceTo, target) {
				t.Fatalf("refresh did not restore Task.WhatId target %s", target)
			}
		})
	}
}
