package apextest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// deployRow is one componentFailures row of a native deployment.
type deployRow struct {
	Class        string
	Line, Column int
	Problem      string
}

type deployCapture struct {
	classes map[string]string
	rows    map[deployRow]int
}

// readDeployCaptures reads the classes and rows of a capture directory. Every
// row is the same at each API from 50.0 to 68.0 (RUN-FACTS.txt).
func readDeployCaptures(t *testing.T, dir string) map[string]*deployCapture {
	t.Helper()
	read := func(name string) string {
		raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "conformance", dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	captures := make(map[string]*deployCapture)
	owner := make(map[string]*deployCapture)
	for _, block := range strings.Split("\n"+read("classes.txt"), "\n=== ")[1:] {
		header, source, _ := strings.Cut(block, "\n")
		set, class, ok := strings.Cut(header, " ")
		if !ok || owner[class] != nil {
			t.Fatalf("bad or repeated class header %q", header)
		}
		if captures[set] == nil {
			captures[set] = &deployCapture{classes: make(map[string]string), rows: make(map[deployRow]int)}
		}
		captures[set].classes[class] = source + "\n"
		owner[class] = captures[set]
	}
	for _, line := range strings.Split(strings.TrimSpace(read("rows.tsv")), "\n")[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 5 || owner[f[0]] == nil {
			t.Fatalf("bad row %q", line)
		}
		number := func(s string) int {
			n, err := strconv.Atoi(s)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		problem := strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\\`, `\`).Replace(f[4])
		owner[f[0]].rows[deployRow{f[0], number(f[1]), number(f[2]), problem}] = number(f[3])
	}
	return captures
}

// deployRows returns the errors a deployment of the project reports: each
// class's own errors, and one dependency error for a class that has none.
func deployRows(t *testing.T, index typesys.Index) map[deployRow]int {
	t.Helper()
	return deployRowsOf(t, index, sema.Analyze(index))
}

func deployRowsOf(t *testing.T, index typesys.Index, result sema.Result) map[deployRow]int {
	t.Helper()
	diagnostics := slices.DeleteFunc(slices.Clone(result.Diagnostics), func(d diagnostic.Diagnostic) bool { return d.Severity != diagnostic.Error })
	units := newCompileGateUnits(index)
	// The gate knows neither triggers nor classes that do not parse.
	byFile, attributed := units.attribute(slices.DeleteFunc(slices.Clone(diagnostics), func(d diagnostic.Diagnostic) bool {
		return units.classes[filepath.Clean(d.File)] == nil
	}))
	if !attributed {
		t.Fatal("an error belongs to no file")
	}
	gate := compileGate{excludedFiles: map[string]bool{}, fileEntry: map[string]int{}, classEntry: map[string]int{}, rootProblems: map[string]string{}}
	if !gate.exclude(index, units, byFile, newSourceCache()) {
		t.Fatal("dependencies did not resolve")
	}
	rows := make(map[deployRow]int)
	class := func(file string) string { return strings.TrimSuffix(filepath.Base(file), ".cls") }
	for _, d := range diagnostics {
		if entry, ok := gate.fileEntry[filepath.Clean(d.File)]; ok && gate.excluded[entry].DependsOn != "" {
			continue
		}
		row := deployRow{Class: class(d.File), Problem: nativeDiagnosticText(d)}
		if at := d.NativePosition; at != nil {
			row.Line, row.Column = at.Line, at.Column
		} else if d.Range != nil && (d.NativeLine == nil || *d.NativeLine != 0) { // native line 0: the row has no position
			row.Line, row.Column = d.Range.Start.Line, d.Range.Start.Column
		}
		rows[row]++
	}
	for _, entry := range gate.reportedExclusions(nil) {
		if entry.DependsOn != "" {
			rows[deployRow{class(entry.File), entry.Line, entry.Column, entry.Message}]++
		}
	}
	return rows
}

func compareDeployRows(t *testing.T, want, got map[deployRow]int, compared func(deployRow) bool) int {
	t.Helper()
	matched, reported := 0, 0
	keys := maps.Clone(want)
	maps.Copy(keys, got)
	for row := range keys {
		if !compared(row) {
			continue
		}
		if want[row] == got[row] {
			matched += want[row]
		} else if reported++; reported <= 20 {
			t.Errorf("%s %d:%d %q: native %d, local %d", row.Class, row.Line, row.Column, row.Problem, want[row], got[row])
		}
	}
	return matched
}

// The Developer Edition org has no ProductCatalog object and no Network object.
// The second one has Digital Experiences enabled, and so has Network.
const (
	developerOrg = `{"orgName":"capture","edition":"Developer"}`
	networksOrg  = `{"orgName":"capture","edition":"Developer","features":["Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true}}}`
)

func absentTypeUsesIndex(t *testing.T, api, definition string, classes map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), definition)
	meta := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`
	for name, source := range classes {
		if strings.HasSuffix(name, ".trigger") {
			writeFile(t, filepath.Join(root, "force-app/main/default/triggers", name), source)
			writeFile(t, filepath.Join(root, "force-app/main/default/triggers", name+"-meta.xml"), strings.ReplaceAll(meta, "ApexClass", "ApexTrigger"))
			continue
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"), meta)
	}
	return loadTestIndex(t, root)
}

// TestAbsentTypeUsesNativeConformance deploys every captured use of a type that
// does not exist and compares each error, its position and its repeats.
func TestAbsentTypeUsesNativeConformance(t *testing.T) {
	// Known gap: the parser words the reserved class name In differently
	// (native "Unexpected token 'In'."), and such a class then has no uses.
	reservedName := regexp.MustCompile(`^(DyOk|Dyx[A-Z])$`)
	// Known gap: an unknown method on a class whose file has another name.
	misnamedCall := deployRow{"DxMisU5", 1, 62, "Method does not exist or incorrect signature: void zip() from the type DxWrong"}
	// Known gaps outside this rule: an unknown nested type of a class whose own
	// supertype is absent, unknown members of platform namespaces and objects,
	// missing labels, and a class whose only error is an absent class literal.
	open := regexp.MustCompile(`(NamespaceExtends0|NamespaceImplements0|ExtendsShort|Group|Organization|Profile)\.\w|UncataloguedType|^External string|relayOpen`)
	// Known gaps: a call written "v . size()" reads v as an expression, an
	// unknown field of an indexed query is accepted, and an unknown field of a
	// saved class is reported at its receiver when every type resolves. The
	// SObject Network accepts the platform class's methods and an insert, and a
	// call result of a platform class accepts an unknown field.
	triviaGaps := []deployRow{
		{"DtBody", 8, 26, "Method does not exist or incorrect signature: void size() from the type Nope"},
		{"DtBody", 8, 21, "Variable does not exist: v"},
		{"DtNet3", 3, 54, "Variable does not exist: Nope"},
		{"DtUrl2", 2, 48, "Variable does not exist: Path"},
		{"DtUrl2", 2, 35, `method "a" references unknown field "Path" on Url`},
		{"EnK", 2, 45, "Method does not exist or incorrect signature: void getNetworkId() from the type Network"},
		{"FkPage", 5, 56, "Variable does not exist: other"},
		{"EnL", 2, 64, "DML operation Insert not allowed on List<Network>"},
	}
	// Known gaps outside this rule: each later use of a hidden type repeats
	// "Type is not visible" and has no assignment error, a rejected override
	// reports the abstract method at the position of its declaration, and a class
	// that misses the method of a nested class in an invalid file reports it itself.
	hidden := regexp.MustCompile(`^(Pin[ABCEGH][A-Z]?[a-z]\w*|GuKid|GtKid)$`)
	compared := func(row deployRow) bool {
		return !hidden.MatchString(row.Class) && !reservedName.MatchString(row.Class) && row != misnamedCall && row.Class != "Dn15" && !slices.Contains(triviaGaps, row) &&
			!(strings.HasPrefix(row.Class, "NamespacePositions") && open.MatchString(row.Problem))
	}
	captures := readDeployCaptures(t, "absent_type_uses")
	captures["d2-trivia"].classes["Hub"] = captures["d2-neigh"].classes["Hub"]
	for set, capture := range captures {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(set+"/"+api, func(t *testing.T) {
				definition := developerOrg
				if set == "d2-trivia" || set == "d2-netorg" {
					definition = networksOrg
				}
				got := deployRows(t, absentTypeUsesIndex(t, api, definition, capture.classes))
				matched := compareDeployRows(t, capture.rows, got, compared)
				t.Logf("matched %d native errors", matched)
			})
		}
	}
}

// TestAbsentPackageObjectDeploymentNativeConformance checks that a deployment
// keeps the native errors of every use of acme__Nope__c. The package acme is
// not installed, which a rejected acme.Nope in the same capture shows.
// NATIVE absent package objects testdata/conformance/absent_type_uses/rows.tsv deploy 50.0-68.0
func TestAbsentPackageObjectDeploymentNativeConformance(t *testing.T) {
	// Known gaps: DyxN has the reserved class name of the test above, and the
	// second use of a loop variable is not reported.
	gap := deployRow{"DybN", 42, 56, "Variable does not exist: v"}
	captures := readDeployCaptures(t, "absent_type_uses")
	for _, set := range []string{"d2-absent", "d2-uses"} {
		capture := captures[set]
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(set+"/"+api, func(t *testing.T) {
				index := absentTypeUsesIndex(t, api, developerOrg, capture.classes)
				deployed, _ := sema.AnalyzeDeployment(index, sema.AnalyzeOptions{Diagnostics: true})
				matched := compareDeployRows(t, capture.rows, deployRowsOf(t, index, deployed), func(row deployRow) bool {
					return strings.Contains(capture.classes[row.Class], "acme__Nope__c") && row.Class != "DyxN" && row != gap
				})
				if matched < 40 {
					t.Errorf("only %d native errors compared", matched)
				}
			})
		}
	}
}

// TestAbsentPackageMixedUsesNativeConformance deploys objects of a package that
// is not installed beside other missing types, with the Schema. prefix, in
// triggers, and in classes whose header names the package.
// NATIVE absent package objects beside missing types testdata/conformance/absent_package_objects/rows.tsv deploy 50.0-68.0
func TestAbsentPackageMixedUsesNativeConformance(t *testing.T) {
	// Known gaps outside this rule: the parser words the reserved class name In
	// differently, a switch branch on another SObject rejects the selector, and
	// a package name read as a value (acme.V) does not exist.
	// In every class, the ordinary analysis lacks these problems of declarations or
	// words them differently (d2-pkgdecl, d2-pkgmods).
	unworded := regexp.MustCompile(`^(Future methods do not support parameter type of Missing|Duplicate variable: |Type name already in use: |Unsupported parameter type )`)
	// The same for headers (d2-pkghdr, d2-pkginner, d2-pkgabs): no class, compiled
	// or not, has these problems in the ordinary analysis.
	unreported := regexp.MustCompile(`^(V.q Duplicate modifier: public|Yb. Duplicate modifier: final|W.d Duplicate modifier: |` +
		`\w+ (@Override specified .* String |Declarations can only have one scope|(final|static) is not allowed on (interfaces|enums)|Interface already implemented: )|` +
		`W.e Type name already in use: \w+\.I|(WUg|WVg|WIg|Yg11) Class \w+\.I(8|1) must implement the method: |Yg10 Only top-level |` +
		`Yh2 Class Yh2 must implement the abstract |Yk2 Method already defined: a )`)
	// The same for members (d2-pkgrest).
	unlisted := regexp.MustCompile(`^(Z.[cj] .*testMethod methods must be |Z.[ghm] \w+ methods do not support (return|parameter) type of Object$|` +
		`Z.[gh] .*webService fields |Z.i Web Service does not |Z.k Duplicate variable: |Z.l Duplicate modifier: private)`)
	gap := func(row deployRow) bool {
		if strings.HasPrefix(row.Class, "T") {
			return unworded.MatchString(row.Problem) || strings.HasPrefix(row.Problem, "@Override ") && row.Class != "TIb" && row.Class != "TVb"
		}
		if strings.HasPrefix(row.Class, "U") {
			return slices.Contains([]string{"f 5:27", "h 2:28", "i 7:15", "j 2:20", "k 1:14", "k 7:28", "l 2:30", "l 2:51"}, fmt.Sprintf("%s %d:%d", row.Class[2:], row.Line, row.Column))
		}
		if strings.HasPrefix(row.Class, "V") || strings.HasPrefix(row.Class, "W") || strings.HasPrefix(row.Class, "Y") {
			return unreported.MatchString(row.Class + " " + row.Problem)
		}
		if strings.HasPrefix(row.Class, "Z") {
			return unlisted.MatchString(row.Class + " " + row.Problem)
		}
		switch row.Class {
		case "Px10":
			return row.Line == 5
		case "Px11":
			return row.Line != 3 && row.Line != 4 && row.Column != 29
		case "Px15":
			return row.Line == 7
		case "Sg":
			return row.Line == 3
		}
		return false
	}
	for set, capture := range readDeployCaptures(t, "absent_package_objects") {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(set+"/"+api, func(t *testing.T) {
				index := absentTypeUsesIndex(t, api, developerOrg, capture.classes)
				index.CustomSchemaClosed = true // the org has no custom object
				deployed, _ := sema.AnalyzeDeployment(index, sema.AnalyzeOptions{Diagnostics: true})
				matched := compareDeployRows(t, capture.rows, deployRowsOf(t, index, deployed), func(row deployRow) bool { return !gap(row) })
				t.Logf("matched %d native errors", matched)
			})
		}
	}
}

// TestDeploymentKeepsNativeRowsOfTheAnalysis fails when the deployment drops an
// error that the ordinary analysis reports and Salesforce does too.
func TestDeploymentKeepsNativeRowsOfTheAnalysis(t *testing.T) {
	// Known losses in bodies of compiled classes, each with its captured row in
	// absent_type_uses: a dependent class, a second error of one statement.
	known := map[string]bool{
		"DxdC 4:20": true, "DxdP 4:27": true, "DxdU 4:17": true, "DybC 94:61": true, "DybU 94:58": true,
		"DybC 109:59": true, "DybU 109:53": true, "DtBody 5:12": true,
	}
	for _, dir := range []string{"absent_type_uses", "platform_value_fields", "absent_package_objects"} {
		for set, capture := range readDeployCaptures(t, dir) {
			def := developerOrg
			if set == "d2-trivia" || set == "d2-netorg" {
				def = networksOrg
			}
			for _, api := range []string{"50.0", "68.0"} {
				for _, closed := range []bool{false, true} {
					index := absentTypeUsesIndex(t, api, def, capture.classes)
					index.CustomSchemaClosed = closed
					deployed, plain := sema.AnalyzeDeployment(index, sema.AnalyzeOptions{Diagnostics: true})
					after, before := deployRowsOf(t, index, deployed), deployRowsOf(t, index, plain)
					for row, want := range capture.rows {
						if had := min(before[row], want); after[row] < had && !known[fmt.Sprintf("%s %d:%d", row.Class, row.Line, row.Column)] {
							t.Errorf("%s %s closed=%v: %s %d:%d %q: native %d, analysis %d, deployment %d", set, api, closed, row.Class, row.Line, row.Column, row.Problem, want, before[row], after[row])
						}
					}
				}
			}
		}
	}
}

// TestAbsentTypeUsesAtEachAPI deploys one captured class at every API.
// NATIVE absent type positions testdata/conformance/absent_type_uses/org.tsv:2-248 deploy 50.0-68.0
func TestAbsentTypeUsesAtEachAPI(t *testing.T) {
	const class = "DxaU"
	source := readDeployCaptures(t, "absent_type_uses")["d2-absent"].classes[class]
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "conformance", "absent_type_uses", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := make(map[string]map[deployRow]int)
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 6 || f[1] != class {
			t.Fatalf("bad row %q", line)
		}
		var at [3]int
		for i := range at {
			if at[i], err = strconv.Atoi(f[i+2]); err != nil {
				t.Fatal(err)
			}
		}
		if native[f[0]] == nil {
			native[f[0]] = make(map[deployRow]int)
		}
		native[f[0]][deployRow{class, at[0], at[1], f[5]}] = at[2]
	}
	if len(native) != 19 {
		t.Fatalf("rows for %d APIs, want 19", len(native))
	}
	for api, want := range native {
		t.Run(api, func(t *testing.T) {
			got := deployRows(t, absentTypeUsesIndex(t, api, developerOrg, map[string]string{class: source}))
			compareDeployRows(t, want, got, func(deployRow) bool { return true })
		})
	}
}

// TestPlatformValueFieldsNativeConformance reads and writes fields of platform
// value types that have none.
func TestPlatformValueFieldsNativeConformance(t *testing.T) {
	types := regexp.MustCompile(`\{ ([\w.<>, ]+) v = `)
	// Known gaps, unchanged by this rule: a compound assignment repeats its
	// error, a call on the value or its field, a field behind "this.", DML on a
	// value, the second use inside a branch, and a call that returns a Network.
	open := regexp.MustCompile(`\+=|\.zip\(|\.get\(|this\.f|insert v|update v|new Network\(Name|Schema\.Network|if \(v`)
	captures := readDeployCaptures(t, "platform_value_fields")
	// A type is fieldless when Salesforce rejects every name it was asked for.
	read := regexp.MustCompile(`Object o = v\.(\w+); \}$`)
	fieldless := make(map[string]bool)
	for class, source := range captures["d2-plat"].classes {
		lines := strings.Split(source, "\n")
		name := types.FindStringSubmatch(lines[1])[1]
		fieldless[name] = true
		for i, line := range lines {
			if match := read.FindStringSubmatch(line); match != nil {
				at := strings.LastIndex(line, "v.") + 3
				if captures["d2-plat"].rows[deployRow{class, i + 1, at, "Variable does not exist: " + match[1]}] == 0 {
					fieldless[name] = false
				}
			}
		}
	}
	for set, capture := range captures {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			t.Run(set+"/"+api, func(t *testing.T) {
				got := deployRows(t, absentTypeUsesIndex(t, api, developerOrg, capture.classes))
				matched := compareDeployRows(t, capture.rows, got, func(row deployRow) bool {
					if row.Line == 0 {
						return false
					}
					lines := strings.Split(capture.classes[row.Class], "\n")
					line, name := lines[row.Line-1], ""
					if match := types.FindStringSubmatch(line); match != nil {
						name = match[1]
					} else if match := types.FindStringSubmatch(lines[1]); match != nil {
						name = match[1] // the receiver is a field, parameter or call of the class's type
					}
					if name == "Network" && strings.Contains(line, "mk()") {
						return false
					}
					return fieldless[name] && !open.MatchString(line)
				})
				if matched < 40 {
					t.Errorf("only %d native errors compared", matched)
				}
				t.Logf("matched %d native errors", matched)
			})
		}
	}
}

// Each project deploys (its own capture has the row). An unresolved field in
// every class must add its own error and nothing else.
func TestAbsentTypeLeavesValidUsesAlone(t *testing.T) {
	fixtures := filepath.Join("testdata", "conformance")
	for _, project := range []string{
		"qualified_receivers/project", "qualified_page_reference/project", "standard_user_default_load_dml/project",
		"case159_shadow/project", "load_defaults_formula_text/project", "class_literal_prefix/project", "address_location_review/project",
	} {
		t.Run(project, func(t *testing.T) {
			var want, got map[string]int
			for _, broken := range []bool{false, true} {
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(filepath.Join(fixtures, project))); err != nil {
					t.Fatal(err)
				}
				classes := 0
				err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
					if err != nil || !strings.HasSuffix(path, ".cls") {
						return err
					}
					raw, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					source := string(raw)
					brace := strings.IndexByte(source, '{')
					if !broken || brace < 0 {
						return nil
					}
					classes++
					return os.WriteFile(path, []byte(source[:brace+1]+" Nope absentField;"+source[brace+1:]), 0o644)
				})
				if err != nil {
					t.Fatal(err)
				}
				rows := absentErrorTexts(loadTestIndex(t, root))
				if !broken {
					want = rows
					continue
				}
				if classes == 0 || rows["Invalid type: Nope"] != classes {
					t.Fatalf("Invalid type: Nope reported %d times for %d classes", rows["Invalid type: Nope"], classes)
				}
				delete(rows, "Invalid type: Nope")
				got = rows
			}
			if !maps.Equal(got, want) {
				t.Errorf("errors changed from %v to %v", want, got)
			}
		})
	}
}

// Broken.Item declares an absent type. Fine spells item but never uses it.
func TestAbsentTypeNameAloneRejectsNothing(t *testing.T) {
	const own = "public class Own { public class Adapter {} public static String value() { return 'x'; } }"
	for _, expr := range []string{
		"Own.Adapter.value()", "Own.Unknown.class", "Schema.Account.fields.Name.getDescribe()",
		"Schema.AccountShare.RowCause.Manual", "Schema.Account.SObjectType", "item.length()",
	} {
		for _, field := range []string{"", "Nope g; "} {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			dir := filepath.Join(root, "force-app", "main", "default", "classes")
			writeFile(t, filepath.Join(dir, "Broken.cls"), "public class Broken { public class Item { public Nope f; } }")
			writeFile(t, filepath.Join(dir, "Own.cls"), own)
			writeFile(t, filepath.Join(dir, "Fine.cls"), "public class Fine { "+field+"static Object m(String item) { return "+expr+"; } }")
			want := map[string]int{"Invalid type: Nope": 1}
			if field != "" {
				want["Invalid type: Nope"]++
			}
			if got := absentErrorTexts(loadTestIndex(t, root)); !maps.Equal(got, want) {
				t.Errorf("%s with %q: errors %v, want %v", expr, field, got, want)
			}
		}
	}
}

func absentErrorTexts(index typesys.Index) map[string]int {
	rows := make(map[string]int)
	for _, d := range append(slices.Clone(index.Diagnostics), sema.Analyze(index).Diagnostics...) {
		if d.Severity == diagnostic.Error {
			rows[nativeDiagnosticText(d)]++
		}
	}
	return rows
}
