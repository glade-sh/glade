package apextest

import (
	"cmp"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var heapGrowthMessage = regexp.MustCompile(`Assertion Failed: ([A-Z_]+)\|(\d+(?:\|\d+)*)(\|[A-Za-z]+(?:\|[A-Za-z]+)*)?$`)

// heapGrowth turns the readings of one method into what each added to the
// first. The two orgs of a capture start 816 bytes apart. A number under 150
// is a count of rows, not a reading.
func heapGrowth(outcome string) (first int, growth string) {
	m := heapGrowthMessage.FindStringSubmatch(strings.TrimSpace(outcome))
	if m == nil {
		return 0, outcome
	}
	var parts []string
	for i, text := range strings.Split(m[2], "|") {
		n, err := strconv.Atoi(text)
		switch {
		case err != nil:
			return 0, outcome
		case i == 0:
			first = n
		case n < 150:
			parts = append(parts, "count "+text)
		default:
			parts = append(parts, strconv.Itoa(n-first))
		}
	}
	return first, m[1] + " " + strings.Join(parts, " ") + strings.ReplaceAll(m[3], "|", " ")
}

// How the heap of a saved test grows with one more value or call, step by step,
// each from a method of its own. gaps.tsv lists what Glade does not match.
func TestHeapGrowthNativeConformance(t *testing.T) {
	for _, name := range []string{
		"heap_batch_launch", "heap_batch_scopes", "heap_child_query", "heap_crypto_long", "heap_cursor_locator", "heap_describe_results",
		"heap_dynamic_loops", "heap_dynamic_owner", "heap_job_integer", "heap_license_rows", "heap_map_copies", "heap_object_lifetime", "heap_permission_license",
		"heap_query_loops", "heap_regex_steps", "heap_saved_ids", "heap_scheduled_batch",
	} {
		t.Run(name, func(t *testing.T) { compareHeapGrowth(t, name) })
	}
}

func compareHeapGrowth(t *testing.T, name string) {
	dir := filepath.Join("testdata", "conformance", name)
	type answerKey struct{ api, method string }
	// A batch scope is there at the first reading, so that reading counts too,
	// against the one of the empty case.
	entry := func(method string, first int, empty map[string]int, run, growth string) string {
		if name != "heap_batch_scopes" || empty[run] == 0 || first == 0 {
			return growth
		}
		return "entry " + strconv.Itoa(first-empty[run]) + ", " + growth
	}
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue,org,run")
	empty := map[string]int{}
	run := func(row []string) string { return row[1] + " " + row[9] + " " + row[10] }
	for _, row := range rows {
		if strings.HasSuffix(row[0], ".emptyCase") {
			empty[run(row)], _ = heapGrowth(row[5])
		}
	}
	native := map[answerKey]map[string]bool{}
	for _, row := range rows {
		if row[4] == "Pass" {
			continue // The positive control.
		}
		first, growth := heapGrowth(row[5])
		k := answerKey{row[1], row[0]}
		if native[k] == nil {
			native[k] = map[string]bool{}
		}
		native[k][entry(row[0], first, empty, run(row), growth)] = true
	}
	gaps := map[answerKey]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "method,apis,native,glade,reason") {
			if row[4] == "" {
				t.Fatalf("%s: a gap without a reason: %v", name, row)
			}
			for api := range strings.FieldsSeq(row[1]) {
				gaps[answerKey{api, row[0]}] = row[3]
			}
		}
	}
	apis := map[string]bool{}
	for k := range native {
		apis[k.api] = true
	}
	inBothTiers(t, func(t *testing.T) {
		runConformanceAPIVersions(t, slices.Sorted(maps.Keys(apis)), func(t *testing.T, api string) {
			root := t.TempDir()
			copyHeapGrowthProject(t, dir, root, api)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			outcomes := map[string]string{}
			first := map[string]int{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					id := c.ClassName + "." + c.MethodName
					if c.Problem != nil {
						outcomes[id] = strings.TrimPrefix(c.Problem.Type+": "+c.Problem.ResultMessage(), ": ")
					}
					if c.MethodName == "emptyCase" {
						first[""], _ = heapGrowth(outcomes[id])
					}
				}
			}
			for k, want := range native {
				if k.api != api {
					continue
				}
				start, growth := heapGrowth(outcomes[k.method])
				got := entry(k.method, start, first, "", growth)
				listed, gap := gaps[k]
				switch {
				case want[got] && gap:
					t.Errorf("%s %s %s: %q matches native: remove it from gaps.tsv", name, k.method, api, got)
				case !want[got] && (!gap || listed != got):
					t.Errorf("NATIVE %s/org.tsv\nDIFFERS\t%s\t%s\t%s\t%s", name, k.method, api, strings.Join(slices.SortedFunc(maps.Keys(want), cmp.Compare[string]), " or "), got)
				}
			}
		})
	})
}

