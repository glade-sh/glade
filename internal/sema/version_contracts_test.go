package sema

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func analyzeDeclarationProjectWithAPIVersion(t *testing.T, files map[string]string, apiVersion string) Result {
	t.Helper()
	root := t.TempDir()
	paths := make([]string, 0, len(files))
	for name, contents := range files {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, contents)
		paths = append(paths, path)
	}
	return Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: apiVersion, ApexFiles: paths}, schema.Schema{}))
}

func TestAnalyzePreservesHistoricalPerFileSourceAPIVersions(t *testing.T) {
	root := t.TempDir()
	classPath := filepath.Join(root, "Legacy.cls")
	triggerPath := filepath.Join(root, "LegacyTrigger.trigger")
	writeSemaFile(t, classPath, "public class Legacy {}")
	writeSemaFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>43.0</apiVersion></ApexClass>")
	writeSemaFile(t, triggerPath, "trigger LegacyTrigger on Account (before insert) {}")
	writeSemaFile(t, triggerPath+"-meta.xml", "<ApexTrigger><apiVersion>61.0</apiVersion></ApexTrigger>")
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "65.0", ApexFiles: []string{classPath, triggerPath}}, schema.Schema{})
	if got := index.Types[0].EffectiveAPIVersion; got != "50.0" {
		t.Fatalf("class API version = %q, want 50.0", got)
	}
	if got := index.Triggers[0].EffectiveAPIVersion; got != "61.0" {
		t.Fatalf("trigger API version = %q, want 61.0", got)
	}
	if result := Analyze(index); hasDiagnosticCode(result.Diagnostics, "GLADESEMA_VERSION") {
		t.Fatalf("historical effective API versions were rejected: %#v", result.Diagnostics)
	}
}

func TestAnalyzeInheritsProjectVersionWithStatusOnlyCompanions(t *testing.T) {
	root := t.TempDir()
	classPath := filepath.Join(root, "Legacy.cls")
	triggerPath := filepath.Join(root, "LegacyTrigger.trigger")
	writeSemaFile(t, classPath, "public class Legacy {}")
	writeSemaFile(t, classPath+"-meta.xml", "<ApexClass><status>Active</status></ApexClass>")
	writeSemaFile(t, triggerPath, "trigger LegacyTrigger on Account (before insert) {}")
	writeSemaFile(t, triggerPath+"-meta.xml", "<ApexTrigger><status>Active</status></ApexTrigger>")
	result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "8.0", ApexFiles: []string{classPath, triggerPath}}, schema.Schema{}))
	if result.HasErrors() {
		t.Fatalf("project API 8.0 was rejected: %+v", result.Diagnostics)
	}
}

func TestPreviewAnnotationsRemainDisabledAtLatestAPIVersion(t *testing.T) {
	for name, source := range map[string]string{
		"IntegrationTest": `@IntegrationTest public class Probe {}`,
		"TearDown":        `@IsTest private class Probe { @TearDown static void clean() {} }`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "67.0")
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA031") {
				t.Fatalf("preview annotation was accepted at API 67: %#v", result.Diagnostics)
			}
		})
	}
}

// NATIVE site_url_historical/org.tsv:2-3: the saved public class compiles
// at API 29.0 and its Site URL call is rejected at API 30.0.
func TestLegacySiteURLHelpersUseEffectiveSourceAPIVersion(t *testing.T) {
	source := `public class Probe { public void run() { String value = Site.getCurrentSiteUrl(); } }`
	type siteURLCase struct {
		apiVersion string
		wantError  bool
	}
	cases := []siteURLCase{
		{apiVersion: "29.0", wantError: false},
		{apiVersion: "30.0", wantError: true},
	}
	rows := readQualifiedReceiverTSV(t, filepath.Join("testdata", "site_url_historical", "org.tsv"), 9)
	for _, row := range rows[1:] {
		if row[0] == "site" && row[1] != "29.0" && row[1] != "30.0" {
			cases = append(cases, siteURLCase{apiVersion: row[1], wantError: row[3] == "false"})
		}
	}
	for _, test := range cases {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			gotError := hasDiagnosticCode(result.Diagnostics, "GLADESEMA028")
			if gotError != test.wantError {
				t.Fatalf("API %s Site.getCurrentSiteUrl error = %v, want %v: %#v", test.apiVersion, gotError, test.wantError, result.Diagnostics)
			}
		})
	}
}

