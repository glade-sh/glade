package apextest

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const soslNeighborDir = "testdata/conformance/g2p_sosl"

type soslNeighborCase struct{ phase, route, label, source string }
type soslNeighborRow struct {
	line                          int
	api, route, label, id, result string
}

func TestEntityDefinitionSoslNeighborNativeConformance(t *testing.T) {
	sources := filepath.Join(soslNeighborDir, "sources")
	cases := map[string]soslNeighborCase{}
	for _, c := range readReleaseGateTSV(t, filepath.Join(soslNeighborDir, "cases.tsv"), "case,phase,route,label,template,expression,fields,sort") {
		template := readTestFile(t, filepath.Join(sources, c[4]+".apex"))
		body := strings.NewReplacer("$EXPRESSION", c[5], "$FIELDS", c[6], "$SORT", c[7]).Replace(template)
		if _, duplicate := cases[c[0]]; duplicate {
			t.Fatalf("duplicate case %s", c[0])
		}
		cases[c[0]] = soslNeighborCase{c[1], c[2], c[3], body}
	}

	byShape := map[string][]soslNeighborRow{}
	for n, cols := range readReleaseGateTSV(t, filepath.Join(soslNeighborDir, "org.tsv"), "ledger_row,api,route,label,case,result") {
		row := soslNeighborRow{n + 2, cols[1], cols[2], cols[3], cols[4], cols[5]}
		phase := "tests"
		if row.route == "test-user-labels" {
			c, ok := cases[row.id]
			if !ok || c.label != row.label || c.route != row.route {
				t.Fatalf("invalid saved label source %s", row.id)
			}
			phase = c.phase
		} else if row.route == "test-persistent-user" {
			phase = "persistent-user"
		} else if row.route == "test-actor-control" {
			phase = "actors"
		} else if row.route == "saved-anonymous" || row.route == "saved-test" {
			phase = "saved"
		} else if row.route != "test" && row.route != "test-runAs" {
			c, ok := cases[row.id]
			if !ok {
				t.Fatalf("native case %s has no Apex source", row.id)
			}
			if row.route != c.route || row.label != c.label {
				t.Fatalf("native row %d, case %s route/label differs from source", row.line, row.id)
			}
			phase = "baseline"
			if c.phase == "added-label" || c.phase == "post-labels" {
				phase = "added-label"
			}
		}
		key := row.api + "/" + phase
		byShape[key] = append(byShape[key], row)
	}
	phases := []string{"baseline", "added-label", "tests", "actors", "persistent-user", "standard-fr", "standard-en", "admin-fr", "saved"}
	pending := maps.Clone(byShape)
	outer := t
	for _, phase := range phases {
		var prepared *soslReplayPhase
		for major := 50; major <= 68; major++ {
			if phase == "saved" && (major == 62 || major == 67) {
				continue
			}
			api := fmt.Sprintf("%d.0", major)
			key := api + "/" + phase
			t.Run(key, func(t *testing.T) {
				rows := byShape[key]
				if len(rows) == 0 {
					t.Fatalf("missing native observations for %s", key)
				}
				if prepared == nil {
					prepared = prepareSoslReplayPhase(t, outer.TempDir(), phase, sources, cases, byShape)
				}
				index := prepared.index
				if phase == "saved" {
					runSoslNeighborSaved(t, index, prepared.runner, "GateSearch"+fmt.Sprint(major), api, rows)
					return
				}
				if phase != "baseline" && phase != "added-label" {
					class := prepared.testClass + fmt.Sprint(major)
					runSoslNeighborTests(t, index, class, prepared.marker, rows, prepared)
					return
				}
				// Give each source API its own transaction state. The fixture's
				// frozen object definitions are identical across source versions.
				machine := prepared.runner.newMachine()
				machine.Org.APIVersion = api

				seen := map[string]bool{}
				for _, row := range rows {
					if seen[row.id] {
						t.Fatalf("duplicate native observation %s", row.id)
					}
					seen[row.id] = true
					t.Run(row.id, func(t *testing.T) {
						source := "Object r; try {" + cases[row.id].source + "} catch(Exception e) { r='EXC|' + e.getTypeName() + '|' + e.getMessage(); } System.debug('G2P|' + r);"
						comparison := soslNeighborAnonymous(t, index, machine, api, source)
						row.compare(t, comparison)
					})
				}
				for id, c := range cases {
					if c.route == "test-user-labels" {
						continue
					}
					expected := (c.phase == "added-label" || c.phase == "post-labels") == (phase == "added-label")
					if c.phase == "order-repeat" {
						expected = phase == "baseline" && (major == 62 || major == 67)
					}
					if expected && !seen[id] {
						t.Errorf("missing native observation %s at %s", id, key)
					}
				}
			})
			delete(pending, key)
		}
	}
	if len(pending) != 0 {
		t.Fatal("native rows at unexpected phases or API versions")
	}
}

