package debuglog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestBuildEditorAnalysisFoldsNestedMethods(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|EXECUTION_STARTED",
		"00:00:00.002 (2000000)|CODE_UNIT_STARTED|[EXTERNAL]|ns.TestProcessor.run",
		"00:00:00.003 (3000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.004 (4000000)|METHOD_ENTRY|[10]|01p000000000001|ns.TestProcessor.fail()",
		"00:00:00.005 (5000000)|METHOD_EXIT|[10]|ns.TestProcessor.fail()",
		"00:00:00.006 (6000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"00:00:00.007 (7000000)|CODE_UNIT_FINISHED|ns.TestProcessor.run",
		"00:00:00.008 (8000000)|EXECUTION_FINISHED",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())

	if fold := findEditorFold(analysis, "codeUnit"); fold.Range.StartLine != 1 || fold.Range.EndLine != 6 {
		t.Fatalf("codeUnit fold = %#v, want lines 1-6", fold)
	}
	if fold := findEditorFoldByText(analysis, "method", "fail"); fold.Range.StartLine != 3 || fold.Range.EndLine != 4 || fold.Depth != 2 {
		t.Fatalf("nested method fold = %#v, want lines 3-4 depth 2", fold)
	}
	if symbol := findEditorSymbol(analysis.Symbols, "TestProcessor.run"); symbol.Name == "" || len(symbol.Children) == 0 {
		t.Fatalf("run symbol = %#v, want children", symbol)
	}
}

func TestBuildEditorAnalysisUsesDocumentLinesForFoldsAfterHeader(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"64.0 APEX_CODE,FINEST;APEX_PROFILING,FINE;DB,FINE;SYSTEM,DEBUG",
		"00:00:00.001 (1000000)|CODE_UNIT_STARTED|[EXTERNAL]|ns.TestProcessor.run",
		"00:00:00.002 (2000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.003 (3000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"00:00:00.004 (4000000)|CODE_UNIT_FINISHED|ns.TestProcessor.run",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())

	if fold := findEditorFold(analysis, "codeUnit"); fold.Range.StartLine != 1 || fold.Range.EndLine != 4 {
		t.Fatalf("codeUnit fold = %#v, want document lines 1-4", fold)
	}
	if frame := findReplayFrame(analysis, 0); frame.Range.StartLine != 1 || frame.EntryIndex != 0 {
		t.Fatalf("replay frame = %#v, want range line 1 and entry index 0", frame)
	}
}

func TestBuildEditorAnalysisLinksMethodEntriesToSource(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	raw := "00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()"
	log := mustParseEditorLog(t, raw+"\n")

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	link := findEditorLink(analysis, "method")

	if !strings.HasSuffix(link.Target.File, filepath.Join("classes", "TestProcessor.cls")) {
		t.Fatalf("method target = %#v, want TestProcessor.cls", link.Target)
	}
	if link.Target.Line != 2 {
		t.Fatalf("method line = %d, want 2", link.Target.Line)
	}
	wantStart := strings.Index(raw, "ns.TestProcessor.run()")
	if link.Range.StartColumn != wantStart || link.Range.EndColumn != wantStart+len("ns.TestProcessor.run()") {
		t.Fatalf("method link range = %#v, want symbol columns %d-%d", link.Range, wantStart, wantStart+len("ns.TestProcessor.run()"))
	}
}

