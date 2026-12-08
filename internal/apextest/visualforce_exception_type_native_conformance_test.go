package apextest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestVisualforceExceptionTypeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/visualforce_exception_type/"
	cases := readNativeTSV(t, dir+"cases.tsv")
	runs := readNativeTSV(t, dir+"org.tsv")
	if len(cases) != 14 || len(runs) != 28 {
		t.Fatalf("got %d cases and %d native runs", len(cases), len(runs))
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			class := "VfExceptionTest" + strings.TrimSuffix(api, ".0")
			var source strings.Builder
			fmt.Fprintf(&source, "@IsTest private class %s {\n", class)
			methods := map[string]string{}
			for _, c := range cases {
				if c["source_api"] == api {
					name := c["case"]
					methods[name] = c["expected_outcome"]
					fmt.Fprintf(&source, "@IsTest static void %s() { %s }\n", name, c["source"])
				}
			}
			source.WriteString("}")
			if len(methods) != 7 {
				t.Fatalf("expected seven distinct named probes, got %v", methods)
			}
			index := nativeBoundaryIndex(t, api, map[string]string{class: source.String()}, nil)
			for method, outcome := range methods {
				t.Run(method, func(t *testing.T) {
					got := runReportedExceptionMethod(t, index, class+"."+method)
					var gotType, gotMessage, gotStack string
					if got.Problem != nil {
						gotType, gotMessage = got.Problem.Type, got.Problem.ResultMessage()
						gotStack = got.Problem.ApexStackTrace
					}
					seen := map[string]bool{}
					for _, row := range runs {
						if row["source_api"] != api || row["case"] != method {
							continue
						}
						seen[row["repeat"]] = true
						var body struct {
							Records []struct {
								MethodName, Outcome string
								Message, StackTrace *string
							}
						}
						if err := json.Unmarshal([]byte(row["observation"]), &body); err != nil || len(body.Records) != 1 {
							t.Fatalf("invalid ApexTestResult response: %s", row["observation"])
						}
						want := body.Records[0]
						var wantType, wantMessage string
						if want.Message != nil {
							wantMessage = *want.Message
							if prefix, message, typed := strings.Cut(wantMessage, ": "); typed {
								wantType, wantMessage = prefix, message
							}
						}
						if want.MethodName != got.MethodName || want.Outcome != outcome || !strings.EqualFold(string(got.Status), want.Outcome) ||
							(got.Problem == nil) != (want.Message == nil) || gotType != wantType || gotMessage != wantMessage {
							t.Errorf("repeat %s: native %s %q %q, Glade %s %q %q", row["repeat"], want.Outcome, wantType, wantMessage, got.Status, gotType, gotMessage)
						}
						var wantStack string
						if want.StackTrace != nil {
							wantStack = *want.StackTrace
						}
						if gotStack != wantStack {
							t.Errorf("repeat %s: native stack trace %q, Glade %q", row["repeat"], wantStack, gotStack)
						}
					}
					if !seen["1"] || !seen["2"] {
						t.Fatalf("missing native repetition: %v", seen)
					}
				})
			}
		})
	}
}
