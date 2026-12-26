package apextest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// A change of positions must not change which sources are in error. These tests
// compare the errors of a source, without line and column, with the errors
// before the positions followed the compiler (commit efe7280cfe).

type errorSetSource struct{ name, extension, text string }

// errorSets analyzes the sources as one project and returns the error texts of
// every source in the order of the analysis.
func errorSets(t *testing.T, api, namespace string, sources []errorSetSource) map[string][]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"`+namespace+`","sourceApiVersion":"`+api+`"}`)
	for _, source := range sources {
		folder, kind := "classes", "ApexClass"
		if source.extension == "trigger" {
			folder, kind = "triggers", "ApexTrigger"
		}
		file := filepath.Join(root, "force-app/main/default", folder, source.name+"."+source.extension)
		writeFile(t, file, source.text)
		writeFile(t, file+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
	}
	return projectErrorSets(t, root)
}

func projectErrorSets(t *testing.T, root string) map[string][]string {
	t.Helper()
	out := make(map[string][]string)
	for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		text := d.NativeMessage
		if text == "" {
			text = d.Message
		}
		name := d.File
		if relative, err := filepath.Rel(root, d.File); err == nil && !strings.HasPrefix(relative, "..") {
			name = relative
		}
		out[name] = append(out[name], strings.ReplaceAll(text, root, "ROOT"))
	}
	return out
}

// errorSetCases are the uses of hidden platform types in every place of a
// source, and the statements whose errors moved.
func errorSetCases() []errorSetSource {
	types := []struct{ id, name string }{
		{"Fn", "functions.Function"}, {"Tax", "commercetax.TaxEngineContext"}, {"Sale", "commercepayments.SaleNotification"},
		{"Tok", "commercepayments.TokenizeNotification"}, {"Arc", "SF_Archive.ArchiverAccessorResponse"},
	}
	statements := []struct{ id, text string }{
		{"Local", "T f;"}, {"LocalInit", "T f = null;"}, {"LocalUse", "T f = null; String s = String.valueOf(f); f = null;"},
		{"New", "Object o = new T();"}, {"NewOwn", "T o = new T();"}, {"Cast", "Object x = null; String s = String.valueOf((T) x);"},
		{"CastOwn", "Object x = null; T f = (T) x;"}, {"CastList", "Object x = null; Object y = (List<T>) x;"},
		{"NewMap", "Object o = new Map<String, T>();"}, {"NewList", "Object o = new List<T>();"}, {"NewArray", "Object o = new T[2];"},
		{"Instance", "Object x = null; Boolean b = x instanceof T;"}, {"InstanceIf", "Object x = null; if (x instanceof T) { x = 1; }"},
		{"ForEach", "for (T f : new List<T>()) { Integer i = 1; }"}, {"ForEachObject", "List<Object> l = new List<Object>(); for (T f : l) { Integer i = 1; }"},
		{"Ternary", "Object x = null; Object y = x == null ? (T) x : null;"}, {"Catch", "try { Integer i = 1; } catch (T e) { Integer j = 2; }"},
		{"List", "List<T> l;"}, {"Array", "T[] l;"}, {"Map", "Map<String, T> l;"}, {"Set", "Set<T> l = null;"},
		{"Literal", "Object o = T.class;"}, {"ListLiteral", "Object o = List<T>.class;"}, {"Static", "T.get('a.b');"}, {"StaticUse", "Object o = T.get('a.b').x;"},
		{"StaticField", "Object o = T.NOPE;"}, {"NestedName", "T.Nope f;"}, {"NestedNew", "Object o = new T.Nope();"},
		{"For", "for (T f = null; f != null; ) { Integer i = 1; }"}, {"Return", "return (T) null;"}, {"Argument", "System.debug((T) null);"},
		{"Switch", "Object x = null; switch on x { when T f { Integer i = 1; } when else { Integer j = 1; } }"},
		{"OrderBlock", "nope();\n        String t = 'a';\n        Integer i = 'x';\n        if (t != null) { T f = null; }"},
		{"OrderAfter", "Integer i = 'x';\n        T f = null;\n        nope();"}, {"OrderBefore", "T f = null; Integer i = 'x';"},
		{"OrderNew", "Integer i = 'x';\n        Object o = new T();"}, {"OrderLoop", "nope();\n        for (Integer n = 0; n < 2; n++) { T f = null; Integer i = 'x'; }\n        String s = 1;"},
		// Collections with elements, and collections of collections.
		{"ListOf", "Object o = new List<T>{ null };"}, {"SetOf", "Object o = new Set<T>{ null };"}, {"MapOf", "Object o = new Map<String, T>{ 'a' => null };"},
		{"ArrayOf", "Object o = new T[]{ null };"}, {"EmptyOf", "Object o = new List<T>{};"}, {"ListListOf", "Object o = new List<List<T>>{ null };"},
		{"DeepOf", "Object o = new Map<String, List<T>>{ 'a' => new List<T>{ null } };"}, {"OwnOf", "List<T> l = new List<T>{ null };"},
		{"ArgumentOf", "System.debug(new List<T>{ null });"}, {"ForEachOf", "for (Object f : new List<T>{ null }) { Integer i = 1; }"}, {"SizeOf", "Integer i = new List<T>{ null }.size();"},
		{"ListList", "Object o = new List<List<T>>();"}, {"NewSet", "Object o = new Set<T>();"}, {"ListCopy", "Object o = new List<T>(new List<T>());"},
		{"InstanceList", "Object x = null; Boolean b = x instanceof List<T>;"}, {"CastMap", "Object x = null; Object y = (Map<String, T>) x;"},
	}
	placeholder := regexp.MustCompile(`\bT\b`)
	var out []errorSetSource
	add := func(name, text string) {
		out = append(out, errorSetSource{name, "cls", strings.ReplaceAll(text, "NAME", name)})
	}
	contexts := []struct{ id, text string }{
		{"M", "public class NAME {\n    public static void go() {\n        BODY\n    }\n}\n"},
		{"N", "public class NAME {\n    public class Nested {\n        public void go() {\n            BODY\n        }\n    }\n}\n"},
		{"C", "public class NAME {\n    public NAME() {\n        BODY\n    }\n    static {\n        BODY\n    }\n}\n"},
		{"P", "public class NAME {\n    public Integer p { get; set { BODY } }\n}\n"},
		{"Q", "@IsTest private class NAME {\n    @IsTest static void go() {\n        BODY\n    }\n}\n"},
	}
	// Another error before and behind the statement: the first one counts.
	around := func(id, body string) {
		add("EsA"+id, strings.ReplaceAll(contexts[0].text, "BODY", body+"\n        Integer after = 'x';"))
		add("EsB"+id, strings.ReplaceAll(contexts[0].text, "BODY", "Integer before = 'x';\n        "+body))
		add("EsE"+id, strings.ReplaceAll(contexts[0].text, "BODY", body+"\n        behind();"))
	}
	for _, typ := range types {
		for _, statement := range statements {
			body := placeholder.ReplaceAllString(statement.text, typ.name)
			id := typ.id + statement.id
			for _, context := range contexts {
				add("Es"+context.id+id, strings.ReplaceAll(context.text, "BODY", body))
			}
			around(id, body)
			out = append(out, errorSetSource{"EsT" + id, "trigger", "trigger EsT" + id + " on Account (before insert) {\n        " + body + "\n}\n"},
				errorSetSource{"EsU" + id, "trigger", "trigger EsU" + id + " on Account (before insert) {\n    static void go() {\n        " + body + "\n    }\n    go();\n}\n"})
		}
		for _, member := range []struct{ id, text string }{
			{"Field", "public class NAME { public T f; }"}, {"FieldNull", "public class NAME { public T f = null; }"}, {"FieldNew", "public class NAME { public Object f = new T(); }"},
			{"FieldCast", "public class NAME { static Object x; static Object f = (T) x; }"}, {"FieldLiteral", "public class NAME { static Object f = T.class; }"}, {"FieldStatic", "public class NAME { static Object f = T.get('a.b'); }"},
			{"FieldList", "public class NAME { public List<T> f; }"}, {"FieldMap", "public class NAME { public Map<String, T> f = new Map<String, T>(); }"}, {"FieldArray", "public class NAME { public T[] f; }"},
			{"FieldInner", "public class NAME { public class Nested { public T f; } }"}, {"Property", "public class NAME { public T f { get; set; } }"}, {"PropertyBody", "public class NAME { public T f { get { return null; } } }"},
			{"Param", "public class NAME { public void m(T a) {} }"}, {"ParamUse", "public class NAME { public void m(T a) { Object o = a; Integer i = 'x'; } }"}, {"ParamList", "public class NAME { public void m(List<T> a) {} }"},
			{"Result", "public class NAME { public T m() { return null; } }"}, {"ResultList", "public class NAME { public List<T> m() { return null; } }"}, {"Ctor", "public class NAME { public NAME(T a) {} }"},
			{"Abstract", "public abstract class NAME { public abstract T m(T a); }"}, {"Interface", "public interface NAME { T m(T a); }"}, {"InnerInterface", "public class NAME { public interface Nested { void m(T a); } }"},
			{"Extends", "public class NAME extends T {}"}, {"Implements", "public class NAME implements T {}"}, {"Generic", "public class NAME implements Iterable<T> { public Iterator<T> iterator() { return null; } }"},
			{"Batch", "public class NAME implements Database.Batchable<T> { public Iterable<T> start(Database.BatchableContext c) { return null; } public void execute(Database.BatchableContext c, List<T> l) {} public void finish(Database.BatchableContext c) {} }"},
			{"UseField", "public class NAME { public T f; public void m() { Object o = this.f; f = null; } }"}, {"UseMethod", "public class NAME { public static T m() { return null; } public static void go() { Object o = m(); } }"},
			{"FieldListOf", "public class NAME { static Object f = new List<T>{ null }; }"}, {"FieldMapOf", "public class NAME { static Map<String, T> f = new Map<String, T>{ 'a' => null }; }"},
			{"ResultOf", "public class NAME { public static Object m() { return new List<T>{ null }; } }"},
			// A class and the classes that use its members.
			{"Host", "public virtual class NAME { public NAME() {} public NAME(T a) {} public T f; public List<T> l; public static T s; public T m() { return null; } public static void p(T a) {} }"},
			{"HostField", "public class NAME { static Object go() { return new HOST().f; } }"}, {"HostList", "public class NAME { static Object go() { return new HOST().l; } }"},
			{"HostStatic", "public class NAME { static Object go() { return HOST.s; } }"}, {"HostMethod", "public class NAME { static Object go() { return new HOST().m(); } }"}, {"HostParam", "public class NAME { static void go() { HOST.p(null); } }"},
			{"HostAssign", "public class NAME { static void go() { Integer i = new HOST().m(); String s = HOST.s; HOST.s = null; HOST.s = 1; } }"}, {"HostCtor", "public class NAME { static Object go() { return new HOST(null); } }"},
			{"HostChain", "public class NAME { static void go() { HOST.s.get('a'); new HOST().m().get('a'); Object o = new HOST().m() + 1; } }"}, {"HostChild", "public class NAME extends HOST { Object go() { f = null; Object o = this.f; m(); return f; } }"},
		} {
			add("EsD"+typ.id+member.id, strings.ReplaceAll(placeholder.ReplaceAllString(member.text, typ.name), "HOST", "EsD"+typ.id+"Host"))
		}
	}
	for _, statement := range []struct{ id, text string }{
		{"Bus1", "EventBus\n            .TestBroker.deliver();"}, {"Bus2", "EventBus .TestBroker.deliver();"}, {"Bus3", "EventBus.TestBroker\n            .deliver();"}, {"Bus4", "EventBus. TestBroker.deliver();"},
		{"Bus5", "EventBus.TestBroker.deliver();"}, {"Bus6", "Object o = EventBus\n            .TestBroker.deliver();"}, {"Bus7", "String s = String.valueOf(EventBus .TestBroker.deliver());"}, {"Bus8", "nope(); EventBus\n .publish(1);"},
		{"Con1", "Continuation\n            .addHttpRequest(new HttpRequest());"}, {"Con2", "Object o = Continuation .addHttpRequest(new HttpRequest());"}, {"Con3", "Continuation c = new Continuation(1); c\n .addHttpRequest('x');"},
		{"Net1", "Network\n            .createExternalUserAsync(null, null, null);"}, {"Net2", "Network.createExternalUserAsync(new User(), 'a', 'b');"}, {"Url1", "URL\n            .getSalesforceBaseUrl();"}, {"Url2", "Object o = URL.getSalesforceBaseUrl().getHost();"}, {"Url3", "Object o = System .URL.getSalesforceBaseUrl();"},
		{"Sys1", "System\n            .enqueueJob(1);"}, {"Sys2", "System .Database.insert(1);"}, {"Fn1", "functions\n            .Function.get('a');"}, {"Fn2", "functions.Function\n            .get('a');"},
		{"Req1", "RestRequest r = new RestRequest(); r.headers = null; r.params = null;"}, {"Req2", "RestRequest r = new RestRequest(); r.headers = 1; Object o = r.headers + r.params;"},
		{"State1", "Continuation c = new Continuation(1); Object o = c.state + c.state;"}, {"State2", "Continuation c = new Continuation(1); Integer i = c.state * 2; Boolean b = c.state > 1 && c.state;"}, {"State3", "Continuation c = new Continuation(1); Object o = c.state + new Set<Id>();"},
		{"Order1", "nope();\n        Integer i = 'x';"}, {"Order2", "Integer i = 'x';\n        nope();"}, {"Order3", "Object a = new QueueableContext(); Integer i = 'x';"}, {"Order4", "Integer i = 'x'; Object a = new QueueableContext();"},
		{"Http1", "HttpRequest r = new HttpRequest(); r.setTimeout('x'); Object o = r.getHeader(1).length();"}, {"Http2", "Object o = new HttpResponse().getHeader(1) + 'x';"}, {"RunAs", "System.runAs(1) { nope(); }"}, {"Async", "QueueableContext c; Object o = new BatchableContext(); Object p = new Database.BatchableContext();"},
	} {
		for _, context := range contexts {
			add("EsS"+context.id+statement.id, strings.ReplaceAll(context.text, "BODY", statement.text))
		}
		around("S"+statement.id, statement.text)
		out = append(out, errorSetSource{"EsS" + "T" + statement.id, "trigger", "trigger EsST" + statement.id + " on Account (before insert) {\n        " + statement.text + "\n}\n"})
	}
	return append(out, errorSetNameCases()...)
}

// errorSetNameCases use variables, members and types named like the namespace
// of a hidden platform type, NS, with a member named like the type, MEMBER.
func errorSetNameCases() []errorSetSource {
	const get = "NS.MEMBER.get('a'); String s = NS.MEMBER.get('b').trim(); Integer n = NS.MEMBER.n;"
	var out []errorSetSource
	for _, typ := range []struct{ id, namespace, member string }{
		{"Fn", "functions", "Function"}, {"Tax", "commercetax", "TaxEngineContext"}, {"Sale", "commercepayments", "SaleNotification"},
		{"Tok", "commercepayments", "TokenizeNotification"}, {"Arc", "SF_Archive", "ArchiverAccessorResponse"},
	} {
		names := strings.NewReplacer("GET", strings.NewReplacer("NS", typ.namespace, "MEMBER", typ.member).Replace(get), "UPPER", strings.ToUpper(typ.namespace), "NS", typ.namespace, "MEMBER", typ.member)
		for _, use := range []struct{ id, text string }{
			{"Local", "static void go() { W NS = new W(); GET }"}, {"LocalCase", "static void go() { W UPPER = new W(); GET }"}, {"LocalLines", "static void go() {\n        W\n            NS\n            = new W();\n        NS\n            .MEMBER\n            .get('a');\n    }"},
			{"LocalSecond", "static void go() { W first, NS = new W(); GET }"}, {"LocalSafe", "static void go() { W NS = new W(); String s = NS?.MEMBER?.get('a'); }"}, {"LocalChain", "static void go() { W NS = new W(); System.debug(NS.MEMBER.get(NS.MEMBER.get('a')).length()); }"},
			{"LocalNested", "static void go() { W NS = new W(); if (NS != null) { while (true) { GET break; } } }"}, {"LocalClosed", "static void go() { if (true) { W NS = new W(); } NS.MEMBER.get('a'); }"}, {"LocalLater", "static void go() { NS.MEMBER.get('a'); W NS = new W(); }"},
			{"Param", "static void go(W NS) { GET }"}, {"ParamCtor", "public NAME(W NS) { GET }"}, {"ForEach", "static void go() { for (W NS : new List<W>()) { GET } }"}, {"For", "static void go() { for (W NS = new W(); NS != null; NS = null) { GET } }"},
			{"Switch", "static void go(Object o) { switch on o { when W NS { GET } } }"}, {"Catch", "public class OwnException extends Exception { public H MEMBER = new H(); }\n    static void go() { try { Integer i = 1; } catch (OwnException NS) { GET } }"},
			{"Field", "W NS = new W(); void go() { GET }"}, {"FieldThis", "W NS = new W(); void go() { this.NS.MEMBER.get('a'); GET }"}, {"FieldStatic", "static W NS = new W(); static void go() { GET }"}, {"FieldFromStatic", "W NS = new W(); static void go() { NS.MEMBER.get('a'); }"},
			{"FieldQualified", "static W NS = new W(); static void go() { NAME.NS.MEMBER.get('a'); }"}, {"FieldInitializer", "static W NS = new W(); static String s = NS.MEMBER.get('a');"}, {"FieldBlock", "static W NS = new W(); static { GET }"},
			{"FieldOuter", "static W NS = new W(); public class Nested { void go() { GET } }"}, {"FieldInherited", "public virtual class Base { public W NS = new W(); } public class Child extends Base { void go() { GET } }"},
			{"Property", "public W NS { get; set; } void go() { GET }"}, {"PropertyStatic", "static W NS { get { return new W(); } } static void go() { GET }"}, {"PropertyBody", "W NS = new W(); String p { get { return NS.MEMBER.get('a'); } set { GET } }"},
			{"InnerClass", "public class NS { public H MEMBER = new H(); } static void go() { NS x = new NS(); x.MEMBER.get('a'); }"}, {"InnerClassVar", "public class NS { public H MEMBER = new H(); } static void go() { NS NS = new NS(); GET }"},
			{"InnerEnum", "public enum NS { MEMBER } static void go() { String s = NS.MEMBER.name(); Integer i = NS.MEMBER.ordinal(); }"}, {"InnerEnumNested", "public enum NS { MEMBER } public class Nested { void go() { NS.MEMBER.name(); } }"},
			{"InnerEnumMissing", "public enum NS { MEMBER } static void go() { NS.MEMBER.nope(); }"}, {"VarMissing", "static void go(W NS) { NS.MEMBER.nope(); }"}, {"VarNoMember", "static void go(H NS) { NS.MEMBER.get('a'); }"},
			{"Type", "static void go(W NS) { NS.MEMBER f; }"}, {"Literal", "static void go(W NS) { Object o = NS.MEMBER.class; }"}, {"None", "static void go() { NS.MEMBER.get('a'); }"},
		} {
			name := "EsV" + typ.id + use.id
			text := "public class NAME {\n    public class H { public Integer n; public String get(String a) { return a; } }\n    public class W { public H MEMBER = new H(); }\n    " + use.text + "\n}\n"
			out = append(out, errorSetSource{name, "cls", strings.ReplaceAll(names.Replace(text), "NAME", name)})
		}
	}
	return out
}

// errorSetStatics declares project classes named like the namespaces whose
// static fields are named like the types.
func errorSetStatics() []errorSetSource {
	statics := func(top string, names ...string) errorSetSource {
		text := "public class " + top + " { public class Value { public Integer n; public String get(String a) { return a; } }"
		for _, name := range names {
			text += " public static Value " + name + " = new Value();"
		}
		return errorSetSource{top, "cls", text + " }"}
	}
	return []errorSetSource{statics("Functions", "Function"), statics("CommerceTax", "TaxEngineContext"), statics("SF_Archive", "ArchiverAccessorResponse"),
		statics("CommercePayments", "SaleNotification", "TokenizeNotification")}
}

// errorSetShadow declares project classes named like the namespaces.
func errorSetShadow() []errorSetSource {
	shadow := func(top, inner string) errorSetSource {
		return errorSetSource{top, "cls", "public class " + top + " { public class " + inner + " { public Integer n; } }"}
	}
	return []errorSetSource{shadow("Functions", "Function"), shadow("CommerceTax", "TaxEngineContext"), shadow("SF_Archive", "Other"),
		{"CommercePayments", "cls", "public class CommercePayments { public class SaleNotification {} public class TokenizeNotification {} }"}}
}

var errorSetHiddenType = regexp.MustCompile(`(?i)functions\.function|commercetax\.taxenginecontext|commercepayments\.(?:sale|tokenize)notification|sf_archive\.archiveraccessorresponse`)

var errorSetHiddenNested = regexp.MustCompile(`\bU\w+Host\.Hid\b|\bDatabase\.UnitOfWork\b`)

// errorSetMethod is the method in the text about a hidden return type.
var errorSetMethod = regexp.MustCompile(`for: T \w+\.\w+\(\)$`)

// errorSetWrapper lists the wrappers of a hidden type that have no row of their
// own. The source is in error before and now; the text follows the captured
// List<T>, Set<T> and Map<String,T>.
var errorSetWrapper = map[string]bool{
	"Type is not visible: Iterable<T>": true, "Type is not visible: Iterator<T>": true, "Type is not visible: Database.Batchable<T>": true,
}

// TestErrorSetsWithoutPositions compares every case with its errors before the
// change. A row of the fixture has the projects, the versions, the errors
// before, the errors now if they differ, the native rows that have the changed
// texts, and the sources. The one error that is new is List<T>.class in a
// method body (Ag11RXClsList). T is the hidden type and NAME the source.
// Sources without a row have no error, before and now.
func TestErrorSetsWithoutPositions(t *testing.T) {
	type row struct {
		errors []string
		used   bool
	}
	printing := os.Getenv("GLADE_ERROR_SETS") != ""
	want := make(map[string]*row)
	if !printing {
		read := func(name string) []string {
			body, err := os.ReadFile(filepath.Join("testdata/conformance", name))
			if err != nil {
				t.Fatal(err)
			}
			return strings.Split(strings.TrimRight(string(body), "\n"), "\n")
		}
		// The texts of the captured errors by root class, and by line of deploy.tsv.
		captured := make(map[string][]string)
		for _, line := range read("dependent_columns/org.tsv")[1:] {
			cells := strings.Split(line, "\t")
			var text string
			if err := json.Unmarshal([]byte(cells[4]), &text); err != nil {
				t.Fatal(err)
			}
			captured[cells[0]] = append(captured[cells[0]], errorSetHiddenType.ReplaceAllString(strings.ReplaceAll(text, cells[0], "NAME"), "T"))
		}
		for _, line := range read("dependent_columns/variables.tsv")[1:] {
			if cells := strings.Split(line, "\t"); cells[0] == "shadow" && cells[3] == "false" {
				captured[cells[1]] = append(captured[cells[1]], errorSetHiddenType.ReplaceAllString(strings.ReplaceAll(cells[4], cells[1], "NAME"), "T"))
			}
		}
		for i, line := range read("deployed_components/deploy.tsv") {
			if cells := strings.Split(line, "\t"); strings.HasPrefix(line, "hidden-type-references") {
				captured["deploy.tsv:"+strconv.Itoa(i+1)] = []string{errorSetMethod.ReplaceAllString(errorSetHiddenNested.ReplaceAllString(cells[7], "T"), "for: T")}
			}
		}
		// The texts for triggers and the methods they declare, without positions.
		// Native gives a method of a trigger the answer of the statements.
		// NATIVE EsT*, EsU* testdata/conformance/trigger-methods/hidden-types.tsv deploy 50.0, 62.0, 67.0, 68.0
		native := make(map[string]string)
		for _, file := range []string{"trigger-methods/compile.tsv", "trigger-methods/hidden-types.tsv"} {
			for _, line := range read(file)[1:] {
				cells := strings.Split(line, "\t")
				name := strings.TrimSuffix(cells[0], ".trigger")
				_, text, _ := strings.Cut(cells[3], " ")
				text = strings.ReplaceAll(text, name, "NAME")
				captured["trigger-methods"] = append(captured["trigger-methods"], text)
				if id, ok := strings.CutPrefix(name, "EsT"); ok {
					native[id+" "+cells[1]] = strings.Replace(text, "Trigger bodies must not", "Void method must not", 1)
				} else if id, ok := strings.CutPrefix(name, "EsU"); ok && native[id+" "+cells[1]] != text {
					t.Errorf("%s %s: native %q, statements %q", name, cells[1], text, native[id+" "+cells[1]])
				}
			}
		}
		for _, line := range read("dependent_columns/error_sets.tsv")[1:] {
			cells := strings.Split(line, "\t")
			if len(cells) != 6 || cells[2]+cells[3] == "" || (cells[3] == "") != (cells[4] == "") {
				t.Fatalf("invalid row %q", line)
			}
			var before, now, native []string
			for i, target := range []*[]string{&before, &now} {
				if cells[2+i] != "" && json.Unmarshal([]byte(cells[2+i]), target) != nil {
					t.Fatalf("invalid row %q", line)
				}
			}
			if cells[4] == "trigger-statements" {
				// Compared with the statements below.
				cells[4], native = "", append(native, now...)
			}
			for proof := range strings.FieldsSeq(cells[4]) {
				if len(captured[proof]) == 0 {
					t.Errorf("no native row %s", proof)
				}
				native = append(native, captured[proof]...)
			}
			for _, text := range now {
				if !slices.Contains(before, text) && !slices.Contains(native, errorSetMethod.ReplaceAllString(text, "for: T")) && !errorSetWrapper[text] {
					t.Errorf("%s: no native row in %s has the error %q", cells[5], cells[4], text)
				}
			}
			if cells[2] == "" && cells[3] != "" && !strings.HasPrefix(cells[5], "EsU") && (cells[4] != "Ag11RXClsList" || !slices.Equal(now, captured["Ag11RXClsList"])) {
				t.Errorf("%s: new error %q", cells[5], now)
			}
			expected := cells[2]
			if cells[3] != "" {
				expected = cells[3]
			}
			var errors []string
			if err := json.Unmarshal([]byte(expected), &errors); err != nil {
				t.Fatal(err)
			}
			for project := range strings.SplitSeq(cells[0], ",") {
				for api := range strings.SplitSeq(cells[1], ",") {
					for name := range strings.FieldsSeq(cells[5]) {
						want[project+"/"+api+"/"+name] = &row{errors: errors}
					}
				}
			}
		}
		for _, project := range []string{"plain", "shadow", "shadowns"} {
			for _, api := range []string{"50.0", "53.0", "58.0", "62.0", "63.0", "68.0"} {
				for _, source := range errorSetCases() {
					id, ok := strings.CutPrefix(source.name, "EsU")
					if !ok {
						continue
					}
					var statements, method []string
					if row := want[project+"/"+api+"/EsT"+id]; row != nil {
						for _, text := range row.errors {
							text = strings.ReplaceAll(text, `trigger "NAME"`, `method "go"`)
							statements = append(statements, strings.Replace(text, "Trigger bodies must not", "Void method must not", 1))
						}
					}
					if row := want[project+"/"+api+"/"+source.name]; row != nil {
						method = row.errors
					}
					if !slices.Equal(statements, method) {
						t.Errorf("%s/%s/%s: rows %q, statements %q", project, api, source.name, method, statements)
					}
				}
			}
		}
	}
	for _, project := range []struct {
		name, namespace string
		cases, extra    []errorSetSource
	}{{"plain", "", errorSetCases(), nil}, {"shadow", "", errorSetCases(), errorSetShadow()}, {"shadowns", "gladens", errorSetCases(), errorSetShadow()},
		{"statics", "", errorSetNameCases(), errorSetStatics()}} {
		for _, api := range []string{"50.0", "53.0", "58.0", "62.0", "63.0", "68.0"} {
			sources := slices.Concat(project.cases, project.extra)
			sets := errorSets(t, api, project.namespace, sources)
			for _, source := range sources {
				folder := "classes"
				if source.extension == "trigger" {
					folder = "triggers"
				}
				got := sets[filepath.Join("force-app/main/default", folder, source.name+"."+source.extension)]
				if printing {
					encoded, err := json.Marshal(got)
					if err != nil {
						t.Fatal(err)
					}
					if len(got) == 0 {
						encoded = nil
					}
					fmt.Printf("ERRSET\t%s\t%s\t%s\t%s\n", project.name, source.name, api, encoded)
					continue
				}
				for i, text := range got {
					got[i] = errorSetHiddenType.ReplaceAllString(strings.ReplaceAll(text, source.name, "NAME"), "T")
				}
				key := project.name + "/" + api + "/" + source.name
				var expected []string
				if row := want[key]; row != nil {
					expected, row.used = row.errors, true
				}
				if !slices.Equal(got, expected) {
					t.Errorf("%s: errors %q, want %q\n%s", key, got, expected, source.text)
				}
			}
		}
	}
	for key, row := range want {
		if !row.used {
			t.Errorf("%s: no such source", key)
		}
	}
}

var errorSetDeclaration = regexp.MustCompile(`(?i)^(?:\s|/\*(?s:.*?)\*/|//[^\n]*\n|@\w+(?:\s*\([^)]*\))?)*(?:(?:(?:public|global|private|abstract|virtual|with\s+sharing|without\s+sharing|inherited\s+sharing)\s+)*(?:class|interface|enum)\s+([a-z]\w*)\s*(?:\{|extends|implements)|trigger\s+([a-z]\w*)\s+on\s)`)

// TestErrorSetsOfRepository prints the errors of every Apex source in the
// repository's test data, to compare two commits. It needs
// GLADE_ERROR_SETS=i/n, the part of the files to read.
func TestErrorSetsOfRepository(t *testing.T) {
	part, parts, ok := strings.Cut(os.Getenv("GLADE_ERROR_SETS"), "/")
	if !ok {
		return // Nothing to print. A skip would need an entry in the CI skip policy.
	}
	index, _ := strconv.Atoi(part)
	count, err := strconv.Atoi(parts)
	if err != nil || count < 1 {
		t.Fatal("GLADE_ERROR_SETS=i/n")
	}
	repository, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	groups := make(map[string][]errorSetSource)
	var names []string
	put := func(group string, sources ...errorSetSource) {
		if len(sources) == 0 {
			return
		}
		if _, ok := groups[group]; !ok {
			names = append(names, group)
		}
		groups[group] = append(groups[group], sources...)
	}
	parse := func(text string) (errorSetSource, bool) {
		if len(text) > 200_000 {
			return errorSetSource{}, false
		}
		match := errorSetDeclaration.FindStringSubmatch(text)
		if match == nil {
			return errorSetSource{}, false
		}
		if match[2] != "" {
			return errorSetSource{match[2], "trigger", text}, true
		}
		return errorSetSource{match[1], "cls", text}, true
	}
	err = filepath.WalkDir(repository, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(repository, path)
		if err != nil || !strings.Contains(relative, "testdata") {
			return err
		}
		if strings.HasSuffix(path, "error_sets.tsv") {
			return nil
		}
		switch filepath.Ext(path) {
		case ".cls", ".trigger":
			text, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			name, _, _ := strings.Cut(filepath.Base(path), ".")
			group := filepath.Dir(relative)
			for _, folder := range []string{"/classes", "/triggers"} {
				if at := strings.LastIndex(group, folder); at >= 0 {
					group = group[:at]
				}
			}
			put(group, errorSetSource{name, filepath.Ext(path)[1:], string(text)})
		case ".json", ".jsonl", ".tsv":
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			var found []errorSetSource
			var walk func(value any)
			walk = func(value any) {
				switch value := value.(type) {
				case string:
					if source, ok := parse(value); ok {
						found = append(found, source)
					}
				case []any:
					for _, item := range value {
						walk(item)
					}
				case map[string]any:
					keys := make([]string, 0, len(value))
					for key := range value {
						keys = append(keys, key)
					}
					slices.Sort(keys)
					for _, key := range keys {
						walk(value[key])
					}
				}
			}
			if filepath.Ext(path) != ".tsv" {
				for decoder := json.NewDecoder(file); ; {
					var value any
					if decoder.Decode(&value) != nil {
						break
					}
					walk(value)
				}
			} else {
				scanner := bufio.NewScanner(file)
				scanner.Buffer(nil, 1<<26)
				for scanner.Scan() {
					for cell := range strings.SplitSeq(scanner.Text(), "\t") {
						var text string
						if json.Unmarshal([]byte(cell), &text) != nil {
							text = strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\\`, `\`).Replace(cell)
						}
						walk(text)
					}
				}
			}
			put(relative, found...)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	analyzed := 0
	for i, group := range names {
		if i%count != index {
			continue
		}
		// Sources of one name go to different projects, equal sources to one.
		var projects [][]errorSetSource
		used := make(map[string]int)
		texts := make(map[string]bool)
		for _, source := range groups[group] {
			key := strings.ToLower(source.name) + "." + source.extension
			if texts[key+source.text] {
				continue
			}
			texts[key+source.text] = true
			at := used[key]
			used[key]++
			if at == len(projects) {
				projects = append(projects, nil)
			}
			projects[at] = append(projects[at], source)
		}
		for at, sources := range projects {
			for _, api := range []string{"50.0", "62.0", "68.0"} {
				t.Run(strconv.Itoa(i)+"-"+strconv.Itoa(at)+"-"+api, func(t *testing.T) {
					sets := errorSets(t, api, "", sources)
					analyzed += len(sources)
					var files []string
					for file := range sets {
						files = append(files, file)
					}
					slices.Sort(files)
					for _, file := range files {
						data, err := json.Marshal(sets[file])
						if err != nil {
							t.Fatal(err)
						}
						fmt.Printf("ERRSET\t%s#%d\t%s\t%s\t%s\n", group, at, file, api, data)
					}
				})
			}
		}
	}
	fmt.Printf("ERRSETS\t%d groups\t%d analyzed\n", len(names), analyzed)
}
