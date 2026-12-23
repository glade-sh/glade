package sema

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Synthetic sources for the packaged reference rules. "absentns" is a
// qualifier the project does not know; Hub, Hub.Wide and Tone are
// unnamespaced source types.
var packagedReferenceSupport = map[string]string{
	"Hub.cls":  "public class Hub {\n    public class Wide { public Wide() {} public Integer size() { return 2; } }\n    public static String see() { return 'x'; }\n}\n",
	"Tone.cls": "public enum Tone { A, B }\n",
}

func packagedReferenceProbe(body string) map[string]string {
	sources := map[string]string{"Probe.cls": "public class Probe {\n    public static void m() {\n        " + body + "\n    }\n}\n"}
	for name, source := range packagedReferenceSupport {
		sources[name] = source
	}
	return sources
}

// packagedReferenceRows analyzes the sources at one API, under an optional
// project namespace, plus an optional anonymous block, and returns the
// deployment rows component|line:column|message, sorted.
func packagedReferenceRows(t *testing.T, api, namespace string, sources map[string]string, anonymous string) []string {
	t.Helper()
	root := t.TempDir()
	var paths []string
	for name, source := range sources {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, source)
		paths = append(paths, path)
	}
	sort.Strings(paths)
	index := typesys.Build(project.Project{Root: root, Namespace: namespace, SourceAPIVersion: api, ApexFiles: paths}, schema.Schema{Objects: []schema.Object{{Name: "Account"}}})
	diagnostics := append([]diagnostic.Diagnostic(nil), index.Diagnostics...)
	if anonymous != "" {
		diagnostics = append(diagnostics, AnalyzeAnonymous(index, anonymous, api).Diagnostics...)
	} else {
		diagnostics = append(diagnostics, Analyze(index).Diagnostics...)
	}
	var rows []string
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		message, line, column := packagedReferenceDeployed(d)
		component := strings.TrimSuffix(filepath.Base(d.File), filepath.Ext(d.File))
		rows = append(rows, fmt.Sprintf("%s|%d:%d|%s", component, line, column, message))
	}
	sort.Strings(rows)
	return rows
}

func checkPackagedReferenceRows(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows\n got: %q\nwant: %q", got, want)
	}
}

// One test per condition of the rules in
// TestPackagedReferenceErrorsNativeDeployRows, at the API bounds 50.0 and
// 68.0 and one between. Each cell is the native shape of a cited org.tsv row
// with synthetic names.
func TestPackagedReferenceErrorsRuleConditions(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
	}{
		// static receiver anywhere in the statement (org.tsv P_N10, P_N19).
		{"static receiver in argument", "System.debug('x' + absentns.Hub.see());",
			[]string{"Probe|3:28|Variable does not exist: absentns.Hub"}},
		{"static receiver second statement", "Integer i = 1; System.debug(absentns.Hub.see());",
			[]string{"Probe|3:37|Variable does not exist: absentns.Hub"}},
		// constructor outside a declaration (org.tsv P_R01).
		{"constructor three segments", "Integer n = new absentns.Hub.Wide().size();",
			[]string{"Probe|3:21|Invalid type: absentns.Hub.Wide"}},
		// rejected declaration, initializer silent, member call at v (P_N01).
		{"declaration member call", "absentns.Hub.Wide v = new absentns.Hub.Wide(); System.debug(v.size());",
			[]string{"Probe|3:69|Variable does not exist: v", "Probe|3:9|Invalid type: absentns.Hub.Wide"}},
		// two-segment class declaration (PrfOwnProbeT0 m_a10).
		{"two segment declaration member call", "absentns.Hub h = new absentns.Hub(); System.debug(h.see());",
			[]string{"Probe|3:59|Variable does not exist: h", "Probe|3:9|Invalid type: absentns.Hub"}},
		// enum local passed to String.valueOf (PrfOwnProbeT0 m_a12).
		{"enum valueOf", "absentns.Tone e = absentns.Tone.B; System.debug(String.valueOf(e));",
			[]string{"Probe|3:64|Method does not exist or incorrect signature: void valueOf(absentns.Tone) from the type String", "Probe|3:9|Invalid type: absentns.Tone"}},
		// declaration from the rejected local (P_N18).
		{"declaration from rejected local", "absentns.Hub.Wide v = new absentns.Hub.Wide(); Hub.Wide w = v;",
			[]string{"Probe|3:65|Illegal assignment from absentns.Hub.Wide to Hub.Wide", "Probe|3:9|Invalid type: absentns.Hub.Wide"}},
	}
	for _, api := range []string{"50.0", "60.0", "68.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				checkPackagedReferenceRows(t, packagedReferenceRows(t, api, "", packagedReferenceProbe(tc.body), ""), tc.want)
			})
		}
	}
}

