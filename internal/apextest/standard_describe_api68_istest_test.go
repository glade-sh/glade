package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The saved P0 @IsTest reports membership independently of the anonymous route.
func TestStandardDescribeAPI68NativeIsTestRoute(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_api68_drift/P0-istest-route"
	rows := readScopeRunnerTSV(t, filepath.Join(dir, "org.tsv"), []string{"api", "route", "case", "field_present", "assertion_outcome"})
	if len(rows) != 19 {
		t.Fatalf("got %d native rows, want one per API 50 through 68", len(rows))
	}
	for i, row := range rows {
		major := fmt.Sprint(50 + i)
		api := major + ".0"
		if row[0] != api || row[1] != "istest" || row[2] != "AssetStatePeriod.RampUpliftType" || row[4] != "Pass" {
			t.Fatalf("unexpected native row %d: %v", i+2, row)
		}
		t.Run(api, func(t *testing.T) {
			template := "62"
			if major == "67" || major == "68" {
				template = major
			}
			source, err := os.ReadFile(filepath.Join(dir, "source"+template+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			class := "V035DescribeRoute" + major
			body := strings.ReplaceAll(string(source), "V035DescribeRoute"+template, class)
			if !strings.Contains(body, "System.assertEquals("+row[3]+", observed)") {
				t.Fatalf("org.tsv:%d field membership differs from the saved assertion", i+2)
			}
			index := standardDescribeDeclaredBoundaryIndex(t, api, map[string]string{class: body}, nil)
			result := Run(index, Options{Parallelism: 2, ParallelMethods: true, NoDiskCache: true})
			if summary := result.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("org.tsv:%d native assertion passed; Glade %+v (%+v)", i+2, summary, result.Suites)
			}
		})
	}
}

// The exact composite was captured in the profile-permission-composite oracle.
// The 51.0 and 62.0 results are pass controls for this API 68.0 inventory change.
func TestProfilePermissionInventoryNativeConformance(t *testing.T) {
	const class = "VersionProbe4f6d57e5c44d"
	source, err := os.ReadFile(filepath.Join("testdata", "conformance", "profile_permission_inventory", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	native, err := os.ReadFile(filepath.Join("..", "vm", "testdata", "conformance", "profile_permission_inventory", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	enabled := map[string][]string{}
	for _, row := range strings.Split(strings.TrimSpace(string(native)), "\n")[1:] {
		columns := strings.Split(row, "\t")
		if columns[2] == "true" {
			enabled[columns[0]] = append(enabled[columns[0]], columns[1])
		}
	}
	for _, api := range []string{"51.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := standardDescribeDeclaredBoundaryIndex(t, api, map[string]string{class: string(source)}, nil)
			var debug []string
			result := Run(index, Options{
				Parallelism: 1, NoDiskCache: true,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if summary := result.Summary(); summary.Total != 1 || summary.Passed != 1 {
				for _, suite := range result.Suites {
					for _, test := range suite.Cases {
						if test.Problem != nil {
							t.Logf("%s: %s", test.Problem.Type, test.Problem.Message)
						}
					}
				}
				t.Fatalf("native permission inventory did not pass: %+v", summary)
			}
			if api != "68.0" {
				return
			}
			want := []string{
				"R5|profile|name=System Administrator|count=439|nullCount=0|trues=" + strings.Join(enabled["Profile"], ","),
				"R5|permset|owned=true|count=440|nullCount=1|trues=" + strings.Join(enabled["PermissionSet"], ","),
			}
			var inventory []string
			for _, line := range debug {
				if strings.HasPrefix(line, "R5|") {
					inventory = append(inventory, line)
				}
			}
			if !slices.Equal(inventory, want) {
				for _, line := range inventory {
					summary, trues, _ := strings.Cut(line, "|trues=")
					t.Logf("%s|trueCount=%d", summary, len(strings.Split(trues, ",")))
				}
				t.Fatal("inventory differs from captured rows (want Profile 439/0/221, PermissionSet 440/1/221; field/null/true counts)")
			}
			// The same body run anonymously at 68.0 returned the
			// identical inventory.
			_, body, _ := strings.Cut(string(source), "static void probe() {")
			body = body[:strings.LastIndex(body[:strings.LastIndex(body, "}")], "}")]
			if got := strings.TrimPrefix(runAnonymousRouteProbe(t, index, api, body), "Assertion Failed: "); got != strings.Join(want, ";") {
				for _, line := range strings.Split(got, ";") {
					summary, trues, _ := strings.Cut(line, "|trues=")
					t.Logf("%.200s|trueCount=%d", summary, len(strings.Split(trues, ",")))
				}
				t.Fatal("anonymous inventory differs from captured rows")
			}
		})
	}
}
