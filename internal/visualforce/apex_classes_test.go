package visualforce

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/project"
)

func apexClassesProject(t *testing.T, sources ...string) project.Project {
	t.Helper()
	dir := t.TempDir()
	var p project.Project
	for i, source := range sources {
		path := filepath.Join(dir, fmt.Sprintf("Class%03d.cls", i))
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		p.ApexFiles = append(p.ApexFiles, path)
	}
	return p
}

// checkApexClasses compares every lookup with the declarations a parse of all
// sources gives.
func checkApexClasses(t *testing.T, p project.Project) {
	t.Helper()
	classes, others := map[string]apexast.Declaration{}, map[string]bool{}
	parser := apexast.NewParser()
	defer parser.Close()
	names := map[string]bool{"": true, "absent": true}
	for _, path := range p.ApexFiles {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range parser.ParseSource(path, string(source)).Declarations {
			name := strings.ToLower(declaration.Name)
			names[name] = true
			switch declaration.Kind {
			case apexast.DeclarationClass:
				classes[name] = declaration
			case apexast.DeclarationInterface, apexast.DeclarationEnum:
				others[name] = true
			}
		}
	}
	index, err := newApexClasses(p)
	if err != nil {
		t.Fatal(err)
	}
	for name := range names {
		got, found := index.class(name)
		want, exists := classes[name]
		if found != exists || !reflect.DeepEqual(got, want) {
			t.Fatalf("class %q: found %v, want %v\n%s", name, found, exists, sourcesOf(t, p))
		}
		if got := index.hasInterfaceOrEnum(name); got != others[name] {
			t.Fatalf("interface or enum %q: %v, want %v\n%s", name, got, others[name], sourcesOf(t, p))
		}
	}
	if index.empty() != (len(classes) == 0) {
		t.Fatalf("empty = %v for %d classes", index.empty(), len(classes))
	}
	if got := index.all(); !reflect.DeepEqual(got, classes) {
		t.Fatalf("%d classes, want %d\n%s", len(got), len(classes), sourcesOf(t, p))
	}
}

func sourcesOf(t *testing.T, p project.Project) string {
	var b strings.Builder
	for _, path := range p.ApexFiles {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%q\n", source)
	}
	return b.String()
}

func TestApexClassesMatchParseOfEverySource(t *testing.T) {
	checkApexClasses(t, project.Project{})
	checkApexClasses(t, apexClassesProject(t,
		"public class Plain { }",
		"PUBLIC WITH SHARING CLASS Upper extends Plain { public class Inner { } enum Mode { A } }",
		"public /* class Hidden */ class // class Other\n Commented /* */ implements Marker { String s = 'class Quoted {'; Type t = Plain.class; }",
		"public interface Marker { }",
		"public enum Color { RED, GREEN }",
		"@IsTest private class Later { }",
		"public class plain { public String second; }",
		"public interface Upper { }",
		"trigger T on Account (before insert) { }",
	))
	checkApexClasses(t, apexClassesProject(t, "public interface Only { }", "public enum Kind { A }"))
}

// The parser finds declarations in broken source too, under names it recovers.
// These are found all the same.
func TestApexClassesMatchParseOfBrokenSources(t *testing.T) {
	for _, source := range []string{
		"public class { }", "public class", "class", "public class 1Foo { }", "public class $Foo { }", "public class Foo$Bar { }",
		"public class Foo Bar { }", "public class Foo, Bar { }", "public class F\u00f3o { }", "public class\u00a0Foo { }", "public class Foo.Bar { }",
		"public class 'x' Foo { }", "public class Foo", "public class /* open Foo { }", "public class Foo { String s = 'open; }\nclass Bar { }",
		"public class // note\r Foo { }", "public class // note\r Foo \n Bar { }", "class class Foo { }", "enum interface Foo { }", "public x.class Foo { }",
		"public class Foo<T> { }", "}} public class Foo { }", "public class Foo { } } class Bar { }", "public class Foo { '''\nclass Baz { } ''' }",
		"public class Foo { void run() { Integer n = ; } }", "public class Foo { void run() { if ( } }", "public class Foo { void run() { } class Bar { ) } }",
	} {
		checkApexClasses(t, apexClassesProject(t, source, "public class Good { }"))
	}
}

