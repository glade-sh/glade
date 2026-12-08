package sema

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Owned source API 62 captures compile these signatures on both Apex routes.
// Scope/ownership behavior and the bound SYSTEM_MODE pagination form are replayed
// by the scope_mine_pagination conformance fixture.
const observedScopePaginationBody = `
Set<Id> ids=new Set<Id>();
Database.PaginationCursor page=Database.getPaginationCursorWithBinds('SELECT Id FROM Account USING SCOPE Mine WHERE Id IN :ids ORDER BY Name',new Map<String,Object>{'ids'=>ids},AccessLevel.SYSTEM_MODE);
Integer count=page.getNumRecords();
List<SObject> records=count==0 ? new List<SObject>() : page.fetchPage(0,count).getRecords();
`

func TestPaginationScopeObservedAPI62Signatures(t *testing.T) {
	for _, anonymous := range []bool{false, true} {
		t.Run(map[bool]string{false: "named", true: "anonymous"}[anonymous], func(t *testing.T) {
			var result Result
			if anonymous {
				result = AnalyzeAnonymous(typesys.Index{}, observedScopePaginationBody, "62.0")
			} else {
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"OwnedScopeReader.cls": "public class OwnedScopeReader { public static void read() { " + observedScopePaginationBody + " } }"}, "62.0")
			}
			if result.HasErrors() {
				t.Fatalf("native source API 62 accepted; local diagnostics=%v", result.Diagnostics)
			}
		})
	}
}

// Intermediate source profiles and other cursor surfaces have no new oracle.
func TestPaginationScopeAvailabilityPreservesOtherProfiles(t *testing.T) {
	for _, api := range []string{"63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"OwnedScopeReader.cls": "public class OwnedScopeReader { public static void read() { " + observedScopePaginationBody + " } }"}, api)
			wantBlocked := api == "63.0" || api == "64.0" || api == "65.0"
			if got := hasDiagnosticCode(result.Diagnostics, "GLADESEMA028"); got != wantBlocked {
				t.Fatalf("API %s unavailable=%v want %v: %v", api, got, wantBlocked, result.Diagnostics)
			}
			if !wantBlocked && result.HasErrors() {
				t.Fatal(result.Diagnostics)
			}
		})
	}
}

