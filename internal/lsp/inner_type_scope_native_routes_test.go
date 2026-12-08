package lsp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

// Replay the owned named declarations from the native inner-type case matrix
// through editor diagnostics. Anonymous declarations use the request route in
// apextest; this route covers both normal and @IsTest source files.
func TestInnerTypeScopeNativeLSPRoutes(t *testing.T) {
	for _, family := range []string{"inner_type_scope", "inner_type_shapes"} {
		fixture := filepath.Join("..", "sema", "testdata", family)
		if family == "inner_type_shapes" {
			fixture = filepath.Join("..", "apextest", "testdata", "conformance", family)
		}
		data, err := os.ReadFile(filepath.Join(fixture, "cases.json"))
		if err != nil {
			t.Fatal(err)
		}
		type captureRow struct {
			API, Route, Outcome string
			Compiled            bool
		}
		var cases []struct {
			ID          string            `json:"id"`
			Classes     map[string]string `json:"classes"`
			TestClasses map[string]string `json:"testClasses"`
			Objects     map[string]string `json:"objects"`
			Triggers    map[string]string `json:"triggers"`
			Captures    []captureRow      `json:"-"`
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		rows := testutil.ReadCaptureTSV(t, filepath.Join(fixture, "org.tsv"))
		if strings.Join(rows[0], ",") != "id,api,route,compiled,success,outcome" {
			t.Fatal("invalid native table header")
		}
		indices := map[string]int{}
		for i, tc := range cases {
			indices[tc.ID] = i
		}
		for _, row := range rows[1:] {
			i, found := indices[row[0]]
			if !found || (row[3] != "true" && row[3] != "false") {
				t.Fatalf("invalid native cell %v", row)
			}
			cases[i].Captures = append(cases[i].Captures, captureRow{
				API: row[1], Route: row[2], Compiled: row[3] == "true", Outcome: row[5],
			})
		}
		for _, tc := range cases {
			for _, capture := range tc.Captures {
				// Anonymous-only rejections describe declaration preparation,
				// not named class diagnostics.
				if capture.Route == "anonymous" {
					continue
				}
				t.Run(family+"/"+tc.ID+"/"+capture.API+"/"+capture.Route, func(t *testing.T) {
					classes := tc.Classes
					if capture.Route == "isTest" && len(tc.TestClasses) > 0 {
						classes = tc.TestClasses
					}
					// The captures deployed the fixture's object and trigger
					// metadata beside its classes.
					root := t.TempDir()
					write := func(path, source string) {
						t.Helper()
						path = filepath.Join(root, path)
						if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path, []byte(source), 0600); err != nil {
							t.Fatal(err)
						}
					}
					write("sfdx-project.json", fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, capture.API))
					classPath := func(name string) string {
						return filepath.Join(root, "force-app/main/default/classes", name+".cls")
					}
					for name, source := range classes {
						target := filepath.Join("force-app/main/default/classes", name+".cls")
						write(target, source)
						write(target+"-meta.xml", "<ApexClass><apiVersion>"+capture.API+"</apiVersion></ApexClass>")
					}
					for name, source := range tc.Objects {
						write(filepath.Join("force-app/main/default/objects", name, name+".object-meta.xml"), source)
					}
					for name, source := range tc.Triggers {
						target := filepath.Join("force-app/main/default/triggers", name+".trigger")
						write(target, source)
						write(target+"-meta.xml", "<ApexTrigger><apiVersion>"+capture.API+"</apiVersion><status>Active</status></ApexTrigger>")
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
					if index.HasErrors() {
						t.Fatal(index.Diagnostics)
					}
					handler := NewHandler(index)
					defer handler.parser.Close()
					rejected := false
					matchedNative := false
					var nativeErrors []string
					for name, source := range classes {
						notes := handler.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uriFromPath(classPath(name)), Version: 1, Text: source}})
						for _, note := range notes {
							if payload, ok := note.Params.(PublishDiagnosticsParams); ok {
								for _, d := range payload.Diagnostics {
									if d.Severity == diagnosticSeverityError {
										rejected = true
									}
								}
							}
						}
					}
					for name := range classes {
						for _, d := range handler.diagnosticsForDocument(uriFromPath(classPath(name))) {
							if d.Severity != diagnostic.Error {
								continue
							}
							message := d.NativeMessage
							if message == "" {
								message = d.Message
							}
							nativeErrors = append(nativeErrors, message)
							if strings.Contains(capture.Outcome, message) && d.Range != nil && d.File == classPath(name) {
								matchedNative = true
							}
						}
					}
					if !capture.Compiled && !matchedNative {
						t.Fatalf("native rejection %q; LSP native diagnostics=%q", capture.Outcome, nativeErrors)
					}
					if rejected == capture.Compiled {
						t.Fatalf("native compiled=%v; LSP rejected=%v", capture.Compiled, rejected)
					}
				})
			}
		}
	}
}

// Native permission-set Id compilation: dispatch_followups/org.tsv:12-13.
// Platform type-token receivers: corpus_shape/native/org.tsv:6,11.
func TestPlatformConstantReceiverLSPRoutes(t *testing.T) {
	const body = `Id permissionSetId = null;
        AccessLevel bare = AccessLevel.USER_MODE.withPermissionSetId(permissionSetId);
        System.AccessLevel qualified = System.AccessLevel.USER_MODE.withPermissionSetId(permissionSetId);
        Account.SObjectType.getDescribe(); Account.Name.getDescribe();`
	for _, api := range []string{"62.0", "67.0"} {
		for _, route := range []string{"named", "isTest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "ConstantRoutes.cls")
				source := "public class ConstantRoutes { public static void observe() {" + body + "} }"
				if route == "isTest" {
					source = "@IsTest private class ConstantRoutes { @IsTest static void observe() {" + body + "} }"
				}
				if err := os.WriteFile(path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				handler := NewHandler(index)
				defer handler.parser.Close()
				notes := handler.DidOpen(DidOpenTextDocumentParams{TextDocument: TextDocumentItem{URI: uriFromPath(path), Version: 1, Text: source}})
				for _, note := range notes {
					if payload, ok := note.Params.(PublishDiagnosticsParams); ok {
						for _, d := range payload.Diagnostics {
							if d.Severity == diagnosticSeverityError {
								t.Fatalf("constant receiver rejected: %+v", d)
							}
						}
					}
				}
			})
		}
	}
}