func TestHistoricalSiteURLAssignmentWithComments(t *testing.T) {
	for _, assignment := range []string{
		"String value = Site.getCurrentSiteUrl(); /* unchanged */",
		"String/* type */value = Site /* receiver */ . getCurrentSiteUrl();",
	} {
		source := "public class HistProbe { public void run() { " + assignment + " } }"
		result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"HistProbe.cls": source}, "29.0")
		if result.HasErrors() {
			t.Errorf("API 29 rejected %q: %v", assignment, result.Diagnostics)
		}
	}
}

func TestSObjectTypeFieldSetsGetFollowsSourceAPIVersion(t *testing.T) {
	source := `public class Probe { public void run() { Schema.DescribeSObjectResult accountDescribe = Account.SObjectType.getDescribe(); Schema.FieldSet value = accountDescribe.fieldSets.get('Summary'); } }`
	for _, test := range []struct {
		apiVersion string
		wantError  bool
	}{
		{apiVersion: "66.0", wantError: false},
		{apiVersion: "67.0", wantError: true},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			if test.wantError {
				if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
					t.Fatalf("API %s accepted SObjectTypeFieldSets.get: %#v", test.apiVersion, result.Diagnostics)
				}
			} else if result.HasErrors() {
				t.Fatalf("API %s rejected SObjectTypeFieldSets.get: %#v", test.apiVersion, result.Diagnostics)
			}
		})
	}
}

func TestSecurityEnforcedQueryIsRejectedAtAPIVersion67AndLater(t *testing.T) {
	source := `
public class Probe {
  public static void run() {
    List<Account> rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];
  }
}
`
	for _, test := range []struct {
		apiVersion string
		wantReject bool
	}{
		{apiVersion: "66.0", wantReject: false},
		{apiVersion: "67.0", wantReject: true},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeQueryProbeWithProject(t, source, typesys.ProjectInfo{SourceAPIVersion: test.apiVersion}, queryDiagnosticSchema())
			gotReject := hasDiagnosticCode(result.Diagnostics, "GLADESEMA_QUERY_CONTRACT")
			if gotReject != test.wantReject {
				t.Fatalf("API %s query rejection = %v diagnostics=%#v", test.apiVersion, gotReject, result.Diagnostics)
			}
		})
	}
}

func TestSecurityEnforcedQueryUsesEffectiveSourceAPIVersion(t *testing.T) {
	source := `
public class Probe {
  public static void run() {
    List<Account> rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];
  }
}
`
	for _, test := range []struct {
		projectVersion string
		sourceVersion  string
		wantReject     bool
	}{
		{projectVersion: "66.0", sourceVersion: "67.0", wantReject: true},
		{projectVersion: "67.0", sourceVersion: "66.0", wantReject: false},
	} {
		t.Run(test.projectVersion+"_source_"+test.sourceVersion, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, source)
			metadata := "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>" + test.sourceVersion + "</apiVersion></ApexClass>"
			if err := os.WriteFile(path+"-meta.xml", []byte(metadata), 0o600); err != nil {
				t.Fatalf("write metadata: %v", err)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: test.projectVersion, ApexFiles: []string{path}}, queryDiagnosticSchema())
			result := Analyze(index)
			gotReject := hasDiagnosticCode(result.Diagnostics, "GLADESEMA_QUERY_CONTRACT")
			if gotReject != test.wantReject {
				t.Fatalf("project API %s source API %s query rejection = %v diagnostics=%#v", test.projectVersion, test.sourceVersion, gotReject, result.Diagnostics)
			}
		})
	}
}

// NATIVE historical_semantic_gates/org.tsv:readonly: API 48 rejects this
// REST method; API 49 compiles it.
func TestReadOnlyRESTMethodRemoteActionVersionGate(t *testing.T) {
	source := `@RestResource(urlMapping='/probe') global class Probe { @ReadOnly @HttpGet global static void run() {} }`
	for _, test := range []struct {
		apiVersion string
		wantReject bool
	}{
		{apiVersion: "48.0", wantReject: true},
		{apiVersion: "49.0", wantReject: false},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			gotReject := hasDiagnosticCode(result.Diagnostics, "GLADESEMA032")
			if gotReject != test.wantReject {
				t.Fatalf("API %s ReadOnly REST rejection = %v diagnostics=%#v", test.apiVersion, gotReject, result.Diagnostics)
			}
		})
	}
}

