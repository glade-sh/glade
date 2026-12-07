package sema

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// The 57.0 and 58.0 saved-class rows in soql-diagnostic-column/org.tsv
// report the relationship-depth error at the opening bracket.
func TestVersionEvidenceQueryFallback(t *testing.T) {
	const source = `@IsTest private class Probe {
    @IsTest static void run() {
        List<Account> rows = [SELECT Id, (SELECT Id, (SELECT Id FROM Assets) FROM Contacts) FROM Account];
    }
}`
	const message = "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object."
	for _, api := range []string{"57.0", "58.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one depth diagnostic, got %v", result.Diagnostics)
			}
			assertDiagnosticAt(t, result, "GLADESEMA_QUERY_CONTRACT", message, 3, 30)
		})
	}
}

func TestVersionEvidencePrivateSuperclassFallback(t *testing.T) {
	const source = `@IsTest private class Probe {
        public virtual class Parent { private String tag() { return 'base'; } }
        public class Child extends Parent { public String tag() { return 'leaf'; } }
    }`
	for _, api := range []string{"60.0", "61.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA016") {
				t.Fatalf("review base rejects this declaration: %#v", result.Diagnostics)
			}
		})
	}
}

// scheduled_job_pause_resume/org.tsv records all four saved-class calls at 50.0.
func TestVersionEvidenceScheduledMethodsAtFloor(t *testing.T) {
	for _, name := range []string{"pauseJobById", "pauseJobByName", "resumeJobById", "resumeJobByName"} {
		for _, api := range []string{"50.0", "61.0", "62.0"} {
			t.Run(name+"@"+api, func(t *testing.T) {
				const want = false
				if got := semaPlatformMemberUnavailable(api, "System.System", name); got != want {
					t.Errorf("member unavailable = %v, want %v", got, want)
				}
				id := fmt.Sprintf("apex:system.system.%s(string)", strings.ToLower(name))
				if got := semaPlatformExactUnavailable(api, id); got != want {
					t.Errorf("exact unavailable = %v, want %v", got, want)
				}
			})
		}
	}
}

func TestVersionEvidenceDeleteFilterDeclarationFallback(t *testing.T) {
	for _, api := range []string{"62.0", "63.0", "64.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": `public class Probe { Database.DeleteFilter value; public void run() { Database.DeleteFilter other = value; Database.DeleteFilter selected = Database.DeleteFilter.valueOf('NO_FILTER'); List<Database.DeleteFilter> choices = Database.DeleteFilter.values(); } }`}, api)
			if result.HasErrors() {
				t.Fatalf("origin/main accepts declaration and use: %#v", result.Diagnostics)
			}
		})
	}
}

func TestVersionEvidenceFieldsSavedClassRoutes(t *testing.T) {
	for _, tc := range []struct {
		name, api, declaration string
		want                   bool
	}{
		{"captured_test", "50.0", "@IsTest private class Probe", true},
		{"captured_boundary", "51.0", "@IsTest private class Probe", false},
		{"uncaptured_class", "50.0", "public class Probe", true},
		{"uncaptured_test_version", "49.0", "@IsTest private class Probe", true},
		{"uncaptured_minor_version", "50.1", "@IsTest private class Probe", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.declaration + ` { static void run() { List<Account> a = [SELECT FIELDS(STANDARD) FROM Account LIMIT 1]; } }`
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, tc.api)
			found := false
			for _, d := range result.Diagnostics {
				if strings.Contains(d.Message, "FIELDS function is not supported in this version") {
					found = true
				}
			}
			if found != tc.want {
				t.Fatalf("version diagnostic = %v, want %v; diagnostics: %#v", found, tc.want, result.Diagnostics)
			}
		})
	}
}

func TestDeepQueryPreservesOtherLiteralDiagnostics(t *testing.T) {
	const source = `public class Probe { public static void run() { List<Account> a = [SELECT Id,(SELECT Id,(SELECT Id FROM Contacts) FROM Contacts) FROM Account]; List<Account> b = [SELECT NoSuchField__c FROM Account]; } }`
	result := analyzeQueryProbeWithProject(t, source, typesys.ProjectInfo{SourceAPIVersion: "60.0"}, queryDiagnosticSchema())
	const wantDepth = "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object."
	depthOffset := strings.IndexByte(source, '[')
	fieldOffset := strings.Index(source, "NoSuchField__c")
	var foundDepth, foundField bool
	for _, d := range result.Diagnostics {
		switch d.Code {
		case "GLADESEMA_QUERY_CONTRACT":
			if d.NativeMessage != wantDepth || d.Range == nil ||
				d.Range.Start.Offset != depthOffset || d.Range.End.Offset != depthOffset+1 {
				t.Errorf("depth diagnostic = %+v, want native wording and opening bracket at offset %d", d, depthOffset)
			}
			foundDepth = true
		case "GLADESEMA_QUERY_FIELD":
			if !strings.Contains(d.Message, "NoSuchField__c") || d.Range == nil || d.Range.Start.Offset != fieldOffset {
				t.Errorf("field diagnostic = %+v, want missing field at offset %d", d, fieldOffset)
			}
			foundField = true
		}
	}
	if !foundDepth || !foundField {
		t.Fatalf("depth and field diagnostics must both survive: %#v", result.Diagnostics)
	}
}

func TestPre51FieldsDiagnosticUsesFunctionPosition(t *testing.T) {
	const source = `public class Probe {
    static void run() {
        List<Account> rows = [SELECT fields(all) FROM Account WHERE Name = 'FIELDS' LIMIT 200];
    }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "50.0")
	diagnostics := result.Diagnostics
	if len(diagnostics) != 1 {
		t.Fatalf("expected one FIELDS diagnostic, got %v", diagnostics)
	}
	diag := diagnostics[0]
	const want = "SELECT fields(all) FROM Account WHERE Name\n       ^\nERROR at Row:1:Column:8\nThe SOQL FIELDS function is not supported in this version of the API"
	if diag.Code != "GLADESEMA_QUERY_CONTRACT" || diag.Message != want {
		t.Errorf("FIELDS diagnostic = %q, want %q", diag.Message, want)
	}
	if diag.Range == nil || diag.Range.Start.Offset != strings.IndexByte(source, '[') {
		t.Errorf("FIELDS diagnostic range = %v, want opening bracket", diag.Range)
	}
}
