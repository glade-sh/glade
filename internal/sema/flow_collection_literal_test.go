package sema

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A collection literal of a flow needs the flow; the flow's own literal does
// not (flow_collection_literal/org.tsv).
func TestFlowCollectionLiteral(t *testing.T) {
	// ^ marks the error.
	for _, form := range []string{
		"Type t = Flow.Interview.%.class;",
		"Type t = ^List<Flow.Interview.%>.class;",
		"Type t = ^flow.interview.%[].class;",
		"Type t = ^Map<String, List<Flow.Interview.%>>.class;",
		"Integer n = 1; Type t = ^Set<Flow.Interview.%>.class;",
		"System.debug(^List<Flow.Interview.%>.class);",
	} {
		for flow, missing := range map[string]bool{"Known": false, "Unknown": true} {
			for _, api := range []string{"50.0", "68.0"} {
				source := "public class Probe { public void run() { " + strings.ReplaceAll(form, "%", flow) + " } }"
				want := strings.IndexByte(source, '^')
				source = strings.Replace(source, "^", "", 1)
				root := t.TempDir()
				class, file := filepath.Join(root, "Probe.cls"), filepath.Join(root, "Known.flow-meta.xml")
				writeSemaFile(t, class, source)
				writeSemaFile(t, file, "<Flow xmlns=\"http://soap.sforce.com/2006/04/metadata\"/>")
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{class}, FlowFiles: []string{file}}, schema.Schema{})
				deployed, _ := AnalyzeDeployment(index, AnalyzeOptions{Diagnostics: true})
				for route, result := range map[string]Result{"plain": Analyze(index), "deploy": deployed} {
					t.Run(form+" "+flow+"@"+api+" "+route, func(t *testing.T) {
						if !missing || want < 0 {
							if len(result.Diagnostics) != 0 {
								t.Fatalf("rejected: %v", result.Diagnostics)
							}
							return
						}
						if len(result.Diagnostics) != 1 {
							t.Fatalf("want one error, got %v", result.Diagnostics)
						}
						d := result.Diagnostics[0]
						if !strings.EqualFold(d.NativeMessage, "Invalid type: Flow.Interview.Unknown") || d.Range == nil || d.Range.Start.Offset != want {
							t.Fatalf("error = %v, want Invalid type at offset %d", d, want)
						}
					})
				}
			}
		}
	}
}
