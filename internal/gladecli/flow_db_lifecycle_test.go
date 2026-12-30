package gladecli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A project-bound DB refresh must remove prior project-owned rules while
// preserving runtime-only rules and stored rows across cold and warm opens.
func TestFlowDBRefreshLifecycle(t *testing.T) {
	source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"deleted", "inactive", "renamed", "moved", "invalidated"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			dir := filepath.Join(root, "force-app/main/default/flows")
			path := filepath.Join(dir, "Tracked.flow-meta.xml")
			anchor := filepath.Join(dir, "Anchor.flow-meta.xml")
			writeTestFile(t, path, string(source))
			writeTestFile(t, anchor, strings.Replace(string(source), "<object>Account</object>", "<object>Contact</object>", 1))
			db := filepath.Join(root, "org.sqlite")
			store, org, err := openDBStore(nil, db, root)
			if err != nil {
				t.Fatal(err)
			}
			account := org.Objects["Account"]
			account.Definition.FlowRules = append(account.Definition.FlowRules, storage.FlowRule{Name: "Unrelated", Active: true, TriggerType: "RecordBeforeSave"})
			account.Records[storage.ID("001000000000001AAA")] = storage.Record{Object: "Account", ID: storage.ID("001000000000001AAA"), Fields: map[string]storage.Value{"Name": storage.StringValue("saved")}}
			org.Objects["Account"] = account
			if err = store.Save(org); err != nil {
				t.Fatal(err)
			}
			if err = store.Close(); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "deleted":
				if err = os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "inactive":
				writeTestFile(t, path, strings.Replace(string(source), "<status>Active</status>", "<status>Draft</status>", 1))
			case "renamed":
				if err = os.Rename(path, filepath.Join(dir, "Renamed.flow-meta.xml")); err != nil {
					t.Fatal(err)
				}
			case "moved":
				writeTestFile(t, path, strings.Replace(string(source), "<object>Account</object>", "<object>Contact</object>", 1))
			case "invalidated":
				writeTestFile(t, path, "<Flow")
			}
			for _, pass := range []string{"cold", "warm"} {
				t.Run(pass, func(t *testing.T) {
					var warning bytes.Buffer
					s, current, err := openDBStoreWith(nil, db, root, dbOpenOptions{warn: newDBWarner(&warning)})
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()
					count := func(object, name string) int {
						n := 0
						for _, rule := range current.Objects[object].Definition.FlowRules {
							if strings.EqualFold(rule.Name, name) {
								n++
							}
						}
						return n
					}
					if count("Account", "Unrelated") != 1 {
						t.Fatal("runtime-only rule lost")
					}
					if count("Contact", "Anchor") != 1 {
						t.Fatal("valid project Flow lost")
					}
					if current.Objects["Account"].Records[storage.ID("001000000000001AAA")].Fields["Name"].String != "saved" {
						t.Fatal("saved row lost")
					}
					if mode != "invalidated" && count("Account", "Tracked") != 0 {
						t.Fatal("obsolete Account rule retained")
					}
					// Salesforce refuses to deploy a broken flow and keeps the
					// active version.
					if mode == "invalidated" && count("Account", "Tracked") != 1 {
						t.Fatal("the last good version of the broken flow is gone")
					}
					if warned := strings.Contains(warning.String(), "Tracked.flow-meta.xml"); warned != (mode == "invalidated") {
						t.Fatalf("warning = %q", warning.String())
					}
					if mode == "renamed" && count("Account", "Renamed") != 1 {
						t.Fatal("renamed rule missing")
					}
					if mode == "moved" && count("Contact", "Tracked") != 1 {
						t.Fatal("moved rule missing")
					}
				})
			}
		})
	}
}

// A broken flow file leaves the saved version running. A deleted file ends it,
// and a repaired one brings its new content.
func TestFlowDBBrokenFileKeepsTheLastVersion(t *testing.T) {
	source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	repaired := strings.Replace(string(source), "constant={!large}", "repaired={!large}", 1)
	for name, steps := range map[string][]struct{ content, refusal string }{
		"repaired":           {{string(source), "constant="}, {"<Flow", "constant="}, {repaired, "repaired="}},
		"deleted":            {{string(source), "constant="}, {"<Flow", "constant="}, {"", ""}},
		"no earlier version": {{"<Flow", ""}, {string(source), "constant="}},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeTestProject(t, root)
			path := filepath.Join(root, "force-app/main/default/flows/Tracked.flow-meta.xml")
			db := filepath.Join(root, "org.sqlite")
			for i, step := range steps {
				if step.content == "" {
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				} else {
					writeTestFile(t, path, step.content)
				}
				var stdout, stderr bytes.Buffer
				code := Run(t.Context(), []string{"exec", "insert new Account(Name = 'FORMAT_CONSTANT');", "--project", root, "--db", db}, &stdout, &stderr)
				said := stdout.String() + stderr.String()
				if (code != 0) != (step.refusal != "") || !strings.Contains(said, step.refusal) {
					t.Errorf("step %d: exit %d, want the refusal %q: %s", i, code, step.refusal, said)
				}
				broken := step.content == "<Flow"
				if got := strings.Count(stderr.String(), "warning: "); broken && got != 1 || !broken && got != 0 || broken && !strings.Contains(stderr.String(), "Tracked.flow-meta.xml") {
					t.Errorf("step %d: stderr = %q", i, stderr.String())
				}
			}
		})
	}
}
