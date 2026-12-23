package sema

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestAnnotationCatalogRejectsUnknownAnnotationsAndProperties(t *testing.T) {
	t.Parallel()
	for name, source := range map[string]string{
		"unknown annotation":  `@DoesNotExist public class Probe {}`,
		"webservice modifier": `@webservice public class Probe {}`,
		"unknown property":    `@RestResource(doesNotExist='/probe') global class Probe {}`,
		"unexpected positional argument": `@RestResource(urlMapping='/probe') global class Probe {
			@HttpGet('unexpected') global static void run() {}
		}`,
		"non-string suppress warnings argument": `@SuppressWarnings(1) public class Probe {}`,
		"duplicate property":                    `public class Probe { @InvocableVariable(required=true required=false) public String value; }`,
		"InvocableMethod string property":       `public class Probe { @InvocableMethod(label=true) public static void run(List<String> values) {} }`,
		"InvocableMethod boolean property":      `public class Probe { @InvocableMethod(callout='yes') public static void run(List<String> values) {} }`,
		"preview annotation":                    `@IntegrationTest public class Probe {}`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA031") {
				t.Fatalf("expected annotation catalog diagnostic, got %#v", result.Diagnostics)
			}
		})
	}
}

// A05 C161: the native compiler accepts a quoted required flag.
func TestInvocableVariableAcceptsQuotedRequired(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe { @InvocableVariable(required='true') public String value; }`,
	})
	if result.HasErrors() {
		t.Fatalf("quoted required was rejected: %#v", result.Diagnostics)
	}
}

func TestAnnotationCatalogChecksParametersAndAccessors(t *testing.T) {
	for name, source := range map[string]string{
		"parameter": `public class Probe { public void run(@DoesNotExist String value) {} }`,
		"accessor":  `public class Probe { public String Value { @DoesNotExist get; set; } }`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA031") {
				t.Fatalf("unknown %s annotation was accepted: %#v", name, result.Diagnostics)
			}
		})
	}
}

func TestAnnotationCatalogAllowsKnownProperties(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `@IsTest(SeeAllData=false) private class Probe { @AuraEnabled(cacheable=true scope='global') public static String run() { return 'ok'; } }`,
	})
	if hasDiagnosticCode(result.Diagnostics, "GLADESEMA031") {
		t.Fatalf("unexpected catalog diagnostic: %#v", result.Diagnostics)
	}
}

func TestJsonAccessAllowsDocumentedStringModes(t *testing.T) {
	for _, mode := range []string{"always", "sameNamespace", "samePackage", "never"} {
		t.Run(mode, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{
				"Probe.cls": "@JsonAccess(serializable='" + mode + "' deserializable='" + mode + "') public class Probe {}",
			})
			if result.HasErrors() {
				t.Fatalf("JsonAccess mode %q was rejected: %#v", mode, result.Diagnostics)
			}
		})
	}
}

func TestJsonAccessRejectsUnknownStringModeOnceForNestedType(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe {
  @JsonAccess(serializable='sometimes')
  public class Nested {}
}`,
	})
	count := 0
	for _, diagnostic := range result.Diagnostics {
		if diagnostic.Code == "GLADESEMA032" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("nested JsonAccess diagnostics = %d, want 1: %#v", count, result.Diagnostics)
	}
}

func TestAnnotationCatalogAllowsDocumentedInvocableMethodProperties(t *testing.T) {
	for name, properties := range map[string]string{
		"icon property":                `iconName='slds:standard:account'`,
		"capability property":          `capabilityType='PromptTemplateType://SalesEmail'`,
		"configurationEditor property": `configurationEditor='c-editor'`,
	} {
		t.Run(name, func(t *testing.T) {
			source := `
public class Probe {
  @InvocableMethod(` + properties + `)
  public static void run(List<String> values) {}
}
`
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if result.HasErrors() {
				t.Fatalf("documented InvocableMethod properties were rejected: %#v", result.Diagnostics)
			}
		})
	}
}

