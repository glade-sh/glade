package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Schema-only merging must not let a middle definition choose a field type
// that differs from the type used at runtime.
func TestAnalyzeAnonymousAggregateKeepsNumericFieldAcrossEquivalentDefinitions(t *testing.T) {
	index := typesys.Index{Objects: []schema.Object{
		{Name: "probe__c", Partial: true, Fields: []schema.Field{{Name: "Amount__c", Type: "Number"}}},
		{Name: "PROBE__c", Fields: []schema.Field{{Name: "Amount__c", Type: "Text"}}},
		{Name: "Probe__c", Fields: []schema.Field{{Name: "Amount__c", Type: "Number"}}},
	}}
	const body = "AggregateResult[] rows = [SELECT SUM(Amount__c) total FROM Probe__c];"
	if result := AnalyzeAnonymous(index, body, "67.0"); result.HasErrors() {
		t.Fatalf("numeric SUM rejected: %v", result.Diagnostics)
	}
}

// A trigger-only project has no types, so it takes the schema-only path.
// A complete __e definition keeps its event identity after a partial one.
func TestTriggerOnlyProjectKeepsPlatformEventIdentityAcrossDefinitions(t *testing.T) {
	root := t.TempDir()
	trigger := filepath.Join(root, "T.trigger")
	writeSemaFile(t, trigger, "trigger T on Account (before insert) { Notice__e ev = new Notice__e(); update ev; }")
	objects := []schema.Object{
		{Name: "Account"},
		{Name: "Notice__e", Partial: true, Fields: []schema.Field{{Name: "Payload__c", Type: "Text"}}},
		{Name: "Notice__e"},
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{trigger}}, schema.Schema{Objects: objects})
	if len(index.Types) != 0 {
		t.Fatalf("expected a trigger-only index, got %d types", len(index.Types))
	}
	const want = "DML operation Update not allowed on Notice__e"
	for _, d := range Analyze(index).Diagnostics {
		if d.Message == want || d.NativeMessage == want {
			return
		}
	}
	t.Fatalf("expected %q", want)
}

func TestAnalyzeAnonymousKeepsMergedPartialFieldTokensOpen(t *testing.T) {
	for _, tc := range []struct {
		name            string
		partialFirst    bool
		snapshot        bool
		partialSnapshot bool
	}{
		{name: "partial-first", partialFirst: true},
		{name: "definition-first"},
		{name: "complete-snapshot", snapshot: true},
		{name: "partial-snapshot", partialSnapshot: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			partial := schema.Object{
				Name: "PROBE__c", Partial: true, FieldsComplete: tc.partialSnapshot, CompleteSnapshot: tc.partialSnapshot,
				Fields: []schema.Field{{Name: "KnownFromPartial__c", Type: "Text"}},
			}
			definition := schema.Object{
				Name: "Probe__c", FieldsComplete: tc.snapshot, CompleteSnapshot: tc.snapshot,
				Fields: []schema.Field{{Name: "KnownFromDefinition__c", Type: "Text"}},
			}
			objects := []schema.Object{definition, partial}
			if tc.partialFirst {
				objects[0], objects[1] = objects[1], objects[0]
			}
			index := typesys.Index{Objects: objects}
			for _, field := range []string{"KnownFromPartial__c", "KnownFromDefinition__c", "MissingFromPartial__c"} {
				result := AnalyzeAnonymous(index, "Schema.SObjectField token = Schema.Probe__c."+field+";", "67.0")
				if wantError := tc.snapshot && field == "MissingFromPartial__c"; result.HasErrors() != wantError {
					t.Errorf("field %s, want error %t: %v", field, wantError, result.Diagnostics)
				}
			}
		})
	}
}

