package apextest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE Queueable finalizer and child USER_MODE writes testdata/conformance/g2p_event_jobs/org.tsv:8 anonymous 65.0
func TestG2PEventJobNativeConformance(t *testing.T) {
	g2pCheckEventJobs(t, "g2p_event_jobs", "G2Routes")
}

// NATIVE publication after stopTest followed by explicit delivery testdata/conformance/g2p_event_poststop/org.tsv:4 istest 50.0
func TestG2PPostStopNativeConformance(t *testing.T) {
	g2pCheckEventJobs(t, "g2p_event_poststop", "G2DoneRoutes")
}

func g2pCheckEventJobs(t *testing.T, topic, class string) {
	t.Helper()
	path := "testdata/conformance/" + topic + "/org.tsv"
	rows := readNativeTSV(t, filepath.FromSlash(path))
	indexed := make(map[string]typesys.Index)
	parent := t
	for i, row := range rows {
		api, method, route := row["api"], row["case"], row["route"]
		t.Run(method+"@"+api, func(t *testing.T) {
			index, ok := indexed[api]
			if !ok {
				index = loadTestIndex(parent, g2pProject(parent, topic, api))
				indexed[api] = index
			}
			var got string
			switch route {
			case "istest":
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one test: %+v", run.Summary())
				}
				p := run.Suites[0].Cases[0].Problem
				if p != nil {
					got = p.Type + ": " + p.Message
				} else {
					got = "Pass"
				}
			case "anonymous":
				machine := g2pLiveEventMachine(t, index, api)
				publish := g2pRunEventScript(t, machine, api, "G2Recorder.publish('same', 'live');")
				g2pDrainPublished(t, machine, &publish)
				got = g2pEventDebug(t, g2pRunEventScript(t, machine, api, "System.debug('OBS|' + G2Recorder.read('live'));"))
			default:
				t.Fatalf("unknown route %q", route)
			}
			if got != row["outcome"] {
				t.Errorf("NATIVE event subscriber jobs %s:%d %s %s\nGlade %s\nnative %s", path, i+2, route, api, got, row["outcome"])
			}
		})
	}
}

func g2pLiveEventMachine(t *testing.T, index typesys.Index, api string) *vm.VM {
	t.Helper()
	org, err := OrgFromIndexWithConfiguredPermissions(index)
	if err != nil {
		t.Fatal(err)
	}
	org.APIVersion = api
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
	machine := runner.newMachine()
	// Execute Anonymous enqueues @future methods for their own transaction.
	machine.SetToolingExecuteAnonymous(true)
	machine.SetLimitMode(vm.LimitModeStrict)
	machine.EnableDeferredFutures()
	return machine
}

func g2pDrainPublished(t *testing.T, machine *vm.VM, result *vm.Result) {
	t.Helper()
	if err := machine.DrainCommittedAsync(result, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.DrainDeferredFutures(result); err != nil {
		t.Fatal(err)
	}
}

func g2pRunEventScript(t *testing.T, machine *vm.VM, api, source string) vm.Result {
	t.Helper()
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func g2pEventDebug(t *testing.T, result vm.Result) string {
	t.Helper()
	for _, line := range result.Debug {
		if _, text, ok := strings.Cut(line, "OBS|"); ok {
			return text
		}
	}
	t.Fatal("missing observation")
	return ""
}

// NATIVE live USER_MODE statement, partial list, and optional field writes testdata/conformance/g2p_event_live_writes/org.tsv:2 anonymous 65.0
func TestG2PObservedLiveWrites(t *testing.T) {
	const topic = "g2p_event_live_writes"
	recorded := g2pTopicRows(t, topic)
	for i, row := range recorded {
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			root := g2pWideEventProject(t, api, filepath.Join("testdata/conformance", topic, "EvTrig.trigger"))
			m := g2pLiveEventMachine(t, loadTestIndex(t, root), api)
			pub := g2pRunEventScript(t, m, api, "EvPub.seedRunner();System.assert(EventBus.publish(new Evt__e(Note__c='r')).isSuccess());")
			g2pDrainPublished(t, m, &pub)
			text := g2pEventDebug(t, g2pRunEventScript(t, m, api, "System.debug('OBS|' + EvPub.observations());"))
			var got, want map[string]any
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(row["outcome"]), &want); err != nil {
				t.Fatal(err)
			}
			observed := map[string]any{}
			for k, v := range got {
				observed[strings.TrimPrefix(k, "r:")] = v
			}
			if !reflect.DeepEqual(observed, want) {
				t.Errorf("NATIVE live field writes testdata/conformance/%s/org.tsv:%d anonymous %s\nGlade %v\nnative %v", topic, i+2, api, observed, want)
			}
		})
	}
}

