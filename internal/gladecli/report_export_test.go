package gladecli

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/glade-sh/glade/internal/runartifact"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestReportExportConfinesSavedRunFiles(t *testing.T) {
	for _, scenario := range []string{"regular", "file-link", "directory-link", "outside-run", "inside-output", "inside-output-alias", "output-hardlink"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			runsDir := filepath.Join(root, "runs")
			runDir := filepath.Join(runsDir, "run")
			outside := filepath.Join(root, "outside", "sentinel.txt")
			writeTestFile(t, outside, "outside sentinel must never be exported")
			writeTestFile(t, filepath.Join(runDir, "safe.txt"), "public report")
			switch scenario {
			case "file-link", "directory-link":
				target := outside
				if scenario == "directory-link" {
					target = filepath.Dir(outside)
				}
				if err := os.Symlink(target, filepath.Join(runDir, "linked")); err != nil {
					t.Fatal(err)
				}
			case "outside-run":
				runDir = filepath.Dir(outside)
			}
			latest, err := json.Marshal(map[string]string{"runDir": runDir, "runId": "run"})
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(runsDir, "latest.json"), string(latest))
			output := filepath.Join(root, "report.zip")
			if scenario == "inside-output" {
				output = filepath.Join(runDir, "report.zip")
			}
			if scenario == "inside-output-alias" {
				alias := filepath.Join(root, "run-alias")
				if err := os.Symlink(runDir, alias); err != nil {
					t.Fatal(err)
				}
				output = filepath.Join(alias, "report.zip")
			}
			if scenario == "output-hardlink" {
				if err := os.Link(filepath.Join(runDir, "safe.txt"), output); err != nil {
					t.Fatal(err)
				}
			}
			err = runReportExportLatest(runsDir, output, "zip", io.Discard)
			valid := scenario == "regular" || scenario == "output-hardlink"
			if valid && err != nil {
				t.Fatal(err)
			}
			if !valid && err == nil {
				t.Fatal("export accepted a link or a run outside the selected runs directory")
			}
			if scenario == "output-hardlink" {
				data, err := os.ReadFile(filepath.Join(runDir, "safe.txt"))
				if err != nil || string(data) != "public report" {
					t.Fatalf("export changed source: %q, %v", data, err)
				}
			}
			archive, openErr := zip.OpenReader(output)
			if openErr != nil {
				if scenario == "regular" {
					t.Fatal(openErr)
				}
				return
			}
			defer archive.Close()
			if scenario == "regular" && (len(archive.File) != 1 || archive.File[0].Name != "safe.txt") {
				t.Fatalf("normal export entries = %#v", archive.File)
			}
			for _, file := range archive.File {
				reader, err := file.Open()
				if err != nil {
					t.Fatal(err)
				}
				data, err := io.ReadAll(reader)
				reader.Close()
				if err != nil || bytes.Contains(data, []byte("outside sentinel")) {
					t.Fatalf("unsafe exported content: entry=%s readError=%v", file.Name, err)
				}
			}
		})
	}
}

func TestHistoricalAssertionReports(t *testing.T) {
	const key = "archived-fixture-key"
	t.Setenv("SF_SESSION_ID", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root, run := newHistoricalRun(t, "results.json", "summary.md")
	assertion := testreport.Case{
		Name: "probe", Status: testreport.StatusFail, Reason: testreport.ReasonAssertion,
		Problem: &testreport.Problem{Type: "System.AssertException", Message: `expected {"` + key + `":1}`},
	}
	result := testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{assertion}}}}
	if err := run.WriteJSON("results.json", result); err != nil {
		t.Fatal(err)
	}
	var summary, junit bytes.Buffer
	if err := testreport.WriteConsole(&summary, result); err != nil {
		t.Fatal(err)
	}
	if err := testreport.WriteJUnitXML(&junit, result); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, run.Path("summary.md"), summary.String())
	writeTestFile(t, run.Path("junit.xml"), junit.String())
	t.Setenv("SF_SESSION_ID", key)
	var show bytes.Buffer
	if err := runReportShowLatest(root, true, &show); err != nil {
		t.Fatal(err)
	}
	check := func(name, text string) {
		if strings.Contains(text, key) || !strings.Contains(text, "[REDACTED]") {
			t.Errorf("%s retained raw assertion key or discarded the result", name)
		}
	}
	check("show latest", show.String())
	files := exportRunFiles(t, root, io.Discard)
	if len(files) != 3 {
		t.Fatalf("export contained %d of the three historical files", len(files))
	}
	for name, body := range files {
		check(name, body)
	}
}

