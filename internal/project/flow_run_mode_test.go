package project

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// apextest api68_native flow FLOW-DEPLOY-67-USERMODE rejects UserMode at
// Flow API 67.0; FLOW-DEPLOY-68 deploys it at 68.0. A default-mode Flow at 67.0
// deploys (FLOW-DEPLOY-67). See flow_user_mode/org.tsv for the omitted version.
func TestFlowRunModeRejections(t *testing.T) {
	root := t.TempDir()
	flows := map[string]string{
		"User67.flow-meta.xml":    `<Flow><apiVersion>67.0</apiVersion><runInMode>UserMode</runInMode></Flow>`,
		"User68.flow-meta.xml":    `<Flow><apiVersion>68.0</apiVersion><runInMode>UserMode</runInMode></Flow>`,
		"Default67.flow-meta.xml": `<Flow><apiVersion>67.0</apiVersion></Flow>`,
		"System67.flow-meta.xml":  `<Flow><apiVersion>67.0</apiVersion><runInMode>SystemModeWithoutSharing</runInMode></Flow>`,
		"NoVersion.flow-meta.xml": `<Flow><runInMode>UserMode</runInMode></Flow>`,
	}
	p := Project{Root: root}
	for name, body := range flows {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		p.FlowFiles = append(p.FlowFiles, path)
	}
	rejections := FlowVersionRejectionsFromShapes(p, FlowVersionShapes(p, nil))
	if len(rejections) != 2 {
		t.Fatalf("rejections = %+v", rejections)
	}
	for _, name := range []string{"User67", "NoVersion"} {
		want := `We can't save the "` + name + `" flow. The Explicit User Mode run mode requires API version 68 or later. Select API version 68 or later, or choose a different run mode.`
		found := false
		for _, r := range rejections {
			if filepath.Base(r.File) == name+".flow-meta.xml" && r.Message == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing %q in %+v", want, rejections)
		}
	}
	if shapes := FlowVersionShapes(p, nil); len(shapes) != 4 {
		t.Fatalf("shapes = %v", shapes)
	}
}

// flow_relpath_decisions/org.tsv records the manifest 50.0 deploy error for
// Rel_EM1–EM3. Older manifests still receive the normal source-floor advisory.
func TestFlowTransactionModelManifestVersion(t *testing.T) {
	const file = "Rel_EM1.flow-meta.xml"
	const prefix = `<Flow><apiVersion>50.0</apiVersion><actionCalls>`
	for _, tc := range []struct {
		requested string
		runtime   string
		action    string
		reject    bool
	}{
		{"49.0", "50.0", "emailSimple", false},
		{"50.0", "50.0", "emailSimple", true},
		{"v50.0", "50.0", "emailSimple", true},
		{"51.0", "51.0", "emailSimple", false},
		// flow_action_dependency/org.tsv:74-75 and the flow_filtered_* org.tsv
		// rows record the same manifest 50.0 rejection for Apex actions.
		{"50.0", "50.0", "apex", true},
		{"51.0", "51.0", "apex", false},
		// No capture records other action types; they deploy as before.
		{"50.0", "50.0", "submit", false},
	} {
		t.Run(tc.requested+"/"+tc.action, func(t *testing.T) {
			p := Project{RequestedSourceAPIVersion: tc.requested, SourceAPIVersion: tc.runtime, FlowFiles: []string{file}}
			shapes := FlowVersionShapes(p, func(string) ([]byte, error) {
				return []byte(prefix + `<actionType>` + tc.action + `</actionType><flowTransactionModel>CurrentTransaction</flowTransactionModel></actionCalls><start><object>Contact</object><triggerType>RecordAfterSave</triggerType></start></Flow>`), nil
			})
			got := FlowVersionRejectionsFromShapes(p, shapes)
			if !tc.reject {
				if len(got) != 0 {
					t.Fatalf("unexpected rejections: %+v", got)
				}
				return
			}
			want := FlowVersionRejection{Code: "GLADEFLOWPROPERTY001", File: file, Message: "Property 'flowTransactionModel' not valid in version 50.0"}
			if tc.action == "apex" {
				want.Position = diagnostic.Position{Line: 1, Column: len(prefix) + 1, Offset: len(prefix)}
			}
			if len(got) != 1 || got[0] != want {
				t.Fatalf("rejections = %+v, want %+v", got, want)
			}
		})
	}
}

