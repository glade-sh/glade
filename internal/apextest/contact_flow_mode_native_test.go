package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestContactFlowModeNativeDeploy(t *testing.T) {
	const oracle = "testdata/conformance/g2p_contact_flow_mode/org.tsv"
	rows := readReleaseGateTSV(t, oracle, "api,route,flow,observation")
	if len(rows) != 19 {
		t.Fatalf("want all 19 source APIs, got %d", len(rows))
	}
	template := readTestFile(t, filepath.Join(contactNeighborsFamily, "G2_Find_Contact.flow-meta.xml.tmpl"))
	for i, row := range rows {
		api, route, name, want := row[0], row[1], row[2], row[3]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, name+".flow-meta.xml")
			writeFile(t, path, strings.ReplaceAll(template, "{{.Major}}", strings.TrimSuffix(api, ".0")))
			p := project.Project{Root: root, FlowFiles: []string{path}}
			errors := project.FlowVersionRejectionsFromShapes(p, project.FlowVersionShapes(p, nil))
			got := "deployed"
			if len(errors) == 1 {
				got = errors[0].Message
			} else if len(errors) > 1 {
				got = fmt.Sprint(errors)
			}
			if got != want {
				t.Errorf("NATIVE explicit user-mode Flow internal/apextest/%s:%d %s %s\nwant %q\ngot %q", oracle, i+2, route, api, want, got)
			}
		})
	}
}
