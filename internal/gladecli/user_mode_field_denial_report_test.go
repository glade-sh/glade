package gladecli

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestUserModeFieldDenialReportNativeConformance(t *testing.T) {
	body, err := os.ReadFile("testdata/conformance/user-mode-field-denial-trailing-space/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	if len(rows) != 6 {
		t.Fatalf("expected five denial observations, got %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		cells := strings.SplitN(row, "\t", 6)
		t.Run(cells[4], func(t *testing.T) {
			var native []struct {
				Type    string `json:"exception_type"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal([]byte(cells[5]), &native); err != nil || len(native) != 1 {
				t.Fatalf("invalid native observation: %v: %s", err, cells[5])
			}
			raw := native[0].Message + " "
			problem := &testreport.Problem{Type: native[0].Type, Message: raw}
			run := testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{{
				Status: testreport.StatusFail, Problem: problem,
			}}}}}
			var encoded bytes.Buffer
			if err := writeTestJSONEnvelope(&encoded, run, ""); err != nil {
				t.Fatal(err)
			}
			var report struct {
				Tests []struct {
					Problem testreport.Problem `json:"problem"`
				} `json:"tests"`
			}
			if err := json.Unmarshal(encoded.Bytes(), &report); err != nil || len(report.Tests) != 1 {
				t.Fatalf("invalid CLI test report: %v: %s", err, encoded.Bytes())
			}
			if got := report.Tests[0].Problem; got.Message != native[0].Message || got.Type != native[0].Type {
				t.Errorf("reported %s %q, native %s %q", got.Type, got.Message, native[0].Type, native[0].Message)
			}
			if problem.Message != raw {
				t.Errorf("reporting mutated the raw message: %q", problem.Message)
			}
		})
	}
}
