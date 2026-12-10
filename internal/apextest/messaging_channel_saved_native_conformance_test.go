package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestMessagingChannelSavedDMLNativeConformance(t *testing.T) {
	const fixture = "../vm/testdata/conformance/messaging_channel_dml"
	probe, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for _, shape := range []string{"plain", "feature-only"} {
		t.Run(shape, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			scratch := `{"edition":"Developer"}`
			if shape == "feature-only" {
				scratch = `{"edition":"Developer","features":["LiveMessage"]}`
			}
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), scratch)
			wantByMethod := make(map[string]string)
			for _, api := range []string{
				"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0",
				"58.0", "59.0", "60.0", "61.0", "62.0", "67.0", "68.0",
			} {
				class := "GladeMessaging" + strings.TrimSuffix(api, ".0")
				var methods strings.Builder
				for _, row := range rows {
					if row["route"] != "istest" || row["shape"] != shape || row["api"] != api {
						continue
					}
					variant := row["variant"]
					method := "replay" + variant
					wantByMethod[class+"."+method] = row["status"]
					body := strings.NewReplacer("VARIANT", variant, "PROBENUM", "12").Replace(string(probe))
					methods.WriteString("@IsTest static void " + method + "() {\n" + body + "}\n")
				}
				path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
				writeFile(t, path, "@IsTest private class "+class+" {\n"+methods.String()+"}\n")
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			if len(wantByMethod) != 45 {
				t.Fatalf("saved native rows = %d, want 45", len(wantByMethod))
			}
			debug := make(map[string][]string)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1,
				debugSink: func(class, method string, lines []string) { debug[class+"."+method] = lines },
			})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					name := result.ClassName + "." + result.MethodName
					lines := debug[name]
					switch wantByMethod[name] {
					case "save-result":
						if result.Status != testreport.StatusPass || len(lines) != 1 || !strings.HasPrefix(lines[0], "R4G2|12|") ||
							lines[0] == "R4G2|12|MessagingChannel unavailable" {
							t.Errorf("%s: result=%+v debug=%v, want a save result", name, result, lines)
						}
					case "platform-fault":
						if result.Status != testreport.StatusFail || result.Problem == nil || result.Problem.Type != "RuntimeError" ||
							!strings.Contains(result.Problem.Message, "An unexpected error occurred") || len(lines) != 0 {
							t.Errorf("%s: result=%+v problem=%+v debug=%v, want an opaque failure before a save result", name, result, result.Problem, lines)
						}
					default:
						t.Errorf("unexpected saved test %s", name)
					}
					delete(wantByMethod, name)
				}
			}
			if len(wantByMethod) != 0 {
				t.Errorf("missing saved tests %v", wantByMethod)
			}
		})
	}
}
