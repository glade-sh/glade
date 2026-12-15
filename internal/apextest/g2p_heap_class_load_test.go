package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedHeapClassLoadingNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_heap_class_load"
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 19*4+3*7 {
		t.Fatalf("expected 97 saved class-load observations, got %d", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api, suffix := fmt.Sprintf("%d.0", major), fmt.Sprint(major)
		t.Run(api, func(t *testing.T) {
			classes := map[string]string{}
			targets := []string{"H060Load" + suffix}
			templates := []string{"H060Load", "H060Touch"}
			if major == 50 || major == 62 || major == 67 {
				templates = append(templates, "H060Shape")
				targets = append(targets, "H060Shape"+suffix)
				for n := 0; n <= 6; n++ {
					name := fmt.Sprintf("H060Size%d%s", n, suffix)
					var body strings.Builder
					fmt.Fprintf(&body, "public class %s { public static Integer field; ", name)
					for i := 0; i < n; i++ {
						fmt.Fprintf(&body, "public static void v%d() {} ", i)
					}
					classes[name] = body.String() + "}"
				}
			}
			for _, prefix := range templates {
				raw, err := os.ReadFile(filepath.Join(dir, prefix+"API.cls.in"))
				if err != nil {
					t.Fatal(err)
				}
				classes[prefix+suffix] = strings.ReplaceAll(string(raw), "API", suffix)
			}
			index := flowRefsIndex(t, api, classes, nil)
			report := Run(index, Options{SelectedClasses: targets, Parallelism: 1, NoDiskCache: true})
			actual := make(map[string]testreport.Case)
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					actual[c.ClassName+"."+c.MethodName] = c
				}
			}
			for i, row := range rows {
				if row["api"] != api {
					continue
				}
				key := row["class"] + suffix + "." + row["method"]
				t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", key, dir, i+2, row["route"], api)
				c, ok := actual[key]
				want := "Assertion Failed: H060B|" + row["heap_delta"]
				if row["route"] != "isTest" || !ok || c.Status != testreport.StatusFail || c.Problem == nil ||
					c.Problem.Type != "System.AssertException" || c.Problem.Message != want {
					t.Errorf("%s: expected %q, got %s %+v", key, want, c.Status, c.Problem)
				}
				delete(actual, key)
			}
			if len(actual) > 0 {
				t.Errorf("native rows missing for %v", actual)
			}
		})
	}
}