type soslReplayPhase struct {
	index             typesys.Index
	runner            *conformanceRunner
	seeded            *vm.VM
	testClass, marker string
}

func prepareSoslReplayPhase(t *testing.T, root, phase, sources string, cases map[string]soslNeighborCase, byShape map[string][]soslNeighborRow) *soslReplayPhase {
	t.Helper()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities"],"settings":{"quoteSettings":{"enableQuote":true}}}`)
	md := filepath.Join(root, "force-app/main/default")
	networks := phase != "baseline" && phase != "saved"
	if networks {
		writeFile(t, filepath.Join(md, "settings/Communities.settings-meta.xml"), `<CommunitiesSettings xmlns="http://soap.sforce.com/2006/04/metadata"><enableNetworksEnabled>true</enableNetworksEnabled></CommunitiesSettings>`)
	}
	for _, object := range []string{"Probe__c", "GatePrefix__c"} {
		if object == "GatePrefix__c" && !networks {
			continue
		}
		file := object + ".object-meta.xml"
		writeFile(t, filepath.Join(md, "objects", object, file), readTestFile(t, filepath.Join(sources, file)))
	}
	prepared := &soslReplayPhase{marker: "G2PACT|"}
	switch phase {
	case "tests":
		prepared.testClass = "GateSoslTest"
		prepared.marker = "G2PSOSL|"
	case "actors":
		prepared.testClass = "GateSearchActorTest"
	case "persistent-user":
		prepared.testClass = "GateSearchUserTest"
	case "standard-fr":
		prepared.testClass = "GateFrenchStandardTest"
	case "standard-en":
		prepared.testClass = "GateEnglishStandardTest"
	case "admin-fr":
		prepared.testClass = "GateFrenchAdminTest"
	}
	writeClass := func(name, body, api string) {
		path := filepath.Join(md, "classes", name+".cls")
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		if phase == "saved" && major != 62 && major != 67 {
			for _, name := range []string{"GateSearch50", "GateSearch50Test"} {
				body := readTestFile(t, filepath.Join(sources, name+".cls"))
				writeClass(strings.Replace(name, "50", fmt.Sprint(major), 1), strings.ReplaceAll(body, "GateSearch50", "GateSearch"+fmt.Sprint(major)), api)
			}
		}
		if prepared.testClass == "" {
			continue
		}
		class := prepared.testClass + fmt.Sprint(major)
		var body string
		if phase == "standard-fr" || phase == "standard-en" || phase == "admin-fr" {
			rows := byShape[api+"/"+phase]
			if len(rows) != 6 {
				t.Fatalf("%s/%s expected six label observations, got %d", api, phase, len(rows))
			}
			profile, language, locale := soslUserSettings(prepared.testClass)
			template := readTestFile(t, filepath.Join(sources, "user-labels.apex"))
			var methods strings.Builder
			for _, row := range rows {
				methods.WriteString(strings.NewReplacer("$ID", row.id, "$PROFILE", profile, "$LANGUAGE", language, "$LOCALE", locale, "$SOURCE", cases[row.id].source).Replace(template))
			}
			body = "@IsTest private class " + class + " {" + methods.String() + "}"
		} else {
			body = strings.ReplaceAll(readTestFile(t, filepath.Join(sources, prepared.testClass+".cls")), prepared.testClass, class)
		}
		writeClass(class, body, api)
	}
	prepared.index = loadTestIndex(t, root)
	if prepared.index.HasErrors() {
		t.Fatal(prepared.index.Diagnostics)
	}
	// Run builds the named-test runtime for these phases.
	if phase == "tests" || phase == "actors" {
		return prepared
	}
	org := orgFromIndex(prepared.index)
	persistent := phase == "persistent-user" || phase == "standard-fr" || phase == "standard-en" || phase == "admin-fr"
	if persistent {
		initializeTestOrg(&org)
	}
	prepared.runner = newConformanceRunner(t, prepared.index, conformanceRunnerOptions{Org: &org, LinkProject: persistent || phase == "saved"})
	if persistent {
		prepared.seeded = prepared.runner.newMachine()
		seedSoslUser(t, prepared.seeded, prepared.testClass)
	}
	return prepared
}

