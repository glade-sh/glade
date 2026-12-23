package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func analyzeDeclarationProject(t *testing.T, files map[string]string) Result {
	t.Helper()
	root := t.TempDir()
	paths := make([]string, 0, len(files))
	for name, contents := range files {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, contents)
		paths = append(paths, path)
	}
	return Analyze(typesys.Build(project.Project{Root: root, ApexFiles: paths}, schema.Schema{}))
}

func declarationDiagnosticMatching(result Result, substring string) bool {
	for _, diag := range result.Diagnostics {
		if strings.Contains(strings.ToLower(diag.Message), strings.ToLower(substring)) {
			return true
		}
	}
	return false
}

func TestDuplicateDeclarationSameOwnerClassAndInterface(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"ProbeDuplicateTypeName.cls": `
public class ProbeDuplicateTypeName {
  class Item {}
  interface Item {}
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected same-owner class/interface duplicate error, got %#v", result.Diagnostics)
	}
	found := false
	for _, diag := range result.Diagnostics {
		if diag.Code == "GLADETYPE001" && diag.Severity == diagnostic.Error {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected GLADETYPE001 error, got %#v", result.Diagnostics)
	}
}

func TestDuplicateDeclarationCrossFileWorkspaceAmbiguityRemainsWarning(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"One.cls": "public class Hello {}",
		"Two.cls": "public class hello {}",
	})
	if result.HasErrors() {
		t.Fatalf("cross-file workspace ambiguity should remain warning-only: %#v", result.Diagnostics)
	}
	found := false
	for _, diag := range result.Diagnostics {
		if diag.Code == "GLADETYPE001" && diag.Severity == diagnostic.Warning {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected GLADETYPE001 warning for cross-file ambiguity, got %#v", result.Diagnostics)
	}
}

func TestInnerTypeEqualToAncestor(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"Holder.cls": `
public class Holder {
  class Holder {}
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected inner type equal to ancestor error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "ancestor") && !declarationDiagnosticMatching(result, "already in use") {
		t.Fatalf("expected ancestor/type-name diagnostic, got %#v", result.Diagnostics)
	}
}

func TestOverrideMayUsePublicVisibilityForGlobalProjectMethod(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"GlobalBase.cls": `
global virtual class GlobalBase {
  global virtual String value() { return 'base'; }
}
`,
		"PublicChild.cls": `
public class PublicChild extends GlobalBase {
  public override String value() { return 'child'; }
}
`,
	})
	if declarationDiagnosticMatching(result, "cannot reduce inherited visibility") {
		t.Fatalf("public override of global method rejected: %#v", result.Diagnostics)
	}
}

