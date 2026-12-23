package apextest

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestIndexedUpdateJSONExceptionExclusions(t *testing.T) {
	const dir = "testdata/conformance/indexed-update-json-exceptions"
	const targetAPI = "68.0"
	const required = 10
	const gackID = "json-1ace62655d404236b05eb8db"
	const reasonInterpreter = "native interpreter runtime exception: soapenv:Server InterpreterRuntimeException on anonymous at 67.0 and 68.0; @IsTest Internal Salesforce Error; controls OK"
	const reasonGack = "native Internal Salesforce Error gack: sf:UNKNOWN_EXCEPTION on anonymous at 67.0 and 68.0; @IsTest Internal Salesforce Error; controls OK"
	const orgSHA256 = "9376ee698ed46b9a619020ab06ed5cfe0f6b7565c5ffa1a2c243520558e78516"
	const gacksSHA256 = "b456322d726802d85bceab2f1ac8eb5415ab1a687a9f644bbed34667140b6f7f"

	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	readTSV := func(name, header string) [][]string {
		t.Helper()
		lines := strings.Split(strings.TrimSuffix(string(read(name)), "\n"), "\n")
		if lines[0] != header {
			t.Fatalf("invalid header in %s", name)
		}
		columns := strings.Count(header, "\t") + 1
		rows := make([][]string, 0, len(lines)-1)
		for i, line := range lines[1:] {
			row := strings.Split(line, "\t")
			if len(row) != columns {
				t.Fatalf("%s:%d has %d columns, want %d", name, i+2, len(row), columns)
			}
			rows = append(rows, row)
		}
		return rows
	}

	cases := readTSV("cases.tsv", "id\troute\tshape\tanonymous_file\tclass_file\tanonymous_sha256\tclass_sha256")
	if len(cases) != required {
		t.Fatalf("need %d source cases, have %d", required, len(cases))
	}
	ids := make(map[string]bool, required)
	for _, row := range cases {
		id := row[0]
		if id == "" || ids[id] || row[1] != "anonymous" || row[2] != "default" {
			t.Fatalf("invalid or duplicate source case %q", id)
		}
		ids[id] = true
		if fmt.Sprintf("%x", sha256.Sum256(read(row[3]))) != row[5] || fmt.Sprintf("%x", sha256.Sum256(read(row[4]))) != row[6] {
			t.Fatalf("source bound to %s changed", id)
		}
	}

	if got := fmt.Sprintf("%x", sha256.Sum256(read("org.tsv"))); got != orgSHA256 {
		t.Fatalf("org.tsv changed: sha256 %s", got)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(read("GACKS.txt"))); got != gacksSHA256 {
		t.Fatalf("GACKS.txt changed: sha256 %s", got)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(read("GACKS.txt"))), "\n") {
		if f := strings.Split(line, "\t"); len(f) != 3 || f[0] != gackID || f[2] != "anonymous" {
			t.Fatalf("GACKS.txt lists %q, only %s anonymous is a gack", line, gackID)
		}
	}

	native := readTSV("org.tsv", "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue")
	type key struct{ id, api, route string }
	lines := make(map[key]int, len(native))
	for i, row := range native {
		k := key{row[0], row[1], row[2]}
		if lines[k] != 0 || row[6] != k.api {
			t.Fatalf("org.tsv:%d duplicates %v or has a mismatched class API", i+2, k)
		}
		lines[k] = i + 2
	}
	observation := func(id, api, route string) (int, []string) {
		t.Helper()
		line := lines[key{id, api, route}]
		if line == 0 {
			t.Fatalf("org.tsv is missing %s at API %s via %s", id, api, route)
		}
		return line, native[line-2]
	}

	exclusions := readTSV("grid-exclusions.tsv", "probe\tversion\tstate\towner_or_reason\tevidence")
	if len(exclusions) != required {
		t.Fatalf("need %d API %s exclusions, have %d", required, targetAPI, len(exclusions))
	}
	seen := make(map[string]bool, required)
	for i, row := range exclusions {
		id := row[0]
		if !ids[id] || seen[id] || row[1] != targetAPI || row[2] != "EXCLUDED_NEW" || row[3] != map[bool]string{true: reasonGack, false: reasonInterpreter}[id == gackID] {
			t.Fatalf("grid-exclusions.tsv:%d has an invalid or duplicate exclusion: %q", i+2, row)
		}
		seen[id] = true
		for _, api := range []string{"67.0", targetAPI} {
			anonLine, anon := observation(id, api, "anonymous")
			wantFault := "<faultcode>soapenv:Server</faultcode><faultstring>apex.bytecodeinterpreter.InterpreterRuntimeException: " +
				"Made lookup for method that does not exist on this type (java/lang/Integer).  " +
				"MethodRef = com/salesforce/api/fast/List.setBytecode(java/lang/Integer;java/lang/Object)void Error Id: "
			if id == gackID {
				wantFault = "<faultcode>sf:UNKNOWN_EXCEPTION</faultcode><faultstring>UNKNOWN_EXCEPTION: An unexpected error occurred. "
			}
			if anon[3] != "" || anon[4] != "" || !strings.HasPrefix(anon[5], "failed: Unexpected error while executing anonymous apex. <?xml") ||
				!strings.Contains(anon[5], wantFault) {
				t.Errorf("org.tsv:%d does not record the expected anonymous SOAP fault for %s at API %s", anonLine, id, api)
			}
			testLine, saved := observation(id+"-istest", api, "istest")
			if saved[3] != "true" || saved[4] != "Failed" || !strings.HasPrefix(saved[5], "probe=Fail Internal Salesforce Error: ") {
				t.Errorf("org.tsv:%d does not record an @IsTest Salesforce fault for %s at API %s", testLine, id, api)
			}
			if api == targetAPI {
				want := "org.tsv:" + strconv.Itoa(anonLine) + ",org.tsv:" + strconv.Itoa(testLine)
				if row[4] != want {
					t.Errorf("grid-exclusions.tsv:%d cites %q, want %q", i+2, row[4], want)
				}
			}
		}
	}

	for _, api := range []string{"67.0", targetAPI} {
		acceptLine, accept := observation("control-accept", api, "tooling")
		if accept[3] != "true" || accept[4] != "true" || !strings.HasPrefix(accept[5], `HTTP 200\n`) ||
			!strings.Contains(accept[5], `"exceptionMessage":null`) {
			t.Errorf("org.tsv:%d does not record a successful Tooling control at API %s", acceptLine, api)
		}
		rejectLine, reject := observation("control-reject", api, "tooling")
		if reject[3] != "true" || reject[4] != "false" || !strings.HasPrefix(reject[5], `HTTP 200\n`) ||
			!strings.Contains(reject[5], `"exceptionMessage":"System.AssertException: Assertion Failed: Expected: 1, Actual: 2"`) {
			t.Errorf("org.tsv:%d does not record the expected Tooling rejection at API %s", rejectLine, api)
		}
	}
}
