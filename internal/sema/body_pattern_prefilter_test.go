package sema

import (
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

type bodyPatternPrefilterCase struct {
	name      string
	filtered  func(string) [][]int
	reference func(string) [][]int
}

func bodyPatternPrefilterCases() []bodyPatternPrefilterCase {
	submatches := func(pattern *regexp.Regexp) func(string) [][]int {
		return func(text string) [][]int { return pattern.FindAllStringSubmatchIndex(text, -1) }
	}
	fallback := func(pattern *regexp.Regexp) func(string) [][]int {
		return func(text string) [][]int { return semaFallbackLocalDeclMatches(pattern, text) }
	}
	return []bodyPatternPrefilterCase{
		{"enhancedFor", semaEnhancedForLocalMatches, submatches(enhancedForLocalPattern)},
		{"forHeaderSubmatches", semaForHeaderSubmatches, submatches(forHeaderPattern)},
		{"forHeader", semaForHeaderMatches, func(text string) [][]int { return forHeaderPattern.FindAllStringIndex(text, -1) }},
		{"catch", semaCatchLocalMatches, submatches(catchLocalPattern)},
		{"assignment", semaAssignmentMatches, submatches(assignmentPattern)},
		{"dottedAssignment", semaDottedAssignmentMatches, submatches(dottedAssignmentPattern)},
		{"call", semaCallMatches, submatches(callPattern)},
		{"constructor", semaConstructorMatches, submatches(constructorPattern)},
		{"return", semaReturnMatches, submatches(returnPattern)},
		{"parameterizedClass", semaParameterizedClassMemberAccessMatches, submatches(parameterizedClassMemberAccessPattern)},
		{"lineLocalDecl", fallback(lineLocalDeclPattern), submatches(lineLocalDeclPattern)},
		{"wrappedLocalDecl", fallback(wrappedLocalDeclPattern), submatches(wrappedLocalDeclPattern)},
		{"noSpaceGenericLocalDecl", fallback(noSpaceGenericLocalDeclPattern), submatches(noSpaceGenericLocalDeclPattern)},
	}
}

func checkBodyPatternPrefilters(t *testing.T, cases []bodyPatternPrefilterCase, text string) {
	t.Helper()
	for _, c := range cases {
		got, want := c.filtered(text), c.reference(text)
		if !reflect.DeepEqual(got, want) || (got == nil) != (want == nil) {
			t.Fatalf("%s prefilter changed the matches for %q:\n got %v\nwant %v", c.name, text, got, want)
		}
	}
}

func TestBodyPatternPrefilterHandWritten(t *testing.T) {
	cases := bodyPatternPrefilterCases()
	for _, text := range []string{
		"",
		";",
		"return value + 1;",
		"RETURN value;",
		"Return\n(a);",
		"return;",
		"return 'label'",
		"for (Account a : accounts) { total += 1; }",
		"FOR(Account a:accounts){}",
		"fOr (Integer i = 0; i < 3; i++) { x = i; }",
		"for each : thing",
		"try { run(); } catch (Exception e) { throw e; }",
		"try { run(); } CATCH(DmlException | QueryException e){}",
		"catch Exception e",
		"Integer x = 1;",
		"x =1;",
		"x = 1; y.z = 2; a.b =3;",
		"a.b == c; a.b => d;",
		"record.Name = 'x';",
		"record.Name\t= 'x';",
		"call();",
		"System.debug(a.b.c(1));",
		"no call here",
		"Account a = new Account(Name = 'x');",
		"NEW Map<String, List<Integer>>();",
		"news(1); renew (2);",
		"List<String> names = new List<String>();",
		"List<String>names = null;",
		"Integer[]values;",
		"Integer[] values;",
		"Map<Id, Account>\n    byId = load();",
		"Account\r\n  a = null;",
		"final String s = 'a';",
		"Type t = List<String>.class.getName();",
		"Type t = List < String > . CLASS . getName();",
		"Type t = List<String>.class;",
		"a < b; c > d; e.f;",
		// Non-ASCII case folds of k and s, and bytes that differ from keyword
		// letters only in bit 0x20.
		"\u017feturn x; cat\u017fh (E e) {} cla\u017f\u017f.x; \u212a = 1;",
		"List<String>.cla\u017f\u017f.x",
		"FOR\x00(\x40 : b) nEW\x7f(",
		"\xff\xfe for (\xc3\x28 a : b) {}",
		"f\u00f6r (A a : b) {} r\u00e9turn x;",
	} {
		checkBodyPatternPrefilters(t, cases, text)
	}
}

func TestBodyPatternPrefilterGenerated(t *testing.T) {
	cases := bodyPatternPrefilterCases()
	tokens := []string{
		"for", "FOR", "For", "catch", "Catch", "new", "NEW", "return", "Return", "final", "transient", "class", "CLASS",
		"Integer", "String", "List", "Map", "Account", "a", "b", "value", "x1", "_y",
		"(", ")", "{", "}", "<", ">", "[", "]", ";", ":", ",", ".", "=", "==", "=>", "+", "|", "'", "\"", "//", "/*", "*/",
		" ", " ", "\t", "\n", "\r\n", "\u017f", "\u212a", "\u00e9",
	}
	random := rand.New(rand.NewSource(20261130))
	var text strings.Builder
	for range 20000 {
		text.Reset()
		for range random.Intn(24) {
			text.WriteString(tokens[random.Intn(len(tokens))])
		}
		checkBodyPatternPrefilters(t, cases, text.String())
	}
}

// TestBodyPatternPrefilterFixtureSources runs every helper over the Apex
// fixtures in this package, whole and split into brace-delimited fragments
// that approximate method bodies.
func TestBodyPatternPrefilterFixtureSources(t *testing.T) {
	cases := bodyPatternPrefilterCases()
	files := 0
	err := filepath.WalkDir("testdata", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !(strings.HasSuffix(path, ".cls") || strings.HasSuffix(path, ".trigger") || strings.HasSuffix(path, ".apex")) {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		source := string(content)
		checkBodyPatternPrefilters(t, cases, source)
		checkBodyPatternPrefilters(t, cases, sourceSyntaxCodeText(source))
		for _, fragment := range strings.FieldsFunc(source, func(r rune) bool { return r == '{' || r == '}' }) {
			checkBodyPatternPrefilters(t, cases, fragment)
		}
		for _, line := range strings.Split(source, "\n") {
			checkBodyPatternPrefilters(t, cases, line)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("no Apex fixtures found")
	}
}

// TestBodyPatternPrefilterKeywordFolds checks that every keyword used as a
// case-insensitive prefilter folds only between its two ASCII spellings, so an
// ASCII scan cannot miss text the pattern would match.
func TestBodyPatternPrefilterKeywordFolds(t *testing.T) {
	for _, keyword := range []string{"for", "catch", "new", "return"} {
		for _, letter := range keyword {
			orbit := []rune{letter}
			for r := unicode.SimpleFold(letter); r != letter; r = unicode.SimpleFold(r) {
				orbit = append(orbit, r)
			}
			if len(orbit) != 2 || orbit[1] != unicode.ToUpper(letter) || orbit[1] >= 0x80 {
				t.Fatalf("keyword %q letter %q has case folds %q; it cannot be used as an ASCII prefilter", keyword, letter, orbit)
			}
		}
		for _, spelling := range []string{keyword, strings.ToUpper(keyword), strings.ToUpper(keyword[:1]) + keyword[1:]} {
			if !semaContainsFoldASCII("x "+spelling+" y", keyword) {
				t.Fatalf("semaContainsFoldASCII missed %q", spelling)
			}
		}
		if semaContainsFoldASCII(keyword[:len(keyword)-1], keyword) {
			t.Fatalf("semaContainsFoldASCII matched a truncated %q", keyword)
		}
	}
	// Control: the letters excluded from keyword prefilters do have such folds.
	if !regexp.MustCompile(`(?i)class`).MatchString("cla\u017f\u017f") || !regexp.MustCompile(`(?i)k`).MatchString("\u212a") {
		t.Fatal("expected regexp case folding to match the long s and the Kelvin sign")
	}
}

// TestCollectBodyScopesScannedLocalDeclsMatchesRescan checks that passing the
// declaration scan through gives the same scopes and diagnostics as letting
// the collector scan the body itself, including when the scan finds nothing.
func TestCollectBodyScopesScannedLocalDeclsMatchesRescan(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "ScanShapes.cls")
	writeSemaFile(t, path, `public class ScanShapes {
    public static Integer noLocals(Integer value) { return value + 1; }
    public static String literal() { return 'label'; }
    public static void empty() {}
    public static Integer classicFor() { Integer total = 0; for (Integer i = 0; i < 3; i++) { total += i; } return total; }
    public static void enhancedFor() { List<String> names = new List<String>(); for (String name : names) { System.debug(name); } }
    public static void caught() { try { Integer a = 1; } catch (Exception e) { String b = e.getMessage(); } }
    public static void unknownAndDuplicate() { Missing__x thing = null; Integer thing = 2; }
}`)
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: []string{path}}, schema.Schema{})
	a := NewAnalyzer()
	a.prepareAnalysisContext(index, AnalyzeOptions{})
	a.prepareAnalysisModel(index)
	model := buildSemaTypeMemberView(index)
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	checked, withoutDeclarations := 0, 0
	for _, typ := range index.Types {
		typeModel := semaModelWithCurrentType(model, typ)
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationMethod {
				continue
			}
			body, offset, ok := semaBodyFromRange(string(source), member.BodyRange)
			if !ok {
				t.Fatalf("missing body for %s", member.Name)
			}
			member = semaNormalizeMemberTypes(typeModel, typ.Name, semaCloneMemberSymbol(member))
			scanned := findSemaLocalDeclMatches(body)
			if scanned == nil {
				withoutDeclarations++
			}
			gotScopes, gotDiagnostics := a.collectBodyScopesWithScannedLocalDecls(typ, member, body, offset, string(source), semaBodyBaseScope(typ, member, typeModel), typeModel, scanned)
			wantScopes, wantDiagnostics := a.collectBodyScopes(typ, member, body, offset, string(source), semaBodyBaseScope(typ, member, typeModel), typeModel)
			if !reflect.DeepEqual(gotScopes.locals, wantScopes.locals) {
				t.Fatalf("%s locals differ:\n got %#v\nwant %#v", member.Name, gotScopes.locals, wantScopes.locals)
			}
			if !reflect.DeepEqual(gotDiagnostics, wantDiagnostics) {
				t.Fatalf("%s diagnostics differ:\n got %#v\nwant %#v", member.Name, gotDiagnostics, wantDiagnostics)
			}
			checked++
		}
	}
	if checked != 7 || withoutDeclarations == 0 {
		t.Fatalf("checked %d bodies, %d without declarations", checked, withoutDeclarations)
	}
}