func TestEditorMethodLinkPrefersExactNamespaceOverNestedTypeAlias(t *testing.T) {
	member := typesys.MemberSymbol{
		Kind: apexast.DeclarationMethod,
		Name: "label",
		Range: diagnostic.Range{
			Start: diagnostic.Position{Line: 2},
			End:   diagnostic.Position{Line: 2},
		},
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{
		{Namespace: "pkg", Name: "Outer.Nested", File: "pkg/Outer.cls", Members: []typesys.MemberSymbol{member}},
		{Namespace: "Outer", Name: "Nested", File: "Outer/Nested.cls", Members: []typesys.MemberSymbol{member}},
	}}
	for _, tc := range []struct{ symbol, file string }{
		{"Outer.Nested.label()", "Outer/Nested.cls"},
		{"pkg.Outer.Nested.label()", "pkg/Outer.cls"},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			log := mustParseEditorLog(t, "00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|"+tc.symbol+"\n")
			analysis := BuildEditorAnalysis(log, index, testEditorOptions())
			if got := findEditorLink(analysis, "method").Target.File; got != tc.file {
				t.Errorf("method link target = %q, want %q", got, tc.file)
			}
			if got := analysis.Entries[0].Source.File; got != tc.file {
				t.Errorf("entry source = %q, want %q", got, tc.file)
			}
		})
	}
}

