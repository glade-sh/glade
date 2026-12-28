package vm

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// The golden bytes were captured from origin/main using the same fixture and call sequence.
var childDescribeGoldenCalls = map[string]int{}

func goldenChildDescribe(t *testing.T, machine *VM, name string) []byte {
	t.Helper()
	base := t.Name() + "|" + name
	ordinal := childDescribeGoldenCalls[base]
	if ordinal == 0 {
		t.Cleanup(func() { delete(childDescribeGoldenCalls, base) })
	}
	childDescribeGoldenCalls[base] = ordinal + 1
	key := fmt.Sprintf("%s|%d", base, ordinal)
	var entries map[string]json.RawMessage
	readChildDescribeGolden(t, "testdata/child_describe_parent.json.gz", &entries)
	want, ok := entries[key]
	if !ok {
		t.Fatalf("missing parent golden for %s", key)
	}

	// Capture the added rows with child pruning disabled. Keep the parent
	// golden intact and combine it with the approved custom-object ordering.
	var supplement struct {
		Keys          []string
		Relationships []json.RawMessage
	}
	readChildDescribeGolden(t, "testdata/child_describe_unnamed.json.gz", &supplement)
	withSupplement := slices.Contains(supplement.Keys, key)
	absent := nativeChildDescribeAbsences(t, name, machine.currentMethod.APIVersion)
	cascades := nativePartnerCascades(t, name)
	unnamed := bytes.Contains(want, []byte(`"relationshipName":{"kind":"string"}`)) ||
		bytes.Contains(want, []byte(`"relationshipName":{"kind":"string","text":"AIInsightValues"}`))
	if !withSupplement && len(absent) == 0 && len(cascades) == 0 && !unnamed {
		return want
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(want, &rows); err != nil {
		t.Fatal(err)
	}
	if withSupplement {
		rows = append(rows, supplement.Relationships...)
	}
	type relationshipRow struct {
		raw          json.RawMessage
		child, field string
	}
	ordered := make([]relationshipRow, 0, len(rows))
	for _, raw := range rows {
		var value Value
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		token := value.Fields["field"].Fields
		child, field := token["object"].Text, token["field"].Text
		if absent[[3]string{value.Fields["relationshipName"].Text, child, field}] {
			continue
		}
		// NATIVE unnamed_child_relationship/org.tsv and child_relationship_names/org.tsv.
		// The original walk invented an owner edge on every standard object.
		// Check for an owner in the schema independently of the child walk.
		if field == "OwnerId" && value.Fields["relationshipName"].Text == "" && !goldenChildHasOwner(machine, child) {
			continue
		}
		if child == "AIInsightValue" && field == "SobjectLookupValueId" {
			raw = bytes.Replace(raw, []byte(`"relationshipName":{"kind":"string","text":"AIInsightValues"}`), []byte(`"relationshipName":{"kind":"null"}`), 1)
		}
		// An unnamed edge carries a null name, including a self reference.
		raw = bytes.Replace(raw, []byte(`"relationshipName":{"kind":"string"}`), []byte(`"relationshipName":{"kind":"null"}`), 1)
		if cascades[child+"."+field+":"+value.Fields["relationshipName"].Text] {
			raw = bytes.Replace(raw, []byte(`"cascadeDelete":{"kind":"boolean"}`), []byte(`"cascadeDelete":{"kind":"boolean","bool":true}`), 1)
		}
		ordered = append(ordered, relationshipRow{raw: raw, child: child, field: field})
	}
	if withSupplement {
		slices.SortStableFunc(ordered, func(a, b relationshipRow) int {
			return cmp.Or(cmp.Compare(a.child, b.child), cmp.Compare(a.field, b.field))
		})
	}
	rows = rows[:0]
	for _, row := range ordered {
		rows = append(rows, row.raw)
	}
	want, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	return want
}

func goldenChildHasOwner(machine *VM, child string) bool {
	if _, standard := storage.ResolveKnownStandardObjectName(child); !standard || storage.IsOwnerBackedObject(child) {
		return true
	}
	def := machine.Org.Objects[child].Definition.Clone()
	storage.EnsureStandardObjectFields(&def)
	if _, declared := def.Fields["OwnerId"]; declared {
		return true
	}
	return slices.ContainsFunc(def.Relations, func(r storage.Relationship) bool { return r.Field == "OwnerId" })
}

// nativePartnerCascades names the partner and contact role relationships of a
// parent that delete their rows with it. The golden predates these captures.
//
// NATIVE internal/apextest/testdata/conformance/opportunity_partner/org.tsv flags 50.0-68.0
// NATIVE internal/apextest/testdata/conformance/cascade_undelete/flags.tsv 50.0-68.0
func nativePartnerCascades(t *testing.T, parent string) map[string]bool {
	t.Helper()
	cascades := make(map[string]bool)
	for _, row := range testutil.ReadCaptureTSV(t, "../apextest/testdata/conformance/opportunity_partner/org.tsv")[1:] {
		if row[1] != "flags" {
			continue
		}
		for _, line := range strings.Split(row[2], `\n`) {
			object, children, _ := strings.Cut(line, "=")
			if object != parent {
				continue
			}
			for _, child := range strings.Fields(children) {
				if edge, ok := strings.CutSuffix(child, ",cascade=true,restrict=false"); ok {
					cascades[edge] = true
				}
			}
		}
	}
	for _, row := range testutil.ReadCaptureTSV(t, "../apextest/testdata/conformance/cascade_undelete/flags.tsv")[1:] {
		if row[1] == parent && row[5] == "true" {
			cascades[row[2]+"."+row[3]+":"+row[4]] = true
		}
	}
	return cascades
}

// The parent VM golden predates the versioned standard child describe capture.
// A selected edge missing from the native walk must also be absent from the
// expected bytes for that source API.
func nativeChildDescribeAbsences(t *testing.T, parent, api string) map[[3]string]bool {
	t.Helper()
	if api == "" {
		return nil
	}
	const fixture = "../../testdata/conformance/standard_platform_child_fields/"
	absent := make(map[[3]string]bool)
	for _, row := range testutil.ReadCaptureTSV(t, fixture+"cases.tsv")[1:] {
		if row[0] == parent {
			absent[[3]string{row[1], row[2], row[3]}] = true
		}
	}
	if len(absent) == 0 {
		return nil
	}
	captured := false
	for _, row := range testutil.ReadCaptureTSV(t, fixture+"org.tsv")[1:] {
		if row[0] == api && row[1] == "anonymous" {
			captured = true
			fields := strings.SplitN(row[2], "|", 5)
			if len(fields) != 5 {
				t.Fatalf("invalid native child describe row for API %s", api)
			}
			if fields[0] == parent {
				delete(absent, [3]string{fields[1], fields[2], fields[3]})
			}
		}
	}
	if !captured {
		t.Fatalf("missing native child describe walk for API %s", api)
	}
	return absent
}

func readChildDescribeGolden(t *testing.T, path string, out any) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatal(err)
	}
}

