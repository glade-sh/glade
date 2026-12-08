package gladecli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil/testshard"
	"github.com/glade-sh/glade/internal/vm"
)

type int6ProbeRow struct {
	Section, ID, APIVersion, Mode, Body, Method string
	Edition                                     string
	NativeLine, NativeColumn                    int
	Files                                       map[string]string
	Native                                      map[string]string
}

type int6ProbeFixture struct {
	APIs                      []string
	Mode, Edition, APIVersion string
	Source, Method            string
	Files                     map[string]string
	NativeLine, NativeColumn  int
}

type int6ProbeOutcome struct {
	Kind, Text string
}

const int6ConformanceShardCount = 4

func TestInt6ProbeShardDiscovery(t *testing.T) {
	names, err := testshard.DiscoverTestNames(shardSelectorEnv)
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "TestInt6ProbeNativeConformance"
	for n := range int6ConformanceShardCount {
		name := fmt.Sprintf("%sShard%d", prefix, n)
		if !slices.Contains(names, name) {
			t.Errorf("scheduler did not discover %s", name)
		}
	}
	if slices.Contains(names, prefix) {
		t.Errorf("scheduler also discovered the unsharded %s", prefix)
	}
}

func TestInt6ProbeNativeConformanceShard0(t *testing.T) {
	runInt6ProbeNativeConformance(t, 0)
}

func TestInt6ProbeNativeConformanceShard1(t *testing.T) {
	runInt6ProbeNativeConformance(t, 1)
}

func TestInt6ProbeNativeConformanceShard2(t *testing.T) {
	runInt6ProbeNativeConformance(t, 2)
}

func TestInt6ProbeNativeConformanceShard3(t *testing.T) {
	runInt6ProbeNativeConformance(t, 3)
}

func runInt6ProbeNativeConformance(t *testing.T, shard uint32) {
	t.Helper()
	rows := loadInt6ProbeRows(t, "testdata/conformance/int6-probes")
	// The effective API version is part of the named-test project key. Keeping
	// each version together preserves the shared replay of its named methods.
	rows = slices.DeleteFunc(rows, func(row int6ProbeRow) bool {
		return crc32.ChecksumIEEE([]byte(row.APIVersion))%int6ConformanceShardCount != shard
	})
	if len(rows) == 0 {
		t.Fatalf("no native observations in shard %d", shard)
	}
	namedGroups := groupInt6NamedTests(t, rows)
	// Each replay owns a project directory and runner. Bound simultaneous
	// orgs on hosts where the default test parallelism is much higher.
	replays := make(chan struct{}, 4)
	for i, row := range rows {
		t.Run(row.Section+"/"+row.ID+"/"+row.Native["api"], func(t *testing.T) {
			t.Parallel()
			replays <- struct{}{}
			defer func() { <-replays }()

			var got int6ProbeOutcome
			if group := namedGroups[i]; group != nil {
				got = group.replay(t, row)
			} else {
				got = replayInt6Probe(t, writeInt6ProbeProject(t, row), row)
			}

			want := expectedInt6Probe(row)
			if !matchInt6Probe(row, got, want) {
				t.Errorf("Glade %s %q, Salesforce %s %q", got.Kind, got.Text, want.Kind, want.Text)
			}
		})
	}
}

func writeInt6ProbeProject(t *testing.T, row int6ProbeRow) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.APIVersion))
	if row.Edition != "" {
		writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), fmt.Sprintf(`{"edition":%q}`, row.Edition))
	}
	for path, source := range row.Files {
		writeTestFile(t, filepath.Join(root, "force-app/main/default", path), source)
	}
	return root
}

type int6NamedTestGroup struct {
	mu       sync.Mutex
	methods  map[string]bool
	outcomes map[string]int6ProbeOutcome
}

func (g *int6NamedTestGroup) replay(t *testing.T, row int6ProbeRow) int6ProbeOutcome {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	// A failed setup aborts this row. The next row must attempt setup again.
	if g.outcomes == nil {
		g.outcomes = replayInt6NamedTests(t, writeInt6ProbeProject(t, row), row.Method, g.methods)
	}
	return g.outcomes[row.Method]
}

