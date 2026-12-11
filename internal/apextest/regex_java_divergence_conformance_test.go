package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// regex_java_divergence holds native Salesforce observations of java.util.regex
// behavior that Glade's translator layer must follow: \p property names, the
// exception type and text of malformed patterns, replacement strings, line
// terminators, case folding, octal and surrogate escapes, quoting, lookbehind
// limits, stack overflow, and Pattern/Matcher text.
//
// cases.tsv (id, group, snippet) is the Apex each row runs. org.tsv (api,
// context, id, value) is the captured observation, an anonymous run and an
// @IsTest run for each captured API. A row that Salesforce answered
// differently on repeated runs keeps each observed value.
// carried.tsv pins the Glade value of each known disagreement at 62.0 and
// 67.0. Rows at other APIs must match an observed native value.
const regexJavaDivergenceFixture = "testdata/regex_java_divergence"

const regexJavaDivergenceWrap = "try { %s } catch (Exception e) { observation = 'EXC ' + e.getTypeName() + '|' + (e instanceof StringException) + '|' + String.valueOf(e.getMessage()).replace('\\n','\\\\n'); }"

type regexDivergenceRow struct {
	api, context, id string
	values           []string
}

type regexDivergenceCarry struct {
	value, reason string
}

// readRegexDivergenceTSV splits lines on tabs without CSV quoting: every value
// is a JSON string, so a leading quote must reach the decoder intact.
func readRegexDivergenceTSV(t *testing.T, name string) [][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(regexJavaDivergenceFixture, name))
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for n, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		if n == 0 || line == "" {
			continue
		}
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

func loadRegexDivergence(t *testing.T) (snippets map[string]string, rows []regexDivergenceRow, carried map[string]regexDivergenceCarry) {
	t.Helper()
	snippets = map[string]string{}
	for _, row := range readRegexDivergenceTSV(t, "cases.tsv") {
		var snippet string
		if err := json.Unmarshal([]byte(row[2]), &snippet); err != nil {
			t.Fatal(err)
		}
		snippets[row[0]] = snippet
	}
	byKey := map[string]*regexDivergenceRow{}
	var order []string
	for _, row := range readRegexDivergenceTSV(t, "org.tsv") {
		var value string
		if err := json.Unmarshal([]byte(row[3]), &value); err != nil {
			t.Fatal(err)
		}
		key := row[0] + "|" + row[1] + "|" + row[2]
		if byKey[key] == nil {
			byKey[key] = &regexDivergenceRow{api: row[0], context: row[1], id: row[2]}
			order = append(order, key)
		}
		byKey[key].values = append(byKey[key].values, value)
	}
	for _, key := range order {
		rows = append(rows, *byKey[key])
	}
	carried = map[string]regexDivergenceCarry{}
	for _, row := range readRegexDivergenceTSV(t, "carried.tsv") {
		var value string
		if err := json.Unmarshal([]byte(row[2]), &value); err != nil {
			t.Fatal(err)
		}
		carried[row[0]+"|"+row[1]] = regexDivergenceCarry{value: value, reason: row[3]}
	}
	return snippets, rows, carried
}

// checkRegexDivergenceRow compares one observation with its native values.
func checkRegexDivergenceRow(t *testing.T, row regexDivergenceRow, observed string, carried map[string]regexDivergenceCarry, citation string) {
	t.Helper()
	carry, isCarried := carried[row.id+"|"+row.context]
	if !isCarried {
		carry, isCarried = carried[row.id+"|*"]
	}
	matches := false
	for _, want := range row.values {
		matches = matches || observed == want
	}
	if isCarried && (row.api == "62.0" || row.api == "67.0") {
		if matches {
			t.Fatalf("%s now matches Salesforce; remove it from carried.tsv", row.id)
		}
		if observed != carry.value {
			t.Fatalf("carried row %s changed\n got  %q\n held %q\n native %q\n (%s)", row.id, observed, carry.value, row.values, carry.reason)
		}
		t.Logf("CARRIED %s: %s", row.id, carry.reason)
		return
	}
	if !matches {
		t.Fatalf("%s\n got    %q\n native %q", citation, observed, row.values)
	}
}

func TestRegexJavaDivergenceNativeAnonymousRows(t *testing.T) {
	snippets, rows, carried := loadRegexDivergence(t)
	if len(snippets) < 900 {
		t.Fatalf("cases: %d", len(snippets))
	}
	count := 0
	for _, row := range rows {
		if row.context != "anonymous" {
			continue
		}
		snippet, ok := snippets[row.id]
		if !ok {
			t.Fatalf("org row %s has no case", row.id)
		}
		count++
		t.Run(row.api+"/"+row.id, func(t *testing.T) {
			if carry, held := carried[row.id+"|anonymous"]; held && strings.HasPrefix(carry.reason, "SLOW") && row.api == "62.0" {
				// A slow carried row runs at 67.0 only; Apex shards reject
				// skips, so the other API returns without comparing.
				return
			}
			body := "String observation;\n" + fmt.Sprintf(regexJavaDivergenceWrap, snippet)
			observed := runRegexDivergenceAnonymous(t, body, row.api, strings.HasPrefix(row.values[0], "COMPILE "))
			checkRegexDivergenceRow(t, row, observed, carried, fmt.Sprintf("NATIVE %s %s/org.tsv anonymous %s", row.id, regexJavaDivergenceFixture, row.api))
		})
	}
	if count < 1500 {
		t.Fatalf("anonymous rows: %d", count)
	}
}