func TestHistoricalZIPRecoversSiblingsFromTruncatedResults(t *testing.T) {
	const key = "archive-recovery-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const sibling = "\x00intact sibling\xff\r\n"
	const summary = "# Saved summary\n\n  Probe.test\n  System.AssertException: expected\n\nNext:\n\nArtifacts:\n" + `{"` + key + `":1}` + "\n\nNext:\n  glade test failed\n"
	archive := exportHistoricalZIP(t, map[string]string{
		"results.json":         `{"suites":[{"cases":[{"reason":"assertion","problem":{"message":"expected {\"` + key + `\":1}"`,
		"summary.md":           summary,
		"junit.xml":            `<testsuite><testcase name="probe"><failure message="expected {&quot;` + key + `&quot;:1}"><![CDATA[actual {"` + key + `":2}]]></failure></testcase></testsuite>`,
		"artifacts/intact.bin": sibling,
	})
	if archive["artifacts/intact.bin"] != sibling {
		t.Fatal("ZIP did not recover the intact sibling byte for byte")
	}
	if archive["summary.md"] != strings.ReplaceAll(summary, key, "[REDACTED]") {
		t.Fatal("ZIP did not recover the redacted summary")
	}
	testcase := readHistoricalJUnit(t, archive["junit.xml"], 1)[0]
	if testcase.Name != "probe" || testcase.Failure.Message != `expected {"[REDACTED]":1}` || testcase.Failure.Text != `actual {"[REDACTED]":2}` {
		t.Fatal("ZIP did not recover the JUnit failure with its redacted message and details")
	}
	for name, body := range archive {
		if strings.Contains(body, key) {
			t.Errorf("ZIP member %s exposed an assertion key", name)
		}
	}
}

func TestHistoricalZIPRecoversCompleteCases(t *testing.T) {
	const key = "archived-complete-case"
	t.Setenv("SF_SESSION_ID", key)
	const jsonPrefix = `{"future":42,"suites":[{"cases":[{"name":"passing"},{"reason":"assertion","problem":{"message":"expected {\"` + key + `\":1}"}}`
	const xmlPrefix = `<j:testsuite xmlns:j="urn:example"><j:testcase name="passing"/><j:testcase><failure>expected {&#34;` + key + `&#34;:1}</failure></j:testcase>`
	for _, suffix := range []string{`,{"name":"partial`, `,{"name":!}`, ` {"name":"missing comma"}`} {
		archive := exportHistoricalZIP(t, map[string]string{
			"results.json": jsonPrefix + suffix,
			"junit.xml":    xmlPrefix + `<j:testcase><failure message="partial`,
		})
		if archive["results.json"] != strings.ReplaceAll(jsonPrefix, key, "[REDACTED]")+`]}]}` {
			t.Error("ZIP lost complete saved cases or retained their assertion key")
		}
		if archive["junit.xml"] != strings.ReplaceAll(xmlPrefix, key, "[REDACTED]")+`</j:testsuite>` {
			t.Error("ZIP lost complete JUnit cases or retained their assertion key")
		}
	}
}