// Rows for the same named class and project can use one runner setup. The
// runner still invokes each selected method in its own test transaction.
func groupInt6NamedTests(t *testing.T, rows []int6ProbeRow) map[int]*int6NamedTestGroup {
	t.Helper()
	byProject := make(map[string]*int6NamedTestGroup)
	groups := make(map[int]*int6NamedTestGroup)
	for i, row := range rows {
		if row.Mode != "test" {
			continue
		}
		class, _, _ := strings.Cut(row.Method, ".")
		data, err := json.Marshal(row.Files)
		if err != nil {
			t.Fatal(err)
		}
		key := row.APIVersion + "\x00" + row.Edition + "\x00" + class + "\x00" + string(data)
		if byProject[key] == nil {
			byProject[key] = &int6NamedTestGroup{methods: make(map[string]bool)}
		}
		group := byProject[key]
		group.methods[row.Method] = true
		groups[i] = group
	}
	return groups
}

func replayInt6NamedTests(t *testing.T, root, qualified string, methods map[string]bool) map[string]int6ProbeOutcome {
	t.Helper()
	loaded := loadExecProject(root, false)
	if loaded.err != nil {
		t.Fatal(loaded.err)
	}
	class, _, _ := strings.Cut(qualified, ".")
	options := apextest.Options{
		SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1,
		BuildArtifacts: loaded.artifacts, ProjectSnapshot: &loaded.project,
	}
	var selected []apextest.TestCase
	outcomes := make(map[string]int6ProbeOutcome, len(methods))
	for name := range methods {
		outcomes[name] = int6ProbeOutcome{"error", "named test method was not discovered"}
	}
	for _, test := range apextest.Discover(loaded.index, options) {
		if methods[test.ClassName+"."+test.MethodName] {
			selected = append(selected, test)
		}
	}
	if len(selected) == 0 {
		return outcomes
	}
	run := apextest.RunCasesContext(context.Background(), loaded.index, options, selected)
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			outcomes[result.ClassName+"."+result.MethodName] = interpretInt6NamedTest(result)
		}
	}
	return outcomes
}

func interpretInt6NamedTest(c testreport.Case) int6ProbeOutcome {
	method := c.MethodName
	switch c.Status {
	case testreport.StatusPass:
		return int6ProbeOutcome{"test", method + "=Pass"}
	case testreport.StatusCompileError:
		if c.Problem != nil {
			return int6ProbeOutcome{"compile", c.ClassName + ": " + c.Problem.Message}
		}
	case testreport.StatusFail, testreport.StatusRuntimeError:
		if c.Problem != nil {
			text := c.Problem.ResultMessage()
			if c.Problem.Type != "" && !strings.HasPrefix(text, c.Problem.Type+": ") {
				text = c.Problem.Type + ": " + text
			}
			return int6ProbeOutcome{"test", method + "=Fail " + text}
		}
	}
	return int6ProbeOutcome{"error", string(c.Status)}
}

func TestInt6ProbeRowsDuringMetadataPublication(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "cases.json"), `{"s/c":[{"APIs":["50.0","68.0"],
		"Files":{"changed":"changed.xml","import":"import.xml","fixed":"fixed.xml"}}]}`)
	writeTestFile(t, filepath.Join(root, "s/org.tsv"),
		"id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue\n"+
			"c\t50.0\tanonymous\tTrue\tTrue\tok\tn/a\tn/a\tn/a\n"+
			"c\t68.0\tanonymous\tTrue\tTrue\tok\tn/a\tn/a\tn/a\n")
	writeTestFile(t, filepath.Join(root, "row-api-metadata.json"), `{"changed.xml":"50.0","import.xml":"60.0"}`)
	writeTestFile(t, filepath.Join(root, "changed.xml"), "<apiVersion>60.0</apiVersion>")
	writeTestFile(t, filepath.Join(root, "import.xml"), "<apiVersion>{apiVersion}</apiVersion>")
	const fixed = "<apiVersion>50.0</apiVersion>"
	writeTestFile(t, filepath.Join(root, "fixed.xml"), fixed)

	for _, row := range loadInt6ProbeRows(t, root) {
		want := "<apiVersion>" + row.APIVersion + "</apiVersion>"
		for _, file := range []string{"changed", "import"} {
			if got := row.Files[file]; got != want {
				t.Errorf("%s at API %s = %q, want %q", file, row.APIVersion, got, want)
			}
		}
		if got := row.Files["fixed"]; got != fixed {
			t.Errorf("fixed at API %s = %q, want %q", row.APIVersion, got, fixed)
		}
	}
}

