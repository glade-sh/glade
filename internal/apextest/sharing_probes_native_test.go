package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestJobSharingNativeConformance compares what the jobs of a System.runAs
// block read and write with Salesforce: Queueable, future, batch and scheduled
// jobs and finalizers that Test.stopTest runs inside or after the block or that
// the end of the test runs, with each sharing keyword. gaps.tsv lists the
// observations that differ, with Glade's answer; most of them differ in the
// same way in the block itself (the rows of JsTX and the *Sync methods).
//
// NATIVE job sharing testdata/conformance/job_sharing/org.tsv isTest 50.0, 58.0, 59.0, 62.0, 67.0, 68.0
func TestJobSharingNativeConformance(t *testing.T) {
	sharingProbes{dir: "job_sharing", marker: "JSROWS", same: [][2]string{{"67.0", "68.0"}, {"50.0", "58.0"}}, apis: []string{"50.0", "59.0", "62.0", "67.0", "68.0"}, minimum: 5000}.run(t)
	// Only the JsT classes were captured at 58.0.
	sharingProbes{dir: "job_sharing", marker: "JSROWS", same: [][2]string{{"50.0", "58.0"}}, apis: []string{"58.0"}, subset: true, minimum: 3400}.run(t)
}

// TestSharingGrantsNativeConformance compares who sees and edits a record
// through shares, public groups, roles, owner sharing rules, account teams and
// the records below an Account, and which users a group or a share can name.
//
// NATIVE sharing grants testdata/conformance/sharing_grants/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestSharingGrantsNativeConformance(t *testing.T) {
	sharingProbes{dir: "sharing_grants", marker: "JGROWS", same: [][2]string{{"67.0", "68.0"}, {"62.0", "50.0"}}, apis: []string{"50.0", "62.0", "67.0", "68.0"}, minimum: 200}.run(t)
}

// TestSessionActivationInTestNativeConformance shows that a test cannot
// activate a permission set that needs a session.
//
// NATIVE session activation in a test testdata/conformance/session_activation_in_test/org.tsv isTest 50.0, 62.0, 67.0, 68.0
func TestSessionActivationInTestNativeConformance(t *testing.T) {
	sharingProbes{dir: "session_activation_in_test", marker: "JSROWS", same: [][2]string{{"67.0", "68.0"}, {"62.0", "50.0"}}, apis: []string{"62.0", "67.0"}, minimum: 30}.run(t)
}

// sharingProbes are test methods that end with an exception which carries what
// they saw, one "name=value" a line after the marker. project/ holds their
// sources, org.tsv the native outcomes, gaps.tsv the observations that differ,
// with Glade's answer. The rows of a pair in same are equal in the first
// version for every method of the second.
type sharingProbes struct {
	dir, marker string
	same        [][2]string
	subset      bool // Only classes in the capture ran at this API.
	apis        []string
	minimum     int // of compared observations in a version
}

func (probes sharingProbes) run(t *testing.T) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", probes.dir)
	native := map[string]map[string]string{} // api, class.method
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		for _, api := range strings.Split(row["api"], ",") {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			for _, method := range strings.Split(row["methods"], ",") {
				native[api][row["class"]+"."+method] = row["outcome"]
			}
		}
	}
	listed := map[string]bool{}
	gaps := map[string]string{} // api class.method observation
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Split(row["api"], ",") {
			listed[api] = true
			for _, tests := range strings.Fields(row["tests"]) {
				class, methods, _ := strings.Cut(tests, ":")
				for _, method := range strings.Split(methods, ",") {
					gaps[api+" "+class+"."+method+" "+row["observation"]] = row["glade"]
				}
			}
		}
	}
	for _, same := range probes.same {
		for id, outcome := range native[same[1]] {
			if native[same[0]][id] != outcome {
				t.Errorf("%s: the rows of %s and %s differ", id, same[0], same[1])
			}
		}
	}
	for _, api := range probes.apis {
		t.Run(api, func(t *testing.T) {
			project := sharingProbeProject(t, dir, api)
			compared, tests := 0, 0
			options := Options{NoDiskCache: true}
			gapAPI := api
			// The ledgers list the representative API for equal captures.
			for _, pair := range probes.same {
				if !listed[api] && pair[1] == api {
					gapAPI = pair[0]
				}
			}
			if probes.subset {
				for id := range native[api] {
					class, _, _ := strings.Cut(id, ".")
					if !slices.Contains(options.SelectedClasses, class) {
						options.SelectedClasses = append(options.SelectedClasses, class)
					}
				}
			}
			for _, suite := range Run(loadTestIndex(t, project), options).Suites {
				for _, test := range suite.Cases {
					id := test.ClassName + "." + test.MethodName
					outcome, found := native[api][id]
					if !found {
						t.Errorf("%s: no native row", id)
						continue
					}
					tests++
					message := "Pass"
					if test.Problem != nil {
						message = test.Problem.Message
					}
					want, got := probes.observations(outcome), probes.observations(message)
					for name := range got {
						if gap, known := gaps[gapAPI+" "+id+" "+name]; known && gap == got[name] {
							continue
						}
						if _, found := want[name]; !found {
							t.Errorf("%s: %s = %q, Salesforce has no such observation", id, name, got[name])
						}
					}
					for name, value := range want {
						compared++
						gap, known := gaps[gapAPI+" "+id+" "+name]
						switch {
						case known && got[name] == value:
							t.Errorf("%s: %s matches Salesforce now; remove it from gaps.tsv", id, name)
						case got[name] != value && (!known || got[name] != gap):
							t.Errorf("%s: %s = %q, want %q", id, name, got[name], value)
						}
					}
				}
			}
			if tests != len(native[api]) || compared < probes.minimum {
				t.Errorf("compared %d observations of %d tests, want %d tests", compared, tests, len(native[api]))
			}
		})
	}
}

// probeRecordID is a record id in an exception text, which the probes cut
// off after 70 characters. The rows have <id> for a whole id.
var (
	probeRecordID = regexp.MustCompile(`( with id | record ').*`)
	probeUserID   = regexp.MustCompile(`(user or group: )\w+`)
)

// observations reads the lines "name=value" of a probe. Any other outcome is
// one observation. The two runners name an exception differently.
func (probes sharingProbes) observations(message string) map[string]string {
	message = strings.ReplaceAll(message, "\n", `\n`)
	_, lines, found := strings.Cut(message, probes.marker)
	if !found {
		return map[string]string{"outcome": strings.TrimPrefix(message, "System.AsyncException: ")}
	}
	observations := map[string]string{}
	for _, line := range slices.DeleteFunc(strings.Split(lines, `\n`), func(line string) bool { return line == "" }) {
		name, value, _ := strings.Cut(line, "=")
		observations[name] = probeUserID.ReplaceAllString(probeRecordID.ReplaceAllString(value, "$1"), "$1<id>")
	}
	return observations
}

func sharingProbeProject(t *testing.T, dir, api string) string {
	t.Helper()
	project := t.TempDir()
	writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	source := filepath.Join(dir, "project")
	if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(source, path)
		if err == nil {
			writeFile(t, filepath.Join(project, name), strings.ReplaceAll(string(raw), "__API__", api))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return project
}
