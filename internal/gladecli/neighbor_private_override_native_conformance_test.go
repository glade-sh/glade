package gladecli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestNeighborPrivateOverrideNativeConformance(t *testing.T) {
	testNeighborOverrides(t, "../sema/testdata/private_superclass_neighbors/neighbor-g2-37", 37, map[string]string{
		"37_private": "37-private.apex", "37_private_virtual": "37-private-virtual.apex",
	})
}

func TestPrivateSuperclassNeighborsNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/private_superclass_neighbors"
	diagnosticPrefix := regexp.MustCompile(`^glade: GLADESEMA[0-9]+: [0-9]+:[0-9]+ `)
	rows := readSemaNativeTSV(t, dir, "org.tsv")
	// The original captures at 52, 59–62, 64 and 67 covered subsets of the five routes.
	want := map[string]bool{}
	for version := 50; version <= 68; version++ {
		add := func(shape string, routes ...string) {
			for _, route := range routes {
				want[fmt.Sprintf("%d.0/%s/%s", version, shape, route)] = true
			}
		}
		if version != 60 && version != 61 && version != 64 {
			add("sibling", "anonymous", "istest")
		}
		if version != 59 {
			add("cross_scope", "anonymous", "istest")
		}
		if !slices.Contains([]int{52, 59, 60, 61, 62, 67}, version) {
			add("top_level_child", "saved")
		}
	}
	if len(rows) != len(want)+1 || !slices.Equal(rows[0], []string{"shape", "api", "route", "compiled", "outcome"}) {
		t.Fatal("invalid private superclass evidence")
	}
	for _, row := range rows[1:] {
		shape, api, route, outcome := row[0], row[1], row[2], row[4]
		key := api + "/" + shape + "/" + route
		if !want[key] {
			t.Fatalf("unexpected or duplicate capture %s", key)
		}
		delete(want, key)
		t.Run(key, func(t *testing.T) {
			compiled, err := strconv.ParseBool(row[3])
			if err != nil {
				t.Fatal(err)
			}
			if route == "anonymous" {
				parent := ""
				if shape == "cross_scope" {
					parent = "Parent.cls"
				}
				code, stderr := runNeighborAnonymous(t, api, dir, shape+".apex", parent)
				if compiled {
					if outcome != "executed" || code != 0 {
						t.Fatalf("native %s, Glade exit %d: %s", outcome, code, stderr)
					}
				} else if code != 1 || diagnosticPrefix.ReplaceAllString(strings.TrimSpace(stderr), "") != outcome {
					t.Fatalf("native compile rejection %q, Glade exit %d: %s", outcome, code, stderr)
				}
				return
			}

			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeClass := func(name, fixture string) {
				writeNeighborOverrideClass(t, root, name, api, readNeighborOverrideSource(t, dir, fixture))
			}
			switch shape + "/" + route {
			case "sibling/istest":
				writeClass("Probe", "sibling.cls")
			case "cross_scope/istest":
				writeClass("Parent", "Parent.cls")
				writeClass("Probe", "Probe.cls")
			case "top_level_child/saved":
				writeClass("Parent", "Parent.cls")
				writeClass("TopChild", "TopChild.cls")
			default:
				t.Fatalf("unknown capture %q", row)
			}
			if compiled && outcome == "deployed and test passed" {
				c := runSemaNativeTest(t, root, "Probe", 0)
				if c.MethodName != "probe" || c.Status != testreport.StatusPass {
					t.Fatalf("native Probe.probe passed, Glade returned %+v", c)
				}
				return
			}
			result, err := runCheck(context.Background(), []string{"--project", root, "--json", "--no-cache"}, io.Discard, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			var messages []string
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					messages = append(messages, d.Message)
				}
			}
			var want []string
			if !compiled {
				want = strings.Split(outcome, " | ")
			} else if outcome != "deployed" {
				t.Fatalf("unexpected deployment outcome %q", outcome)
			}
			if !slices.Equal(messages, want) {
				t.Fatalf("native compile diagnostics %q, Glade %q", want, messages)
			}
		})
	}
}
