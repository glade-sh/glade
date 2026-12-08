package apextest

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPartnerAccountUpdateNativeConformance(t *testing.T) {
	family := filepath.Join(partnerAccountActivationFamily, "updates")
	cases := readNativeTSV(t, filepath.Join(family, "cases.tsv"))
	native := readNativeTSV(t, filepath.Join(family, "org.tsv"))
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		// The original 62.0 and 67.0 observations are repetitions 1 and 2.
		// The full sweep adds two independent observations at every version.
		wantRepeats := 2
		if major == 62 || major == 67 {
			wantRepeats = 4
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			classes := filepath.Join(root, "force-app/main/default/classes")
			copyTree(t, filepath.Join(family, "PartnerUpdateTest.cls"), filepath.Join(classes, "PartnerUpdateTest.cls"), api)
			copyTree(t, filepath.Join(partnerAccountActivationFamily, "project/classes/PartnerAccountActivationTest.cls-meta.xml"), filepath.Join(classes, "PartnerUpdateTest.cls-meta.xml"), api)
			copyTree(t, filepath.Join(partnerAccountActivationFamily, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"), api)
			index := loadTestIndex(t, root)
			if len(index.Types) != 1 || index.Types[0].EffectiveAPIVersion != api {
				t.Fatalf("expected one class at API %s", api)
			}
			methods := make(map[string]bool)
			for _, c := range cases {
				if c["api"] != api {
					continue
				}
				method := c["id"]
				if methods[method] {
					t.Fatalf("duplicate case %s", method)
				}
				methods[method] = true
				t.Run(method, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{"PartnerUpdateTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].MethodName != method {
						t.Fatalf("missing %s result: %+v", method, run.Summary())
					}
					tc := run.Suites[0].Cases[0]
					observation := "pass"
					if tc.Problem != nil {
						var ok bool
						_, observation, ok = strings.Cut(tc.Problem.Message, "Assertion Failed: OBS|")
						if !ok {
							t.Fatal(tc.Problem.Message)
						}
					} else if run.Summary().Passed != 1 {
						t.Fatalf("expected one passing control, got %+v", run.Summary())
					}
					repeats := map[string]bool{}
					for i, row := range native {
						if row["api"] != api || row["id"] != method {
							continue
						}
						rep := row["repetition"]
						n, err := strconv.Atoi(rep)
						if err != nil || strconv.Itoa(n) != rep || n < 1 || n > wantRepeats || repeats[rep] {
							t.Fatalf("unexpected repetition %s", rep)
						}
						repeats[rep] = true
						got, want := partnerBudgetOutcome(t, observation), partnerBudgetOutcome(t, row["observation"])
						if got != want {
							t.Errorf("updates/org.tsv:%d repetition %s: Glade %s, native %s", i+2, rep, observation, row["observation"])
						}
					}
					if len(repeats) != wantRepeats {
						t.Fatalf("found %d native repetitions, want %d", len(repeats), wantRepeats)
					}
				})
			}
			// Eighteen bulk shapes, two loops, a stale copy, and a control.
			if len(methods) != 22 {
				t.Fatalf("found %d cases at API %s, want 22", len(methods), api)
			}
		})
	}
}

// CPU milliseconds vary between independent native runs. Compare completion
// under budget and both limit readings after the Apex fixture checks every row.
func partnerBudgetOutcome(t *testing.T, observation string) string {
	t.Helper()
	if !strings.HasPrefix(observation, "cpu|") {
		return observation
	}
	fields := strings.Split(observation, "|")
	if len(fields) != 4 {
		t.Fatalf("invalid CPU observation %q", observation)
	}
	var values [3]int
	for i, field := range fields[1:] {
		n, err := strconv.Atoi(field)
		if err != nil {
			t.Fatal(err)
		}
		values[i] = n
	}
	if values[0] < 0 || values[0] >= values[2] {
		t.Fatalf("outside CPU budget: %s", observation)
	}
	return fmt.Sprintf("completed|%d|%d", values[1], values[2])
}
