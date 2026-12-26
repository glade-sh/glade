package gladecli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/playground"
	"github.com/glade-sh/glade/internal/testreport"
)

const (
	localTestingDoc = "docs/LOCAL_TESTING.md"
	apiGapsDoc      = "docs/conformance/v040-apiver-gaps.md"
)

var docCodeFence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

func TestDocumentedApexExamples(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	fixturePath := filepath.Join(root, "internal", "apextest", "testdata", "conformance", "configured_permissions", "cases.json")
	t.Chdir(t.TempDir())
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")

	// An Apex fence without a dedicated check runs as an anonymous program.
	type example struct {
		path   string
		number int
	}
	special := map[example]func(*testing.T, string){
		{"docs/APEX_LANGUAGE_COMPATIBILITY.md", 1}: checkDocumentedApexRejection,
		{"docs/CONFIG.md", 1}:                      runDocumentedHeapCalibration,
		{"docs/RELEASE_NOTES.md", 1}:               runDocumentedInAProject,
		{localTestingDoc, 1}: func(t *testing.T, source string) {
			runDocumentedPermissionCheck(t, source, fixturePath)
		},
		{apiGapsDoc, 1}: func(t *testing.T, source string) {
			checkDocumentedAccountCount(t, source)
			runDocumentedToolingProbe(t, source)
		},
		{apiGapsDoc, 2}: func(t *testing.T, source string) {
			queryFile := filepath.Join(root, "internal/server/testdata/conformance/rest-api-window/query.soql")
			runDocumentedQueryCallouts(t, source, queryFile)
		},
	}
	seen := make(map[example]bool)
	checkFile := func(path string) error {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			return err
		}
		if path == localTestingDoc {
			t.Run(path+"/RefinementServiceTest", func(t *testing.T) {
				runDocumentedRefinementTest(t, string(raw))
			})
		}
		var fence, language string
		var source strings.Builder
		var start, number int
		for lineIndex, line := range strings.Split(string(raw), "\n") {
			match := docCodeFence.FindStringSubmatch(line)
			if fence == "" {
				if match != nil {
					fence = match[1]
					language = strings.TrimSpace(match[2])
					start = lineIndex + 1
				}
				continue
			}
			if match != nil && strings.HasPrefix(match[1], fence) && strings.TrimSpace(match[2]) == "" {
				if strings.EqualFold(language, "apex") {
					number++
					key := example{path, number}
					code := strings.TrimSpace(source.String())
					t.Run(fmt.Sprintf("%s:%d", path, start), func(t *testing.T) {
						if code == "" {
							t.Fatal("empty Apex example")
						}
						if check := special[key]; check != nil {
							seen[key] = true
							check(t, code)
							return
						}
						var stdout, stderr bytes.Buffer
						if exit := Run(t.Context(), []string{"exec", "--json", "--", code}, &stdout, &stderr); exit != 0 {
							t.Fatalf("anonymous example exited %d: %s%s", exit, stdout.String(), stderr.String())
						}
					})
				}
				fence = ""
				source.Reset()
			} else if strings.EqualFold(language, "apex") {
				source.WriteString(line)
				source.WriteByte('\n')
			}
		}
		if fence != "" && strings.EqualFold(language, "apex") {
			return fmt.Errorf("%s:%d: unclosed Apex fence", path, start)
		}
		return nil
	}

	if err := checkFile("README.md"); err != nil {
		t.Fatal(err)
	}
	err = fs.WalkDir(os.DirFS(root), "docs", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(path), ".md") {
			return checkFile(path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for key := range special {
		if !seen[key] {
			t.Errorf("%s: missing Apex example %d", key.path, key.number)
		}
	}
}

func runDocumentedHeapCalibration(t *testing.T, source string) {
	t.Helper()
	root := documentedRESTProbeProject(t)
	const class = "HeapSeedGateTest"
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), source)
	var stdout, stderr bytes.Buffer
	args := []string{"test", "--project", root, "--class", class, "--method", "sample", "--json", "--no-progress", "--no-cache", "--no-serve"}
	if exit := Run(t.Context(), args, &stdout, &stderr); exit != exitTestFailed {
		t.Fatalf("expected the calibration assertion to fail, got exit %d: %s%s", exit, stdout.String(), stderr.String())
	}
	var report testreport.Run
	decodeCLIEnvelopeData(t, stdout.Bytes(), "test", &report)
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected exactly one calibration test: %s", stdout.String())
	}
	// NATIVE heap_throw_point/recapture/seed/org.tsv:241 @IsTest 67.0.
	result := report.Suites[0].Cases[0]
	if result.Status != testreport.StatusFail || result.Problem == nil ||
		result.Problem.Type != "System.AssertException" || result.Problem.Message != "Assertion Failed: seed=180" {
		t.Fatalf("unexpected calibration result: %s", stdout.String())
	}
}

