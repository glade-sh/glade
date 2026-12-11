package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/testreport"
)

// Native Salesforce prints Apex data verbatim, so Glade never rewrites program
// output, whether it is credential-shaped or equal to a local credential.

func TestCapturedNullCredentialRowBeforeFinalContainer(t *testing.T) {
	rows, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "capi4_output_json", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var row string
	for _, line := range strings.Split(string(rows), "\n") {
		if strings.HasPrefix(line, "ConnectApi.OrderSummaryAuthorizationOutput\t") {
			row = line
		}
	}
	fields := strings.Split(row, "\t")
	if len(fields) != 4 || fields[1] != `{"accessToken":null}` {
		t.Fatal("captured row not found")
	}
	message := "Assertion Failed: OBSERVED|" + strings.Join(fields, "|") + "\n" + `{"rows":3,"status":"ok"}`
	run := testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{{
		MethodName: "capture", Status: testreport.StatusFail, Reason: testreport.ReasonAssertion,
		Problem: &testreport.Problem{Type: "System.AssertException", Message: message},
	}}}}}
	var report, envelope bytes.Buffer
	if err := testreport.WriteJSON(&report, run); err != nil {
		t.Fatal(err)
	}
	if err := writeTestJSONEnvelope(&envelope, run, ""); err != nil {
		t.Fatal(err)
	}
	var artifact testreport.Run
	var cli struct{ Data testreport.Run }
	if json.Unmarshal(report.Bytes(), &artifact) != nil || json.Unmarshal(envelope.Bytes(), &cli) != nil {
		t.Fatal("report is not valid JSON")
	}
	for _, got := range []string{artifact.Suites[0].Cases[0].Problem.Message, cli.Data.Suites[0].Cases[0].Problem.Message} {
		if got != message {
			t.Errorf("assertion message = %q, want %q", got, message)
		}
	}
	var console bytes.Buffer
	if err := testreport.WriteConsole(&console, run); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(console.String(), `{"accessToken":null}`) {
		t.Error("console report rewrote the captured null value")
	}
}

func TestApexDebugOutputMatchesNative(t *testing.T) {
	const known = "known-runtime-fixture"
	t.Setenv("SF_ACCESS_TOKEN", known)
	payload := `{"accessToken":null,"password":"field value","sessionId":"abc","note":"password=fixture"}`
	source := "System.debug('" + payload + "'); System.debug('token " + known + " end');"
	want := []string{payload, "token " + known + " end"}

	t.Run("raw log", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"exec", "--dry-run", "--debug-log", "raw", source}, &stdout, &stderr); code != 0 {
			t.Fatalf("exec exit code = %d", code)
		}
		log, err := apexlog.Parse(&stdout)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, entry := range log.Entries {
			if entry.Kind == apexlog.EntryUserDebug {
				got = append(got, entry.Data.DebugMessage)
			}
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("raw USER_DEBUG = %q, want %q", got, want)
		}
	})
	t.Run("summary", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		logPath := filepath.Join(t.TempDir(), "exec.apexlog")
		if code := Run(context.Background(), []string{"exec", "--dry-run", "--log-out", logPath, source}, &stdout, &stderr); code != 0 {
			t.Fatalf("exec exit code = %d", code)
		}
		for _, line := range want {
			if !strings.Contains(stdout.String(), "USER_DEBUG "+line+"\n") {
				t.Errorf("summary is missing native debug line %q:\n%s", line, stdout.String())
			}
		}
	})
	t.Run("json", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"exec", "--dry-run", "--json", source}, &stdout, &stderr); code != 0 {
			t.Fatalf("exec exit code = %d", code)
		}
		if !bytes.Contains(stdout.Bytes(), []byte(mustJSONString(t, payload))) || !bytes.Contains(stdout.Bytes(), []byte("token "+known+" end")) {
			t.Errorf("exec JSON debug output is not native:\n%s", stdout.String())
		}
	})
	t.Run("debug parse", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "input.apexlog")
		writeTestFile(t, path, "64.0 APEX_CODE,DEBUG\n00:00:00.001 (1)|USER_DEBUG|[1]|DEBUG|"+payload+"\n")
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"debug", "parse", "--log", path, "--json"}, &stdout, &stderr); code != 0 {
			t.Fatalf("debug exit code = %d", code)
		}
		if !bytes.Contains(stdout.Bytes(), []byte(mustJSONString(t, payload))) {
			t.Errorf("debug parse rewrote the Salesforce log:\n%s", stdout.String())
		}
	})
}

