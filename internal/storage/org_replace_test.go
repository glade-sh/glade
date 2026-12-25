package storage

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// lateStandardObjects returns two catalog objects that org still owes.
func lateStandardObjects(t *testing.T, org *OrgState) (first, second string) {
	t.Helper()
	for _, name := range KnownStandardObjectNames() {
		if _, owed := LazyStandardObjectName(org, name); !owed || len(StandardKeyPrefix(name)) != 3 {
			continue
		}
		if first != "" {
			return first, name
		}
		first = name
	}
	t.Fatal("the org owes fewer than two objects")
	return "", ""
}

// The org with the second late object must not carry a number that the org with
// the first one carried, neither the generation nor the count of changes.
func TestReplaceAfterALateObjectStartsAGeneration(t *testing.T) {
	for name, enable := range map[string]func(*OrgState){
		"legacy": (*OrgState).EnableLazyStandardSpread, "source": (*OrgState).EnableStandardSpreadSource,
	} {
		t.Run(name, func(t *testing.T) {
			org := NewOrgState()
			enable(&org)
			org.RuntimeSchemaStamp = "stamped"
			first, second := lateStandardObjects(t, &org)
			copied := SnapshotRuntimeOrg(&org)
			install := func(name string) (generation, changes uint64) {
				if _, ok := EnsureLazyStandardObject(&org, name); !ok {
					t.Fatalf("%s was not installed", name)
				}
				return org.RuntimeGenerationID(), org.SchemaGeneration()
			}
			generation, changes := install(first)
			org.Replace(copied)
			if _, held := org.Objects[first]; held {
				t.Fatalf("%s is still there", first)
			}
			if generationNow, changesNow := install(second); generationNow == generation || changesNow <= changes {
				t.Fatalf("generation %d and change %d stood for %s, now %d and %d stand for %s", generation, changes, first, generationNow, changesNow, second)
			}
			if _, ok := ResolveObjectName(org, second); !ok {
				t.Fatalf("%s does not resolve", second)
			}
		})
	}
}

// Every change of a definition clears the stamp, which starts a generation. So
// the rollback of a new field ends what was kept about it, at an equal number
// of objects.
func TestReplaceAfterAChangedDefinitionStartsAGeneration(t *testing.T) {
	for name, change := range map[string]func(*OrgState){
		"field": func(org *OrgState) {
			account := org.Objects["Account"]
			account.Definition = account.Definition.Clone()
			account.Definition.Fields["Late__c"] = Field{APIName: "Late__c", Type: FieldString}
			org.Objects["Account"] = account
			org.ClearRuntimeSchemaStamp()
		},
		"definition opened for writing": func(org *OrgState) { EnsureMutableObjectDefinition(org, "Account") },
		"stamp cleared":                 (*OrgState).ClearRuntimeSchemaStamp,
	} {
		t.Run(name, func(t *testing.T) {
			org := NewOrgState()
			org.EnableStandardSpreadSource()
			org.RuntimeSchemaStamp = "stamped"
			copied, before := SnapshotRuntimeOrg(&org), org.RuntimeGenerationID()
			change(&org)
			generation, changes := org.RuntimeGenerationID(), org.SchemaGeneration()
			if generation == before {
				t.Fatal("the change started no generation")
			}
			org.Replace(copied)
			if now := org.RuntimeGenerationID(); now == before || now == generation || org.SchemaGeneration() <= changes {
				t.Fatalf("generation %d, then %d, after the rollback %d", before, generation, now)
			}
		})
	}
}

// A rollback that takes no object away keeps the generation and what hangs on
// it. A deletion since the copy counts as another schema at any object count.
func TestReplaceKeepsTheGenerationOfAnEqualSchema(t *testing.T) {
	org := NewOrgState()
	org.EnableStandardSpreadSource()
	org.RuntimeSchemaStamp = "stamped"
	generation, changes := org.RuntimeGenerationID(), org.SchemaGeneration()
	copied := SnapshotRuntimeOrg(&org)
	account, _ := EnsureMutableObjectRecords(&org, "Account")
	account.PutRecord("001000000000001AAA", Record{ID: "001000000000001AAA", Object: "Account"})
	org.Objects["Account"] = *account
	org.Replace(copied)
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatal("the record is still there")
	}
	if org.RuntimeGenerationID() != generation || org.SchemaGeneration() != changes || org.RuntimeSchemaStamp != "stamped" {
		t.Fatal("a rollback of records started a generation")
	}

	copied = SnapshotRuntimeOrg(&org)
	first, _ := lateStandardObjects(t, &org)
	EnsureLazyStandardObject(&org, first)
	DeleteObject(&org, "Account")
	if len(org.Objects) != len(copied.Objects) {
		t.Fatal("the test needs equal counts")
	}
	changed := org.SchemaGeneration()
	org.Replace(copied)
	if org.RuntimeGenerationID() == generation || org.SchemaGeneration() <= changed {
		t.Fatal("the generation from before the deletion came back")
	}
}

// A new place that puts an org back must call Replace too, or everything kept
// about the schema can answer for objects that are gone.
func TestOrgsAreReplacedByReplace(t *testing.T) {
	assigned := regexp.MustCompile(`(?m)^\s*\*[\w.]*[oO]rg(State)? = `)
	setup := map[string]bool{ // Nobody has asked these orgs anything yet.
		"internal/apextest/runner.go":              true,
		"internal/resource/owner_sharing_rules.go": true,
		"internal/resource/resource.go":            true,
	}
	scanned := 0
	root := filepath.Join("..", "..")
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			name = filepath.ToSlash(name)
			if entry.IsDir() {
				if entry.Name() == "testdata" || entry.Name() == "node_modules" || name == "internal/storage" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || setup[name] {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scanned++
			for _, found := range assigned.FindAll(source, -1) {
				t.Errorf("%s: %q must be a call of OrgState.Replace", name, strings.TrimSpace(string(found)))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if scanned < 500 {
		t.Fatalf("only %d files were read", scanned)
	}
}
