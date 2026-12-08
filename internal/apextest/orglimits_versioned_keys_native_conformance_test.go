package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestOrgLimitsVersionedKeysNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/orglimits-versioned-keys"
	cases, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(cases)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("invalid case %q", line)
		}
		sources[fields[0]] = fields[2]
	}
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 176 || rows[0] != "id\tapi\troute\tobservation" {
		t.Fatalf("incomplete native matrix: %d", len(rows)-1)
	}
	binary := filepath.Join(t.TempDir(), "glade")
	cmd := exec.Command("go", "build", "-o", binary, "../../cmd/glade")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build glade: %v: %s", err, out)
	}
	projected := 0
	for _, line := range rows[1:] {
		if strings.HasPrefix(line, "helper-") || strings.HasPrefix(line, "trigger-count\t") || strings.HasPrefix(line, "map-shapes\t") {
			continue
		}
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 {
			t.Fatalf("invalid row: %q", line)
		}
		file, ok := sources[row[0]]
		if !ok {
			t.Fatalf("unknown row %q", row[0])
		}
		major, err := strconv.Atoi(strings.TrimSuffix(row[1], ".0"))
		if err != nil {
			t.Fatalf("invalid API %q", row[1])
		}
		// The coordinator identified these retained absences as org-specific.
		// Keep every row and compare all stable keys; the matched follow-up
		// rows below compare the disputed key exactly in the current org shape.
		orgSpecific := major >= 52 && (strings.HasPrefix(row[0], "orglimits-keys-without-try-") || row[0] == "orglimits-keys-test")
		if orgSpecific {
			projected++
		}
		decoded, err := strconv.Unquote(`"` + row[3] + `"`)
		if err != nil {
			t.Fatalf("invalid observation: %v", err)
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			switch row[2] {
			case "istest":
				var want []struct {
					Type    string `json:"exception_type"`
					Message string `json:"message"`
					Method  string `json:"method"`
					Status  string `json:"status"`
				}
				if err := json.Unmarshal([]byte(decoded), &want); err != nil || len(want) != 1 {
					t.Fatalf("invalid native outcome: %v", err)
				}
				name := strings.TrimSuffix(file, ".cls")
				path := filepath.Join(root, "force-app/main/default/classes", file)
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
				report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{name}})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatalf("unexpected run: %+v", report)
				}
				got := report.Suites[0].Cases[0]
				if got.Problem == nil || string(got.Status) != want[0].Status || got.MethodName != want[0].Method || got.Problem.Type != want[0].Type {
					t.Fatalf("native=%+v; Glade status=%s method=%s problem=%+v", want[0], got.Status, got.MethodName, got.Problem)
				}
				if orgSpecific {
					wantKeys := orgLimitsObservationKeys(t, want[0].Message)
					gotKeys := orgLimitsObservationKeys(t, got.Problem.ResultMessage())
					const disputed = "DailyFunctionsApiCallLimit"
					if slices.Contains(wantKeys, disputed) || !slices.Contains(gotKeys, disputed) {
						t.Fatalf("expected retained absence and follow-up presence for org-specific key")
					}
					gotKeys = slices.DeleteFunc(gotKeys, func(key string) bool { return key == disputed })
					if !slices.Equal(gotKeys, wantKeys) {
						t.Fatalf("non-org-specific keys differ: native=%q Glade=%q", wantKeys, gotKeys)
					}
				} else if got.Problem.ResultMessage() != want[0].Message {
					t.Fatalf("native=%q; Glade=%q", want[0].Message, got.Problem.ResultMessage())
				}
			case "anonymous":
				var want struct {
					Compiled  bool   `json:"compiled"`
					Success   bool   `json:"success"`
					Type      string `json:"exception_type"`
					Exception string `json:"exception"`
				}
				if err := json.Unmarshal([]byte(decoded), &want); err != nil || !want.Compiled || want.Success {
					t.Fatalf("invalid native outcome: %v", err)
				}
				if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, "exec", "--project", root, "--json", string(source))
				cmd.Env = append(os.Environ(), "GLADE_HOME="+filepath.Join(root, "glade-home"))
				var stderr strings.Builder
				cmd.Stderr = &stderr
				stdout, err := cmd.Output()
				exitErr, ok := err.(*exec.ExitError)
				if !ok || exitErr.ExitCode() != 1 {
					t.Fatalf("expected exec to exit with code 1, got %v", err)
				}
				wantMessage := want.Type + ": " + want.Exception
				if got, wantLine := stderr.String(), "glade: "+wantMessage+"\n"; got != wantLine {
					t.Errorf("stderr = %q, want %q", got, wantLine)
				}
				var envelope struct {
					Diagnostics []struct {
						Message string `json:"message"`
					} `json:"diagnostics"`
				}
				if err := json.Unmarshal(stdout, &envelope); err != nil {
					t.Fatalf("invalid exec JSON on stdout: %v", err)
				}
				if len(envelope.Diagnostics) != 1 || envelope.Diagnostics[0].Message != wantMessage {
					t.Errorf("stdout diagnostics = %v, want one diagnostic with message %q", envelope.Diagnostics, wantMessage)
				}
			default:
				t.Fatalf("unexpected route %q", row[2])
			}
		})
	}
	if projected != 18 {
		t.Fatalf("expected 18 org-specific rows, got %d", projected)
	}
	followup, err := os.ReadFile(filepath.Join(dir, "followup.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	followRows := strings.Split(strings.TrimSpace(string(followup)), "\n")
	if len(followRows) != 7 || followRows[0] != "api\tshape\tobservation" {
		t.Fatalf("incomplete matched follow-up")
	}
	for _, line := range followRows[1:] {
		row := strings.SplitN(line, "\t", 3)
		if len(row) != 3 {
			t.Fatalf("invalid follow-up row")
		}
		t.Run("followup/"+row[0]+"/"+row[1], func(t *testing.T) {
			file := "OrgLimitsKeysWithTry1Test.cls"
			if row[1] == "without-try" {
				file = "OrgLimitsKeysWithoutTry1Test.cls"
			} else if row[1] != "with-try" {
				t.Fatalf("invalid follow-up shape %q", row[1])
			}
			source, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil {
				t.Fatal(err)
			}
			name := "OrgLimitsShapeProbe"
			sourceText := strings.ReplaceAll(string(source), strings.TrimSuffix(file, ".cls"), name)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[0]))
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, sourceText)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[0]+"</apiVersion></ApexClass>")
			report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{name}})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected run: %+v", report)
			}
			got := report.Suites[0].Cases[0]
			want, ok := strings.CutPrefix(row[2], "System.AssertException: ")
			if !ok {
				t.Fatalf("invalid follow-up observation")
			}
			if got.Problem == nil || got.Problem.Type != "System.AssertException" || got.Problem.ResultMessage() != want || string(got.Status) != "fail" || got.MethodName != "probe" {
				t.Fatalf("follow-up=%q; Glade=%+v problem=%+v", want, got, got.Problem)
			}
		})
	}
}

func orgLimitsObservationKeys(t *testing.T, message string) []string {
	t.Helper()
	payload, ok := strings.CutPrefix(message, "Assertion Failed: OBS|")
	if !ok {
		t.Fatalf("invalid key observation: %q", message)
	}
	var keys []string
	if err := json.Unmarshal([]byte(payload), &keys); err != nil {
		t.Fatal(err)
	}
	return keys
}
