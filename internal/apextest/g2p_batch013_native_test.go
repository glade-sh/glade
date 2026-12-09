package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// g2pTopicRows reads a captured org.tsv with its quoted-field aware columns.
func g2pTopicRows(t *testing.T, topic string) []map[string]string {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata/conformance", topic, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		t.Fatalf("native rows %s: %v", topic, err)
	}
	var rows []map[string]string
	for _, rec := range records[1:] {
		row := map[string]string{}
		for i, name := range records[0] {
			if i < len(rec) {
				row[name] = rec[i]
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// g2pProject copies a capture request's sources into root with the API
// version the native run deployed them at.
func g2pProject(t *testing.T, topic, api string) string {
	t.Helper()
	return g2pFilteredProject(t, topic, api, nil)
}

// g2pFilteredProject copies only the classes (and their meta) accepted by keep.
func g2pFilteredProject(t *testing.T, topic, api string, keep func(class string) bool) string {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join("testdata/conformance", topic, "project")
	err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(rel, "force-app"+string(filepath.Separator)) {
			return nil
		}
		if keep != nil {
			class := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(rel), "-meta.xml"), ".cls")
			if !keep(class) {
				return nil
			}
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(body), "__API__", api))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	return root
}

// g2pIsTestObservation runs one saved test class' obs method and renders the
// outcome the way the capture harness recorded it.
func g2pIsTestObservation(t *testing.T, index typesys.Index, class string) string {
	t.Helper()
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "obs", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("want one observation for %s, got %+v", class, run.Summary())
	}
	got := run.Suites[0].Cases[0]
	if got.Problem == nil {
		return "obs=Pass"
	}
	return "obs=Fail " + got.Problem.Type + ": " + got.Problem.Message
}

// NATIVE missing-object query report testdata/conformance/g2p_report_lead/org.tsv:2 istest 50.0
// NATIVE unqueried-field read report testdata/conformance/g2p_report_lead/org.tsv:116 istest 50.0
// NATIVE Lead field in a predicate testdata/conformance/g2p_report_lead/org.tsv:285 istest 67.0
// NATIVE Lead field in a sort key testdata/conformance/g2p_report_lead/org.tsv:304 istest 67.0
// NATIVE Lead field in a relationship projection testdata/conformance/g2p_report_lead/org.tsv:323 istest 67.0
func TestG2PReportLeadNativeConformance(t *testing.T) {
	const topic = "g2p_report_lead"
	dir := filepath.Join("testdata/conformance", topic)
	rows := g2pTopicRows(t, topic)
	if len(rows) != 380 {
		t.Fatalf("want 380 native rows, got %d", len(rows))
	}
	requested := make(map[string]bool)
	for _, probe := range readNativeTSV(t, filepath.Join(dir, "project", "cases.tsv")) {
		for _, api := range strings.Fields(probe["api"]) {
			requested[probe["id"]+"/"+api] = true
		}
	}
	indexes := map[string]typesys.Index{}
	for i, row := range rows {
		id, api := row["id"], row["api"]
		name := id + "/" + api
		citation := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", id, dir, i+2, row["route"], api)
		if !requested[name] {
			t.Fatalf("%s: duplicate or unrequested case", citation)
		}
		delete(requested, name)
		if row["route"] != "istest" || row["class_api"] != api || row["compiled"] != "true" {
			t.Fatalf("%s: wrong route, compiled status, or deployed class version", citation)
		}
		index, ok := indexes[api]
		if !ok {
			index = loadTestIndex(t, g2pProject(t, topic, api))
			indexes[api] = index
		}
		t.Run(name, func(t *testing.T) {
			t.Log(citation)
			if got := g2pIsTestObservation(t, index, id); got != row["outcome"] {
				t.Errorf("%s\nGlade %q\nnative %q", citation, got, row["outcome"])
			}
		})
	}
	for name := range requested {
		t.Errorf("missing native observation for %s", name)
	}
}