func mustJSONString(t *testing.T, s string) string {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Trim(string(data), `"`)
}

func TestCapturedAuthResponseAssertionReports(t *testing.T) {
	rows, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", "auth_response_fields", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.SplitN(row, "\t", 3)
		t.Run(fields[0]+"/"+fields[1], func(t *testing.T) {
			message := "Assertion Failed: OBSERVED|" + fields[1] + "|" + fields[2]
			run := testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{{
				MethodName: fields[1], Status: testreport.StatusFail, Reason: testreport.ReasonAssertion,
				Problem: &testreport.Problem{Type: "System.AssertException", Message: message},
			}}}}}
			var report, envelope, stopped bytes.Buffer
			if err := testreport.WriteJSON(&report, run); err != nil {
				t.Fatal(err)
			}
			if err := writeTestJSONEnvelope(&envelope, run, ""); err != nil {
				t.Fatal(err)
			}
			if err := writeWatchStoppedEventWithReason("cancelled", 1, run, &stopped); err != nil {
				t.Fatal(err)
			}
			var watchReport struct{ Tests []testreport.Case }
			if err := json.Unmarshal(stopped.Bytes(), &watchReport); err != nil {
				t.Fatal(err)
			}
			var artifact testreport.Run
			var cli struct {
				Data  testreport.Run
				Tests []testreport.Case
			}
			if err := json.Unmarshal(report.Bytes(), &artifact); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(envelope.Bytes(), &cli); err != nil {
				t.Fatal(err)
			}
			for _, result := range []testreport.Case{artifact.Suites[0].Cases[0], cli.Data.Suites[0].Cases[0], cli.Tests[0], watchReport.Tests[0]} {
				if result.Problem.Message != message {
					t.Error("JSON report changed captured assertion data")
				}
			}
			for _, write := range []testreport.ReporterFunc{testreport.WriteConsole, testreport.WriteJUnitXML, testreport.WriteGitHubAnnotations,
				func(w io.Writer, r testreport.Run) error {
					return testreport.WriteHTML(w, r, testreport.HTMLReportOptions{})
				},
			} {
				var out bytes.Buffer
				if err := write(&out, run); err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(html.UnescapeString(out.String()), message) {
					t.Error("rendered report changed captured assertion data")
				}
			}
		})
	}
}

func TestReportMasksOnlyAssertionMapKeys(t *testing.T) {
	const known = "known-report-fixture"
	t.Setenv("SF_ACCESS_TOKEN", known)
	message := `Expected: {"` + known + `":1,"other-` + known + `":2}, Actual: {"password":"field value","note":"password=fixture"}`
	run := testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{
		{Status: testreport.StatusFail, Reason: testreport.ReasonAssertion, Problem: &testreport.Problem{Type: "System.AssertException", Message: message}},
		{Status: testreport.StatusRuntimeError, Problem: &testreport.Problem{Type: "System.CalloutException", Message: message}},
	}}}}
	var buf bytes.Buffer
	if err := testreport.WriteJSON(&buf, run); err != nil {
		t.Fatal(err)
	}
	var result testreport.Run
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	for _, testCase := range result.Suites[0].Cases {
		want := message
		if testCase.Reason == testreport.ReasonAssertion {
			want = strings.ReplaceAll(message, known, "[REDACTED]")
		}
		if testCase.Problem.Message != want {
			t.Errorf("%s message did not match its report policy", testCase.Problem.Type)
		}
	}
}
