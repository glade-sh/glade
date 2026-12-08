package sema

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Each row compiles in a separate project. An invalid control must fail on
// the indicated rule, and cannot mask a compile error in a positive control.
var compileRuleAPIs = []string{"50.0", "62.0", "67.0", "68.0"}

type compileRuleCase struct {
	name, source  string // Probe.cls
	code, message string // empty for positive controls
}

func compileRuleMethod(body string) string {
	return "public class Probe { public static void run() {\n" + body + "\n} }"
}

func compileRuleFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", path))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func checkCompileRule(t *testing.T, result Result, code, message string) {
	t.Helper()
	if code == "" {
		if len(result.Diagnostics) != 0 {
			t.Fatalf("valid project produced diagnostics: %+v", result.Diagnostics)
		}
		return
	}
	for _, d := range result.Diagnostics {
		if d.Severity == diagnostic.Error && d.Code == code && (strings.Contains(d.Message, message) || strings.Contains(d.NativeMessage, message)) {
			return
		}
	}
	t.Fatalf("want error %s containing %q, got %+v", code, message, result.Diagnostics)
}

func runCompileRuleCases(t *testing.T, helpers map[string]string, cases []compileRuleCase) {
	t.Helper()
	for _, api := range compileRuleAPIs {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				files := map[string]string{"Probe.cls": tc.source}
				for name, source := range helpers {
					files[name] = source
				}
				checkCompileRule(t, analyzeDeclarationProjectWithAPIVersion(t, files, api), tc.code, tc.message)
			})
		}
	}
}

func TestCompileRuleNamespace(t *testing.T) {
	// namespace_accessible_enclosing.json C001–C003.
	runCompileRuleCases(t, nil, []compileRuleCase{
		{"annotated owner", "@NamespaceAccessible public class Probe { @NamespaceAccessible public class Item {} }", "", ""},
		{"global owner", "global class Probe { @NamespaceAccessible public class Item {} }", "", ""},
		{"unexposed owner", "public class Probe { @NamespaceAccessible public class Item {} }", "GLADESEMA032", "Enclosing type for NamespaceAccessible"},
	})

	// An unexposed dependency with the same class name must not cause
	// rejection of the exposed local enclosing declaration.
	for _, api := range compileRuleAPIs {
		t.Run(api+"/same-name dependency", func(t *testing.T) {
			root, dependencyRoot := t.TempDir(), t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			dependencyPath := filepath.Join(dependencyRoot, "Probe.cls")
			writeSemaFile(t, path, "@NamespaceAccessible public class Probe { @NamespaceAccessible public class Item {} }")
			writeSemaFile(t, dependencyPath, "public class Probe {}")
			dependency := project.Project{Root: dependencyRoot, Namespace: "aaapkg", SourceAPIVersion: api, ApexFiles: []string{dependencyPath}}
			index := typesys.Build(project.Project{
				Root: root, Namespace: "localpkg", SourceAPIVersion: api, ApexFiles: []string{path},
				ManagedPackageDependencies: []project.ManagedPackageDependency{{
					Namespace: dependency.Namespace, SourceRoot: dependency.Root, Project: &dependency, Status: "loaded",
				}},
			}, schema.Schema{})
			if index.HasErrors() || len(index.Types) != 3 || len(index.Dependencies) != 1 || index.Dependencies[0].Status != "loaded" {
				t.Fatalf("could not index the local and dependency declarations: %+v", index.Diagnostics)
			}
			checkCompileRule(t, Analyze(index), "", "")
		})
	}

	// Replay the deployed package declarations and named subscriber sources.
	const fixture = "namespace_subscriber_members/"
	for _, api := range compileRuleAPIs {
		for _, id := range []string{"S01", "S08", "S16", "S02"} {
			t.Run(api+"/"+id, func(t *testing.T) {
				provider := project.Project{Root: t.TempDir(), Namespace: "gladens004", SourceAPIVersion: api}
				for _, name := range []string{"V035Provider.cls", "V035Control.cls"} {
					path := filepath.Join(provider.Root, name)
					writeSemaFile(t, path, compileRuleFixture(t, fixture+"provider/classes/"+name))
					provider.ApexFiles = append(provider.ApexFiles, path)
				}
				root := t.TempDir()
				name := "N_" + id + ".cls"
				path := filepath.Join(root, name)
				writeSemaFile(t, path, compileRuleFixture(t, fixture+"named/"+name))
				index := typesys.Build(project.Project{
					Root: root, SourceAPIVersion: api, ApexFiles: []string{path},
					ManagedPackageDependencies: []project.ManagedPackageDependency{{Namespace: provider.Namespace, SourceRoot: provider.Root, Project: &provider, Status: "loaded"}},
				}, schema.Schema{})
				if index.HasErrors() || len(index.Dependencies) != 1 || index.Dependencies[0].Status != "loaded" {
					t.Fatalf("could not index the package: %+v", index.Diagnostics)
				}
				result := Analyze(index)
				if id == "S02" {
					checkCompileRule(t, result, "GLADESEMA035", "Type is not visible: gladens004.V035Provider.PublicInner")
				} else {
					checkCompileRule(t, result, "", "")
				}
			})
		}
	}
}

