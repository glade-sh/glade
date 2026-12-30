package apextest

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	implicitSharingID   = regexp.MustCompile(`with id \w{15,18}`)
	implicitSharingCase = regexp.MustCompile(`following cases\.: \d+`) // Glade numbers a Case without zeros in front.
)

// A grant on a Contact, Case or Opportunity opens its Account for reading. The
// owner of an Account, a share, a team and an owner rule give the level that they
// hold for each kind of child, whatever the sharing model of Account. gaps.tsv
// lists each line that differs, with the exact text of both sides. They have two
// causes: a user cannot update a public Account in user mode after the same test
// changed its owner, for a reason that is not known, and at 50.0 Glade throws for a
// partial delete of a Case without the delete permission.
//
// NATIVE implicit_sharing/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestImplicitSharingNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/implicit_sharing"
	type run struct{ account, api string }
	type line struct {
		run
		id, name string
	}
	lines := func(into map[line]string, at run, id, outcome string) {
		if _, seen, found := strings.Cut(outcome, "SHROWS"); found {
			outcome = seen
		} else if _, seen, found := strings.Cut(outcome, "OBS "); found {
			outcome = seen
		}
		for _, text := range strings.Split(strings.TrimSpace(strings.ReplaceAll(outcome, `\n`, "\n")), "\n") {
			name, answer, _ := strings.Cut(text, ":")
			answer = implicitSharingID.ReplaceAllString(strings.TrimSpace(answer), "with id ID")
			into[line{at, id, name}] = implicitSharingCase.ReplaceAllString(answer, "following cases.: NUMBER")
		}
	}
	native := map[run]map[line]string{}
	classes := map[run][]string{}
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "account,id,apis,route,outcome") {
		for api := range strings.FieldsSeq(row[2]) {
			at := run{row[0], api}
			if native[at] == nil {
				native[at] = map[line]string{}
			}
			lines(native[at], at, row[1], row[4])
			if class, _, _ := strings.Cut(row[1], "."); !slices.Contains(classes[at], class) {
				classes[at] = append(classes[at], class)
			}
		}
	}
	gaps := map[line][2]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "account,id,line,apis,native,glade") {
			for api := range strings.FieldsSeq(row[3]) {
				gaps[line{run{row[0], api}, row[1], row[2]}] = [2]string{row[4], row[5]}
			}
		}
	}
	for _, account := range []string{"Private", "Read", "ReadWrite"} {
		t.Run(account, func(t *testing.T) {
			runConformanceAPIVersions(t, []string{"50.0", "62.0", "67.0", "68.0"}, func(t *testing.T, api string) {
				at := run{account, api}
				project := sharingProbeProject(t, dir, api)
				model := filepath.Join(project, "force-app/main/default/objects/Account/Account.object-meta.xml")
				body, err := os.ReadFile(model)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, model, strings.Replace(string(body), ">Private<", ">"+account+"<", 1))
				report := Run(loadTestIndex(t, project), Options{NoDiskCache: true, SelectedClasses: classes[at]})
				for _, excluded := range report.ExcludedClasses {
					t.Fatalf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
				}
				glade := map[line]string{}
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						outcome := "passed"
						if c.Problem != nil {
							outcome = c.Problem.Message
						}
						lines(glade, at, c.ClassName+"."+c.MethodName, outcome)
					}
				}
				keys := maps.Clone(native[at])
				maps.Copy(keys, glade)
				for key := range gaps {
					if key.run == at {
						keys[key] = ""
					}
				}
				for key := range keys {
					want, asked := native[at][key]
					got, answered := glade[key]
					if !asked {
						want = "(no line)"
					}
					if !answered {
						got = "(no line)"
					}
					gap, listed := gaps[key]
					switch {
					case listed && want == got:
						t.Errorf("%v: listed in gaps.tsv and answers like Salesforce: %q", key, got)
					case listed && gap != [2]string{want, got}, !listed && want != got:
						t.Errorf("DIFFERS\t%s\t%s\t%s\t%s\t%s\t%s", account, key.id, key.name, api, want, got)
					}
				}
			})
		})
	}
}

// No row has code below API 50.0. It keeps the answers of 0.5.4 where Salesforce
// refuses more or lets a user delete more.
// Asked of the tag v0.5.4 with this fixture at 49.0: every AccountShare was saved,
// and a delete by the role above the owner threw "Access to record '...' denied",
// for a Case "Access to entity 'Case' denied".
func TestImplicitSharingRefusalsBefore50(t *testing.T) {
	const dir = "testdata/conformance/implicit_sharing"
	for _, account := range []string{"Private", "Read", "ReadWrite"} {
		t.Run(account, func(t *testing.T) {
			project := sharingProbeProject(t, dir, "49.0")
			model := filepath.Join(project, "force-app/main/default/objects/Account/Account.object-meta.xml")
			body, err := os.ReadFile(model)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, model, strings.Replace(string(body), ">Private<", ">"+account+"<", 1))
			selected := []string{"ShMsgTest"}
			if account == "Private" {
				selected = append(selected, "ShDelTest")
			}
			seen := 0
			for _, suite := range Run(loadTestIndex(t, project), Options{NoDiskCache: true, SelectedClasses: selected}).Suites {
				for _, c := range suite.Cases {
					outcome := ""
					if c.Problem != nil {
						outcome = c.Problem.Message
					}
					seen++
					switch id := c.ClassName + "." + c.MethodName; {
					case c.ClassName == "ShMsgTest":
						// Every AccountShare is saved.
						if !strings.HasSuffix(outcome, "OBS success") {
							t.Errorf("%s: %s", id, outcome)
						}
					case strings.HasSuffix(id, "_boss_plain"):
						// The refused delete throws.
						if !strings.HasSuffix(outcome, " denied") {
							t.Errorf("%s: %s", id, outcome)
						}
					}
				}
			}
			if seen != 12 && seen != 20 {
				t.Errorf("%d tests ran", seen)
			}
		})
	}
}
