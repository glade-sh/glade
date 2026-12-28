package apexast

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// Class and statement projections must have the same coordinates as the
// original file, even with escaped quotes, comments, CRLF and multibyte text.
func TestTriggerMemberRanges(t *testing.T) {
	source := strings.ReplaceAll(`/* } */ trigger Colors on Contact (after update) {
 String s='Ω \' class Faux { }';
 if (s!=null) { System.debug(s); }
 @TestVisible public with sharing class Brush {
    String text() { return '}'; }
 }
 enum Shade { LIGHT, DARK }
 interface Paint { void use(); }
 public Map<String,List<Brush>> brushes {
   get { return brushes; }
   private set { brushes = value; }
 }
 void helper() { System.debug(Brush.class); }
 System.debug(Shade.DARK);
}`, "\n", "\r\n")
	const path = "Colors.trigger"
	parts := TriggerMembers(path, source)
	statements, projection, decls := parts.Statements, parts.MemberSource, parts.Members
	if len(decls) != 4 || len(statements) != len(source) || len(projection) != len(source) {
		t.Fatalf("declarations: %+v", decls)
	}
	for i, b := range []byte(source) {
		if (b == '\r' || b == '\n') && (statements[i] != b || projection[i] != b) {
			t.Fatalf("line ending moved at %d", i)
		}
	}
	for i, want := range []string{"Brush", "Shade", "Paint", "brushes"} {
		d := decls[i]
		a, b := d.Range.Start.Offset, d.Range.End.Offset
		if d.Name != want || source[a:b] != projection[a:b] || !strings.Contains(source[a:b], want) {
			t.Errorf("range: %+v", d)
		}
	}
	if !strings.Contains(statements, "class Faux") || !strings.Contains(statements, "System.debug(Shade.DARK)") || strings.Contains(statements, "return brushes") || !strings.Contains(statements, "void helper()") {
		t.Fatal(statements)
	}
	if file := ParseSource(path, source); len(file.Diagnostics) != 0 {
		t.Fatal(file.Diagnostics)
	}
}

func TestTriggerMembersKeepNonDeclarations(t *testing.T) {
	for _, body := range []string{
		"if(true){ class Nested { } }",
		"void f(){ String p {get;set;} }",
		"System.debug('class Fiction { }'); // class Fake { }",
		"List<Integer> nums = new List<Integer>{1,2};",
		"class Broken { public void f( }",
		"if (true) { String text = 'get;'; }",
	} {
		source := "trigger Lines on Contact (before insert) {\n" + body + "\n}"
		if got := TriggerMembers("Lines.trigger", source); got.Statements != source || got.MemberSource != "" || len(got.Members) != 0 {
			t.Errorf("masked %s", body)
		}
	}
}

func TestTriggerDeclarationsUseParserTokens(t *testing.T) {
	for _, lineEnd := range []string{"\n", "\r\n"} {
		source := strings.ReplaceAll(`trigger Words on Contact (after insert) {
    String s = '''
'; static class Faux {} '
'; String hidden { get; set; } '
''';
    /* } class Comment {} */ String q = '\' ; class Escaped {}';
    // class NotHere {}
    class RealBox { String text() { return s; } }
}`, "\n", lineEnd)
		parts := TriggerMembers("Words.trigger", source)
		if len(parts.Members) != 1 || parts.Members[0].Name != "RealBox" ||
			!strings.HasPrefix(parts.Statements, source[:strings.Index(source, "class RealBox")]) {
			t.Errorf("members %v, statements %s", parts.Members, parts.Statements)
		}
	}
}

func TestParsedTriggerKeepsDeclarationsBySource(t *testing.T) {
	const path = "Names.trigger"
	const source = "trigger Names on Contact (before insert) { class First {} }"
	projections := 0
	previous := SetSourceObserver(func(text string) {
		if strings.HasPrefix(text, "class ") {
			projections++
		}
	})
	defer SetSourceObserver(previous)
	parsed := ParseSource(path, source).TriggerSource()
	if !parsed.HasMembers() {
		t.Fatal("missing trigger declaration")
	}
	parsed.Parts(path, source).Members[0].Name = "edited"
	if again := parsed.Parts(path, source); again.Members[0].Name != "First" || projections != 1 {
		t.Fatalf("second read: %v, %d projections", again.Members, projections)
	}
	changed := strings.Replace(source, "First", "Second", 1)
	if next := parsed.Parts(path, changed); len(next.Members) != 1 || next.Members[0].Name != "Second" || projections != 2 {
		t.Fatalf("changed: %v, %d projections", next.Members, projections)
	}
}

func TestTriggerSourceOwnsDiagnosticPositions(t *testing.T) {
	source := &TriggerSource{parts: TriggerParts{Diagnostics: []diagnostic.Diagnostic{{
		Range: &diagnostic.Range{Start: diagnostic.Position{Offset: 5}},
	}}}}
	source.Parts("T.trigger", "").Diagnostics[0].Range.Start.Offset = 7
	if got := source.Parts("T.trigger", "").Diagnostics[0].Range.Start.Offset; got != 5 {
		t.Errorf("diagnostic offset changed to %d", got)
	}
}