// Installed dependency packages deploy under their own API version, so the
// consumer manifest's action-property checks must not reject their Flows.
func TestFlowVersionRejectionsSkipInstalledDependencies(t *testing.T) {
	const body = `<Flow><apiVersion>54.0</apiVersion><actionCalls><actionType>apex</actionType><nameSegment>X</nameSegment><offset>0</offset></actionCalls></Flow>`
	own := "force-app/main/default/flows/Own.flow-meta.xml"
	dep := "/r/.glade-deps/pkg/force-app/main/default/flows/InstalledAction.flow-meta.xml"
	p := Project{RequestedSourceAPIVersion: "54.0", SourceAPIVersion: "54.0", FlowFiles: []string{own, dep}}
	shapes := FlowVersionShapes(p, func(string) ([]byte, error) { return []byte(body), nil })
	if _, ok := shapes[dep]; ok {
		t.Fatalf("dependency flow was shaped: %+v", shapes)
	}
	got := FlowVersionRejectionsFromShapes(p, shapes)
	if len(got) != 1 || got[0].File != own || got[0].Message != "Property 'nameSegment' not valid in version 54.0" {
		t.Fatalf("rejections = %+v", got)
	}
}

// A published Flow saved at API 63.0 with an Apex action carrying nameSegment
// and offset, deployed under an older manifest, is rejected exactly where the
// native rows reject it. NATIVE flow action property by manifest version
// internal/apextest/testdata/conformance/flow_filtered_conflict/org.tsv:5-14
// istest 51.0-60.0 (nameSegment 51-57 at lines 5-11, offset 58-60 at lines
// 12-14); 61.0-68.0 deploy (lines 2-3 and 15-20).
// NATIVE offset at manifest 60.0 fails the whole deployment; 62.0 and 67.0 deploy
// internal/apextest/testdata/conformance/flow_action_offset_manifest_atomic/org.tsv:2-4
// (asserted by TestFlowActionOffsetManifestAtomicNative in internal/apextest).
// flow_filtered_same and flow_filtered_update org.tsv carry the same rows, and
// flow_road541_matrix/criteria/org.tsv:158-190 records offset at 58.0 and 60.0.
// The rows deploy the Flow at API 62.0; the Flow's own apiVersion does not
// move the boundary, which the manifest sets.
func TestFlowActionPropertyManifestVersionNative(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "flow_filtered_conflict", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		if len(cells) != 4 || cells[1] != "istest" {
			t.Fatalf("bad native row %q", line)
		}
		const prefix = `{"deployError":"Property '`
		if strings.HasPrefix(cells[3], prefix) {
			native[cells[0]] = strings.SplitN(strings.TrimPrefix(cells[3], prefix), "'", 2)[0]
		} else {
			native[cells[0]] = ""
		}
	}
	const file = "VersionedAction.flow-meta.xml"
	const body = `<Flow><actionCalls><actionType>apex</actionType><nameSegment>Act</nameSegment><offset>0</offset></actionCalls><apiVersion>63.0</apiVersion></Flow>`
	for major := 51; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		property, ok := native[api]
		if !ok {
			t.Fatalf("no native row for %s", api)
		}
		t.Run(api, func(t *testing.T) {
			p := Project{RequestedSourceAPIVersion: api, SourceAPIVersion: api, FlowFiles: []string{file}}
			shapes := FlowVersionShapes(p, func(string) ([]byte, error) { return []byte(body), nil })
			got := FlowVersionRejectionsFromShapes(p, shapes)
			if property == "" {
				if len(got) != 0 {
					t.Fatalf("native deploys at %s, got %+v", api, got)
				}
				return
			}
			want := "Property '" + property + "' not valid in version " + api
			if len(got) != 1 || got[0].Code != "GLADEFLOWPROPERTY001" || got[0].Message != want {
				t.Fatalf("rejections = %+v, want %q", got, want)
			}
		})
	}
}