// runRegexDivergenceAnonymous runs one anonymous block and returns what it
// stored in observation. A compile or runtime failure reads as the native
// COMPILE or FAIL text.
//
// A row whose native answer is a compile error also goes through the semantic
// checker, which owns the rejections the VM parser does not make (u6 rows).
func runRegexDivergenceAnonymous(t *testing.T, body, api string, semanticCompile bool) string {
	t.Helper()
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return "COMPILE " + err.Error()
	}
	if semanticCompile {
		index := typesys.Build(project.Project{Root: t.TempDir(), SourceAPIVersion: api}, schema.Schema{})
		for _, d := range sema.AnalyzeAnonymous(index, body, api).Diagnostics {
			if d.Severity != diagnostic.Error {
				continue
			}
			if d.NativeMessage != "" {
				return "COMPILE " + d.NativeMessage
			}
			return "COMPILE " + d.Message
		}
	}
	machine := vm.New(nil)
	if _, err := machine.Execute(program); err != nil {
		return "FAIL " + strings.TrimPrefix(err.Error(), "System.")
	}
	// The native debug log drops NUL characters, so the anonymous rows hold the
	// text without them; the @IsTest rows keep them.
	return strings.ReplaceAll(machine.Globals["observation"].Text, "\x00", "")
}

func TestRegexJavaDivergenceNativeIsTestRows(t *testing.T) {
	snippets, rows, carried := loadRegexDivergence(t)
	byAPI := map[string][]regexDivergenceRow{}
	for _, row := range rows {
		if row.context == "isTest" {
			if _, ok := snippets[row.id]; !ok {
				t.Fatalf("org row %s has no case", row.id)
			}
			byAPI[row.api] = append(byAPI[row.api], row)
		}
	}
	if len(byAPI) != 19 {
		t.Fatalf("named API versions: got %d, want 19", len(byAPI))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		if len(byAPI[api]) == 0 {
			t.Fatalf("no named rows at API %s", api)
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			classes := stageRegexDivergenceTestClasses(t, root, api)
			if len(classes) < 30 {
				t.Fatalf("test classes at %s: %d", api, len(classes))
			}
			index := loadTestIndex(t, root)
			result := Run(index, Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
			observations := map[string]string{}
			for _, suite := range result.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil {
						t.Fatalf("%s.%s passed: the row assertion cannot pass", suite.Name, c.MethodName)
					}
					_, value, ok := strings.Cut(c.Problem.Message, ", Actual: ")
					if !ok {
						value = "TESTOUTCOME " + c.Problem.Message
					}
					observations[strings.ToLower(c.MethodName)] = value
				}
			}
			for _, row := range byAPI[api] {
				row := row
				t.Run(row.id, func(t *testing.T) {
					observed, ok := observations[strings.ToLower(row.id)]
					if !ok {
						t.Fatalf("no observation for %s", row.id)
					}
					checkRegexDivergenceRow(t, row, observed, carried, fmt.Sprintf("NATIVE %s %s/org.tsv isTest %s", row.id, regexJavaDivergenceFixture, api))
				})
			}
		})
	}
}

// The fixture has dedicated 62.0 and 67.0 sources. The other captures reuse
// the 67.0 class bodies with the class name and metadata set to the target API.
func stageRegexDivergenceTestClasses(t *testing.T, root, api string) []string {
	t.Helper()
	suffix, ok := strings.CutSuffix(api, ".0")
	if !ok {
		t.Fatalf("invalid API version %q", api)
	}
	templateAPI := api
	if api != "62.0" && api != "67.0" {
		templateAPI = "67.0"
	}
	templateSuffix := strings.TrimSuffix(templateAPI, ".0")
	classDir := filepath.Join("force-app", "main", "default", "classes")
	sourceDir := filepath.Join(regexJavaDivergenceFixture, "project", classDir)
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	var classes []string
	for _, entry := range entries {
		class, isClass := strings.CutSuffix(entry.Name(), ".cls")
		prefix, matchesAPI := strings.CutSuffix(class, templateSuffix)
		if !isClass || !matchesAPI {
			continue
		}
		name := prefix + suffix
		body, err := os.ReadFile(filepath.Join(sourceDir, class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		meta, err := os.ReadFile(filepath.Join(sourceDir, class+".cls-meta.xml"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, classDir, name+".cls"), strings.Replace(string(body), "class "+class, "class "+name, 1))
		writeFile(t, filepath.Join(root, classDir, name+".cls-meta.xml"), strings.Replace(string(meta), "<apiVersion>"+templateAPI+"</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1))
		classes = append(classes, name)
	}
	return classes
}