// Whatever stands between the words of a declaration, a source that parses
// gives its names away, and does not have to be parsed for other names.
func TestApexTypeNameScanFindsEveryDeclarationOfRandomSources(t *testing.T) {
	random := rand.New(rand.NewSource(1221))
	pick := func(choices ...string) string { return choices[random.Intn(len(choices))] }
	space := func() string {
		var b strings.Builder
		for range 1 + random.Intn(2) {
			b.WriteString(pick(" ", " ", "\n", "\t", "\r\n", "/**/", "/* class Zed { */", " // enum Zed {\n", "/* it's */", " // it's\n"))
		}
		return b.String()
	}
	maybe := func(text string) string {
		if random.Intn(3) != 0 {
			return ""
		}
		return space() + text + space()
	}
	var declare func(depth int) string
	declare = func(depth int) string {
		name := pick("Foo", "bar", "Baz_1", "classy", "Enumerated", "myClass", "X")
		if pick("class", "class", "enum") == "enum" {
			return pick("enum", "ENUM") + space() + name + maybe("") + "{ A, B }"
		}
		text := maybe(pick("public", "global", "private", "public abstract", "@IsTest")) + space() + pick("class", "Class", "CLASS", "interface") + space() + name
		isClass := !strings.Contains(text, "interface")
		if isClass {
			text += maybe("extends"+space()+pick("Base", "Outer.Inner")) + maybe("implements"+space()+"One, Outer.Two")
		} else {
			text += maybe("extends" + space() + "Base")
		}
		text += maybe("") + "{"
		for isClass && random.Intn(4) != 0 {
			text += space() + pick("String s = 'class Quoted {';", "Type t = Foo.class;", "Type t = Foo . class;", "Object o = List<Foo>.class.getName();",
				"void run() { if (true) { o.Class__c = '}'; } }", "/* } class Zed { */", "// } interface\n", "String e = '\\'class ';", "Integer enumeration;")
			if depth < 2 && random.Intn(3) == 0 {
				text += space() + declare(depth+1)
			}
		}
		return text + space() + "}"
	}
	parser := apexast.NewParser()
	defer parser.Close()
	parsed := 0
	for range 10000 {
		source := declare(0)
		file := parser.ParseSource("Random.cls", source)
		if len(file.Diagnostics) != 0 {
			continue
		}
		parsed++
		names, unsure := scanApexTypeNames(source)
		if unsure || len(file.Declarations) != 1 {
			t.Fatalf("unsure %v, %d declarations: %q", unsure, len(file.Declarations), source)
		}
		if name := strings.ToLower(file.Declarations[0].Name); name == "" || !containsName(names, name) {
			t.Fatalf("%q declares %q, the scan finds only %q", source, name, names)
		}
	}
	if parsed < 5000 {
		t.Errorf("only %d of the random sources parse", parsed)
	}
}

func containsName(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}

// Ordinary source never leaves the scan unsure: every lookup would parse it.
func TestApexTypeNameScanIsSureOfOrdinarySource(t *testing.T) {
	for source, want := range map[string][]string{
		"public class Foo { }": {"foo"},
		"/** This class. An enum, an interface: 'class' */\npublic with sharing class Foo extends Bar { }":                                {"foo"},
		"public class Foo{ Type a = Bar.class; Type b = List<Foo>.class; String c = 'class'; }":                                           {"foo"},
		"public abstract class Foo implements Bar { // class of its own\n enum Mode{ A } interface Part { } class Inner extends Foo{ } }": {"foo", "of", "mode", "part", "inner"},
		"public class Foo { String t = 'it\\'s a class'; String u = '''\na 'class' here\n'''; }":                                          {"foo"},
		"public class Foo { SObject o; Object p = o.Class__c; Integer classes; }":                                                         {"foo"},
	} {
		names, unsure := scanApexTypeNames(source)
		if unsure {
			t.Errorf("unsure of %q", source)
		}
		for _, name := range want {
			if !containsName(names, name) {
				t.Errorf("%q: names %q lack %q", source, names, name)
			}
		}
	}
}

