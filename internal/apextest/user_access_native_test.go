package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE the Knowledge User flag gives write access to articles, for the administrator too
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1KbUnDml, N1KbALDml, N1KbAUDml 50.0-68.0
// NATIVE a publishing method reports the user, the Id, then the state of the article
// internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1Kb*Unk, N1Kb*Bad, N1Kb*Null, N1K2*, N1K4* 50.0-68.0
func TestKnowledgeAccessByUserNativeConformance(t *testing.T) {
	messages := strings.NewReplacer(knowledgeMessages(t)...)
	runUserAccessFixture(t, "knowledge_access_by_user", knowledgeNotModelled, func(text string) string {
		return validationStatus.ReplaceAllString(messages.Replace(text), "")
	})
}

// Glade describes ValidationStatus also in an org whose Knowledge settings do
// not show the field.
var validationStatus = regexp.MustCompile(`,validationstatus[^,; ]{4}`)

// captureGap names captured observations that Glade does not reproduce yet.
// An empty key pattern stands for the whole case.
type captureGap struct{ cases, keys, reason string }

var knowledgeNotModelled = []captureGap{
	{`^N1Kb(SU|SL)(Dml|Mode|Draft)$`, ``, "a Standard User without object permission does not see the type at all"},
	{`^N1K2Vis(Un|SR|LR|LRE)$`, ``, "a query of draft articles needs a permission of its own"},
	{`^N1K5(One[23]|None0)$`, ``, "a permission set insert checks the permissions its permissions depend on"},
	{`^N1K8(Un|Raw)2$`, `adAg`, "a query of draft articles needs a permission of its own"},
	{`^N1Kb(Un|AU)Draft$`, `query`, "a query of draft articles needs a permission of its own"},
	{`Raw`, `a[is][FLMTQ]*S|kaIns`, "before API 67 the test's own user, outside runAs, reaches the required fields of an article insert"},
	{`^N1K13Un$`, `dup`, "article URL names are not checked for duplicates"},
	{`.`, `uvL`, "the capture reused a list that an earlier step had changed"},
}

