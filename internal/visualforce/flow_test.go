package visualforce

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestFlowInterviewDiagnosticIsExplicitBlocker(t *testing.T) {
	if got := FlowInterviewUnsupportedDiagnostic(); got != "flow:interview requires local Flow runtime support and blocks full Visualforce component support" {
		t.Fatalf("diagnostic = %q", got)
	}
	spec, ok := StandardComponentSpec("flow", "interview")
	if !ok {
		t.Fatal("flow:interview missing from component registry")
	}
	if spec.Status != ComponentUnsupported || spec.Reason != FlowInterviewUnsupportedDiagnostic() {
		t.Fatalf("spec = %#v", spec)
	}

	tree, err := ParseMarkupTree(`<flow:interview name="Signup"/>`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = RenderMarkupTree(tree, &RenderContext{Expression: &ExpressionContext{}})
	if err == nil || !strings.Contains(err.Error(), FlowInterviewUnsupportedDiagnostic()) {
		t.Fatalf("err = %v, want flow runtime blocker diagnostic", err)
	}
}

func TestFlowInterviewUsesFirstPathSortedDefinition(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"z","default":true},{"path":"a"}],"sourceApiVersion":"67.0"}`)
	writeFile(t, filepath.Join(root, "z/pages/Embed.page"), `<apex:page><flow:interview name="Screen"/></apex:page>`)
	for _, status := range []string{"Active", "Draft"} {
		other := "Draft"
		if status == "Draft" {
			other = "Active"
		}
		for pkg, value := range map[string]string{"a": status, "z": other} {
			writeFile(t, filepath.Join(root, pkg, "flows/Screen.flow-meta.xml"), "<Flow><processType>Flow</processType><status>"+value+"</status></Flow>")
		}
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Contains(PageNames(p), "Embed"); got != (status == "Active") {
			t.Errorf("first definition %s, page available = %t", status, got)
		}
	}
}
