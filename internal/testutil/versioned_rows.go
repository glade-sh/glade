package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// FlowCaptureAPIs enumerates the source versions exercised by the native Flow matrix.
func FlowCaptureAPIs(yield func(string) bool) {
	for major := 50; major <= 68; major++ {
		if !yield(fmt.Sprintf("%d.0", major)) {
			return
		}
	}
}

// VersionedTSV reads the legacy columns from this API's native capture.
func VersionedTSV(t testing.TB, path, api string) string {
	t.Helper()
	rows, err := ReadNativeTSVForAPI(path, api)
	if err != nil {
		t.Fatal(err)
	}
	return string(rows)
}

// FlowRuntimeRows verifies the source-API table against the archived rows and
// any independently published observations at the two historical anchor APIs.
func FlowRuntimeRows(t testing.TB, fixture, api string) string {
	t.Helper()
	rows := VersionedTSV(t, filepath.Join(fixture, "versioned-org.tsv"), api)
	if api != "62.0" && api != "67.0" {
		return rows
	}
	original := filepath.Join(fixture, "api"+strings.TrimSuffix(api, ".0"), "org.tsv")
	anchor, err := ReadFlowRuntimeRecapture(original)
	if err != nil {
		t.Fatal(err)
	}
	decode := func(table string) map[string]any {
		lines := strings.Split(strings.TrimSuffix(table, "\n"), "\n")
		if lines[0] != "context\tid\tobservation" {
			t.Fatalf("%s API %s: invalid Flow runtime header", fixture, api)
		}
		values := make(map[string]any, len(lines)-1)
		for _, line := range lines[1:] {
			parts := strings.Split(line, "\t")
			if len(parts) != 3 {
				t.Fatalf("%s API %s: invalid Flow runtime row", fixture, api)
			}
			key := parts[0] + "/" + parts[1]
			if _, duplicate := values[key]; duplicate {
				t.Fatalf("%s API %s: duplicate row %s", fixture, api, key)
			}
			var value any
			if err := json.Unmarshal([]byte(parts[2]), &value); err != nil {
				t.Fatal(err)
			}
			values[key] = value
		}
		return values
	}
	if !reflect.DeepEqual(decode(rows), decode(string(anchor))) {
		t.Fatalf("%s API %s: independent Flow observations differ", fixture, api)
	}
	return rows
}

// ReadFlowCaptureObservations uses the captures from the original deployment
// first. The three selected projects also have a full source-API runtime table.
func ReadFlowCaptureObservations(fixture, api string) ([]byte, error) {
	dir := filepath.Join(fixture, "api"+strings.TrimSuffix(api, ".0"))
	path := filepath.Join(dir, "observations.tsv")
	observation, err := os.ReadFile(path)
	if !os.IsNotExist(err) {
		return observation, err
	}

	var cases int
	switch filepath.Base(fixture) {
	case "flow_text_email":
		cases = 32
	case "flow_value_boundaries":
		cases = 124
	case "integer_errors":
		if filepath.Base(filepath.Dir(fixture)) != "flow_value_boundaries" {
			return nil, err
		}
		cases = 76
	default:
		return nil, err
	}

	facts, err := ReadNativeTSVForAPI(filepath.Join(fixture, "versioned-facts.tsv"), api)
	if err != nil {
		return nil, err
	}
	if strings.Contains(string(facts), "\nflow_transaction_model=implicit\n") {
		return nil, fmt.Errorf("%s: the original source requires its native deployment rejection", dir)
	}
	matrix, err := ReadNativeTSVForAPI(filepath.Join(fixture, "versioned-org.tsv"), api)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSuffix(string(matrix), "\n"), "\n")
	if lines[0] != "context\tid\tobservation" || len(lines) != 1+2*cases {
		return nil, fmt.Errorf("%s: incomplete source-API Flow capture", dir)
	}
	seen := map[string]map[string]bool{"anonymous": {}, "istest": {}}
	lines[0] = "api\tcontext\tid\toutcome\tobservation"
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 3 || seen[row[0]] == nil || row[1] == "" || seen[row[0]][row[1]] || !json.Valid([]byte(row[2])) {
			return nil, fmt.Errorf("%s: invalid source-API Flow row %d", dir, i+2)
		}
		seen[row[0]][row[1]] = true
		outcome, payload := "runtime", row[2]
		// Native errors that precede emission of the probe observation retain
		// their exception type and message in the source-API capture.
		var object map[string]json.RawMessage
		if json.Unmarshal([]byte(payload), &object) == nil && object["native_uncaught_exception"] != nil {
			if len(object) != 1 {
				return nil, fmt.Errorf("%s: ambiguous native Flow exception", dir)
			}
			var message string
			if json.Unmarshal(object["native_uncaught_exception"], &message) != nil || message == "" {
				return nil, fmt.Errorf("%s: invalid native Flow exception", dir)
			}
			outcome, payload = "runtime-exception", string(object["native_uncaught_exception"])
		}
		lines[i+1] = strings.Join([]string{api, row[0], row[1], outcome, payload}, "\t")
	}
	if len(seen["anonymous"]) != cases || !reflect.DeepEqual(seen["anonymous"], seen["istest"]) {
		return nil, fmt.Errorf("%s: incomplete Flow case routes", dir)
	}
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

// ChangeEventDescribeRows returns the captured anonymous describe for one source API.
func ChangeEventDescribeRows(t testing.TB, api string) map[string]struct{ Fields, Children []string } {
	t.Helper()
	raw := VersionedTSV(t, "../apextest/testdata/conformance/change_event_describe/native/anonymous-versioned.tsv", api)
	rows := map[string]struct{ Fields, Children []string }{}
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 3)
		var row struct {
			Name             string
			Fields, Children []string
		}
		if len(cells) != 3 || cells[1] != "anonymous" || json.Unmarshal([]byte(cells[2]), &row) != nil ||
			row.Name == "" || len(row.Fields) == 0 || row.Children == nil || rows[row.Name].Fields != nil {
			t.Fatalf("invalid native change event describe row at API %s: %s", api, line)
		}
		rows[row.Name] = struct{ Fields, Children []string }{row.Fields, row.Children}
	}
	return rows
}
