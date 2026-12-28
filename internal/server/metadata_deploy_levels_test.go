package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func deployLevelPackage(t *testing.T, name string) (map[string]string, map[string]string) {
	t.Helper()
	const logic = "public class GdLogic { public static String label() {\n return 'ok';\n} }"
	const stamp = "trigger GdStamp on Account (before insert) {\n Trigger.new[0].Description = GdLogic.label();\n}"
	const read = "@IsTest private class GdReadTest { @IsTest static void reads() { Account a = new Account(Name='seed'); insert a; System.assertEquals('ok',[SELECT Description FROM Account WHERE Id=:a.Id].Description); } }"
	const control = "@IsTest private class GdControlTest { @IsTest static void control() { System.assert(true); } }"
	switch name {
	case "seed", "wrong_level":
		return map[string]string{"GdControlTest": control}, nil
	case "named", "good_RunLocalTests", "good_RunAllTestsInOrg":
		return map[string]string{"GdLogic": logic, "GdReadTest": read}, map[string]string{"GdStamp": stamp}
	case "miss_trigger":
		return nil, map[string]string{"GdStamp": stamp}
	case "partial_trigger":
		return nil, map[string]string{"GdStamp": strings.Replace(stamp, "Trigger.new[0].Description", "if (Trigger.new.size() > 1) {\n Trigger.new[0].Name = 'one';\n Trigger.new[1].Name = 'two';\n Trigger.new[0].Name = 'three';\n }\n Trigger.new[0].Description", 1)}
	case "fail_RunLocalTests", "fail_RunAllTestsInOrg":
		return map[string]string{"GdLogic": strings.Replace(logic, "'ok'", "'bad'", 1)}, nil
	case "low_RunLocalTests", "low_RunAllTestsInOrg":
		return map[string]string{"GdCold": "public class GdCold { public static Integer x() {\n Integer n = 2;\n return n;\n} }"}, nil
	case "dependent":
		return map[string]string{"GdControlTest": control, "GdLogic": strings.Replace(logic, "'ok'", "noSuchValue", 1), "GdUse": "public class GdUse { public static String text() { return GdLogic.label(); } }", "GdRelay": "public class GdRelay { public static String getText() { return GdUse.text(); } }"}, nil
	case "stored_dependent":
		return map[string]string{"GdLogic": strings.Replace(logic, "label()", "different()", 1)}, nil
	default:
		t.Fatal("unknown deployment", name)
		return nil, nil
	}
}

// NATIVE Metadata REST deploy and poll, metadata_deploy_levels/org.tsv.
func TestMetadataDeployLevelsNative(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "metadata_deploy_levels", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := deployProject(t, nil)
	if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	rows := strings.Split(strings.TrimRight(string(data), "\n"), "\n")[1:]
	if len(rows) != 52 {
		t.Fatalf("captured rows = %d, want 52", len(rows))
	}
	for i, line := range rows {
		fields := strings.Split(line, "\t")
		if len(fields) != 13 || fields[12] != "2" {
			t.Fatalf("org.tsv:%d needs two matching captures in 13 fields, got %d fields", i+2, len(fields))
		}
		api, name, options := fields[0], fields[1], fields[2]
		t.Run(api+"/"+name, func(t *testing.T) {
			classes, triggers := deployLevelPackage(t, name)
			body := deployPackageBody(t, api, options, classes, triggers, nil)
			base := gateBase(api) + "metadata/deployRequest"
			post := s.send("POST", base, body, map[string]string{"Content-Type": "multipart/form-data; boundary=B"})
			got := make([]string, 9)
			got[0] = fmt.Sprint(post.code)
			if post.code != 201 {
				var refusal []salesforceError
				if json.Unmarshal(post.raw, &refusal) != nil || len(refusal) == 0 {
					t.Fatalf("HTTP %d %s", post.code, post.raw)
				}
				got[8] = refusal[0].ErrorCode + ": " + refusal[0].Message
			} else {
				var created struct{ ID string }
				if err := json.Unmarshal(post.raw, &created); err != nil {
					t.Fatal(err)
				}
				get := s.send("GET", base+"/"+created.ID+"?includeDetails=true", nil, nil)
				type row struct {
					Name, MethodName, Message, FullName, Problem string
					NumLocations, NumLocationsNotCovered         int
				}
				var poll struct {
					DeployResult struct {
						Status                                                   string
						NumberTestsTotal, NumberTestsCompleted, NumberTestErrors int
						Details                                                  struct {
							ComponentFailures []row
							RunTestResult     struct{ Successes, Failures, CodeCoverage, CodeCoverageWarnings []row }
						}
					}
				}
				if get.code != 200 || json.Unmarshal(get.raw, &poll) != nil {
					t.Fatalf("poll: HTTP %d %s", get.code, get.raw)
				}
				result := poll.DeployResult
				tests := result.Details.RunTestResult
				join := func(rows []row, fn func(row) string) string {
					var out []string
					for _, r := range rows {
						out = append(out, fn(r))
					}
					sort.Strings(out)
					return strings.ReplaceAll(strings.Join(out, ";"), "\n", "\\n")
				}
				got[1] = result.Status
				got[2] = fmt.Sprintf("%d/%d/%d", result.NumberTestsTotal, result.NumberTestsCompleted, result.NumberTestErrors)
				got[3] = join(tests.Successes, func(r row) string { return r.Name + "." + r.MethodName })
				got[4] = join(tests.Failures, func(r row) string { return r.Name + "." + r.MethodName + "|" + r.Message })
				got[5] = join(tests.CodeCoverage, func(r row) string { return fmt.Sprintf("%s:%d/%d", r.Name, r.NumLocationsNotCovered, r.NumLocations) })
				got[6] = join(tests.CodeCoverageWarnings, func(r row) string {
					if r.Name == "" {
						r.Name = "None"
					}
					return r.Name + ": " + r.Message
				})
				got[7] = join(result.Details.ComponentFailures, func(r row) string { return r.FullName + "|" + r.Problem })
			}
			if answer, want := strings.Join(got, "\t"), strings.Join(fields[3:12], "\t"); answer != want {
				t.Errorf("org.tsv:%d\n got %q\nwant %q", i+2, answer, want)
			}
		})
	}
}
