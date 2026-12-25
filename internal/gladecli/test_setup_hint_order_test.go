package gladecli

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

type recordedWrite struct {
	stream, text string
}

type recordingWriter struct {
	stream string
	writes *[]recordedWrite
}

func (w recordingWriter) Write(p []byte) (int, error) {
	*w.writes = append(*w.writes, recordedWrite{w.stream, string(p)})
	return len(p), nil
}

// The setup hint searches every file of the project. A failed run prints its
// results first, in both output forms, and the hint after them.
func TestFailedRunPrintsItsReportBeforeTheSetupHint(t *testing.T) {
	root := t.TempDir()
	write := func(path, content string) { writeTestFile(t, filepath.Join(root, path), content) }
	const classes = "force-app/main/default/classes/"
	const meta = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	// Names a role the project has no file for, which the hint reports.
	write(classes+"Roles.cls", "public class Roles { public static List<UserRole> heads() { return [SELECT Id FROM UserRole WHERE DeveloperName = 'Head']; } }")
	write(classes+"Roles.cls-meta.xml", meta)
	write(classes+"RolesTest.cls", "@IsTest private class RolesTest { @IsTest static void fails() { System.assertEquals(1, 2); } }")
	write(classes+"RolesTest.cls-meta.xml", meta)

	hints := map[string]string{}
	for form, extra := range map[string][]string{"text": nil, "json": {"--json"}} {
		var writes []recordedWrite
		var stdout, stderr io.Writer = recordingWriter{"stdout", &writes}, recordingWriter{"stderr", &writes}
		args := append([]string{"test", "--project", root, "--no-serve", "--no-progress"}, extra...)
		if code := Run(context.Background(), args, stdout, stderr); code != 100 {
			t.Fatalf("%s: exit %d, %v", form, code, writes)
		}
		report, hint := -1, -1
		var errors strings.Builder
		for i, write := range writes {
			if write.stream == "stdout" {
				report = i
			} else {
				errors.WriteString(write.text)
				if hint < 0 && strings.Contains(write.text, "Hint: some failures") {
					hint = i
				}
			}
		}
		if report < 0 || hint < 0 {
			t.Fatalf("%s: no report or no hint: %v", form, writes)
		}
		if report > hint {
			t.Errorf("%s: the hint came before the end of the report", form)
		}
		all := errors.String()
		hints[form] = all[strings.Index(all, "Hint: some failures"):]
	}
	if hints["text"] != hints["json"] {
		t.Errorf("the hint differs between the forms:\n%q\n%q", hints["text"], hints["json"])
	}
}
