package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestG2CustomMetadataTokenConsumer(t *testing.T) {
	const fixture = "testdata/conformance/g2p_cmdt_token_describe/org.tsv"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true},"quoteSettings":{"enableQuote":true}}}`)
	base := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(base, "objects", "G2DFlag__mdt", "G2DFlag__mdt.object-meta.xml"), `<CustomObject><label>G2DFlag</label><pluralLabel>G2DFlag Rows</pluralLabel><visibility>Public</visibility></CustomObject>`)
	for _, major := range []string{"55", "56"} {
		class := "G2DToken" + major
		path := filepath.Join(base, "classes", class+".cls")
		writeFile(t, path, `public class `+class+` {
            public static Map<String,Schema.SObjectField> produce() {
                return Schema.getGlobalDescribe().get('G2DFlag__mdt').getDescribe().fields.getMap();
            }
            public static String lookup(Map<String,Schema.SObjectField> fields) {
                List<String> observations = new List<String>();
                for (String k : new List<String>{'Id','SystemModstamp','G2DDummy__c'})
                    observations.add(k+'='+(fields.get(k)!=null));
                return String.join(observations,'/');
            }
            public static String describe(Map<String,Schema.SObjectField> fields) {
                List<String> observations = new List<String>();
                for (String k : new List<String>{'Id','SystemModstamp','G2DDummy__c'}) {
                    Schema.SObjectField token = fields.get(k);
                    observations.add(k+'='+(token==null?'null':token.getDescribe().getName()));
                }
                return String.join(observations,'/');
            }
        }`)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+major+".0</apiVersion><status>Active</status></ApexClass>")
	}
	index := loadTestIndex(t, root)
	runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, RequestRuntime: &runtime})
	evidence, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(evidence)), "\n")
	if len(lines) != 5 || lines[0] != "producer_api\tconsumer_api\troute\toperation\toutcome\tobservation" {
		t.Fatalf("unexpected evidence header or row count")
	}
	cases := map[string]bool{}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 6 {
			t.Fatalf("malformed row %d", i+2)
		}
		producer, consumer := strings.TrimSuffix(row[0], ".0"), strings.TrimSuffix(row[1], ".0")
		if (producer != "55" || consumer != "56") && (producer != "56" || consumer != "55") {
			t.Fatalf("unexpected source versions %s/%s", producer, consumer)
		}
		route, operation := row[2], row[3]
		if route != "saved-to-saved" || (operation != "lookup" && operation != "describe") {
			t.Fatalf("unexpected row %q", row)
		}
		name := producer + "-to-" + consumer + "/" + operation
		if cases[name] {
			t.Fatalf("duplicate %s", name)
		}
		cases[name] = true
		t.Run(name, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE custom metadata token %s internal/apextest/%s:%d %s %s to %s", operation, fixture, i+2, route, row[0], row[1])
			source := fmt.Sprintf(`try {
                System.debug('returned|' + G2DToken%s.%s(G2DToken%s.produce()));
            } catch(Exception e) {
                System.debug('threw|' + e.getTypeName() + '|' + e.getMessage());
            }`, consumer, operation, producer)
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "68.0"})
			if err != nil {
				t.Fatalf("%s: %v", citation, err)
			}
			result, err := runner.execute(program)
			want := row[4] + "|" + row[5]
			if err != nil || len(result.Debug) != 1 || result.Debug[0] != want {
				t.Fatalf("%s\nGlade %q (error %v)\nSalesforce %s", citation, result.Debug, err, want)
			}
		})
	}
}