// withoutGaps drops the listed keys from an observation "key=value; key=value".
func withoutGaps(gaps []captureGap, name, text string) string {
	var keys []string
	for _, gap := range gaps {
		if regexp.MustCompile(gap.cases).MatchString(name) {
			keys = append(keys, gap.keys)
		}
	}
	if len(keys) == 0 {
		return text
	}
	dropped := regexp.MustCompile(`^(?:` + strings.Join(keys, "|") + `)=`)
	start := regexp.MustCompile(`^\w+=`)
	var kept []string
	drop := false
	for _, part := range strings.Split(text, "; ") {
		if start.MatchString(part) {
			drop = dropped.MatchString(part)
		}
		if !drop {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, "; ")
}

func knowledgeMessages(t *testing.T) []string {
	var pairs []string
	for _, line := range fixtureLines(t, "testdata/conformance/knowledge_access_by_user/messages.tsv") {
		name, message, _ := strings.Cut(line, "\t")
		pairs = append(pairs, message, name)
	}
	return pairs
}

// NATIVE user mode hides a custom metadata record that points to an object or a field the user cannot read
// internal/apextest/testdata/conformance/custom_metadata_target_access/org.tsv istest 50.0, 62.0, 66.0-68.0
// NATIVE top-level anonymous Apex reads those records in user mode at every API version
// internal/apextest/testdata/conformance/custom_metadata_target_access/org.tsv anonymous b_* 50.0-68.0
func TestCustomMetadataTargetAccessNativeConformance(t *testing.T) {
	names := regexp.MustCompile(`(?:^|,)((?:Rule__r\.)?DeveloperName=\w+)`)
	gaps := []captureGap{{`^b_(sys|stS)$`, ``, "top-level anonymous Apex may not ask for SYSTEM_MODE"}}
	runUserAccessFixture(t, "custom_metadata_target_access", gaps, func(text string) string {
		count, records, ok := strings.Cut(text, "[")
		if !ok {
			return text
		}
		// Only the names: durable Ids and the added columns are not part of this rule.
		var kept []string
		for _, record := range strings.Split(strings.TrimSuffix(records, "]"), "|") {
			var fields []string
			for _, match := range names.FindAllStringSubmatch(record, -1) {
				fields = append(fields, match[1])
			}
			kept = append(kept, strings.Join(fields, ","))
		}
		slices.Sort(kept)
		return count + "[" + strings.Join(kept, "|") + "]"
	})
}

// NATIVE child rows and semi-join rows follow the same rule
// internal/apextest/testdata/conformance/custom_metadata_child_access/org.tsv istest, anonymous 50.0, 62.0, 67.0, 68.0
func TestCustomMetadataChildAccessNativeConformance(t *testing.T) {
	runUserAccessFixture(t, "custom_metadata_child_access", nil, func(text string) string { return text })
}

func fixtureLines(t *testing.T, path string) []string {
	t.Helper()
	return strings.Split(strings.TrimSpace(readTestFile(t, path)), "\n")[1:]
}

func runUserAccessFixture(t *testing.T, name string, gaps []captureGap, reduce func(string) string) {
	fixture := filepath.Join("testdata/conformance", name)
	text := func(encoded string) (out string) {
		if err := json.Unmarshal([]byte(encoded), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	source := map[string]string{}
	for _, line := range fixtureLines(t, filepath.Join(fixture, "cases.tsv")) {
		name, code, _ := strings.Cut(line, "\t")
		source[name] = text(code)
	}
	helpers := regexp.MustCompile(`<helpers\d+>`)
	rows := map[string][][]string{}
	for _, line := range fixtureLines(t, filepath.Join(fixture, "org.tsv")) {
		row := strings.Split(line, "\t")
		rows[row[2]] = append(rows[row[2]], row)
	}
	compileError := regexp.MustCompile(`^line \d+, column \d+: `)
	ids := regexp.MustCompile(`\b(01I|m01|00N|000|005|ka0|kA0|001)[0-9A-Za-z]{12,15}\b`)
	for api, rows := range rows {
		runConformanceSubtestParallel(t, api, func(t *testing.T) {
			root := emptyProjectAtAPI(t, api)
			if files := filepath.Join(fixture, "force-app"); dirExists(files) {
				if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(files)); err != nil {
					t.Fatal(err)
				}
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), readTestFile(t, filepath.Join(fixture, "project-scratch-def.json")))
			writeClass := func(name string) string {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, helpers.ReplaceAllStringFunc(source[name], func(name string) string { return source[strings.Trim(name, "<>")] }))
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				return path
			}
			compileErrors := func() string {
				var messages []string
				for _, item := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if item.Severity == diagnostic.Error {
						messages = append(messages, item.Message)
					}
				}
				return strings.Join(messages, "\n")
			}
			observed := map[string]string{}
			for _, row := range rows {
				// A class that does not deploy is not part of the test run.
				if where := compileError.FindString(text(row[4])); where != "" {
					path := writeClass(row[0])
					observed[row[0]+"."+row[1]] = where + compileErrors()
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, row := range rows {
				if row[3] == "istest" && observed[row[0]+"."+row[1]] == "" {
					writeClass(row[0])
				}
			}
			if message := compileErrors(); message != "" {
				t.Errorf("native deploys these classes: %s", message)
			}
			index := loadTestIndex(t, root)
			for _, suite := range Run(index, Options{Parallelism: 4, NoDiskCache: true}).Suites {
				for _, result := range suite.Cases {
					message := "no assertion"
					if result.Problem != nil {
						message = result.Problem.ResultMessage()
						if _, after, ok := strings.Cut(message, "OBS|"); ok {
							message = after
						} else {
							message = result.Problem.Type + ": " + message
						}
					}
					observed[result.ClassName+"."+result.MethodName] = message
				}
			}
			for _, row := range rows {
				if slices.ContainsFunc(gaps, func(gap captureGap) bool { return gap.keys == "" && regexp.MustCompile(gap.cases).MatchString(row[0]) }) {
					continue
				}
				native := text(row[4])
				got, ran := observed[row[0]+"."+row[1]]
				if row[3] == "anonymous" {
					got, ran = userAccessAnonymousOutcome(t, index, source[row[0]], api), true
				}
				got = ids.ReplaceAllString(got, "$1<id>")
				native, got = reduce(native), reduce(got)
				native, got = withoutGaps(gaps, row[0], native), withoutGaps(gaps, row[0], got)
				// The org cuts a long message.
				if start, cut := strings.CutSuffix(native, "…"); cut && strings.HasPrefix(got, start) {
					continue
				}
				if !ran || got != native {
					t.Errorf("%s.%s %s\nnative = %s\n glade = %s", row[0], row[1], row[3], native, got)
				}
			}
		})
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func userAccessAnonymousOutcome(t *testing.T, index typesys.Index, code, api string) string {
	t.Helper()
	index.Project.SourceAPIVersion = api
	prepared, err := PrepareToolingAnonymousSource(code, index)
	if err != nil {
		return err.Error()
	}
	defer prepared.Close()
	for _, item := range sema.AnalyzeAnonymous(MergeAnonymousIndex(index, prepared.Index), prepared.Body, api).Diagnostics {
		if item.Severity == diagnostic.Error {
			return item.Message
		}
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runtime := CompileProjectRuntimeForRequest(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return err.Error()
	}
	result, err := runner.execute(program, func(machine *vm.VM) {
		machine.SetToolingExecuteAnonymous(true)
		if err := prepared.RegisterRuntime(machine); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		_, message, ok := strings.Cut(err.Error(), "OBS|")
		if !ok {
			message = err.Error()
		}
		return message
	}
	return strings.TrimPrefix(strings.Join(result.Debug, "\n"), "OBS|")
}
