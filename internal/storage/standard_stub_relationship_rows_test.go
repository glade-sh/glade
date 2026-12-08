package storage

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMergeStubRelationshipRowsMatchesSequentialMerge(t *testing.T) {
	row := Relationship{
		Field: "WhatId", ChildRelationship: "Activities", ParentRelationship: "What", Polymorphic: true,
		JunctionIDListNames: []string{"first junction"}, CascadeDelete: true,
	}
	var rows []Relationship
	for i := range 32 {
		next := row
		next.ParentObjects = []string{fmt.Sprintf("Target%d", i)}
		rows = append(rows, next)
	}
	rows[12].ParentObjects = []string{"TARGET0"}
	rows[12].JunctionIDListNames = []string{"later junction"}
	rows[12].CascadeDelete = false
	rows[28].ParentObjects = []string{"Æ"}
	rows[30].ParentRelationship = "Different"
	for name, existing := range map[string][]Relationship{
		"new":       nil,
		"named":     {{Field: "WHATID", ChildRelationship: "activities", ParentObjects: []string{"Target4", "Old", "OLD", ""}}},
		"unnamed":   {{Field: "WhatId", ParentObjects: []string{"Target2", "Before"}}},
		"competing": {{Field: "WhatId", ParentObjects: []string{"Target2"}}, row},
		"nonASCII":  {{Field: "WhatId", ChildRelationship: "Activities", ParentObjects: []string{"Æ", "Ç"}}},
	} {
		t.Run(name, func(t *testing.T) {
			initial := ObjectDefinition{Relations: existing}
			want, got := initial.Clone(), initial.Clone()
			mergeStandardRelationships(&want, rows)
			mergeStubRelationshipRows(&got, rows)
			if !reflect.DeepEqual(got.Relations, want.Relations) {
				t.Fatalf("batched relationships differ from sequential merge:\ngot %v\nwant %v", got.Relations, want.Relations)
			}
			for _, rel := range got.Relations {
				for i := range rel.ParentObjects {
					rel.ParentObjects[i] = "mutated"
				}
			}
			for _, source := range [][]Relationship{rows, existing} {
				for _, rel := range source {
					for _, parent := range rel.ParentObjects {
						if parent == "mutated" {
							t.Fatal("merged parents alias the input")
						}
					}
				}
			}
		})
	}

	t.Run("allocations", func(t *testing.T) {
		var definition ObjectDefinition
		allocs := testing.AllocsPerRun(10, func() {
			definition = ObjectDefinition{APIName: "ContentDocumentLink"}
			mergeStandardSObjectStubRelationships(&definition, nil)
		})
		const minTargets = 100
		hasPolymorphicTargets := false
		for _, relationship := range definition.Relations {
			if relationship.Field == "LinkedEntityId" && relationship.Polymorphic && len(relationship.ParentObjects) >= minTargets {
				hasPolymorphicTargets = true
				break
			}
		}
		if !hasPolymorphicTargets {
			t.Fatalf("ContentDocumentLink.LinkedEntityId needs at least %d polymorphic targets to exercise the budget", minTargets)
		}

		// Merging the catalog rows one at a time repeatedly allocates and deduplicates
		// a growing target list. Leave headroom for catalog and allocator changes.
		const budget = 1024
		t.Logf("ContentDocumentLink relationship merge allocated %.0f times per run", allocs)
		if allocs > budget {
			t.Fatalf("ContentDocumentLink relationship merge: %.0f allocations per run, budget %d", allocs, budget)
		}
	})
}