// The deploy manifest version, not the Flow's own apiVersion, selects the
// property rejection. With the manifest at 68.0 a Flow carrying
// flowTransactionModel, nameSegment and offset deploys whatever apiVersion the
// Flow (or an Apex class) declares.
// NATIVE flow at apiVersion 50.0 deploys under Metadata API 68.0
// internal/apextest/testdata/conformance/flow_action_dependency/RUN-FACTS.txt:7-8
// NATIVE manifest-version transport, Flow apiVersion set to the same value
// internal/apextest/testdata/conformance/flow_filtered_conflict/RUN-FACTS.txt:37
// NATIVE Flow apiVersion 63.0 constant, manifest 60.0 rejects and 62.0/67.0 deploy
// internal/apextest/testdata/conformance/flow_action_offset_manifest_atomic/org.tsv:2-4
// The Flow-apiVersion axis (50-62 at manifest 68.0) is the shape of the native
// version grid, which deploys with package version 68.0 and writes the grid
// version only into Apex metadata.
// MERGE-BASE PIN (F8): the Flow apiVersion cases 51.0 to 62.0 have no native
// row of their own (the only measured Flow apiVersion at manifest 68.0 is 50.0,
// RUN-FACTS.txt:7-8); they pin the manifest-keyed rule at merge-base behavior.
func TestFlowActionPropertyKeysOnManifestNotFlowAPIVersion(t *testing.T) {
	const file = "VersionedAction.flow-meta.xml"
	for _, flowAPI := range []string{"50.0", "51.0", "55.0", "58.0", "60.0", "62.0"} {
		t.Run("manifest68/flow"+flowAPI, func(t *testing.T) {
			body := `<Flow><apiVersion>` + flowAPI + `</apiVersion><actionCalls><actionType>apex</actionType>` +
				`<flowTransactionModel>CurrentTransaction</flowTransactionModel><nameSegment>Act</nameSegment><offset>0</offset></actionCalls></Flow>`
			p := Project{RequestedSourceAPIVersion: "68.0", SourceAPIVersion: "68.0", FlowFiles: []string{file}}
			shapes := FlowVersionShapes(p, func(string) ([]byte, error) { return []byte(body), nil })
			if got := FlowVersionRejectionsFromShapes(p, shapes); len(got) != 0 {
				t.Fatalf("manifest 68.0 with Flow apiVersion %s rejected: %+v", flowAPI, got)
			}
		})
	}
	// A Flow at 63.0 under a rejecting manifest is still rejected: the
	// Flow's version does not lift the manifest check.
	body := `<Flow><apiVersion>63.0</apiVersion><actionCalls><actionType>apex</actionType><offset>0</offset></actionCalls></Flow>`
	p := Project{RequestedSourceAPIVersion: "60.0", SourceAPIVersion: "60.0", FlowFiles: []string{file}}
	shapes := FlowVersionShapes(p, func(string) ([]byte, error) { return []byte(body), nil })
	got := FlowVersionRejectionsFromShapes(p, shapes)
	if len(got) != 1 || got[0].Message != "Property 'offset' not valid in version 60.0" {
		t.Fatalf("manifest 60.0 with Flow 63.0: %+v", got)
	}
}

// NATIVE flow_user_mode/org.tsv. The deploy API is separate from the
// optional runtime version in the Flow.
func TestFlowRunInModeDeployment(t *testing.T) {
	raw, err := os.ReadFile("testdata/flow_user_mode/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 8 {
		t.Fatalf("got %d observations", len(lines)-1)
	}
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		name := strings.TrimPrefix(row[0], "2.")
		t.Run(name, func(t *testing.T) {
			parts := strings.Split(name, "_")
			version := ""
			if parts[1] != "none" {
				version = "<apiVersion>" + strings.TrimPrefix(parts[1], "v") + ".0</apiVersion>"
			}
			body := "<Flow>" + version + "<runInMode>" + parts[2] + "</runInMode></Flow>"
			p := Project{RequestedSourceAPIVersion: row[1], FlowFiles: []string{name + ".flow-meta.xml"}}
			shapes := FlowVersionShapes(p, func(string) ([]byte, error) { return []byte(body), nil })
			rejections := FlowVersionRejectionsFromShapes(p, shapes)
			got := "deployed"
			if len(rejections) > 0 {
				if len(rejections) != 1 || rejections[0].Code != "GLADEFLOWMODE001" {
					t.Fatalf("rejections = %+v", rejections)
				}
				got = "refused at deployment: " + rejections[0].Message
			}
			if got != row[5] {
				t.Fatalf("got %q, want %q", got, row[5])
			}
		})
	}
}