func TestAnnotationCatalogAllowsDocumentedInvocableVariableProperties(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  @InvocableVariable(defaultValue='hello' placeholderText='Enter a value')
  public String value;
  @InvocableVariable(placeholderText='true')
  public Boolean booleanValue;
  @InvocableVariable(placeholderText='1.5')
  public Decimal decimalValue;
  @InvocableVariable(placeholderText='10L')
  public Long longValue;
}
`,
	})
	if result.HasErrors() {
		t.Fatalf("documented InvocableVariable properties were rejected: %#v", result.Diagnostics)
	}
}

func TestAnnotationCatalogAllowsEscapedApostropheInNamedStringArgument(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe {
  @InvocableVariable(
    Required=false
    Description='This isn\'t positional'
    Label='A label'
  )
  public String value;
}`,
	})
	if result.HasErrors() {
		t.Fatalf("escaped named string argument was rejected: %#v", result.Diagnostics)
	}
}

func TestAnnotationCatalogAllowsSalesforceInvocableVariableWithEscapedApostrophe(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe {
  @InvocableVariable(
    Required=false
    Label='Email From Org-Wide Id'
    Description='The Salesforce Id of the Organization-Wide email address to use as the "From" in emails. If this isn\'t set, the email address of the user sending the email is used instead.'
  )
  public String value;
}`,
	})
	if result.HasErrors() {
		t.Fatalf("Salesforce InvocableVariable annotation was rejected: %#v", result.Diagnostics)
	}
}

func TestInvocableVariablePropertyContracts(t *testing.T) {
	for name, source := range map[string]string{
		"default with required":     `public class Probe { @InvocableVariable(defaultValue='value' required=true) public String value; }`,
		"default unsupported type":  `public class Probe { @InvocableVariable(defaultValue='2026-01-01') public Date value; }`,
		"Boolean default":           `public class Probe { @InvocableVariable(defaultValue='sometimes') public Boolean value; }`,
		"Double default suffix":     `public class Probe { @InvocableVariable(defaultValue='1.5') public Double value; }`,
		"Integer default shape":     `public class Probe { @InvocableVariable(defaultValue='1.5') public Integer value; }`,
		"Long default suffix":       `public class Probe { @InvocableVariable(defaultValue='10') public Long value; }`,
		"placeholder unsupported":   `public class Probe { @InvocableVariable(placeholderText='2026-01-01') public Date value; }`,
		"Double placeholder suffix": `public class Probe { @InvocableVariable(placeholderText='1.5') public Double value; }`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
				t.Fatalf("invalid InvocableVariable property was accepted: %#v", result.Diagnostics)
			}
		})
	}

	for name, source := range map[string]string{
		"Boolean":                  `public class Probe { @InvocableVariable(defaultValue='TRUE' placeholderText='false') public Boolean value; }`,
		"Decimal":                  `public class Probe { @InvocableVariable(defaultValue='1.5' placeholderText='2.5') public Decimal value; }`,
		"Double":                   `public class Probe { @InvocableVariable(defaultValue='1.5D' placeholderText='2D') public Double value; }`,
		"Integer":                  `public class Probe { @InvocableVariable(defaultValue='-1' placeholderText='2') public Integer value; }`,
		"Long":                     `public class Probe { @InvocableVariable(defaultValue='10L' placeholderText='20L') public Long value; }`,
		"String":                   `public class Probe { @InvocableVariable(defaultValue='' placeholderText='Enter a value') public String value; }`,
		"System.String":            `public class Probe { @InvocableVariable(defaultValue='value') public System.String value; }`,
		"System.Integer":           `public class Probe { @InvocableVariable(defaultValue='1') public System.Integer value; }`,
		"required without default": `public class Probe { @InvocableVariable(required=true) public String value; }`,
	} {
		t.Run("valid "+name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if result.HasErrors() {
				t.Fatalf("valid InvocableVariable property was rejected: %#v", result.Diagnostics)
			}
		})
	}
}

func TestInvocableMethodCapabilityTypeFormat(t *testing.T) {
	source := `public class Probe { @InvocableMethod(capabilityType='not a capability') public static void run(List<String> values) {} }`
	result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
	if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("invalid capabilityType was accepted: %#v", result.Diagnostics)
	}
}

func TestInvocableMethodAllowsArrayParameterSyntax(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe {
  public class Input {}
  @InvocableMethod(label='Run')
  public static List<Input> run(Input[] values) { return new List<Input>(); }
}`,
	})
	if result.HasErrors() {
		t.Fatalf("array syntax for an invocable List parameter was rejected: %#v", result.Diagnostics)
	}
}