func TestAuraEnabledGlobalScopeVersionGate(t *testing.T) {
	source := `public class Probe { @AuraEnabled(cacheable=true scope='global') public static String run() { return 'ok'; } }`
	for _, test := range []struct {
		apiVersion string
		wantReject bool
	}{
		{apiVersion: "54.0", wantReject: true},
		{apiVersion: "55.0", wantReject: false},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			gotReject := hasDiagnosticCode(result.Diagnostics, "GLADESEMA032")
			if gotReject != test.wantReject {
				t.Fatalf("API %s AuraEnabled scope rejection = %v diagnostics=%#v", test.apiVersion, gotReject, result.Diagnostics)
			}
		})
	}
}

func TestAuraEnabledScopeOnlyFieldAndPropertyVersionGate(t *testing.T) {
	const message = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"
	for _, member := range []struct {
		name, declaration string
	}{
		{"field", "public String value;"},
		{"property", "public String value { get; set; }"},
	} {
		t.Run(member.name, func(t *testing.T) {
			source := "public class Probe {\n  @AuraEnabled(scope='global') " + member.declaration + "\n}"
			files := map[string]string{"Probe.cls": source}
			old := analyzeDeclarationProjectWithAPIVersion(t, files, "54.0")
			got := assertDiagnosticAt(t, old, "GLADESEMA032", message, 2, 3)
			if got.Message != message {
				t.Fatalf("API 54 diagnostic = %q, want %q", got.Message, message)
			}
			current := analyzeDeclarationProjectWithAPIVersion(t, files, "55.0")
			if hasDiagnosticCode(current.Diagnostics, "GLADESEMA032") {
				t.Fatalf("API 55 AuraEnabled scope rejected: %#v", current.Diagnostics)
			}
		})
	}
}

func TestPropertyGetterMutationRemainsAcceptedAtTestedAPIVersions(t *testing.T) {
	source := `public class Probe { public Integer Value { get { Value = 1; return Value; } set; } }`
	for _, apiVersion := range []string{"41.0", "42.0"} {
		t.Run(apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, apiVersion)
			if hasErrorOtherThan(result.Diagnostics, "GLADESEMA_VERSION") {
				t.Fatalf("API %s getter mutation control was rejected: %#v", apiVersion, result.Diagnostics)
			}
		})
	}
}

func TestAbstractMethodRequiresExplicitAccessAtAPIVersion65(t *testing.T) {
	source := `public abstract class Probe { abstract String value(); }`
	for _, test := range []struct {
		apiVersion string
		wantReject bool
	}{
		{apiVersion: "64.0", wantReject: false},
		{apiVersion: "65.0", wantReject: true},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			gotReject := hasDiagnosticCode(result.Diagnostics, "GLADESEMA032")
			if gotReject != test.wantReject {
				t.Fatalf("API %s diagnostics = %#v, want reject=%v", test.apiVersion, result.Diagnostics, test.wantReject)
			}
		})
	}
}

func TestAbstractMethodVersionGateUsesEffectiveSourceAPIVersion(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Probe.cls")
	writeSemaFile(t, path, `public abstract class Probe { abstract String value(); }`)
	if err := os.WriteFile(filepath.Join(root, "Probe.cls-meta.xml"), []byte("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>65.0</apiVersion></ApexClass>"), 0o600); err != nil {
		t.Fatalf("write metadata: %v", err)
	}
	result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "64.0", ApexFiles: []string{path}}, schema.Schema{}))
	if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("effective API 65 source was accepted: %#v", result.Diagnostics)
	}
}

