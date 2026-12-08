package sema

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestChangeEventNativeProjectSemanticAPIRoutes(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/change_event_objects"
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				root := t.TempDir()
				source := filepath.Join(fixture, "project")
				if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					body, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					rel, err := filepath.Rel(source, path)
					if err != nil {
						return err
					}
					if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0700); err != nil {
						return err
					}
					writeSemaFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(body), "62.0", api))
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				s, err := schema.LoadProject(p)
				if err != nil {
					t.Fatal(err)
				}
				index := typesys.Build(p, s)
				result := Analyze(index)
				if index.HasErrors() || result.HasErrors() {
					t.Fatalf("native-deployed standard/custom triggers rejected: %v %v", index.Diagnostics, result.Diagnostics)
				}
				if route == "anonymous" {
					for _, method := range []string{"accountFields", "customFields"} {
						body, err := os.ReadFile(filepath.Join(fixture, "anonymous", method+".apex"))
						if err != nil {
							t.Fatal(err)
						}
						if result := AnalyzeAnonymous(index, string(body), api); result.HasErrors() {
							t.Fatalf("native anonymous %s rejected: %v", method, result.Diagnostics)
						}
					}
				}
			})
		}
	}
}

func TestAnalyzeAnonymousChangeEventFromCaseEquivalentDefinitions(t *testing.T) {
	index := typesys.Index{Objects: []schema.Object{{Name: "Probe__C"}, {Name: "Probe__c"}}}
	result := AnalyzeAnonymous(index, "Probe__ChangeEvent event = new Probe__ChangeEvent();", "67.0")
	if result.HasErrors() {
		t.Fatalf("change event constructor: %v", result.Diagnostics)
	}
}

func TestAnalyzeAnonymousChangeEventKeepsFieldsFromEveryCaseEquivalentDefinition(t *testing.T) {
	bare := schema.Object{Name: "Probe__C"}
	fielded := schema.Object{Name: "Probe__c", Fields: []schema.Field{{Name: "Marker__c", Type: "Text"}}}
	const body = "Probe__ChangeEvent event = new Probe__ChangeEvent(); String marker = event.Marker__c;"
	for _, tc := range []struct {
		name    string
		objects []schema.Object
	}{
		{"fieldless-first", []schema.Object{bare, fielded}},
		{"fielded-first", []schema.Object{fielded, bare}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := typesys.Index{Objects: tc.objects}
			if result := AnalyzeAnonymous(index, body, "67.0"); result.HasErrors() {
				t.Fatalf("change event payload field: %v", result.Diagnostics)
			}
			events := 0
			for _, object := range prepareAnalysisIndex(index).Objects {
				if strings.EqualFold(object.Name, "Probe__ChangeEvent") {
					events++
				}
			}
			if events != 1 {
				t.Fatalf("generated %d Probe__ChangeEvent objects, want 1", events)
			}
		})
	}
}

func TestAnalyzeAnonymousChangeEventKeepsCompleteInventoryClosedUnderPartialOverlay(t *testing.T) {
	complete := schema.Object{Name: "Probe__c", Fields: []schema.Field{{Name: "Marker__c", Type: "Text"}}}
	for _, overlayName := range []string{"Probe__C", "probe__c", "Probe__c"} {
		t.Run(overlayName, func(t *testing.T) {
			index := typesys.Index{Objects: []schema.Object{complete, {Name: overlayName, Partial: true}}}
			result := AnalyzeAnonymous(index, "Probe__ChangeEvent event = new Probe__ChangeEvent(Unknown__c='x');", "67.0")
			if !result.HasErrors() {
				t.Fatal("unknown change event field compiled against a complete parent inventory")
			}
			if result := AnalyzeAnonymous(index, "Probe__ChangeEvent event = new Probe__ChangeEvent(Marker__c='x');", "67.0"); result.HasErrors() {
				t.Fatalf("declared change event field: %v", result.Diagnostics)
			}
		})
	}
}

func TestAnalyzeAnonymousChangeEventUsesLatestCaseEquivalentFieldType(t *testing.T) {
	text := []schema.Field{{Name: "Amount__c", Type: "Text"}}
	number := []schema.Field{{Name: "Amount__c", Type: "Number"}}
	for _, tc := range []struct {
		name    string
		objects []schema.Object
		body    string
	}{
		{"number-last", []schema.Object{{Name: "Probe__C", Fields: text}, {Name: "Probe__c", Fields: number}}, "new Probe__ChangeEvent(Amount__c=1.5)"},
		{"text-last", []schema.Object{{Name: "Probe__C", Fields: number}, {Name: "Probe__c", Fields: text}}, "new Probe__ChangeEvent(Amount__c='x')"},
		{"same-spelling-number-last", []schema.Object{{Name: "Probe__c", Fields: text}, {Name: "Probe__c", Fields: number}}, "new Probe__ChangeEvent(Amount__c=1.5)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := typesys.Index{Objects: tc.objects}
			if result := AnalyzeAnonymous(index, "Probe__ChangeEvent event = "+tc.body+";", "67.0"); result.HasErrors() {
				t.Fatalf("change event field type: %v", result.Diagnostics)
			}
		})
	}
}

func TestChangeEventFieldTypeWithSavedApex(t *testing.T) {
	const body = "Probe__ChangeEvent event = new Probe__ChangeEvent(Amount__c=1.5);"
	for _, tc := range []struct {
		name, first, last string
		wantError         bool
	}{
		{"number-last", "Text", "Number", false},
		{"text-last", "Number", "Text", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "EventProbe.cls")
			writeSemaFile(t, path, "public class EventProbe { public static void run() { "+body+" } }")
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}, schema.Schema{Objects: []schema.Object{
				{Name: "PROBE__c", Fields: []schema.Field{{Name: "Amount__c", Type: tc.first}}},
				{Name: "Probe__c", Fields: []schema.Field{{Name: "Amount__c", Type: tc.last}}},
			}})
			if index.HasErrors() || len(index.Types) != 1 {
				t.Fatalf("expected a class in the index: %v", index.Diagnostics)
			}
			for route, result := range map[string]Result{
				"saved":     Analyze(index),
				"anonymous": AnalyzeAnonymous(index, body, "67.0"),
			} {
				if result.HasErrors() != tc.wantError {
					t.Errorf("%s: want assignment error %t, got %v", route, tc.wantError, result.Diagnostics)
				} else if tc.wantError && (len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != "Illegal assignment from Decimal to String") {
					t.Errorf("%s: unexpected diagnostics: %v", route, result.Diagnostics)
				}
			}
		})
	}
}

func TestChangeEventAnalysisPreservesSharingReasons(t *testing.T) {
	backing := []string{"First__c", "Original"}
	index := typesys.Index{Objects: []schema.Object{
		{Name: "Probe__c", SharingReasons: backing[:1]},
		{Name: "Probe__C", SharingReasons: []string{"Second__c"}},
	}}
	Analyze(index)
	if backing[1] != "Original" {
		t.Fatalf("Analyze overwrote caller's sharing reasons: %q", backing)
	}
}

func TestAnalyzePreservesSharingReasonBackingArray(t *testing.T) {
	reasons := []string{"First__c", "Original"}
	index := typesys.Index{Objects: []schema.Object{
		{Name: "Probe__c", SharingReasons: reasons[:1]},
		{Name: "Probe__C", SharingReasons: []string{"Second__c"}},
	}}
	Analyze(index)
	if reasons[1] != "Original" {
		t.Fatalf("analysis overwrote spare capacity with %q", reasons[1])
	}
}
