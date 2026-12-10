package gladecli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigShowAndDoctorReportEventSubscriberOrder(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), "public class Probe {}")
	const order = "Pulse__e/Flow, Pulse__e/ApexTrigger"
	writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  eventSubscribers: ["+order+"]\n")
	checkReportedEventSubscriberOrder(t, root, order)
}

func checkReportedEventSubscriberOrder(t *testing.T, root, order string) {
	t.Helper()
	for _, tc := range []struct {
		args  []string
		label string
	}{
		{[]string{"config", "show"}, "test.eventSubscribers"},
		{[]string{"doctor"}, "Test event subscribers"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			var out, stderr bytes.Buffer
			if exit := Run(context.Background(), append(tc.args, "--project", root), &out, &stderr); exit != 0 {
				t.Fatalf("exit %d: %s", exit, stderr.String())
			}
			for _, line := range strings.Split(out.String(), "\n") {
				if strings.HasPrefix(line, tc.label) && strings.HasSuffix(line, order) {
					return
				}
			}
			t.Fatalf("missing %s with configured order in:\n%s", tc.label, out.String())
		})
	}
}