func TestInvocableParameterConstructorVisibilityFollowsAPIVersion(t *testing.T) {
	sources := map[string]string{
		"Payload.cls": `public class Payload { private Payload() {} }`,
		"Action.cls": `public class Action {
  @InvocableMethod public static List<Payload> run(List<Payload> values) { return values; }
}`,
	}
	if result := analyzeDeclarationProjectWithAPIVersion(t, sources, "65.0"); result.HasErrors() {
		t.Fatalf("API 65 diagnostics = %#v", result.Diagnostics)
	}
	result := analyzeDeclarationProjectWithAPIVersion(t, sources, "66.0")
	if !result.HasErrors() || !resultDiagnosticsContain(result, "visible no-argument constructor") {
		t.Fatalf("API 66 diagnostics = %#v", result.Diagnostics)
	}
	sources["Payload.cls"] = `public class Payload { public Payload() {} }`
	if result := analyzeDeclarationProjectWithAPIVersion(t, sources, "66.0"); result.HasErrors() {
		t.Fatalf("API 66 visible-constructor diagnostics = %#v", result.Diagnostics)
	}
}

func TestAPI67UninstallContextOrganizationIdPropertyIsRejected(t *testing.T) {
	source := `global class Probe implements UninstallHandler {
  global void onUninstall(UninstallContext context) {
    Id organizationId = context.OrganizationId;
  }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "67.0")
	if !result.HasErrors() || !resultDiagnosticsContain(result, "OrganizationId") {
		t.Fatalf("API 67 accepted Salesforce-rejected UninstallContext.OrganizationId property: %#v", result.Diagnostics)
	}
}

func TestAPI67ProjectUninstallContextOrganizationIdPropertyIsAccepted(t *testing.T) {
	sources := map[string]string{
		"UninstallContext.cls": `public class UninstallContext { public Id OrganizationId; }`,
		"Probe.cls":            `public class Probe { public Id run(UninstallContext context) { return context.OrganizationId; } }`,
	}
	result := analyzeDeclarationProjectWithAPIVersion(t, sources, "67.0")
	if result.HasErrors() {
		t.Fatalf("API 67 rejected project-defined UninstallContext.OrganizationId property: %#v", result.Diagnostics)
	}
}

func TestAPI67UninstallContextOrganizationIdMethodsAreAccepted(t *testing.T) {
	source := `global class Probe implements UninstallHandler {
  global void onUninstall(UninstallContext context) {
    Id lower = context.organizationId();
    Id upper = context.OrganizationId();
  }
}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "67.0")
	if result.HasErrors() {
		t.Fatalf("API 67 rejected UninstallContext organization-ID methods: %#v", result.Diagnostics)
	}
}

// These shapes and versions have no native Site URL row and retain the base rejection.
func TestHistoricalSiteURLUncapturedNeighbors(t *testing.T) {
	for _, tc := range []struct{ name, api, source string }{
		{"prior version", "28.0", `public class Probe { public void run() { String value = Site.getCurrentSiteUrl(); } }`},
		{"different method", "29.0", `public class Probe { public void run() { String value = Site.getPrefix(); } }`},
		{"static owner method", "29.0", `public class Probe { public static void run() { String value = Site.getCurrentSiteUrl(); } }`},
		{"different use", "29.0", `public class Probe { public void run() { Site.getCurrentSiteUrl(); } }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": tc.source}, tc.api)
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA028") {
				t.Fatalf("uncaptured Site call changed: %#v", result.Diagnostics)
			}
		})
	}
}

// No native row covers these REST neighbors; the base floor behavior accepts them.
func TestReadOnlyRESTUncapturedNeighborsKeepFloorBehavior(t *testing.T) {
	for _, tc := range []struct{ name, api, source string }{
		{"earlier version", "47.0", `@RestResource(urlMapping='/probe') global class Probe { @ReadOnly @HttpGet global static void run() {} }`},
		{"other verb", "48.0", `@RestResource(urlMapping='/probe') global class Probe { @ReadOnly @HttpPost global static void run() {} }`},
		{"public method", "48.0", `@RestResource(urlMapping='/probe') global class Probe { @ReadOnly @HttpGet public static void run() {} }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": tc.source}, tc.api)
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA032" && d.Message == "ReadOnly is only valid on public or global instance methods, or REST methods" {
					t.Fatalf("uncaptured ReadOnly diagnostic changed: %#v", result.Diagnostics)
				}
			}
		})
	}
}

func TestHistoricalSiteURLWithComment(t *testing.T) {
	source := "public class HistProbe { public void run() { String value = Site.getCurrentSiteUrl(); /* unchanged */ System.debug(value); } }"
	r := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"HistProbe.cls": source}, "29.0")
	if r.HasErrors() {
		t.Fatal(r.Diagnostics)
	}
}