// g2pAnonObservation runs one captured anonymous script and returns its OBS
// debug line, or the compile error text.
func g2pAnonObservation(t *testing.T, index typesys.Index, topic, file, api string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata/conformance", topic, "project", file))
	if err != nil {
		t.Fatal(err)
	}
	return g2pAnonSourceObservation(t, index, string(body), api)
}

func g2pAnonSourceObservation(t *testing.T, index typesys.Index, source, api string) string {
	t.Helper()
	if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
		d := analysis.Diagnostics[0]
		if d.NativeMessage != "" {
			return d.NativeMessage
		}
		return d.Message
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return "COMPILE " + err.Error()
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, failures := compileProjectTriggers(index)
	if len(failures) != 0 {
		return fmt.Sprintf("TRIGGER COMPILE %v", failures)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	result, err := runner.execute(program)
	if err != nil {
		return "EXECUTE " + err.Error()
	}
	for _, line := range result.Debug {
		if strings.HasPrefix(line, "OBS|") {
			return line
		}
	}
	return ""
}

// g2pIndexDiagnostics lists the project compile diagnostics Glade reports.
func g2pIndexDiagnostics(index typesys.Index) []string {
	var out []string
	add := func(d diagnostic.Diagnostic) {
		msg := d.Message
		if d.NativeMessage != "" {
			msg = d.NativeMessage
		}
		out = append(out, strings.TrimSuffix(filepath.Base(d.File), ".cls")+": "+msg)
	}
	for _, d := range index.Diagnostics {
		add(d)
	}
	for _, d := range sema.Analyze(index).Diagnostics {
		add(d)
	}
	return out
}

// TestG2PVMCoreNativeConformance replays every capture, including the named
// test method and the first reported compile diagnostic for a rejected class.
func TestG2PVMCoreNativeConformance(t *testing.T) {
	const topic = "g2p_vmcore"
	rows := g2pTopicRows(t, topic)
	if len(rows) != 22*19 {
		t.Fatalf("VM core captured %d rows, expected 22 probes at 19 APIs", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		index := loadTestIndex(t, g2pProject(t, topic, api))
		savedDiagnostics := map[string]string{}
		for _, d := range g2pIndexDiagnostics(index) {
			class, _, ok := strings.Cut(d, ": ")
			if ok && savedDiagnostics[class] == "" {
				savedDiagnostics[class] = d
			}
		}
		org := orgFromIndex(index)
		org.APIVersion = api
		// The native query returned two users whose IDs sorted before the
		// executing user. Supply the same relationship using synthetic IDs.
		users := org.Objects["User"]
		for _, short := range []string{"005000000000011", "005000000000012"} {
			record := users.Records[storage.DefaultUserID].Clone()
			record.ID = storage.ID(storage.ID18(short))
			record.Fields["Id"] = storage.IDValue(record.ID)
			record.System.CreatedDate = "1980-01-01T00:00:00Z"
			record.Fields["CreatedDate"] = storage.DateTimeValue(record.System.CreatedDate)
			users.Records[record.ID] = record
		}
		org.Objects["User"] = users
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		triggers, failures := compileProjectTriggers(index)
		if len(failures) != 0 {
			t.Fatal(failures)
		}
		for _, trigger := range triggers {
			if err := runner.base.RegisterTrigger(trigger); err != nil {
				t.Fatal(err)
			}
		}
		for line, row := range rows {
			if row["api"] != api {
				continue
			}
			id := row["id"]
			t.Run(id+"@"+api, func(t *testing.T) {
				base, _, _ := strings.Cut(id, "_")
				class := "Pb_" + base
				native := strings.ReplaceAll(row["outcome"], "&#124;", "|")
				var got string
				switch {
				case (strings.HasSuffix(id, "_saved") || row["route"] == "istest") && savedDiagnostics[class] != "":
					got = savedDiagnostics[class]
				case row["route"] == "istest":
					cases := Discover(index, Options{SelectedClasses: []string{class + "_T"}, SelectedMethod: "obs"})
					if len(cases) != 1 {
						t.Fatalf("expected one observation for %s", class)
					}
					methods, methodErrors := compileTestMethodsForIndex(&index, cases)
					programs, programErrors := compileTestInvokePrograms(cases)
					key := testCaseKey(cases[0])
					if methodErrors[key] != nil || programErrors[key] != nil {
						t.Fatalf("test compile failed: %v %v", methodErrors[key], programErrors[key])
					}
					machine := runner.newMachine()
					if err := machine.RegisterMethod(methods[key]); err != nil {
						t.Fatal(err)
					}
					machine.EnableTestContext()
					_, err := machine.ExecuteInClass(programs[key], cases[0].ClassName)
					got = "obs=Pass"
					if err != nil {
						problem := problemFromError(err, cases[0])
						got = "obs=Fail " + problem.Type + ": " + problem.Message
					}
				case row["route"] == "anonymous":
					source, err := os.ReadFile(filepath.Join("testdata/conformance", topic, "project", id+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					if result := sema.AnalyzeAnonymous(index, string(source), api); result.HasErrors() {
						d := result.Diagnostics[0]
						got = d.NativeMessage
						if got == "" {
							got = d.Message
						}
						break
					}
					program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := runner.execute(program)
					if err != nil {
						t.Fatal(err)
					}
					for _, message := range result.Debug {
						if strings.HasPrefix(message, "OBS|") {
							got = message
						}
					}
				default:
					t.Fatal("unexpected route", row["route"])
				}
				if got != native {
					t.Errorf("NATIVE %s testdata/conformance/%s/org.tsv:%d %s %s\nglade  %s\nnative %s", id, topic, line+2, row["route"], api, got, native)
				}
			})
		}
	}
}

// TestG2PEventsNativeConformance replays source API phases in capture order.
// Cleanup tracked Probe__c. Accounts with duplicate stage names survived and
// remained visible to the reader in later phases.
func TestG2PEventsNativeConformance(t *testing.T) {
	const topic = "g2p_events"
	const path = "testdata/conformance/" + topic + "/org.tsv"
	rows := readNativeTSV(t, filepath.FromSlash(path))
	if len(rows) != 13*19 {
		t.Fatalf("expected 247 native event rows; got %d", len(rows))
	}
	// The TSV groups rows by case. Keep their original line numbers for citations.
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		return strings.Compare(rows[i]["api"], rows[j]["api"])
	})
	var previous *storage.OrgState
	var live *vm.VM
	var index typesys.Index
	var phase string
	// The live reader does not wait for subscriber delivery. Keep published
	// work on its submitting VM across the four historical polling phases.
	type publication struct {
		machine *vm.VM
		result  vm.Result
	}
	var pending []publication
	var cleanupID string
	parent := t
	for _, i := range order {
		row := rows[i]
		id, api, route := row["id"], row["api"], row["route"]
		t.Run(id+"@"+api, func(t *testing.T) {
			if phase != api {
				if live != nil {
					previous = live.Org
					live = nil
				}
				index = loadTestIndex(parent, g2pWideEventProject(parent, api, ""))
				phase = api
			}
			native := strings.ReplaceAll(row["outcome"], "&#124;", "|")
			var got string
			switch route {
			case "istest":
				got = g2pIsTestObservation(t, index, id)
			case "anonymous":
				if live == nil {
					if id != "live_publish" {
						t.Fatalf("missing live publisher before %s", id)
					}
					liveIndex := index
					if api == "66.0" {
						root := g2pWideEventProject(parent, api, "")
						g2pWriteUpdateBarrier(parent, root, api)
						liveIndex = loadTestIndex(parent, root)
					}
					live = g2pLiveEventMachine(parent, liveIndex, api)
					if previous != nil && api >= "66.0" {
						live.SetOrg(previous)
						live.Org.APIVersion = api
					} else if previous != nil {
						accounts := previous.Objects["Account"]
						accounts.Definition = live.Org.Objects["Account"].Definition
						live.Org.Objects["Account"] = accounts
						storage.RebuildObjectIndexes(live.Org, "Account")
						live.Org.IDSequences["Account"] = previous.IDSequences["Account"]
						live.SetOrg(live.Org)
					}
				}
				source, err := os.ReadFile(filepath.Join("testdata/conformance", topic, "anon", id+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				run := func() vm.Result { return g2pRunEventScript(t, live, api, string(source)) }
				var result vm.Result
				if api == "66.0" && id == "live_read" {
					// Read after the old publisher's subscriber commits, before its
					// future writes. Then complete the new publisher with cleanup
					// committing during the future update (g2p_event_overlap).
					if len(pending) != 2 {
						t.Fatal("missing publisher across API phases")
					}
					first, second := pending[0], pending[1]
					first.machine.SetDebugHooks(vm.DebugHooks{
						Breakpoints: []vm.DebugBreakpoint{g2pFutureEntry(t)},
						OnPause: func(vm.DebugPause) vm.DebugAction {
							result = run()
							return vm.DebugActionContinue
						},
					})
					g2pDrainPublished(t, first.machine, &first.result)
					cleanup := g2pLiveEventMachine(parent, index, api)
					cleanup.SetOrg(live.Org)
					second.machine.SetDebugHooks(vm.DebugHooks{
						Breakpoints: []vm.DebugBreakpoint{{File: "UpdateBarrier.trigger", Line: 4}},
						OnPause: func(pause vm.DebugPause) vm.DebugAction {
							if cleanupID == "" {
								cleanupID = pause.Vars["cleanupTarget"].Text
								if cleanupID == "" {
									t.Fatal("missing target for concurrent cleanup")
								}
								body := "Probe__c row = new Probe__c(Id='" + cleanupID + "'); delete row; System.assert(Database.emptyRecycleBin(row).isSuccess());"
								g2pRunEventScript(t, cleanup, api, body)
							}
							return vm.DebugActionContinue
						},
					})
					g2pDrainPublished(t, second.machine, &second.result)
					if cleanupID == "" {
						t.Fatal("future update did not overlap cleanup")
					}
					pending = nil
				} else {
					result = run()
				}
				got = "OBS|" + g2pEventDebug(t, result)
				if id == "live_publish" {
					if api < "65.0" {
						g2pDrainPublished(t, live, &result)
					} else {
						pending = append(pending, publication{live, result})
					}
				}
				if id == "live_read" && cleanupID != "" {
					got = strings.ReplaceAll(got, "with id "+cleanupID+";", "with id <recordId1>;")
				}
			default:
				t.Fatalf("unknown route %q", route)
			}
			if got == native {
				return
			}
			parse := func(s string) (string, any, string, error) {
				prefix, data, ok := strings.Cut(s, "OBS|")
				if !ok {
					return "", nil, "", fmt.Errorf("no observation")
				}
				payload, tail, _ := strings.Cut(data, "|before=")
				var value map[string]any
				err := json.Unmarshal([]byte(payload), &value)
				return prefix, value, tail, err
			}
			gprefix, gdata, gextra, gerr := parse(got)
			nprefix, ndata, nextra, nerr := parse(native)
			if gerr != nil || nerr != nil || gprefix != nprefix || gextra != nextra || !reflect.DeepEqual(gdata, ndata) {
				t.Errorf("NATIVE %s %s:%d %s %s\nGlade %s\nnative %s", id, path, i+2, route, api, got, native)
			}
		})
	}
	for _, publication := range pending {
		g2pDrainPublished(t, publication.machine, &publication.result)
	}
}

// g2pEventsWriteConfig assigns the capture's permission sets to the test user.
func g2pEventsWriteConfig(t *testing.T, root, topic string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata/conformance", topic, "assign-permsets.txt"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: ["+strings.Join(strings.Fields(string(body)), ", ")+"]\n")
}