// The publisher can publish both files while a reader still holds the old index.
func TestInt6ProbeRowsConcurrentMetadataImport(t *testing.T) {
	mkfifo, err := exec.LookPath("mkfifo")
	if err != nil {
		t.Skip("metadata publication synchronization requires mkfifo")
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "cases.json"), `{"s/c":[{"APIs":["50.0","68.0"],"Files":{"meta":"meta.xml"}}]}`)
	writeTestFile(t, filepath.Join(root, "s/org.tsv"),
		"id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue\n"+
			"c\t50.0\tanonymous\tTrue\tTrue\tok\tn/a\tn/a\tn/a\n"+
			"c\t68.0\tanonymous\tTrue\tTrue\tok\tn/a\tn/a\tn/a\n")
	xml := filepath.Join(root, "meta.xml")
	writeTestFile(t, xml, "<apiVersion>{apiVersion}</apiVersion>")
	index := filepath.Join(root, "row-api-metadata.json")
	if out, err := exec.Command(mkfifo, index).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v: %s", err, out)
	}
	pending := filepath.Join(root, "new-index.json")
	writeTestFile(t, pending, `{"meta.xml":"50.0"}`)
	concrete := filepath.Join(root, "concrete.xml")
	writeTestFile(t, concrete, "<apiVersion>50.0</apiVersion>")

	go func() {
		old, err := os.OpenFile(index, os.O_WRONLY, 0)
		if err != nil {
			t.Error(err)
			return
		}
		defer old.Close()
		// Opening the FIFO pairs us with the reader of the old index.
		if err := os.Rename(pending, index); err != nil {
			t.Error(err)
			return
		}
		if err := os.Rename(concrete, xml); err != nil {
			t.Error(err)
			return
		}
		if _, err := old.WriteString("{}"); err != nil {
			t.Error(err)
		}
	}()

	for _, row := range loadInt6ProbeRows(t, root) {
		if got, want := row.Files["meta"], "<apiVersion>"+row.APIVersion+"</apiVersion>"; got != want {
			t.Errorf("metadata at API %s = %q, want %q", row.APIVersion, got, want)
		}
	}
}

//go:generate python3 ../../scripts/materialize-int6-probe-metadata.py

var int6MetadataAPI = regexp.MustCompile(`<apiVersion>([0-9]+\.[0-9]+|\{apiVersion\})</apiVersion>`)

