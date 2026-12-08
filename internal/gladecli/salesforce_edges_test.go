package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestExecSavedPublishDiagnosticsFromNativeRows(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/event_publish_unknown"
	for _, tc := range []struct {
		name, api, source, want string
	}{
		// api67/named.tsv, account.
		{"Account", "67.0", "account.apex", "Argument must be a Platform Event sObject type."},
		// file-event-lists/org.tsv, R3G1-23_file-empty_named_56.
		{"FileEventList", "56.0", "file-event-lists/file-empty.apex", "Method does not exist or incorrect signature: void publish(List<FileEvent>) from the type EventBus"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(fixture, tc.source))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+tc.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app", "main", "default", "classes", "PublishProbe.cls")
			writeTestFile(t, path, "public class PublishProbe { public static void run() {\n"+string(body)+"\n} }")
			writeTestFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+tc.api+`</apiVersion><status>Active</status></ApexClass>`)
			err = runExec(context.Background(), []string{"--project", root, "--json", "PublishProbe.run();"}, io.Discard)
			if err == nil || !strings.HasSuffix(err.Error(), tc.want) {
				t.Fatalf("saved publish error = %v, want native diagnostic %q", err, tc.want)
			}
		})
	}
}

// The flow_action_namespace API 62 capture deploys the subscriber flow with
// its managed action installed and passes Q3ActTest.prefixed.
func TestCheckFlowActionFromInstalledPackage(t *testing.T) {
	const root = "../apextest/testdata/conformance/flow_action_namespace/project/sub"
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &stdout, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("decode check report: %v (%s)", err, stderr.String())
	}
	if code != 0 {
		t.Fatalf("native deployed flow with its managed action, exit %d: %+v", code, report.Diagnostics)
	}
	for _, d := range report.Diagnostics {
		if d.Severity == diagnostic.Error {
			t.Errorf("flow with installed action produced compile error: %+v", d)
		}
	}
}
