package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestReceiverChainCompileNativePresentation(t *testing.T) {
	const root = "../apextest/testdata/conformance/surf_collections_strings/neighbor-probes-r2"
	for _, probe := range []string{"exec/G6-25", "exec/G6-26", "G6-27"} {
		dir := filepath.Join(root, probe)
		rows := readSemaNativeTSV(t, dir, "org.tsv")
		for i, row := range rows[1:] {
			id, api, route := row[0], row[1], row[2]
			t.Run(id+"/"+api+"/"+route, func(t *testing.T) {
				t.Logf("NATIVE %s %s/org.tsv:%d %s %s", row[5], dir, i+2, route, api)
				want, position, ok := strings.Cut(row[5], " @ ")
				if !ok {
					t.Fatalf("missing compiler position in %q", row[5])
				}
				versionDir := filepath.Join(dir, "v"+strings.TrimSuffix(api, ".0"))
				if probe == "G6-27" {
					switch api {
					case "50.0", "62.0", "67.0", "68.0":
					default:
						// The same probe source is replayed at each added API.
						versionDir = filepath.Join(filepath.Dir(versionDir), "v50")
					}
				}
				if route == "anonymous" {
					code, stderr := runNeighborAnonymous(t, api, versionDir, "run.apex", "")
					wantStderr := fmt.Sprintf("glade: GLADESEMA027: %s %s\n", position, want)
					if code == 0 || stderr != wantStderr {
						t.Fatalf("exec exit=%d stderr=%q, want %q", code, stderr, wantStderr)
					}
					return
				}
				pattern := "*Named.cls"
				if route == "istest" {
					pattern = "*Test.cls"
				}
				classDir := "force-app/main/default/classes"
				paths, err := filepath.Glob(filepath.Join(versionDir, classDir, pattern))
				if err != nil || len(paths) != 1 {
					t.Fatalf("find %s fixture: %v %v", route, paths, err)
				}
				body, err := os.ReadFile(paths[0])
				if err != nil {
					t.Fatal(err)
				}
				project := t.TempDir()
				writeTestFile(t, filepath.Join(project, "sfdx-project.json"),
					fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				path := filepath.Join(project, classDir, filepath.Base(paths[0]))
				writeTestFile(t, path, string(body))
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				if route == "istest" {
					t.Run("test-compile-gate", func(t *testing.T) {
						var out, stderr bytes.Buffer
						args := []string{"test", "--project", project, "--json", "--no-cache", "--no-progress", "--no-serve"}
						code := Run(context.Background(), args, &out, &stderr)
						run, err := decodeTestRunJSON(out.Bytes())
						if code == 0 || err != nil || len(run.ExcludedClasses) != 1 {
							t.Fatalf("want one compile exclusion, exit=%d error=%v stdout=%q stderr=%q", code, err, out.String(), stderr.String())
						}
						excluded := run.ExcludedClasses[0]
						class := strings.TrimSuffix(filepath.Base(path), ".cls")
						if excluded.ClassName != class || excluded.Message != want || fmt.Sprintf("%d:%d", excluded.Line, excluded.Column) != position {
							t.Fatalf("want %s excluded with %q at %s, got %+v", class, want, position, excluded)
						}
					})
				}

				result, err := runCheck(context.Background(), []string{"--project", project, "--json", "--no-cache", "--no-progress"}, io.Discard, io.Discard)
				if len(result.Diagnostics) != 1 {
					t.Fatalf("want one compile error, got %+v (%v)", result.Diagnostics, err)
				}
				d := result.Diagnostics[0]
				if d.Severity != diagnostic.Error || d.Message != want || d.Range == nil || fmt.Sprintf("%d:%d", d.Range.Start.Line, d.Range.Start.Column) != position {
					t.Fatalf("want %q at %s, got %+v", want, position, d)
				}
			})
		}
	}
}

func TestSavedObjectAddDaysDiagnosticTargetsRejectedCall(t *testing.T) {
	const source = `@IsTest private class ObjectAddDaysTest {
    @IsTest static void probe() {
        Date valid = Date.today();
        Object stamp = valid;
        Object[] dates = new Object[]{valid.addDays(2), stamp.addDays(2)};
    }
}
`
	const want = "Method does not exist or incorrect signature: void addDays(Integer) from the type Object"
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	path := filepath.Join(project, "force-app/main/default/classes/ObjectAddDaysTest.cls")
	writeTestFile(t, path, source)
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")

	t.Run("check", func(t *testing.T) {
		result, err := runCheck(context.Background(), []string{"--project", project, "--json", "--no-cache", "--no-progress"}, io.Discard, io.Discard)
		if len(result.Diagnostics) != 1 {
			t.Fatalf("want one compile error, got %+v (%v)", result.Diagnostics, err)
		}
		d := result.Diagnostics[0]
		if d.Severity != diagnostic.Error || d.Message != want || d.Range == nil ||
			d.Range.Start.Line != 5 || d.Range.Start.Column != 63 || d.Range.End.Column != 70 {
			t.Fatalf("want %q on addDays at 5:63, got %+v", want, d)
		}
	})

	t.Run("test-compile-gate", func(t *testing.T) {
		var out, stderr bytes.Buffer
		args := []string{"test", "--project", project, "--json", "--no-cache", "--no-progress", "--no-serve"}
		code := Run(context.Background(), args, &out, &stderr)
		run, err := decodeTestRunJSON(out.Bytes())
		if code == 0 || err != nil || len(run.ExcludedClasses) != 1 {
			t.Fatalf("want one compile exclusion, exit=%d error=%v stdout=%q stderr=%q", code, err, out.String(), stderr.String())
		}
		d := run.ExcludedClasses[0]
		if d.ClassName != "ObjectAddDaysTest" || d.Message != want || d.Line != 5 || d.Column != 63 {
			t.Fatalf("want ObjectAddDaysTest excluded with %q at 5:63, got %+v", want, d)
		}
	})
}

func TestRunExecLocatesRejectedObjectField(t *testing.T) {
	const body = "Account account = new Account(Name = 'A');\nObject obj = account;\nString value = account?.Name + obj?.Name;"
	const want = "Variable does not exist: Name"
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	t.Run("anonymous", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"exec", "--project", root, body}, &stdout, &stderr); code != 1 ||
			stderr.String() != "glade: GLADESEMA027: 3:37 "+want+"\n" {
			t.Fatalf("exit=%d stdout=%q stderr=%q, want %q at 3:37", code, stdout.String(), stderr.String(), want)
		}
	})
	t.Run("accepted", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		source := strings.Replace(body, "Object obj", "Account obj", 1) + "\nSystem.assertEquals('AA', value);"
		if code := Run(context.Background(), []string{"exec", "--project", root, source}, &stdout, &stderr); code != 0 {
			t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
	})
	t.Run("test-compile-gate", func(t *testing.T) {
		path := filepath.Join(root, "force-app/main/default/classes/ObjectFieldTokenTest.cls")
		source := "@IsTest private class ObjectFieldTokenTest {\n@IsTest static void probe() {\n" + body + "\n}\n}\n"
		writeTestFile(t, path, source)
		writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")
		var out, stderr bytes.Buffer
		args := []string{"test", "--project", root, "--json", "--no-cache", "--no-progress", "--no-serve"}
		code := Run(context.Background(), args, &out, &stderr)
		run, err := decodeTestRunJSON(out.Bytes())
		if code == 0 || err != nil || len(run.ExcludedClasses) != 1 {
			t.Fatalf("want one compile exclusion, exit=%d error=%v stdout=%q stderr=%q", code, err, out.String(), stderr.String())
		}
		d := run.ExcludedClasses[0]
		if d.ClassName != "ObjectFieldTokenTest" || d.Message != want || d.Line != 5 || d.Column != 37 {
			t.Fatalf("want %q at 5:37, got %+v", want, d)
		}
	})
}