func TestCompileRuleNullOverload(t *testing.T) {
	// null_overload.json R001, R002, R003, R005 and C001. The last two
	// positive controls are overload_applicability_regression.json R001/R002.
	runCompileRuleCases(t, map[string]string{
		"Resolver.cls": `public class Resolver {
			public String bare(Id value, Map<Id,List<String>> rows){return 'id-map';}
			public String bare(String value, Widget rows){return 'string-class';}
		}`,
		"Widget.cls":           "public class Widget {}",
		"Base.cls":             "public virtual class Base { public static String pick(Widget value){return 'widget';} public static String pick(Id value){return 'id';} }",
		"Child.cls":            "public class Child extends Base { public static String pick(Widget value){return 'child';} }",
		"CollectionsBase.cls":  "public virtual class CollectionsBase { public static String pick(Set<Id> value){return 'set';} public static String pick(List<SObject> value){return 'list';} }",
		"CollectionsChild.cls": "public class CollectionsChild extends CollectionsBase { public static String pick(Set<Id> value){return 'child';} }",
		"Job.cls": `public class Job implements Database.Batchable<SObject> {
			public Database.QueryLocator start(Database.BatchableContext ctx){return null;}
			public void execute(Database.BatchableContext ctx, List<Account> records){}
			public void finish(Database.BatchableContext ctx){}
		}`,
	}, []compileRuleCase{
		{"child overload", compileRuleMethod("Object result = Child.pick(null);"), "", ""},
		{"collection overload", compileRuleMethod("Object result = CollectionsChild.pick(null);"), "", ""},
		{"batch execute", compileRuleMethod("new Job().execute(null,null);"), "", ""},
		{"typed Id", compileRuleMethod("Object result = Base.pick((Id)null);"), "", ""},
		{"Id and bare null", compileRuleMethod("Id value='001000000000001'; String result=new Resolver().bare(value,null);"), "", ""},
		{"String and bare null", compileRuleMethod("String value='001000000000001'; String result=new Resolver().bare(value,null);"), "", ""},
		{"ambiguous base", compileRuleMethod("Object result = Base.pick(null);"), "GLADESEMA022", "ambiguous overloads"},
	})
}

