package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunDoctorReportsSupportedAPIWindow(t *testing.T) {
	useDoctorTestToolchain(t)
	for _, tc := range []struct {
		declared, status string
		inWindow         bool
	}{
		{declared: "49.0", status: "50.0 (requested 49.0)"},
		{declared: "50.0", status: "50.0 (in checked window: 50.0 to 68.0)", inWindow: true},
		{declared: "61.0", status: "61.0 (in checked window: 50.0 to 68.0)", inWindow: true},
		{declared: "62.0", status: "62.0 (in checked window: 50.0 to 68.0)", inWindow: true},
		{declared: "68.0", status: "68.0 (in checked window: 50.0 to 68.0)", inWindow: true},
	} {
		t.Run(tc.declared, func(t *testing.T) {
			root := t.TempDir()
			writeDoctorFixture(t, root, map[string]string{
				"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"` + tc.declared + `"}`,
				"glade.yml":         "project:\n  root: .\n  packageDirs: [force-app]\n",
				"force-app/main/default/classes/Ready.cls": "public class Ready {}",
			})
			t.Chdir(root)

			var human, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"doctor"}, &human, &stderr); code != 0 {
				t.Fatalf("doctor exit code = %d; stderr=%q", code, stderr.String())
			}
			if !strings.Contains(human.String(), tc.status) {
				t.Errorf("doctor output missing %q:\n%s", tc.status, human.String())
			}

			var out bytes.Buffer
			stderr.Reset()
			if code := Run(context.Background(), []string{"doctor", "--json"}, &out, &stderr); code != 0 {
				t.Fatalf("doctor --json exit code = %d; stderr=%q", code, stderr.String())
			}
			var got struct {
				SourceAPIStatus          string   `json:"sourceApiStatus"`
				SourceAPIInCheckedWindow bool     `json:"sourceApiInCheckedWindow"`
				Advisories               []string `json:"advisories"`
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("stdout was not JSON: %v\n%s", err, out.String())
			}
			if got.SourceAPIStatus != tc.status || got.SourceAPIInCheckedWindow != tc.inWindow {
				t.Errorf("status = %q, in window = %t; want %q, %t", got.SourceAPIStatus, got.SourceAPIInCheckedWindow, tc.status, tc.inWindow)
			}
			advisories := strings.Join(got.Advisories, "\n")
			if strings.Contains(advisories, "Historical Apex source") {
				t.Errorf("unexpected historical advisory: %q", advisories)
			}
			if floor := strings.Contains(advisories, "below the checked window floor 50.0"); floor == tc.inWindow {
				t.Errorf("floor notice = %t for %s: %q", floor, tc.declared, advisories)
			}
		})
	}
}