// The saved source references the custom objects and their record types.
// Preserve the metadata directory structure of the deployed project.
func copyHeapGrowthProject(t *testing.T, dir, root, api string) {
	t.Helper()
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	err := filepath.WalkDir(dir, func(path string, file fs.DirEntry, err error) error {
		if err != nil || file.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(filepath.ToSlash(rel), "objects/") && strings.HasSuffix(rel, "-meta.xml") {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			writeFile(t, filepath.Join(filepath.Dir(classes), rel), string(data))
			return nil
		}
		if filepath.Ext(path) != ".cls" {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(classes, file.Name()), string(body))
		writeFile(t, filepath.Join(classes, file.Name()+"-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

}

func TestHeapGrowthProjectSchema(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "objects", "Notebook__c", "Notebook__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Notebook</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>Notebooks</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeFile(t, filepath.Join(dir, "objects", "Notebook__c", "recordTypes", "Paper.recordType-meta.xml"), `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Paper</fullName><active>true</active><label>Paper</label></RecordType>`)
	writeFile(t, filepath.Join(dir, "BookCheck.cls"), `@IsTest private class BookCheck { @IsTest static void types(){System.assertEquals(2, Notebook__c.SObjectType.getDescribe().getRecordTypeInfos().size());} }`)
	root := t.TempDir()
	copyHeapGrowthProject(t, dir, root, "62.0")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Status != "pass" {
		t.Fatalf("describe: %+v", run.Suites)
	}
}

func TestHeapGrowthTrailingWords(t *testing.T) {
	for _, tc := range []struct {
		message, want string
	}{
		{"H|374|467|475|491|false", "H 93 101 117 false"},
		{"H|1190|1283|1291|1307|false", "H 93 101 117 false"},
		{"H|404|464|472|990|true", "H 60 68 586 true"},
		{"H|675|683|3", "H 8 count 3"},
	} {
		if _, got := heapGrowth("Assertion Failed: " + tc.message); got != tc.want {
			t.Errorf("%s yielded %q, want %q", tc.message, got, tc.want)
		}
	}
}

// A held field map costs twelve bytes, four for each name and the length of the
// names. Glade does not list the same fields as those orgs, so its own map is
// held against the same price.
//
// NATIVE heap5 testdata/conformance/heap_field_map/org.tsv:2-43 isTest 50.0-68.0
func TestHeapFieldMapNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/heap_field_map"
	number := func(text string) int {
		n, err := strconv.Atoi(text)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Two maps cost eight less than twice one: the reading between them is missing.
	price := func(method string, names, characters int) int {
		if one := 12 + 4*names + characters; method != "twice" {
			return one
		} else {
			return 2*one - 8
		}
	}
	apis := map[string]map[string]bool{}
	for i, r := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if got, want := number(r["after"])-number(r["before"]), price(r["method"], number(r["names"]), number(r["characters"])); got != want {
			t.Errorf("org.tsv:%d %s: %d, the price gives %d", i+2, r["method"], got, want)
		}
		if apis[r["api"]] == nil {
			apis[r["api"]] = map[string]bool{}
		}
		apis[r["api"]][r["method"]] = true
	}
	source := readFixtureFile(t, filepath.Join(dir, "Hp5Fields.cls"))
	inBothTiers(t, func(t *testing.T) {
		runConformanceAPIVersions(t, slices.Sorted(maps.Keys(apis)), func(t *testing.T, api string) {
			seen := 0
			for _, suite := range Run(flowRefsIndex(t, api, map[string]string{"Hp5Fields": source}, nil), Options{NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					if !apis[api][c.MethodName] || c.Problem == nil {
						continue
					}
					_, message, _ := strings.Cut(c.Problem.Message, "H|")
					parts := strings.Split(message, "|")
					if len(parts) != 4 {
						t.Fatalf("%s: %q", c.MethodName, c.Problem.Message)
					}
					seen++
					if got, want := number(parts[1])-number(parts[0]), price(c.MethodName, number(parts[2]), number(parts[3])); got != want {
						t.Errorf("NATIVE heap_field_map %s: %d for %s names with %s characters, want %d", c.MethodName, got, parts[2], parts[3], want)
					}
				}
			}
			if seen != len(apis[api]) {
				t.Errorf("%d of %d methods answered", seen, len(apis[api]))
			}
		})
	})
}