func TestCompileRuleTypeReferences(t *testing.T) {
	// inner_type_receivers/{parameter_public,map_public}, list_sobject_cast
	// C167CL_069, unavailable_namespace_capture C115W3_001 and the two
	// namespace_external_positions named probes for generic fields and casts.
	runCompileRuleCases(t, nil, []compileRuleCase{
		{"nested parameter", `public class Probe { public class EventBus { public String publish(){return 'inner';} }
			String consume(EventBus value){return value.publish();} public static String run(){return new Probe().consume(new EventBus());} }`, "", ""},
		{"nested map key", `public class Probe { public class Type {} public static void run(){
			Type key = new Type(); Map<Type,String> values = new Map<Type,String>(); values.put(key, 'inner'); } }`, "", ""},
		{"list cast", compileRuleMethod("List<Account> source = new List<Account>{new Account(Name='upcast')}; List<SObject> result = (List<SObject>)source;"), "", ""},
		// list-object-direct-cast/org.tsv records successful compilation at 50–68.
		{"object list cast", compileRuleMethod("List<Object> items=new List<Object>{1,2}; List<Integer> converted=(List<Integer>)items;"), "", ""},
		{"unknown local", compileRuleMethod("AbsentVendor.Widget value;"), "GLADESEMA006", "Invalid type: AbsentVendor.Widget"},
		{"unknown list component", "public class Probe { public List<MissingNsV035.Thing> items; }", "GLADESEMA002", "Invalid type: MissingNsV035.Thing"},
		{"unknown cast", "public class Probe { public static Object run(Object o){return (MissingNsV035.Thing)o;} }", "GLADESEMA006", "Invalid type: MissingNsV035.Thing"},
	})
}

func TestCompileRuleLegacyVersion(t *testing.T) {
	// These scheduling calls compiled on Salesforce even at the API 50 floor.
	for _, path := range []string{"apex_version_boundary_capture/source/PauseProbe.cls", "scheduled_job_pause_resume/source/ResumeByIdProbe.cls", "scheduled_job_pause_resume/source/PauseResumeByNameProbe.cls"} {
		files := map[string]string{filepath.Base(path): compileRuleFixture(t, path)}
		for _, api := range compileRuleAPIs {
			t.Run(api+"/"+filepath.Base(path), func(t *testing.T) {
				checkCompileRule(t, analyzeDeclarationProjectWithAPIVersion(t, files, api), "", "")
			})
		}
	}

	// native_inner_static C115W4_003, inner_type_shapes/inherited_static,
	// and classes_lifecycle C009 exercise the nested declaration boundary.
	runCompileRuleCases(t, map[string]string{
		"CapStaticBase.cls": "public virtual class CapStaticBase { public static Integer twice(Integer x){return x*2;} }",
	}, []compileRuleCase{
		{"top-level static", "public class Probe { public static Integer count(){return 1;} }", "", ""},
		{"inherited static", `public class Probe {
			public class Calc extends CapStaticBase {}
			public static Integer value(){return Calc.twice(2)+Probe.Calc.twice(3);}
		}`, "", ""},
		{"nested static field", "@IsTest private class Probe { class Cell { public static Integer x=1; } }", "GLADESEMA032", "static can only be used on fields of a top level type"},
	})

	// aura_overload_boundary: two exposed load methods compile through 54.
	// The same declarations reject from 55. Check the component override in
	// both directions as well as the ordinary project-version fallback.
	const name = "BoundaryAction54.cls"
	source := compileRuleFixture(t, "aura_overload_boundary/project/boundary54/"+name)
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		for _, component := range []string{"", "54.0", "55.0"} {
			t.Run(api+"/load/"+component, func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, name)
				writeSemaFile(t, path, source)
				effective := api
				if component != "" {
					writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+component+"</apiVersion></ApexClass>")
					effective = component
				}
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				if len(index.Types) != 1 || index.Types[0].EffectiveAPIVersion != effective {
					t.Fatalf("expected source API %s", effective)
				}
				result := Analyze(index)
				if effective <= "54.0" {
					checkCompileRule(t, result, "", "")
				} else {
					checkCompileRule(t, result, "GLADESEMA032", "AuraEnabled methods cannot be overloaded: load")
				}
			})
		}
	}
}