func TestIsTestClassAllowsCriticalAndTestForAtAPIVersion66(t *testing.T) {
	for name, property := range map[string]string{
		"critical": "critical=true",
		"testFor":  "testFor='ApexClass:Probe'",
	} {
		t.Run(name, func(t *testing.T) {
			source := "@IsTest(" + property + ") private class Probe {}"
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "66.0")
			if result.HasErrors() {
				t.Fatalf("API 66 IsTest class property was rejected: %#v", result.Diagnostics)
			}
		})
	}
}

func TestIsTestClassRejectsCriticalAndTestForBeforeAPIVersion66(t *testing.T) {
	for name, property := range map[string]string{
		"critical": "critical=true",
		"testFor":  "testFor='ApexClass:Probe'",
	} {
		t.Run(name, func(t *testing.T) {
			source := "@IsTest(" + property + ") private class Probe {}"
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "65.0")
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
				t.Fatalf("API 65 IsTest property was accepted: %#v", result.Diagnostics)
			}
		})
	}
}

// istest-testfor-diagnostic/org.tsv records the same rejection at 64 and 65.
func TestIsTestTestForDiagnosticCapturedBoundary(t *testing.T) {
	source := "@IsTest(testFor='ApexClass:Probe') private class Probe {}"
	for _, tc := range []struct{ api, want string }{
		{"64.0", "Annotation property, testFor on IsTest, must be in version 66 or higher"},
		{"65.0", "Annotation property, testFor on IsTest, must be in version 66 or higher"},
	} {
		t.Run(tc.api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, tc.api)
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA032" && d.Message == tc.want {
					return
				}
			}
			t.Fatalf("API %s missing diagnostic %q: %#v", tc.api, tc.want, result.Diagnostics)
		})
	}
}

func TestIsTestTestForVersionDiagnosticUsesUnicodeCaseFolding(t *testing.T) {
	const source = "@IsTest(teſtFor='ApexClass:Probe') private class Probe {}"
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "65.0")
	assertDiagnosticAt(t, result, "GLADESEMA032", "Annotation property, testFor on IsTest, must be in version 66 or higher", 1, 9)
}

// Metadata deployments at API 65 capture trigger and public-owner neighbors.
func TestIsTestTestForNeighborNativeConformance(t *testing.T) {
	for _, tc := range []struct{ name, access, prefix string }{
		{"private_trigger", "private", "ApexTrigger"},
		{"public_class", "public", "ApexClass"},
		{"public_trigger", "public", "ApexTrigger"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "@IsTest(testFor='" + tc.prefix + ":Example') " + tc.access + " class Probe { @IsTest static void t() { System.assert(true); } }"
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "65.0")
			for _, d := range result.Diagnostics {
				if d.Code == "GLADESEMA032" && d.Message == "Annotation property, testFor on IsTest, must be in version 66 or higher" {
					return
				}
			}
			t.Fatalf("missing native diagnostic: %#v", result.Diagnostics)
		})
	}
}

func TestAnnotationCatalogAllowsSuppressWarnings(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `@SuppressWarnings('PMD.EmptyStatementBlock') public class Probe { public static void run() {} }`,
	})
	if hasDiagnosticCode(result.Diagnostics, "GLADESEMA031") {
		t.Fatalf("unexpected catalog diagnostic: %#v", result.Diagnostics)
	}
}

func TestSuppressWarningsRequiresSingleStringArgument(t *testing.T) {
	for name, source := range map[string]string{
		"multiple arguments":  `@SuppressWarnings('one', 'two') public class Probe {}`,
		"non-string argument": `@SuppressWarnings(1) public class Probe {}`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if !result.HasErrors() {
				t.Fatalf("invalid SuppressWarnings arguments were accepted: %#v", result.Diagnostics)
			}
		})
	}
}