func TestHistoricalZIPPreservesUnknownJSONFields(t *testing.T) {
	const key = "archive-extensions-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const result = `{"futureRun":{"counter":9007199254740993},"suites":[{"futureSuite":42,"cases":[{"reason":"assertion","futureCase":false,"problem":{"message":"expected {\"` + key + `\":1}","futureProblem":["ok",null]}}]}]}`
	archive := exportHistoricalZIP(t, map[string]string{"results.json": result})
	data := archive["results.json"]
	// Compare the whole document semantically, keeping exact JSON numbers.
	if !reflect.DeepEqual(parseHistoricalJSON(t, data), parseHistoricalJSON(t, strings.ReplaceAll(result, key, "[REDACTED]"))) {
		t.Fatal("historical JSON changed outside the assertion key or retained the key")
	}
}

func parseHistoricalJSON(t *testing.T, data string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(data))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestHistoricalZIPMasksEachAssertionMessageSpelling(t *testing.T) {
	const key = "archive-alias-fixture"
	t.Setenv("SF_SESSION_ID", key)
	for _, duration := range []string{`42`, `{"historicalUnit":"ticks"}`} {
		result := `{"durationMs":` + duration + `,"future":9007199254740993,"suites":[{"cases":[{"reason":"assertion","problem":{"Message":"first {\"` + key + `\":1}","message":"second {\"` + key + `\":2}"}}]}]}`
		archive := exportHistoricalZIP(t, map[string]string{"results.json": result})
		data := archive["results.json"]
		want := strings.ReplaceAll(result, key, "[REDACTED]")
		if !reflect.DeepEqual(parseHistoricalJSON(t, data), parseHistoricalJSON(t, want)) {
			t.Errorf("duration %s: an assertion message, its spelling, or a historical field changed unexpectedly", duration)
		}
	}
}

func TestHistoricalZIPRedactsReportsIndependently(t *testing.T) {
	const key = "archive-independent-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const assertionSummary = "\r\n  Probe.test\r\n  System.AssertException: Assertion Failed: custom notes\r\n\r\n" +
		"Followup: Expected: {\r\n" + `    "` + key + `":1}, Actual: {}` + "\r\n"
	const assertionStack = "\r\n  Class.Probe.test: line 3, column 1\r\n\r\n" +
		`  /work/Example{"` + key + `":4}.cls:3` + "\r\n\r\nNext:\r\n  glade test failed\r\n"
	const compileSummary = "Compile errors excluded 1 class:\r\n" +
		`  Example  Unexpected {"` + key + `":2}` + "\r\n"
	const runtimeSummary = `  System.TypeException: Unexpected {"` + key + `":3}` + "\r\n"
	const summary = "# Custom heading\r\n" + compileSummary + runtimeSummary + assertionSummary + assertionStack
	wantSummary := "# Custom heading\r\n" + compileSummary + runtimeSummary +
		strings.ReplaceAll(assertionSummary, key, "[REDACTED]") + assertionStack
	const junit = "<testsuite>\n" +
		"  <properties><property name='fixture' value='saved'/></properties>\n" +
		"  <testcase name='probe'><failure type='assertion' message='expected {&quot;" + key + "&quot;:1}'/></testcase>\n" +
		"</testsuite>\n"
	const changed = `{"suites":[{"cases":[{"reason":"assertion","problem":{"message":"expected {\"` + key + `\":1}"}}]}]}`

	for _, scenario := range []struct {
		name, resultsPath, summaryPath, results string
	}{
		{"missing results", "results.json", "summary.md", ""},
		{"unchanged results", "results.json", "summary.md", `{"suites":[]}`},
		{"changed results", "results.json", "summary.md", changed},
		{"recorded paths", "reports/outcome.json", "reports/overview.txt", changed},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			files := map[string]string{scenario.summaryPath: summary, "junit.xml": junit}
			if scenario.results != "" {
				files[scenario.resultsPath] = scenario.results
			}
			if scenario.resultsPath != "results.json" {
				files["results.json"] = "independent artifact\n"
			}
			archive := exportHistoricalZIPAt(t, files, scenario.resultsPath, scenario.summaryPath, io.Discard)
			for name, original := range files {
				got := archive[name]
				if name == "junit.xml" {
					if !strings.Contains(got, "[REDACTED]") ||
						strings.Contains(got, key) ||
						!strings.Contains(got, "<properties><property name='fixture' value='saved'/>") {
						t.Errorf("%s lost properties or retained an assertion key", name)
					}
				} else {
					want := strings.ReplaceAll(original, key, "[REDACTED]")
					if name == scenario.summaryPath {
						want = wantSummary
					}
					if got != want {
						t.Errorf("%s differs outside the assertion key or retained the key", name)
					}
				}
			}
		})
	}
	t.Run("stale recorded members", func(t *testing.T) {
		for _, stale := range []string{"missing", "occupied", "unrelated JSON", "malformed JSON"} {
			files := map[string]string{"results.json": changed, "summary.md": summary}
			if stale != "missing" {
				files["reports/old.json"] = "an independent attachment"
				files["reports/old.md"] = "a different independent attachment"
				if stale == "unrelated JSON" {
					files["reports/old.json"] = `{"attachment":true}`
				}
				if stale == "malformed JSON" {
					files["reports/old.json"] = "{"
				}
			}
			got := exportHistoricalZIPAt(t, files, "reports/old.json", "reports/old.md", io.Discard)
			if got["results.json"] != strings.ReplaceAll(changed, key, "[REDACTED]") || got["summary.md"] != wantSummary {
				t.Fatal("stale report paths left the default reports unmasked")
			}
			for _, path := range []string{"reports/old.json", "reports/old.md"} {
				if got[path] != files[path] {
					t.Fatal("a reused path sent a sibling to a report decoder")
				}
			}
		}
	})
	t.Run("artifact footer", func(t *testing.T) {
		const path = `reports/{"` + key + `":2}/summary.md`
		root, run := newHistoricalRun(t, "results.json", "summary.md")
		writeTestFile(t, run.Path("results.json"), "{")
		for _, recorded := range []string{path, "", "relocated/summary.md"} {
			if err := run.WriteLatest(root, runartifact.Latest{SummaryPath: recorded}); err != nil {
				t.Fatal(err)
			}
			for _, lookalike := range []string{"", "\n\nArtifacts:\n  Report  example\n", "\n\n  Class.Probe.test: line 1, column 1\n"} {
				problem := testreport.Problem{Type: "System.AssertException", Message: lookalike + `{"` + key + `":1}`}
				result := testreport.Run{Suites: []testreport.Suite{{Cases: []testreport.Case{{Name: "Probe.test", Status: testreport.StatusFail, Problem: &problem}}}}}
				var summary bytes.Buffer
				t.Setenv("SF_SESSION_ID", "")
				if err := testreport.WriteConsoleWithOptions(&summary, result, testreport.ConsoleOptions{ReportPath: path}); err != nil {
					t.Fatal(err)
				}
				t.Setenv("SF_SESSION_ID", key)
				writeTestFile(t, run.Path("summary.md"), summary.String())
				if exportRunFiles(t, root, io.Discard)["summary.md"] != strings.Replace(summary.String(), key, "[REDACTED]", 1) {
					t.Error("ZIP changed an artifact path or retained an assertion key")
				}
			}
		}
	})
	t.Run("complete footer inside stackless assertion", func(t *testing.T) {
		const path = `reports/{"` + key + `":1}.md`
		const labels = "Artifacts:\n  Report  " + path + "\nReport: " + path + "\n\nNext:\n"
		const problem = "\n  Probe.test\n  System.AssertException: expected"
		root, run := newHistoricalRun(t, "results.json", "summary.md")
		if err := run.WriteLatest(root, runartifact.Latest{SummaryPath: path}); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, run.Path("results.json"), "{")
		for _, summary := range []string{problem + "\n\n" + labels + "  glade test failed\n",
			"Glade test\n\n1 selected, 0 passed, 1 failed\n" + problem + "\n\n\n" + labels + "  glade test --watch\n  glade test failed\n",
			"Glade test\n\n1 selected, 0 passed, 1 failed\n" + problem + "\n\n\n" + labels + "  glade dev watch\n  glade test failed\n"} {
			writeTestFile(t, run.Path("summary.md"), summary)
			if exportRunFiles(t, root, io.Discard)["summary.md"] != strings.ReplaceAll(summary, key, "[REDACTED]") {
				t.Error("ZIP retained an assertion key in a complete artifact footer lookalike")
			}
		}
	})
	t.Run("runtime continuation resembles assertion", func(t *testing.T) {
		const runtimeReport = "# Saved summary\n\n  Probe.test\n  System.TypeException: runtime diagnostic\n\n" +
			"  Nested.fragment\n" + `  System.AssertException: example {"` + key + `":1}`
		archive := exportHistoricalZIP(t, map[string]string{"summary.md": runtimeReport})
		if archive["summary.md"] != runtimeReport {
			t.Fatal("ZIP rewrote a runtime diagnostic that included apparent assertion text")
		}
	})
}

func TestHistoricalZIPPreservesDuplicateJSONMembers(t *testing.T) {
	const key = "archive-duplicate-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const message = `"message":"expected {\"` + key + `\":1}"`
	const problem = `"problem":{` + message + `, "message":"harmless"}`
	const additionalProblem = `, "problem":{` + message + `}`
	for _, extra := range []string{"", additionalProblem} {
		result := `{"future":1, "future":2, "suites":[{"cases":[{"reason":"assertion", ` + problem + extra + `}]}]}`
		archive := exportHistoricalZIP(t, map[string]string{"results.json": result})
		got := archive["results.json"]
		if want := strings.ReplaceAll(result, key, "[REDACTED]"); got != want {
			t.Error("ZIP dropped a duplicate member, left an assertion key, or altered unrelated JSON")
		}
	}
}

func TestHistoricalZIPRedactsSplitJUnitAssertionOnly(t *testing.T) {
	const key = "archive-junit-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const runtimeError = `<error type='System.TypeException' message='failed {&quot;` + key + `&quot;:1}'><![CDATA[failed {"` + key + `":2}]]></error>`
	const runtimeFailure = `<failure type='System.TypeException'><![CDATA[failed {"` + key + `":3}]]></failure>`
	const assertion = `<failure type='System.AssertException' message='expected {&quot;` + key + `&quot;:4}'>actual <b>map</b> {&quot;archive-<![CDATA[junit-fixture":5}]]></failure>`
	const junit = "<testsuite><testcase>" + runtimeError + "</testcase><testcase>" + runtimeFailure + "</testcase><testcase>" + assertion + "</testcase></testsuite>"
	archive := exportHistoricalZIP(t, map[string]string{"results.json": "{", "junit.xml": junit})
	got := archive["junit.xml"]
	if !strings.Contains(got, runtimeError) || !strings.Contains(got, runtimeFailure) {
		t.Error("ZIP altered a runtime diagnostic")
	}
	failure := readHistoricalJUnit(t, got, 3)[2].Failure
	if failure.Message != `expected {"[REDACTED]":4}` || failure.Text != `actual  {"[REDACTED]":5}` {
		t.Error("ZIP did not recover the complete assertion diagnostic")
	}
	if before, after, ok := strings.Cut(failure.Inner, "<b>map</b>"); !ok ||
		before != "actual " || !strings.Contains(after, ":5}") {
		t.Error("ZIP changed the order of the inline element and surrounding assertion text")
	}
}

func TestHistoricalZIPMasksAssertionsAroundJUnitEntity(t *testing.T) {
	const key = "archive-dtd-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const unrelated = `<system-out>&label;</system-out>`
	const assertion = `<testcase><failure message='&label; expected {&#34;` + key + `&#34;:1}'>actual {&#34;` + key +
		`&#34;:2} &amp;label; &label;</failure></testcase>`
	for _, doctype := range []string{`<!DOCTYPE testsuite [<!ENTITY label "saved">]>`, `<!DOCTYPE testsuite SYSTEM "saved.dtd">`} {
		junit := doctype + "<testsuite>" + assertion + unrelated + assertion + "</testsuite>"
		archive := exportHistoricalZIP(t, map[string]string{"results.json": "{", "junit.xml": junit})
		if archive["junit.xml"] != strings.ReplaceAll(junit, key, "[REDACTED]") {
			t.Error("ZIP lost an independent assertion edit or changed an opaque entity reference")
		}
	}
}

func TestHistoricalZIPMasksASCIIJUnit(t *testing.T) {
	const key = "archive-ascii-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const prefix = `<?xml version="1.0" encoding="US-ASCII"?><testsuite><testcase><failure>`
	const sibling = `</failure></testcase><system-out>{"` + key + `":2}</system-out></testsuite>`
	const text = `&#937; expected {&#34;` + key + `&#34;:1}`
	archive := exportHistoricalZIP(t, map[string]string{"junit.xml": prefix + text + sibling})
	if archive["junit.xml"] != prefix+strings.Replace(text, key, "[REDACTED]", 1)+sibling {
		t.Fatal("ZIP retained the assertion key or changed the ASCII encoding or sibling")
	}
}

func TestHistoricalZIPMasksUTF16JUnit(t *testing.T) {
	const key = "archive-wide-fixture"
	t.Setenv("SF_SESSION_ID", key)
	const failure = `<testcase><failure>expected {&#34;` + key + `&#34;:1}</failure></testcase>`
	const sibling = `<testcase name="🪴"/><system-out>{"` + key + `":2}</system-out></testsuite>`
	for _, order := range []binary.AppendByteOrder{binary.BigEndian, binary.LittleEndian} {
		encode := func(s string) string {
			var data []byte
			for _, unit := range utf16.Encode([]rune(s)) {
				data = order.AppendUint16(data, unit)
			}
			return string(data)
		}
		for _, bom := range []string{"", "\ufeff"} {
			prefix := bom + `<?xml version="1.0" encoding="UTF-16"?><testsuite>`
			archive := exportHistoricalZIP(t, map[string]string{"junit.xml": encode(prefix + failure + sibling)})
			if archive["junit.xml"] != encode(prefix+strings.Replace(failure, key, "[REDACTED]", 1)+sibling) {
				t.Error("ZIP retained the UTF-16 assertion key or changed the sibling or encoding")
			}
		}
	}
}

func TestHistoricalZIPPreservesJUnitWithUnsupportedEncoding(t *testing.T) {
	check := func(encoding, junit string) {
		t.Helper()
		archive := exportHistoricalZIP(t, map[string]string{"results.json": "{", "junit.xml": junit})
		if archive["junit.xml"] != junit {
			t.Errorf("ZIP lost the intact %s JUnit report", encoding)
		}
	}
	check("XML 1.1", `<?xml version="1.1"?><testsuite/>`)
	check("internal DTD entity", `<!DOCTYPE testsuite [<!ENTITY label "saved">]><testsuite name="&label;"/>`)
	check("US-ASCII", `<?xml version="1.0" encoding="US-ASCII"?><testsuite tests="0"/>`)
	check("misdeclared ASCII", "<?xml version=\"1.0\" encoding=\"US-ASCII\"?><testsuite name=\"\xff\"/>")
	for _, order := range []binary.AppendByteOrder{binary.LittleEndian, binary.BigEndian} {
		var utf16, utf32 []byte
		for _, r := range "\ufeff<testsuite/>" {
			utf16 = order.AppendUint16(utf16, uint16(r))
			utf32 = order.AppendUint32(utf32, uint32(r))
		}
		check("UTF-16 "+order.String(), string(utf16))
		check("UTF-16 prefix only", string(utf16[:2]))
		check("UTF-16 "+order.String()+" without BOM", string(utf16[2:]))
		check("UTF-32 "+order.String(), string(utf32))
	}
}

func TestHistoricalZIPReportsOmittedMembers(t *testing.T) {
	var output bytes.Buffer
	archive := exportHistoricalZIPAt(t, map[string]string{
		"reports/results.json": "{",
		"junit.xml":            "<testsuite><testcase",
		"summary.md":           "# Intact heading\n",
	}, "reports/results.json", "summary.md", &output)
	for _, name := range []string{"reports/results.json", "junit.xml"} {
		if _, present := archive[name]; present {
			t.Errorf("malformed %s was retained", name)
		}
		if !strings.Contains(output.String(), "Omitted "+strconv.Quote(name)) {
			t.Errorf("omission of %s was missing from output", name)
		}
	}
	if archive["summary.md"] != "# Intact heading\n" {
		t.Fatal("ZIP did not recover the intact summary")
	}
}

type historicalJUnitCase struct {
	Name    string `xml:"name,attr"`
	Failure struct {
		Message string `xml:"message,attr"`
		Text    string `xml:",chardata"`
		Inner   string `xml:",innerxml"`
	} `xml:"failure"`
}

func readHistoricalJUnit(t *testing.T, data string, wantCases int) []historicalJUnitCase {
	t.Helper()
	var suite struct {
		Cases []historicalJUnitCase `xml:"testcase"`
	}
	if err := xml.Unmarshal([]byte(data), &suite); err != nil {
		t.Fatal(err)
	}
	if len(suite.Cases) != wantCases {
		t.Fatalf("got %d JUnit cases, want %d", len(suite.Cases), wantCases)
	}
	return suite.Cases
}

func exportHistoricalZIP(t *testing.T, files map[string]string) map[string]string {
	t.Helper()
	return exportHistoricalZIPAt(t, files, "results.json", "summary.md", io.Discard)
}

func exportHistoricalZIPAt(t *testing.T, files map[string]string, resultsPath, summaryPath string, output io.Writer) map[string]string {
	t.Helper()
	root, run := newHistoricalRun(t, resultsPath, summaryPath)
	for name, body := range files {
		writeTestFile(t, run.Path(name), body)
	}
	return exportRunFiles(t, root, output)
}

func newHistoricalRun(t *testing.T, resultsPath, summaryPath string) (string, runartifact.Run) {
	t.Helper()
	root := t.TempDir()
	run, err := runartifact.Open(root, "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := run.WriteLatest(root, runartifact.Latest{ResultsPath: run.Path(resultsPath), SummaryPath: run.Path(summaryPath)}); err != nil {
		t.Fatal(err)
	}
	return root, run
}

func exportRunFiles(t *testing.T, root string, output io.Writer) map[string]string {
	t.Helper()
	dest := filepath.Join(t.TempDir(), "report.zip")
	if err := runReportExportLatest(root, dest, "zip", output); err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	members := make(map[string]string, len(archive.File))
	for _, file := range archive.File {
		if _, duplicate := members[file.Name]; duplicate {
			t.Fatalf("duplicate historical ZIP member %q", file.Name)
		}
		data, err := fs.ReadFile(archive, file.Name)
		if err != nil {
			t.Fatal(err)
		}
		members[file.Name] = string(data)
	}
	return members
}