// The neighbours of those rules. Native rows of the same statements, identical at
// 50.0-68.0: testdata/conformance/absent_type_uses/rows.tsv Dn00-Dn10. A 49.0
// project runs at 50.0 behavior.
func TestPackagedReferenceErrorsBoundaries(t *testing.T) {
	cases := []struct {
		name, api, namespace, body string
		want                       []string
	}{
		{"api 49 static receiver", "49.0", "", "System.debug('x' + absentns.Hub.see());",
			[]string{"Probe|3:28|Variable does not exist: absentns.Hub"}},
		{"api 49 constructor", "49.0", "", "Integer n = new absentns.Hub.Wide().size();",
			[]string{"Probe|3:21|Invalid type: absentns.Hub.Wide"}},
		{"api 49 declaration member call", "49.0", "", "absentns.Hub.Wide v = new absentns.Hub.Wide(); System.debug(v.size());",
			[]string{"Probe|3:69|Variable does not exist: v", "Probe|3:9|Invalid type: absentns.Hub.Wide"}},
		// The remainder names no source type.
		{"missing remainder receiver", "68.0", "", "System.debug('x' + absentns.Nope.see());",
			[]string{"Probe|3:28|Variable does not exist: absentns.Nope"}},
		{"missing remainder declaration", "68.0", "", "absentns.Nope v; System.debug(v.size());",
			[]string{"Probe|3:39|Variable does not exist: v", "Probe|3:9|Invalid type: absentns.Nope"}},
		// Unqualified missing type.
		{"unqualified missing declaration", "68.0", "", "Nope v; System.debug(v.size());",
			[]string{"Probe|3:30|Variable does not exist: v", "Probe|3:9|Invalid type: Nope"}},
		// A three-segment class literal argument and a two- or four-segment
		// constructor.
		{"three segment class literal", "68.0", "", "System.debug(absentns.Hub.Wide.class);",
			[]string{"Probe|3:22|Invalid type: absentns.Hub.Wide"}},
		{"two segment constructor", "68.0", "", "Object o = new absentns.Hub();",
			[]string{"Probe|3:20|Invalid type: absentns.Hub"}},
		{"four segment constructor", "68.0", "", "Object o = new absentns.Hub.Wide.Deep();",
			[]string{"Probe|3:20|Invalid type: absentns.Hub.Wide.Deep"}},
		// A non-enum local passed to String.valueOf.
		{"class valueOf", "68.0", "", "absentns.Hub h = new absentns.Hub(); System.debug(String.valueOf(h));",
			[]string{"Probe|3:66|Method does not exist or incorrect signature: void valueOf(absentns.Hub) from the type String", "Probe|3:9|Invalid type: absentns.Hub"}},
		// An assignment statement, not a declaration.
		{"assignment from rejected local", "68.0", "", "absentns.Hub.Wide v = new absentns.Hub.Wide(); Hub.Wide w; w = v;",
			[]string{"Probe|3:68|Illegal assignment from absentns.Hub.Wide to Hub.Wide", "Probe|3:9|Invalid type: absentns.Hub.Wide"}},
		// The project's own namespace is known.
		{"own namespace qualifier", "68.0", "absentns", "System.debug('x' + absentns.Hub.see());",
			nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPackagedReferenceRows(t, packagedReferenceRows(t, tc.api, tc.namespace, packagedReferenceProbe(tc.body), ""), tc.want)
		})
	}
	t.Run("anonymous", func(t *testing.T) {
		for i, tc := range []struct {
			body string
			want []string
		}{
			{"System.debug('x' + absentns.Hub.see());", []string{".|1:1|Variable does not exist: absentns.Hub"}},
			{"absentns.Hub.Wide v = new absentns.Hub.Wide(); System.debug(v.size());", []string{".|1:1|Invalid type: absentns.Hub.Wide", ".|1:23|Invalid type: absentns.Hub.Wide"}},
			{"absentns.Tone e = absentns.Tone.B; System.debug(String.valueOf(e));", []string{".|1:1|Invalid type: absentns.Tone", ".|1:1|Variable does not exist: absentns.Tone"}},
		} {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				checkPackagedReferenceRows(t, packagedReferenceRows(t, "68.0", "", packagedReferenceSupport, tc.body), tc.want)
			})
		}
	})
	t.Run("trigger", func(t *testing.T) {
		sources := map[string]string{"ProbeTrigger.trigger": "trigger ProbeTrigger on Account (before insert) {\n    System.debug('x' + absentns.Hub.see());\n}\n"}
		for name, source := range packagedReferenceSupport {
			sources[name] = source
		}
		checkPackagedReferenceRows(t, packagedReferenceRows(t, "68.0", "", sources, ""), []string{"ProbeTrigger|2:5|Variable does not exist: absentns.Hub"})
	})
}
