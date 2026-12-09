package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestG2DynamicSOQLNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_dynamic_soql"
	const oracle = fixture + "/org.tsv"
	f, err := os.Open(oracle)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 19*42+1 || strings.Join(rows[0], "\t") != "api\troute\tclass\tmethod\toutcome" {
		t.Fatalf("invalid native table header or row count (%d)", len(rows))
	}
	templates := map[string]string{}
	for _, name := range []string{"G2Soql", "G2Setup", "G2SoqlWorker"} {
		body, err := os.ReadFile(filepath.Join(fixture, "source", name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		templates[name] = string(body)
	}
	for version := 50; version <= 68; version++ {
		suffix := strconv.Itoa(version)
		api := suffix + ".0"
		t.Run(api, func(t *testing.T) {
			classes := map[string]string{}
			for name, template := range templates {
				classes[name+suffix] = strings.ReplaceAll(template, "VERSION", suffix)
			}
			objects := map[string]string{"Account": `<CustomObject><fields><fullName>G2Local__c</fullName><label>G2 Local</label><type>Text</type><length>32</length></fields></CustomObject>`}
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, objects, nil, nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","settings":{"orderSettings":{"enableOrders":true}}}`})
			// The class source API controls the query. Use a supported local
			// runtime profile for the transport used to invoke the saved tests.
			run := Run(index, Options{SelectedClasses: []string{"G2Soql" + suffix, "G2Setup" + suffix}, RuntimeRESTAPIVersion: "68.0", NoDiskCache: true, Parallelism: 1})
			byMethod := map[string]testreport.Case{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					key := c.ClassName + "." + c.MethodName
					if _, duplicate := byMethod[key]; duplicate {
						t.Fatalf("duplicate case %s", key)
					}
					byMethod[key] = c
				}
			}
			nativeCount := 0
			for i, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				nativeCount++
				key := row[2] + "." + row[3]
				ref := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", row[3], oracle, i+2, row[1], api)
				c, present := byMethod[key]
				delete(byMethod, key)
				t.Run(key, func(t *testing.T) {
					if !present || c.Status != testreport.StatusFail || c.Problem == nil {
						t.Fatalf("%s: expected a failing test outcome, got %+v %+v", ref, c.Status, c.Problem)
					}
					got := c.Problem.Type + ": " + c.Problem.NativeResultMessage()
					got = strings.TrimPrefix(got, "System.AssertException: Assertion Failed: ")
					if got != row[4] {
						t.Errorf("%s\nnative: %s\nGlade: %s", ref, row[4], got)
					}
				})
			}
			if nativeCount != 42 || len(byMethod) != 0 {
				t.Errorf("compared %d native rows, %d extra local cases", nativeCount, len(byMethod))
			}
		})
	}
}
