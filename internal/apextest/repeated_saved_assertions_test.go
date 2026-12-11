package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Run the owned saved Apex at its class API. Keep method, failure status and
// exception type exact before comparing the observation in the assertion.
func checkRepeatedSavedAssertions(t *testing.T, table, classesDir string, firstAPI, lastAPI int, entries []string, check func(*testing.T, string, []string), clockStart ...string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance")
	byCase := make(map[string][]map[string]string)
	rows := readNativeTSV(t, filepath.Join(fixture, "g3fix_ledger", "repeated_assertions", table+".tsv"))
	for _, row := range rows {
		key := row["api"] + "/" + row["entry"]
		byCase[key] = append(byCase[key], row)
	}
	if len(byCase) != (lastAPI-firstAPI+1)*len(entries) {
		t.Fatalf("unexpected native case count %d", len(byCase))
	}
	for major := firstAPI; major <= lastAPI; major++ {
		api := strconv.Itoa(major) + ".0"
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if len(clockStart) > 0 {
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  clock:\n    start: '"+clockStart[0]+"'\n")
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"Version Oracle","edition":"Developer"}`)
			source := filepath.Join(fixture, classesDir)
			for _, kind := range []string{"cls", "page"} {
				dir, dest, metadata := source, "classes", "ApexClass"
				if kind == "page" {
					dir, dest, metadata = filepath.Join(source, "../pages"), "pages", "ApexPage"
				}
				files, err := filepath.Glob(filepath.Join(dir, "*."+kind))
				if err != nil || kind == "cls" && len(files) == 0 {
					t.Fatalf("fixture sources in %s: %v", dir, err)
				}
				for _, file := range files {
					data, err := os.ReadFile(file)
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(root, "force-app/main/default", dest, filepath.Base(file))
					writeFile(t, path, string(data))
					meta := "<" + metadata + "><apiVersion>" + api + "</apiVersion></" + metadata + ">"
					if kind == "page" {
						data, err := os.ReadFile(file + "-meta.xml")
						if err != nil {
							t.Fatal(err)
						}
						a := strings.Index(string(data), "<apiVersion>")
						b := strings.Index(string(data), "</apiVersion>")
						if a < 0 || b < a {
							t.Fatal("missing page API version")
						}
						meta = string(data[:a]) + "<apiVersion>" + api + string(data[b:])
					}
					writeFile(t, path+"-meta.xml", meta)
				}
			}
			index := loadTestIndex(t, root)
			for _, entry := range entries {
				t.Run(entry, func(t *testing.T) {
					class, method, ok := strings.Cut(entry, ".")
					if !ok {
						t.Fatal("expected Class.method")
					}
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one Apex result: %+v", run.Summary())
					}
					got := run.Suites[0].Cases[0]
					if got.ClassName != class || got.MethodName != method || got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != "System.AssertException" {
						t.Fatalf("unexpected saved method outcome: %+v", got)
					}
					message := strings.TrimPrefix(got.Problem.NativeResultMessage(), got.Problem.Type+": ")
					var native, prefixes []string
					for _, row := range byCase[api+"/"+entry] {
						if row["status"] != "fail" || row["exception_type"] != got.Problem.Type {
							t.Fatal("native status or exception differs", row["capture"])
						}
						if strings.HasPrefix(row["capture"], "metadata-prefix-") {
							if len(row["exception_type"]+": "+row["message"]) != 750 || !strings.HasPrefix(message, row["message"]) {
								t.Fatal("Glade differs within the captured metadata validation prefix")
							}
							prefixes = append(prefixes, row["message"])
						} else {
							native = append(native, row["message"])
						}
					}
					if len(native) == 0 {
						t.Fatal("missing native observations")
					}
					for _, prefix := range prefixes {
						corroborated := 0
						for _, full := range native {
							if len(full) > len(prefix) && strings.HasPrefix(full, prefix) {
								corroborated++
							}
						}
						if corroborated < 2 {
							t.Fatal("metadata validation prefix needs two complete native assertions")
						}
					}
					check(t, message, native)
				})
			}
		})
	}
}

// A capture-dependent component can vary only when Salesforce itself returned
// more than one value for this exact method and class API.
func checkNativeConstant[T comparable](t *testing.T, field string, got T, native []T) {
	t.Helper()
	if len(native) == 0 {
		t.Fatal("missing native values for", field)
	}
	for _, other := range native[1:] {
		if other != native[0] {
			return
		}
	}
	if got != native[0] {
		t.Fatalf("%s = %v, identical native captures give %v", field, got, native[0])
	}
}