func loadInt6ProbeRows(t *testing.T, root string) []int6ProbeRow {
	t.Helper()
	const header = "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue"
	columns := strings.Split(header, "\t")
	var manifest map[string][]int6ProbeFixture
	if err := json.Unmarshal(readInt6ProbeFile(t, filepath.Join(root, "cases.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	// Read the artifact bytes before the index. A newly imported XML is either
	// still a template here or its entry has already been published.
	sources := make(map[string]string)
	fixtures := make(map[string]int6ProbeFixture)
	for probe, entries := range manifest {
		for _, fixture := range entries {
			for _, artifact := range fixture.Files {
				if _, ok := sources[artifact]; !ok {
					sources[artifact] = string(readInt6ProbeFile(t, filepath.Join(root, artifact)))
				}
			}
			for _, api := range fixture.APIs {
				key := probe + "/" + api
				if _, exists := fixtures[key]; exists {
					t.Fatalf("duplicate fixture %s", key)
				}
				fixtures[key] = fixture
			}
		}
	}
	var rowAPIMetadata map[string]string
	if err := json.Unmarshal(readInt6ProbeFile(t, filepath.Join(root, "row-api-metadata.json")), &rowAPIMetadata); err != nil {
		t.Fatal(err)
	}
	var rows []int6ProbeRow
	tables, err := filepath.Glob(filepath.Join(root, "*", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range tables {
		batch := filepath.Base(filepath.Dir(path))
		table := string(readInt6ProbeFile(t, path))
		head, data, _ := strings.Cut(table, "\n")
		if head != header {
			t.Fatalf("%s: unexpected capture header %q", batch, head)
		}
		if data == "" {
			continue
		}
		for line := range strings.SplitSeq(strings.TrimSuffix(data, "\n"), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) != len(columns) {
				t.Fatalf("%s: invalid capture row %q", batch, line)
			}
			id, api := fields[0], fields[1]
			key := batch + "/" + id + "/" + api
			fixture, ok := fixtures[key]
			if !ok {
				t.Fatalf("%s: missing fixture or duplicate row", key)
			}
			delete(fixtures, key)
			major, _, _ := strings.Cut(api, ".")
			render := strings.NewReplacer("{apiVersion}", api, "{apiMajor}", major, "{residue}", fields[8])
			row := int6ProbeRow{
				Section: batch, ID: id, APIVersion: api, Mode: fixture.Mode, Edition: fixture.Edition,
				Method: render.Replace(fixture.Method), NativeLine: fixture.NativeLine, NativeColumn: fixture.NativeColumn,
				Files: make(map[string]string, len(fixture.Files)), Native: make(map[string]string, len(columns)),
			}
			if fixture.APIVersion != "" {
				row.APIVersion = fixture.APIVersion
			}
			for i, name := range columns {
				row.Native[name] = fields[i]
			}
			for file, artifact := range fixture.Files {
				path := render.Replace(file)
				if !filepath.IsLocal(path) {
					t.Fatalf("%s: invalid source path %q", key, path)
				}
				source := sources[artifact]
				if _, ok := rowAPIMetadata[artifact]; ok {
					// The concrete floor can change before the publisher updates the
					// index. Replay the API element in the XML we actually read.
					tag := int6MetadataAPI.FindStringIndex(source)
					if tag == nil || strings.Count(source, "<apiVersion>") != 1 {
						t.Fatalf("%s: expected one API version in %s", key, artifact)
					}
					source = source[:tag[0]] + "<apiVersion>" + api + "</apiVersion>" + source[tag[1]:]
				}
				row.Files[path] = render.Replace(source)
			}
			if fixture.Source != "" {
				row.Body = render.Replace(string(readInt6ProbeFile(t, filepath.Join(root, fixture.Source))))
			}
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 || len(fixtures) != 0 {
		t.Fatalf("loaded %d native observations with %d unused fixtures", len(rows), len(fixtures))
	}
	return rows
}

func readInt6ProbeFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func replayInt6Probe(t *testing.T, root string, row int6ProbeRow) int6ProbeOutcome {
	t.Helper()
	ctx := context.Background()
	switch row.Mode {
	case "deploy":
		result, err := runCheck(ctx, []string{"--project", root, "--json", "--no-progress"}, io.Discard, io.Discard)
		var problems []string
		for _, d := range checkDiagnostics(result.Diagnostics) {
			if d.Severity == diagnostic.Error {
				file := filepath.Base(d.File)
				component, _, _ := strings.Cut(file, ".")
				problems = append(problems, component+": "+d.Message)
			}
		}
		if len(problems) != 0 {
			return int6ProbeOutcome{"compile", strings.Join(problems, ";")}
		}
		if err != nil {
			return int6ProbeOutcome{"error", err.Error()}
		}
		return int6ProbeOutcome{"success", ""}
	case "exec":
		var debug []string
		err := runExecWithProjectLoader(ctx, []string{"--project", root, "--json", row.Body}, io.Discard, io.Discard, loadExecProject,
			func(event vm.DebugEvent) { debug = append(debug, event.Message) })
		if err == nil {
			return int6ProbeOutcome{"success", strings.Join(debug, ";")}
		}
		var runtime *vm.RuntimeError
		if errors.As(err, &runtime) {
			return int6ProbeOutcome{"runtime", runtime.Type + ": " + runtime.ExceptionMessage()}
		}
		msg := err.Error()
		if strings.HasPrefix(msg, "GLADESEMA") {
			_, msg, _ = strings.Cut(msg, ": ")
		}
		return int6ProbeOutcome{"compile", msg}

	}
	return int6ProbeOutcome{"error", "unresolved replay route"}
}

func expectedInt6Probe(row int6ProbeRow) int6ProbeOutcome {
	text := html.UnescapeString(row.Native["outcome"])

	// The capture transport escapes newlines in TSV fields, then HTML-escapes
	// the marker separator. Marker payloads themselves may contain JSON escapes.
	if !strings.HasPrefix(text, "INT6|") {
		text = strings.ReplaceAll(text, `\n`, "\n")
	}
	switch {
	case strings.EqualFold(row.Native["compiled"], "false"):
		return int6ProbeOutcome{"compile", text}
	case row.Native["route"] == "istest":
		return int6ProbeOutcome{"test", text}
	case strings.EqualFold(row.Native["success"], "true"):
		return int6ProbeOutcome{"success", text}
	default:
		return int6ProbeOutcome{"runtime", text}
	}
}

var int6CLICoordinate = regexp.MustCompile(`^([0-9]+):([0-9]+)([ \n])`)

func matchInt6Probe(row int6ProbeRow, got, want int6ProbeOutcome) bool {
	if got.Kind != want.Kind {
		return false
	}

	if want.Kind == "compile" && row.Mode == "exec" && row.NativeLine > 0 {
		coord := int6CLICoordinate.FindStringSubmatch(got.Text)
		if coord == nil || coord[1] != fmt.Sprint(row.NativeLine) || coord[2] != fmt.Sprint(row.NativeColumn) {
			return false
		}
		got.Text = got.Text[len(coord[0]):]
		if coord[3] == "\n" {
			got.Text = "\n" + got.Text
		}
	}
	return got.Text == want.Text
}
