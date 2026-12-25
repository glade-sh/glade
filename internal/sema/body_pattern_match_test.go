package sema

import (
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// checkPatternMatches compares every matcher that is not behind a prefilter
// with its pattern.
func checkPatternMatches(t *testing.T, text string) {
	t.Helper()
	differs := func(name string, got, want any) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s of %q:\n got %v\nwant %v", name, text, got, want)
		}
	}
	if !semaOddFold(text) {
		differs("first local declaration", semaFirstLocalDecl(text), localDeclPattern.FindStringSubmatchIndex(text))
		differs("bindings", semaBindingDeclarations(text, true), semaBindingDeclaration.FindAllStringSubmatchIndex(text, -1))
		differs("bindings without a space", semaBindingDeclarations(text, false), semaCompactGenericBindingDeclaration.FindAllStringSubmatchIndex(text, -1))
	}
	var names []string
	semaEachTypeIdentifier(text, func(name string) { names = append(names, name) })
	differs("type identifiers", names, typeIdentifierPattern.FindAllString(text, -1))
	differs("simple identifier", semaSimpleIdentifier(text), simpleIdentifierPattern.MatchString(text))
	differs("type reference", semaTypeReference(text), typeReferencePattern.MatchString(text))
	differs("integer", semaIntLiteral(text), intLiteralPattern.MatchString(text))
	differs("decimal", semaDecimalLiteral(text), decimalLiteralPattern.MatchString(text))
	differs("new expression", semaNewExpr(text), newExprPattern.FindStringSubmatch(text))
	lower := normalizeNameUncached(text)
	differs("collection", isCollectionType(text), lower == "list" || lower == "set" || lower == "map")
}

func TestBodyPatternMatchers(t *testing.T) {
	for _, text := range []string{
		"", "-", "-1", "--1", "12", "1.", ".5", ".", "-.", "1.2.3", "1a", "_a", "a1", "a b", "a.b", "a..b", "a.1b", ".a", "a.",
		"List", " map ", "SET", "L\u0130ST", "\u212ay", "Lists",
		"List<String>", "List < String >", "List<String> [ ] []", "Map<Id, List<A.B>>", "List<>", "List<a", "a[]", "a[1]", "a<b>c", "a<b>[]>", "List<List<x>[]>",
		"new A()", "NEW a.b<c>(1, 2)", "new A{1, 2}", "new  A[] {}", "newer()", "new A(b())", "renew A()", "new\n\tList<Integer>()",
		"Integer a = 1;", "\n\n  Integer a, b;", "final Integer a;", "final a = 1;", "FINAL  transient x;", "transient\nMap<A, B>\nc =", "a <b> c;", "List<a> b> c;",
		"static x", "public static x = 1", "@A x", "@Ab\nx(", "@A(b = 'c') static List<B>c", "@a@b(c)Final A . b [] c", "(A a,B<C>b, final A.b<C>[]d)", "a<>b>c", "a<b", "a<b;c>d", "a. b", "a. 1 b", "\n\n(a b", "a b\nc d;\n e",
		"return a;", "Integer\n[ ] x;", "{ A.B c = d; } E f;", ";;a b;", "a b c;", "a b\n;", "final\n", "1 a b;", "a.b.c d=",
	} {
		checkPatternMatches(t, text)
	}
	random := rand.New(rand.NewSource(20261224))
	for _, tokens := range [][]string{
		strings.Split("a b A1 _x . . < > , [ ] ( ) { } ; = : | - 1 23 ' final FINAL transient return new for catch class List Map \u017f \u212a \u00e9 \xff", " "),
		strings.Split("a . < > [ ] ; = 1", " "),
		strings.Split("a Bc . < > [] ( ) { ; , @ @d static PUBLIC final", " "),
	} {
		tokens = append(tokens, " ", " ", " ", "\n", "\n", "\t", "\r\n", "\f", "\v")
		cases := bodyPatternPrefilterCases()
		var text strings.Builder
		for range 60000 {
			text.Reset()
			for range random.Intn(14) {
				text.WriteString(tokens[random.Intn(len(tokens))])
			}
			checkPatternMatches(t, text.String())
			checkBodyPatternPrefilters(t, cases, text.String())
		}
	}
}

// Every line and every statement of the Apex fixtures of the repository.
func TestBodyPatternMatchersOnFixtures(t *testing.T) {
	cases := bodyPatternPrefilterCases()
	files := 0
	for _, root := range []string{"testdata", filepath.Join("..", "..", "testdata")} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !(strings.HasSuffix(path, ".cls") || strings.HasSuffix(path, ".trigger")) {
				return err
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files++
			source := string(content)
			checkBodyPatternPrefilters(t, cases, source)
			checkPatternMatches(t, source)
			for _, part := range strings.FieldsFunc(source, func(r rune) bool { return r == ';' || r == '{' || r == '}' }) {
				checkPatternMatches(t, part)
				checkPatternMatches(t, strings.TrimSpace(part))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files == 0 {
		t.Fatal("no Apex fixtures found")
	}
}