func runDocumentedRefinementTest(t *testing.T, markdown string) {
	t.Helper()
	command := regexp.MustCompile("(?m)^glade test --project \\. --class RefinementServiceTest --method [^\\n]+$")
	matches := command.FindAllString(markdown, -1)
	if len(matches) != 1 {
		t.Fatalf("expected one Refinement Service method command, found %d", len(matches))
	}

	ws, err := playground.OpenWorkspace(playground.WorkspaceOptions{DataRoot: t.TempDir(), ID: "default"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ws.LoadExample("refinement-service"); err != nil {
		t.Fatal(err)
	}
	t.Chdir(ws.ProjectRoot)

	args := strings.Fields(matches[0])[1:]
	runDocumentedPassingTest(t, append(args, "--no-progress", "--no-cache", "--no-serve"))
}

func checkDocumentedApexRejection(t *testing.T, source string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Run(t.Context(), []string{"exec", "--", source}, &stdout, &stderr)
	const diagnostic = "GLADESEMA_ANONYMOUS_PARSE: identifier name is reserved: currency at byte 7"
	if exit != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), diagnostic) {
		t.Fatalf("expected %q and exit 1, got exit %d: %s%s", diagnostic, exit, stdout.String(), stderr.String())
	}

	textDiagnostic := stderr.String()
	stdout.Reset()
	stderr.Reset()
	exit = Run(t.Context(), []string{"exec", "--json", "--", source}, &stdout, &stderr)
	if exit != 1 || stderr.String() != textDiagnostic {
		t.Fatalf("expected exit 1 and stderr %q in JSON mode, got exit %d and stderr %q", textDiagnostic, exit, stderr.String())
	}
	requireCommandJSONFailure(t, stdout.Bytes(), "exec", textDiagnostic)
}

func runDocumentedPermissionCheck(t *testing.T, source, fixturePath string) {
	t.Helper()
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Files map[string]string }
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [Synthetic_Access]\n")
	metadata := filepath.Join(root, "force-app", "main", "default")
	for name, data := range fixture.Files {
		if !strings.HasPrefix(name, "classes/") {
			writeTestFile(t, filepath.Join(metadata, filepath.FromSlash(name)), data)
		}
	}

	const className = "DocumentedPermissionTest"
	writeTestFile(t, filepath.Join(metadata, "classes", className+".cls"),
		"@IsTest private class "+className+" {\n @IsTest static void permitsConfiguredUser() {\n"+source+"\n }\n}\n")
	runDocumentedPassingTest(t, []string{"test", "--project", root, "--class", className, "--json", "--no-progress", "--no-cache", "--no-serve"})
}

// runDocumentedInAProject runs an example that saves records: without a project
// there is no org to save them in.
func runDocumentedInAProject(t *testing.T, source string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	var stdout, stderr bytes.Buffer
	if exit := Run(t.Context(), []string{"exec", "--project", root, "--json", "--", source}, &stdout, &stderr); exit != 0 {
		t.Fatalf("example with records exited %d: %s%s", exit, stdout.String(), stderr.String())
	}
}

func checkDocumentedAccountCount(t *testing.T, source string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	var stdout, stderr bytes.Buffer
	if exit := Run(t.Context(), []string{"exec", "--project", root, "--json", "--", source}, &stdout, &stderr); exit != 0 {
		t.Fatalf("anonymous count query exited %d: %s%s", exit, stdout.String(), stderr.String())
	}
	var data struct{ Debug []string }
	decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &data)
	if len(data.Debug) != 1 || data.Debug[0] != "0" {
		t.Fatalf("expected count 0 in a clean org, got %q", data.Debug)
	}
}

func runDocumentedPassingTest(t *testing.T, args []string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if exit := Run(t.Context(), args, &stdout, &stderr); exit != 0 {
		t.Fatalf("glade %s exited %d: %s%s", strings.Join(args, " "), exit, stdout.String(), stderr.String())
	}
	var report struct {
		Data struct {
			Summary struct{ Total, Passed int }
		}
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if summary := report.Data.Summary; summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("expected one executed and passing Apex test: %s", stdout.String())
	}
}