func soslNeighborAnonymous(t *testing.T, index typesys.Index, machine *vm.VM, api, source string) string {
	t.Helper()
	analysis := sema.AnalyzeAnonymous(index, source, api)
	for _, d := range analysis.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		if d.NativeMessage != "" {
			return "COMPILE|" + d.NativeMessage
		}
		return "COMPILE|" + d.Message
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine.SetToolingExecuteAnonymous(true)
	machine.ResetLimits()
	result, err := machine.Execute(program)
	if err != nil {
		return "UNCAUGHT|" + err.Error()
	}
	if len(result.Debug) != 1 || !strings.HasPrefix(result.Debug[0], "G2P|") {
		t.Fatalf("missing SOSL observation: %v", result.Debug)
	}
	return strings.TrimPrefix(result.Debug[0], "G2P|")
}

func runSoslNeighborTests(t *testing.T, index typesys.Index, class, marker string, rows []soslNeighborRow, prepared *soslReplayPhase) {
	t.Helper()
	byMethod := soslTestObservations(t, index, class, marker, len(rows), prepared)
	for _, row := range rows {
		t.Run(row.id, func(t *testing.T) {
			value, ok := byMethod[row.id]
			if !ok {
				t.Fatalf("missing saved test method %s", row.id)
			}
			row.compare(t, value)
		})
		delete(byMethod, row.id)
	}
	if len(byMethod) != 0 {
		t.Fatal("saved methods missing native evidence")
	}
}

func (r soslNeighborRow) compare(t *testing.T, got string) {
	t.Helper()
	// Keep the native group/order/snippet payload and complete compiler or exception text.
	if got != r.result {
		t.Errorf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s\n  native %s\n   Glade %s", r.label, soslNeighborDir, r.line, r.route, r.api, r.result, got)
	}
}

func runSoslNeighborSaved(t *testing.T, index typesys.Index, runner *conformanceRunner, class, api string, rows []soslNeighborRow) {
	t.Helper()
	if len(rows) != 12 {
		t.Fatalf("%s expected six saved cases on each route, got %d", api, len(rows))
	}
	tests := soslTestObservations(t, index, class+"Test", "G2PSAVED|", 6, nil)
	machine := runner.newMachine()
	machine.Org.APIVersion = api
	raw := soslNeighborAnonymous(t, index, machine, api, "System.debug('G2P|' + JSON.serialize("+class+".observe()));")
	var anonymous map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &anonymous); err != nil || len(anonymous) != 6 {
		t.Fatalf("incomplete saved helper observation: %s", raw)
	}
	for _, r := range rows {
		t.Run(r.route+"/"+r.id, func(t *testing.T) {
			if r.route == "saved-anonymous" {
				actual, ok := anonymous[r.label]
				if !ok {
					t.Fatalf("missing saved helper observation for %s", r.label)
				}
				r.compare(t, string(actual))
				delete(anonymous, r.label)
				return
			}
			method := "term" + strings.TrimPrefix(r.id, "S")
			actual, ok := tests[method]
			if !ok {
				t.Fatalf("missing saved observation for %s", method)
			}
			r.compare(t, actual)
			delete(tests, method)
		})
	}
}