func TestBuildEditorAnalysisLinksImplicitDefaultConstructorToClass(t *testing.T) {
	root := t.TempDir()
	retrieverFile := filepath.Join(root, "ParentAffiliationRetriever.cls")
	couponFile := filepath.Join(root, "CouponManager.cls")
	if err := os.WriteFile(retrieverFile, []byte("public virtual class ParentAffiliationRetriever {\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(couponFile, []byte("public abstract class CouponManager {\n    protected CouponManager() { }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{
		{
			Kind:      apexast.DeclarationClass,
			Name:      "ParentAffiliationRetriever",
			Namespace: "pkg",
			File:      retrieverFile,
			Range: diagnostic.Range{
				Start: diagnostic.Position{Line: 6},
				End:   diagnostic.Position{Line: 20},
			},
		},
		{
			Kind:      apexast.DeclarationClass,
			Name:      "CouponManager",
			Namespace: "pkg",
			File:      couponFile,
			Range: diagnostic.Range{
				Start: diagnostic.Position{Line: 1},
				End:   diagnostic.Position{Line: 8},
			},
			Members: []typesys.MemberSymbol{{
				Kind: apexast.DeclarationConstructor,
				Name: "CouponManager",
				Range: diagnostic.Range{
					Start: diagnostic.Position{Line: 6},
					End:   diagnostic.Position{Line: 6},
				},
			}},
		},
	}}
	log := mustParseEditorLog(t, "00:00:00.001 (1000000)|METHOD_ENTRY|[6]|01p000000000001|pkg.ParentAffiliationRetriever.ParentAffiliationRetriever()\n")

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	link := findEditorLink(analysis, "method")

	if link.Target.File != retrieverFile {
		t.Fatalf("method target = %#v, want %s", link.Target, retrieverFile)
	}
	if analysis.Entries[0].Source.File != retrieverFile {
		t.Fatalf("method entry source = %#v, want %s", analysis.Entries[0].Source, retrieverFile)
	}
	if link.Target.Line != 6 {
		t.Fatalf("method line = %d, want 6", link.Target.Line)
	}
	wantStart := strings.Index(log.Entries[0].Raw, "pkg.ParentAffiliationRetriever.ParentAffiliationRetriever()")
	if link.Range.StartColumn != wantStart || link.Range.EndColumn != wantStart+len("pkg.ParentAffiliationRetriever.ParentAffiliationRetriever()") {
		t.Fatalf("method link range = %#v, want symbol columns %d-%d", link.Range, wantStart, wantStart+len("pkg.ParentAffiliationRetriever.ParentAffiliationRetriever()"))
	}
	if strings.Contains(strings.ToLower(link.Target.File), "couponmanager") {
		t.Fatalf("method target should not fall back to same-line CouponManager: %#v", link.Target)
	}
}

func TestBuildEditorAnalysisLinksConstructorEntryClassSymbolToClass(t *testing.T) {
	root := t.TempDir()
	retrieverFile := filepath.Join(root, "ParentAffiliationRetriever.cls")
	callerFile := filepath.Join(root, "OnePaymentUi.cls")
	if err := os.WriteFile(retrieverFile, []byte("public virtual class ParentAffiliationRetriever {\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(callerFile, []byte("public class OnePaymentUi {\n    static void build() { Object o = new ParentAffiliationRetriever(); }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{
		{
			Kind:      apexast.DeclarationClass,
			Name:      "ParentAffiliationRetriever",
			Namespace: "pkg",
			File:      retrieverFile,
			Range: diagnostic.Range{
				Start: diagnostic.Position{Line: 6},
				End:   diagnostic.Position{Line: 20},
			},
		},
		{
			Kind:      apexast.DeclarationClass,
			Name:      "OnePaymentUi",
			Namespace: "pkg",
			File:      callerFile,
			Range: diagnostic.Range{
				Start: diagnostic.Position{Line: 1},
				End:   diagnostic.Position{Line: 700},
			},
			Members: []typesys.MemberSymbol{{
				Kind: apexast.DeclarationMethod,
				Name: "build",
				Range: diagnostic.Range{
					Start: diagnostic.Position{Line: 682},
					End:   diagnostic.Position{Line: 682},
				},
			}},
		},
	}}
	raw := "00:00:00.001 (1000000)|CONSTRUCTOR_ENTRY|[682]|01p000000000001|<init>()|pkg.ParentAffiliationRetriever"
	log := mustParseEditorLog(t, raw+"\n")

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	link := findEditorLink(analysis, "method")

	if link.Target.File != retrieverFile {
		t.Fatalf("constructor target = %#v, want %s", link.Target, retrieverFile)
	}
	if analysis.Entries[0].Source.File != retrieverFile {
		t.Fatalf("constructor entry source = %#v, want %s", analysis.Entries[0].Source, retrieverFile)
	}
	wantStart := strings.Index(raw, "pkg.ParentAffiliationRetriever")
	if link.Range.StartColumn != wantStart || link.Range.EndColumn != wantStart+len("pkg.ParentAffiliationRetriever") {
		t.Fatalf("constructor link range = %#v, want class symbol columns %d-%d", link.Range, wantStart, wantStart+len("pkg.ParentAffiliationRetriever"))
	}
}

func TestBuildEditorAnalysisUsesActiveFrameSourceForChildLines(t *testing.T) {
	root := t.TempDir()
	retrieverFile := filepath.Join(root, "ParentAffiliationRetriever.cls")
	couponFile := filepath.Join(root, "CouponManager.cls")
	if err := os.WriteFile(retrieverFile, []byte("public virtual class ParentAffiliationRetriever {\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(couponFile, []byte("public abstract class CouponManager {\n    protected CouponManager() { }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := typesys.Index{Types: []typesys.TypeSymbol{
		{
			Kind:      apexast.DeclarationClass,
			Name:      "ParentAffiliationRetriever",
			Namespace: "pkg",
			File:      retrieverFile,
			Range: diagnostic.Range{
				Start: diagnostic.Position{Line: 6},
				End:   diagnostic.Position{Line: 20},
			},
		},
		{
			Kind:      apexast.DeclarationClass,
			Name:      "CouponManager",
			Namespace: "pkg",
			File:      couponFile,
			Range: diagnostic.Range{
				Start: diagnostic.Position{Line: 1},
				End:   diagnostic.Position{Line: 8},
			},
			Members: []typesys.MemberSymbol{{
				Kind: apexast.DeclarationConstructor,
				Name: "CouponManager",
				Range: diagnostic.Range{
					Start: diagnostic.Position{Line: 6},
					End:   diagnostic.Position{Line: 6},
				},
			}},
		},
	}}
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[6]|01p000000000001|pkg.ParentAffiliationRetriever.ParentAffiliationRetriever()",
		"00:00:00.002 (2000000)|STATEMENT_EXECUTE|[6]",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	statement := analysis.Entries[1]

	if statement.Source.File != retrieverFile {
		t.Fatalf("statement source = %#v, want active frame file %s", statement.Source, retrieverFile)
	}
	if statement.Source.Reason != "frame source line" {
		t.Fatalf("statement source reason = %q, want frame source line", statement.Source.Reason)
	}
}

func TestBuildEditorAnalysisLinksVariablesToSourceDeclaration(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|CODE_UNIT_STARTED|[EXTERNAL]|ns.TestProcessor.run",
		"00:00:00.002 (2000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.003 (3000000)|VARIABLE_SCOPE_BEGIN|[4]|a|Account|false|false",
		"00:00:00.004 (4000000)|VARIABLE_ASSIGNMENT|[4]|a|{\"Name\":\"Acme\"}",
		"00:00:00.005 (5000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"00:00:00.006 (6000000)|CODE_UNIT_FINISHED|ns.TestProcessor.run",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	variable := findEditorVariable(analysis, "a")

	if !strings.HasSuffix(variable.SourceDef.File, filepath.Join("classes", "TestProcessor.cls")) {
		t.Fatalf("source definition = %#v, want TestProcessor.cls", variable.SourceDef)
	}
	if variable.SourceDef.Line != 4 {
		t.Fatalf("source definition line = %d, want 4", variable.SourceDef.Line)
	}
	if link := findEditorLink(analysis, "variableSource"); link.Target.File == "" {
		t.Fatalf("missing variable source link: %#v", analysis.Links)
	} else {
		raw := log.Entries[2].Raw
		wantStart := strings.Index(raw, "|a|")
		if wantStart < 0 {
			t.Fatalf("raw variable scope missing variable token: %s", raw)
		}
		wantStart++
		if link.Range.StartColumn != wantStart || link.Range.EndColumn != wantStart+len("a") {
			t.Fatalf("variable link range = %#v, want variable columns %d-%d", link.Range, wantStart, wantStart+len("a"))
		}
	}
}

func TestBuildEditorAnalysisLinksVariablesToSourceParameter(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[14]|01p000000000001|ns.TestProcessor.withParam(String)",
		"00:00:00.002 (2000000)|VARIABLE_SCOPE_BEGIN|[14]|inputName|String|false|false",
		"00:00:00.003 (3000000)|VARIABLE_ASSIGNMENT|[14]|inputName|\"Acme\"",
		"00:00:00.004 (4000000)|METHOD_EXIT|[14]|ns.TestProcessor.withParam(String)",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	variable := findEditorVariable(analysis, "inputName")

	if !strings.HasSuffix(variable.SourceDef.File, filepath.Join("classes", "TestProcessor.cls")) {
		t.Fatalf("source definition = %#v, want TestProcessor.cls", variable.SourceDef)
	}
	if variable.SourceDef.Line != 14 {
		t.Fatalf("source definition line = %d, want 14", variable.SourceDef.Line)
	}
	if frame := findReplayFrame(analysis, 0); frame.CanReplay {
		t.Fatalf("parameterized method should not be replayable: %#v", frame)
	}
}

func TestBuildEditorAnalysisFallsBackToLogVariableScope(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.002 (2000000)|VARIABLE_SCOPE_BEGIN|[4]|missing|String|false|false",
		"00:00:00.003 (3000000)|VARIABLE_ASSIGNMENT|[4]|missing|\"value\"",
		"00:00:00.004 (4000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	variable := findEditorVariable(analysis, "missing")

	if variable.SourceDef.File != "" {
		t.Fatalf("source definition = %#v, want empty", variable.SourceDef)
	}
	if variable.LogDef.Line != 2 {
		t.Fatalf("log definition line = %d, want 2", variable.LogDef.Line)
	}
	if link := findEditorLink(analysis, "variableLog"); link.Target.Line != 2 {
		t.Fatalf("variable log link = %#v, want line 2", link)
	}
}

func TestBuildEditorAnalysisExpiresVariablesWhenFrameCloses(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.002 (2000000)|VARIABLE_SCOPE_BEGIN|[4]|a|Account|false|false",
		"00:00:00.003 (3000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"00:00:00.004 (4000000)|METHOD_ENTRY|[10]|01p000000000001|ns.TestProcessor.fail()",
		"00:00:00.005 (5000000)|VARIABLE_ASSIGNMENT|[10]|a|{\"Name\":\"Late\"}",
		"00:00:00.006 (6000000)|METHOD_EXIT|[10]|ns.TestProcessor.fail()",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())

	if diagnostic := findEditorDiagnostic(analysis, "apexlog.unscopedVariable"); diagnostic.Message == "" {
		t.Fatalf("missing unscoped variable diagnostic after frame close: %#v", analysis.Diagnostics)
	}
}

func TestBuildEditorAnalysisAppliesMinConfidence(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.002 (2000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"",
	}, "\n"))
	opts := testEditorOptions()
	opts.MinConfidence = 0.99

	analysis := BuildEditorAnalysis(log, index, opts)

	if analysis.Coverage.ResolvedSources != 0 {
		t.Fatalf("resolved sources = %d, want 0", analysis.Coverage.ResolvedSources)
	}
	if link := findEditorLink(analysis, "method"); link.Target.File != "" {
		t.Fatalf("method link = %#v, want none above threshold", link)
	}
	if frame := findReplayFrame(analysis, 0); frame.CanReplay {
		t.Fatalf("replay frame should not pass confidence threshold: %#v", frame)
	}
}

func TestBuildEditorAnalysisDoesNotReplayMissingSource(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.MissingClass.run()",
		"00:00:00.002 (2000000)|METHOD_EXIT|[2]|ns.MissingClass.run()",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())

	if frame := findReplayFrame(analysis, 0); frame.CanReplay {
		t.Fatalf("missing source should not be replayable: %#v", frame)
	}
}

func TestBuildEditorAnalysisUsesUTF16Columns(t *testing.T) {
	log := mustParseEditorLog(t, "00:00:00.001 (1000000)|USER_DEBUG|[1]|DEBUG|hello 😀\n")

	analysis := BuildEditorAnalysis(log, typesys.Index{}, testEditorOptions())
	got := analysis.Entries[0].Range.EndColumn
	want := len(utf16.Encode([]rune(log.Entries[0].Raw)))

	if got != want {
		t.Fatalf("end column = %d, want UTF-16 length %d", got, want)
	}
}

func TestBuildEditorAnalysisLinksSOQLObjectAndFields(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	raw := "00:00:00.001 (1000000)|SOQL_EXECUTE_BEGIN|[6]|Aggregations:0|SELECT Id, AccountName__c, Name FROM Account WHERE Name = 'Acme'"
	log := mustParseEditorLog(t, raw+"\n")

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	objectLink := findEditorLink(analysis, "schemaObject")
	fieldLink := findEditorLink(analysis, "schemaField")

	if !strings.HasSuffix(objectLink.Target.File, filepath.Join("objects", "Account", "Account.object-meta.xml")) {
		t.Fatalf("object target = %#v", objectLink.Target)
	}
	if !strings.HasSuffix(fieldLink.Target.File, filepath.Join("objects", "Account", "fields", "Name.field-meta.xml")) {
		t.Fatalf("field target = %#v", fieldLink.Target)
	}
	wantObjectStart := strings.Index(raw, "FROM Account") + len("FROM ")
	if objectLink.Range.StartColumn != wantObjectStart || objectLink.Range.EndColumn != wantObjectStart+len("Account") {
		t.Fatalf("object link range = %#v, want Account columns %d-%d", objectLink.Range, wantObjectStart, wantObjectStart+len("Account"))
	}
	wantFieldStart := strings.Index(raw, ", Name FROM") + len(", ")
	if fieldLink.Range.StartColumn != wantFieldStart || fieldLink.Range.EndColumn != wantFieldStart+len("Name") {
		t.Fatalf("field link range = %#v, want Name columns %d-%d", fieldLink.Range, wantFieldStart, wantFieldStart+len("Name"))
	}
}

func TestBuildEditorAnalysisLinksDMLObjectRange(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	raw := "00:00:00.001 (1000000)|DML_BEGIN|[5]|Op:Insert|Type:Account|Rows:1"
	log := mustParseEditorLog(t, raw+"\n")

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	objectLink := findEditorLink(analysis, "schemaObject")

	if !strings.HasSuffix(objectLink.Target.File, filepath.Join("objects", "Account", "Account.object-meta.xml")) {
		t.Fatalf("object target = %#v", objectLink.Target)
	}
	wantObjectStart := strings.Index(raw, "Account")
	if objectLink.Range.StartColumn != wantObjectStart || objectLink.Range.EndColumn != wantObjectStart+len("Account") {
		t.Fatalf("object link range = %#v, want Account columns %d-%d", objectLink.Range, wantObjectStart, wantObjectStart+len("Account"))
	}
}

func TestBuildEditorAnalysisDoesNotMarkSOQLOrDMLFramesReplayable(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|CODE_UNIT_STARTED|[EXTERNAL]|ns.TestProcessor.run",
		"00:00:00.002 (2000000)|SOQL_EXECUTE_BEGIN|[6]|Aggregations:0|SELECT Id, Name FROM Account WHERE Name = 'Acme'",
		"00:00:00.003 (3000000)|SOQL_EXECUTE_END|[6]|Rows:1",
		"00:00:00.004 (4000000)|DML_BEGIN|[5]|Op:Insert|Type:Account|Rows:1",
		"00:00:00.005 (5000000)|DML_END|[5]",
		"00:00:00.006 (6000000)|CODE_UNIT_FINISHED|ns.TestProcessor.run",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())

	for _, frame := range analysis.ReplayFrames {
		if frame.EntryIndex == 1 || frame.EntryIndex == 3 {
			if frame.CanReplay {
				t.Fatalf("frame %d should not be replayable: %#v", frame.EntryIndex, frame)
			}
		}
	}
}

func TestBuildEditorAnalysisReportsUnmatchedExit(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, "00:00:00.001 (1000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()\n")

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	diagnostic := findEditorDiagnostic(analysis, "apexlog.unmatchedExit")

	if diagnostic.Message == "" {
		t.Fatalf("missing unmatched-exit diagnostic: %#v", analysis.Diagnostics)
	}
}

func TestBuildEditorAnalysisKeepsPartialResultsOnUnknownEvents(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
		"00:00:00.002 (2000000)|UNKNOWN_EVENT|payload",
		"00:00:00.003 (3000000)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"",
	}, "\n"))

	analysis := BuildEditorAnalysis(log, index, testEditorOptions())

	if len(analysis.Entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(analysis.Entries))
	}
	if findEditorFold(analysis, "method").Range.EndLine != 2 {
		t.Fatalf("folds = %#v, want method fold through unknown event", analysis.Folds)
	}
}

