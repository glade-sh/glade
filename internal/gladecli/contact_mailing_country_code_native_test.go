package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestContactMailingCountryCodeNamedDescribe(t *testing.T) {
	const fixture = "testdata/conformance/contact_mailing_country_code"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	native := make(map[string]map[string]string)
	for _, row := range readCriteriaTSV(t, filepath.Join(fixture, "org.tsv")) {
		native[row["id"]] = row
	}
	cases := readCriteriaTSV(t, filepath.Join(fixture, "cases.tsv"))
	if len(cases) != 14 || len(native) != len(cases) {
		t.Fatalf("expected two scratch shapes at seven class APIs, got %d cases and %d native rows", len(cases), len(native))
	}
	template := read("AddressDescribe67.cls")
	for _, tc := range cases {
		row := native[tc["id"]]
		delete(native, tc["id"])
		t.Run(tc["id"], func(t *testing.T) {
			if row["compiled"] != "true" || row["success"] != "true" || tc["result"] != row["result"] {
				t.Fatalf("missing or inconsistent native capture for %s", tc["id"])
			}
			root := t.TempDir()
			// Both files exist in both shapes. Only the selected definition changes.
			writeTestFile(t, filepath.Join(root, "shapes", "off.json"), read("off.json"))
			writeTestFile(t, filepath.Join(root, "shapes", "on.json"), read("on.json"))
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true,"definitionFile":"shapes/`+tc["definition"]+`"}]}`)
			name := "AddressDescribe" + strings.TrimSuffix(tc["api"], ".0")
			class := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeTestFile(t, class, strings.Replace(template, "AddressDescribe67", name, 1))
			writeTestFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+tc["api"]+`</apiVersion><status>Active</status></ApexClass>`)

			var output bytes.Buffer
			if err := runExec(context.Background(), []string{"--project", root, "--json", tc["source"]}, &output); err != nil {
				t.Fatal(err)
			}
			var envelope struct{ Data struct{ Debug []string } }
			if err := json.Unmarshal(output.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			debug := envelope.Data.Debug
			if len(debug) != 3 || debug[0] != row["result"] || debug[2] != "CONTROLS="+row["controls"] {
				t.Fatalf("unexpected field presence, count or controls: %v", debug)
			}
			var got, want []string
			values, ok := strings.CutPrefix(debug[1], "CODES=")
			if !ok || json.Unmarshal([]byte(values), &got) != nil || json.Unmarshal([]byte(row["values"]), &want) != nil {
				t.Fatalf("invalid country code list: local %q, native %q", debug[1], row["values"])
			}
			if !slices.Equal(got, want) {
				t.Fatalf("country codes in describe order: got %v, want %v", got, want)
			}
		})
	}
}