func TestPaginationScopeAvailabilityKeepsOtherShapes(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		// getPaginationCursor(String) is native at 62.0 since the
		// hierarchy_setting_runas_pagination capture (TestHierarchySettingRunAsPaginationProjectCompiles).
		{"unknown factory arity", `Database.PaginationCursor page=Database.getPaginationCursor('SELECT Id FROM Account USING SCOPE Mine', 5, 6);`},
		{"unknown factory mode type", `Database.PaginationCursor page=Database.getPaginationCursor('SELECT Id FROM Account USING SCOPE Mine', 5);`},
		{"unknown mode type", `Database.PaginationCursor page=Database.getPaginationCursorWithBinds('SELECT Id FROM Account USING SCOPE Mine',new Map<String,Object>(),(Object)null);`},
		{"unknown bind type", `Database.PaginationCursor page=Database.getPaginationCursorWithBinds('SELECT Id FROM Account USING SCOPE Mine',new Map<Id,Account>(),AccessLevel.SYSTEM_MODE);`},
		{"unknown arity", `Database.PaginationCursor page=Database.getPaginationCursorWithBinds('SELECT Id FROM Account USING SCOPE Mine',new Map<String,Object>());`},
		{"unknown reader arity", `Database.PaginationCursor page; Integer count=page.getNumRecords(1);`},
		{"unknown fetch types", `Database.PaginationCursor page; Object records=page.fetchPage(0,'unknown');`},
		{"uncaptured deleted fetch", `Database.PaginationCursor page; Object records=page.fetchDeleted(0,1);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"OwnedScopeReader.cls": "public class OwnedScopeReader { public static void read() { " + tc.body + " } }"}, "62.0")
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
				t.Fatalf("unobserved signature lost existing gate: %v", result.Diagnostics)
			}
		})
	}
}

func TestPaginationScopeAvailabilityPreservesProjectShadow(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Database.cls":         `public class Database { public static Integer getPaginationCursorWithBinds(String query, Map<String,Object> binds, AccessLevel mode) { return 7; } }`,
		"OwnedScopeReader.cls": `public class OwnedScopeReader { public static Integer read() { return Database.getPaginationCursorWithBinds('owned',new Map<String,Object>(),AccessLevel.SYSTEM_MODE); } }`,
	}, "62.0")
	if result.HasErrors() {
		t.Fatal(result.Diagnostics)
	}
}

// A project argument named like the platform enum is outside the observed typed
// signature. Preserve its pre-existing availability rejection.
func TestPaginationScopeAvailabilityKeepsArgumentTypeShadowBoundary(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"AccessLevel.cls":      `public class AccessLevel {}`,
		"OwnedScopeReader.cls": `public class OwnedScopeReader { public static void read() { Database.PaginationCursor page=Database.getPaginationCursorWithBinds('SELECT Id FROM Account USING SCOPE Mine',new Map<String,Object>(),new AccessLevel()); } }`,
	}, "62.0")
	if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
		t.Fatalf("project argument type acquired platform availability: %v", result.Diagnostics)
	}
}

// The capture consumes an inferred fetch result's records. Other result members
// and explicit references to that type retain their previous source gate.
func TestPaginationScopeAvailabilityKeepsOtherResultSurfaces(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"explicit result type", `Database.CursorFetchResult result;`},
		{"next index", observedScopePaginationBody + `Integer next=page.fetchPage(0,1).getNextIndex();`},
		{"deleted count", observedScopePaginationBody + `Integer deleted=page.fetchPage(0,1).getNumDeletedRecords();`},
		{"done flag", observedScopePaginationBody + `Boolean done=page.fetchPage(0,1).isDone();`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"OwnedScopeReader.cls": "public class OwnedScopeReader { public static void read() { " + tc.body + " } }"}, "62.0")
			if !result.HasErrors() {
				t.Fatalf("unobserved result surface acquired availability: %s", tc.name)
			}
		})
	}
}

// pagination_cursor_versions rows: each factory call compiles natively at class
// API 61.0 through 67.0 (result held as Object). The API 60.0 native
// success for the single String argument was in a saved test.
func TestPaginationCursorFactoryCapturedVersions(t *testing.T) {
	calls := []string{
		`Database.getPaginationCursor('SELECT Id FROM Account')`,
		`Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE)`,
		`Database.getPaginationCursorWithBinds('SELECT Id FROM Account WHERE Name = :n', new Map<String,Object>{'n'=>'x'}, AccessLevel.USER_MODE)`,
	}
	for _, api := range []string{"60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0"} {
		for i, call := range calls {
			t.Run(api+"/"+strconv.Itoa(i+1), func(t *testing.T) {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"OwnedCursorProbe.cls": "public class OwnedCursorProbe { public static Object read() { Object c = " + call + "; return c; } }"}, api)
				if api == "60.0" {
					if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
						t.Fatalf("ordinary class at API 60.0 lost its gate: %v", result.Diagnostics)
					}
					return
				}
				if result.HasErrors() {
					t.Fatalf("native compiles at %s; Glade: %v", api, result.Diagnostics)
				}
			})
		}
	}
}

// Ordinary classes outside the captured early saved-test route retain their gate.
func TestPaginationCursorFactoryPreservesBaseBelow61(t *testing.T) {
	for _, api := range []string{"50.0", "51.0", "59.0", "60.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls": `public class Probe { public static Object read() { return Database.getPaginationCursor('SELECT Id FROM Account'); } }`,
			}, api)
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
				t.Fatalf("base pagination gate lost at API %s: %v", api, result.Diagnostics)
			}
		})
	}
}

func TestPaginationCursorEarlySavedTestKeepsUncapturedOverloads(t *testing.T) {
	for _, api := range []string{"50.0", "60.0"} {
		for _, call := range []string{
			`Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE)`,
			`Database.getPaginationCursorWithBinds('SELECT Id FROM Account', new Map<Id,Account>(), AccessLevel.USER_MODE)`,
		} {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls": "@IsTest private class Probe { @IsTest static void run() { Object cursor = " + call + "; } }",
			}, api)
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
				t.Fatalf("API %s %s: %v", api, call, result.Diagnostics)
			}
		}
	}
}

// pagination-cursor-fetch-surface/org.tsv admits the typed bound factory
// inside a saved test class starting at the floor.
func TestPaginationCursorEarlySavedTestAcceptsBoundFactory(t *testing.T) {
	for _, api := range []string{"50.0", "60.0"} {
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
			"Probe.cls": `@IsTest private class Probe { @IsTest static void run() { Object cursor = Database.getPaginationCursorWithBinds('SELECT Id FROM Account', new Map<String,Object>(), AccessLevel.USER_MODE); } }`,
		}, api)
		if result.HasErrors() {
			t.Fatalf("API %s: %v", api, result.Diagnostics)
		}
	}
}

func TestPaginationAvailabilityKeepsUncapturedAnonymousProfiles(t *testing.T) {
	for _, tc := range []struct {
		name, api, body string
		wantError       bool
	}{
		{"one-argument factory", "50.0", `Object cursor = Database.getPaginationCursor('SELECT Id FROM Account');`, false},
		{"bind factory", "50.0", `Object cursor = Database.getPaginationCursorWithBinds('SELECT Id FROM Account', new Map<String,Object>(), AccessLevel.SYSTEM_MODE);`, false},
		{"pagination cursor", "50.0", `Database.PaginationCursor cursor;`, true},
		{"fetch result", "62.0", `Database.CursorFetchResult result;`, true},
		{"chained fetch", "63.0", observedScopePaginationBody, false},
		{"pagination counter", "50.0", `Integer count = Limits.getApexPaginationCursors();`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := AnalyzeAnonymous(typesys.Index{}, tc.body, tc.api)
			if result.HasErrors() != tc.wantError {
				t.Fatalf("anonymous API %s errors = %t, want %t: %v", tc.api, result.HasErrors(), tc.wantError, result.Diagnostics)
			}
		})
	}
}

func TestPaginationAvailabilityKeepsTransientDeclarationGates(t *testing.T) {
	for _, tc := range []struct{ name, members, diagnostic string }{
		{"type reference", `Database.CursorFetchResult result;`, "Invalid type: Database.CursorFetchResult"},
		{"factory", `void read() { Object cursor = Database.getPaginationCursor('SELECT Id FROM Account'); }`, "Database.getPaginationCursor"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "TransientCursor.cls")
			writeSemaFile(t, path, "class TransientCursor { "+tc.members+" }")
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "50.0", ApexFiles: []string{path}}, schema.Schema{})
			result := AnalyzeAnonymousDeclarations(WithAnonymousDeclarationContext(index))
			for _, item := range result.Diagnostics {
				if item.NativeMessage == tc.diagnostic || item.Code == "GLADESEMA028" && resultDiagnosticsContain(result, tc.diagnostic) {
					return
				}
			}
			t.Fatalf("transient API 50.0 diagnostic %q missing: %v", tc.diagnostic, result.Diagnostics)
		})
	}
}

func TestSavedPaginationCursorFactoryCallsBeforeAPI61(t *testing.T) {
	for _, api := range []string{"48.0", "50.0", "60.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{
				"CursorTest.cls": `@IsTest private class CursorTest {
					@IsTest static void run() {
						Object cursor = Database.getPaginationCursor('SELECT Id FROM Account', AccessLevel.USER_MODE);
						new CursorHelper.Reader().count();
						CursorHelper.bound('SELECT Id FROM Account', new Map<String,Object>());
					}
				}`,
				"CursorHelper.cls": `public class CursorHelper {
					public class Reader {
						public Integer count() {
							String q = 'SELECT Id FROM Account';
							return Database.getPaginationCursor(q, AccessLevel.SYSTEM_MODE).getNumRecords()
								+ Database.getPaginationCursor(q).getNumRecords();
						}
					}
					public static Object bound(String q, Map<String,Object> binds) {
						return Database.getPaginationCursorWithBinds(q, binds, AccessLevel.USER_MODE);
					}
				}`,
			}
			var paths []string
			for name, source := range files {
				path := filepath.Join(root, name)
				writeSemaFile(t, path, source)
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				paths = append(paths, path)
			}
			index := typesys.Build(project.Project{Root: root, ApexFiles: paths, SourceAPIVersion: api}, schema.Schema{})
			if result := Analyze(index); result.HasErrors() {
				t.Fatalf("saved cursor calls at API %s: %v", api, result.Diagnostics)
			}
		})
	}
}

func TestProjectPaginationCursorCountOverload(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Database.cls": `public class Database {
			public class PaginationCursor { public Integer getNumRecords(Integer n) { return n; } }
		}`,
		"Reader.cls": `public class Reader {
			public static Integer read(Database.PaginationCursor cursor) { return cursor.getNumRecords(1); }
		}`,
	}, "67.0")
	if result.HasErrors() {
		t.Fatal(result.Diagnostics)
	}
}

// The floor fallback preserves earlier saved-method behavior, while the native
// G3-39 extension starts at the measured requested API 49.
func TestSavedPaginationCursorFloorBoundary(t *testing.T) {
	const query = "'SELECT Id FROM Account'"
	const factory = "public static Object probe() { return Database.getPaginationCursor(" + query + "); }"
	for _, tc := range []struct{ name, api, members, wantDiagnostic string }{
		{"factory", "48.0", factory, ""},
		{"system-mode factory", "48.0", "public static Object probe() { return Database.getPaginationCursor(" + query + ", AccessLevel.SYSTEM_MODE); }", ""},
		{"cursor counter", "48.0", "public static Integer probe() { return Limits.getApexPaginationCursors(); }", ""},
		{"row counter", "48.0", "public static Integer probe() { return Limits.getApexPaginationCursorRows(); }", ""},
		{"fetch page", "48.0", "public static Object probe() { return System.Database.getPaginationCursor(" + query + ").fetchPage(0, 1); }", ""},
		{"user-mode factory", "48.0", "public static Object probe() { return Database.getPaginationCursor(" + query + ", AccessLevel.USER_MODE); }", "GLADESEMA028"},
		{"type reference below boundary", "48.0", "public static Database.CursorFetchResult value;", "GLADESEMA002"},
		{"factory", "49.0", factory, ""},
		{"type reference at boundary", "49.0", "public static Database.CursorFetchResult value;", ""},
	} {
		t.Run(tc.api+"/"+tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "SavedCursor.cls")
			writeSemaFile(t, path, "public class SavedCursor { "+tc.members+" }")
			writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+tc.api+"</apiVersion></ApexClass>")
			index := typesys.Build(project.Project{Root: root, ApexFiles: []string{path}, SourceAPIVersion: "68.0"}, schema.Schema{})
			result := Analyze(index)
			if tc.wantDiagnostic == "" {
				if result.HasErrors() {
					t.Fatalf("saved method or declaration rejected: %v", result.Diagnostics)
				}
			} else if !hasDiagnosticCode(result.Diagnostics, tc.wantDiagnostic) {
				t.Fatalf("missing %s: %v", tc.wantDiagnostic, result.Diagnostics)
			}
		})
	}
}

func TestSavedPaginationFieldInitializers(t *testing.T) {
	files := map[string]string{"CursorTest": `@IsTest private class CursorTest {
		static Database.PaginationCursor cursor;
		static Object cursorAlias = cursor;
		static Database.CursorFetchResult result;
		static Object resultAlias = result;
	}`}
	for _, api := range []string{"48.0", "49.0", "50.0", "61.0", "62.0", "65.0", "66.0"} {
		t.Run(api, func(t *testing.T) {
			if result := analyzeClassAPIVersions(t, api, files, nil); result.HasErrors() {
				t.Fatal(result.Diagnostics)
			}
		})
	}
}

func TestSavedPaginationTypeReferencesUseSourceOccurrence(t *testing.T) {
	for _, order := range []string{"saved-first", "saved-second"} {
		t.Run(order, func(t *testing.T) {
			root := t.TempDir()
			saved := filepath.Join(root, "saved", "CursorOwner.cls")
			loose := filepath.Join(root, "loose", "CursorOwner.cls")
			trigger := filepath.Join(root, "CursorOwner.trigger")
			for _, dir := range []string{filepath.Dir(saved), filepath.Dir(loose)} {
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			const class = `public class CursorOwner {
				Database.CursorFetchResult field;
				Database.PaginationCursor read(Database.CursorFetchResult arg) { return null; }
			}`
			writeSemaFile(t, saved, class)
			writeSemaFile(t, loose, class)
			writeSemaFile(t, saved+"-meta.xml", "<ApexClass><apiVersion>60.0</apiVersion></ApexClass>")
			writeSemaFile(t, trigger, `trigger CursorOwner on Account (before insert) {
				Database.CursorFetchResult page;
			}`)
			writeSemaFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>60.0</apiVersion></ApexTrigger>")

			paths := []string{saved, loose, trigger}
			if order == "saved-second" {
				paths[0], paths[1] = paths[1], paths[0]
			}
			index := typesys.Build(project.Project{Root: root, ApexFiles: paths, SourceAPIVersion: "60.0"}, schema.Schema{})
			result := Analyze(index)
			want := map[string]map[string]int{
				saved:   {},
				loose:   {"GLADESEMA002": 2, "GLADESEMA004": 1},
				trigger: {"GLADESEMA006": 1},
			}
			for _, d := range result.Diagnostics {
				switch d.Code {
				case "GLADESEMA002", "GLADESEMA004", "GLADESEMA006":
					if want[d.File][d.Code] == 0 {
						t.Errorf("unexpected cursor type diagnostic: %+v", d)
					} else {
						want[d.File][d.Code]--
					}
				}
			}
			for file, codes := range want {
				for code, count := range codes {
					if count != 0 {
						t.Errorf("%s lacks %d %s cursor type diagnostics: %v", file, count, code, result.Diagnostics)
					}
				}
			}
		})
	}
}
