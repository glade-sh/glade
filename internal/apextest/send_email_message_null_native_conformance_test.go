package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSendEmailMessageNullNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	dir := filepath.Join("testdata", "conformance", "api53_54_changes")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	rows = slices.DeleteFunc(rows, func(row []string) bool {
		return row[0] != "email_null"
	})
	var apis []string
	for _, row := range rows {
		apis = append(apis, row[1])
	}
	if !slices.Equal(apis, releaseGateAPIs()) {
		t.Fatalf("expected native rows for APIs 50.0 through 68.0, got %v", apis)
	}
	const source = `@IsTest
private class EmailNull {
    @IsTest
    static void probe() {
        try {
            Messaging.SendEmailResult[] results = Messaging.sendEmailMessage(null, false);
            System.assert(false, 'Unexpected results: ' + results.size());
        } catch (Exception e) {
            System.assert(false, 'Unexpected caught exception: ' + e.getTypeName() + ': ' + e.getMessage());
        }
    }
}`
	for _, row := range rows {
		t.Run(row[1], func(t *testing.T) {
			want, ok := strings.CutPrefix(row[5], "probe=Fail ")
			wantType, wantMessage, hasMessage := strings.Cut(want, ": ")
			if row[0] != "email_null" || row[2] != "istest" || row[3] != "true" || row[4] != "Failed" || !ok || !hasMessage {
				t.Fatalf("invalid native row: %v", row)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row[1]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes/EmailNull.cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[6]+"</apiVersion></ApexClass>")
			report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected report: %+v", report)
			}
			got := report.Suites[0].Cases[0].Problem
			if got == nil || got.Type != wantType || got.ResultMessage() != wantMessage {
				t.Fatalf("native = %q, Glade = %+v", want, got)
			}
		})
	}
}