func g2pWideEventProject(t *testing.T, api, triggerPath string) string {
	t.Helper()
	path := filepath.Join("testdata/conformance", "g2p_events", "project")
	root := t.TempDir()
	err := filepath.WalkDir(path, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(path, p)
		if err != nil {
			return err
		}
		if triggerPath != "" && filepath.Base(p) == "EvTrig.trigger" {
			p = triggerPath
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), strings.ReplaceAll(string(b), "__API__", api))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	g2pEventsWriteConfig(t, root, "g2p_events")
	return root
}

// NATIVE settled four-event publication testdata/conformance/g2p_event_publisher_replay/org.tsv:2 anonymous 65.0
func TestG2PSettledPublisherNativeConformance(t *testing.T) {
	const topic = "g2p_event_publisher_replay"
	for i, row := range g2pTopicRows(t, topic) {
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			root := g2pWideEventProject(t, api, "")
			m := g2pLiveEventMachine(t, loadTestIndex(t, root), api)
			pub := g2pRunEventScript(t, m, api, "EvPub.live();")
			g2pDrainPublished(t, m, &pub)
			got := g2pEventDebug(t, g2pRunEventScript(t, m, api, "System.debug('OBS|' + EvPub.observations());"))
			var observed, expected map[string]any
			if err := json.Unmarshal([]byte(got), &observed); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(row["outcome"]), &expected); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(observed, expected) {
				t.Errorf("NATIVE settled four-event publication testdata/conformance/%s/org.tsv:%d anonymous %s\nGlade %s\nnative %s", topic, i+2, api, got, row["outcome"])
			}
		})
	}
}

// The historical publisher and reader were separate requests. Exercise one
// possible ordering across deployments using real subscriber writes throughout.
func TestG2PHistoricalReadsDuringDelivery(t *testing.T) {
	const topic = "g2p_events"
	rows := g2pTopicRows(t, topic)
	machine := func(api string) *vm.VM {
		root := g2pWideEventProject(t, api, "")
		return g2pLiveEventMachine(t, loadTestIndex(t, root), api)
	}
	publish := func(m *vm.VM, api string) vm.Result {
		return g2pRunEventScript(t, m, api, "EvPub.live();")
	}
	check := func(reader *vm.VM, api string, line int) {
		t.Helper()
		row := rows[line-2]
		if row["id"] != "live_read" || row["route"] != "anonymous" || row["api"] != api {
			t.Fatalf("wrong live read at line %d", line)
		}
		t.Logf("NATIVE historical live read testdata/conformance/%s/org.tsv:%d anonymous %s", topic, line, api)
		result := g2pRunEventScript(t, reader, api, "System.debug('OBS|' + EvPub.observations());")
		var got, want map[string]any
		if err := json.Unmarshal([]byte(g2pEventDebug(t, result)), &got); err != nil {
			t.Fatal(err)
		}
		payload := strings.TrimPrefix(strings.ReplaceAll(row["outcome"], "&#124;", "|"), "OBS|")
		if err := json.Unmarshal([]byte(payload), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("API %s Glade %v\nnative %v", api, got, want)
		}
	}

	previous := machine("64.0")
	settled := publish(previous, "64.0")
	g2pDrainPublished(t, previous, &settled)
	check(previous, "64.0", 206)

	publisher := machine("65.0")
	publisher.SetOrg(previous.Org)
	publisher.Org.APIVersion = "65.0"
	pending := publish(publisher, "65.0")
	check(publisher, "65.0", 207)

	// Pause at entry to the future. The subscriber has committed its Account,
	// and the future has not yet written its own observation.
	next := machine("66.0")
	pauses := 0
	publisher.SetDebugHooks(vm.DebugHooks{
		Breakpoints: []vm.DebugBreakpoint{g2pFutureEntry(t)},
		OnPause: func(vm.DebugPause) vm.DebugAction {
			pauses++
			snapshot := publisher.Org.Clone()
			snapshot.APIVersion = "66.0"
			next.SetOrg(&snapshot)
			published := publish(next, "66.0")
			check(next, "66.0", 208)
			g2pDrainPublished(t, next, &published)
			return vm.DebugActionContinue
		},
	})
	g2pDrainPublished(t, publisher, &pending)
	if pauses != 1 {
		t.Fatalf("expected one future entry, got %d", pauses)
	}
}

func g2pFutureEntry(t *testing.T) vm.DebugBreakpoint {
	t.Helper()
	futureSource, err := os.ReadFile(filepath.Join("testdata/conformance/g2p_events", "project", "main", "default", "classes", "EvProbe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	before, _, found := strings.Cut(string(futureSource), "@future public static void fut(")
	if !found {
		t.Fatal("missing subscriber future")
	}
	return vm.DebugBreakpoint{File: "EvProbe.cls", Line: strings.Count(before, "\n") + 1}
}