func testEditorOptions() EditorOptions {
	return EditorOptions{
		LogFile:       "apex.log",
		ProjectRoot:   filepath.Join("testdata", "project"),
		MaxCandidates: 5,
		MinConfidence: 0.35,
		Now: func() time.Time {
			return time.Date(2026, 6, 27, 12, 0, 0, 0, time.UTC)
		},
	}
}

func mustParseEditorLog(t *testing.T, input string) apexlog.Log {
	t.Helper()
	log, err := apexlog.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func findEditorFold(analysis EditorAnalysis, kind string) EditorFold {
	for _, fold := range analysis.Folds {
		if fold.Kind == kind {
			return fold
		}
	}
	return EditorFold{}
}

func findEditorFoldByText(analysis EditorAnalysis, kind, text string) EditorFold {
	for _, fold := range analysis.Folds {
		if fold.Kind == kind && strings.Contains(fold.Collapsed, text) {
			return fold
		}
	}
	return EditorFold{}
}

func findEditorSymbol(symbols []EditorSymbol, name string) EditorSymbol {
	for _, symbol := range symbols {
		if symbol.Name == name {
			return symbol
		}
		if child := findEditorSymbol(symbol.Children, name); child.Name != "" {
			return child
		}
	}
	return EditorSymbol{}
}

func findEditorLink(analysis EditorAnalysis, kind string) EditorLink {
	for _, link := range analysis.Links {
		if link.Kind == kind {
			return link
		}
	}
	return EditorLink{}
}

func findEditorVariable(analysis EditorAnalysis, name string) EditorVariable {
	for _, variable := range analysis.Variables {
		if variable.Name == name {
			return variable
		}
	}
	return EditorVariable{}
}

func findEditorDiagnostic(analysis EditorAnalysis, code string) EditorDiagnostic {
	for _, diagnostic := range analysis.Diagnostics {
		if diagnostic.Code == code {
			return diagnostic
		}
	}
	return EditorDiagnostic{}
}

func findReplayFrame(analysis EditorAnalysis, entryIndex int) EditorReplayFrame {
	for _, frame := range analysis.ReplayFrames {
		if frame.EntryIndex == entryIndex {
			return frame
		}
	}
	return EditorReplayFrame{}
}

func TestNamespacedLogNavigationInNamespaceFreeCheckout(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	for i := range index.Types {
		index.Types[i].Namespace = ""
	}
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|ns.TestProcessor.run",
		"00:00:00.002 (2)|USER_DEBUG|[3]|INFO|start work",
		"00:00:00.003 (3)|SOQL_EXECUTE_BEGIN|[EXTERNAL]|Aggregations:0|SELECT Id, Name FROM Account WHERE Name = 'Acme'",
		"00:00:00.004 (4)|SOQL_EXECUTE_END|[EXTERNAL]|Rows:1",
		"00:00:00.005 (5)|DML_BEGIN|[EXTERNAL]|Op:Insert|Type:Account|Rows:1",
		"00:00:00.006 (6)|DML_END|[EXTERNAL]",
		"00:00:00.007 (7)|METHOD_ENTRY|[2]|ns.TestProcessor.run()",
		"00:00:00.008 (8)|VARIABLE_SCOPE_BEGIN|[4]|a|Account|false|false",
		"00:00:00.009 (9)|METHOD_EXIT|[2]|ns.TestProcessor.run()",
		"00:00:00.010 (10)|CODE_UNIT_FINISHED|ns.TestProcessor.run",
		"00:00:00.011 (11)|FATAL_ERROR|System.NullPointerException",
		"Class.ns.TestProcessor.fail: line 11, column 1",
	}, "\n"))
	annotated, err := Annotate(log, index, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		entry, line int
		reason      string
	}{
		{0, 2, "code unit"}, {1, 3, "debug literal"}, {2, 6, "soql "},
		{4, 5, "dml "}, {6, 2, "method symbol"}, {10, 11, "stack frame"},
	} {
		got := annotated.Entries[want.entry].Best
		if filepath.Base(got.File) != "TestProcessor.cls" || got.Line != want.line || !strings.HasPrefix(got.Reason, want.reason) {
			t.Errorf("entry %d: got %+v, want %s match at TestProcessor.cls:%d", want.entry, got, want.reason, want.line)
		}
	}
	analysis := BuildEditorAnalysis(log, index, testEditorOptions())
	link := findEditorLink(analysis, "variableSource")
	if filepath.Base(link.Target.File) != "TestProcessor.cls" || link.Target.Line != 4 {
		t.Errorf("variable declaration link = %+v, want TestProcessor.cls:4", link)
	}
	sourceIndex := BuildSourceIndex(index)
	qualified := variableSourceLocation(sourceIndex, editorFrame{Symbol: "ns.TestProcessor.run"}, "a")
	if qualified.File != link.Target.File || qualified.Line != 4 {
		t.Errorf("qualified frame declaration = %+v, want TestProcessor.cls:4", qualified)
	}
	if got := replayableEntryIndexes(annotated, sourceIndex, 0.5); len(got) != 0 {
		t.Errorf("unresolved namespace made rows replayable: %v", got)
	}
}