func TestOverrideRejectsProtectedVisibilityForGlobalProjectMethod(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"GlobalBase.cls": `
global virtual class GlobalBase {
  global virtual String value() { return 'base'; }
}
`,
		"ProtectedChild.cls": `
public class ProtectedChild extends GlobalBase {
  protected override String value() { return 'child'; }
}
`,
	})
	if !declarationDiagnosticMatching(result, "cannot reduce inherited visibility") {
		t.Fatalf("protected override of global method accepted: %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberCaseInsensitiveFields(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"DupFields.cls": `
public class DupFields {
  public Integer value;
  public String Value;
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected duplicate field error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "value") {
		t.Fatalf("expected diagnostic naming the field, got %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberRemainsErrorWithSourceBackedDependency(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	depRoot := filepath.Join(root, "dep")
	consumerRoot := filepath.Join(root, "consumer")
	for _, dir := range []string{depRoot, consumerRoot} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	depFile := filepath.Join(depRoot, "DepHelper.cls")
	consumerFile := filepath.Join(consumerRoot, "DupFields.cls")
	writeSemaFile(t, depFile, `
global class DepHelper {
  global static String ok() { return 'ok'; }
}
`)
	writeSemaFile(t, consumerFile, `
public class DupFields {
  public Integer value;
  public String Value;
}
`)
	depProject := project.Project{
		Root:      depRoot,
		Namespace: "deppkg",
		ApexFiles: []string{depFile},
	}
	result := Analyze(typesys.Build(project.Project{
		Root:      consumerRoot,
		ApexFiles: []string{consumerFile},
		ManagedPackageDependencies: []project.ManagedPackageDependency{{
			Namespace:  "deppkg",
			SourceRoot: depRoot,
			Project:    &depProject,
			Status:     "loaded",
		}},
	}, schema.Schema{}))
	if !result.HasErrors() {
		t.Fatalf("same-owner duplicate member must remain an error with source-backed deps: %#v", result.Diagnostics)
	}
	found := false
	for _, diag := range result.Diagnostics {
		if diag.Code == "GLADESEMA031" && diag.Severity == diagnostic.Error {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected GLADESEMA031 error, got %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberCaseInsensitiveProperties(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"DupProps.cls": `
public class DupProps {
  public Integer value { get; set; }
  public String Value { get; set; }
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected duplicate property error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "value") {
		t.Fatalf("expected diagnostic naming the property, got %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberConstructors(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"DupCtor.cls": `
public class DupCtor {
  public DupCtor(Integer value) {}
  public DupCtor(Integer other) {}
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected duplicate constructor error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "constructor") {
		t.Fatalf("expected constructor diagnostic, got %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberMethods(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"DupMethods.cls": `
public class DupMethods {
  public void run(Integer value) {}
  public void run(Integer other) {}
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected duplicate method error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "run") {
		t.Fatalf("expected diagnostic naming the method, got %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberMethodsDifferOnlyByReturnType(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"DupReturn.cls": `
public class DupReturn {
  public Integer run(Integer value) { return value; }
  public String run(Integer value) { return String.valueOf(value); }
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected return-type-only overload to be an error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "run") {
		t.Fatalf("expected diagnostic naming the method, got %#v", result.Diagnostics)
	}
}

func TestDuplicateMemberCaseOnlyMethodNames(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"DupCase.cls": `
public class DupCase {
  public void run() {}
  public void Run() {}
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected case-only method name collision error, got %#v", result.Diagnostics)
	}
	if !declarationDiagnosticMatching(result, "run") {
		t.Fatalf("expected diagnostic naming the method, got %#v", result.Diagnostics)
	}
}

func TestDeclarationContractTopLevelVisibility(t *testing.T) {
	t.Parallel()
	privateResult := analyzeDeclarationProject(t, map[string]string{
		"Hidden.cls": `private class Hidden {}`,
	})
	if !privateResult.HasErrors() || !declarationDiagnosticMatching(privateResult, "public or global") {
		t.Fatalf("expected top-level visibility error, got %#v", privateResult.Diagnostics)
	}

	isTestResult := analyzeDeclarationProject(t, map[string]string{
		"HiddenTest.cls": `
@IsTest
private class HiddenTest {
  @IsTest static Integer run() { return 1; }
}

	`,
	})
	if declarationDiagnosticMatching(isTestResult, "public or global") {
		t.Fatalf("@IsTest private top-level must remain allowed: %#v", isTestResult.Diagnostics)
	}

	publicResult := analyzeDeclarationProject(t, map[string]string{
		"Visible.cls": `public class Visible {}`,
	})
	if publicResult.HasErrors() {
		t.Fatalf("public top-level should pass: %#v", publicResult.Diagnostics)
	}
}

func TestDeclarationContractRejectsOmittedTopLevelVisibility(t *testing.T) {
	t.Parallel()
	for name, source := range map[string]string{
		"class":     `class HiddenClass {}`,
		"interface": `interface HiddenInterface { void run(); }`,
	} {
		result := analyzeDeclarationProject(t, map[string]string{"Hidden.cls": source})
		if !result.HasErrors() || !declarationDiagnosticMatching(result, "public or global") {
			t.Fatalf("%s: expected top-level visibility error, got %#v", name, result.Diagnostics)
		}
	}
}

func TestDeclarationContractNestingDepth(t *testing.T) {
	t.Parallel()
	ok := analyzeDeclarationProject(t, map[string]string{
		"Outer.cls": `
public class Outer {
  class Inner {}
}
`,
	})
	if declarationDiagnosticMatching(ok, "nests deeper") {
		t.Fatalf("one inner level should be allowed: %#v", ok.Diagnostics)
	}

	deep := analyzeDeclarationProject(t, map[string]string{
		"Outer.cls": `
public class Outer {
  class Mid {
    class Deep {}
  }
}
`,
	})
	if !deep.HasErrors() || !declarationDiagnosticMatching(deep, "nests deeper") {
		t.Fatalf("expected deeper nesting error, got %#v", deep.Diagnostics)
	}
}

func TestDeclarationContractIllegalClassModifiers(t *testing.T) {
	t.Parallel()
	for name, source := range map[string]string{
		"StaticClass.cls":     `public static class StaticClass {}`,
		"FinalClass.cls":      `public final class FinalClass {}`,
		"AbstractVirtual.cls": `public abstract virtual class AbstractVirtual {}`,
	} {
		result := analyzeDeclarationProject(t, map[string]string{name: source})
		if !result.HasErrors() {
			t.Fatalf("%s: expected modifier error, got %#v", name, result.Diagnostics)
		}
	}
}

func TestDeclarationContractIllegalMethodModifierCombinations(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"BadMethods.cls": `
public abstract class BadMethods {
  public abstract virtual void both() {}
  public abstract static void absStatic() {}
  public virtual static void virtStatic() {}
  public override static void overStatic() {}
}
`,
	})
	if !result.HasErrors() {
		t.Fatalf("expected method modifier errors, got %#v", result.Diagnostics)
	}
	for _, needle := range []string{"abstract and virtual", "abstract and static", "virtual and static", "override and static"} {
		if !declarationDiagnosticMatching(result, needle) {
			t.Fatalf("missing %q diagnostic in %#v", needle, result.Diagnostics)
		}
	}
}

func TestDeclarationContractRejectsAdditionalStaticAndAccessContracts(t *testing.T) {
	t.Parallel()
	for name, files := range map[string]map[string]string{
		"inner static method": {
			"Outer.cls": `public class Outer { public class Worker { public static void run() {} } }`,
		},
		"protected static method": {
			"Probe.cls": `public class Probe { protected static void run() {} }`,
		},
		"global member in public owner": {
			"Probe.cls": `public class Probe { global void run() {} }`,
		},
		"explicit final method": {
			"Probe.cls": `public class Probe { public final void run() {} }`,
		},
		"global interface explicit public method": {
			"Probe.cls": `global interface Probe { public void run(); }`,
		},
	} {
		result := analyzeDeclarationProject(t, files)
		if !result.HasErrors() {
			t.Fatalf("%s: expected declaration diagnostic, got %#v", name, result.Diagnostics)
		}
	}
}

func TestDeclarationContractRejectsStaticAndFinalFieldMisuse(t *testing.T) {
	t.Parallel()
	for name, source := range map[string]string{
		"final static reassignment":         `public class Probe { public static final Integer Value = 1; public static void run() { Value = 2; } }`,
		"static field through instance":     `public class Probe { public static Integer Value; public void run() { Probe item = new Probe(); item.Value = 1; } }`,
		"instance field from static method": `public class Probe { public Integer Value; public static Integer run() { return Value; } }`,
		"this from static method":           `public class Probe { public static Probe run() { return this; } }`,
	} {
		result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": source})
		if !result.HasErrors() {
			t.Fatalf("%s: expected field access diagnostic, got %#v", name, result.Diagnostics)
		}
	}
}

func TestDeclarationContractsAllowStaticMethodLocalToShadowInstanceFieldOnReturn(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public String value;
  public static String run() {
    String value = 'local';
    return value;
  }
}
`,
	})
	if result.HasErrors() {
		t.Fatalf("static local shadow was resolved as an instance field: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractsInferIndexedListElementInsideNestedTry(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public class ScanRecord {
    public List<SObject> getSObjects(String relationshipName) { return null; }
  }
  public void run(List<ScanRecord> scanRecords) {
    for (ScanRecord scanRecord : scanRecords) {
      List<Audit_Result__c> results =
        (List<Audit_Result__c>) scanRecord.getSObjects('AuditResults__r');
      if (results?.isEmpty() == false) {
        for (Integer i = 0; i < results.size(); i++) {
          try {
            Audit_Result__c result = results[i];
            result.Reviewed__c = true;
          } catch (Exception e) {
            break;
          }
        }
      }
    }
    List<Database.SaveResult> results = null;
  }
}
`,
	})
	if result.HasErrors() {
		t.Fatalf("indexed list element inside nested try was mis-typed: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractAllowsStaticFinalAssignmentInStaticInitializer(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public static final String Value;
  static {
    Value = 'initialized';
  }
}`,
	})
	if result.HasErrors() {
		t.Fatalf("static initializer assignment to static final field was rejected: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractAllowsStaticFinalDeclarationInitialization(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `public class Probe { public static final String Value = 'initialized'; }`,
	})
	if result.HasErrors() {
		t.Fatalf("static final declaration initialization was rejected: %#v", result.Diagnostics)
	}
}

// NATIVE a second static final write compiles testdata/conformance/increment-final-fields/org.tsv UnTwo, UnAfter, UnShadow
func TestDeclarationContractAllowsStaticFinalReassignmentInSecondStaticInitializer(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public static final String Value;
  static {
    Value = 'initialized';
  }
  static {
    Value = 'reassigned';
  }
}`,
	})
	if result.HasErrors() {
		t.Fatalf("a second write in a static initializer fails at run time, not at compile time: %#v", result.Diagnostics)
	}
}

func TestStaticFinalFieldDeclarationInitializerExcludesAnnotationArguments(t *testing.T) {
	source := "@AuraEnabled(cacheable=true) public static final String Value;"
	member := typesys.MemberSymbol{Range: diagnostic.Range{End: diagnostic.Position{Offset: len(source)}}}
	if semaStaticFinalFieldHasDeclarationInitializer(member, source) {
		t.Fatalf("annotation argument was mistaken for a static-final declaration initializer")
	}
}

func TestDeclarationContractAllowsStaticFinalReassignmentAfterLaterInnerLocalShadow(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public static final String Value;
  static {
    Value = 'first';
    if (true) {
      String Value;
      Value = 'inner';
    }
  }
  static {
    Value = 'second';
  }
}`,
	})
	if result.HasErrors() {
		t.Fatalf("a second write in a static initializer fails at run time, not at compile time: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractAllowsStaticFinalInitializationAfterSameNamedLocalAssignment(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public static final String Value;
  static {
    String Value;
    Value = 'local';
  }
  static {
    Value = 'initialized';
  }
}`,
	})
	if result.HasErrors() {
		t.Fatalf("same-named local assignment prevented static final initialization: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractAllowsStaticFinalReassignmentAfterDeclarationInitialization(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Probe.cls": `
public class Probe {
  public static final String Value = 'initial';
  static {
    Value = 'reassigned';
  }
}`,
	})
	if result.HasErrors() {
		t.Fatalf("a second write in a static initializer fails at run time, not at compile time: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractForwardReferences(t *testing.T) {
	for _, tc := range []struct{ name, body, field string }{
		{"static final write", "static { S = 'a'; } static final String S = 'b';", "S"},
		{"static final write without initializer", "static { S = 'a'; } static final String S;", "S"},
		{"static write", "static { S = 'a'; } static String S;", "S"},
		{"instance write", "{ s = 'a'; } final String s;", "s"},
		{"static property", "static { S = 'a'; } static String S { get; set; }", "S"},
		{"read", "static { String x = S; } static String S = 'b';", "S"},
		{"instance block to static field", "{ s = 'a'; } static String s;", "s"},
		{"increment", "static { N++; } static Integer N = 1;", "N"},
		{"compound", "static { N += 1; } static Integer N = 1;", "N"},
		{"field initializer", "Integer a = b; Integer b = 1;", "b"},
		{"index store", "static { L[0] = 1; } static List<Integer> L = new List<Integer>{0};", "L"},
		{"nested block", "static { if (true) { S = 'a'; } } static String S;", "S"},
		{"argument", "static { String.valueOf(S); } static String S = 'b';", "S"},
		{"qualified", "static { Probe.S = 'a'; } static String S;", ""},
		{"this", "{ this.s = 'a'; } String s;", ""},
		{"method receiver", "static { L.add(1); } static List<Integer> L = new List<Integer>();", ""},
		{"constructor", "public Probe() { s = 'a'; } String s;", ""},
		{"later static final constant", "String name = DEF; static final String DEF = 'x';", "DEF"},
		{"path", "static String A = R.Name; static Account R = new Account();", "R"},
		{"path in block", "static { R.Name = 'x'; } static Account R = new Account();", "R"},
		{"field over type", "static Schema.SObjectField F = Account.Name; static Account account;", "account"},
		{"own name", "Integer a = a;", "a"},
		{"query bind", "static { List<Account> x = [SELECT Id FROM Account WHERE Name = :S]; } static String S = 'b';", "S"},
		{"query bind path in field", "static List<Account> A = [SELECT Id FROM Account WHERE Name = :R.Name]; static Account R = new Account();", "R"},
		{"query bind of an earlier field", "static Account R = new Account(); static List<Account> A = [SELECT Id FROM Account WHERE Name = :R.Name];", ""},
		{"query bind of a block local", "{ Account r = new Account(); List<Account> x = [SELECT Id FROM Account WHERE Name = :r.Name]; }", ""},
		{"query bind of a missing name", "static List<Account> A = [SELECT Id FROM Account WHERE Name = :missing.Name];", "?Variable does not exist: missing"},
		{"query bind receiver in field", "static List<Account> A = [SELECT Id FROM Account WHERE Name = :S.trim()]; static String S = 'b';", ""},
		{"query bind receiver", "static { List<Account> x = [SELECT Id FROM Account WHERE Name = :S.trim()]; } static String S = 'b';", ""},
		{"receiver path", "static String A = R.Name.trim(); static Account R = new Account(Name = 'n');", ""},
		{"own receiver", "static List<Integer> L = new List<Integer>{ L.size() };", ""},
		{"accessor", "String p { get { return DEF; } set; } static final String DEF = 'x';", ""},
		{"instanceof type name", "Object o = null; Boolean b = o instanceof Account; Account account;", ""},
		{"static instanceof type name", "static Object o = null; static Boolean b = o instanceof Inn; static Inn inn; class Inn {}", ""},
		{"earlier name in the same declaration", "Integer a = 1, b = a;", ""},
		{"earlier path", "static Account R = new Account(); static String A = R.Name;", ""},
		{"type name and instance field in static code", "static Level A = Level.LOW; static { Level x = Level.LOW; } Level level; enum Level { LOW }", ""},
		{"type name and static field in instance code", "Level a = Level.LOW; static Level level; enum Level { LOW }", "level"},
		{"class literal", "static Type T = Account.class; Object account = Account.class;", ""},
		{"class literal with a later static field", "static { Type t = Account.class; } static Type T = Account.class; static Account account;", ""},
		{"safe receiver in field", "static Integer A = L?.size(); static List<Integer> L = new List<Integer>{ 1 };", "L"},
		{"safe receiver in block", "static { Integer a = L?.size(); } static List<Integer> L = new List<Integer>{ 1 };", "L"},
		{"parenthesized receiver in field", "static Integer A = (L).size(); static List<Integer> L = new List<Integer>{ 1 };", "L"},
		{"parenthesized receiver in block", "static { Integer a = (L).size(); } static List<Integer> L = new List<Integer>{ 1 };", "L"},
		{"safe receiver of an earlier field", "static List<Integer> L = new List<Integer>{ 1 }; static Integer A = L?.size();", ""},
		{"safe path", "static String A = R?.Name; static Account R = new Account();", "R"},
		{"indexed receiver", "static Integer A = L[0].length(); static List<String> L = new List<String>{ 'a' };", "L"},
		{"enum type named like its field", "Level level = Level.LOW; enum Level { LOW }", "level"},
		{"class type named like its field", "Account account = new Account();", ""},
		{"query bind of an instance field in static field", "String s; static List<Account> A = [SELECT Id FROM Account WHERE Name = :s];", "?Variable does not exist: s"},
		{"query bind of a later instance field in static field", "static List<Account> A = [SELECT Id FROM Account WHERE Name = :s]; String s;", "?Variable does not exist: s"},
		{"query bind of a static field", "static String s = 'a'; static List<Account> A = [SELECT Id FROM Account WHERE Name = :s];", ""},
		{"query bind of value in a setter", "String p { set { List<Account> x = [SELECT Id FROM Account WHERE Name = :value]; } }", ""},
		{"query bind of an instance field in a static accessor", "String s; static Integer P { get { List<Account> x = [SELECT Id FROM Account WHERE Name = :s]; return x.size(); } }", "?Variable does not exist: s"},
		{"query bind of a static field in a static accessor", "static String s = 'a'; static Integer P { get { List<Account> x = [SELECT Id FROM Account WHERE Name = :s]; return x.size(); } }", ""},
		{"query bind of value in a nested setter block", "String p { get; set { if (value != null) { List<Account> x = [SELECT Id FROM Account WHERE Name = :value]; } } }", ""},
		{"query bind of a path on value", "Account p { set { List<Account> x = [SELECT Id FROM Account WHERE Name = :value.Name]; } }", ""},
		{"query bind of value in a getter", "Integer p { get { List<Account> x = [SELECT Id FROM Account WHERE Name = :value]; return x.size(); } }", "?Variable does not exist: value"},
		{"query bind of value in a block", "{ List<Account> x = [SELECT Id FROM Account WHERE Name = :value]; }", "?Variable does not exist: value"},
		{"cast receiver in block", "static { Integer a = ((List<Integer>) M).size(); } static Object M = new List<Integer>{ 1 };", "M"},
		{"safe receiver through this", "{ Integer a = this.l?.size(); } List<Integer> l = new List<Integer>{ 1 };", ""},
		{"safe receiver of a shadowing local", "static { List<Integer> l = new List<Integer>{ 1 }; Integer a = l?.size(); } static List<Integer> L = new List<Integer>{ 1 };", ""},
		{"safe receiver in an accessor", "Integer p { get { return L?.size(); } } static List<Integer> L = new List<Integer>{ 1 };", ""},
		{"inner class", "class Inn { String x = S; } static String S = 'b';", ""},
		{"shadowing local", "static { String S; S = 'a'; } static String S = 'b';", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := analyzeDeclarationProject(t, map[string]string{"Probe.cls": "public class Probe { " + tc.body + " }"})
			if tc.field == "" {
				if result.HasErrors() {
					t.Fatalf("diagnostics = %#v", result.Diagnostics)
				}
				return
			}
			want, other := strings.CutPrefix(tc.field, "?")
			if !other {
				want = "Illegal forward reference: " + tc.field
			}
			for _, d := range result.Diagnostics {
				if d.NativeMessage != want && d.Message != want {
					t.Errorf("unexpected diagnostic %#v", d)
				}
			}
			if !result.HasErrors() {
				t.Errorf("want %q", want)
			}
		})
	}
}

func TestDeclarationContractRejectsInheritedStaticFinalAssignment(t *testing.T) {
	result := analyzeDeclarationProject(t, map[string]string{
		"Base.cls": `
public virtual class Base {
  public static final String Value;
  static {
    Value = 'base';
  }
}`,
		"Child.cls": `
public class Child extends Base {
  static {
    Value = 'child';
  }
}`,
	})
	// NATIVE internal/apextest/testdata/conformance/increment-final-fields/org.tsv UyBlkW
	if !declarationDiagnosticMatching(result, "Variable does not exist: Value") {
		t.Fatalf("inherited static final field assignment was accepted: %#v", result.Diagnostics)
	}
}

func TestDeclarationContractInnerStaticInitializerAndSharing(t *testing.T) {
	t.Parallel()
	innerInit := analyzeDeclarationProject(t, map[string]string{
		"Outer.cls": `
public class Outer {
  class Inner {
    static { Integer x = 1; }
  }
}
`,
	})
	if !innerInit.HasErrors() || !declarationDiagnosticMatching(innerInit, "static initializer") {
		t.Fatalf("expected inner static initializer error, got %#v", innerInit.Diagnostics)
	}

	sharing := analyzeDeclarationProject(t, map[string]string{
		"Share.cls": `public with sharing without sharing class Share {}`,
	})
	if !sharing.HasErrors() || !declarationDiagnosticMatching(sharing, "sharing") {
		t.Fatalf("expected mutually exclusive sharing error, got %#v", sharing.Diagnostics)
	}
}

func TestDeclarationContractParameterLimit(t *testing.T) {
	t.Parallel()
	okParams := make([]string, 32)
	overParams := make([]string, 33)
	for i := range okParams {
		okParams[i] = fmt.Sprintf("Integer p%d", i)
	}
	for i := range overParams {
		overParams[i] = fmt.Sprintf("Integer p%d", i)
	}
	ok := analyzeDeclarationProject(t, map[string]string{
		"OkParams.cls": fmt.Sprintf(`
public class OkParams {
  public void run(%s) {}
  public OkParams(%s) {}
}
`, strings.Join(okParams, ", "), strings.Join(okParams, ", ")),
	})
	if declarationDiagnosticMatching(ok, "parameter limit") {
		t.Fatalf("32 parameters should be allowed: %#v", ok.Diagnostics)
	}

	t.Run("method over limit", func(t *testing.T) {
		over := analyzeDeclarationProject(t, map[string]string{
			"OverMethodParams.cls": fmt.Sprintf(`
public class OverMethodParams {
  public void run(%s) {}
}
`, strings.Join(overParams, ", ")),
		})
		if !over.HasErrors() || !declarationDiagnosticMatching(over, "parameter limit") {
			t.Fatalf("expected method parameter limit error, got %#v", over.Diagnostics)
		}
	})

	t.Run("constructor over limit", func(t *testing.T) {
		over := analyzeDeclarationProject(t, map[string]string{
			"OverConstructorParams.cls": fmt.Sprintf(`
public class OverConstructorParams {
  public OverConstructorParams(%s) {}
}
`, strings.Join(overParams, ", ")),
		})
		if !over.HasErrors() || !declarationDiagnosticMatching(over, "parameter limit") {
			t.Fatalf("expected constructor parameter limit error, got %#v", over.Diagnostics)
		}
	})
}

func TestDeclarationContractMethodBodyConsistency(t *testing.T) {
	t.Parallel()
	iface := analyzeDeclarationProject(t, map[string]string{
		"IFace.cls": `public interface IFace { void run() { System.debug('x'); } }`,
	})
	if !iface.HasErrors() || !declarationDiagnosticMatching(iface, "cannot have a body") {
		t.Fatalf("expected interface body error, got %#v", iface.Diagnostics)
	}

	absBody := analyzeDeclarationProject(t, map[string]string{
		"Abs.cls": `
public abstract class Abs {
  public abstract void run() { System.debug('x'); }
}
`,
	})
	if !absBody.HasErrors() || !declarationDiagnosticMatching(absBody, "abstract method") {
		t.Fatalf("expected abstract-with-body error, got %#v", absBody.Diagnostics)
	}

	missing := analyzeDeclarationProject(t, map[string]string{
		"Missing.cls": `
public class Missing {
  public void run();
}
`,
	})
	if !missing.HasErrors() || !declarationDiagnosticMatching(missing, "must have a body") {
		t.Fatalf("expected missing body error, got %#v", missing.Diagnostics)
	}
}

func TestDeclarationContractAccessorVisibilityAndDuplicates(t *testing.T) {
	t.Parallel()
	vis := analyzeDeclarationProject(t, map[string]string{
		"Wide.cls": `
public class Wide {
  private String Name { get; public set; }
}
`,
	})
	if !vis.HasErrors() || !declarationDiagnosticMatching(vis, "accessor visibility") {
		t.Fatalf("expected accessor visibility error, got %#v", vis.Diagnostics)
	}

	dup := analyzeDeclarationProject(t, map[string]string{
		"DupGet.cls": `
public class DupGet {
  public String Name { get; get; set; }
}
`,
	})
	if !dup.HasErrors() || !declarationDiagnosticMatching(dup, "duplicate getter") {
		t.Fatalf("expected duplicate getter error, got %#v", dup.Diagnostics)
	}
}

func TestDeclarationContractUserGenericClass(t *testing.T) {
	t.Parallel()
	result := analyzeDeclarationProject(t, map[string]string{
		"Box.cls": `public class Box<T> { public T value; }`,
	})
	if !result.HasErrors() || !declarationDiagnosticMatching(result, "type parameters") {
		t.Fatalf("expected user generic error, got %#v", result.Diagnostics)
	}
}

func TestDeclarationContractConstructorChaining(t *testing.T) {
	t.Parallel()
	notFirst := analyzeDeclarationProject(t, map[string]string{
		"Base.cls": `public virtual class Base { public Base(Integer value) {} }`,
		"Child.cls": `
public class Child extends Base {
  public Child() {
    Integer x = 1;
    super(x);
  }
}
`,
	})
	if !notFirst.HasErrors() || !declarationDiagnosticMatching(notFirst, "first statement") {
		t.Fatalf("expected chain-must-be-first error, got %#v", notFirst.Diagnostics)
	}

	twoChains := analyzeDeclarationProject(t, map[string]string{
		"Plain.cls": `
public class Plain {
  public Plain() { this(1); }
  public Plain(Integer value) {
    this();
    super();
  }
}
`,
	})
	if !twoChains.HasErrors() || !declarationDiagnosticMatching(twoChains, "at most one") {
		t.Fatalf("expected at-most-one chain error, got %#v", twoChains.Diagnostics)
	}

	implicit := analyzeDeclarationProject(t, map[string]string{
		"Base.cls": `public virtual class Base { public Base(Integer value) {} }`,
		"Child.cls": `
public class Child extends Base {
  public Child() {}
}
`,
	})
	if !implicit.HasErrors() || !declarationDiagnosticMatching(implicit, "implicit super()") {
		t.Fatalf("expected implicit super() error, got %#v", implicit.Diagnostics)
	}

	implicitDefault := analyzeDeclarationProject(t, map[string]string{
		"Base.cls":  `public virtual class Base { public Base(Integer value) {} }`,
		"Child.cls": `public class Child extends Base {}`,
	})
	if !implicitDefault.HasErrors() || !declarationDiagnosticMatching(implicitDefault, "implicit super()") {
		t.Fatalf("expected implicit default constructor error, got %#v", implicitDefault.Diagnostics)
	}

	ok := analyzeDeclarationProject(t, map[string]string{
		"Base.cls": `public class Base { public Base() {} public Base(Integer value) {} }`,
		"Child.cls": `
public class Child extends Base {
  public Child() { super(1); }
  public Child(String value) { this(); }
}
`,
	})
	if declarationDiagnosticMatching(ok, "first statement") || declarationDiagnosticMatching(ok, "implicit super()") {
		t.Fatalf("valid chaining rejected: %#v", ok.Diagnostics)
	}
}

func TestDeclarationContractAmbiguousNullOverload(t *testing.T) {
	t.Parallel()
	ambiguous := analyzeDeclarationProject(t, map[string]string{
		"Over.cls": `
public class Over {
  public void run(String value) {}
  public void run(Integer value) {}
  public void call() { run(null); }
}
`,
	})
	if !ambiguous.HasErrors() || !declarationDiagnosticMatching(ambiguous, "ambiguous") {
		t.Fatalf("expected ambiguous null overload error, got %#v", ambiguous.Diagnostics)
	}

	objectAndString := analyzeDeclarationProject(t, map[string]string{
		"Over.cls": `
public class Over {
  public void run(Object value) {}
  public void run(String value) {}
  public void call() { run(null); }
}
`,
	})
	// A02 R167: null is ambiguous even when one overload accepts Object.
	if !objectAndString.HasErrors() || !declarationDiagnosticMatching(objectAndString, "ambiguous") {
		t.Fatalf("expected ambiguous Object/String null overload error: %#v", objectAndString.Diagnostics)
	}
}