func compareChildDescribeWithBaseline(t *testing.T, machine *VM, name string) {
	t.Helper()
	got, err := json.Marshal(machine.describeChildRelationships(name))
	if err != nil {
		t.Fatal(err)
	}
	want := goldenChildDescribe(t, machine, name)
	if !bytes.Equal(got, want) {
		t.Fatalf("child describe %q differs from parent (got %d bytes, want %d)", name, len(got), len(want))
	}
}

func describePruningTemplate() RestoredRuntimeTemplate {
	org := shapedLazyOrg([]string{"MultiCurrency"})
	for i := 0; i < 120; i++ {
		parent := fmt.Sprintf("Root%03d__c", i)
		child := fmt.Sprintf("Branch%03d__c", i)
		org.Objects[parent] = candidatePlanObject(parent)
		state := candidatePlanChild(child, parent, "Children__r", 4)
		storage.EnsureStandardObjectFields(&state.Definition)
		org.Objects[child] = state
	}
	org.ClearRuntimeSchemaStamp()
	return NewRestoredRuntimeTemplate(org, New(nil))
}

func describePruningClone(template RestoredRuntimeTemplate) *VM {
	org := template.CloneOrg()
	machine := template.CloneMachine(nil)
	machine.SetRuntimeTemplateOrg(&org)
	return machine
}

func TestDescribeChildPruningMatchesBaseline(t *testing.T) {
	template := describePruningTemplate()
	for _, name := range []string{"Root000__c", "root001__C", "Account", "User", "Missing__c", "Ωther__c"} {
		t.Run(name, func(t *testing.T) {
			compareChildDescribeWithBaseline(t, describePruningClone(template), name)
		})
	}
}

func TestDescribeUnnamedSupplementPreservesNamedChildRelationship(t *testing.T) {
	const parent, child, field = "Parent__c", "ContentVersion", "FirstPublishLocationId"
	const relationshipName = "ReviewVersions"
	org := candidatePlanOrg(0)
	storage.EnsureStandardObject(&org, child)
	object := org.Objects[child]
	object.Definition = object.Definition.Clone()
	object.Definition.Relations = append(object.Definition.Relations, storage.Relationship{
		Field: field, ParentObjects: []string{parent}, ChildRelationship: relationshipName,
	})
	org.Objects[child] = object

	machine := candidatePlanMachine(&org)
	var names []string
	for _, entry := range machine.describeChildRelationships(parent) {
		token := entry.Fields["field"].Fields
		if token["object"].Text == child && token["field"].Text == field {
			names = append(names, entry.Fields["relationshipName"].Text)
		}
	}
	if want := []string{relationshipName, ""}; !slices.Equal(names, want) {
		t.Errorf("child relationship names = %q, want %q", names, want)
	}
	if _, err := soql.ParseAndExecute(org, "SELECT Id, (SELECT Id FROM ReviewVersions) FROM Parent__c"); err != nil {
		t.Errorf("named child relationship failed in SOQL: %v", err)
	}
	if _, err := soql.ParseAndExecute(org, "SELECT Id, (SELECT Id FROM FirstPublishLocationId) FROM Parent__c"); err == nil {
		t.Error("SOQL accepted the unnamed edge as a relationship name")
	}
}

func TestDescribeChildPruningInvalidation(t *testing.T) {
	template := describePruningTemplate()
	machine := describePruningClone(template)
	_ = machine.describeChildRelationships("Root000__c")
	definition, ok := storage.EnsureMutableObjectDefinition(machine.Org, "Branch000__c")
	if !ok {
		t.Fatal("missing child definition")
	}
	for i := range definition.Relations {
		if definition.Relations[i].Field == "Parent__c" {
			definition.Relations[i].ParentObjects = []string{"Root001__c"}
		}
	}
	field := definition.Fields["Parent__c"]
	field.ReferenceTo = []string{"Root001__c"}
	definition.Fields["Parent__c"] = field
	machine.SetRuntimeTemplateOrg(machine.Org)
	compareChildDescribeWithBaseline(t, machine, "Root001__c")
	compareChildDescribeWithBaseline(t, describePruningClone(template), "Root000__c")
}

func BenchmarkDescribeChildRelationshipsSpread(b *testing.B) {
	template := describePruningTemplate()
	names := []string{"Root000__c", "Root001__c", "Root002__c", "Root003__c", "Account", "Contact"}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		machine := describePruningClone(template)
		for _, name := range names {
			_ = machine.describeChildRelationships(name)
		}
	}
}
