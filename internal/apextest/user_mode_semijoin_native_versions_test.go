package apextest_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func loadUserModeNativeVersions(t *testing.T) map[string]map[string]any {
	t.Helper()
	path := filepath.Join("testdata", "conformance", "g3fix_ledger", "g3fix-023-native.tsv")
	lines := strings.Split(strings.TrimSuffix(string(c12Read(t, path)), "\n"), "\n")
	if lines[0] != "api_version\tclass\tmethod\tcapture" {
		t.Fatal("invalid native capture header")
	}
	rows := make(map[string]map[string]any, len(lines)-1)
	for i, line := range lines[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 4 || cols[0] == "" || cols[1] == "" || cols[2] == "" {
			t.Fatalf("invalid native capture row %d", i+2)
		}
		key := cols[0] + "/" + cols[1] + "." + cols[2]
		if _, exists := rows[key]; exists {
			t.Fatalf("duplicate native capture for %s", key)
		}
		capture, err := c12JSONObject([]byte(cols[3]))
		if err != nil {
			t.Fatalf("invalid native capture for %s: %v", key, err)
		}
		rows[key] = capture
	}
	return rows
}

func TestUserModeSemiJoinNativeVersions(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "c11_q345")
	var manifest c11q345Manifest
	if err := json.Unmarshal(c12Read(t, filepath.Join(dir, "provenance.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	controlRows, _, err := c14ReadTwoColumnRows(c12Read(t, filepath.Join(dir, "org.tsv")))
	if err != nil {
		t.Fatal(err)
	}
	nativeRows := loadUserModeNativeVersions(t)
	messages := userModeNativeMessages(t)
	for _, probe := range []struct{ api, method string }{{"62.0", "semi"}, {"67.0", "anti"}} {
		var cases []c11q345Case
		for _, c := range manifest.Cases {
			if c.API == probe.api && c.Method == probe.method {
				// Preserve the exception message omitted from the original restricted rows.
				c.Omit = false
				cases = append(cases, c)
			}
		}
		if len(cases) != 2 || cases[0].Arm == cases[1].Arm {
			t.Fatalf("expected restricted and admin cases for %s", probe.method)
		}
		project := filepath.Join(dir, "project", cases[0].Route)
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			t.Run(api+"/"+probe.method, func(t *testing.T) {
				index := versionedUserModeIndex(t, project, probe.api, api)
				for _, c := range cases {
					t.Run(c.Arm, func(t *testing.T) {
						c12VerifyContext(t, index, c.Class, "", api)
						checkUserModeBaseline(t, index, api, c.Class, messages)
						result := runUserModeCase(t, index, c.Class, c.Method)
						raw, err := c12CapturePayload(result, c.Class, c.Method, c.Marker)
						if err != nil {
							t.Fatal(err)
						}
						got, err := c12JSONObject(raw)
						if err != nil {
							t.Fatal(err)
						}
						// Redact only the manifest's ID fields in the raw assertion.
						// c11q345Project below validates their prefixes and checksums.
						message := result.Problem.Message
						for _, path := range c.Paths {
							v, err := c12At(got, path)
							id, ok := v.(string)
							if err != nil || !ok || !originalValid18(id) {
								t.Fatalf("invalid capture ID at %s", path)
							}
							field := path[strings.LastIndex(path, "/")+1:]
							message = strings.ReplaceAll(message, `"`+field+`":"`+id+`"`, `"`+field+`":"<ID:REDACTED>"`)
						}
						messages[api+"/"+c.Class+"."+c.Method].check(t, message)
						if err := c11q345Project(got, c); err != nil {
							t.Fatal(err)
						}
						method := c.Class + "." + c.Method
						want := controlRows[c.API+"/"+method]
						if c.Arm == "restricted" {
							want = nativeRows[api+"/"+method]
						}
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("capture differs from native for %s at API %s (status %v, stage %v)", method, api, got["status"], got["stage"])
						}
					})
				}
			})
		}
	}
}