// Files are read on all processors. An unreadable file gives the error a
// reader of one file after the other meets.
func TestApexClassesReportFirstUnreadableFile(t *testing.T) {
	sources := make([]string, 40)
	for i := range sources {
		sources[i] = fmt.Sprintf("public class Class%03d { public String name%d; }", i, i)
	}
	p := apexClassesProject(t, sources...)
	previous := runtime.GOMAXPROCS(8)
	defer runtime.GOMAXPROCS(previous)
	checkApexClasses(t, p)
	for _, i := range []int{31, 7} {
		if err := os.Remove(p.ApexFiles[i]); err != nil {
			t.Fatal(err)
		}
	}
	for range 20 {
		if _, err := newApexClasses(p); err == nil || !strings.Contains(err.Error(), "Class007") {
			t.Fatalf("error %v, want the one of Class007", err)
		}
	}
}

// A project start checks every page. It parses the classes the pages name and
// leaves the others alone.
func TestPageChecksParseOnlyTheClassesTheyName(t *testing.T) {
	p := writePageNamesWorkProject(t, t.TempDir(), 40, 4)
	before := apexSourceParses.Load()
	if names, rejected := PageNamesWithDiagnostics(p, nil); len(names) != 3 || len(rejected) != 1 {
		t.Fatalf("%d names, %d rejected", len(names), len(rejected))
	}
	if parses := apexSourceParses.Load() - before; parses > 4 {
		t.Errorf("%d of 40 classes parsed for 4 pages", parses)
	}
}

// The short answer for an extension with several constructors is the one the
// overload resolution over all classes gives.
func TestOnlyStandardControllerConstructorMatchesOverloadResolution(t *testing.T) {
	const standard, set = "ApexPages.StandardController", "ApexPages.StandardSetController"
	parameters := []string{"", standard, set, "apexpages.standardcontroller", "List<Id>", "List<ApexPages.StandardController>", "Object", "Base", "String", standard + " c, String", "Map<String, String>"}
	answered := 0
	for i, first := range parameters {
		for j, second := range parameters {
			for k, third := range parameters {
				if i == j || j == k || i == k {
					continue
				}
				var body strings.Builder
				for n, parameter := range []string{first, second, third} {
					if parameter != "" {
						parameter += " p"
					}
					fmt.Fprintf(&body, "%s Extra(%s) { }\n", []string{"public", "private", "global"}[n], parameter)
				}
				classes, err := newApexClasses(apexClassesProject(t, "public class Base { }", "global class Extra extends Base {\n"+body.String()+"}"))
				if err != nil {
					t.Fatal(err)
				}
				class, ok := classes.class("extra")
				if !ok {
					t.Fatal("no class Extra")
				}
				var constructors []apexast.Declaration
				for _, member := range class.Members {
					if member.Kind == apexast.DeclarationConstructor {
						constructors = append(constructors, member)
					}
				}
				for _, argument := range []string{standard, set, "Base"} {
					only, ok := onlyStandardControllerConstructor(constructors, argument, classes)
					if !ok {
						continue
					}
					answered++
					selected, found, err := visualforceOverloadedExtensionConstructor(class, argument, classes)
					if err != nil || !found || !reflect.DeepEqual(selected.Modifiers, only.Modifiers) {
						t.Fatalf("%s for %s: %v %v %v, want %v", body.String(), argument, selected.Modifiers, found, err, only.Modifiers)
					}
				}
			}
		}
	}
	if answered < 200 {
		t.Errorf("only %d short answers", answered)
	}
}