func TestAnnotationContractsRejectInvalidOwnersAndSignatures(t *testing.T) {
	t.Parallel()
	for name, source := range map[string]string{
		"test method outside test class":           `public class Probe { @IsTest static void run() {} }`,
		"test method requires no args":             `@IsTest private class Probe { @IsTest static void run(String value) {} }`,
		"test method requires static":              `@IsTest private class Probe { @IsTest void run() {} }`,
		"duplicate test setup":                     `@IsTest private class Probe { @TestSetup static void one() {} @TestSetup static void two() {} }`,
		"aura enabled overload":                    `public class Probe { @AuraEnabled public static void run() {} @AuraEnabled public static void run(String value) {} }`,
		"invocable method requires list parameter": `public class Probe { @InvocableMethod public static void run(String value) {} }`,
		"invocable variable cannot be static":      `public class Probe { @InvocableVariable public static String value; }`,
		"remote action requires public":            `public class Probe { @RemoteAction private static void run() {} }`,
		"remote action requires static":            `public class Probe { @RemoteAction public void run() {} }`,
		"ReadOnly static method needs a web owner": `public class Probe { @ReadOnly public static void run() {} }`,
		"JsonAccess requires a parameter":          `@JsonAccess public class Probe {}`,
		"JsonAccess cannot annotate a method":      `public class Probe { @JsonAccess(serializable=true) public void run() {} }`,
		"InvocableMethod allows no annotation mix": `public class Probe { @future @InvocableMethod public static void run(List<String> values) {} }`,
		"InvocableVariable cannot use Object":      `public class Probe { @InvocableVariable public Object value; }`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
				t.Fatalf("expected annotation contract diagnostic: %#v", result.Diagnostics)
			}
		})
	}
}

func TestAnnotationContractsRejectMultipleInvocableMethods(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe { @InvocableMethod public static void first(List<String> values) {} @InvocableMethod public static void second(List<String> values) {} }`,
	})
	if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("multiple InvocableMethods accepted: %#v", result.Diagnostics)
	}
}

func TestAnnotationContractsAllowValueReturningTestMethod(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `@IsTest private class Probe { @IsTest static Integer run() { return 1; } }`,
	})
	if hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("unexpected annotation contract diagnostic: %#v", result.Diagnostics)
	}
}

// NATIVE see_all_data_historical/org.tsv:2-3: both saved test classes
// compile and run at their stated API, including SeeAllData=true at 23.0.
func TestAnnotationContractsMethodIsTestSeeAllDataAtAPIVersions23And24(t *testing.T) {
	for _, test := range []struct {
		apiVersion string
		wantError  bool
	}{
		{apiVersion: "23.0", wantError: false},
		{apiVersion: "24.0", wantError: false},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls": `@IsTest private class Probe { @IsTest(SeeAllData=true) static void run() {} }`,
			}, test.apiVersion)
			if got := hasDiagnosticCode(result.Diagnostics, "GLADESEMA032"); got != test.wantError {
				t.Fatalf("API %s method IsTest(SeeAllData=true) error = %v, want %v: %#v", test.apiVersion, got, test.wantError, result.Diagnostics)
			}
		})
	}
}

// Uncaptured neighbors retain the base floor behavior.
func TestHistoricalMethodSeeAllDataUncapturedNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, api, value string
	}{
		{name: "earlier-version", api: "22.0", value: "true"},
		{name: "false-value", api: "23.0", value: "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `@IsTest private class Probe { @IsTest(SeeAllData=` + tc.value + `) static void run() {} }`
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, tc.api)
			if hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
				t.Fatalf("uncaptured API %s SeeAllData=%s changed: %#v", tc.api, tc.value, result.Diagnostics)
			}
		})
	}
}

// Namespaced and legacy-testmethod owners are not covered by the API 23 row.
func TestHistoricalMethodSeeAllDataUncapturedOwners(t *testing.T) {
	for _, tc := range []struct {
		name, namespace, source string
	}{
		{name: "namespaced", namespace: "garden", source: `@IsTest private class Probe { @IsTest(SeeAllData=true) static void run() {} }`},
		{name: "legacy-testmethod", source: `private class Probe { static testMethod void other() {} @IsTest(SeeAllData=true) static void run() {} }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, tc.source)
			index := typesys.Build(project.Project{Root: root, Namespace: tc.namespace, SourceAPIVersion: "23.0", ApexFiles: []string{path}}, schema.Schema{})
			result := Analyze(index)
			if hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
				t.Fatalf("uncaptured owner changed: %#v", result.Diagnostics)
			}
		})
	}
}