func soslTestObservations(t *testing.T, index typesys.Index, class, marker string, count int, prepared *soslReplayPhase) map[string]string {
	t.Helper()
	opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1}
	var results []testreport.Case
	if prepared != nil && prepared.seeded != nil {
		results = runSoslWithCommittedUser(index, opts, prepared)
	} else {
		run := Run(index, opts)
		if len(run.Suites) != 1 {
			t.Fatalf("expected one test suite: %+v", run.Summary())
		}
		results = run.Suites[0].Cases
	}
	if len(results) != count {
		t.Fatalf("test transport returned %d results, expected %d", len(results), count)
	}
	values := map[string]string{}
	for _, c := range results {
		if c.Problem == nil {
			t.Fatalf("test method %s returned no observation", c.MethodName)
		}
		if !strings.HasSuffix(c.Problem.Type, "AssertException") {
			message := c.Problem.Message
			if c.Problem.Type != "" && !strings.HasPrefix(message, c.Problem.Type+": ") {
				message = c.Problem.Type + ": " + message
			}
			values[c.MethodName] = "UNCAUGHT|" + message
			continue
		}
		_, payload, ok := strings.Cut(c.Problem.Message, marker)
		if !ok || !strings.HasSuffix(payload, "|END") {
			t.Fatalf("incomplete observation for %s: %s", c.MethodName, c.Problem.Message)
		}
		values[c.MethodName] = strings.TrimSuffix(payload, "|END")
	}
	return values
}

func seedSoslUser(t *testing.T, seeder *vm.VM, class string) {
	t.Helper()
	profile, language, locale := soslUserSettings(class)
	setup := fmt.Sprintf(`Id standard=[SELECT Id FROM Profile WHERE Name='%s' LIMIT 1].Id;
        String address='gate.'+Datetime.now().getTime()+'@example.invalid';
        insert new User(ProfileId=standard,IsActive=true,LastName='GatePersistentSearchActor',Alias='gatefr',Email=address,
            Username=address,TimeZoneSidKey='Europe/Paris',LocaleSidKey='%s',LanguageLocaleKey='%s',EmailEncodingKey='UTF-8');`, profile, locale, language)
	program, err := vm.CompileAnonymousWithOptions(setup, vm.CompileOptions{APIVersion: seeder.Org.APIVersion})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seeder.Execute(program); err != nil {
		t.Fatalf("pre-test user setup: %v", err)
	}
}

func runSoslWithCommittedUser(index typesys.Index, opts Options, prepared *soslReplayPhase) []testreport.Case {
	cases := Discover(index, opts)
	methods, methodErrors := compileTestMethodsForIndex(&index, cases)
	programs, programErrors := compileTestInvokePrograms(cases)
	runtimeMethods := indexTestRuntimeMethods(methods)
	counters := newRunPerfCounters(false)
	var results []testreport.Case
	for _, c := range cases {
		key := testCaseKey(c)
		r := runCase(context.Background(), c, methods[key], runtimeMethods[testMethodSourceKey(c.ClassName, c.File)], methodErrors[key],
			programs[key], programErrors[key], prepared.runner.base, nil, nil, nil, *prepared.seeded.Org, 0, opts, true, nil, counters)
		results = append(results, r)
	}
	return results
}

func soslUserSettings(class string) (profile, language, locale string) {
	switch class {
	case "GateFrenchAdminTest":
		return "System Administrator", "fr", "fr_FR"
	case "GateEnglishStandardTest":
		return "Standard User", "en_US", "en_US"
	default:
		return "Standard User", "fr", "fr_FR"
	}
}
