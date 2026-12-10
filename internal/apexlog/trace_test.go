package apexlog

import (
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/profile"
	"github.com/glade-sh/glade/internal/trace"
)

func TestTraceDocumentConvertsMeasuredEvents(t *testing.T) {
	log := mustReadLogTestdata(t, "core.log")
	doc := TraceDocument(log)

	if doc.Format != trace.FormatChromeTraceEvent {
		t.Fatalf("doc format = %q, want %q", doc.Format, trace.FormatChromeTraceEvent)
	}

	var soqlEvent, dmlEvent, limitsEvent trace.Event
	foundSoql := false
	foundDml := false
	foundLimits := 0
	for _, event := range doc.TraceEvents {
		switch event.Name {
		case "apex.soql":
			soqlEvent = event
			foundSoql = true
		case "apex.dml.insert":
			dmlEvent = event
			foundDml = true
		case "apex.limits":
			limitsEvent = event
			foundLimits++
		}
	}
	if !foundSoql || !foundDml || foundLimits == 0 {
		t.Fatalf("missing measured event; foundSoql=%v foundDml=%v limits=%d", foundSoql, foundDml, foundLimits)
	}
	if rows, ok := soqlEvent.Args["rows"].(int); !ok || rows != 1 {
		t.Fatalf("soql rows = %#v", soqlEvent.Args["rows"])
	}
	if dmlRows, ok := dmlEvent.Args["rows"].(int); !ok || dmlRows != 1 {
		t.Fatalf("dml rows = %#v", dmlEvent.Args["rows"])
	}
	objects, _ := dmlEvent.Args["objects"].([]string)
	if len(objects) != 1 || objects[0] != "Account" {
		t.Fatalf("dml objects = %#v", objects)
	}

	if cpu, ok := limitsEvent.Args["cpuTimeMs"].(int); !ok || cpu != 7 {
		t.Fatalf("cpuTimeMs = %#v", limitsEvent.Args["cpuTimeMs"])
	}
	if heap, ok := limitsEvent.Args["heapSize"].(int); !ok || heap != 8120 {
		t.Fatalf("heapSize = %#v", limitsEvent.Args["heapSize"])
	}
}

func TestTraceDocumentKeepsGovernorWindows(t *testing.T) {
	// Counter lines from email_field_case.json, B03, API 62.0 anonymous.
	const input = `04:28:18.70 (70842797)|CUMULATIVE_LIMIT_USAGE
04:28:18.70 (70842797)|LIMIT_USAGE_FOR_NS|(default)|
  Number of SOQL queries: 0 out of 100
  Number of DML statements: 1 out of 150
04:28:18.70 (70842797)|CUMULATIVE_LIMIT_USAGE_END
04:28:18.179 (179521035)|CUMULATIVE_LIMIT_USAGE
04:28:18.179 (179521035)|LIMIT_USAGE_FOR_NS|(default)|
  Number of SOQL queries: 0 out of 100
  Number of DML statements: 2 out of 150
04:28:18.179 (179521035)|CUMULATIVE_LIMIT_USAGE_END
04:28:18.203 (203821873)|CUMULATIVE_LIMIT_USAGE
04:28:18.203 (203821873)|LIMIT_USAGE_FOR_NS|(default)|
  Number of SOQL queries: 1 out of 100
  Number of DML statements: 2 out of 150
04:28:18.203 (203821873)|CUMULATIVE_LIMIT_USAGE_END
`
	log, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	events := TraceDocument(log).TraceEvents
	want := []struct {
		timestamp int64
		soql      int
		dml       int
	}{
		{70842797, 0, 1},
		{179521035, 0, 2},
		{203821873, 1, 2},
	}
	if len(events) != len(want) {
		t.Fatalf("governor events = %d, want %d", len(events), len(want))
	}
	for i, window := range want {
		event := events[i]
		if event.Name != "apex.limits" || event.Timestamp != window.timestamp ||
			event.Args["namespace"] != "(default)" ||
			event.Args["soqlStatements"] != window.soql ||
			event.Args["dmlStatements"] != window.dml {
			t.Errorf("governor event %d = %#v, want %+v for (default)", i, event, window)
		}
	}
}

func TestTraceDocumentIntegrationWithProfile(t *testing.T) {
	log := mustReadLogTestdata(t, "core.log")
	doc := TraceDocument(log)
	report := profile.Analyze(doc)
	if report.Limits.SOQLQueries != 1 {
		t.Fatalf("SOQLQueries = %d, want 1", report.Limits.SOQLQueries)
	}
	if report.Limits.SOQLRows != 1 {
		t.Fatalf("SOQLRows = %d, want 1", report.Limits.SOQLRows)
	}
	if report.Limits.DML != 1 {
		t.Fatalf("DML = %d, want 1", report.Limits.DML)
	}
	if report.Limits.DMLRows != 1 {
		t.Fatalf("DMLRows = %d, want 1", report.Limits.DMLRows)
	}
	if report.Limits.CPUTimeMS != 7 {
		t.Fatalf("CPUTimeMS = %d, want 7", report.Limits.CPUTimeMS)
	}
	if report.Limits.HeapSize != 8120 {
		t.Fatalf("HeapSize = %d, want 8120", report.Limits.HeapSize)
	}
}

func mustReadLogTestdata(t *testing.T, name string) Log {
	t.Helper()
	data, err := os.ReadFile(strings.Join([]string{"testdata", name}, "/"))
	if err != nil {
		t.Fatal(err)
	}
	log, err := Parse(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func mustReadApexLog(t *testing.T, name string) Log {
	t.Helper()
	return mustReadLogTestdata(t, name)
}