func TestAnalyzeAnonymousInlineSOQLWithMergedPartialSchema(t *testing.T) {
	partial := schema.Object{
		Name: "Probe__c", Partial: true,
		Fields: []schema.Field{{Name: "Extra__c", Type: "Text"}},
	}
	definition := schema.Object{
		Name: "Probe__c", Fields: []schema.Field{{Name: "Known__c", Type: "Text"}},
	}
	snapshot := definition
	snapshot.FieldsComplete = true
	snapshot.CompleteSnapshot = true

	for _, tc := range []struct {
		name           string
		objects        []schema.Object
		rejectUnlisted bool
	}{
		{name: "open-inventory", objects: []schema.Object{partial, definition}},
		{name: "definition-first", objects: []schema.Object{definition, partial}, rejectUnlisted: true},
		{name: "verified-snapshot", objects: []schema.Object{partial, snapshot}, rejectUnlisted: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := typesys.Index{Objects: tc.objects}
			const known = "List<Probe__c> rows = [SELECT Extra__c, Known__c FROM Probe__c];"
			if result := AnalyzeAnonymous(index, known, "67.0"); result.HasErrors() {
				t.Fatalf("query fields from both definitions: %v", result.Diagnostics)
			}
			const unlisted = "List<Probe__c> rows = [SELECT Unlisted__c FROM Probe__c];"
			result := AnalyzeAnonymous(index, unlisted, "67.0")
			if tc.rejectUnlisted {
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GLADESEMA_QUERY_FIELD" {
					t.Fatalf("expected unknown field diagnostic: %v", result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Fatalf("query an unlisted field in a partial inventory: %v", result.Diagnostics)
			}
		})
	}
}

func TestAnalyzeAnonymousKeepsMergedPlatformEventIdentity(t *testing.T) {
	index := typesys.Index{Objects: []schema.Object{
		{Name: "Notice__e", Partial: true, Fields: []schema.Field{{Name: "Payload__c", Type: "Text"}}},
		{Name: "Notice__e"},
	}}
	const declaration = "Notice__e ev = new Notice__e(); "
	for _, tc := range []struct {
		name string
		stmt string
		want string
	}{
		{name: "write payload", stmt: "ev.Payload__c = 'x';"},
		{name: "write EventUuid", stmt: "ev.EventUuid = 'x';", want: "Field is not writeable: Notice__e.EventUuid"},
		{name: "update event", stmt: "update ev;", want: "DML operation Update not allowed on Notice__e"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := AnalyzeAnonymous(index, declaration+tc.stmt, "67.0")
			if tc.want == "" {
				if result.HasErrors() {
					t.Fatalf("event payload rejected: %v", result.Diagnostics)
				}
				return
			}
			for _, d := range result.Diagnostics {
				if d.Message == tc.want || d.NativeMessage == tc.want {
					return
				}
			}
			t.Fatalf("expected %q, got %v", tc.want, result.Diagnostics)
		})
	}
}

// A partial schema leaves other fields open. Only the withheld field is absent.
// NATIVE parent_key_more/org.tsv:110-141,146-177 anonymous 50.0, 62.0, 67.0, 68.0
func TestAnonymousWithheldTextOnStandardObject(t *testing.T) {
	index := typesys.Index{Objects: []schema.Object{
		{Name: "Lead", Partial: true, Fields: []schema.Field{{Name: "Hidden__c", Type: "Text"}, {Name: "Visible__c", Type: "Text"}}},
		{Name: "Contact", Partial: true, Fields: []schema.Field{{Name: "Hidden__c", Type: "Text"}}},
	}}
	masked := WithoutAnonymousHiddenFields(index, map[string][]string{"Lead": {"Hidden__c"}})
	for _, source := range []string{
		"Lead row = new Lead(Hidden__c='x');",
		"Lead row = new Lead(); row.hidden__c='x';",
	} {
		if result := AnalyzeAnonymous(masked, source, "62.0"); !result.HasErrors() {
			t.Errorf("accepted hidden field in %s", source)
		}
		if result := AnalyzeAnonymous(index, source, "62.0"); result.HasErrors() {
			t.Errorf("original index changed: %v", result.Diagnostics)
		}
	}
	for _, source := range []string{
		"Lead row = new Lead(Visible__c='x'); row.Visible__c='y';",
		"Lead row = new Lead(); row.Other__c='x';",
		"Contact row = new Contact(Hidden__c='x');",
	} {
		if result := AnalyzeAnonymous(masked, source, "62.0"); result.HasErrors() {
			t.Errorf("%s: %v", source, result.Diagnostics)
		}
	}
}