func TestCompileRuleExceptionChains(t *testing.T) {
	// exceptions.json R071–R073 and C008, exceptions_inherited_inner.json
	// C001/C007, jws_missing_certificate/JwsCertificateProbe, and the explicit
	// Integer constructor in exception_explicit_implicit_super.
	const fixture = "exception_explicit_implicit_super/project/force-app/main/default/classes/"
	runCompileRuleCases(t, map[string]string{
		"DetailedFaultException.cls": compileRuleFixture(t, fixture+"DetailedFaultException.cls"),
		"CountedFaultException.cls":  compileRuleFixture(t, fixture+"CountedFaultException.cls"),
		"PrivateWidget.cls":          "public virtual class PrivateWidget { private virtual class BaseException extends Exception {} }",
		"WrapException.cls":          "public class WrapException extends Exception {}",
		"BaseWidget.cls":             "public virtual class BaseWidget { public virtual class BaseException extends Exception {} }",
	}, []compileRuleCase{
		{"cause constructor", compileRuleMethod("Exception cause = new WrapException('inner'); Exception e = new WrapException(cause); Exception c = e.getCause();"), "", ""},
		{"message and cause", compileRuleMethod("Exception cause = new WrapException('inner'); Exception e = new WrapException('outer',cause); Exception c = e.getCause();"), "", ""},
		{"null cause", compileRuleMethod("Exception e = new WrapException('outer',null); Exception c = e.getCause();"), "", ""},
		{"initialize cause", compileRuleMethod("Auth.AuthProviderPluginException e = new Auth.AuthProviderPluginException('outer'); e.initCause(new NoDataFoundException()); String name = e.getCause().getTypeName();"), "", ""},
		{"inherited inner base", "public virtual class Probe extends BaseWidget { public class InnerException extends BaseException {} }", "", ""},
		{"explicit subclass constructor", compileRuleMethod("CountedFaultException value = new CountedFaultException(4);"), "", ""},
		{"private inherited base", "public virtual class Probe extends PrivateWidget { public class InnerException extends BaseException {} }", "GLADESEMA017", "Type is not visible: PrivateWidget.BaseException"},
		{"duplicate constructor", "public class Probe { public class BadException extends Exception { public BadException(String message){} } }", "GLADESEMA030", "System exception constructor already defined: void <init>(String)"},
	})
}

func TestCompileRuleSOQLBinds(t *testing.T) {
	// soql_bind_text R043/R044, soql_bind_paren C171BP_004, soql_bind_index C173BI_001/013/031/032,
	// and soql_bind_lexical C172LX_010 (the rejected column/operand pair).
	runCompileRuleCases(t, nil, []compileRuleCase{
		{"Id set against text", compileRuleMethod(`Account holder = new Account(Id='001000000000001');
			Id owned = holder.Id;
			Set<Id> wanted = new Set<Id>{holder.Id};
			List<Account> rows = [SELECT Id FROM Account WHERE Id=:owned AND Name IN :wanted];`), "", ""},
		{"map keySet expression", compileRuleMethod("List<Account> a = [SELECT Id FROM Account]; Integer n = [SELECT Id FROM Account WHERE Id IN :(new Map<Id,Account>(a)).keySet()].size();"), "", ""},
		{"Id members in tuple", compileRuleMethod("List<Account> a = [SELECT Id FROM Account ORDER BY Name]; Integer n = [SELECT Id FROM Account WHERE Id IN (:a[0].Id,:a[1].Id)].size();"), "", ""},
		{"member call", compileRuleMethod("List<Account> a = [SELECT Id,Name FROM Account ORDER BY Name]; Integer n = [SELECT Id FROM Account WHERE Name=:a[0].Name.toUpperCase()].size();"), "", ""},
		{"limit", compileRuleMethod("List<Integer> v = new List<Integer>{1}; Integer n = [SELECT Id FROM Account LIMIT :v[0]].size();"), "", ""},
		{"offset", compileRuleMethod("List<Integer> v = new List<Integer>{0}; Integer n = [SELECT Id FROM Account LIMIT 1 OFFSET :v[0]].size();"), "", ""},
		{"Boolean set against text", compileRuleMethod(`Account holder = new Account(Id='001000000000001');
			Id owned = holder.Id;
			Set<Boolean> wanted = new Set<Boolean>{true};
			List<Account> rows = [SELECT Id FROM Account WHERE Id=:owned AND Name IN :wanted];`), "GLADESEMA_QUERY_BIND", "Invalid bind expression type of Boolean for column of type String"},
		{"wrong column type", compileRuleMethod("Integer n=1; Integer count = [SELECT Id FROM Account WHERE Name=:n].size();"), "GLADESEMA_QUERY_BIND", "Invalid bind expression type of Integer for column of type String"},
	})
}

