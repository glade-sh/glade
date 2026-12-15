package gladecli

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE partner_lead_anonymous_access/org.tsv covers anonymous APIs 50.0–68.0.
// The additional selected field exercises the uncaptured projection.
func TestPartnerLeadAnonymousAccessNativeConformance(t *testing.T) {
	base := filepath.Join(criteriaSharingFixtures, "partner_lead_anonymous_access")
	rows := readCriteriaTSV(t, filepath.Join(base, "org.tsv"))
	for _, tc := range []struct {
		name, api         string
		extra, uncaptured bool
	}{
		{"62.0", "62.0", false, false},
		{"67.0", "67.0", false, false},
		{"50.0", "50.0", false, false},
		{"51.0", "51.0", false, false},
		{"52.0", "52.0", false, false},
		{"53.0", "53.0", false, false},
		{"54.0", "54.0", false, false},
		{"55.0", "55.0", false, false},
		{"56.0", "56.0", false, false},
		{"57.0", "57.0", false, false},
		{"58.0", "58.0", false, false},
		{"59.0", "59.0", false, false},
		{"60.0", "60.0", false, false},
		{"61.0", "61.0", false, false},
		{"63.0", "63.0", false, false},
		{"64.0", "64.0", false, false},
		{"65.0", "65.0", false, false},
		{"66.0", "66.0", false, false},
		{"68.0", "68.0", false, false},
		{"67.0-extra-field", "67.0", true, true},
	} {
		api := tc.api
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, tree := range []string{"project", "local-setup"} {
				source := filepath.Join(base, tree)
				if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					b, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					rel, err := filepath.Rel(source, path)
					if err != nil {
						return err
					}
					writeTestFile(t, filepath.Join(root, "force-app/main/default", rel), string(b))
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			config, err := os.ReadFile(filepath.Join(base, "project-scratch-def.json"))
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(config))
			project := func(version string) {
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+version+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			}
			db := filepath.Join(root, "state.sqlite")
			act := func(name string) string {
				t.Helper()
				script, err := os.ReadFile(filepath.Join(base, name+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				if name == "observe" && tc.extra {
					script = []byte(strings.ReplaceAll(string(script), "HasEditAccess FROM", "HasEditAccess,HasDeleteAccess FROM"))
				}
				if name == "setup-records" {
					script = []byte(strings.Replace(string(script), "a.IsPartner=true;", "a.put('IsPartner',true);", 1))
				}
				if name != "observe" {
					script = append(script, []byte("\nSystem.debug('OBS|done');")...)
				}
				return runCriteriaExec(t, root, db, string(script))
			}
			project("67.0")
			for _, step := range []string{"setup-user", "setup-records", "setup-reader"} {
				act(step)
			}
			for _, phase := range []string{"before", "after"} {
				if phase == "after" {
					project("67.0")
					act("grant")
				}
				project(api)
				want := ""
				for _, row := range rows {
					if row["id"] == phase && row["api"] == api && strings.EqualFold(row["route"], "anonymous") {
						want = row["outcome"]
					}
				}
				if tc.uncaptured {
					want = "first=0:missing:missing|second=0:missing:missing"
				} else if want == "" {
					t.Fatalf("missing native %s %s observation", api, phase)
				}
				if got := act("observe"); got != want {
					t.Errorf("%s: Glade=%q native=%q", phase, got, want)
				}
			}
		})
	}
}
