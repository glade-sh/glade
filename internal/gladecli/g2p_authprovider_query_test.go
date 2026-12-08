package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG2PHistoricalAuthProviderDynamicQuery(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	const base = "../apextest/testdata/conformance"
	const table = base + "/g2p_authprovider_query/org.tsv"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	tsv := csv.NewReader(strings.NewReader(read(table)))
	tsv.Comma = '\t'
	tsv.FieldsPerRecord = 4
	rows, err := tsv.ReadAll()
	if err != nil || len(rows) != 71 {
		t.Fatalf("native rows: %d, error: %v", len(rows), err)
	}
	body := read(base+"/auth_flow_default_query_clauses/anonymous.apex") +
		"\nSystem.assert(false, 'G2P418|' + JSON.serialize(obs) + '|G2PEND');"
	enterprise := read(base + "/auth_flow_default_direct_fields/historical/enterprise-scratch-def.json")
	for i, row := range rows[1:] {
		shape, api, route, native := row[0], row[1], row[2], row[3]
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			t.Logf("NATIVE AuthProvider dynamic SELECT, WHERE and ORDER BY internal/apextest/testdata/conformance/g2p_authprovider_query/org.tsv:%d %s %s", i+2, route, api)
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			var scratchDefinition string
			switch shape {
			case "developer":
				scratchDefinition = `{"edition":"Developer"}`
			case "enterprise-quotes":
				scratchDefinition = enterprise
			default:
				t.Fatalf("unknown org shape %q", shape)
			}
			writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), scratchDefinition)
			code := body
			if route == "istest runAs" {
				code = "System.runAs(new User(Id=UserInfo.getUserId())) {\n" + code + "\n}"
			}
			if route != "anonymous" {
				const name = "HistoricalDynamicProbe"
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				decl := "@IsTest private class " + name + " { @IsTest static void probe() {\n"
				if route == "saved class" {
					decl = "public class " + name + " { public static void probe() {\n"
				}
				writeTestFile(t, path, decl+code+"\n} }")
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				code = name + ".probe();"
			}

			var message string
			switch route {
			case "istest", "istest runAs":
				var out, errors bytes.Buffer
				status := Run(context.Background(), []string{"test", "--project", root, "--class", "HistoricalDynamicProbe", "--no-cache", "--no-serve", "--no-progress", "--json"}, &out, &errors)
				run, err := decodeTestRunJSON(out.Bytes())
				if status != 100 || err != nil || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("missing terminal assertion: status %d, decode %v: %s %s", status, err, &errors, &out)
				}
				message = run.Suites[0].Cases[0].Problem.Message
			case "anonymous", "saved class":
				err := runExec(context.Background(), []string{"--project", root, "--json", code}, io.Discard)
				if err == nil {
					t.Fatal("missing terminal assertion")
				}
				message = err.Error()
			default:
				t.Fatalf("unknown route %q", route)
			}

			_, payload, ok := strings.Cut(message, "G2P418|")
			encoded, _, end := strings.Cut(payload, "|G2PEND")
			var observations map[string]string
			if !ok || !end || json.Unmarshal([]byte(encoded), &observations) != nil || len(observations) != 6 {
				t.Fatalf("invalid probe result: %s", message)
			}
			for _, part := range strings.Split(native, " | ") {
				key, expected, ok := strings.Cut(part, "=")
				field, clause, validKey := strings.Cut(key, "-")
				lookup := field + "/" + clause
				observed, exists := observations[lookup]
				// The source capture retained the diagnostic through the object name.
				observed = strings.TrimSuffix(observed, " If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.")
				if !ok || !validKey || !exists || observed != expected {
					t.Errorf("%s: Glade %q, native %q", key, observed, expected)
				}
				delete(observations, lookup)
			}
			if len(observations) != 0 {
				t.Errorf("unexpected observations: %v", observations)
			}
		})
	}
}