func TestAnnotationContractsAllowMethodIsTestSeeAllDataWithoutEffectiveAPIVersion(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `@IsTest private class Probe { @IsTest(SeeAllData=true) static void run() {} }`,
	})
	if hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("method IsTest(SeeAllData=true) without an effective API version was rejected: %#v", result.Diagnostics)
	}
}

func TestAnnotationContractsAllowZeroParameterInvocableMethod(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe { @InvocableMethod public static void run() {} }`,
	})
	if result.HasErrors() {
		t.Fatalf("zero-parameter InvocableMethod was rejected: %#v", result.Diagnostics)
	}
}

// NATIVE historical_semantic_gates/org.tsv:interface rejects this source at
// both APIs as a syntax error. The semantic diagnostic below is a local pin,
// not evidence that the source compiles in Salesforce.
func TestNamespaceAccessibleMemberIsAPIVersionGatedOnInterfaceOwner(t *testing.T) {
	source := `@NamespaceAccessible public interface Probe { @NamespaceAccessible void run(); }`
	for _, test := range []struct {
		apiVersion string
		wantError  bool
	}{
		{apiVersion: "49.0", wantError: true},
		{apiVersion: "50.0", wantError: true},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			if got := hasDiagnosticCode(result.Diagnostics, "GLADESEMA032"); got != test.wantError {
				t.Fatalf("API %s NamespaceAccessible error = %v, want %v: %#v", test.apiVersion, got, test.wantError, result.Diagnostics)
			}
		})
	}
}

func TestNamespaceAccessibleAllowsPublicEnumsAtAPIVersion50(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Probe.cls": `@NamespaceAccessible
public class Probe {
  @NamespaceAccessible
  public enum Action { Generate, Preview }
}`,
	}, "50.0")
	if hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("API 50 public NamespaceAccessible enum was rejected: %#v", result.Diagnostics)
	}
}

// Saved API 47-49 has no native NamespaceAccessible capture (requests in
// docs/corpus/nsaccessible-capture-requests.tsv), so those versions keep the
// merge-base rejection (placement diagnostic only). Native rows pin API >= 50
// (annotations.json C121/C122 at 62/67/68) to that same single diagnostic for
// methods and fields; constructors and properties follow the same placement
// path and are pinned here with local, not native, evidence.
func TestNamespaceAccessibleMemberOwnerDiagnosticSet(t *testing.T) {
	const contract = "NamespaceAccessible methods require a NamespaceAccessible or global owner and cannot be combined with AuraEnabled or InvocableMethod"
	for _, api := range []string{"47.0", "48.0", "49.0", "50.0", "62.0", "67.0"} {
		for _, member := range []struct {
			name   string
			target string
			source string
		}{
			{"public field", "fields", "@NamespaceAccessible public Integer amount;"},
			{"public method", "methods", "@NamespaceAccessible public void apply() {}"},
			{"protected method", "methods", "@NamespaceAccessible protected void reset() {}"},
			{"public constructor", "constructors", "@NamespaceAccessible public Probe() {}"},
			{"public property", "properties", "@NamespaceAccessible public Integer amount { get; set; }"},
		} {
			t.Run(api+"/"+member.name, func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "Probe.cls")
				writeSemaFile(t, path, "public virtual class Probe { "+member.source+" }")
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				index := typesys.Build(project.Project{
					Root: root, Namespace: "fixture", SourceAPIVersion: "64.0", ApexFiles: []string{path},
				}, schema.Schema{})
				result := Analyze(index)
				want := "Defining type for NamespaceAccessible " + member.target + " require at least one of the following NamespaceAccessible, global"
				placement, owner := 0, 0
				for _, d := range result.Diagnostics {
					if d.Severity != diagnostic.Error {
						continue
					}
					if d.NativeMessage == want {
						placement++
					}
					if d.Message == contract {
						owner++
					}
				}
				if placement != 1 {
					t.Fatalf("placement diagnostic count = %d, want 1: %+v", placement, result.Diagnostics)
				}
				if owner != 0 {
					t.Fatalf("owner contract diagnostic count = %d, want 0 (placement diagnostic only): %+v", owner, result.Diagnostics)
				}
			})
		}
	}
}

func TestNamespaceAccessibleRejectsPrivateEnumsAtAPIVersion50(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
		"Probe.cls": `@NamespaceAccessible
public class Probe {
  @NamespaceAccessible
  private enum Action { Generate, Preview }
}`,
	}, "50.0")
	if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("API 50 private NamespaceAccessible enum was accepted: %#v", result.Diagnostics)
	}
}

func TestNamespaceAccessibleMemberIsAPIVersionGatedOnGlobalOwner(t *testing.T) {
	source := `global class Probe { @NamespaceAccessible global void run() {} }`
	for _, test := range []struct {
		apiVersion string
		wantError  bool
	}{
		{apiVersion: "49.0", wantError: false},
		{apiVersion: "50.0", wantError: false},
	} {
		t.Run(test.apiVersion, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, test.apiVersion)
			if got := hasDiagnosticCode(result.Diagnostics, "GLADESEMA032"); got != test.wantError {
				t.Fatalf("API %s NamespaceAccessible member error = %v, want %v: %#v", test.apiVersion, got, test.wantError, result.Diagnostics)
			}
		})
	}
}

func TestNamespaceAccessibleSkipsContractsWithoutAnEffectiveAPIVersion(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `@NamespaceAccessible public class Probe { @NamespaceAccessible public static void run() {} }`,
	})
	if hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
		t.Fatalf("NamespaceAccessible source without an effective API version was rejected: %#v", result.Diagnostics)
	}
}

func TestNamespaceAccessibleRejectsInvalidOwnersAtAPIVersion50(t *testing.T) {
	for name, source := range map[string]string{
		"private type":                  `@NamespaceAccessible private class Probe {}`,
		"member no owner":               `public class Probe { @NamespaceAccessible public void run() {} }`,
		"member mixed with AuraEnabled": `public class Probe { @AuraEnabled @NamespaceAccessible public static void run() {} }`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "50.0")
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") {
				t.Fatalf("API 50 invalid NamespaceAccessible %s was accepted: %#v", name, result.Diagnostics)
			}
		})
	}
}

func TestFutureParametersRequirePrimitiveValues(t *testing.T) {
	for _, test := range []struct {
		name    string
		typ     string
		allowed bool
	}{
		{name: "primitive", typ: "Id", allowed: true},
		{name: "primitive array", typ: "String[]", allowed: true},
		{name: "primitive list", typ: "List<Id>", allowed: true},
		{name: "primitive map", typ: "Map<Id, String>", allowed: true},
		{name: "sobject list", typ: "List<Account>", allowed: false},
		{name: "sobject map value", typ: "Map<Id, Account>", allowed: false},
		{name: "object list", typ: "List<Object>", allowed: false},
		{name: "nested collection", typ: "List<List<Id>>", allowed: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := futureParametersAllowed([]apexast.Parameter{{Type: test.typ}})
			if got != test.allowed {
				t.Fatalf("future parameter %s allowed = %v, want %v", test.typ, got, test.allowed)
			}
		})
	}
}

func TestAnnotationContractsRejectInvalidTargetsAndValues(t *testing.T) {
	for name, source := range map[string]string{
		"AuraEnabled class target":        `@AuraEnabled public class Probe {}`,
		"AuraEnabled positional value":    `public class Probe { @AuraEnabled('x') public static void run() {} }`,
		"ReadOnly REST method needs verb": `@RestResource(urlMapping='/probe') global class Probe { @ReadOnly global static void run() {} }`,
	} {
		t.Run(name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA032") && !hasDiagnosticCode(result.Diagnostics, "GLADESEMA033") {
				t.Fatalf("invalid annotation contract was accepted: %#v", result.Diagnostics)
			}
		})
	}
}

func TestAuraEnabledScopeOnlyNativeConformance(t *testing.T) {
	const method = "  @AuraEnabled(scope='global') public static String scoped() { return 'ok'; }\n"
	for _, route := range []struct {
		name   string
		source string
		line   int
	}{
		{"class", "public class Probe {\n" + method + "}\n", 2},
		{"istest", "@IsTest\nprivate class Probe {\n" + method +
			"  @IsTest static void testProbe() { System.assertEquals('ok', scoped()); }\n}\n", 3},
	} {
		for _, api := range []string{"54.0", "55.0", "62.0", "67.0", "68.0"} {
			t.Run(route.name+"/"+api, func(t *testing.T) {
				want := "Invalid combination of values for properties cacheable and scope on AuraEnabled"
				if api == "54.0" {
					want = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"
				}
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": route.source}, api)
				if len(result.Diagnostics) != 1 {
					t.Fatalf("expected one diagnostic, got %v", result.Diagnostics)
				}
				got := result.Diagnostics[0]
				if got.Message != want || got.Range == nil || got.Range.Start.Line != route.line || got.Range.Start.Column != 16 {
					t.Fatalf("expected %q at %d:16, got %+v", want, route.line, got)
				}
			})
		}
	}
}

func TestIsTestTestForVersionNativeConformance(t *testing.T) {
	const source = "@IsTest(testFor='ApexTrigger:Example')\n" +
		"private class Probe { @IsTest static void testProbe() { System.assert(true); } }"
	const want = "Annotation property, testFor on IsTest, must be in version 66 or higher"
	for _, api := range []string{"62.0", "65.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Probe.cls":       source,
				"Example.trigger": "trigger Example on Account (before insert) {}",
			}, api)
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic, got %v", result.Diagnostics)
			}
			got := result.Diagnostics[0]
			if got.Message != want || got.Range == nil || got.Range.Start.Line != 1 || got.Range.Start.Column != 9 {
				t.Fatalf("expected %q at 1:9, got %+v", want, got)
			}
		})
	}
}

func TestCacheableAuraScopeSavedTestNativeConformance(t *testing.T) {
	const source = `@IsTest
private class Probe {
    // The compiler reports the location of the scope property.
    @AuraEnabled(cacheable=true scope='global')
    public static String scoped() { return 'ok'; }
    @IsTest static void probe() { System.assertEquals('ok', scoped()); }
}`
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
			if api == "55.0" {
				if result.HasErrors() {
					t.Fatalf("valid scope rejected: %v", result.Diagnostics)
				}
				return
			}
			const message = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected a single scope diagnostic, got %v", result.Diagnostics)
			}
			d := result.Diagnostics[0]
			if d.Message != message || d.Range == nil || d.Range.Start.Line != 4 || d.Range.Start.Column != 33 {
				t.Fatalf("expected %q at 4:33, got %+v", message, d)
			}
		})
	}
}

func TestIsTestTestForVersionPrecedesReferenceValidation(t *testing.T) {
	// ItBad65 in apex_release_gates/compile.tsv reports the API floor here.
	const source = "@IsTest(testFor='bogus') private class Probe {}"
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "65.0")
	assertDiagnosticAt(t, result, "GLADESEMA032", "Annotation property, testFor on IsTest, must be in version 66 or higher", 1, 9)
}

// NATIVE scope version diagnostic on void method internal/apextest/testdata/conformance/g2p_annotations/org.tsv:5,128-129 saved class 54.0
func TestAuraEnabledVoidScopeNativeConformance(t *testing.T) {
	const source = `public class NeighborScope { @AuraEnabled(scope='global') public static void probe() {} }`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"NeighborScope.cls": source}, "54.0")
	if len(result.Diagnostics) != 1 {
		t.Fatalf("expected one diagnostic, got %v", result.Diagnostics)
	}
	got := result.Diagnostics[0]
	if got.Message != "Annotation property, scope on AuraEnabled, must be in version 55 or higher" || got.Range == nil || got.Range.Start.Line != 1 || got.Range.Start.Column != 43 {
		t.Fatalf("expected scope version diagnostic at 1:43, got %+v", got)
	}
}

// NATIVE internal/apextest/testdata/conformance/g2p_annotations/org.tsv:6-157
// Both saved-class deployments at each API used the same source and class name.
func TestSavedAnnotationDeploymentsNativeConformance(t *testing.T) {
	fixtures := []struct {
		id, file, source string
	}{
		{"10", "NeighborOverloads.cls", `public class NeighborOverloads { @AuraEnabled public static String choose(String v) { return v; } @AuraEnabled public static String choose(Integer v) { return String.valueOf(v); } public static String choose(Boolean v) { return String.valueOf(v); } }`},
		{"12", "NeighborTest.cls", `@IsTest(testFor='ApexTrigger:Example') private class NeighborTest { @IsTest static void probe() {} }`},
		{"13", "NeighborTest.cls", `@IsTest(testFor='ApexClass:foo:bar') private class NeighborTest { @IsTest static void probe() {} }`},
		{"15", "NeighborScope.cls", `public class NeighborScope { @AuraEnabled(scope='global') public static void probe() {} }`},
	}
	rows := reviewedCompilerTSV(t, filepath.Join("..", "apextest", "testdata", "conformance", "g2p_annotations", "org.tsv"), 6)
	type capture struct{ probe, api, run string }
	native := map[capture]string{}
	for _, row := range rows {
		if row[5] == "historical" {
			continue
		}
		key := capture{row[0], row[3], row[5]}
		if _, exists := native[key]; exists {
			t.Fatalf("duplicate native deployment %+v", key)
		}
		native[key] = row[4]
	}
	// Runs 1–2 cover four cases. Runs 3–4 add three target-resolution controls.
	const deployments = (4 + 7) * 19 * 2
	if len(native) != deployments {
		t.Fatalf("got %d native deployments, want %d", len(native), deployments)
	}
	for _, fixture := range fixtures {
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			t.Run(fixture.id+"/"+api, func(t *testing.T) {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{fixture.file: fixture.source}, api)
				var got []string
				for _, d := range result.Diagnostics {
					if d.Range == nil || d.Severity != diagnostic.Error {
						t.Fatalf("unexpected diagnostic: %+v", d)
					}
					got = append(got, fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, d.Message))
				}
				slices.Sort(got)
				for _, run := range []string{"1", "2"} {
					key := capture{fixture.id, api, run}
					observation, ok := native[key]
					if !ok {
						t.Fatalf("missing native deployment %+v", key)
					}
					var want []string
					if observation != "Compiled" {
						want = strings.Split(observation, " | ")
						slices.Sort(want)
					}
					if !slices.Equal(got, want) {
						t.Errorf("deployment %s: got %q, want %q", run, got, want)
					}
				}
			})
		}
	}
}

func TestIsTestTestForResolvesSavedMetadata(t *testing.T) {
	files := map[string]string{
		"Example.trigger": "trigger Example on Account (before insert) {}",
		"Helper.cls":      "public class Helper {}",
	}
	for _, target := range []string{"ApexTrigger:Example", "ApexClass:Helper"} {
		t.Run(target, func(t *testing.T) {
			files["NeighborTest.cls"] = "@IsTest(testFor='" + target + "') private class NeighborTest { @IsTest static void probe() {} }"
			result := analyzeDeclarationProjectWithAPIVersion(t, files, "66.0")
			if len(result.Diagnostics) != 0 {
				t.Fatalf("declared testFor target rejected: %+v", result.Diagnostics)
			}
		})
	}
}