func TestCompileRuleIncrement(t *testing.T) {
	// collection_increment C001/C002/C107/C184 and increment_value_routes
	// property_decimal, map_value. The map value itself cannot be incremented.
	runCompileRuleCases(t, map[string]string{
		"Cell.cls": "public class Cell { public Decimal f = 2; public Decimal prop {get; set;} }",
	}, []compileRuleCase{
		{"field prefix", compileRuleMethod("Cell c = new Cell(); Decimal observed = ++c.f;"), "", ""},
		{"property postfix", compileRuleMethod("Cell c = new Cell(); Decimal observed = c.prop--;"), "", ""},
		{"property prefix", compileRuleMethod("Cell c = new Cell(); Decimal observed = --c.prop;"), "", ""},
		{"list element", compileRuleMethod("List<Integer> l = new List<Integer>{2}; Integer observed = l[0]++;"), "", ""},
		{"mapped field", compileRuleMethod("String k = 'one'; Map<String,Cell> m = new Map<String,Cell>{k => new Cell()}; Decimal observed = m.get(k).f++;"), "", ""},
		{"text element", compileRuleMethod("List<String> l = new List<String>{'two'}; String observed = l[0]++;"), "GLADESEMA019", "Unary postfix increment/decrement can only be applied to numeric expressions: String"},
		{"map value", compileRuleMethod("Map<String,Integer> m = new Map<String,Integer>{'one' => 2}; m.get('one')++;"), "GLADESEMA019", "Expression cannot be assigned"},
	})
}

func TestCompileRuleSkippedTernaryIncrement(t *testing.T) {
	// final_collection_increment_expression C166PF_068, named test route.
	const classStart = "@IsTest private class Probe { @IsTest static void observe() {"
	const body = "\nfinal List<Integer> a = new List<Integer>{1};\nInteger o = false ? (a[0]++) : 0;\n"
	const source = classStart + body + "} }"
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{NoLocalMethods: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Instructions) != 2 || program.Instructions[0].Op != ir.OpDeclare || !program.Instructions[0].Final || program.Instructions[1].Op != ir.OpDeclare {
		t.Fatalf("expected a final list declaration and a result declaration, got %+v", program.Instructions)
	}
	list, result := program.Instructions[0], program.Instructions[1]
	for _, api := range compileRuleAPIs {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, source)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
			if index.HasErrors() || len(index.Types) != 1 || len(index.Types[0].Members) != 1 {
				t.Fatalf("could not index the named test method: %+v", index.Diagnostics)
			}
			checkCompileRule(t, Analyze(index), "", "")

			// The generic expression check also accepts this initializer.
			// Require the native-backed skipped-arm rule to handle it.
			scope := newIRSemaScope(nil)
			scope.declare(list.Name, list.Type)
			scope.markFinalLocal(list.Name)
			typ := index.Types[0]
			diagnostics, captured := NewAnalyzer().semaFinalCollectionSkippedIncrement(
				typ, typ.Members[0], result, &scope, len(classStart), source, buildSemaTypeMemberView(index), nil,
			)
			if !captured || len(diagnostics) != 0 {
				t.Fatalf("C166PF_068: want the skipped-arm rule to accept the initializer, handled=%t diagnostics=%+v", captured, diagnostics)
			}
		})
	}
}
