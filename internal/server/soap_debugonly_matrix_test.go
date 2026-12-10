package server

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestSOAPApexCLIPresetAPIMatrixNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/soap_debugonly/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("testdata/soap_debugonly/debug.apex")
	if err != nil {
		t.Fatal(err)
	}
	header, rows, ok := strings.Cut(strings.TrimSpace(string(data)), "\n")
	if !ok || header != "api|route|preset|categories|verbose|visible|heap" {
		t.Fatal("invalid SOAP Debugonly native table")
	}
	lines := strings.Split(rows, "\n")
	if len(lines) != 19 {
		t.Fatalf("captured %d API versions, want 19", len(lines))
	}
	for i, line := range lines {
		fields := strings.Split(line, "|")
		api := fmt.Sprintf("%d.0", 50+i)
		if len(fields) != 7 || fields[0] != api || fields[1] != "anonymous" || fields[2] != "DEBUGONLY" {
			t.Fatalf("invalid native SOAP Debugonly row for %s", api)
		}
		t.Run(api, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			defer handler.Close()
			raw := soapAnonymousDebugLog(t, handler, api, fields[2], string(source))
			versionLine, _, _ := strings.Cut(raw, "\n")
			if versionLine != api+" "+fields[3] {
				t.Error("SOAP category line differs from native")
			}
			if fmt.Sprint(strings.Contains(raw, "|FINE|verbose")) != fields[4] ||
				fmt.Sprint(strings.Contains(raw, "|DEBUG|visible")) != fields[5] {
				t.Error("SOAP severity filter differs from native")
			}
			if !strings.Contains(raw, "|DEBUG|visible &#124; &amp; &#124;\n") {
				t.Error("SOAP log did not use the captured pipe encoding")
			}
			var preamble strings.Builder
			for line := range strings.SplitSeq(strings.TrimSuffix(string(source), "\n"), "\n") {
				fmt.Fprintf(&preamble, "Execute Anonymous: %s\n", line)
			}
			if !strings.HasPrefix(raw, versionLine+"\n"+preamble.String()) {
				t.Error("SOAP source preamble differs from native")
			}
			heapLine := ""
			for line := range strings.SplitSeq(raw, "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "Maximum heap size: ") {
					heapLine = line
					break
				}
			}
			if !strings.HasSuffix(heapLine, " out of "+fields[6]) {
				t.Errorf("SOAP heap cap differs from native: %q", heapLine)
			}
		})
	}
}
