package scripts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type apexHistoryFixture struct {
	root   string
	shards [2]string
	output string
}

const semaFixturePackage = "github.com/glade-sh/glade/internal/sema"

var nodeIntegrationTests = map[string][]string{
	"github.com/glade-sh/glade/internal/gladecli": {
		"TestRunDoctorReportsParser",
		"TestRunDoctorJSON",
		"TestRunDoctorShortFlags",
		"TestRunDoctorReportsProjectLocalDataEnvironment",
	},
	"github.com/glade-sh/glade/internal/gladehome": {
		"TestLWCStampCoversCompilerImportGraph",
		"TestValidateRootFindsRepoCheckout",
		"TestInstallFromCWDSkipsGlobalShareAsSource",
		"TestInstallFromCopiesToolchain",
		"TestEnsureRootHonorsExplicitGladeHomeBeforeUserShare",
	},
	"github.com/glade-sh/glade/internal/lwc/compile": {
		"TestBrowserDriversPassNavigationTimeout",
		"TestBuildCompileConfigAPIVersionMatrix",
		"TestCompileProjectLWCBundles",
		"TestCompileRewritesTemplateStylesheetImports",
		"TestCompileEmitsSiblingJSModules",
		"TestCompileEmitsUtilityOnlyLWCModules",
		"TestCompileEmitsAdditionalHTMLTemplateModules",
		"TestCompileTransformsCustomRenderComponentWithoutSameNameTemplate",
		"TestCompileEnablesLwcOnDirective",
		"TestComplexTemplateExpressionsFollowBundleAPIVersion",
		"TestHTMLDetailsNameAcceptedAcrossBundleAPIVersions",
		"TestLWCModuleAvailabilityFollowsBundleAPIVersion",
		"TestLWCCompileRoutesUseDependencyOverride",
		"TestLWCDependencyOverrideLoadsFixtureCompiler",
		"TestCompilePreservesDeclaredAPI67",
	},
	"github.com/glade-sh/glade/internal/lwcbrowser": {
		"TestSetupBundleIncludesLabelsSibling",
		"TestSetupImportMapIncludesLocalComponents",
	},
	"github.com/glade-sh/glade/internal/server": {
		"TestVFPageBootstrapsLightningOut",
		"TestVFPageBootstrapsMultiWidgetLightningOut",
		"TestLightningModulesServesCompiledJS",
		"TestLightningModulesServesSiblingModuleWithoutJSExtension",
		"TestLWCShellComponentRouteServesHTML",
		"TestLWCShellRootRendersHomeWithFormalTabsAndBuilderLink",
		"TestLWCShellBuilderRouteRendersBuilderNavigationLayoutAndSampleRecord",
		"TestLWCShellTabRouteIncludesPreviewRouteCatalog",
		"TestServerRootRendersLWCHomeWhenProjectHasLWCs",
		"TestLWCShellRendersApplicationNavAndConsoleMode",
		"TestLWCShellAppRouteFallsBackToApplicationDefaultTab",
		"TestLWCShellUnsupportedCustomTabReturnsDiagnostic",
		"TestLWCShellMixedPageDiagnosticsStillRendersValidComponents",
	},
}

var nodeIntegrationRunNames = []string{
	"TestBrowserDriversPassNavigationTimeout", "TestBuildCompileConfigAPIVersionMatrix", "TestLWCCompileRoutesUseDependencyOverride", "TestLWCDependencyOverrideLoadsFixtureCompiler",
	"TestLWCModuleAvailabilityFollowsBundleAPIVersion",
	"TestComplexTemplateExpressionsFollowBundleAPIVersion", "TestHTMLDetailsNameAcceptedAcrossBundleAPIVersions",
	"TestCompilePreservesDeclaredAPI67",
	"TestCompileProjectLWCBundles", "TestCompileRewritesTemplateStylesheetImports", "TestCompileEmitsSiblingJSModules",
	"TestCompileEmitsUtilityOnlyLWCModules", "TestCompileEmitsAdditionalHTMLTemplateModules",
	"TestCompileTransformsCustomRenderComponentWithoutSameNameTemplate", "TestCompileEnablesLwcOnDirective",
	"TestSetupBundleIncludesLabelsSibling", "TestSetupImportMapIncludesLocalComponents",
	"TestVFPageBootstrapsLightningOut", "TestVFPageBootstrapsMultiWidgetLightningOut", "TestLightningModulesServesCompiledJS",
	"TestLightningModulesServesSiblingModuleWithoutJSExtension", "TestLWCShellComponentRouteServesHTML",
	"TestLWCShellRootRendersHomeWithFormalTabsAndBuilderLink", "TestLWCShellBuilderRouteRendersBuilderNavigationLayoutAndSampleRecord",
	"TestLWCShellTabRouteIncludesPreviewRouteCatalog", "TestServerRootRendersLWCHomeWhenProjectHasLWCs",
	"TestLWCShellRendersApplicationNavAndConsoleMode", "TestLWCShellAppRouteFallsBackToApplicationDefaultTab",
	"TestLWCShellUnsupportedCustomTabReturnsDiagnostic", "TestLWCShellMixedPageDiagnosticsStillRendersValidComponents",
	"TestLWCStampCoversCompilerImportGraph", "TestValidateRootFindsRepoCheckout", "TestInstallFromCWDSkipsGlobalShareAsSource", "TestInstallFromCopiesToolchain",
	"TestEnsureRootHonorsExplicitGladeHomeBeforeUserShare", "TestRunDoctorReportsParser", "TestRunDoctorJSON",
	"TestRunDoctorShortFlags", "TestRunDoctorReportsProjectLocalDataEnvironment",
}

func runSemaShardFixture(t *testing.T, index, discovery, plan, events string, nativeRC int) (string, error, string, string) {
	t.Helper()
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	artifacts := filepath.Join(dir, "artifacts")
	if err := os.Mkdir(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string]string{"discovery": discovery, "events": events} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	goScript := `#!/usr/bin/env bash
if [[ "$*" == "test -vet=off -trimpath -list ^(Test|Fuzz) ./internal/sema" ]]; then cat "$FIXTURE_DISCOVERY"; exit 0; fi
if [[ "$1" == "test" && "$2" == "-json" ]]; then printf '%s\n' "$*" >>"$FIXTURE_CALLS"; cat "$FIXTURE_EVENTS"; exit "$FIXTURE_NATIVE_RC"; fi
exit 97
`
	plannerScript := "#!/usr/bin/env bash\nprintf '%s\\n' \"$*\" >\"$FIXTURE_PLANNER_ARGS\"\ncat <<'EOF'\n" + plan + "\nEOF\n"
	for name, contents := range map[string]string{"go": goScript, "planner": plannerScript} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte(contents), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	calls := filepath.Join(dir, "calls")
	plannerArgs := filepath.Join(dir, "planner-args")
	cmd := exec.Command("bash", "ci-go-test.sh", "sema-shard", index)
	cmd.Env = append(ciFixtureEnv(t), "PATH="+binDir+":"+os.Getenv("PATH"), "CI_SHARD_PLANNER="+filepath.Join(binDir, "planner"), "CI_SEMA_ARTIFACT_DIR="+artifacts, "FIXTURE_DISCOVERY="+filepath.Join(dir, "discovery"), "FIXTURE_EVENTS="+filepath.Join(dir, "events"), "FIXTURE_CALLS="+calls, "FIXTURE_PLANNER_ARGS="+plannerArgs, fmt.Sprintf("FIXTURE_NATIVE_RC=%d", nativeRC))
	out, err := cmd.CombinedOutput()
	return string(out), err, artifacts, plannerArgs
}

func semaFixturePlan() string {
	return `{"version":1,"package":"` + semaFixturePackage + `","historyUsed":false,"shards":[{"index":0,"tests":["TestAlpha"],"estimatedDurationMillis":0,"regex":"^(?:TestAlpha)$"},{"index":1,"tests":["TestBeta"],"estimatedDurationMillis":0,"regex":"^(?:TestBeta)$"}]}`
}

func semaPassEvent(name string) string {
	return `{"Action":"pass","Package":"` + semaFixturePackage + `","Test":"` + name + `","Elapsed":1}` + "\n" +
		`{"Action":"pass","Package":"` + semaFixturePackage + `","Elapsed":1}` + "\n"
}

const (
	lwcCompileFixturePackage    = "github.com/glade-sh/glade/internal/lwc/compile"
	lwcCompileFixtureShardCount = 12
)

func lwcCompileFixtureDiscovery() string {
	names := append([]string{}, nodeIntegrationTests[lwcCompileFixturePackage]...)
	for index := range lwcCompileFixtureShardCount {
		names = append(names, fmt.Sprintf("TestFamily%d", index))
	}
	sort.Strings(names)
	return strings.Join(names, "\n") + "\nok  \t" + lwcCompileFixturePackage + "\n"
}

func lwcCompileFixturePlan(t *testing.T) string {
	t.Helper()
	var shards []map[string]any
	for index := range lwcCompileFixtureShardCount {
		name := fmt.Sprintf("TestFamily%d", index)
		shards = append(shards, map[string]any{"index": index, "tests": []string{name}, "estimatedDurationMillis": 0, "regex": "^(?:" + name + ")$"})
	}
	data, err := json.Marshal(map[string]any{"version": 1, "package": lwcCompileFixturePackage, "historyUsed": false, "shards": shards})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func lwcCompilePassEvent(name string) string {
	return strings.ReplaceAll(semaPassEvent(name), semaFixturePackage, lwcCompileFixturePackage)
}

func runLWCCompileShardFixture(t *testing.T, index, discovery, plan, events string, nativeRC int) (string, error, string) {
	t.Helper()
	dir := t.TempDir()
	artifacts := filepath.Join(dir, "artifacts")
	for name, contents := range map[string]string{"discovery": discovery, "plan": plan, "events": events} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeApexFixtureExecutable(t, filepath.Join(dir, "go"), `#!/usr/bin/env bash
if [[ "$*" == "test -vet=off -trimpath -list ^(Test|Fuzz) ./internal/lwc/compile" ]]; then cat "$FIXTURE_ROOT/discovery"; exit 0; fi
if [[ "$1" == "test" && "$2" == "-json" ]]; then
  printf '%s\n' "$*" >>"$FIXTURE_ROOT/calls"
  cat "$FIXTURE_ROOT/events"
  exit "$FIXTURE_NATIVE_RC"
fi
exit 97
`)
	writeApexFixtureExecutable(t, filepath.Join(dir, "planner"), `#!/usr/bin/env bash
printf '%s\n' "$*" >"$FIXTURE_ROOT/planner-args"
cat "$FIXTURE_ROOT/plan"
`)
	writeApexFixtureExecutable(t, filepath.Join(dir, "renderer"), "#!/usr/bin/env bash\ncat >/dev/null\n")
	cmd := exec.Command("bash", "ci-go-test.sh", "lwc-compile-shard", index)
	cmd.Env = append(ciFixtureEnv(t), "PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_ROOT="+dir,
		"CI_SHARD_PLANNER="+filepath.Join(dir, "planner"), "CI_TESTLOG_RENDERER="+filepath.Join(dir, "renderer"),
		"CI_LWC_COMPILE_ARTIFACT_DIR="+artifacts, fmt.Sprintf("FIXTURE_NATIVE_RC=%d", nativeRC))
	out, err := cmd.CombinedOutput()
	return string(out), err, artifacts
}

func TestLWCCompileShardsPartitionDiscoveryAndNodeAuthority(t *testing.T) {
	nodeTests := nodeIntegrationTests[lwcCompileFixturePackage]
	wantFull := len(nodeTests) + lwcCompileFixtureShardCount
	var union []string
	for index := range lwcCompileFixtureShardCount {
		name := fmt.Sprintf("TestFamily%d", index)
		out, err, artifacts := runLWCCompileShardFixture(t, strconv.Itoa(index), lwcCompileFixtureDiscovery(), lwcCompileFixturePlan(t), lwcCompilePassEvent(name), 0)
		if err != nil {
			t.Fatalf("shard %d failed: %v\n%s", index, err, out)
		}
		read := func(name string) string {
			t.Helper()
			data, err := os.ReadFile(filepath.Join(artifacts, name))
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
		calls := read("../calls")
		wantCall := "test -json -vet=off -trimpath -count=1 -timeout=90m -run ^(?:" + name + ")$ ./internal/lwc/compile\n"
		if calls != wantCall {
			t.Errorf("shard %d native call = %q, want %q", index, calls, wantCall)
		}
		wantPlannerArgs := fmt.Sprintf("--package %s --shards %d --tests %s", lwcCompileFixturePackage, lwcCompileFixtureShardCount, filepath.Join(artifacts, "discovery.txt"))
		if args := read("../planner-args"); !strings.Contains(args, wantPlannerArgs) {
			t.Errorf("planner args = %q", args)
		}
		full, filtered := strings.Fields(read("discovery-full.txt")), strings.Fields(read("discovery.txt"))
		if len(full) != wantFull || len(filtered) != lwcCompileFixtureShardCount {
			t.Fatalf("full/filtered counts = %d/%d, want %d/%d", len(full), len(filtered), wantFull, lwcCompileFixtureShardCount)
		}
		for _, authority := range nodeTests {
			if !strings.Contains(read("node-integration-expected.tsv"), lwcCompileFixturePackage+"\t"+authority+"\n") {
				t.Errorf("missing Node authority %s", authority)
			}
			for _, discovered := range filtered {
				if discovered == authority {
					t.Errorf("Node authority test selected for compile shards: %s", authority)
				}
			}
		}
		var selected struct {
			Tests []string `json:"tests"`
		}
		if err := json.Unmarshal([]byte(read("selected-shard.json")), &selected); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(selected.Tests, []string{name}) {
			t.Fatalf("selected tests = %v, want %s", selected.Tests, name)
		}
		union = append(union, selected.Tests...)
		for _, summaryFile := range []string{"validation-summary.json", "package-summary.json"} {
			var summary struct {
				Valid bool `json:"valid"`
			}
			if data := read(summaryFile); json.Unmarshal([]byte(data), &summary) != nil || !summary.Valid {
				t.Errorf("invalid %s: %s", summaryFile, data)
			}
		}
	}
	var want []string
	for index := range lwcCompileFixtureShardCount {
		want = append(want, fmt.Sprintf("TestFamily%d", index))
	}
	if !reflect.DeepEqual(union, want) {
		t.Fatalf("shard union = %v, want %v", union, want)
	}
}

func TestLWCCompileShardRejectsIncompleteCoverageAndPreservesNativeFailure(t *testing.T) {
	plan, discovery, events := lwcCompileFixturePlan(t), lwcCompileFixtureDiscovery(), lwcCompilePassEvent("TestFamily0")
	cases := []struct {
		name, discovery, plan, events string
		nativeRC, wantRC              int
		wantNative                    bool
	}{
		{"missing Node authority", strings.Replace(discovery, nodeIntegrationTests[lwcCompileFixturePackage][0]+"\n", "", 1), plan, events, 0, 1, false},
		{"missing family", discovery, strings.ReplaceAll(plan, "TestFamily11", "TestOther"), events, 0, 1, false},
		{"Node authority in shard", discovery, strings.ReplaceAll(plan, "TestFamily11", nodeIntegrationTests[lwcCompileFixturePackage][0]), events, 0, 1, false},
		{"broad selector", discovery, strings.Replace(plan, "^(?:TestFamily0)$", "^Test", 1), events, 0, 1, false},
		{"missing test result", discovery, plan, strings.ReplaceAll(events, "TestFamily0", "TestFamily1"), 0, 1, true},
		{"nested skip", discovery, plan, `{"Action":"skip","Package":"` + lwcCompileFixturePackage + `","Test":"TestFamily0/BrowserRuntime"}` + "\n" + events, 0, 1, true},
		{"missing package result", discovery, plan, strings.SplitAfter(events, "\n")[0], 0, 1, true},
		{"native failure", discovery, plan, strings.ReplaceAll(events, `"pass"`, `"fail"`), 23, 23, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err, artifacts := runLWCCompileShardFixture(t, "0", tc.discovery, tc.plan, tc.events, tc.nativeRC)
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != tc.wantRC {
				t.Fatalf("status = %v, want %d\n%s", err, tc.wantRC, out)
			}
			_, callErr := os.Stat(filepath.Join(filepath.Dir(artifacts), "calls"))
			if (callErr == nil) != tc.wantNative {
				t.Errorf("native execution = %v, want %v", callErr == nil, tc.wantNative)
			}
			if tc.wantNative {
				data, err := os.ReadFile(filepath.Join(artifacts, "events.json"))
				if err != nil || string(data) != tc.events {
					t.Errorf("raw events lost: %q %v", data, err)
				}
			}
		})
	}
	for _, index := range []string{"", "12", "-1", "01"} {
		out, err, artifacts := runLWCCompileShardFixture(t, index, discovery, plan, events, 0)
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 2 {
			t.Errorf("index %q status = %v, want 2\n%s", index, err, out)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(artifacts), "calls")); !os.IsNotExist(err) {
			t.Errorf("invalid index %q executed tests", index)
		}
	}
}

func realGoCommand(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func marshalJSONFixture(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(data, '\n')
}

func writeJSONFixture(t *testing.T, path string, value any) {
	t.Helper()
	if err := os.WriteFile(path, marshalJSONFixture(t, value), 0o600); err != nil {
		t.Fatal(err)
	}
}

func newApexHistoryFixture(t *testing.T, shardElapsed [2]float64) apexHistoryFixture {
	t.Helper()
	return newApexHistoryFixtureWithCount(t, 279, shardElapsed)
}

func newApexHistoryFixtureWithCount(t *testing.T, count int, shardElapsed [2]float64) apexHistoryFixture {
	t.Helper()
	return newApexHistoryFixtureSpread(t, count, shardElapsed, false)
}

// newApexHistoryFixtureSpread optionally divides each shard's elapsed time
// equally among its tests. The Apex balance gate tolerates one dominant test,
// so a fixture that models real imbalance needs many small tests.
func newApexHistoryFixtureSpread(t *testing.T, count int, shardElapsed [2]float64, spread bool) apexHistoryFixture {
	t.Helper()
	fixture := apexHistoryFixture{root: t.TempDir()}
	fixture.output = filepath.Join(fixture.root, "history", "apextest-duration-history.json")
	names := make([]string, count)
	for i := range names {
		names[i] = fmt.Sprintf("TestHistory%03d", i)
	}
	split := (len(names) + 1) / 2
	shardTests := [2][]string{names[:split], names[split:]}
	shards := make([]map[string]any, 2)
	for index := range shards {
		regex := "^(?:" + strings.Join(shardTests[index], "|") + ")$"
		shards[index] = map[string]any{
			"index":                   index,
			"tests":                   shardTests[index],
			"estimatedDurationMillis": 0,
			"regex":                   regex,
		}
	}
	plan := map[string]any{
		"version": 1, "package": fixturePackage, "historyUsed": false, "shards": shards,
	}
	for index := 0; index < 2; index++ {
		dir := filepath.Join(fixture.root, fmt.Sprintf("apex-shard-%d", index))
		fixture.shards[index] = dir
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "discovery.txt"), []byte(strings.Join(names, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		writeJSONFixture(t, filepath.Join(dir, "plan.json"), plan)
		writeJSONFixture(t, filepath.Join(dir, "selected-shard.json"), shards[index])
		writeJSONFixture(t, filepath.Join(dir, "validation-summary.json"), map[string]any{
			"valid": true, "expected": shardTests[index], "passed": shardTests[index], "errors": []string{},
		})
		var events strings.Builder
		for testIndex, name := range shardTests[index] {
			elapsed := 0.0
			if spread {
				elapsed = shardElapsed[index] / float64(len(shardTests[index]))
			} else if testIndex == 0 {
				elapsed = shardElapsed[index]
			}
			fmt.Fprintf(&events, "{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q,\"Elapsed\":%g}\n", fixturePackage, name, elapsed)
		}
		if err := os.WriteFile(filepath.Join(dir, "events.json"), []byte(events.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return fixture
}

func runApexHistoryRefresh(t *testing.T, fixture apexHistoryFixture) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", "ci-go-test.sh", "apex-history-refresh", fixture.shards[0], fixture.shards[1], fixture.output)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestCIApexDurationHistoryRefresh(t *testing.T) {
	fixture := newApexHistoryFixture(t, [2]float64{1, 1})
	out, err := runApexHistoryRefresh(t, fixture)
	if err != nil {
		t.Fatalf("refresh failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(fixture.output)
	if err != nil {
		t.Fatal(err)
	}
	var history struct {
		Version  int    `json:"version"`
		Package  string `json:"package"`
		Complete bool   `json:"complete"`
		Tests    []struct {
			Name           string `json:"name"`
			DurationMillis int64  `json:"durationMillis"`
		} `json:"tests"`
	}
	if err := json.Unmarshal(data, &history); err != nil {
		t.Fatal(err)
	}
	if history.Version != 1 || history.Package != fixturePackage || !history.Complete || len(history.Tests) != 279 {
		t.Fatalf("history header/count = %+v / %d", history, len(history.Tests))
	}
	for i, item := range history.Tests {
		if want := fmt.Sprintf("TestHistory%03d", i); item.Name != want {
			t.Fatalf("history test %d = %q, want %q", i, item.Name, want)
		}
	}
	if history.Tests[0].DurationMillis != 1000 || history.Tests[140].DurationMillis != 1000 {
		t.Fatalf("history durations did not come from shard events: first=%d second=%d", history.Tests[0].DurationMillis, history.Tests[140].DurationMillis)
	}
}

func TestCIApexDurationHistoryAcceptsDiscoveryGrowth(t *testing.T) {
	fixture := newApexHistoryFixtureWithCount(t, 332, [2]float64{1, 1})
	out, err := runApexHistoryRefresh(t, fixture)
	if err != nil {
		t.Fatalf("refresh rejected current discovery count: %v\n%s", err, out)
	}
}

func TestCIApexDurationHistoryProducerCanonicalizesDiscovery(t *testing.T) {
	fixture := newApexHistoryFixture(t, [2]float64{1, 1})
	names := make([]string, 279)
	for i := range names {
		names[i] = fmt.Sprintf("TestHistory%03d", 278-i)
	}
	rawPath := filepath.Join(fixture.root, "go-test-list.txt")
	canonicalPath := filepath.Join(fixture.root, "canonical-discovery.txt")
	raw := strings.Join(names, "\n") + "\nok  \t" + fixturePackage + "\n"
	if err := os.WriteFile(rawPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; validate_discovery "$1" "$2"`, "producer-fixture", rawPath, canonicalPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("discovery producer failed: %v\n%s", err, out)
	}
	canonical, err := os.ReadFile(canonicalPath)
	if err != nil {
		t.Fatal(err)
	}
	var expected strings.Builder
	for i := 0; i < 279; i++ {
		fmt.Fprintf(&expected, "TestHistory%03d\n", i)
	}
	if string(canonical) != expected.String() {
		t.Fatalf("producer discovery is not canonical; first lines: %q", strings.Join(strings.Split(string(canonical), "\n")[:3], "\n"))
	}
	for _, dir := range fixture.shards {
		if err := os.WriteFile(filepath.Join(dir, "discovery.txt"), canonical, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := runApexHistoryRefresh(t, fixture)
	if err != nil {
		t.Fatalf("refresh rejected producer-canonical discovery: %v\n%s", err, out)
	}
}

func TestCIApexDurationHistoryRejectsInvalidEvidence(t *testing.T) {
	mutateBothPlans := func(t *testing.T, fixture apexHistoryFixture, old, replacement string) {
		t.Helper()
		for _, dir := range fixture.shards {
			path := filepath.Join(dir, "plan.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			mutated := strings.Replace(string(data), old, replacement, 1)
			if mutated == string(data) {
				t.Fatalf("plan mutation did not replace %q", old)
			}
			if err := os.WriteFile(path, []byte(mutated), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	setPlanField := func(t *testing.T, fixture apexHistoryFixture, mutate func(map[string]any)) {
		t.Helper()
		for _, dir := range fixture.shards {
			path := filepath.Join(dir, "plan.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var plan map[string]any
			if err := json.Unmarshal(data, &plan); err != nil {
				t.Fatal(err)
			}
			mutate(plan)
			writeJSONFixture(t, path, plan)
		}
	}
	cases := map[string]func(*testing.T, apexHistoryFixture){
		"duplicate terminal": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			data = append(data, []byte(fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q,\"Test\":\"TestHistory000\",\"Elapsed\":0}\n", fixturePackage))...)
			_ = os.WriteFile(path, data, 0o600)
		},
		"missing terminal": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			lines := strings.Split(strings.TrimSpace(string(data)), "\n")
			_ = os.WriteFile(path, []byte(strings.Join(lines[1:], "\n")+"\n"), 0o600)
		},
		"failed terminal": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), `"Action":"pass"`, `"Action":"fail"`, 1)), 0o600)
		},
		"skipped terminal": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), `"Action":"pass"`, `"Action":"skip"`, 1)), 0o600)
		},
		"wrong package": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), fixturePackage, "example.invalid/apextest", 1)), 0o600)
		},
		"negative duration": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), `"Elapsed":1`, `"Elapsed":-1`, 1)), 0o600)
		},
		"nonfinite duration": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "events.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), `"Elapsed":1`, `"Elapsed":NaN`, 1)), 0o600)
		},
		"plan mismatch": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[1], "plan.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), `"historyUsed": false`, `"historyUsed": true`, 1)), 0o600)
		},
		"discovery mismatch": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[1], "discovery.txt")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), "TestHistory278", "TestHistory999", 1)), 0o600)
		},
		"swapped noncanonical discovery": func(t *testing.T, fixture apexHistoryFixture) {
			for _, dir := range fixture.shards {
				path := filepath.Join(dir, "discovery.txt")
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				mutated := strings.Replace(string(data), "TestHistory000\nTestHistory001", "TestHistory001\nTestHistory000", 1)
				if err := os.WriteFile(path, []byte(mutated), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		},
		"invalid historyUsed type": func(t *testing.T, fixture apexHistoryFixture) {
			mutateBothPlans(t, fixture, `"historyUsed": false`, `"historyUsed": "false"`)
		},
		"empty regex": func(t *testing.T, fixture apexHistoryFixture) {
			setPlanField(t, fixture, func(plan map[string]any) {
				plan["shards"].([]any)[0].(map[string]any)["regex"] = ""
			})
		},
		"noncanonical regex": func(t *testing.T, fixture apexHistoryFixture) {
			mutateBothPlans(t, fixture, `TestHistory000|TestHistory001`, `TestHistory001|TestHistory000`)
		},
		"string estimate": func(t *testing.T, fixture apexHistoryFixture) {
			mutateBothPlans(t, fixture, `"estimatedDurationMillis": 0`, `"estimatedDurationMillis": "0"`)
		},
		"extra plan field": func(t *testing.T, fixture apexHistoryFixture) {
			mutateBothPlans(t, fixture, `"historyUsed": false,`, `"historyUsed": false, "unexpected": true,`)
		},
		"invalid summary": func(t *testing.T, fixture apexHistoryFixture) {
			writeJSONFixture(t, filepath.Join(fixture.shards[0], "validation-summary.json"), map[string]any{"valid": false})
		},
		"extra summary field": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[0], "validation-summary.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			mutated := strings.Replace(string(data), `"valid": true`, `"valid": true, "unexpected": true`, 1)
			if err := os.WriteFile(path, []byte(mutated), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"selected union duplicate": func(t *testing.T, fixture apexHistoryFixture) {
			path := filepath.Join(fixture.shards[1], "selected-shard.json")
			data, _ := os.ReadFile(path)
			_ = os.WriteFile(path, []byte(strings.Replace(string(data), "TestHistory140", "TestHistory000", 1)), 0o600)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			fixture := newApexHistoryFixture(t, [2]float64{1, 1})
			mutate(t, fixture)
			out, err := runApexHistoryRefresh(t, fixture)
			if err == nil {
				t.Fatalf("invalid evidence was accepted\n%s", out)
			}
			if _, statErr := os.Stat(fixture.output); !os.IsNotExist(statErr) {
				t.Fatalf("refresh published history on failure: %v", statErr)
			}
		})
	}
}

func TestCIApexDurationHistoryRejectsAggregateOverflow(t *testing.T) {
	// Every individual duration is below MaxInt64 milliseconds, while 279 of
	// them overflow the schema-v1 aggregate. Equal per-test values keep the two
	// shard elapsed totals balanced, isolating the overflow guard.
	fixture := newApexHistoryFixture(t, [2]float64{})
	for _, dir := range fixture.shards {
		selectedData, err := os.ReadFile(filepath.Join(dir, "selected-shard.json"))
		if err != nil {
			t.Fatal(err)
		}
		var selected struct {
			Tests []string `json:"tests"`
		}
		if err := json.Unmarshal(selectedData, &selected); err != nil {
			t.Fatal(err)
		}
		var events strings.Builder
		for _, name := range selected.Tests {
			fmt.Fprintf(&events, "{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q,\"Elapsed\":40000000000000}\n", fixturePackage, name)
		}
		if err := os.WriteFile(filepath.Join(dir, "events.json"), []byte(events.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := runApexHistoryRefresh(t, fixture)
	if err == nil {
		t.Fatalf("aggregate duration overflow was accepted\n%s", out)
	}
	if _, statErr := os.Stat(fixture.output); !os.IsNotExist(statErr) {
		t.Fatalf("overflow refresh published history: %v", statErr)
	}
}

func TestCIApexDurationHistoryAcceptsExactAggregateLimit(t *testing.T) {
	fixture := newApexHistoryFixture(t, [2]float64{})
	const maxInt64 = int64(^uint64(0) >> 1)
	// Keep the large seconds value exactly representable as float64, calculate
	// the generator's millisecond rounding, then fill the small remainder with
	// a second event in each shard.
	seconds := maxInt64/2000 - 10
	baseMillis := int64(math.Floor(float64(seconds)*1000 + 0.5))
	remainder := maxInt64 - 2*baseMillis
	if remainder < 0 || remainder > 100000 {
		t.Fatalf("unexpected exact-boundary fixture remainder %d", remainder)
	}
	extra := [2]int64{remainder / 2, remainder - remainder/2}
	for index, dir := range fixture.shards {
		selectedData, err := os.ReadFile(filepath.Join(dir, "selected-shard.json"))
		if err != nil {
			t.Fatal(err)
		}
		var selected struct {
			Tests []string `json:"tests"`
		}
		if err := json.Unmarshal(selectedData, &selected); err != nil {
			t.Fatal(err)
		}
		var events strings.Builder
		for testIndex, name := range selected.Tests {
			elapsed := "0"
			if testIndex == 0 {
				elapsed = strconv.FormatInt(seconds, 10)
			} else if testIndex == 1 {
				elapsed = strconv.FormatFloat(float64(extra[index])/1000, 'f', 3, 64)
			}
			fmt.Fprintf(&events, "{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q,\"Elapsed\":%s}\n", fixturePackage, name, elapsed)
		}
		if err := os.WriteFile(filepath.Join(dir, "events.json"), []byte(events.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := runApexHistoryRefresh(t, fixture)
	if err != nil {
		t.Fatalf("exact MaxInt64 aggregate was rejected: %v\n%s", err, out)
	}
	data, err := os.ReadFile(fixture.output)
	if err != nil {
		t.Fatal(err)
	}
	var history struct {
		Tests []struct {
			DurationMillis int64 `json:"durationMillis"`
		} `json:"tests"`
	}
	if err := json.Unmarshal(data, &history); err != nil {
		t.Fatal(err)
	}
	var total uint64
	for _, test := range history.Tests {
		total += uint64(test.DurationMillis)
	}
	if total != uint64(maxInt64) {
		t.Fatalf("history duration total = %d, want %d", total, uint64(maxInt64))
	}
}

func TestCIApexDurationHistoryImbalanceGuard(t *testing.T) {
	t.Setenv("GITHUB_EVENT_NAME", "push")
	for _, tc := range []struct {
		name     string
		elapsed  [2]float64
		wantErr  bool
		fallback bool
	}{
		{name: "balanced", elapsed: [2]float64{1, 1}},
		{name: "exact 1.5 median boundary", elapsed: [2]float64{3, 1}},
		{name: "above 1.5 median", elapsed: [2]float64{4, 1}, wantErr: true},
		{name: "above 1.5 median with fallback plan", elapsed: [2]float64{4, 1}, fallback: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newApexHistoryFixtureSpread(t, 64, tc.elapsed, true)
			setPlanHistoryUsed(t, fixture.shards[:], !tc.fallback)
			out, err := runApexHistoryRefresh(t, fixture)
			if (err != nil) != tc.wantErr {
				t.Fatalf("refresh error = %v, wantErr %v\n%s", err, tc.wantErr, out)
			}
		})
	}
}

func durationHistoryRouteFixture(t *testing.T, packageName string, elapsed [2]float64) apexHistoryFixture {
	t.Helper()
	return durationHistoryRouteFixtureCount(t, packageName, elapsed, 2, false)
}

// durationHistoryRouteSpreadFixture models imbalance across many small tests.
func durationHistoryRouteSpreadFixture(t *testing.T, packageName string, elapsed [2]float64) apexHistoryFixture {
	t.Helper()
	return durationHistoryRouteFixtureCount(t, packageName, elapsed, 64, true)
}

func durationHistoryRouteFixtureCount(t *testing.T, packageName string, elapsed [2]float64, count int, spread bool) apexHistoryFixture {
	t.Helper()
	fixture := newApexHistoryFixtureSpread(t, count, elapsed, spread)
	if packageName != fixturePackage {
		for _, dir := range fixture.shards {
			for _, name := range []string{"plan.json", "events.json"} {
				path := filepath.Join(dir, name)
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				data = bytes.ReplaceAll(data, []byte(fixturePackage), []byte(packageName))
				if name == "events.json" {
					data = append(data, []byte(fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q}\n", packageName))...)
				}
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	return fixture
}

func runDurationHistoryRoute(t *testing.T, route, entry string, fixture apexHistoryFixture) (string, error) {
	t.Helper()
	args := []string{"ci-go-test.sh", route + "-history-refresh", fixture.shards[0], fixture.shards[1], fixture.output}
	if entry == "sourced" {
		function := "refresh_sema_history"
		if route == "apex" {
			function = "refresh_apextest_history"
		}
		args = []string{"-c", `source "$1"; "$2" "$3" "$4" "$5"`, "history", "ci-go-test.sh", function, fixture.shards[0], fixture.shards[1], fixture.output}
	}
	out, err := exec.Command("bash", args...).CombinedOutput()
	return string(out), err
}

func TestCIDurationHistoryTimingEventRoutes(t *testing.T) {
	t.Setenv("GITHUB_HEAD_REF", "")
	for _, route := range []string{"sema", "apex"} {
		for _, entry := range []string{"cli", "sourced"} {
			for _, tc := range []struct {
				name, event string
				elapsed     [2]float64
				wantErr     bool
				advisory    bool
			}{
				{name: "balanced PR", event: "pull_request", elapsed: [2]float64{1, 1}},
				{name: "exact boundary PR", event: "pull_request", elapsed: [2]float64{3, 1}},
				{name: "balanced push", event: "push", elapsed: [2]float64{1, 1}},
				{name: "exact boundary push", event: "push", elapsed: [2]float64{3, 1}},
				{name: "noisy PR", event: "pull_request", elapsed: [2]float64{200.69, 33.31}, advisory: true},
				{name: "extreme noise PR", event: "pull_request", elapsed: [2]float64{1000, 0}, advisory: true},
				{name: "noisy push", event: "push", elapsed: [2]float64{200.69, 33.31}, wantErr: true},
				{name: "noisy schedule", event: "schedule", elapsed: [2]float64{200.69, 33.31}, wantErr: true},
				{name: "noisy dispatch", event: "workflow_dispatch", elapsed: [2]float64{200.69, 33.31}, wantErr: true},
				{name: "noisy local", elapsed: [2]float64{200.69, 33.31}, wantErr: true},
				{name: "noisy PR target", event: "pull_request_target", elapsed: [2]float64{200.69, 33.31}, wantErr: true},
			} {
				t.Run(route+"/"+entry+"/"+tc.name, func(t *testing.T) {
					t.Setenv("GITHUB_EVENT_NAME", tc.event)
					packageName := fixturePackage
					if route == "sema" {
						packageName = semaFixturePackage
					}
					fixture := durationHistoryRouteFixture(t, packageName, tc.elapsed)
					if route == "apex" {
						// The Apex gate tolerates one dominant test; use many small ones.
						fixture = durationHistoryRouteSpreadFixture(t, packageName, tc.elapsed)
					}
					// History-planned evidence; fallback plans are covered by
					// TestCIDurationHistoryFallbackPlanTimingAdvisory.
					setPlanHistoryUsed(t, fixture.shards[:], true)
					out, err := runDurationHistoryRoute(t, route, entry, fixture)
					if (err != nil) != tc.wantErr {
						t.Fatalf("refresh error = %v, wantErr %v\n%s", err, tc.wantErr, out)
					}
					if strings.Contains(out, "duration history timing advisory:") != tc.advisory {
						t.Fatalf("timing advisory = %v\n%s", tc.advisory, out)
					}
					if tc.wantErr {
						if _, err := os.Stat(fixture.output); !os.IsNotExist(err) {
							t.Fatalf("rejected refresh left history: %v", err)
						}
						return
					}
					var history struct {
						Package  string `json:"package"`
						Complete bool   `json:"complete"`
						Tests    []struct {
							DurationMillis int64 `json:"durationMillis"`
						} `json:"tests"`
					}
					data, err := os.ReadFile(fixture.output)
					if err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal(data, &history); err != nil || history.Package != packageName || !history.Complete || len(history.Tests) != map[string]int{"sema": 2, "apex": 64}[route] {
						t.Fatalf("invalid refreshed history: %s err=%v", data, err)
					}
					perShard := len(history.Tests) / 2
					for index := 0; index < 2; index++ {
						var total int64
						for _, test := range history.Tests[index*perShard : (index+1)*perShard] {
							total += test.DurationMillis
						}
						// Each spread test rounds to a millisecond.
						if diff := total - int64(math.Round(tc.elapsed[index]*1000)); diff > 40 || diff < -40 {
							t.Fatalf("history lost observed duration: %s", data)
						}
					}
				})
			}
		}
	}
}

func TestCISemaDurationHistoryRejectsMissingPackageTerminal(t *testing.T) {
	fixture := durationHistoryRouteFixture(t, semaFixturePackage, [2]float64{1, 1})
	path := filepath.Join(fixture.shards[0], "events.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	terminal := []byte(fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q}\n", semaFixturePackage))
	if !bytes.HasSuffix(data, terminal) {
		t.Fatal("fixture has no package terminal")
	}
	if err := os.WriteFile(path, bytes.TrimSuffix(data, terminal), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runDurationHistoryRoute(t, "sema", "cli", fixture)
	if err == nil || !strings.Contains(out, "missing package results:") {
		t.Fatalf("missing package terminal accepted: %v\n%s", err, out)
	}
}

func TestCIDurationHistoryPullRequestRejectsInvalidEvidenceRoutes(t *testing.T) {
	t.Setenv("GITHUB_EVENT_NAME", "pull_request")
	for _, route := range []string{"sema", "apex"} {
		for _, entry := range []string{"cli", "sourced"} {
			for _, invalid := range []string{"missing shard", "malformed JSON", "missing terminal", "failed terminal", "invalid duration"} {
				t.Run(route+"/"+entry+"/"+invalid, func(t *testing.T) {
					packageName := fixturePackage
					if route == "sema" {
						packageName = semaFixturePackage
					}
					fixture := durationHistoryRouteFixture(t, packageName, [2]float64{100.69, 33.31})
					path := filepath.Join(fixture.shards[1], "events.json")
					data := []byte("{\n")
					switch invalid {
					case "missing shard":
						fixture.shards[1] = filepath.Join(fixture.root, "absent")
					case "missing terminal":
						data = nil
					case "failed terminal":
						data = []byte(fmt.Sprintf(`{"Action":"fail","Package":%q,"Test":"TestHistory001","Elapsed":33.31}`, packageName))
					case "invalid duration":
						data = []byte(fmt.Sprintf(`{"Action":"pass","Package":%q,"Test":"TestHistory001","Elapsed":-1}`, packageName))
					}
					if err := os.WriteFile(path, data, 0o600); err != nil {
						t.Fatal(err)
					}
					if err := os.MkdirAll(filepath.Dir(fixture.output), 0o700); err != nil {
						t.Fatal(err)
					}
					writeJSONFixture(t, fixture.output, map[string]any{"stale": true})
					out, err := runDurationHistoryRoute(t, route, entry, fixture)
					if err == nil || !strings.Contains(out, "duration history refresh rejected:") {
						t.Fatalf("invalid evidence must remain fatal: %v\n%s", err, out)
					}
					if _, err := os.Stat(fixture.output); !os.IsNotExist(err) {
						t.Fatalf("rejected refresh left stale history: %v", err)
					}
				})
			}
		}
	}
}

func TestCIApexDurationHistoryWorkflowOwnership(t *testing.T) {
	scriptData, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptData)
	for _, want := range []string{
		`if [[ -s "${CI_APEXTEST_HISTORY_PATH:-}" ]]`,
		`planner+=(--history "${CI_APEXTEST_HISTORY_PATH}")`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("planner history input wiring missing %q", want)
		}
	}

	workflowPath := filepath.Join("..", ".github", "workflows", "ci.yml")
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	jobs := workflowJobBlocks(t, workflow)
	matrix := jobs["apextest"]
	input := jobs["history-input"]
	refresh := jobs["history"]
	for _, want := range []string{
		"needs: [history-input, test-binaries-apextest]", "actions/download-artifact@37930b1c2abaa49bbe596cd826c3c89aef350131 # v7.0.0",
		"name: apextest-history-input", "path: /tmp/glade-apextest-duration-history", "CI_APEXTEST_HISTORY_PATH",
	} {
		if !strings.Contains(matrix, want) {
			t.Errorf("matrix history input missing %q", want)
		}
	}
	if strings.Contains(matrix, "apextest-duration-history-v1") || strings.Contains(matrix, "CI_DURATION_HISTORY_CACHE_REF") {
		t.Error("matrix job must not restore duration history independently")
	}
	if strings.Contains(matrix, "actions/cache/save") || strings.Contains(input, "actions/cache/save") {
		t.Error("Apex duration history input and matrix jobs must be read-only")
	}
	for _, want := range []string{
		"actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "apextest-duration-history-v1", "runner.os", "runner.arch", "1.27.5", "hashFiles('go.sum')",
		"CI_APEXTEST_HISTORY_PATH", "CI_DURATION_HISTORY_CACHE_REF", "github.event.pull_request.base.sha", "github.event.before",
		"mkdir -p ci-artifacts/apextest-history-input", "apextest-duration-history.json", "name: apextest-history-input",
		"actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0",
	} {
		if !strings.Contains(input, want) {
			t.Errorf("history input job missing %q", want)
		}
	}
	for _, want := range []string{
		"needs: [gladecli, vm, sema, apextest, lwc-vf]", "needs.apextest.result == 'success'", "actions/download-artifact@37930b1c2abaa49bbe596cd826c3c89aef350131 # v7.0.0", "apex-shard-*", "scripts/ci-go-test.sh apex-history-refresh",
		"actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0", "apextest-duration-history-v1", "github.sha",
	} {
		if !strings.Contains(refresh, want) {
			t.Errorf("single-writer refresh job missing %q", want)
		}
	}
	if strings.Count(workflow, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0") != 29 {
		t.Errorf("cache save count = %d, want existing DAG and history writers plus the Apex retry profile writer", strings.Count(workflow, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"))
	}
	// The two-entry matrices are sema and the two-shard gladecli push layout.
	if strings.Count(workflow, "shard: [0, 1]\n") != 2 || strings.Count(workflow, "shard: [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23]") != 1 {
		t.Error("workflow must contain the twenty-four-shard Apex, two-shard sema and two-shard gladecli matrices")
	}
	if matches, _ := filepath.Glob(filepath.Join("..", "**", "*duration-history*.json")); len(matches) != 0 {
		t.Fatalf("tracked duration history candidates: %v", matches)
	}
}

func TestCIDurationHistoryUsesOneImmutablePredecessorKeyPerRun(t *testing.T) {
	workflowPath := filepath.Join("..", ".github", "workflows", "ci.yml")
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatal(err)
	}
	jobs := workflowJobBlocks(t, string(data))
	for _, name := range []string{"sema", "history-input"} {
		job := jobs[name]
		if !strings.Contains(job, `CI_DURATION_HISTORY_CACHE_REF: ${{ github.event.pull_request.base.sha || github.event.before || github.sha }}`) {
			t.Errorf("%s does not pin duration history to one predecessor commit", name)
		}
		restores := 0
		for _, restore := range workflowStepBlocksText(job) {
			if !strings.HasPrefix(restore, "      - name: Restore ") || !strings.Contains(restore, "duration history") {
				continue
			}
			restores++
			for _, forbidden := range []string{"restore-keys:", "github.run_id", "github.run_attempt", "matrix.shard"} {
				if strings.Contains(restore, forbidden) {
					t.Errorf("%s duration history restore contains race-prone %q", name, forbidden)
				}
			}
			if !strings.Contains(restore, "${{ env.CI_DURATION_HISTORY_CACHE_REF }}") {
				t.Errorf("%s duration history restore does not use the pinned predecessor", name)
			}
		}
		if restores == 0 || (name == "history-input" && restores != 6) {
			t.Fatalf("%s duration history restore steps = %d", name, restores)
		}
	}
}

func TestCIGoCacheReportsMissingDirectoriesAsZero(t *testing.T) {
	readWorkflow := func(name string) string {
		t.Helper()
		workflowPath := filepath.Join("..", ".github", "workflows", name)
		workflow, err := os.ReadFile(workflowPath)
		if err != nil {
			t.Fatalf("read %s: %v", workflowPath, err)
		}
		return string(workflow)
	}
	extractReportScripts := func(workflow string) []string {
		lines := strings.Split(workflow, "\n")
		var scripts []string
		for i, line := range lines {
			if !strings.Contains(line, "- name: Report Go ") {
				continue
			}
			for j := i + 1; j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) != "run: |" {
					continue
				}
				runIndent := len(lines[j]) - len(strings.TrimLeft(lines[j], " "))
				var script strings.Builder
				for k := j + 1; k < len(lines); k++ {
					indent := len(lines[k]) - len(strings.TrimLeft(lines[k], " "))
					if strings.TrimSpace(lines[k]) != "" && indent <= runIndent {
						break
					}
					script.WriteString(strings.TrimPrefix(lines[k], strings.Repeat(" ", runIndent+2)))
					script.WriteByte('\n')
				}
				scripts = append(scripts, script.String())
				break
			}
		}
		return scripts
	}

	for _, workflow := range []struct {
		name string
		text string
		want int
	}{
		{name: "ci.yml", text: readWorkflow("ci.yml"), want: 4},
		{name: "security.yml", text: readWorkflow("security.yml"), want: 4},
		{name: "codeql.yml", text: readWorkflow("codeql.yml"), want: 2},
	} {
		scripts := extractReportScripts(workflow.text)
		if len(scripts) != workflow.want {
			t.Fatalf("%s report scripts = %d, want %d", workflow.name, len(scripts), workflow.want)
		}
		for i, script := range scripts {
			cmd := exec.Command("bash", "--noprofile", "--norc", "-e", "-o", "pipefail", "-c", script)
			cmd.Env = []string{
				"HOME=" + t.TempDir(),
				"MATCHED_KEY=",
				"PATH=" + os.Getenv("PATH"),
			}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s report script %d failed for missing cache directory: %v\n%s", workflow.name, i+1, err, out)
			}
			if !strings.Contains(string(out), "bytes=0") {
				t.Fatalf("%s report script %d output missing bytes=0:\n%s", workflow.name, i+1, out)
			}
		}
	}
}

func TestCIGoCacheOwnership(t *testing.T) {
	readWorkflow := func(name string) string {
		t.Helper()
		workflowPath := filepath.Join("..", ".github", "workflows", name)
		workflow, err := os.ReadFile(workflowPath)
		if err != nil {
			t.Fatalf("read %s: %v", workflowPath, err)
		}
		return string(workflow)
	}

	ciWorkflow := readWorkflow("ci.yml")
	ci := workflowJobBlocks(t, ciWorkflow)["test"]
	security := readWorkflow("security.yml") + readWorkflow("codeql.yml")

	if got := strings.Count(ci, "actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0"); got != 1 {
		t.Fatalf("ci.yml setup-go uses = %d, want 1", got)
	}
	if got := strings.Count(ci, "cache: false"); got != 1 {
		t.Fatalf("ci.yml setup-go cache opt-outs = %d, want 1", got)
	}
	if got := strings.Count(security, "actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0"); got != 3 {
		t.Fatalf("security.yml setup-go uses = %d, want 3", got)
	}
	if got := strings.Count(security, "cache: false"); got != 3 {
		t.Fatalf("security.yml setup-go cache opt-outs = %d, want 3", got)
	}

	if got := strings.Count(ci, "actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"); got != 2 {
		t.Fatalf("ci.yml cache restores = %d, want 2", got)
	}
	if got := strings.Count(ci, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"); got != 2 {
		t.Fatalf("ci.yml cache saves = %d, want 2", got)
	}
	if got := strings.Count(security, "actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"); got != 6 {
		t.Fatalf("security.yml cache restores = %d, want 6", got)
	}
	if got := strings.Count(security, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"); got != 0 {
		t.Fatalf("security.yml cache saves = %d, want 0", got)
	}
	if got := strings.Count(ci, "continue-on-error: true"); got != 4 {
		t.Fatalf("ci.yml non-fatal cache actions = %d, want 4", got)
	}
	if got := strings.Count(security, "continue-on-error: true"); got != 6 {
		t.Fatalf("security.yml non-fatal cache actions = %d, want 6", got)
	}

	for _, workflow := range []struct {
		name string
		text string
	}{
		{name: "ci.yml", text: ci},
		{name: "security.yml", text: security},
	} {
		for _, want := range []string{"path: ~/go/pkg/mod", "path: ~/.cache/go-build", "go-mod-cache-v1", "go-build-cache-v1"} {
			if !strings.Contains(workflow.text, want) {
				t.Errorf("%s missing separate cache marker %q", workflow.name, want)
			}
		}
	}

	fullKeys := func(workflow string) []string {
		var keys []string
		for _, line := range strings.Split(workflow, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "key: ") && strings.Contains(line, "github.sha") {
				keys = append(keys, strings.TrimPrefix(line, "key: "))
			}
		}
		return keys
	}
	assertFullKeys := func(name, workflow, sumExpression string, want int) {
		t.Helper()
		keys := fullKeys(workflow)
		if len(keys) != want {
			t.Errorf("%s full cache keys = %d, want %d", name, len(keys), want)
		}
		for _, key := range keys {
			for _, dimension := range []string{
				"cache-v1", "1.27.5", "runner.os", "runner.arch", sumExpression,
				"github.sha", "github.run_id", "github.run_attempt",
			} {
				if !strings.Contains(key, dimension) {
					t.Errorf("%s full key %q missing dimension %q", name, key, dimension)
				}
			}
			if !strings.Contains(key, "go-mod-") && !strings.Contains(key, "go-build-") {
				t.Errorf("%s full key %q has no cache-class namespace", name, key)
			}
			if !strings.Contains(key, "ci-test") && !strings.Contains(key, "security-") {
				t.Errorf("%s full key %q has no lane namespace", name, key)
			}
		}
	}
	assertFullKeys("ci.yml", ci, "hashFiles('go.sum')", 2)
	assertFullKeys("security.yml", security, "hashFiles('go.sum')", 6)

	for _, want := range []string{
		"key: ${{ steps.restore-go-mod-cache.outputs.cache-primary-key }}",
		"key: ${{ steps.restore-go-build-cache.outputs.cache-primary-key }}",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml save missing matching restore primary key %q", want)
		}
	}
	for _, lane := range []string{"security-govulncheck", "security-codeql", "security-gosec"} {
		if got := strings.Count(security, lane); got != 2 {
			t.Errorf("security.yml lane %q occurrences = %d, want 2 full keys", lane, got)
		}
	}
	if got := strings.Count(security, "ci-test-${{ hashFiles('go.sum') }}-"); got != 6 {
		t.Errorf("security.yml digest-scoped ci-test restore prefixes = %d, want 6", got)
	}
	if got := strings.Count(security, "1.27.5-ci-test-"); got != 12 {
		t.Errorf("security.yml ci-test restore prefixes = %d, want 12", got)
	}

	for _, workflow := range []struct {
		name string
		text string
		want int
	}{
		{name: "ci.yml", text: ci, want: 2},
		{name: "security.yml", text: security, want: 6},
	} {
		if got := strings.Count(workflow.text, "cache-matched-key"); got != workflow.want {
			t.Errorf("%s restored-key reports = %d, want %d", workflow.name, got, workflow.want)
		}
		if got := strings.Count(workflow.text, " bytes=$bytes"); got != workflow.want {
			t.Errorf("%s byte-size reports = %d, want %d", workflow.name, got, workflow.want)
		}
	}

	if strings.Contains(ci, "cache-dependency-path: glade/go.sum") {
		t.Error("ci.yml retains setup-go cache-dependency-path")
	}
	if strings.Contains(security, "cache-dependency-path: go.sum") {
		t.Error("security.yml retains setup-go cache-dependency-path")
	}
	for _, want := range []string{
		"cache: npm",
		"third_party/lwc/package-lock.json",
		"site/package-lock.json",
		"contrib/vscode-glade/package-lock.json",
	} {
		if !strings.Contains(ciWorkflow, want) {
			t.Errorf("ci.yml npm cache block missing %q", want)
		}
	}
}

func TestSecurityWorkflowContract(t *testing.T) {
	workflowPath := filepath.Join("..", ".github", "workflows", "security.yml")
	workflow, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("read %s: %v", workflowPath, err)
	}
	workflowText := string(workflow)
	if problem := securityWorkflowHeaderProblem(workflowText); problem != "" {
		t.Errorf("security.yml header contract: %s", problem)
	}
	jobs := workflowJobBlocks(t, workflowText)

	wantJobs := []string{"codeql", "codeql-fast", "codeql-scope", "dependency-review", "gosec", "govulncheck", "npm-audit", "scorecard"}
	gotJobs := make([]string, 0, len(jobs))
	for name := range jobs {
		gotJobs = append(gotJobs, name)
	}
	sort.Strings(gotJobs)
	if strings.Join(gotJobs, ",") != strings.Join(wantJobs, ",") {
		t.Fatalf("security.yml jobs = %v, want %v", gotJobs, wantJobs)
	}
	for _, jobName := range wantJobs {
		if jobName == "codeql" || jobName == "codeql-fast" {
			continue
		}
		for _, marker := range []string{"runs-on: ubuntu-24.04", "uses: actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3"} {
			if !strings.Contains(jobs[jobName], marker) {
				t.Errorf("%s job missing preserved marker %q", jobName, marker)
			}
		}
	}

	const gosecPin = "securego/gosec@5eb1d104ef85ff2c905c877eb600e8c1dee33a22 # v2.30.0"
	if count := strings.Count(workflowText, gosecPin); count != 1 {
		t.Fatalf("security.yml exact gosec pin count = %d, want 1", count)
	}
	if strings.Contains(workflowText, "securego/gosec@v2") {
		t.Fatal("security.yml must not use the moving securego/gosec@v2 tag")
	}

	const scorecardPin = "ossf/scorecard-action@23f22cd43608bae7a1f1fa2603d7314dee9538a5 # v2.6.0"
	if count := strings.Count(workflowText, scorecardPin); count != 1 {
		t.Fatalf("security.yml exact Scorecard pin count = %d, want 1", count)
	}
	if strings.Contains(workflowText, "ossf/scorecard-action@v2") {
		t.Fatal("security.yml must not use the moving ossf/scorecard-action@v2 tag")
	}

	codeql := workflowJobBlocks(t, readWorkflowFile(t, "codeql.yml"))["codeql"]
	for _, want := range []string{
		"name: CodeQL (${{ inputs.profile }})",
		"timeout-minutes: 15",
		"languages: go",
		"config: |",
		"- uses: security-extended",
		"- go/allocation-size-overflow",
		"build-mode: manual",
		`run: go build -o "${RUNNER_TEMP}/glade-codeql" ./cmd/glade`,
		"github/codeql-action/init@819595899d1cfe1cc8699600736abce75d59edb3 # v4.39.6",
		"github/codeql-action/upload-sarif@819595899d1cfe1cc8699600736abce75d59edb3 # v4.39.6",
	} {
		if !strings.Contains(codeql, want) {
			t.Errorf("codeql job missing %q", want)
		}
	}
	fullBranchWaivers := []string{
		"go/allocation-size-overflow",
		"go/incomplete-hostname-regexp",
		"go/regex/missing-regexp-anchor",
		"go/reflected-xss",
		"go/weak-sensitive-data-hashing",
		"go/bad-redirect-check",
		"go/incorrect-integer-conversion",
		"go/uncontrolled-allocation-size",
		"go/unsafe-quoting",
		"go/unvalidated-url-redirection",
		"go/cookie-httponly-not-set",
		"go/cookie-secure-not-set",
	}
	prWaivers := []string{
		"go/incomplete-hostname-regexp",
		"go/regex/missing-regexp-anchor",
		"go/weak-sensitive-data-hashing",
		"go/allocation-size-overflow",
		"go/incorrect-integer-conversion",
		"go/cookie-httponly-not-set",
		"go/cookie-secure-not-set",
	}
	const initPin = "uses: github/codeql-action/init@819595899d1cfe1cc8699600736abce75d59edb3 # v4.39.6"
	if count := strings.Count(codeql, initPin); count != 2 {
		t.Fatalf("codeql init step count = %d, want 2", count)
	}
	prInit := workflowStepBlockText(codeql, "      - name: Initialize pull request CodeQL")
	for _, want := range []string{
		"if: inputs.profile == 'fast'",
		initPin,
		"- go/allocation-size-overflow",
		"- go/incorrect-integer-conversion",
	} {
		if !strings.Contains(prInit, want) {
			t.Errorf("pull-request CodeQL init step missing %q", want)
		}
	}
	for _, query := range prWaivers {
		if !strings.Contains(prInit, "- "+query) {
			t.Errorf("pull-request CodeQL init step does not exclude %q", query)
		}
	}
	for _, init := range []string{prInit, workflowStepBlock(t, codeql, "name: Initialize full-branch CodeQL")} {
		if !strings.Contains(init, "db-location: ${{ runner.temp }}/codeql_databases") {
			t.Error("CodeQL init must use the archived database location")
		}
	}
	fullInit := workflowStepBlockText(codeql, "      - name: Initialize full-branch CodeQL")
	for _, want := range []string{
		"if: inputs.profile == 'full'",
		initPin,
		"id:",
		"- go/allocation-size-overflow",
	} {
		if !strings.Contains(fullInit, want) {
			t.Errorf("full-branch CodeQL init step missing %q", want)
		}
	}
	if strings.Contains(fullInit, "disable-default-queries:") {
		t.Error("full-branch CodeQL init step must retain the default query suite")
	}
	if strings.Contains(fullInit, "tools:") {
		t.Error("full-branch CodeQL init step must use the action's default bundle")
	}
	for _, query := range fullBranchWaivers {
		if !strings.Contains(fullInit, "- "+query) {
			t.Errorf("full-branch CodeQL init step does not exclude %q", query)
		}
	}
	if strings.Contains(fullInit, "go/request-forgery") {
		t.Error("full-branch CodeQL init step must retain the proven request-forgery query")
	}
	for _, unwanted := range []string{"threads:", "CODEQL_ACTION_EXTRA_OPTIONS", "--tuple-counting", "codeql-evaluator", "codeql-resources"} {
		if strings.Contains(codeql, unwanted) {
			t.Errorf("unsupported workflow tuning %q", unwanted)
		}
	}
	analyze := workflowStepBlock(t, codeql, "name: Analyze CodeQL")
	for _, want := range []string{"timeout-minutes: 6", "python3 scripts/ci-codeql.py analyze"} {
		if !strings.Contains(analyze, want) {
			t.Errorf("bounded analysis omits %q", want)
		}
	}
	if strings.Contains(codeql, "\n    continue-on-error:") || strings.Contains(analyze, "continue-on-error:") {
		t.Error("analysis errors must fail; only actual process timeouts may warn")
	}
	upload := workflowStepBlock(t, codeql, "name: Upload failed CodeQL logs")
	for _, want := range []string{"if: failure() || steps.analyze.outputs.completed == 'false'", "name: codeql-logs-${{ inputs.profile }}", "${{ runner.temp }}/codeql_databases/go/log/", "retention-days: 7"} {
		if !strings.Contains(upload, want) {
			t.Errorf("CodeQL logs omit %q", want)
		}
	}
	assertCodeQLProfileWaivers(t, prInit, prWaivers)
	assertCodeQLProfileWaivers(t, fullInit, fullBranchWaivers)
	// The completed full-profile scan in run 38072152005 resolved these 27
	// queries. Its two isolated queries and the two cookie queries that never
	// finished in run 39616762308 are the only other waivers.
	fullProfileQueries := []string{
		"go/request-forgery",
		"go/html-template-escaping-bypass-xss",
		"go/weak-crypto-key",
		"go/path-injection",
		"go/zipslip",
		"go/unsafe-unzip-symlink",
		"go/stack-trace-exposure",
		"go/xml/xpath-injection",
		"go/insecure-randomness",
		"go/insecure-hostkeycallback",
		"go/disabled-certificate-check",
		"go/constant-oauth2-state",
		"go/missing-jwt-signature-check",
		"go/clear-text-logging",
		"go/cookie-httponly-not-set",
		"go/sql-injection",
		"go/command-injection",
		"go/insecure-tls",
		"go/weak-cryptographic-algorithm",
		"go/cookie-secure-not-set",
		"go/email-injection",
		"go/suspicious-character-in-regex",
		"go/incomplete-url-scheme-check",
		"go/log-injection",
		"go/diagnostics/extraction-errors",
		"go/diagnostics/successfully-extracted-files",
		"go/summary/lines-of-code",
		"go/unsafe-quoting",
		"go/unvalidated-url-redirection",
	}
	retained := 0
	for _, query := range fullProfileQueries {
		if !strings.Contains(fullInit, "- "+query+"\n") {
			retained++
		}
	}
	if retained != 25 {
		t.Errorf("full CodeQL profile retains %d observed queries, want 25", retained)
	}
	for _, query := range []string{"go/unsafe-quoting", "go/unvalidated-url-redirection"} {
		if strings.Contains(prInit, query) {
			t.Errorf("fast CodeQL profile must retain %s", query)
		}
	}
	for _, unwanted := range []string{"strategy:", "matrix:", "needs:", "if: always()"} {
		if strings.Contains(codeql, unwanted) {
			t.Errorf("CodeQL job must run one required scan, found %q", unwanted)
		}
	}
	if strings.Contains(codeql, "queries: +security-extended") {
		t.Error("codeql job must use inline config so the pathological allocation-size query can be filtered")
	}
	if strings.Contains(codeql, "github/codeql-action/autobuild@") {
		t.Error("codeql job must not use autobuild")
	}

	for _, jobName := range []string{"govulncheck", "codeql", "gosec"} {
		job := jobs[jobName]
		if jobName == "codeql" {
			job = codeql
		}
		setupGo := workflowStepBlock(t, job, "uses: actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0")
		if !strings.Contains(setupGo, "cache: false") {
			t.Errorf("%s setup-go step missing cache: false", jobName)
		}
		if strings.Contains(setupGo, "cache-dependency-path:") {
			t.Errorf("%s setup-go step retains cache-dependency-path", jobName)
		}
	}
	if count := strings.Count(workflowText+codeql, "uses: actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0"); count != 3 {
		t.Errorf("security.yml setup-go step count = %d, want 3", count)
	}
	if strings.Contains(workflowText, "cache-dependency-path:") {
		t.Error("security.yml must not retain cache-dependency-path")
	}
	coverageMarkers := map[string][]string{
		"govulncheck":       {"go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./... # v1.6.0"},
		"codeql":            {"uses: ./.github/workflows/codeql.yml", "profile: full", "actions: read", "contents: read", "security-events: write"},
		"gosec":             {"actions: read", "contents: read", "security-events: write", gosecPin, "args: -no-fail -fmt sarif -out gosec.sarif ./...", "github/codeql-action/upload-sarif@819595899d1cfe1cc8699600736abce75d59edb3 # v4.39.6", "sarif_file: gosec.sarif"},
		"npm-audit":         {"actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0", `node-version: "22"`, "npm audit --omit=dev --audit-level=high", "working-directory: third_party/lwc", "working-directory: contrib/vscode-glade"},
		"dependency-review": {"if: github.event_name == 'pull_request'", "contents: read", "actions/dependency-review-action@bbc44d14a204704ccc493733616cd1e93a0321ec # v5.0.1", "fail-on-severity: high"},
		"scorecard":         {"actions: read", "contents: read", "id-token: write", "security-events: write", scorecardPin, "results_file: scorecard.sarif", "results_format: sarif", "publish_results: true", "github/codeql-action/upload-sarif@819595899d1cfe1cc8699600736abce75d59edb3 # v4.39.6", "sarif_file: scorecard.sarif"},
	}
	for jobName, markers := range coverageMarkers {
		for _, marker := range markers {
			if !strings.Contains(jobs[jobName], marker) {
				t.Errorf("%s job missing preserved marker %q", jobName, marker)
			}
		}
	}
}

func assertCodeQLProfileWaivers(t *testing.T, init string, waivers []string) {
	t.Helper()
	if strings.Count(init, "- exclude:") != 1 || strings.Contains(init, "- include:") {
		t.Fatal("CodeQL profile must use one explicit exclusion filter")
	}
	wantExcluded := make(map[string]bool)
	for _, id := range waivers {
		wantExcluded[id] = true
	}
	excluded := make(map[string]bool)
	for _, line := range strings.Split(init, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "- go/") {
			excluded[strings.TrimPrefix(line, "- ")] = true
		}
	}
	if !reflect.DeepEqual(excluded, wantExcluded) {
		t.Fatalf("CodeQL profile exclusions = %v, want %v", excluded, wantExcluded)
	}
}

func TestSecurityWorkflowHeaderRejectsNestedPermissionAndTriggerMutations(t *testing.T) {
	workflowPath := filepath.Join("..", ".github", "workflows", "security.yml")
	workflow, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("read %s: %v", workflowPath, err)
	}
	workflowText := string(workflow)
	mutations := map[string]string{
		"job permission substitute": strings.Replace(workflowText, "\npermissions:\n  contents: read\n\nconcurrency:\n", "\nconcurrency:\n", 1),
		"changed trigger":           strings.Replace(workflowText, "  pull_request:\n", "  pull_request_target:\n", 1),
	}
	for name, mutated := range mutations {
		t.Run(name, func(t *testing.T) {
			if mutated == workflowText {
				t.Fatal("test fixture did not mutate workflow header")
			}
			if !strings.Contains(mutated, "contents: read") {
				t.Fatal("test mutation unexpectedly removed all job-level contents permissions")
			}
			if problem := securityWorkflowHeaderProblem(mutated); problem == "" {
				t.Fatal("header contract accepted invalid top-level workflow structure")
			}
		})
	}
}

func securityWorkflowHeaderProblem(workflow string) string {
	header, _, found := strings.Cut(workflow, "\njobs:\n")
	if !found {
		return "missing top-level jobs boundary"
	}
	blocks, problem := workflowTopLevelBlocks(header)
	if problem != "" {
		return problem
	}
	if len(blocks) != 4 {
		return fmt.Sprintf("top-level header block count = %d, want 4", len(blocks))
	}
	wantBlocks := map[string]string{
		"name": "name: Security",
		"on": `on:
  pull_request:
  push:
    branches:
      - main
    tags:
      - "v*"
  schedule:
    - cron: "17 9 * * 1"
  workflow_dispatch:`,
		"permissions": `permissions:
  contents: read`,
		"concurrency": `concurrency:
  group: security-${{ github.event.pull_request.number || github.run_id }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}`,
	}
	for name, want := range wantBlocks {
		got, ok := blocks[name]
		if !ok {
			return fmt.Sprintf("missing top-level %s block", name)
		}
		if got != want {
			return fmt.Sprintf("top-level %s block does not match required structure", name)
		}
	}
	return ""
}

func workflowTopLevelBlocks(header string) (map[string]string, string) {
	lines := strings.Split(header, "\n")
	blocks := make(map[string]string)
	for i := 0; i < len(lines); {
		if lines[i] == "" {
			i++
			continue
		}
		if strings.HasPrefix(lines[i], " ") {
			return nil, fmt.Sprintf("unexpected indented header line %q", lines[i])
		}
		name, _, ok := strings.Cut(lines[i], ":")
		if !ok || name == "" {
			return nil, fmt.Sprintf("invalid top-level header line %q", lines[i])
		}
		start := i
		i++
		for i < len(lines) && (lines[i] == "" || strings.HasPrefix(lines[i], " ")) {
			i++
		}
		if _, duplicate := blocks[name]; duplicate {
			return nil, fmt.Sprintf("duplicate top-level %s block", name)
		}
		blocks[name] = strings.TrimSpace(strings.Join(lines[start:i], "\n"))
	}
	return blocks, ""
}

func workflowJobBlocks(t *testing.T, workflow string) map[string]string {
	t.Helper()
	lines := strings.Split(workflow, "\n")
	jobsLine := -1
	for i, line := range lines {
		if line == "jobs:" {
			jobsLine = i
			break
		}
	}
	if jobsLine < 0 {
		t.Fatal("security.yml missing top-level jobs block")
	}

	blocks := make(map[string]string)
	for i := jobsLine + 1; i < len(lines); {
		line := lines[i]
		if line == "" || strings.HasPrefix(line, "  ") {
			if len(line) >= 3 && strings.HasPrefix(line, "  ") && line[2] != ' ' && strings.HasSuffix(line, ":") {
				name := strings.TrimSuffix(strings.TrimSpace(line), ":")
				start := i
				i++
				for i < len(lines) && (lines[i] == "" || strings.HasPrefix(lines[i], "    ")) {
					i++
				}
				blocks[name] = strings.Join(lines[start:i], "\n")
				continue
			}
			i++
			continue
		}
		break
	}
	return blocks
}

func workflowStepBlock(t *testing.T, jobBlock, marker string) string {
	t.Helper()
	lines := strings.Split(jobBlock, "\n")
	for i, line := range lines {
		if !strings.Contains(line, marker) {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		start := i
		for start > 0 {
			previous := lines[start-1]
			previousIndent := len(previous) - len(strings.TrimLeft(previous, " "))
			if strings.HasPrefix(strings.TrimSpace(previous), "- ") && previousIndent == indent {
				start--
				break
			}
			if previousIndent < indent {
				break
			}
			start--
		}
		end := i + 1
		for end < len(lines) {
			next := lines[end]
			nextIndent := len(next) - len(strings.TrimLeft(next, " "))
			if strings.HasPrefix(strings.TrimSpace(next), "- ") && nextIndent <= indent {
				break
			}
			end++
		}
		return strings.Join(lines[start:end], "\n")
	}
	t.Fatalf("job block missing step marker %q", marker)
	return ""
}

func readCIWorkflow(t *testing.T) (string, map[string]string) {
	t.Helper()
	path := filepath.Join("..", ".github", "workflows", "ci.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	workflow := string(data)
	return workflow, workflowJobBlocks(t, workflow)
}

func readWorkflowFile(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("..", ".github", "workflows", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func workflowStepBlocksText(job string) []string {
	var steps []string
	for searchAt := 0; searchAt < len(job); {
		relativeStart := strings.Index(job[searchAt:], "\n      - ")
		if relativeStart < 0 {
			break
		}
		start := searchAt + relativeStart + 1
		end := len(job)
		if relativeEnd := strings.Index(job[start+1:], "\n      - "); relativeEnd >= 0 {
			end = start + 1 + relativeEnd
		}
		steps = append(steps, job[start:end])
		searchAt = end
	}
	return steps
}

func prWorkflowConcurrencyProblem(workflow, group string) string {
	header, _, found := strings.Cut(workflow, "\njobs:\n")
	if !found {
		return "missing top-level jobs boundary"
	}
	blocks, problem := workflowTopLevelBlocks(header)
	if problem != "" {
		return problem
	}
	want := fmt.Sprintf(`concurrency:
  group: %s-${{ github.event.pull_request.number || github.run_id }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}`, group)
	if blocks["concurrency"] != want {
		return "top-level concurrency block does not match required structure"
	}
	return ""
}

func ciRequiredAggregateProblem(workflow string) string {
	jobs := workflowJobBlocks(&testing.T{}, workflow)
	job, ok := jobs["required-ci"]
	if !ok || strings.Count(workflow, "\n  required-ci:\n") != 1 {
		return "missing single required-ci job"
	}
	wantNeeds := `    needs:
      - tree-reuse-gate
      - reused-tree-ci
      - workflow-lint
      - pr-tests
      - pr-authority-union
      - pr-guards
      - early-guards
      - pr-select
      - pr-browser-evidence
      - pr-browser-full
      - site
      - test-binaries
      - test-binaries-apextest
      - vet
      - apextest
      - history
      - gladecli
      - vm
      - node-integration
      - nested-sources
      - sema
      - server-and-playground
      - server-process-builder
      - test
      - lwc-vf
      - smoke-runtime
      - smoke-distribution
      - leak-scan`
	needsStart := strings.Index(job, "    needs:\n")
	if needsStart < 0 {
		return "required-ci missing needs block"
	}
	needsLines := strings.Split(job[needsStart:], "\n")
	needsEnd := len(needsLines)
	for i, line := range needsLines[1:] {
		if strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "     ") {
			needsEnd = i + 1
			break
		}
	}
	if got := strings.Join(needsLines[:needsEnd], "\n"); got != wantNeeds {
		return "required-ci needs do not exactly match required jobs"
	}
	for _, forbidden := range []struct {
		name   string
		marker string
	}{
		{name: "job continue-on-error", marker: "\n    continue-on-error:"},
		{name: "step continue-on-error", marker: "\n        continue-on-error:"},
	} {
		if strings.Contains(job, forbidden.marker) {
			return "required-ci must not define " + forbidden.name
		}
	}
	if strings.Count(job, "\n        if:") != 2 || strings.Count(job, "\n        if: ${{ always() }}") != 2 {
		return "required-ci only permits always conditions on aggregate and upload steps"
	}
	checks := []struct {
		name string
		want string
	}{
		{name: "name", want: "    name: Required CI"},
		{name: "needs", want: wantNeeds},
		{name: "cancellation condition", want: "    if: ${{ !cancelled() }}"},
		{name: "runner", want: "    runs-on: ubuntu-24.04"},
		{name: "timeout", want: "    timeout-minutes: 5"},
		{name: "needs JSON environment", want: `          REQUIRED_RESULTS: ${{ toJSON(needs) }}`},
		{name: "reuse selection", want: `if [[ "$event" == push && "${TREE_REUSE:-}" == true ]]; then`},
		{name: "reuse required jobs", want: `["tree-reuse-gate", "reused-tree-ci", "leak-scan", "history", "test"]`},
		{name: "fail-closed predicate", want: `select(.value.result != "success")`},
		{name: "PR result selection", want: `(.key == "workflow-lint" or .key == "pr-tests" or .key == "pr-authority-union" or .key == "pr-guards" or .key == "early-guards" or .key == "vet" or .key == "leak-scan" or .key == "site")`},
		{name: "full result selection", want: `(.key != "pr-tests" and .key != "pr-authority-union" and .key != "pr-guards" and .key != "pr-select")`},
		{name: "failure exit", want: "            exit 1"},
	}
	for _, check := range checks {
		if strings.Count(job, check.want) != 1 {
			return fmt.Sprintf("required-ci %s marker count = %d, want 1", check.name, strings.Count(job, check.want))
		}
	}
	requireStep := workflowStepBlockText(job, "      - name: Require all CI jobs")
	if strings.Count(requireStep, "        if: ${{ always() }}") != 1 {
		return "required-ci aggregate step must run after prior failures"
	}
	if strings.Count(job, "      - name: Require all CI jobs") != 1 {
		return "required-ci must define exactly one aggregate step"
	}
	return ""
}

func requiredAggregateShell(t *testing.T, job string) string {
	t.Helper()
	marker := "        run: |\n"
	step := workflowStepBlockText(job, "      - name: Require all CI jobs")
	if step == "" {
		step = job
	}
	_, script, found := strings.Cut(step, marker)
	if !found {
		t.Fatal("required-ci missing shell run block")
	}
	var lines []string
	for _, line := range strings.Split(script, "\n") {
		if line == "" {
			lines = append(lines, "")
			continue
		}
		if !strings.HasPrefix(line, "          ") {
			break
		}
		lines = append(lines, strings.TrimPrefix(line, "          "))
	}
	return strings.Join(lines, "\n")
}

func TestCIWorkflowConcurrencyContract(t *testing.T) {
	for _, name := range []string{"ci", "browser", "security", "vscode-glade"} {
		workflow := readWorkflowFile(t, name+".yml")
		if problem := prWorkflowConcurrencyProblem(workflow, name); problem != "" {
			t.Errorf("%s.yml: %s", name, problem)
		}
	}
}

func TestNonPRWorkflowsRemainNonCancelling(t *testing.T) {
	race := readWorkflowFile(t, "race.yml")
	wantRace := `concurrency:
  group: race-${{ github.run_id }}
  cancel-in-progress: false`
	if !strings.Contains(race, wantRace) {
		t.Fatal("race.yml must retain non-cancelling run-ID concurrency")
	}
	release := readWorkflowFile(t, "release.yml")
	if strings.Contains(release, "\nconcurrency:") || strings.Contains(release, "cancel-in-progress:") {
		t.Fatal("release.yml must remain non-cancelling")
	}
}

func TestCIWorkflowDoesNotDuplicatePullRequestBranchPushes(t *testing.T) {
	workflow, _ := readCIWorkflow(t)
	if !strings.Contains(workflow, "  push:\n    branches:\n      - main\n  pull_request:") {
		t.Fatal("CI must run branch pushes only on main and use pull_request for feature branches")
	}
	if strings.Contains(workflow, `      - "**"`) {
		t.Fatal("CI feature-branch push trigger duplicates pull_request checks")
	}
}

func TestCISemaShardWorkflowContract(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	if !strings.Contains(workflow, "  schedule:\n    - cron: '17 9 * * 1'") {
		t.Fatal("CI workflow is missing the weekly sema full-oracle schedule")
	}
	sema := jobs["sema"]
	for _, marker := range []string{
		"fail-fast: false",
		"shard: [0, 1]",
		`scripts/ci-go-test.sh sema-shard "${{ matrix.shard }}"`,
		"name: sema-shard-${{ matrix.shard }}",
	} {
		if !strings.Contains(sema, marker) {
			t.Errorf("sema matrix contract missing %q", marker)
		}
	}
	for _, name := range []string{"history", "sema-full", "sema-equivalence"} {
		if _, ok := jobs[name]; !ok {
			t.Errorf("CI workflow is missing %s job", name)
		}
	}
	for _, tc := range []struct {
		name string
		job  string
		want []string
	}{
		{name: "full", job: jobs["sema-full"], want: []string{
			"GOMODCACHE: /tmp/go-mod-ci-sema-full",
			"GOCACHE: /tmp/go-build-ci-sema-full",
		}},
	} {
		t.Run(tc.name+" cache paths", func(t *testing.T) {
			if strings.Contains(tc.job, "runner.temp") {
				t.Fatal("job-level env uses unavailable runner context")
			}
			for _, marker := range tc.want {
				if strings.Count(tc.job, marker) != 1 {
					t.Errorf("cache path marker %q count = %d, want 1", marker, strings.Count(tc.job, marker))
				}
			}
		})
	}
	// The sema shards run the shared prebuilt binary. They read the caches the
	// remaining-go lane publishes and never own an isolated writable cache.
	for _, forbidden := range []string{"GOMODCACHE:", "GOCACHE:", "actions/cache@", "actions/cache/save@"} {
		if strings.Contains(sema, forbidden) {
			t.Errorf("sema matrix owns a writable Go cache via %q", forbidden)
		}
	}
	if strings.Count(sema, "actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0") != 3 {
		t.Errorf("sema matrix cache restores = %d, want duration history plus module and build", strings.Count(sema, "actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"))
	}
	if strings.Contains(jobs["required-ci"], "sema-full") || strings.Contains(jobs["required-ci"], "sema-equivalence") || strings.Contains(jobs["required-ci"], "required-scheduled-ci") {
		t.Fatal("normal Required CI depends on a scheduled-only job")
	}
	scheduled := jobs["required-scheduled-ci"]
	for _, marker := range []string{
		"name: Required Scheduled CI",
		"      - required-ci",
		"      - sema-full",
		"      - sema-equivalence",
		"if: ${{ always() && github.event_name == 'schedule' }}",
		`select(.value.result != "success")`,
	} {
		if !strings.Contains(scheduled, marker) {
			t.Errorf("scheduled aggregate contract missing %q", marker)
		}
	}
	if strings.Contains(scheduled, "continue-on-error:") {
		t.Fatal("scheduled aggregate is allowed to continue on error")
	}
}

type browserEvidenceFile struct {
	name    string
	command string
}

func browserEvidenceFiles() []browserEvidenceFile {
	return []browserEvidenceFile{
		{name: "npm-ci-third-party-lwc.log", command: `printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/npm-ci-third-party-lwc.log"`},
		{name: "npm-ci-lwcruntime.log", command: `printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/npm-ci-lwcruntime.log"`},
		{name: "playwright-install.log", command: `printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/playwright-install.log"`},
		{name: "node-test.log", command: `printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/node-test.log"`},
		{name: "go-test.json", command: `printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/go-test.json"`},
		{name: "resource-usage.txt", command: `printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/resource-usage.txt"`},
		{name: "validation-summary.json", command: `printf '{"scope":"pending"}\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/validation-summary.json"`},
	}
}

func browserWorkflowProblem(workflow string) string {
	required := []string{
		"name: Browser",
		"permissions:\n  contents: read",
		"  workflow_call:",
		"  push:\n    branches: [main]\n    tags: ['v*']",
		"  schedule:\n    - cron: '17 11 * * *'",
		"  workflow_dispatch:",
		"jobs:\n  browser:",
		"name: Browser",
		"runs-on: ubuntu-24.04",
		"timeout-minutes: 30",
		"GOMAXPROCS: \"2\"",
		"GLADE_LWC_BROWSER: \"1\"",
		"PLAYWRIGHT_BROWSERS_PATH: /home/runner/.cache/ms-playwright",
		"uses: actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3",
		"fetch-depth: 0",
		"persist-credentials: false",
		"path: source",
		"working-directory: source",
		"github.event.pull_request.base.sha",
		"github.event.pull_request.head.sha",
		`changed_paths_file=$(mktemp "$RUNNER_TEMP/browser-changed-paths.XXXXXX")`,
		`trap 'rm -f "$changed_paths_file"' EXIT`,
		`if ! git diff --name-only -z --no-renames --diff-filter=ACDMRTUXB "$BASE_SHA" "$HEAD_SHA" >"$changed_paths_file"; then`,
		`while IFS= read -r -d '' changed_path; do`,
		`done <"$changed_paths_file"`,
		`if [[ -z "$BASE_SHA" || -z "$HEAD_SHA" ]]; then
              echo "pull request base/head SHA is missing" >&2
              exit 1`,
		`echo "git diff failed for $BASE_SHA..$HEAD_SHA" >&2
              exit 1`,
		"exit 1",
		"*.go",
		"go.mod|go.sum",
		"lwcruntime/**",
		"third_party/lwc/**",
		"testdata/local-tests/lwc-shell/**",
		"testdata/local-tests/lightning-out-vf/**",
		".github/workflows/browser.yml",
		"github.event_name != 'pull_request'",
		"run_expensive=$UNCONDITIONAL",
		"uses: actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0",
		"go-version: \"1.27.5\"",
		"cache: false",
		"uses: actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0",
		"node-version: \"22\"",
		"third_party/lwc/package-lock.json",
		"lwcruntime/package-lock.json",
		`npm ci --prefix third_party/lwc 2>&1 | tee "$GITHUB_WORKSPACE/ci-artifacts/browser/npm-ci-third-party-lwc.log"`,
		`npm ci --prefix lwcruntime 2>&1 | tee "$GITHUB_WORKSPACE/ci-artifacts/browser/npm-ci-lwcruntime.log"`,
		`./lwcruntime/node_modules/.bin/playwright install chromium 2>&1 | tee "$GITHUB_WORKSPACE/ci-artifacts/browser/playwright-install.log"`,
		`printf '{"scope":"%s"}\n' "$run_expensive" >"$GITHUB_WORKSPACE/ci-artifacts/browser/validation-summary.json"`,
		"timeout-minutes: 10",
		"uses: actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0",
		"uses: actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0",
		"go-mod-ci-browser",
		"go-build-ci-browser",
		"playwright-browser",
		"ci-test-${{ hashFiles('source/go.sum') }}-",
		"${{ runner.os }}-${{ runner.arch }}",
		"${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}",
		"continue-on-error: true",
		"set -o pipefail",
		"REAL_NPM=$(command -v npm)",
		`: >"$BROWSER_NODE_TEST_LOG"`,
		`cat >"$RUNNER_TEMP/browser-bin/npm" <<'WRAPPER'`,
		"<<'WRAPPER'\n          #!/usr/bin/env bash\n          set -o pipefail",
		`"$REAL_NPM" "$@" 2>&1 | tee -a "$BROWSER_NODE_TEST_LOG"`,
		`npm_pipeline_status=("${PIPESTATUS[@]}")`,
		`npm_rc=${npm_pipeline_status[0]}`,
		`npm_tee_rc=${npm_pipeline_status[1]}`,
		`if (( npm_rc != 0 )); then`,
		`if (( npm_tee_rc != 0 )); then`,
		`exit "$npm_rc"`,
		`exit "$npm_tee_rc"`,
		`export PATH="$RUNNER_TEMP/browser-bin:$PATH"`,
		`/usr/bin/time -v -o "$GITHUB_WORKSPACE/ci-artifacts/browser/resource-usage.txt"`,
		"go test -json -vet=off -p=1 -count=1 -timeout=25m -trimpath",
		"-run '^(TestBrowserRuntimeSuite|TestGeneratedPhase3BaseComponentsRunInBrowser|TestLWCAPI67RegistrationRunsInBrowser|TestLWCAPI68RegistrationRunsInBrowser|TestL08SalesforceConformance)$'",
		"./internal/lwcruntime ./internal/lwcbrowser ./internal/server",
		`tee "$GITHUB_WORKSPACE/ci-artifacts/browser/go-test.json"`,
		"PIPESTATUS[@]",
		"native_rc",
		"pipeline_rc",
		"validation-summary.json",
		`artifact_dir = Path(os.environ["GITHUB_WORKSPACE"]) / "ci-artifacts" / "browser"`,
		`node_events_path = artifact_dir / "node-test.log"`,
		"TestBrowserRuntimeSuite",
		"TestGeneratedPhase3BaseComponentsRunInBrowser",
		"TestLWCAPI67RegistrationRunsInBrowser",
		"TestLWCAPI68RegistrationRunsInBrowser",
		`action in {"pass", "fail", "skip"}`,
		`if action == "skip":`,
		`elif actions[0] != "pass":`,
		"Go test stream reported skip events",
		"duplicate terminal",
		"missing terminal",
		"unexpected top-level terminal",
		`if node_skips:`,
		`node_skips = re.findall(r"(?im)^[ \t]*(?:ok|not ok)[ \t]+[0-9]+\b.*(?<!\\)#[ \t]*SKIP\b.*$", node_text)`,
		`Node TAP reported numbered skip points`,
		`node_failures = re.findall(r"(?im)^[ \t]*not ok[ \t]+[0-9]+\b.*$", node_text)`,
		`if node_failures:`,
		`Node TAP reported numbered failing points`,
		`Node TAP reported cannot-launch text`,
		`if "cannot launch chromium" in node_text.lower():`,
		`for field in ("tests", "pass", "fail", "skipped"):`,
		`tap["tests"] <= 0`,
		`tap["pass"] != tap["tests"]`,
		`tap["fail"] != 0`,
		`tap["skipped"] != 0`,
		"if (( native_rc != 0 ))",
		"if (( pipeline_rc != 0 ))",
		"if (( validator_rc != 0 ))",
		"if: always()",
		"uses: actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0",
		"name: browser-${{ github.run_id }}-${{ github.run_attempt }}",
		"path: ci-artifacts/browser/**",
		"if-no-files-found: error",
		"retention-days: 7",
	}
	for _, marker := range required {
		if !strings.Contains(workflow, marker) {
			return fmt.Sprintf("missing %q", marker)
		}
	}
	for _, forbidden := range []string{
		"pull_request_target:",
		"permissions: write",
		"contents: write",
		"secrets.",
		"continue-on-error: true\n        run: go test",
	} {
		if strings.Contains(workflow, forbidden) {
			return fmt.Sprintf("contains forbidden %q", forbidden)
		}
	}
	if strings.Contains(workflowHeader(workflow), "paths:") {
		return "workflow-level paths filter is forbidden"
	}
	jobs := workflowJobBlocksText(workflow)
	if len(jobs) != 1 || jobs["browser"] == "" {
		return fmt.Sprintf("jobs = %v, want only browser", reflect.ValueOf(jobs).MapKeys())
	}
	job := jobs["browser"]
	_, steps, found := strings.Cut(job, "    steps:\n")
	if !found || !strings.HasPrefix(steps, "      - name: Precreate browser evidence\n") {
		return "browser evidence precreation is not the first job step"
	}
	precreate := workflowStepBlockText(job, "      - name: Precreate browser evidence")
	if precreate == "" {
		return "browser evidence precreation step is missing"
	}
	var expectedPrecreate strings.Builder
	expectedPrecreate.WriteString("      - name: Precreate browser evidence\n")
	expectedPrecreate.WriteString("        run: |\n")
	expectedPrecreate.WriteString(`          mkdir -p "$GITHUB_WORKSPACE/ci-artifacts/browser"` + "\n")
	for _, evidence := range browserEvidenceFiles() {
		expectedPrecreate.WriteString("          ")
		expectedPrecreate.WriteString(evidence.command)
		expectedPrecreate.WriteByte('\n')
	}
	if strings.TrimSpace(precreate) != strings.TrimSpace(expectedPrecreate.String()) {
		return fmt.Sprintf("browser evidence precreation body is not exact\ngot:\n%s\nwant:\n%s", precreate, expectedPrecreate.String())
	}
	for _, evidence := range browserEvidenceFiles() {
		if strings.Count(workflow, evidence.command) != 1 {
			return fmt.Sprintf("evidence %s creation count = %d, want 1", evidence.name, strings.Count(workflow, evidence.command))
		}
	}
	for _, later := range []string{
		"      - uses: actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3",
		"      - name: Determine browser test scope",
		"      - uses: actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0",
		"      - name: Install LWC compiler dependencies",
		"      - name: Run browser authorities",
	} {
		if strings.Index(job, "      - name: Precreate browser evidence") >= strings.Index(job, later) || strings.Index(job, later) < 0 {
			return fmt.Sprintf("browser evidence precreation must precede %q", later)
		}
	}
	if strings.Count(workflow, "go test -json") != 1 {
		return fmt.Sprintf("native go test execution count = %d, want 1", strings.Count(workflow, "go test -json"))
	}
	if strings.Count(workflow, "working-directory: source") != 5 {
		return fmt.Sprintf("source working-directory count = %d, want 5 repo-dependent run steps", strings.Count(workflow, "working-directory: source"))
	}
	if strings.Count(workflow, "uses: actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0") != 3 {
		return fmt.Sprintf("cache save count = %d, want 3", strings.Count(workflow, "uses: actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"))
	}
	if strings.Count(workflow, "if: steps.scope.outputs.run_expensive == 'true' && success()") != 3 {
		return fmt.Sprintf("success-only cache save conditions = %d, want 3", strings.Count(workflow, "if: steps.scope.outputs.run_expensive == 'true' && success()"))
	}
	if strings.Count(workflow, "continue-on-error: true") != 6 {
		return fmt.Sprintf("continue-on-error count = %d, want 6 cache operations only", strings.Count(workflow, "continue-on-error: true"))
	}
	for marker, want := range map[string]int{
		"          REAL_NPM=$(command -v npm)\n": 1,
		"          export REAL_NPM\n":            1,
		`export BROWSER_NODE_TEST_LOG="$GITHUB_WORKSPACE/ci-artifacts/browser/node-test.log"`: 1,
		`          : >"$BROWSER_NODE_TEST_LOG"` + "\n":                                        1,
		`cat >"$RUNNER_TEMP/browser-bin/npm" <<'WRAPPER'`:                                     1,
		`"$REAL_NPM" "$@" 2>&1 | tee -a "$BROWSER_NODE_TEST_LOG"`:                             1,
		`npm_pipeline_status=("${PIPESTATUS[@]}")`:                                            1,
		`npm_rc=${npm_pipeline_status[0]}`:                                                    1,
		`npm_tee_rc=${npm_pipeline_status[1]}`:                                                1,
		`export PATH="$RUNNER_TEMP/browser-bin:$PATH"`:                                        1,
		"go test -json -vet=off -p=1 -count=1 -timeout=25m -trimpath":                         1,
	} {
		if got := strings.Count(workflow, marker); got != want {
			return fmt.Sprintf("browser wrapper/authority marker %q count = %d, want %d", marker, got, want)
		}
	}
	authority := workflowStepBlockText(job, "      - name: Run browser authorities")
	wrapperSetup := "          export BROWSER_NODE_TEST_LOG=\"$GITHUB_WORKSPACE/ci-artifacts/browser/node-test.log\"\n" +
		"          : >\"$BROWSER_NODE_TEST_LOG\"\n" +
		"          mkdir -p \"$RUNNER_TEMP/browser-bin\""
	if strings.Count(authority, wrapperSetup) != 1 {
		return "Node evidence truncation must occur exactly once immediately before wrapper installation"
	}
	return ""
}

func workflowHeader(workflow string) string {
	if index := strings.Index(workflow, "\njobs:\n"); index >= 0 {
		return workflow[:index]
	}
	return workflow
}

func workflowJobBlocksText(workflow string) map[string]string {
	jobs := make(map[string]string)
	_, body, ok := strings.Cut(workflow, "\njobs:\n")
	if !ok {
		return jobs
	}
	var name string
	var block strings.Builder
	flush := func() {
		if name != "" {
			jobs[name] = block.String()
		}
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") && strings.HasSuffix(line, ":") {
			flush()
			name = strings.TrimSuffix(strings.TrimSpace(line), ":")
			block.Reset()
		}
		if name != "" {
			block.WriteString(line)
			block.WriteByte('\n')
		}
	}
	flush()
	return jobs
}

func workflowStepBlockText(job, header string) string {
	start := strings.Index(job, header)
	if start < 0 {
		return ""
	}
	tail := job[start:]
	if next := strings.Index(tail[len(header):], "\n      - "); next >= 0 {
		return tail[:len(header)+next]
	}
	return tail
}

func workflowRunScriptText(step string) string {
	_, body, ok := strings.Cut(step, "        run: |\n")
	if !ok {
		return ""
	}
	var lines []string
	for _, line := range strings.Split(body, "\n") {
		if line == "" {
			lines = append(lines, "")
			continue
		}
		if !strings.HasPrefix(line, "          ") {
			break
		}
		lines = append(lines, strings.TrimPrefix(line, "          "))
	}
	return strings.Join(lines, "\n")
}

func TestCIBrowserWorkflowContract(t *testing.T) {
	path := filepath.Join("..", ".github", "workflows", "browser.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	workflow := string(data)
	if problem := browserWorkflowProblem(workflow); problem != "" {
		t.Fatal(problem)
	}

	mutations := map[string]func(string) string{
		"workflow-level paths": func(s string) string {
			return strings.Replace(s, "  workflow_call:\n", "  workflow_call:\n    paths: ['**.go']\n", 1)
		},
		"pull request target": func(s string) string {
			return strings.Replace(s, "  workflow_call:\n", "  workflow_call:\n  pull_request_target:\n", 1)
		},
		"checkout overwrites early evidence": func(s string) string {
			return strings.Replace(s, "          path: source\n", "", 1)
		},
		"missing Chromium": func(s string) string {
			return strings.Replace(s, "playwright install chromium", "playwright install", 1)
		},
		"missing selector": func(s string) string {
			return strings.Replace(s, "|TestGeneratedPhase3BaseComponentsRunInBrowser", "", 1)
		},
		"missing API67 selector": func(s string) string {
			return strings.Replace(s, "|TestLWCAPI67RegistrationRunsInBrowser", "", 1)
		},
		"missing API68 selector": func(s string) string {
			return strings.Replace(s, "|TestLWCAPI68RegistrationRunsInBrowser", "", 1)
		},
		"missing L08 selector": func(s string) string {
			return strings.Replace(s, "|TestL08SalesforceConformance", "", 1)
		},
		"missing server package": func(s string) string {
			return strings.Replace(s, "./internal/lwcbrowser ./internal/server", "./internal/lwcbrowser", 1)
		},
		"weakened skip": func(s string) string {
			return strings.Replace(s, `action in {"pass", "fail", "skip"}`, `action in {"pass", "fail"}`, 1)
		},
		"weakened native status": func(s string) string {
			return strings.Replace(s, "if (( native_rc != 0 ))", "if (( native_rc == 0 ))", 1)
		},
		"deleted paths excluded": func(s string) string {
			return strings.Replace(s, "--diff-filter=ACDMRTUXB", "--diff-filter=ACMRTUXB", 1)
		},
		"nested Go skip ignored": func(s string) string {
			return strings.Replace(s, `if action == "skip":`, `if action == "never":`, 1)
		},
		"pipeline status ignored": func(s string) string {
			return strings.Replace(s, "if (( pipeline_rc != 0 ))", "if (( pipeline_rc == 0 ))", 1)
		},
		"Node guard disabled": func(s string) string {
			return strings.Replace(s, "if node_skips:", "if False and node_skips:", 1)
		},
		"Go pass weakened": func(s string) string {
			return strings.Replace(s, `elif actions[0] != "pass":`, `elif actions[0] not in {"pass", "skip"}:`, 1)
		},
		"PR diff operands reversed": func(s string) string {
			return strings.Replace(s, `"$BASE_SHA" "$HEAD_SHA"`, `"$HEAD_SHA" "$BASE_SHA"`, 1)
		},
		"PR diff fail open": func(s string) string {
			return strings.Replace(s, "echo \"git diff failed for $BASE_SHA..$HEAD_SHA\" >&2\n              exit 1", "echo \"git diff failed for $BASE_SHA..$HEAD_SHA\" >&2\n              run_expensive=false", 1)
		},
		"missing SHA fail open": func(s string) string {
			return strings.Replace(s, "echo \"pull request base/head SHA is missing\" >&2\n              exit 1", "echo \"pull request base/head SHA is missing\" >&2\n              run_expensive=false", 1)
		},
		"non PR condition reversed": func(s string) string {
			return strings.Replace(s, "github.event_name != 'pull_request'", "github.event_name == 'pull_request'", 1)
		},
		"non PR default disabled": func(s string) string {
			return strings.Replace(s, "run_expensive=$UNCONDITIONAL", "run_expensive=false", 1)
		},
		"cache save after failure": func(s string) string {
			return strings.Replace(s, "if: steps.scope.outputs.run_expensive == 'true' && success()", "if: steps.scope.outputs.run_expensive == 'true'", 1)
		},
		"wrapper pipefail disabled": func(s string) string {
			return strings.Replace(s, "<<'WRAPPER'\n          #!/usr/bin/env bash\n          set -o pipefail", "<<'WRAPPER'\n          #!/usr/bin/env bash\n          set +o pipefail", 1)
		},
		"wrapper native status discarded": func(s string) string {
			return strings.Replace(s, `exit "$npm_rc"`, "exit 0", 1)
		},
		"missing REAL_NPM export": func(s string) string {
			return strings.Replace(s, "          export REAL_NPM\n", "", 1)
		},
		"missing Node evidence truncation": func(s string) string {
			return strings.Replace(s, "          : >\"$BROWSER_NODE_TEST_LOG\"\n", "", 1)
		},
		"Node evidence truncation after authority": func(s string) string {
			line := "          : >\"$BROWSER_NODE_TEST_LOG\"\n"
			s = strings.Replace(s, line, "", 1)
			return strings.Replace(s, "          pipeline_status=(\"${PIPESTATUS[@]}\")\n", "          pipeline_status=(\"${PIPESTATUS[@]}\")\n"+line, 1)
		},
		"duplicate REAL_NPM resolution": func(s string) string {
			line := "          REAL_NPM=$(command -v npm)"
			return strings.Replace(s, line, line+"\n"+line, 1)
		},
		"duplicate npm wrapper creation": func(s string) string {
			line := `          cat >"$RUNNER_TEMP/browser-bin/npm" <<'WRAPPER'`
			return strings.Replace(s, line, line+"\n"+line, 1)
		},
		"duplicate npm capture": func(s string) string {
			line := `          "$REAL_NPM" "$@" 2>&1 | tee -a "$BROWSER_NODE_TEST_LOG"`
			return strings.Replace(s, line, line+"\n"+line, 1)
		},
		"duplicate Go authority": func(s string) string {
			line := "            go test -json -vet=off -p=1 -count=1 -timeout=25m -trimpath"
			return strings.Replace(s, line, line+"\n"+line, 1)
		},
		"wrapper tee target weakened": func(s string) string {
			return strings.Replace(s, `tee -a "$BROWSER_NODE_TEST_LOG"`, `tee "$BROWSER_NODE_TEST_LOG"`, 1)
		},
		"wrapper PIPESTATUS weakened": func(s string) string {
			return strings.Replace(s, `npm_pipeline_status=("${PIPESTATUS[@]}")`, `npm_pipeline_status=(0 0)`, 1)
		},
		"scope newline parsing": func(s string) string {
			old := `if ! git diff --name-only -z --no-renames --diff-filter=ACDMRTUXB "$BASE_SHA" "$HEAD_SHA" >"$changed_paths_file"; then`
			replacement := `if ! changed_paths=$(git diff --name-only --no-renames --diff-filter=ACDMRTUXB "$BASE_SHA" "$HEAD_SHA"); then`
			s = strings.Replace(s, old, replacement, 1)
			s = strings.Replace(s, `while IFS= read -r -d '' changed_path; do`, `while IFS= read -r changed_path; do`, 1)
			return strings.Replace(s, `done <"$changed_paths_file"`, `done <<<"$changed_paths"`, 1)
		},
		"eighth evidence file": func(s string) string {
			line := `          printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/extra.log"`
			return strings.Replace(s, "      - uses: actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3", line+"\n\n      - uses: actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3", 1)
		},
		"evidence files reordered": func(s string) string {
			first := `          printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/npm-ci-third-party-lwc.log"`
			second := `          printf 'not run\n' >"$GITHUB_WORKSPACE/ci-artifacts/browser/npm-ci-lwcruntime.log"`
			return strings.Replace(s, first+"\n"+second, second+"\n"+first, 1)
		},
		"TAP pass equality weakened": func(s string) string {
			return strings.Replace(s, `tap["pass"] != tap["tests"]`, `tap["pass"] > tap["tests"]`, 1)
		},
		"TAP skipped allowed": func(s string) string {
			return strings.Replace(s, `tap["skipped"] != 0`, `tap["skipped"] < 0`, 1)
		},
		"TAP escaped skip hash rejected": func(s string) string {
			return strings.Replace(s, `(?<!\\)#[ \t]*SKIP`, `#[ \t]*SKIP`, 1)
		},
		"TAP empty suite allowed": func(s string) string {
			return strings.Replace(s, `tap["tests"] <= 0`, `tap["tests"] < 0`, 1)
		},
		"TAP failures allowed": func(s string) string {
			return strings.Replace(s, `tap["fail"] != 0`, `tap["fail"] < 0`, 1)
		},
		"TAP skipped summary not parsed": func(s string) string {
			return strings.Replace(s, `for field in ("tests", "pass", "fail", "skipped"):`, `for field in ("tests", "pass", "fail"):`, 1)
		},
		"TAP not ok guard disabled": func(s string) string {
			return strings.Replace(s, `if node_failures:`, `if False and node_failures:`, 1)
		},
		"TAP cannot launch guard disabled": func(s string) string {
			return strings.Replace(s, `if "cannot launch chromium" in node_text.lower():`, `if False:`, 1)
		},
		"continue on error": func(s string) string {
			return strings.Replace(s, "      - name: Run browser authorities", "      - name: Run browser authorities\n        continue-on-error: true", 1)
		},
	}
	for _, evidence := range browserEvidenceFiles() {
		evidence := evidence
		mutations["missing evidence "+evidence.name] = func(s string) string {
			return strings.Replace(s, "          "+evidence.command+"\n", "", 1)
		}
	}
	mutations["evidence moved into authority step"] = func(s string) string {
		var moved strings.Builder
		for _, evidence := range browserEvidenceFiles() {
			line := "          " + evidence.command + "\n"
			if strings.Contains(s, line) {
				s = strings.Replace(s, line, "", 1)
				moved.WriteString("          ")
				moved.WriteString(evidence.command)
				moved.WriteByte('\n')
			}
		}
		needle := "      - name: Run browser authorities\n        if: steps.scope.outputs.run_expensive == 'true'\n        working-directory: source\n        run: |\n"
		return strings.Replace(s, needle, needle+moved.String(), 1)
	}
	for name, mutate := range mutations {
		t.Run("rejects "+name, func(t *testing.T) {
			mutated := mutate(workflow)
			if mutated == workflow {
				t.Fatal("mutation did not change workflow")
			}
			if problem := browserWorkflowProblem(mutated); problem == "" {
				t.Fatal("mutated workflow passed contract")
			}
		})
	}
}

func TestCIBrowserScopeHandlesNewlinePath(t *testing.T) {
	path := filepath.Join("..", ".github", "workflows", "browser.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	job := workflowJobBlocksText(string(data))["browser"]
	script := workflowRunScriptText(workflowStepBlockText(job, "      - name: Determine browser test scope"))
	script = strings.ReplaceAll(script, `${{ github.event_name }}`, "pull_request")
	if script == "" {
		t.Fatal("scope script is missing")
	}

	for _, changedPath := range []string{"newline\ncomponent.go", "internal/server/testdata/l08_salesforce.json", "internal/server/testdata/l08_review_controls.json", "internal/server/testdata/l08_browser.mjs"} {
		t.Run(changedPath, func(t *testing.T) {
			repo := t.TempDir()
			runGit := func(args ...string) string {
				t.Helper()
				cmd := exec.Command("git", args...)
				cmd.Dir = repo
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
				return strings.TrimSpace(string(out))
			}
			runGit("init", "-q")
			runGit("config", "user.email", "browser-ci@example.invalid")
			runGit("config", "user.name", "Browser CI")
			if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("base\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runGit("add", "README.md")
			runGit("commit", "-qm", "base")
			base := runGit("rev-parse", "HEAD")
			if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, changedPath)), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, changedPath), []byte("fixture\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runGit("add", "-A")
			runGit("commit", "-qm", "newline go path")
			head := runGit("rev-parse", "HEAD")

			output := filepath.Join(repo, "github-output")
			if err := os.MkdirAll(filepath.Join(repo, "ci-artifacts", "browser"), 0o700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "-c", script)
			cmd.Dir = repo
			cmd.Env = append(os.Environ(), "BASE_SHA="+base, "HEAD_SHA="+head, "UNCONDITIONAL=false", "GITHUB_OUTPUT="+output, "GITHUB_WORKSPACE="+repo, "RUNNER_TEMP="+t.TempDir())
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("scope script failed: %v\n%s", err, out)
			}
			result, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if string(result) != "run_expensive=true\n" {
				t.Fatalf("path %q scope = %q, want true", changedPath, result)
			}
		})
	}
}

func TestCIBrowserTAPValidationFixtures(t *testing.T) {
	path := filepath.Join("..", ".github", "workflows", "browser.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	job := workflowJobBlocksText(string(data))["browser"]
	runScript := workflowRunScriptText(workflowStepBlockText(job, "      - name: Run browser authorities"))
	_, tail, ok := strings.Cut(runScript, "python3 - <<'PY'\n")
	if !ok {
		t.Fatal("browser validator Python is missing")
	}
	python, _, ok := strings.Cut(tail, "\nPY\n")
	if !ok {
		t.Fatal("browser validator Python terminator is missing")
	}
	const l08Pass = `{"Action":"pass","Package":"github.com/glade-sh/glade/internal/server","Test":"TestL08SalesforceConformance"}`
	goEvents := strings.Join([]string{
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcruntime","Test":"TestBrowserRuntimeSuite"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestGeneratedPhase3BaseComponentsRunInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI67RegistrationRunsInBrowser"}`,
		`{"Action":"pass","Package":"github.com/glade-sh/glade/internal/lwcbrowser","Test":"TestLWCAPI68RegistrationRunsInBrowser"}`,
		l08Pass,
	}, "\n") + "\n"
	cases := []struct {
		name    string
		nodeTAP string
		events  string
		valid   bool
	}{
		{name: "harmless diagnostic words", valid: true, nodeTAP: "TAP version 13\n# Subtest: name mentions not ok and # SKIP harmlessly\nok 1 - name mentions not ok and \\# SKIP harmlessly\n1..1\n# tests 1\n# pass 1\n# fail 0\n# skipped 0\n"},
		{name: "numbered failure", nodeTAP: "TAP version 13\nnot ok 1 - failed\n1..1\n# tests 1\n# pass 1\n# fail 0\n# skipped 0\n"},
		{name: "numbered skip", nodeTAP: "TAP version 13\nok 1 - unavailable # SKIP browser absent\n1..1\n# tests 1\n# pass 1\n# fail 0\n# skipped 0\n"},
		{name: "cannot launch", nodeTAP: "TAP version 13\n# cannot launch chromium: denied\nok 1 - passes\n1..1\n# tests 1\n# pass 1\n# fail 0\n# skipped 0\n"},
		{name: "successful evidence retains sentinel", nodeTAP: "not run\nTAP version 13\nok 1 - passes\n1..1\n# tests 1\n# pass 1\n# fail 0\n# skipped 0\n"},
	}
	passingTAP := "TAP version 13\nok 1 - passes\n1..1\n# tests 1\n# pass 1\n# fail 0\n# skipped 0\n"
	for _, action := range []string{"missing", "skip", "fail", "duplicate"} {
		replacement := strings.Replace(l08Pass, `"pass"`, `"`+action+`"`, 1)
		if action == "missing" {
			replacement = `{"Action":"pass","Package":"github.com/glade-sh/glade/internal/server"}`
		}
		if action == "duplicate" {
			replacement = l08Pass + "\n" + l08Pass
		}
		cases = append(cases, struct {
			name, nodeTAP, events string
			valid                 bool
		}{
			name: "L08 " + action, nodeTAP: passingTAP,
			events: strings.Replace(goEvents, l08Pass, replacement, 1),
		})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			workspace := t.TempDir()
			artifacts := filepath.Join(workspace, "ci-artifacts", "browser")
			if err := os.MkdirAll(artifacts, 0o700); err != nil {
				t.Fatal(err)
			}
			events := tc.events
			if events == "" {
				events = goEvents
			}
			if err := os.WriteFile(filepath.Join(artifacts, "go-test.json"), []byte(events), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(artifacts, "node-test.log"), []byte(tc.nodeTAP), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("python3", "-c", python)
			cmd.Env = append(os.Environ(), "GITHUB_WORKSPACE="+workspace)
			out, err := cmd.CombinedOutput()
			if tc.valid && err != nil {
				t.Fatalf("valid TAP rejected: %v\n%s", err, out)
			}
			if !tc.valid && err == nil {
				t.Fatalf("invalid TAP accepted:\n%s", out)
			}
		})
	}
}

func TestCIRequiredScheduledAggregateIsFailClosed(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	script := requiredAggregateShell(t, jobs["required-scheduled-ci"])
	for _, tc := range []struct {
		name       string
		results    string
		wantStatus int
	}{
		{name: "all success", results: `{"required-ci":{"result":"success"},"sema-full":{"result":"success"},"sema-equivalence":{"result":"success"}}`},
		{name: "normal CI failure", results: `{"required-ci":{"result":"failure"},"sema-full":{"result":"success"},"sema-equivalence":{"result":"success"}}`, wantStatus: 1},
		{name: "full skipped", results: `{"required-ci":{"result":"success"},"sema-full":{"result":"skipped"},"sema-equivalence":{"result":"success"}}`, wantStatus: 1},
		{name: "equivalence cancelled", results: `{"required-ci":{"result":"success"},"sema-full":{"result":"success"},"sema-equivalence":{"result":"cancelled"}}`, wantStatus: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", "-c", script)
			cmd.Env = append(os.Environ(), "REQUIRED_RESULTS="+tc.results)
			out, err := cmd.CombinedOutput()
			got := 0
			if err != nil {
				got = err.(*exec.ExitError).ExitCode()
			}
			if got != tc.wantStatus {
				t.Fatalf("scheduled aggregate status=%d want=%d output=%s", got, tc.wantStatus, out)
			}
		})
	}
}

func TestCISemaShardRunsOneNativePackageExecution(t *testing.T) {
	out, err, artifacts, plannerArgs := runSemaShardFixture(t, "1", "TestBeta\nTestAlpha\nok  \t"+semaFixturePackage+"\n", semaFixturePlan(), semaPassEvent("TestBeta"), 0)
	if err != nil {
		t.Fatalf("sema shard failed: %v\n%s", err, out)
	}
	args, err := os.ReadFile(plannerArgs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(args), "--package "+semaFixturePackage) {
		t.Fatalf("planner args omit requested package: %s", args)
	}
	calls, err := os.ReadFile(filepath.Join(filepath.Dir(artifacts), "calls"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(calls), "test -json") != 1 || !strings.Contains(string(calls), "-run ^(?:TestBeta)$ ./internal/sema") {
		t.Fatalf("native sema calls = %q", calls)
	}
	var summary struct {
		Valid bool `json:"valid"`
	}
	b, err := os.ReadFile(filepath.Join(artifacts, "validation-summary.json"))
	if err != nil || json.Unmarshal(b, &summary) != nil || !summary.Valid {
		t.Fatalf("invalid sema summary %s err=%v", b, err)
	}
}

func TestCISemaShardRejectsMissingOrNonPassingTerminal(t *testing.T) {
	for _, events := range []string{"", `{"Action":"skip","Package":"` + semaFixturePackage + `","Test":"TestAlpha"}` + "\n"} {
		out, err, _, _ := runSemaShardFixture(t, "0", "TestAlpha\nTestBeta\nok  \t"+semaFixturePackage+"\n", semaFixturePlan(), events, 0)
		if err == nil {
			t.Fatalf("invalid terminal evidence accepted:\n%s", out)
		}
	}
}

func TestCISemaDiscoveryRequiresExactPackageTrailer(t *testing.T) {
	for _, discovery := range []string{
		"TestAlpha\nTestBeta\n",
		"TestAlpha\n\nTestBeta\nok  \t" + semaFixturePackage + "\n",
		"TestAlpha\nTestBeta\nok  \t" + semaFixturePackage + "\nok  \t" + semaFixturePackage + "\n",
	} {
		out, err, _, _ := runSemaShardFixture(t, "0", discovery, semaFixturePlan(), semaPassEvent("TestAlpha"), 0)
		if err == nil {
			t.Fatalf("non-exact sema discovery accepted:\n%s", out)
		}
	}
}

func TestCISemaCommandsRejectInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"sema-history-refresh", "a", "b", "c", "extra"},
		{"sema-shard"},
		{"sema-shard", "2"},
		{"sema-shard", "0", "extra"},
		{"sema-history-refresh", "a", "b"},
		{"sema-full", "extra"},
		{"sema-equivalence", "a", "b", "c"},
		{"sema-equivalence", "a", "b", "c", "d", "extra"},
	} {
		cmd := exec.Command("bash", append([]string{"ci-go-test.sh"}, args...)...)
		cmd.Env = append(os.Environ(), "CI_SEMA_ARTIFACT_DIR="+filepath.Join(t.TempDir(), "artifacts"))
		out, err := cmd.CombinedOutput()
		exitErr, ok := err.(*exec.ExitError)
		if !ok || exitErr.ExitCode() != 2 {
			t.Fatalf("invalid args %v status=%v want 2\n%s", args, err, out)
		}
	}
}

func semaPairFixture(t *testing.T) apexHistoryFixture {
	t.Helper()
	fixture := newApexHistoryFixture(t, [2]float64{140, 139})
	fixture.output = filepath.Join(fixture.root, "history", "sema-duration-history.json")
	for _, dir := range fixture.shards {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// sema has Fuzz functions; model one as a top-level test through history refresh and equivalence.
			data = bytes.ReplaceAll(data, []byte("TestHistory000"), []byte("FuzzHistory000"))
			if name != "plan.json" && name != "events.json" {
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
				continue
			}
			data = bytes.ReplaceAll(data, []byte(fixturePackage), []byte(semaFixturePackage))
			if name == "events.json" {
				data = append(data, []byte(`{"Action":"pass","Package":"`+semaFixturePackage+`"}`+"\n")...)
			}
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return fixture
}

func TestCISemaHistoryAndScheduledEquivalence(t *testing.T) {
	fixture := semaPairFixture(t)
	cmd := exec.Command("bash", "ci-go-test.sh", "sema-history-refresh", fixture.shards[0], fixture.shards[1], fixture.output)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sema history refresh failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(fixture.output)
	if err != nil {
		t.Fatal(err)
	}
	var history struct {
		Package string `json:"package"`
		Tests   []struct {
			Name string `json:"name"`
		} `json:"tests"`
	}
	if err := json.Unmarshal(data, &history); err != nil || history.Package != semaFixturePackage || len(history.Tests) != 279 {
		t.Fatalf("sema history = %+v err=%v", history, err)
	}

	fullDir := filepath.Join(fixture.root, "full")
	if err := os.Mkdir(fullDir, 0o700); err != nil {
		t.Fatal(err)
	}
	discovery, err := os.ReadFile(filepath.Join(fixture.shards[0], "discovery.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fullDir, "discovery.txt"), discovery, 0o600); err != nil {
		t.Fatal(err)
	}
	var fullEvents []byte
	for _, dir := range fixture.shards {
		part, err := os.ReadFile(filepath.Join(dir, "events.json"))
		if err != nil {
			t.Fatal(err)
		}
		fullEvents = append(fullEvents, part...)
	}
	fullEventsPath := filepath.Join(fullDir, "events.json")
	if err := os.WriteFile(fullEventsPath, fullEvents, 0o600); err != nil {
		t.Fatal(err)
	}
	equivalence := filepath.Join(fixture.root, "equivalence", "summary.json")
	run := func() error {
		return exec.Command("bash", "ci-go-test.sh", "sema-equivalence", fixture.shards[0], fixture.shards[1], fullDir, equivalence).Run()
	}
	if err := run(); err != nil {
		t.Fatalf("matching full and shard maps rejected: %v", err)
	}
	corrupt := bytes.Replace(fullEvents, []byte(`"Action":"pass"`), []byte(`"Action":"skip"`), 1)
	if err := os.WriteFile(fullEventsPath, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil {
		t.Fatal("full terminal mismatch was accepted")
	}
	if _, err := os.Stat(equivalence); !os.IsNotExist(err) {
		t.Fatalf("failed equivalence left stale success evidence: %v", err)
	}
}

func TestCIRequiredAggregateContract(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	if problem := ciRequiredAggregateProblem(workflow); problem != "" {
		t.Fatal(problem)
	}
	script := requiredAggregateShell(t, jobs["required-ci"])
	for _, tc := range []struct {
		name       string
		results    string
		wantStatus int
		wantOutput string
	}{
		{name: "all success", results: `{"site":{"result":"success"},"test":{"result":"success"}}`},
		{name: "failure", results: `{"site":{"result":"success"},"test":{"result":"failure"}}`, wantStatus: 1, wantOutput: "test=failure"},
		{name: "cancelled", results: `{"site":{"result":"cancelled"}}`, wantStatus: 1, wantOutput: "site=cancelled"},
		{name: "skipped", results: `{"site":{"result":"skipped"}}`, wantStatus: 1, wantOutput: "site=skipped"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("bash", "-c", script)
			cmd.Env = append(os.Environ(), "REQUIRED_RESULTS="+tc.results)
			out, err := cmd.CombinedOutput()
			gotStatus := 0
			if err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("aggregate shell failed to run: %v\n%s", err, out)
				}
				gotStatus = exitErr.ExitCode()
			}
			if gotStatus != tc.wantStatus || !strings.Contains(string(out), tc.wantOutput) {
				t.Fatalf("aggregate status/output = %d/%q, want %d containing %q", gotStatus, out, tc.wantStatus, tc.wantOutput)
			}
		})
	}
}

func nodeIntegrationExpectedPairs() [][2]string {
	var pairs [][2]string
	for pkg, names := range nodeIntegrationTests {
		for _, name := range names {
			pairs = append(pairs, [2]string{pkg, name})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i][0] != pairs[j][0] {
			return pairs[i][0] < pairs[j][0]
		}
		return pairs[i][1] < pairs[j][1]
	})
	return pairs
}

func nodeIntegrationEvents(action string) string {
	var out strings.Builder
	for _, pair := range nodeIntegrationExpectedPairs() {
		fmt.Fprintf(&out, "{\"Action\":\"run\",\"Package\":%q,\"Test\":%q}\n", pair[0], pair[1])
		fmt.Fprintf(&out, "{\"Action\":%q,\"Package\":%q,\"Test\":%q,\"Elapsed\":0.01}\n", action, pair[0], pair[1])
	}
	return out.String()
}

func runNodeIntegrationFixture(t *testing.T, events string, nativeRC int, mutatePath func(string) error) (string, error, string, string) {
	t.Helper()
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	artifactDir := filepath.Join(dir, "artifacts")
	if err := os.Mkdir(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	eventsPath := filepath.Join(dir, "events.json")
	callsPath := filepath.Join(dir, "calls.txt")
	if err := os.WriteFile(eventsPath, []byte(events), 0o600); err != nil {
		t.Fatal(err)
	}
	goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" >>"$FIXTURE_CALLS"
cat "$FIXTURE_EVENTS"
exit "$FIXTURE_NATIVE_RC"
`
	rendererScript := "#!/usr/bin/env bash\ncat >/dev/null\n"
	for name, contents := range map[string]string{"go": goScript, "testlog": rendererScript} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte(contents), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if mutatePath != nil {
		if err := mutatePath(binDir); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", "ci-go-test.sh", "node-integration")
	cmd.Env = append(ciFixtureEnv(t),
		"PATH="+binDir+":"+os.Getenv("PATH"),
		"FIXTURE_CALLS="+callsPath,
		"FIXTURE_EVENTS="+eventsPath,
		fmt.Sprintf("FIXTURE_NATIVE_RC=%d", nativeRC),
		"CI_TESTLOG_RENDERER="+filepath.Join(binDir, "testlog"),
		"CI_NODE_INTEGRATION_ARTIFACT_DIR="+artifactDir,
		"CI_GO_TEST_HEARTBEAT_SECONDS=1",
	)
	out, err := cmd.CombinedOutput()
	calls, readErr := os.ReadFile(callsPath)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return string(out), err, artifactDir, string(calls)
}

func TestCINodeIntegrationCommandExactSelectionAndEvidence(t *testing.T) {
	if got := len(nodeIntegrationExpectedPairs()); got != 39 {
		t.Fatalf("node integration expected pair count = %d, want 39", got)
	}
	out, err, artifacts, calls := runNodeIntegrationFixture(t, nodeIntegrationEvents("pass"), 0, nil)
	if err != nil {
		t.Fatalf("node integration fixture failed: %v\n%s", err, out)
	}
	callLines := strings.Split(strings.TrimSpace(calls), "\n")
	if len(callLines) != 1 {
		t.Fatalf("native executions = %d, want 1; calls:\n%s", len(callLines), calls)
	}
	call := callLines[0]
	for _, marker := range []string{"test -json -vet=off", "-p=1", "-count=1", "-timeout=30m", "./internal/gladecli", "./internal/gladehome", "./internal/lwc/compile", "./internal/lwcbrowser", "./internal/server"} {
		if !strings.Contains(call, marker) {
			t.Errorf("native command missing %q: %s", marker, call)
		}
	}
	if strings.Contains(call, "TestBrowserRuntimeSuite") || strings.Contains(call, "TestGeneratedPhase3BaseComponentsRunInBrowser") {
		t.Errorf("native command includes forbidden browser selector: %s", call)
	}
	wantRun := "-run ^(?:" + strings.Join(nodeIntegrationRunNames, "|") + ")$"
	if !strings.Contains(call, wantRun) {
		t.Errorf("native command run selector mismatch\n got: %s\nwant substring: %s", call, wantRun)
	}
	for _, name := range []string{"test-node-integration.json", "expected.txt", "discovery.txt", "validation-summary.json"} {
		if _, err := os.Stat(filepath.Join(artifacts, name)); err != nil {
			t.Errorf("evidence %s missing: %v", name, err)
		}
	}
	summary, err := os.ReadFile(filepath.Join(artifacts, "validation-summary.json"))
	if err != nil {
		t.Fatalf("read validation summary: %v", err)
	}
	for _, marker := range []string{`"tests": 39`, `"passed": 39`, `"skipped": 0`, `"failed": 0`, `"valid": true`} {
		if !strings.Contains(string(summary), marker) {
			t.Errorf("validation summary missing %s: %s", marker, summary)
		}
	}
}

func nodeIntegrationCommandProblem(script string) string {
	if !strings.Contains(script, `go test -json -vet=off -p=1 -count=1 -timeout=30m -trimpath -run "${node_integration_run_regex}"`) {
		return "authoritative node integration command requires -p=1 and -count=1"
	}
	return ""
}

func TestCINodeIntegrationCommandRequiresFreshSerialExecution(t *testing.T) {
	data, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if problem := nodeIntegrationCommandProblem(script); problem != "" {
		t.Fatal(problem)
	}
	command := `go test -json -vet=off -p=1 -count=1 -timeout=30m -trimpath -run "${node_integration_run_regex}"`
	for _, flag := range []string{"-count=1", "-p=1"} {
		t.Run(flag, func(t *testing.T) {
			mutated := strings.Replace(script, command, strings.Replace(command, flag+" ", "", 1), 1)
			if mutated == script {
				t.Fatalf("fixture did not remove %s", flag)
			}
			if problem := nodeIntegrationCommandProblem(mutated); problem == "" {
				t.Fatalf("node integration command contract accepted removal of %s", flag)
			}
		})
	}
}

// Exercise the actual validator without the shell wrapper. This keeps the
// validator contract test usable where legacy Bash heredocs require /tmp.
// It does not qualify the wrapper or the native Node integration lane.
func TestCINodeIntegrationValidatorBodyControls(t *testing.T) {
	script, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	extract := func(function, delimiter string) string {
		t.Helper()
		_, body, ok := strings.Cut(string(script), function+"() {")
		if !ok {
			t.Fatalf("missing %s", function)
		}
		_, body, ok = strings.Cut(body, "<<'"+delimiter+"'\n")
		if !ok {
			t.Fatalf("missing %s body", function)
		}
		body, _, ok = strings.Cut(body, "\n"+delimiter+"\n}")
		if !ok {
			t.Fatalf("missing %s boundary", function)
		}
		return body + "\n"
	}
	expected := extract("write_node_integration_expected", "EOF")
	validator := extract("validate_node_integration_events", "PY")
	pairs := nodeIntegrationExpectedPairs()
	if len(pairs) != 39 {
		t.Fatalf("expected pairs = %d, want 39", len(pairs))
	}
	var want strings.Builder
	for _, pair := range pairs {
		fmt.Fprintf(&want, "%s\t%s\n", pair[0], pair[1])
	}
	if expected != want.String() {
		t.Fatal("actual expected set does not match 39 sorted fixture pairs")
	}
	valid := nodeIntegrationEvents("pass")
	first := pairs[0]
	terminal := fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q,\"Elapsed\":0.01}\n", first[0], first[1])
	for _, tc := range []struct {
		name, events, rejection string
		pass                    bool
	}{
		{"complete39", valid, "", true},
		{"missing", strings.Replace(valid, terminal, "", 1), "terminal count is 38, want 39", false},
		{"duplicate", valid + terminal, "terminal count is 40, want 39", false},
		{"skipped", strings.Replace(valid, `"Action":"pass"`, `"Action":"skip"`, 1), "skip event for selected test", false},
		{"failed", strings.Replace(valid, `"Action":"pass"`, `"Action":"fail"`, 1), "non-pass terminal results:", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			eventsPath := filepath.Join(dir, "events.json")
			expectedPath := filepath.Join(dir, "expected.txt")
			discoveryPath := filepath.Join(dir, "discovery.txt")
			summaryPath := filepath.Join(dir, "summary.json")
			for path, body := range map[string]string{eventsPath: tc.events, expectedPath: expected} {
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("python3", "-c", validator, eventsPath, expectedPath, discoveryPath, summaryPath)
			out, err := cmd.CombinedOutput()
			if !tc.pass {
				if err == nil || !strings.Contains(string(out), "node integration validation rejected:") || !strings.Contains(string(out), tc.rejection) {
					t.Fatalf("invalid stream did not reach rejection gate: %v\n%s", err, out)
				}
				if _, err := os.Stat(summaryPath); !os.IsNotExist(err) {
					t.Fatalf("invalid stream left summary: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("complete39 rejected: %v\n%s", err, out)
			}
			body, err := os.ReadFile(summaryPath)
			var summary struct {
				Valid                          bool
				Tests, Passed, Skipped, Failed int
			}
			if err != nil || json.Unmarshal(body, &summary) != nil || !summary.Valid || summary.Tests != 39 || summary.Passed != 39 || summary.Skipped != 0 || summary.Failed != 0 {
				t.Fatalf("invalid complete39 summary: %v %s", err, body)
			}
			discovery, err := os.ReadFile(discoveryPath)
			if err != nil || string(discovery) != expected {
				t.Fatalf("complete39 discovery does not match exact expected set: %v %s", err, discovery)
			}
		})
	}
}

func TestCINodeIntegrationValidatorRejectsInvalidEvidence(t *testing.T) {
	valid := nodeIntegrationEvents("pass")
	pairs := nodeIntegrationExpectedPairs()
	first := pairs[0]
	terminal := fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q,\"Test\":%q,\"Elapsed\":0.01}\n", first[0], first[1])
	cases := map[string]struct {
		events   string
		nativeRC int
		mutate   func(string) error
	}{
		"skipped terminal":   {events: strings.Replace(valid, `"Action":"pass"`, `"Action":"skip"`, 1)},
		"failed terminal":    {events: strings.Replace(valid, `"Action":"pass"`, `"Action":"fail"`, 1)},
		"missing terminal":   {events: strings.Replace(valid, terminal, "", 1)},
		"extra":              {events: valid + `{"Action":"pass","Package":"github.com/glade-sh/glade/internal/server","Test":"TestUnexpected"}` + "\n"},
		"duplicate terminal": {events: valid + terminal},
		"malformed":          {events: valid + "{not-json}\n"},
		"wrong package":      {events: strings.Replace(valid, first[0], "example.invalid/wrong", 1)},
		"nested skip":        {events: valid + fmt.Sprintf("{\"Action\":\"skip\",\"Package\":%q,\"Test\":%q}\n", first[0], first[1]+"/nested")},
		"native":             {events: valid, nativeRC: 23},
		"tee": {events: valid, mutate: func(binDir string) error {
			return os.WriteFile(filepath.Join(binDir, "tee"), []byte("#!/usr/bin/env bash\ncat >/dev/null\nexit 17\n"), 0o700)
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out, err, artifacts, _ := runNodeIntegrationFixture(t, tc.events, tc.nativeRC, tc.mutate)
			if err == nil {
				t.Fatalf("invalid evidence accepted\n%s", out)
			}
			if _, statErr := os.Stat(filepath.Join(artifacts, "validation-summary.json")); !os.IsNotExist(statErr) {
				t.Fatalf("invalid run left success summary: %v", statErr)
			}
		})
	}
}

func TestCINodeIntegrationWorkflowAndPurePartition(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	if !strings.Contains(jobs["test"], "GLADE_LWC_PLAYWRIGHT_MODULE: ${{ github.workspace }}/lwcruntime/node_modules/playwright") {
		t.Error("browser conformance must resolve Playwright from the installed checkout dependencies")
	}
	node := jobs["node-integration"]
	for _, marker := range []string{
		"runs-on: ubuntu-24.04", "timeout-minutes: 30", "GOMAXPROCS: \"2\"",
		"actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0", "go-version: \"1.27.5\"", "cache: false",
		"actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0", "node-version: \"22\"", "cache: npm",
		"cache-dependency-path: third_party/lwc/package-lock.json", "npm ci --prefix third_party/lwc",
		"scripts/ci-go-test.sh node-integration", "ci-node-integration",
		"actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "continue-on-error: true", "if: success()",
		"go-test-node-integration", "if: always()", "ci-artifacts/go-test-node-integration/", "if-no-files-found: error",
	} {
		if !strings.Contains(node, marker) {
			t.Errorf("node-integration job missing %q", marker)
		}
	}
	if strings.Count(jobs["pr-tests"], "npm ci --prefix third_party/lwc") != 1 || strings.Count(jobs["pr-tests"], "npm ci --prefix lwcruntime") != 1 {
		t.Error("PR browser prerequisites are incomplete")
	}
	workflow = strings.Replace(workflow, jobs["pr-tests"], "", 1)
	if strings.Count(node, "npm ci --prefix third_party/lwc") != 1 || strings.Count(workflow, "npm ci --prefix third_party/lwc") != 5 {
		t.Errorf("third_party/lwc npm install ownership count workflow/node = %d/%d, want 5/1 (distribution smoke, node lane, and three conformance lanes)", strings.Count(workflow, "npm ci --prefix third_party/lwc"), strings.Count(node, "npm ci --prefix third_party/lwc"))
	}
	if strings.Contains(jobs["gladecli"], "actions/setup-node") || strings.Contains(jobs["gladecli"], "npm ci") {
		t.Error("pure gladecli job mutates Node dependencies")
	}
	if got := strings.Count(workflow, "npm ci --prefix lwcruntime"); got != 3 {
		t.Errorf("browser conformance npm install count = %d, want one per conformance lane", got)
	}
	for name, lane := range map[string]string{"server-and-playground": "server-and-playground", "test": "remaining-go"} {
		job := jobs[name]
		previous := -1
		for _, marker := range []string{
			"actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0",
			`node-version: "22"`,
			"npm ci --prefix third_party/lwc",
			"npm ci --prefix lwcruntime",
			"./lwcruntime/node_modules/.bin/playwright install --with-deps chromium",
			"scripts/ci-go-test.sh lane " + lane,
		} {
			index := strings.Index(job, marker)
			if strings.Count(job, marker) != 1 || index <= previous {
				t.Errorf("conformance job %s must contain %q exactly once after its prerequisites", name, marker)
			}
			previous = index
		}
		for _, forbidden := range []string{"cache: npm", "cache-dependency-path:"} {
			if strings.Contains(job, forbidden) {
				t.Errorf("conformance job %s contains an unowned npm cache %q", name, forbidden)
			}
		}
	}
}

func TestCILWCCompileMatrixRoutesAllShardsAndPreservesFailureEvidence(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	job := jobs["lwc-vf"]
	remaining := jobs["test"]
	if !strings.Contains(job, "timeout-minutes: 100") || !strings.Contains(job, "fail-fast: false") {
		t.Error("compile shards need the enclosing timeout and independent failure collection")
	}
	if !strings.Contains(job, "      NO_COLOR: \"1\"") {
		t.Error("conformance diagnostics must stay plain text when CI enables terminal colors")
	}
	if strings.Count(job, "          - lane:") != 6 || strings.Contains(job, "remaining-go") {
		t.Error("lwc-vf matrix must contain four compile shards and two Visualforce shards only")
	}
	if strings.Count(remaining, "          - lane:") != 1 || !strings.Contains(remaining, "          - lane: remaining-go\n            name: test\n") {
		t.Error("test job must hold the single remaining-go row")
	}
	if strings.Count(remaining, "    needs: tree-reuse-gate\n") != 1 {
		t.Error("remaining-go must wait only on the tree reuse gate")
	}
	for index := range 4 {
		row := fmt.Sprintf("          - lane: lwc-compile-%d\n            name: LWC compile (%d)\n            shard: %d\n", index, index, index)
		if strings.Count(job, row) != 1 {
			t.Errorf("matrix must contain shard %d exactly once", index)
		}
	}
	compile := workflowStepBlockText(job, "      - name: Test LWC compile shard")
	for _, marker := range []string{"if: startsWith(matrix.lane, 'lwc-compile-')", `scripts/ci-go-test.sh lwc-compile-shard "${{ matrix.shard }}"`, "ci-artifacts/lwc-compile-${{ matrix.shard }}/resource-usage.json"} {
		if !strings.Contains(compile, marker) {
			t.Errorf("compile step missing %q", marker)
		}
	}
	guards := workflowStepBlockText(remaining, "      - name: Run repository guards and remaining Go packages")
	if !strings.Contains(guards, "if: matrix.lane == 'remaining-go'") {
		t.Error("repoguard and remaining-go must only run in the remaining-go matrix row")
	}
	for _, lane := range []string{"repoguard", "remaining-go"} {
		if !strings.Contains(guards, "scripts/ci-resource-run.sh ci-artifacts/go-test/resource-"+lane+".json "+lane+" -- scripts/ci-go-test.sh lane "+lane) {
			t.Errorf("%s lane command missing from the remaining-go step", lane)
		}
	}
	upload := workflowStepBlockText(job, "      - name: Upload LWC compile shard events")
	for _, marker := range []string{"if: always() && startsWith(matrix.lane, 'lwc-compile-')", "name: go-test-lwc-compile-shard-${{ matrix.shard }}", "path: ci-artifacts/lwc-compile-${{ matrix.shard }}/", "if-no-files-found: error"} {
		if !strings.Contains(upload, marker) {
			t.Errorf("compile evidence upload missing %q", marker)
		}
	}
	for _, line := range strings.Split(job+remaining, "\n") {
		if strings.Contains(line, "key: ") && strings.Contains(line, "github.run_id") && !strings.Contains(line, "matrix.lane") {
			t.Errorf("matrix cache writers share a primary key: %s", line)
		}
	}
}

func TestCINestedSourcesWorkflowContract(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	if got := strings.Count(workflow, "\n  nested-sources:\n"); got != 1 {
		t.Fatalf("nested-sources job key count = %d, want 1", got)
	}
	job, ok := jobs["nested-sources"]
	if !ok {
		t.Fatal("CI workflow is missing nested-sources job")
	}
	for _, marker := range []string{
		"runs-on: ubuntu-24.04", "timeout-minutes: 30",
		"actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3",
		"actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0", "go-version: \"1.27.5\"", "cache: false",
		"actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0", "node-version: \"22\"",
		"- name: Test vendored parser", "(cd third_party/glade-apex-parser && go test -trimpath ./...)",
		"- name: Test vendored parser without CGO", "(cd third_party/glade-apex-parser && CGO_ENABLED=0 go test -trimpath ./...)",
		"- name: Install playground", "npm ci --prefix internal/playground/web",
		"- name: Test playground", "npm test --prefix internal/playground/web",
		"- name: Build playground", "npm run build --prefix internal/playground/web",
	} {
		if !strings.Contains(job, marker) {
			t.Errorf("nested-sources job missing %q", marker)
		}
	}
	step := workflowStepBlockText(job, "      - name: Check playground build is deterministic")
	wantStep := `      - name: Check playground build is deterministic
        run: |
          status="$(git status --porcelain --untracked-files=all -- internal/playground/static)"
          test -z "$status"` + "\n"
	if step != wantStep {
		t.Errorf("playground static check = %q, want %q", step, wantStep)
	}
}

func TestCINodeIntegrationPureLaneSkipSelectors(t *testing.T) {
	wantSkip := map[string]string{
		"gladecli":              "^(?:TestRunDoctorReportsParser|TestRunDoctorJSON|TestRunDoctorShortFlags|TestRunDoctorReportsProjectLocalDataEnvironment)$",
		"server-and-playground": "^(?:TestVFPageBootstrapsLightningOut|TestVFPageBootstrapsMultiWidgetLightningOut|TestLightningModulesServesCompiledJS|TestLightningModulesServesSiblingModuleWithoutJSExtension|TestLWCShellComponentRouteServesHTML|TestLWCShellRootRendersHomeWithFormalTabsAndBuilderLink|TestLWCShellBuilderRouteRendersBuilderNavigationLayoutAndSampleRecord|TestLWCShellTabRouteIncludesPreviewRouteCatalog|TestServerRootRendersLWCHomeWhenProjectHasLWCs|TestLWCShellRendersApplicationNavAndConsoleMode|TestLWCShellAppRouteFallsBackToApplicationDefaultTab|TestLWCShellUnsupportedCustomTabReturnsDiagnostic|TestLWCShellMixedPageDiagnosticsStillRendersValidComponents|TestL08SalesforceConformance|TestProcessBuilder.*Hosts)$",
		"repoguard":             "",
		"remaining-go":          "^(?:TestBrowserDriversPassNavigationTimeout|TestBuildCompileConfigAPIVersionMatrix|TestLWCCompileRoutesUseDependencyOverride|TestLWCDependencyOverrideLoadsFixtureCompiler|TestLWCModuleAvailabilityFollowsBundleAPIVersion|TestComplexTemplateExpressionsFollowBundleAPIVersion|TestHTMLDetailsNameAcceptedAcrossBundleAPIVersions|TestCompilePreservesDeclaredAPI67|TestCompileProjectLWCBundles|TestCompileRewritesTemplateStylesheetImports|TestCompileEmitsSiblingJSModules|TestCompileEmitsUtilityOnlyLWCModules|TestCompileEmitsAdditionalHTMLTemplateModules|TestCompileTransformsCustomRenderComponentWithoutSameNameTemplate|TestCompileEnablesLwcOnDirective|TestSetupBundleIncludesLabelsSibling|TestSetupImportMapIncludesLocalComponents|TestLWCStampCoversCompilerImportGraph|TestValidateRootFindsRepoCheckout|TestInstallFromCWDSkipsGlobalShareAsSource|TestInstallFromCopiesToolchain|TestEnsureRootHonorsExplicitGladeHomeBeforeUserShare|TestBrowserRuntimeSuite|TestGeneratedPhase3BaseComponentsRunInBrowser|TestLWCAPI67RegistrationRunsInBrowser|TestLWCAPI68RegistrationRunsInBrowser)$",
	}
	for lane, skip := range wantSkip {
		t.Run(lane, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" >>"$FIXTURE_CALLS"
for arg in "$@"; do
  if [[ "$arg" == ./* ]]; then
    printf '{"Action":"pass","Package":"github.com/glade-sh/glade/%s"}\n' "${arg#./}"
  fi
done
`
			rendererScript := "#!/usr/bin/env bash\ncat >/dev/null\n"
			for name, contents := range map[string]string{"go": goScript, "testlog": rendererScript} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", "ci-go-test.sh", "lane", lane)
			cmd.Env = append(ciFixtureEnv(t),
				"PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_CALLS="+calls,
				"CI_GO_COMMAND="+realGoCommand(t), "CI_TESTLOG_RENDERER="+filepath.Join(dir, "testlog"),
				"CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"),
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("lane failed: %v\n%s", err, out)
			}
			data, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			for _, call := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				if skip == "" {
					if strings.Contains(call, "-skip") {
						t.Fatalf("repoguard unexpectedly skips tests: %s", call)
					}
				} else if !strings.Contains(call, "-skip "+skip) {
					t.Fatalf("lane skip mismatch\n got: %s\nwant: %s", call, skip)
				}
			}
			for _, keep := range []string{
				"TestUIRecordAPIRecordInputHelpersFilterAndUnwrapFields", "TestUILayoutAPIModuleJSMapsGetLayoutRequest",
				"TestUIObjectInfoAPIModuleJSMapsObjectAndPicklistRequests", "TestUIRelatedListAPIModuleJSMapsRecordRequests",
			} {
				if strings.Contains(skip, keep) {
					t.Errorf("pure lane skip excludes Node-executable test %s", keep)
				}
			}
		})
	}
}

func TestCIRequiredAggregateContractRejectsWeakening(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	requireStep := workflowStepBlockText(jobs["required-ci"], "      - name: Require all CI jobs")
	stepWithoutExit := strings.Replace(requireStep, "            exit 1\n", "", 1)
	mutations := map[string]string{
		"remove workflow lint":    strings.Replace(workflow, "      - workflow-lint\n", "", 1),
		"remove history":          strings.Replace(workflow, "      - history\n", "", 1),
		"remove node integration": strings.Replace(workflow, "      - node-integration\n", "", 1),
		"remove nested sources":   strings.Replace(workflow, "      - nested-sources\n", "", 1),
		"remove pr guards":        strings.Replace(workflow, "      - pr-guards\n", "", 1),
		"remove PR union":         strings.Replace(workflow, "      - pr-authority-union\n", "", 1),
		"skip classification":     strings.Replace(workflow, "      - name: Classify individual CI workers\n        id: classify", "      - name: Classify individual CI workers\n        if: false\n        id: classify", 1),
		"skip upload":             strings.Replace(workflow, "      - name: Upload CI worker classification\n        if: ${{ always() }}", "      - name: Upload CI worker classification\n        if: false", 1),
		"success-only condition":  strings.Replace(workflow, "    if: ${{ !cancelled() }}\n    runs-on: ubuntu-24.04\n    timeout-minutes: 5", "    if: success()\n    runs-on: ubuntu-24.04\n    timeout-minutes: 5", 1),
		"failure-only predicate":  strings.Replace(workflow, `select(.value.result != "success")`, `select(.value.result == "failure")`, 1),
		"remove exit":             strings.Replace(workflow, requireStep, stepWithoutExit, 1),
		"rename job":              strings.Replace(workflow, "  required-ci:\n", "  required-checks:\n", 1),
		"rename display":          strings.Replace(workflow, "    name: Required CI\n    permissions:\n", "    name: Required Checks\n    permissions:\n", 1),
		"job continue on error":   strings.Replace(workflow, "    if: ${{ !cancelled() }}\n    runs-on: ubuntu-24.04\n    timeout-minutes: 5\n    steps:\n", "    if: ${{ !cancelled() }}\n    runs-on: ubuntu-24.04\n    timeout-minutes: 5\n    continue-on-error: true\n    steps:\n", 1),
		"step continue on error":  strings.Replace(workflow, "      - name: Require all CI jobs\n        if: ${{ always() }}\n        id: require\n        env:\n", "      - name: Require all CI jobs\n        if: ${{ always() }}\n        id: require\n        continue-on-error: true\n        env:\n", 1),
		"step skip condition":     strings.Replace(workflow, "      - name: Require all CI jobs\n        if: ${{ always() }}\n        id: require\n        env:\n", "      - name: Require all CI jobs\n        if: false\n        id: require\n        env:\n", 1),
	}
	for name, mutated := range mutations {
		t.Run(name, func(t *testing.T) {
			if mutated == workflow {
				t.Fatal("test fixture did not mutate workflow")
			}
			if problem := ciRequiredAggregateProblem(mutated); problem == "" {
				t.Fatal("required aggregate contract accepted weakening mutation")
			}
		})
	}
}

func TestCIParallelDAGTopology(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	wantJobs := []string{
		"apextest", "history", "gladecli", "leak-scan", "tree-receipt", "tree-reuse-gate", "reused-tree-ci", "nested-sources", "node-integration", "required-ci", "required-scheduled-ci", "sema", "sema-equivalence", "sema-full",
		"server-and-playground", "server-process-builder", "site", "smoke-distribution", "smoke-runtime", "test", "lwc-vf", "test-binaries", "test-binaries-apextest", "vet", "workflow-lint",
	}
	wantJobs = append(wantJobs, "pr-select", "pr-tests", "pr-authority-union")
	wantJobs = append(wantJobs, "pr-guards", "early-guards", "pr-browser-evidence", "pr-browser-full")
	wantJobs = append(wantJobs, "history-input", "vm")
	sort.Strings(wantJobs)
	gotJobs := make([]string, 0, len(jobs))
	for name := range jobs {
		gotJobs = append(gotJobs, name)
	}
	sort.Strings(gotJobs)
	if !reflect.DeepEqual(gotJobs, wantJobs) {
		t.Fatalf("ci jobs = %v, want %v", gotJobs, wantJobs)
	}
	for _, name := range wantJobs {
		job := jobs[name]
		if name != "codeql" && name != "pr-browser-full" && !strings.Contains(job, "runs-on: ubuntu-24.04") {
			t.Errorf("%s is not an ubuntu-24.04 job", name)
		}
		if input, serialized := map[string]string{"apextest": "[history-input, test-binaries-apextest]", "sema": "test-binaries", "lwc-vf": "[history-input, test-binaries]", "gladecli": "history-input", "vm": "history-input", "pr-tests": "[pr-select, history-input, test-binaries-apextest, test-binaries]", "workflow-lint": "[leak-scan, tree-reuse-gate]", "reused-tree-ci": "tree-reuse-gate", "pr-browser-evidence": "[pr-select, pr-tests]", "pr-authority-union": "[pr-select, pr-tests]", "site": "tree-reuse-gate", "vet": "tree-reuse-gate", "history-input": "tree-reuse-gate", "node-integration": "tree-reuse-gate", "nested-sources": "tree-reuse-gate", "server-process-builder": "tree-reuse-gate", "server-and-playground": "tree-reuse-gate", "test": "tree-reuse-gate", "test-binaries": "tree-reuse-gate", "test-binaries-apextest": "tree-reuse-gate", "smoke-runtime": "[tree-reuse-gate, pr-select]", "smoke-distribution": "[tree-reuse-gate, pr-select]"}[name]; serialized {
			if !strings.Contains(job, "needs: "+input) {
				t.Errorf("%s must depend on %s", name, input)
			}
			continue
		}
		if !map[string]bool{"history": true, "required-ci": true, "tree-receipt": true, "required-scheduled-ci": true, "sema-equivalence": true}[name] && strings.Contains(job, "needs:") {
			t.Errorf("root job %s must not be serialized with needs", name)
		}
	}
	for _, name := range []string{"site", "vet", "gladecli", "node-integration", "nested-sources", "sema", "sema-full", "server-and-playground", "server-process-builder", "test", "lwc-vf", "smoke-runtime", "smoke-distribution"} {
		timeout := "30"
		if name == "server-process-builder" {
			timeout = "45" // ~20-27 min on a loaded 8-core host; hosted runners have 2-4 cores.
		}
		if name == "gladecli" {
			timeout = "40"
		}
		if name == "test" || name == "lwc-vf" {
			timeout = "100" // Preserve the browser-shard budgets and setup allowance.
		}
		if !strings.Contains(jobs[name], "timeout-minutes: "+timeout) {
			t.Errorf("%s timeout is not %s minutes", name, timeout)
		}
	}
	if !strings.Contains(jobs["apextest"], "timeout-minutes: 100") || !strings.Contains(jobs["history"], "timeout-minutes: 15") {
		t.Error("Apex job timeouts changed")
	}
}

func TestCIParallelDAGLaneCommandsAndArtifacts(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	wantLaneCommands := map[string][]string{
		"workflow-lint":          {"scripts/ci-go-test.sh lane workflow-lint"},
		"gladecli":               {"scripts/ci-go-test.sh gladecli-shard"},
		"node-integration":       {"scripts/ci-go-test.sh node-integration"},
		"server-and-playground":  {"scripts/ci-go-test.sh lane server-and-playground"},
		"server-process-builder": {"scripts/ci-go-test.sh lane server-process-builder"},
		"test":                   {"scripts/ci-go-test.sh lane repoguard", "scripts/ci-go-test.sh lane remaining-go"},
	}
	for jobName, commands := range wantLaneCommands {
		for _, command := range commands {
			if count := strings.Count(jobs[jobName], command); count != 1 {
				t.Errorf("%s command %q count = %d, want 1", jobName, command, count)
			}
		}
	}
	if strings.Contains(workflow, "scripts/ci-go-test.sh core") || strings.Contains(workflow, "run: go test") {
		t.Error("CI workflow bypasses the individual tested lane wrapper commands")
	}

	wantArtifacts := map[string]string{
		"workflow-lint":          "go-test-workflow-lint",
		"gladecli":               "gladecli-shard-${{ matrix.shard }}",
		"node-integration":       "go-test-node-integration",
		"server-and-playground":  "go-test-server-and-playground",
		"server-process-builder": "go-test-server-process-builder",
		"test":                   "go-test-remaining-go",
	}
	for jobName, artifact := range wantArtifacts {
		job := jobs[jobName]
		for _, marker := range []string{"if: always()", "actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0", "name: " + artifact} {
			if !strings.Contains(job, marker) {
				t.Errorf("%s raw artifact missing %q", jobName, marker)
			}
		}
	}
	for _, path := range []string{
		"ci-artifacts/go-test/test-workflow-lint.json",
		"ci-artifacts/go-test-node-integration/test-node-integration.json",
		"ci-artifacts/go-test/test-server-and-playground.json",
		"ci-artifacts/go-test/test-server-process-builder.json",
		"ci-artifacts/go-test/test-repoguard.json",
		"ci-artifacts/go-test/test-remaining-go.json",
	} {
		if count := strings.Count(workflow, path); count != 1 {
			t.Errorf("raw event path %q count = %d, want 1", path, count)
		}
	}
	nodeJob := jobs["node-integration"]
	setupIndex := strings.Index(nodeJob, "actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0")
	installIndex := strings.Index(nodeJob, "npm ci --prefix third_party/lwc")
	laneIndex := strings.Index(nodeJob, "scripts/ci-go-test.sh node-integration")
	if setupIndex < 0 || installIndex < setupIndex || laneIndex < installIndex {
		t.Errorf("node integration prerequisite order setup=%d install=%d lane=%d", setupIndex, installIndex, laneIndex)
	}
	for _, marker := range []string{
		"npm ci --prefix site", "npm test --prefix site", "npm run build --prefix site",
		"CGO_ENABLED=1 go build -o \"$RUNNER_TEMP/glade\" ./cmd/glade", "scripts/smoke-runtime.sh \"$RUNNER_TEMP/glade\"",
		"scripts/smoke-distribution.sh",
	} {
		if count := strings.Count(workflow, marker); count != 1 {
			t.Errorf("CI coverage marker %q count = %d, want 1", marker, count)
		}
	}
}

func TestCIParallelDAGCacheOwnership(t *testing.T) {
	workflow, jobs := readCIWorkflow(t)
	owners := map[string]string{
		"vet": "ci-vet", "gladecli": "ci-gladecli",
		"node-integration":      "ci-node-integration",
		"server-and-playground": "ci-server-playground", "server-process-builder": "ci-server-process-builder", "test": "ci-test",
		"smoke-runtime": "ci-smoke-runtime", "smoke-distribution": "ci-smoke-distribution",
	}
	primaryKeys := make(map[string]string)
	for jobName, namespace := range owners {
		job := jobs[jobName]
		sumPath := "go.sum"
		for _, marker := range []string{
			"GOMAXPROCS: \"2\"", "actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0", "go-version: \"1.27.5\"", "cache: false",
			"actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "continue-on-error: true", "if: success()",
			"${{ runner.os }}-${{ runner.arch }}-1.27.5-" + namespace,
			"${{ hashFiles('" + sumPath + "') }}-${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}",
		} {
			if !strings.Contains(job, marker) {
				t.Errorf("%s cache contract missing %q", jobName, marker)
			}
		}
		if strings.Count(job, "actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0") != 2 || strings.Count(job, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0") != 2 {
			t.Errorf("%s does not own one module/build restore-save pair", jobName)
		}
		for _, line := range strings.Split(job, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "key: ") && strings.Contains(trimmed, namespace) {
				if other, exists := primaryKeys[trimmed]; exists {
					t.Errorf("%s and %s share primary key %q", other, jobName, trimmed)
				}
				primaryKeys[trimmed] = jobName
			}
		}
		if namespace != "ci-test" && namespace != "ci-node-integration" && !strings.Contains(job, "-ci-test-${{ hashFiles('go.sum') }}-") {
			t.Errorf("%s lacks the ci-test digest seed fallback", jobName)
		}
	}
	if strings.Count(workflow, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0") != 29 {
		t.Errorf("cache save count = %d, want existing DAG, two shared binary producers, four history writers, and the Apex retry profile writer", strings.Count(workflow, "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0"))
	}
}

func TestCIParallelDAGPreservesApexAndUsesRootCheckout(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	apex := jobs["apextest"]
	input := jobs["history-input"]
	history := jobs["history"]
	for _, marker := range []string{
		"needs: [history-input, test-binaries-apextest]", "shard: [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23]", "timeout-minutes: 100", "scripts/ci-go-test.sh apex-shard \"${{ matrix.shard }}\"",
		"CI_APEXTEST_HISTORY_PATH", "actions/download-artifact@37930b1c2abaa49bbe596cd826c3c89aef350131 # v7.0.0", "name: apextest-history-input",
		"actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "name: apex-shard-${{ matrix.shard }}",
	} {
		if !strings.Contains(apex, marker) {
			t.Errorf("Apex matrix contract missing %q", marker)
		}
	}
	// Apex shards run the shared prebuilt binary and must stay cache readers.
	for _, forbidden := range []string{"actions/cache@", "actions/cache/save@", "GOMODCACHE:", "GOCACHE:"} {
		if strings.Contains(apex, forbidden) {
			t.Errorf("Apex matrix owns a writable Go cache via %q", forbidden)
		}
	}
	for _, marker := range []string{
		"CI_DURATION_HISTORY_CACHE_REF: ${{ github.event.pull_request.base.sha || github.event.before || github.sha }}",
		"actions/cache/restore@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0", "apextest-duration-history-v1",
		"mkdir -p ci-artifacts/apextest-history-input", "actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0",
	} {
		if !strings.Contains(input, marker) {
			t.Errorf("Apex history input contract missing %q", marker)
		}
	}
	for _, marker := range []string{
		"needs: [gladecli, vm, sema, apextest, lwc-vf]", "needs.apextest.result == 'success'", "timeout-minutes: 15", "actions/download-artifact@37930b1c2abaa49bbe596cd826c3c89aef350131 # v7.0.0",
		"scripts/ci-go-test.sh apex-history-refresh", "actions/cache/save@0057852bfaa89a56745cba8c7296529d2fc39830 # v4.3.0",
	} {
		if !strings.Contains(history, marker) {
			t.Errorf("Apex history contract missing %q", marker)
		}
	}
	testJob := jobs["test"]
	for _, marker := range []string{
		"actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3", "hashFiles('go.sum')",
		"ci-artifacts/go-test/test-repoguard.json", "ci-artifacts/go-test/test-remaining-go.json",
	} {
		if !strings.Contains(testJob, marker) {
			t.Errorf("root test checkout contract missing %q", marker)
		}
	}
	if strings.Count(testJob, "actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3") != 1 {
		t.Errorf("test checkout count = %d, want 1", strings.Count(testJob, "actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3"))
	}
	for _, forbidden := range []string{
		"actions/create-github-app-token", "app-token", "Resolve glade-tools ref", "GLADE_TOOLS_REMOTE",
		"repository: glade-sh/glade-tools", "path: glade-tools", "working-directory: glade",
		"path: glade\n", "hashFiles('glade/go.sum')", "glade/ci-artifacts/",
	} {
		if strings.Contains(testJob, forbidden) {
			t.Errorf("root test checkout retains %q", forbidden)
		}
	}
}

func TestCIGoTestLogWrapperIsWired(t *testing.T) {
	script, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatalf("read ci-go-test.sh: %v", err)
	}
	scriptText := string(script)
	for _, want := range []string{
		`printf '[ci] GOMAXPROCS=%s\n' "${GOMAXPROCS:-default}"`,
		"go test -json -vet=off -trimpath",
		"go vet -trimpath ./...",
		"run_with_heartbeat",
		"run_core_tests",
		"run_full_tests",
		"run_apextest_matrix_shard",
		"heartbeat_pid",
		`kill -0 "${pid}"`,
		"./internal/apextest",
		`go test -vet=off -trimpath -list '^Test' "${apex_package}"`,
		`run_json_with_heartbeat "go test Apex shard ${index}" "${events}" -timeout=90m -trimpath -run "${regex}" "${apex_package}"`,
		"CI_SHARD_PLANNER",
		"validation-summary.json",
		`run_named_package_lane "gladecli"`,
		`run_named_package_lane "sema"`,
		"go test -json",
		"run_json_with_heartbeat",
		"CI_VERBOSE",
		"testlog_status_files",
		"owned_child_roots",
		"terminate_owned_descendants",
		`trap 'handle_wrapper_signal 143' TERM`,
		`if [[ "${BASH_SOURCE[0]}" == "$0" ]]`,
	} {
		if !strings.Contains(scriptText, want) {
			t.Fatalf("ci-go-test.sh missing %q", want)
		}
	}
	for _, forbidden := range []string{"hostname", "export GOMAXPROCS=", "-parallel="} {
		if strings.Contains(scriptText, forbidden) {
			t.Errorf("ci-go-test.sh retains environment-specific execution policy %q", forbidden)
		}
	}
	beforeNode, nodeAndAfter, foundNode := strings.Cut(scriptText, "run_node_integration() {")
	_, afterNode, foundEnd := strings.Cut(nodeAndAfter, "\n}\n")
	if !foundNode || !foundEnd {
		t.Fatal("cannot identify node integration function")
	}
	remainingScript := beforeNode + afterNode
	remainingScript = strings.Replace(remainingScript, `if [[ "${routing}" == "ci-remaining" ]]; then
		# Remaining toolchain consumers share the user installation directory.
		args+=(-p=1)
	fi`, "", 1)
	// The packages that cannot reach that directory run beside them, two at a time.
	remainingScript = strings.Replace(remainingScript, `"${others_events}" "${args[@]/#-p=1/-p=2}" "${others[@]}"`, "", 1)
	if strings.Contains(remainingScript, "-p=") {
		t.Error("only node integration and the CI remaining packages may override package concurrency")
	}
	if strings.Contains(scriptText, `grep '^Test' || true`) {
		t.Fatal("ci-go-test.sh must not suppress Apex test discovery failures")
	}
	for _, forbidden := range []string{"apextest.test", "go test -c", "-test.run", "-test.list"} {
		if strings.Contains(scriptText, forbidden) {
			t.Fatalf("ci-go-test.sh retains forbidden direct-binary path %q", forbidden)
		}
	}

	workflowPath := filepath.Join("..", ".github", "workflows", "ci.yml")
	workflow, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("read %s: %v", workflowPath, err)
	}
	workflowText := string(workflow)
	for _, want := range []string{
		"timeout-minutes: 30",
		"GOMAXPROCS: \"2\"",
		"go-version: \"1.27.5\"",
		"actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10 # v6.0.3",
		"actions/setup-go@924ae3a1cded613372ab5595356fb5720e22ba16 # v6.5.0",
		"actions/setup-node@249970729cb0ef3589644e2896645e5dc5ba9c38 # v6.5.0",
		"scripts/ci-go-test.sh lane remaining-go",
		"apextest:",
		"matrix:",
		"shard: [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23]",
		"cache: false",
		"go-mod-cache-v1-${{ runner.os }}-${{ runner.arch }}-1.27.5-ci-apextest-${{ hashFiles('go.sum') }}-${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}-${{ matrix.shard }}",
		"go-build-cache-v1-${{ runner.os }}-${{ runner.arch }}-1.27.5-ci-apextest-${{ hashFiles('go.sum') }}-${{ github.sha }}-${{ github.run_id }}-${{ github.run_attempt }}-${{ matrix.shard }}",
		"scripts/ci-go-test.sh apex-shard \"${{ matrix.shard }}\"",
		"if: always()",
		"actions/upload-artifact@b7c566a772e6b6bfb58ed0dc250532a479d7789f # v6.0.0",
		"CI_APEXTEST_ARTIFACT_DIR: ci-artifacts/apextest-${{ matrix.shard }}",
		"ci-artifacts/apextest-${{ matrix.shard }}/discovery-stderr.txt",
		"ci-artifacts/apextest-${{ matrix.shard }}/discovery-command.txt",
	} {
		if !strings.Contains(workflowText, want) {
			t.Fatalf("ci.yml missing %q", want)
		}
	}
	for _, forbidden := range []string{"GLADE_APP_CLIENT_ID", "GLADE_APP_PRIVATE_KEY", "actions/create-github-app-token"} {
		if strings.Contains(workflowText, forbidden) {
			t.Fatalf("ci.yml retains unused app authentication marker %q", forbidden)
		}
	}
	if strings.Contains(workflowText, "scripts/ci-go-test.sh race") {
		t.Fatalf("ci.yml should not run the full race suite on GitHub-hosted runners")
	}
	if strings.Count(workflowText, "go test -json") != 0 {
		t.Fatal("ci.yml must delegate the native Apex run to the tested wrapper")
	}
	if strings.Count(workflowText, "shard: [0, 1]\n") != 2 || strings.Count(workflowText, "shard: [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23]") != 1 {
		t.Fatal("ci.yml must define twenty-four Apex cells, two sema cells and two gladecli cells")
	}
	if strings.Contains(workflowText, ".ci-artifacts") || strings.Contains(scriptText, ".ci-artifacts") {
		t.Fatal("Apex evidence must use a non-hidden path so upload-artifact includes it by default")
	}
}

func TestCIPackageLanesRouteThroughCheckedManifest(t *testing.T) {
	manifest, err := os.ReadFile("ci-package-lanes.json")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Version int                 `json:"version"`
		Lanes   map[string][]string `json:"lanes"`
	}
	if err := json.Unmarshal(manifest, &document); err != nil {
		t.Fatal(err)
	}
	if document.Version != 1 || len(document.Lanes) != 6 {
		t.Fatalf("manifest version/lane count = %d/%d", document.Version, len(document.Lanes))
	}
	cmd := exec.Command(realGoCommand(t), "list", "./...")
	cmd.Dir = ".."
	livePackages, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var ownedPackages []string
	for _, packages := range document.Lanes {
		ownedPackages = append(ownedPackages, packages...)
	}
	sort.Strings(ownedPackages)
	wantPackages := strings.Fields(string(livePackages))
	sort.Strings(wantPackages)
	if !reflect.DeepEqual(ownedPackages, wantPackages) {
		t.Fatalf("manifest package union = %v, want exact live package set %v", ownedPackages, wantPackages)
	}
	remaining := document.Lanes["remaining-go"]
	if len(remaining) == 0 {
		t.Fatal("remaining-go must be explicitly enumerated")
	}
	if got, want := document.Lanes["sema"], []string{"github.com/glade-sh/glade/internal/sema"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sharded sema lane = %v, want exact target %v", got, want)
	}
	semanticCacheOwned := false
	for _, pkg := range remaining {
		if strings.Contains(pkg, "...") || strings.ContainsAny(pkg, "*?") {
			t.Fatalf("remaining-go contains catch-all %q", pkg)
		}
		if pkg == "github.com/glade-sh/glade/internal/semanticcache" {
			semanticCacheOwned = true
		}
	}
	if !semanticCacheOwned {
		t.Fatal("remaining-go must execute the semantic cache companion package")
	}
	script, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, lane := range []string{"gladecli", "sema", "server-and-playground", "repoguard", "remaining-go"} {
		if !strings.Contains(string(script), `run_named_package_lane "`+lane+`"`) {
			t.Errorf("core routing missing lane %q", lane)
		}
	}
}

func TestCIPackageLaneCommandRunsOnlyRequestedManifestPackagesAndPreservesStatus(t *testing.T) {
	manifestData, err := os.ReadFile("ci-package-lanes.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Lanes map[string][]string `json:"lanes"`
	}
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatal(err)
	}
	toArgument := func(pkg string) string {
		return "./" + strings.TrimPrefix(pkg, "github.com/glade-sh/glade/")
	}
	allPackages := make(map[string]string)
	for lane, packages := range manifest.Lanes {
		for _, pkg := range packages {
			allPackages[toArgument(pkg)] = lane
		}
	}

	cases := []struct {
		lane        string
		wantTimeout string
	}{
		{lane: "gladecli", wantTimeout: "-timeout=30m"},
		{lane: "sema", wantTimeout: "-timeout=30m"},
		{lane: "server-and-playground", wantTimeout: "-timeout=30m"},
		{lane: "repoguard", wantTimeout: "-timeout=30m"},
		{lane: "remaining-go", wantTimeout: "-timeout=30m"},
	}
	for _, tc := range cases {
		t.Run(tc.lane, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			fakeGo := filepath.Join(dir, "go")
			fakeRenderer := filepath.Join(dir, "testlog")
			goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" > "$FIXTURE_CALLS.$$"
printf '%s\n' '{"Action":"output","Package":"example.test/pkg","Output":"failure\n"}'
exit 23
`
			rendererScript := "#!/usr/bin/env bash\ncat >/dev/null\n"
			if err := os.WriteFile(fakeGo, []byte(goScript), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(fakeRenderer, []byte(rendererScript), 0o700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "ci-go-test.sh", "lane", tc.lane)
			cmd.Env = append(ciFixtureEnv(t),
				"PATH="+dir+":"+os.Getenv("PATH"),
				"FIXTURE_CALLS="+calls,
				"CI_GO_COMMAND="+realGoCommand(t),
				"CI_TESTLOG_RENDERER="+fakeRenderer,
				"CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"),
				"CI_GO_TEST_HEARTBEAT_SECONDS=1",
			)
			out, err := cmd.CombinedOutput()
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != 23 {
				t.Fatalf("lane status = %v, want native 23\n%s", err, out)
			}
			// The calls of a lane run beside each other. Each writes a file of its own,
			// because long lines of two processes mix in one file.
			var callData []byte
			callFiles, err := filepath.Glob(calls + ".*")
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range callFiles {
				call, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				callData = append(callData, call...)
			}
			lines := strings.Split(strings.TrimSpace(string(callData)), "\n")
			wantCalls := 1
			if tc.lane == "remaining-go" {
				// One call for the packages that share the toolchain folder, one for the rest.
				wantCalls = 2
				sort.Slice(lines, func(i, j int) bool {
					return strings.Contains(lines[i], " -p=1 ") && !strings.Contains(lines[j], " -p=1 ")
				})
			}
			if len(lines) != wantCalls {
				t.Fatalf("native executions = %d, want %d; calls:\n%s", len(lines), wantCalls, callData)
			}
			fields := strings.Fields(string(callData))
			if tc.lane == "remaining-go" && !strings.Contains(" "+string(callData)+" ", " ./internal/testutil/browserapi ") {
				t.Fatal("remaining-go route omitted browser API helper")
			}
			var gotPackages []string
			for _, field := range fields {
				if strings.HasPrefix(field, "./") {
					gotPackages = append(gotPackages, field)
				}
			}
			var wantPackages []string
			for _, pkg := range manifest.Lanes[tc.lane] {
				if tc.lane == "remaining-go" && (pkg == "github.com/glade-sh/glade/internal/lwc/compile" || pkg == "github.com/glade-sh/glade/internal/visualforce" || pkg == "github.com/glade-sh/glade/internal/vm") {
					continue // Dedicated shards own these packages in CI.
				}
				wantPackages = append(wantPackages, toArgument(pkg))
			}
			sort.Strings(gotPackages)
			sort.Strings(wantPackages)
			if !reflect.DeepEqual(gotPackages, wantPackages) {
				t.Fatalf("lane packages = %v, want %v", gotPackages, wantPackages)
			}
			for _, field := range fields {
				if owner, exists := allPackages[field]; exists && owner != tc.lane {
					t.Errorf("lane executed package %s owned by %s", field, owner)
				}
			}
			if strings.Contains(lines[0], "-parallel=") || (tc.lane != "remaining-go" && strings.Contains(lines[0], "-p=")) {
				t.Errorf("lane call overrides environment concurrency limits: %s", lines[0])
			}
			if tc.lane == "remaining-go" {
				if !strings.Contains(lines[0], " -p=1 ") || !strings.Contains(lines[1], " -p=2 ") || strings.Contains(lines[1], " -p=1 ") {
					t.Errorf("remaining toolchain consumers must run serially, the others beside them:\n%s", callData)
				}
				for _, consumer := range []string{"./internal/gladehome", "./internal/testutil/toolchaininstall", "./internal/lwcbrowser", "./internal/lsp", "./cmd/glade"} {
					if !strings.Contains(lines[0]+" ", " "+consumer+" ") {
						t.Errorf("%s can reach the toolchain folder and must run serially", consumer)
					}
				}
				for _, pkg := range strings.Fields(lines[1]) {
					if strings.HasPrefix(pkg, "./") && testsReachToolchainFolder(t, pkg) {
						t.Errorf("%s can reach the toolchain folder but runs beside others", pkg)
					}
				}
			}
			for _, line := range lines {
				if !strings.Contains(line, tc.wantTimeout) {
					t.Errorf("lane call missing timeout %s: %s", tc.wantTimeout, line)
				}
			}
		})
	}
}

// testsReachToolchainFolder asks for the dependencies of one package at a time,
// independent of the listing in the script.
func testsReachToolchainFolder(t *testing.T, pkg string) bool {
	t.Helper()
	// A test main can trigger a full Git scan for each package. Only the
	// import paths are needed for this independent dependency check.
	cmd := exec.Command(realGoCommand(t), "list", "-test", "-deps", "-buildvcs=false", "-f", "{{.ImportPath}}", pkg)
	cmd.Dir = ".."
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("list %s: %v", pkg, err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		name, _, _ := strings.Cut(line, " ")
		if strings.HasSuffix(name, "/internal/gladehome") || strings.HasSuffix(name, "/internal/testutil/toolchaininstall") {
			return true
		}
	}
	return false
}

func TestCIPackageLaneCommandRejectsInvalidArguments(t *testing.T) {
	cases := [][]string{
		{"lane"},
		{"lane", "unknown"},
		{"lane", "apextest"},
		{"lane", "gladecli", "extra"},
		{"node-integration", "extra"},
		{"lwc-compile-shard"},
		{"lwc-compile-shard", "0", "extra"},
	}
	for _, args := range cases {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			cmd := exec.Command("bash", append([]string{"ci-go-test.sh"}, args...)...)
			cmd.Env = ciFixtureEnv(t)
			out, err := cmd.CombinedOutput()
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != 2 {
				t.Fatalf("invalid args %v status = %v, want 2\n%s", args, err, out)
			}
		})
	}
}

func TestCIVetHasOneAuthoritativeGateAndNoImplicitLaneWork(t *testing.T) {
	workflow, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(workflow), "run: scripts/ci-go-test.sh local-release-lane vet"); got != 1 {
		t.Fatalf("standalone full vet gates = %d, want 1", got)
	}
	script, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"${test_command[@]}" test -json -vet=off -trimpath "$@"`,
		`go test -vet=off -trimpath -list '^Test' "${apex_package}"`,
	} {
		if !strings.Contains(string(script), want) {
			t.Errorf("wrapper missing implicit-vet suppression %q", want)
		}
	}
}

func TestCIGoTestLogModesPreserveFullDefaultAndCoreExcludesApex(t *testing.T) {
	for _, tc := range []struct {
		name          string
		args          []string
		wantApex      bool
		wantRace      bool
		wantTestCalls int
	}{
		{name: "default", wantApex: true, wantTestCalls: 7},
		{name: "test", args: []string{"test"}, wantApex: true, wantTestCalls: 7},
		{name: "core", args: []string{"core"}, wantTestCalls: 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			fakeGo := filepath.Join(dir, "go")
			fakeRenderer := filepath.Join(dir, "testlog")
			script := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FIXTURE_CALLS"
if [[ "$1" == "list" ]]; then
  printf '%s\n' github.com/glade-sh/glade/internal/apextest github.com/glade-sh/glade/internal/other
fi
`
			rendererScript := `#!/usr/bin/env bash
while [[ $# -gt 0 ]]; do
  if [[ "$1" == "-output" ]]; then
    output="$2"
    shift 2
  else
    shift
  fi
done
tee "$output"
`
			if err := os.WriteFile(fakeGo, []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(fakeRenderer, []byte(rendererScript), 0o700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", append([]string{"ci-go-test.sh"}, tc.args...)...)
			cmd.Env = append(ciFixtureEnv(t), "PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_CALLS="+calls, "CI_GO_COMMAND="+realGoCommand(t), "CI_TESTLOG_RENDERER="+fakeRenderer, "CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"), "CI_GO_TEST_HEARTBEAT_SECONDS=1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("mode failed: %v\n%s", err, out)
			}
			b, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			callText := string(b)
			gotApex := strings.Contains(callText, "./internal/apextest")
			if gotApex != tc.wantApex {
				t.Fatalf("Apex invocation = %v, want %v; calls:\n%s", gotApex, tc.wantApex, b)
			}
			lines := strings.Split(strings.TrimSpace(callText), "\n")
			var testCalls []string
			for _, line := range lines {
				if strings.HasPrefix(line, "test ") {
					testCalls = append(testCalls, line)
				}
			}
			if len(testCalls) != tc.wantTestCalls {
				t.Fatalf("test calls = %d, want %d; calls:\n%s", len(testCalls), tc.wantTestCalls, b)
			}
			for _, call := range testCalls {
				if !strings.Contains(call, " -json ") {
					t.Errorf("test lane bypassed JSON renderer: %s", call)
				}
				if got := strings.Contains(call, " -race "); got != tc.wantRace {
					t.Errorf("race marker = %v, want %v: %s", got, tc.wantRace, call)
				}
				if strings.Contains(call, " -skip ") || strings.Contains(call, " -skip=") {
					t.Errorf("aggregate mode filtered package coverage: %s", call)
				}
				if !tc.wantRace && strings.Contains(call, "./internal/visualforce") && call != "test -json -vet=off -trimpath -timeout=70m ./internal/visualforce" {
					t.Errorf("Visualforce must run separately with its own timeout: %s", call)
				}
			}
			packageExecutions := make(map[string]int)
			for _, call := range testCalls {
				for _, field := range strings.Fields(call) {
					if strings.HasPrefix(field, "./") {
						packageExecutions[field]++
					}
				}
			}
			for _, pkg := range []string{"./internal/gladecli", "./internal/playground", "./internal/sema", "./internal/semanticcache", "./internal/server", "./internal/visualforce", "./internal/lwc/compile", "./cmd/glade"} {
				if got := packageExecutions[pkg]; got != 1 {
					t.Errorf("package lane %s executions = %d, want 1; calls:\n%s", pkg, got, b)
				}
			}
		})
	}
}

func TestCILocalReleaseModeIsExactOnceAndFailClosed(t *testing.T) {
	data, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"run_local_release",
		`"${go_command}" list -f`,
		"scripts/internal/cishard",
		"LOCAL_GO_TEST_JOBS",
		"local_release_jobs",
		"go vet -trimpath ./...",
		"-count=1",
		"validate_local_release_package_summary",
		"package-summary.json",
		"missing package results",
		"duplicate package results",
		"skipped package results",
		"extra package results",
		"run_local_release_lane \"repoguard\" \"guard\"",
		"run_local_release_lane \"gladecli\" \"cli-ui\"",
		"run_local_release_lane \"sema\" \"sema\"",
		"run_local_release_apex \"${artifact_root}\"",
		"local_release_apex_sizing",
		"validate_local_release_apex_coverage",
		"tests selected by more than one shard",
		"discovered tests in no shard",
		"run_local_release_lane \"server-and-playground\" \"server-playground\"",
		"run_local_release_lane \"remaining-go\" \"remaining\"",
		"terminate_owned_children",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("local-release mode missing %q", want)
		}
	}
	if strings.Contains(script, `run_local_release_lane "apextest" "apex"`) {
		t.Fatal("local-release must run Apex through the shard lane, not one 240m process")
	}
	if strings.Index(script, "run_local_release_lane \"repoguard\" \"guard\"") > strings.Index(script, "run_local_release_lane \"gladecli\" \"cli-ui\"") ||
		strings.Index(script, "run_local_release_lane \"gladecli\" \"cli-ui\"") > strings.Index(script, "run_local_release_lane \"sema\" \"sema\"") ||
		strings.Index(script, "run_local_release_lane \"sema\" \"sema\"") > strings.Index(script, "run_local_release_apex \"${artifact_root}\"") ||
		strings.Index(script, "run_local_release_apex \"${artifact_root}\"") > strings.Index(script, "run_local_release_lane \"server-and-playground\" \"server-playground\"") ||
		strings.Index(script, "run_local_release_lane \"server-and-playground\" \"server-playground\"") > strings.Index(script, "run_local_release_lane \"remaining-go\" \"remaining\"") {
		t.Fatal("local-release lane order is not fail-fast order")
	}
}

func TestCILocalReleasePackageSummaryRejectsCoverageGaps(t *testing.T) {
	const first = "github.com/glade-sh/glade/internal/one"
	const second = "github.com/glade-sh/glade/internal/two"
	const extra = "github.com/glade-sh/glade/internal/extra"
	type summary struct {
		Valid  bool     `json:"valid"`
		Passed []string `json:"passed"`
		Errors []string `json:"errors"`
	}
	cases := []struct {
		name      string
		events    []string
		wantError string
	}{
		{name: "exact pass", events: []string{
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + second + `"}`,
		}},
		{name: "missing", events: []string{
			`{"Action":"pass","Package":"` + first + `"}`,
		}, wantError: "missing package results"},
		{name: "duplicate", events: []string{
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + second + `"}`,
		}, wantError: "duplicate package results"},
		{name: "skipped", events: []string{
			`{"Action":"skip","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + second + `"}`,
		}, wantError: "skipped package results"},
		{name: "verified no-test skip", events: []string{
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"skip","Package":"` + second + `"}`,
		}},
		{name: "test skip despite package pass", events: []string{
			`{"Action":"skip","Package":"` + first + `","Test":"TestOne"}`,
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + second + `"}`,
		}, wantError: "skipped test results"},
		{name: "subtest skip despite package pass", events: []string{
			`{"Action":"skip","Package":"` + first + `","Test":"TestOne/subcase"}`,
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + second + `"}`,
		}, wantError: "skipped test results"},
		{name: "extra", events: []string{
			`{"Action":"pass","Package":"` + first + `"}`,
			`{"Action":"pass","Package":"` + second + `"}`,
			`{"Action":"pass","Package":"` + extra + `"}`,
		}, wantError: "extra package results"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			events := filepath.Join(dir, "events.json")
			summaryPath := filepath.Join(dir, "package-summary.json")
			metadataPath := filepath.Join(dir, "packages-with-tests.txt")
			if err := os.WriteFile(events, []byte(strings.Join(tc.events, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(metadataPath, []byte(first+"\thas-tests\n"+second+"\tno-tests\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; validate_local_release_package_summary lane fixture "$1" "$2" "$3" ./internal/one ./internal/two`, "summary-fixture", events, summaryPath, metadataPath)
			cmd.Env = ciFixtureEnv(t)
			output, err := cmd.CombinedOutput()
			if tc.wantError == "" && err != nil {
				t.Fatalf("summary failed: %v\n%s", err, output)
			}
			if tc.wantError != "" {
				if err == nil || !strings.Contains(string(output), tc.wantError) {
					t.Fatalf("summary status/output = %v / %s, want %q", err, output, tc.wantError)
				}
			}
			data, readErr := os.ReadFile(summaryPath)
			if readErr != nil {
				t.Fatal(readErr)
			}
			var got summary
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.Valid != (tc.wantError == "") {
				t.Fatalf("summary valid=%v errors=%v", got.Valid, got.Errors)
			}
			if tc.wantError == "" && !reflect.DeepEqual(got.Passed, []string{first, second}) {
				t.Fatalf("summary passed=%v", got.Passed)
			}
			if strings.HasPrefix(tc.wantError, "skipped ") && !reflect.DeepEqual(got.Passed, []string{second}) {
				t.Fatalf("summary credited an unexpected skip: passed=%v", got.Passed)
			}
		})
	}
}

const fixtureApexTests = "TestApexAlpha TestApexBravo TestApexCharlie TestApexDelta TestApexEcho TestApexFoxtrot TestApexGolf TestApexHotel TestApexIndia TestApexJuliet TestApexKilo TestApexLima TestApexMike TestApexNovember TestApexOscar TestApexPapa TestApexQuebec TestApexRomeo TestApexSierra TestApexTango TestApexUniform TestApexVictor TestApexWhiskey TestApexXray"

func ciFixtureEnv(t *testing.T) []string {
	t.Helper()
	return append(os.Environ(), "TMPDIR="+t.TempDir())
}

func TestCILocalReleaseCleanupLeavesParentFiles(t *testing.T) {
	cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh
vet_diagnostics_temp="$(mktemp "$TMPDIR/glade-ci-vet.XXXXXX")"
( cleanup_testlog_renderer )
test -f "$vet_diagnostics_temp"`)
	cmd.Env = ciFixtureEnv(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("subshell cleanup removed the wrapper's diagnostics: %v\n%s", err, out)
	}
}

func runLocalReleaseFixture(t *testing.T, jobs, failPackage string) (string, error, string, string) {
	t.Helper()
	return runLocalReleaseApexFixture(t, jobs, failPackage, "")
}

func runLocalReleaseApexFixture(t *testing.T, jobs, failPackage, failApexTest string) (string, error, string, string) {
	t.Helper()
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	fakeGo := filepath.Join(dir, "go")
	renderer := filepath.Join(dir, "testlog")
	artifacts := filepath.Join(dir, "artifacts")
	goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FIXTURE_CALLS"
if [[ "$1" == "vet" ]]; then exit 0; fi
if [[ "$1" == "run" || "$1" == "list" ]]; then cd "$FIXTURE_REPO_ROOT" && exec "$CI_GO_COMMAND" "$@"; fi
if [[ "$1" != "test" ]]; then exit 91; fi
apex=github.com/glade-sh/glade/internal/apextest
listing=0
run_regex=
previous=
for argument in "$@"; do
  if [[ "$argument" == "-list" ]]; then listing=1; fi
  if [[ "$previous" == "-run" ]]; then run_regex="$argument"; fi
  previous="$argument"
done
if [[ "$*" == *" ./internal/apextest"* ]]; then
  if (( listing )); then
    tr ' ' '\n' <<<"$FIXTURE_APEX_TESTS"
    printf 'ok  \t%s\t0.001s\n' "$apex"
    exit 0
  fi
  names="${run_regex#^(?:}"
  names="${names%)\$}"
  rc=0
  IFS='|' read -ra selected <<<"$names"
  for name in "${selected[@]}"; do
    action=pass
    if [[ "$name" == "$FIXTURE_FAIL_APEX_TEST" ]]; then action=fail; rc=23; fi
    printf '{"Action":"run","Package":"%s","Test":"%s"}\n' "$apex" "$name"
    printf '{"Action":"%s","Package":"%s","Test":"%s"}\n' "$action" "$apex" "$name"
  done
  if (( rc )); then printf '{"Action":"fail","Package":"%s"}\n' "$apex"; else printf '{"Action":"pass","Package":"%s"}\n' "$apex"; fi
  exit "$rc"
fi
rc=0
for argument in "$@"; do
  if [[ "$argument" == ./* ]]; then
    package="github.com/glade-sh/glade/${argument#./}"
    action=pass
    if [[ "$package" == "github.com/glade-sh/glade/internal/lwcruntime/embed" ]]; then action=skip; fi
    if [[ "$package" == "$FIXTURE_FAIL_PACKAGE" ]]; then action=fail; rc=23; fi
    printf '{"Action":"%s","Package":"%s"}\n' "$action" "$package"
  fi
done
exit "$rc"
`
	if err := os.WriteFile(fakeGo, []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(renderer, []byte("#!/usr/bin/env bash\ncat >/dev/null\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	// The package inventory query goes straight to CI_GO_COMMAND. Record each
	// one so tests can pin how many a single local-release invocation makes.
	countingGo := filepath.Join(dir, "countinggo")
	countingScript := `#!/usr/bin/env bash
if [[ "$1" == list && "$2" == -f ]]; then echo query >> "$FIXTURE_LIST_QUERIES"; fi
exec "$FIXTURE_REAL_GO" "$@"
`
	if err := os.WriteFile(countingGo, []byte(countingScript), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "ci-go-test.sh", "local-release")
	cmd.Env = append(ciFixtureEnv(t),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"FIXTURE_CALLS="+calls,
		"FIXTURE_LIST_QUERIES="+filepath.Join(dir, "list-queries"),
		"FIXTURE_REAL_GO="+realGoCommand(t),
		"FIXTURE_FAIL_PACKAGE="+failPackage,
		"FIXTURE_REPO_ROOT="+filepath.Clean(".."),
		"FIXTURE_APEX_TESTS="+fixtureApexTests,
		"FIXTURE_FAIL_APEX_TEST="+failApexTest,
		"CI_GO_COMMAND="+countingGo,
		"CI_TESTLOG_RENDERER="+renderer,
		"CI_LOCAL_RELEASE_ARTIFACT_DIR="+artifacts,
		"CI_GO_TEST_HEARTBEAT_SECONDS=1",
		"LOCAL_GO_TEST_JOBS="+jobs,
	)
	out, err := cmd.CombinedOutput()
	callData, readErr := os.ReadFile(calls)
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(out), err, string(callData), artifacts
}

// A nested local-release (for example the one the scripts package fixture
// starts) must list packages itself, so the inventory may be handed only to
// the Apex shard launches and never exported to every descendant.
func TestCILocalReleaseInventoryScopedToApexShardLaunches(t *testing.T) {
	data, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if strings.Contains(script, "export CI_LOCAL_RELEASE_INVENTORY") {
		t.Fatal("ci-go-test.sh exports the package inventory to every descendant")
	}
	start := strings.Index(script, "run_local_release_apex() {")
	end := strings.Index(script, "run_local_release() {")
	if start < 0 || end < start {
		t.Fatal("cannot locate run_local_release_apex")
	}
	apex := script[start:end]
	launch := strings.Index(apex, "CI_LOCAL_RELEASE_INVENTORY_FILE=")
	child := strings.Index(apex, `bash "${script_dir}/ci-go-test.sh" local-release-lane`)
	if launch < 0 || child < launch || !strings.Contains(apex[launch:child], "CI_LOCAL_RELEASE_INVENTORY_OWNER=") {
		t.Fatal("apex shard launch does not scope the inventory to its own command")
	}
}

func TestCILocalReleaseExecutesExactAuthoritativeInventory(t *testing.T) {
	out, err, calls, artifacts := runLocalReleaseFixture(t, "auto", "")
	if err != nil {
		t.Fatalf("local-release failed: %v\n%s", err, out)
	}
	// One invocation lists the packages once and shares that inventory with
	// every lane and shard; the live list below is the independent check.
	queries, readErr := os.ReadFile(filepath.Join(filepath.Dir(artifacts), "list-queries"))
	if readErr != nil || strings.Count(string(queries), "query") != 1 {
		t.Fatalf("package inventory queries = %q (%v), want exactly 1", queries, readErr)
	}
	packagesCommand := exec.Command("go", "list", "./...")
	packagesCommand.Dir = filepath.Clean("..")
	packages, err := packagesCommand.Output()
	if err != nil {
		t.Fatal(err)
	}
	want := make(map[string]int)
	for _, pkg := range strings.Fields(string(packages)) {
		want["./"+strings.TrimPrefix(pkg, "github.com/glade-sh/glade/")]++
	}
	seen := make(map[string]int)
	apexListed := 0
	apexRun := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(calls), "\n") {
		if !strings.HasPrefix(line, "test ") {
			continue
		}
		if strings.Contains(line, " ./internal/apextest") {
			// Apex runs as cishard shards: one discovery per shard, then exact -run chunks.
			if strings.Contains(line, "-list") {
				apexListed++
				continue
			}
			if !strings.Contains(line, "-json") || !strings.Contains(line, "-vet=off") || !strings.Contains(line, "-count=1") || !strings.Contains(line, "-timeout=90m") || strings.Contains(line, "-skip") {
				t.Fatalf("apex shard call is not exact-once JSON/no-vet with a per-shard timeout: %s", line)
			}
			start := strings.Index(line, "-run ^(?:")
			if start < 0 {
				t.Fatalf("apex shard call has no exact -run regex: %s", line)
			}
			regex := strings.Fields(line[start+len("-run "):])[0]
			for _, name := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(regex, "^(?:"), ")$"), "|") {
				apexRun[name]++
			}
			continue
		}
		if !strings.Contains(line, "-json") || !strings.Contains(line, "-vet=off") || !strings.Contains(line, "-count=1") {
			t.Fatalf("local test call is not exact-once JSON/no-vet: %s", line)
		}
		for _, field := range strings.Fields(line) {
			if strings.HasPrefix(field, "./") {
				seen[field]++
			}
		}
		if strings.Contains(line, "-skip") {
			t.Fatalf("local-release must include every test: %s", line)
		}
	}
	delete(want, "./internal/apextest")
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("local-release package executions = %#v, want %#v", seen, want)
	}
	if apexListed != 24 {
		t.Fatalf("apex shard discoveries = %d, want 24", apexListed)
	}
	wantApex := make(map[string]int)
	for _, name := range strings.Fields(fixtureApexTests) {
		wantApex[name] = 1
	}
	if !reflect.DeepEqual(apexRun, wantApex) {
		t.Fatalf("apex tests run = %#v, want each of %#v exactly once", apexRun, wantApex)
	}
	if got := strings.Count(calls, "vet -trimpath ./..."); got != 1 {
		t.Fatalf("go vet gates = %d, want 1; calls:\n%s", got, calls)
	}
	for _, tc := range []struct {
		packageArg string
		timeout    string
	}{
		{"./internal/repoguard", "-timeout=30m"},
		{"./internal/gladecli", "-timeout=90m"},
		{"./internal/sema", "-timeout=30m"},
		{"./internal/playground", "-timeout=30m"},
		{"./cmd/glade", "-timeout=70m"},
	} {
		for _, line := range strings.Split(strings.TrimSpace(calls), "\n") {
			ownsPackage := false
			for _, argument := range strings.Fields(line) {
				if argument == tc.packageArg {
					ownsPackage = true
					break
				}
			}
			if strings.HasPrefix(line, "test ") && ownsPackage && !strings.Contains(line, tc.timeout) {
				t.Fatalf("%s missing explicit %s: %s", tc.packageArg, tc.timeout, line)
			}
		}
	}
	for _, label := range []string{"guard", "cli-ui", "sema", "apex", "server-playground", "remaining"} {
		data, readErr := os.ReadFile(filepath.Join(artifacts, label, "package-summary.json"))
		if readErr != nil || !strings.Contains(string(data), `"valid": true`) {
			t.Fatalf("%s summary invalid: %v\n%s", label, readErr, data)
		}
	}
	if data, readErr := os.ReadFile(filepath.Join(artifacts, "remaining", "package-summary.json")); readErr != nil || !strings.Contains(string(data), `"github.com/glade-sh/glade/internal/ir"`) {
		t.Fatalf("no-test package summary missing: %v\n%s", readErr, data)
	}
}

func TestCILocalReleasePropagatesLaneFailureAndValidatesJobs(t *testing.T) {
	out, err, calls, _ := runLocalReleaseFixture(t, "1", "github.com/glade-sh/glade/internal/sema")
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 23 {
		t.Fatalf("failing lane status = %v, want 23\n%s", err, out)
	}
	if strings.Contains(calls, "./internal/apextest") {
		t.Fatalf("local-release continued after sema failure:\n%s", calls)
	}
	if successOutput, successErr, _, _ := runLocalReleaseFixture(t, "2", ""); successErr != nil {
		t.Fatalf("explicit local jobs did not complete: %v\n%s", successErr, successOutput)
	}
	for _, tc := range []struct {
		value string
		want  string
	}{{"1", "1"}, {"auto", "1"}, {"3", "3"}} {
		cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; local_release_jobs`)
		cmd.Env = append(ciFixtureEnv(t), "LOCAL_GO_TEST_JOBS="+tc.value)
		output, cmdErr := cmd.CombinedOutput()
		if cmdErr != nil || strings.TrimSpace(string(output)) != tc.want {
			t.Fatalf("jobs %q = %q / %v, want %q", tc.value, output, cmdErr, tc.want)
		}
	}
	cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; local_release_jobs`)
	cmd.Env = append(ciFixtureEnv(t), "LOCAL_GO_TEST_JOBS=0")
	if output, cmdErr := cmd.CombinedOutput(); cmdErr == nil || !strings.Contains(string(output), "positive integer") {
		t.Fatalf("invalid jobs accepted: %v / %s", cmdErr, output)
	}
}

// Prepare real package discovery outside the five-second worker startup window.
// A cold go list or cishard build can otherwise consume that window before
// the wrapper has an owned test process to signal.
func signalFixturePackageCommand(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh
load_package_lanes
cp "${package_test_metadata_temp}" "$1/packages"
printf '%s\n' "${package_lane_rows}" > "$1/lanes"`, "signal-fixture", dir)
	cmd.Env = append(ciFixtureEnv(t), "CI_GO_COMMAND="+realGoCommand(t))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prepare signal fixture packages: %v\n%s", err, out)
	}
	command := filepath.Join(dir, "package-command")
	writeExecutable(t, command, `#!/bin/sh
case "$1" in
  list) exec cat "${0%/*}/packages" ;;
  run) exec cat "${0%/*}/lanes" ;;
  *) exit 2 ;;
esac
`)
	return command
}

func TestCILocalReleaseSignalTerminatesOnlyOwnedChildren(t *testing.T) {
	dir := t.TempDir()
	started := filepath.Join(dir, "started")
	fakeGo := filepath.Join(dir, "go")
	renderer := filepath.Join(dir, "testlog")
	artifacts := filepath.Join(dir, "artifacts")
	goScript := `#!/usr/bin/env bash
if [[ "$1" == "vet" ]]; then exit 0; fi
if [[ "$1" == "test" ]]; then
  sleep 30 &
  : > "$FIXTURE_STARTED"
  wait
fi
`
	if err := os.WriteFile(fakeGo, []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(renderer, []byte("#!/usr/bin/env bash\nsleep 30 &\nwait\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "ci-go-test.sh", "local-release")
	cmd.Env = append(ciFixtureEnv(t),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"FIXTURE_STARTED="+started,
		"CI_GO_COMMAND="+signalFixturePackageCommand(t, dir),
		"CI_TESTLOG_RENDERER="+renderer,
		"CI_LOCAL_RELEASE_ARTIFACT_DIR="+artifacts,
		"CI_GO_TEST_HEARTBEAT_SECONDS=30",
		"LOCAL_GO_TEST_JOBS=1",
	)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	unrelated := exec.Command("sleep", "30")
	if err := unrelated.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = unrelated.Process.Kill()
		_ = unrelated.Wait()
	})
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("local-release did not start its owned test process:\n%s", output.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	descendants := descendantPIDs(t, cmd.Process.Pid)
	if len(descendants) == 0 {
		t.Fatal("local-release has no owned descendants to terminate")
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	err := cmd.Wait()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 143 {
		t.Fatalf("local-release exit = %v, want 143\n%s", err, output.String())
	}
	assertProcessesExit(t, descendants)
	pending, readErr := os.ReadFile(filepath.Join(artifacts, "guard", "package-summary.json"))
	if readErr != nil {
		t.Fatalf("read interrupted lane summary: %v", readErr)
	}
	var summary struct {
		Valid  bool     `json:"valid"`
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal(pending, &summary); err != nil {
		t.Fatalf("interrupted lane summary is not valid JSON: %v\n%s", err, pending)
	}
	if summary.Valid || !reflect.DeepEqual(summary.Errors, []string{"lane did not reach result validation"}) {
		t.Fatalf("interrupted lane summary = %+v", summary)
	}
	if err := unrelated.Process.Signal(syscall.Signal(0)); err != nil {
		t.Fatalf("unrelated process was terminated: %v", err)
	}
}

func TestCIGoTestLogAlwaysPreservesNativeStatus(t *testing.T) {
	for _, tc := range []struct {
		name       string
		nativeRC   int
		rendererRC int
		wantRC     int
		wantCalls  int
	}{
		{name: "both success", wantCalls: 6},
		{name: "native success renderer fail", rendererRC: 7, wantCalls: 6},
		{name: "native fail renderer success", nativeRC: 23, wantRC: 23, wantCalls: 1},
		{name: "both fail", nativeRC: 23, rendererRC: 7, wantRC: 23, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			fakeGo := filepath.Join(dir, "go")
			fakeRenderer := filepath.Join(dir, "testlog")
			goScript := `#!/usr/bin/env bash
if [[ "$1" == "list" ]]; then
  exit 0
fi
printf '%s\n' "$*" >> "$FIXTURE_CALLS"
printf '%s\n' '{"Action":"output","Package":"example.test/pkg","Output":"ok  example.test/pkg 0.001s\n"}'
exit "$FIXTURE_NATIVE_RC"
`
			rendererScript := `#!/usr/bin/env bash
while [[ $# -gt 0 ]]; do
  case "$1" in
    -output) output="$2"; shift 2 ;;
    *) shift ;;
  esac
done
tee "$output"
exit "$FIXTURE_RENDERER_RC"
`
			if err := os.WriteFile(fakeGo, []byte(goScript), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(fakeRenderer, []byte(rendererScript), 0o700); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "ci-go-test.sh", "core")
			cmd.Env = append(ciFixtureEnv(t),
				"PATH="+dir+":"+os.Getenv("PATH"),
				"FIXTURE_CALLS="+calls,
				fmt.Sprintf("FIXTURE_NATIVE_RC=%d", tc.nativeRC),
				fmt.Sprintf("FIXTURE_RENDERER_RC=%d", tc.rendererRC),
				"CI_TESTLOG_RENDERER="+fakeRenderer,
				"CI_GO_COMMAND="+realGoCommand(t),
				"CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"),
				"CI_GO_TEST_HEARTBEAT_SECONDS=1",
			)
			out, err := cmd.CombinedOutput()
			gotRC := 0
			if err != nil {
				exitErr, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("wrapper error = %v\n%s", err, out)
				}
				gotRC = exitErr.ExitCode()
			}
			if gotRC != tc.wantRC {
				t.Fatalf("wrapper status = %d, want native status %d\n%s", gotRC, tc.wantRC, out)
			}
			callData, readErr := os.ReadFile(calls)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if got := strings.Count(string(callData), "test -json"); got != tc.wantCalls {
				t.Fatalf("native test calls = %d, want %d; calls:\n%s", got, tc.wantCalls, callData)
			}
			wantVisualforceCalls := 0
			if tc.nativeRC == 0 {
				wantVisualforceCalls = 1
			}
			if got := strings.Count(string(callData), "./internal/visualforce"); got != wantVisualforceCalls {
				t.Errorf("Visualforce calls = %d, want %d after native status %d; calls:\n%s", got, wantVisualforceCalls, tc.nativeRC, callData)
			}
			if tc.rendererRC != 0 && !strings.Contains(string(out), "renderer failed with status 7") {
				t.Fatalf("renderer failure was not logged:\n%s", out)
			}
		})
	}
}

func TestCIGoTestLogRejectsRawArtifactWriterFailure(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	fakeGo := filepath.Join(dir, "go")
	fakeRenderer := filepath.Join(dir, "testlog")
	fakeTee := filepath.Join(dir, "tee")
	goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FIXTURE_CALLS"
printf '%s\n' '{"Action":"output","Package":"example.test/pkg","Output":"ok  example.test/pkg 0.001s\n"}'
`
	if err := os.WriteFile(fakeGo, []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeRenderer, []byte("#!/usr/bin/env bash\ncat >/dev/null\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeTee, []byte("#!/usr/bin/env bash\ncat >/dev/null\nexit 9\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "ci-go-test.sh", "core")
	cmd.Env = append(ciFixtureEnv(t),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"FIXTURE_CALLS="+calls,
		"CI_TESTLOG_RENDERER="+fakeRenderer,
		"CI_GO_COMMAND="+realGoCommand(t),
		"CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"),
		"CI_GO_TEST_HEARTBEAT_SECONDS=1",
	)
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 9 {
		t.Fatalf("wrapper exit = %v, want raw artifact writer status 9\n%s", err, out)
	}
	callData, readErr := os.ReadFile(calls)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if got := strings.Count(string(callData), "test -json"); got != 1 {
		t.Fatalf("native test calls = %d, want fail-fast 1; calls:\n%s", got, callData)
	}
	if !strings.Contains(string(out), "raw event writer failed with status 9") {
		t.Fatalf("raw artifact writer failure was not explicit:\n%s", out)
	}
}

func TestCIApexShardLogUsesQuietRendererOnce(t *testing.T) {
	dir := t.TempDir()
	renderer := filepath.Join(dir, "testlog")
	if err := os.WriteFile(renderer, []byte("#!/usr/bin/env bash\ncat >/dev/null\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CI_TESTLOG_RENDERER", renderer)
	events := `{"Action":"output","Package":"` + fixturePackage + `","Test":"TestAlpha","Output":"=== RUN   TestAlpha\n"}` + "\n" +
		`{"Action":"output","Package":"` + fixturePackage + `","Test":"TestAlpha","Output":"    alpha_test.go:9: successful detail\n"}` + "\n" +
		passEvent("TestAlpha")
	out, err, artifacts := runApexShardFixture(t, "0", "TestAlpha\nTestBeta\nok  \t"+fixturePackage+"\n", 0, validFixturePlan(), 0, events, 0)
	if err != nil {
		t.Fatalf("apex shard failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "successful detail") || strings.Contains(out, `"Action"`) {
		t.Fatalf("Apex shard bypassed quiet renderer:\n%s", out)
	}
	calls, readErr := os.ReadFile(filepath.Join(filepath.Dir(artifacts), "calls"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if got := strings.Count(string(calls), "test -json"); got != 1 {
		t.Fatalf("Apex native JSON executions = %d, want 1; calls:\n%s", got, calls)
	}
}

func TestCIGoTestLogPreservesOriginalExitCodeAndRunsOnce(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	rendererArgs := filepath.Join(dir, "renderer-args")
	fakeGo := filepath.Join(dir, "go")
	fakeRenderer := filepath.Join(dir, "testlog")
	artifactDir := filepath.Join(dir, "artifacts")
	goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FIXTURE_CALLS"
if [[ "$1" == "test" ]]; then
  printf '%s\n' '{"Action":"output","Package":"example.test/pkg","Test":"TestFailure","Output":"    failure_test.go:17: deliberate failure\n"}'
  exit 23
fi
`
	rendererScript := `#!/usr/bin/env bash
printf '%s\n' "$*" > "$FIXTURE_RENDERER_ARGS"
output=
while [[ $# -gt 0 ]]; do
  case "$1" in
    -output) output="$2"; shift 2 ;;
    *) shift ;;
  esac
done
tee "$output"
exit "${FIXTURE_RENDERER_RC:-0}"
`
	if err := os.WriteFile(fakeGo, []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeRenderer, []byte(rendererScript), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "ci-go-test.sh", "core")
	cmd.Env = append(ciFixtureEnv(t),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"FIXTURE_CALLS="+calls,
		"FIXTURE_RENDERER_ARGS="+rendererArgs,
		"FIXTURE_RENDERER_RC=7",
		"CI_TESTLOG_RENDERER="+fakeRenderer,
		"CI_GO_COMMAND="+realGoCommand(t),
		"CI_GO_TEST_ARTIFACT_DIR="+artifactDir,
		"CI_GO_TEST_HEARTBEAT_SECONDS=1",
		"CI_VERBOSE=1",
	)
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 23 {
		t.Fatalf("wrapper exit = %v, want 23\n%s", err, out)
	}
	callData, readErr := os.ReadFile(calls)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if got := strings.Count(string(callData), "test -json"); got != 1 {
		t.Fatalf("underlying JSON test executions = %d, want 1; calls:\n%s", got, callData)
	}
	entries, readErr := os.ReadDir(artifactDir)
	if readErr != nil {
		t.Fatalf("read artifact directory: %v", readErr)
	}
	if len(entries) != 1 {
		t.Fatalf("raw artifacts = %d, want 1", len(entries))
	}
	raw, readErr := os.ReadFile(filepath.Join(artifactDir, entries[0].Name()))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(raw), "deliberate failure") {
		t.Fatalf("raw artifact omitted failure output:\n%s", raw)
	}
	args, readErr := os.ReadFile(rendererArgs)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(args), "-verbose") {
		t.Fatalf("CI_VERBOSE=1 did not reach renderer: %s", args)
	}
	if !strings.Contains(string(out), "renderer failed with status 7") {
		t.Fatalf("renderer failure was not explicit:\n%s", out)
	}
}

func TestCIGoTestLogSignalsTerminateOwnedChildren(t *testing.T) {
	for _, tc := range []struct {
		name       string
		signal     syscall.Signal
		wantRC     int
		jsonRunner bool
	}{
		{name: "ordinary heartbeat TERM", signal: syscall.SIGTERM, wantRC: 143},
		{name: "ordinary heartbeat INT", signal: syscall.SIGINT, wantRC: 130},
		{name: "JSON pipeline TERM", signal: syscall.SIGTERM, wantRC: 143, jsonRunner: true},
		{name: "JSON pipeline INT", signal: syscall.SIGINT, wantRC: 130, jsonRunner: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			worker := filepath.Join(dir, "worker")
			fakeGo := filepath.Join(dir, "go")
			fakeRenderer := filepath.Join(dir, "renderer")
			started := filepath.Join(dir, "started")
			workerScript := "#!/usr/bin/env bash\nsleep 30 &\n: > \"$FIXTURE_STARTED\"\nwait\n"
			rendererScript := "#!/usr/bin/env bash\nsleep 30 &\nwait\n"
			for path, body := range map[string]string{worker: workerScript, fakeGo: workerScript, fakeRenderer: rendererScript} {
				if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
					t.Fatal(err)
				}
			}

			var cmd *exec.Cmd
			if tc.jsonRunner {
				cmd = exec.Command("bash", "ci-go-test.sh", "core")
				cmd.Env = append(ciFixtureEnv(t), "CI_GO_COMMAND="+signalFixturePackageCommand(t, dir))
			} else {
				cmd = exec.Command("bash", "-c", `source ./ci-go-test.sh; run_with_heartbeat "fixture heartbeat" "$1"`, "signal-fixture", worker)
				cmd.Env = ciFixtureEnv(t)
			}
			cmd.Env = append(cmd.Env,
				"PATH="+dir+":"+os.Getenv("PATH"),
				"FIXTURE_STARTED="+started,
				"CI_TESTLOG_RENDERER="+fakeRenderer,
				"CI_GO_TEST_ARTIFACT_DIR="+filepath.Join(dir, "artifacts"),
				"CI_GO_TEST_HEARTBEAT_SECONDS=30",
			)
			var output bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &output
			unrelated := exec.Command("sleep", "30")
			if err := unrelated.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_ = unrelated.Process.Kill()
				_ = unrelated.Wait()
			})
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			descendants := waitForDescendants(t, cmd.Process.Pid, 4, started)
			if err := cmd.Process.Signal(tc.signal); err != nil {
				t.Fatal(err)
			}
			err := cmd.Wait()
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != tc.wantRC {
				t.Fatalf("wrapper exit = %v, want %d\n%s", err, tc.wantRC, output.String())
			}
			assertProcessesExit(t, descendants)
			if err := unrelated.Process.Signal(syscall.Signal(0)); err != nil {
				t.Fatalf("unrelated process was terminated: %v", err)
			}
		})
	}
}

func TestCIGoTestLogCancellationKillsReplacementChild(t *testing.T) {
	dir := t.TempDir()
	worker := filepath.Join(dir, "worker.py")
	pgrep := filepath.Join(dir, "pgrep")
	realPgrep, err := exec.LookPath("pgrep")
	if err != nil {
		t.Fatal(err)
	}
	const workerScript = `from pathlib import Path
import os
import subprocess
import time

state = Path(__file__).parent
first = subprocess.Popen(['/bin/sleep', '30'])
(state / 'worker.pid').write_text(str(os.getpid()))
(state / 'started').touch()
while not (state / 'snapshot').exists():
    time.sleep(0.01)
replacement = subprocess.Popen(['/bin/sleep', '30'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
(state / 'replacement.tmp').write_text(str(replacement.pid))
(state / 'replacement.tmp').rename(state / 'replacement')
first.wait()
replacement.wait()
`
	const pgrepScript = `#!/usr/bin/env bash
children=$("$FIXTURE_REAL_PGREP" "$@") || exit "$?"
state=${0%/*}
# Start the replacement after capturing the worker's children, before
# discovery receives the old list. Both wrapper versions reach this point.
if [[ "$2" == "$(cat "$state/worker.pid")" ]]; then
	: > "$state/snapshot"
	for ((attempt=0; attempt<100; attempt++)); do
		if [[ -s "$state/replacement" ]]; then break; fi
		/bin/sleep 0.01
	done
fi
printf '%s\n' "$children"
`
	for path, body := range map[string]string{worker: workerScript, pgrep: pgrepScript} {
		if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; run_with_heartbeat "replacement fixture" python3 "$1"`, "signal-fixture", worker)
	cmd.Env = append(ciFixtureEnv(t), "PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_REAL_PGREP="+realPgrep, "CI_GO_TEST_HEARTBEAT_SECONDS=30")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	waitForDescendants(t, cmd.Process.Pid, 4, filepath.Join(dir, "started"))
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	var exitErr *exec.ExitError
	if err := cmd.Wait(); !errors.As(err, &exitErr) || exitErr.ExitCode() != 143 {
		t.Fatalf("wrapper exit = %v, want 143\n%s", err, output.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "replacement"))
	if err != nil {
		t.Fatalf("fixture did not start a replacement child: %v\n%s", err, output.String())
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil || pid <= 0 {
		t.Fatalf("invalid replacement PID %q", data)
	}
	t.Cleanup(func() {
		if child, err := os.FindProcess(pid); err == nil {
			_ = child.Kill()
		}
	})
	status, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	if err != nil && (!errors.As(err, &exitErr) || exitErr.ExitCode() != 1) {
		t.Fatalf("check replacement child %d: %v", pid, err)
	}
	if err == nil && !strings.HasPrefix(strings.TrimSpace(string(status)), "Z") {
		t.Fatalf("replacement child %d survived wrapper cancellation with state %s", pid, status)
	}
}

func waitForDescendants(t *testing.T, root, minimum int, started string) []int {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(started); err == nil {
			if pids := descendantPIDs(t, root); len(pids) >= minimum {
				return pids
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("process %d did not start %d descendants", root, minimum)
	return nil
}

func descendantPIDs(t *testing.T, root int) []int {
	t.Helper()
	out, err := exec.Command("pgrep", "-P", strconv.Itoa(root)).Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return nil
		}
		t.Fatalf("pgrep children of %d: %v", root, err)
	}
	var descendants []int
	for _, field := range strings.Fields(string(out)) {
		pid, err := strconv.Atoi(field)
		if err != nil {
			t.Fatalf("parse child pid %q: %v", field, err)
		}
		descendants = append(descendants, pid)
		descendants = append(descendants, descendantPIDs(t, pid)...)
	}
	return descendants
}

func assertProcessesExit(t *testing.T, pids []int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var alive []int
		for _, pid := range pids {
			if processAlive(pid) {
				alive = append(alive, pid)
			}
		}
		if len(alive) == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	var alive []int
	for _, pid := range pids {
		if processAlive(pid) {
			alive = append(alive, pid)
		}
	}
	t.Fatalf("owned processes survived wrapper signal: %v", alive)
}

func TestCILocalReleaseDataWeaveDeferralsAreExactAndVisible(t *testing.T) {
	identities := [][2]string{
		{"internal/dataweave", "TestNativeEngineVersion"},
		{"internal/dataweave", "TestNativeEngineSourceAndDenials"},
		{"internal/dataweave", "TestNativeEngineExplicitProjectModules"},
		{"internal/dataweave", "TestNativeEngineTypedApexInputsAndOutput"},
		{"internal/dataweave", "TestNativeEngineUnprovedJavaOutputIsHostError"},
		{"internal/dataweave", "TestNativeEngineQueryRelationshipWriterBoundary"},
		{"internal/dataweave", "TestNativeEngineExtendedTypedValues"},
		{"internal/apextest", "TestRunDataWeaveSourceSourceNames"},
		{"internal/apextest", "TestRunDataWeaveSourceChangedSource"},
		{"internal/apextest", "TestRunDataWeaveSourceBuiltinImports"},
		{"internal/apextest", "TestRunDataWeaveSourceRestrictedWordsInLiterals"},
		{"internal/apextest", "TestRunDataWeaveSourceLocalFunctionShadow"},
		{"internal/apextest", "TestRunDataWeaveSourceReadURLDeadBranch"},
		{"internal/apextest", "TestRunDataWeaveSourceEnvironmentDeadBranch"},
		{"internal/apextest", "TestRunDataWeaveSourceReadURLAlias"},
		{"internal/apextest", "TestRunDataWeaveSourceEnvironmentAlias"},
		{"internal/apextest", "TestRunDataWeaveSourceProjectModule"},
		{"internal/apextest", "TestRunDataWeaveTypedAdmitted"},
		{"internal/apextest", "TestRunDataWeaveTypedCsvVersionMatrix"},
		{"internal/apextest", "TestRunDataWeaveResourceNamespaceVisibility"},
		{"internal/apextest", "TestRunC5BulkTypedProof"},
		{"internal/apextest", "TestRunC5LegacyAdmitted"},
		{"internal/apextest", "TestRunC5QueryProvenanceAdmitted"},
		{"internal/vm", "TestExecDataWeaveScriptResultCarriers"},
		{"internal/vm", "TestNestedSOQLAPIVersion66"},
		{"internal/vm", "TestNestedSOQLAPIVersion65ThrowsDataWeaveScriptException"},
		{"internal/vm", "TestExecDataWeaveScriptErrorThrowsScriptException"},
		{"internal/vm", "TestExecDataWeaveExcelOutputErrorThrowsScriptException"},
		{"internal/vm", "TestExecDataWeaveMultipleInputsReturnsXMLString"},
		{"internal/vm", "TestExecDataWeaveJsonDateFormatPreservesRecipeFieldOrder"},
		{"internal/vm", "TestExecDataWeaveRecipeConversionsReturnStructuredValues"},
		{"internal/vm", "TestDataWeaveRejectedOverloadIsUncatchable"},
		{"internal/apextest", "TestRunDataWeaveScriptResourceExecutesRuntimeStub"},
		{"internal/dataweave", "TestNativeEngineResourceLanguageLevel"},
	}
	inputs := []string{"GLADE_DATAWEAVE_TEST_EXECUTABLE", "GLADE_DATAWEAVE_APEX_TEST_HOME"}
	check := func(t *testing.T, identity [2]string, configured bool, action, terminal string, valid bool, deferred int, override ...string) {
		t.Helper()
		dir := t.TempDir()
		pkg := "github.com/glade-sh/glade/" + identity[0]
		events, metadata, summaryPath := filepath.Join(dir, "events.json"), filepath.Join(dir, "metadata"), filepath.Join(dir, "summary.json")
		cause := "set GLADE_DATAWEAVE_TEST_EXECUTABLE to the built glade-dataweave helper"
		if identity[0] == "internal/apextest" {
			cause = "requires explicitly installed DataWeave toolchain"
		}
		if len(override) != 0 {
			cause = override[0]
		}
		rows := ""
		if cause != "" {
			rows += fmt.Sprintf("{\"Action\":\"output\",\"Package\":%q,\"Test\":%q,\"Output\":%q}\n", pkg, identity[1], "    fixture_test.go:51: "+cause+"\n")
		}
		rows += fmt.Sprintf("{\"Action\":%q,\"Package\":%q,\"Test\":%q}\n", action, pkg, identity[1])
		if terminal != "" {
			rows += fmt.Sprintf("{\"Action\":%q,\"Package\":%q}\n", terminal, pkg)
		}
		if err := os.WriteFile(events, []byte(rows), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(metadata, []byte(pkg+"\thas-tests\n"), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; validate_local_release_package_summary lane fixture "$1" "$2" "$3" "$4"`, "fixture", events, summaryPath, metadata, "./"+identity[0])
		cmd.Env = ciFixtureEnv(t)
		for _, name := range inputs {
			value := ""
			if configured {
				value = "/configured"
			}
			cmd.Env = append(cmd.Env, name+"="+value)
		}
		output, err := cmd.CombinedOutput()
		if (err == nil) != valid {
			t.Fatalf("valid=%v err=%v output=%s", valid, err, output)
		}
		raw, err := os.ReadFile(summaryPath)
		if err != nil {
			t.Fatal(err)
		}
		var summary struct {
			Valid    bool                                                 `json:"valid"`
			Deferred []struct{ Package, Test, Reason, SkipReason string } `json:"deferred"`
		}
		if err := json.Unmarshal(raw, &summary); err != nil {
			t.Fatal(err)
		}
		if summary.Valid != valid || len(summary.Deferred) != deferred {
			t.Fatalf("summary=%s", raw)
		}
		if deferred != 0 {
			entry := summary.Deferred[0]
			if entry.Package != pkg || entry.Test != identity[1] || entry.SkipReason != cause || !strings.Contains(entry.Reason, "missing explicit prerequisites") || !strings.Contains(string(output), entry.Reason) {
				t.Fatalf("deferral not visible: %s / %s", raw, output)
			}
		}
	}
	for _, identity := range identities {
		t.Run(identity[1], func(t *testing.T) { check(t, identity, false, "skip", "pass", true, 1) })
	}
	base := identities[0]
	t.Run("unknown skip rejected", func(t *testing.T) { check(t, [2]string{base[0], "TestUnknown"}, false, "skip", "pass", false, 0) })
	t.Run("subtest skip rejected", func(t *testing.T) { check(t, [2]string{base[0], base[1] + "/nested"}, false, "skip", "pass", false, 0) })
	t.Run("configured skip rejected", func(t *testing.T) { check(t, base, true, "skip", "pass", false, 0) })
	t.Run("configured failure rejected", func(t *testing.T) { check(t, base, true, "fail", "fail", false, 0) })
	t.Run("missing input failure rejected", func(t *testing.T) { check(t, base, false, "fail", "fail", false, 0) })
	t.Run("missing package result rejected", func(t *testing.T) { check(t, base, false, "skip", "", false, 1) })
	t.Run("unrelated skip cause rejected", func(t *testing.T) { check(t, base, false, "skip", "pass", false, 0, "unrelated runtime problem") })
	t.Run("missing skip cause rejected", func(t *testing.T) { check(t, base, false, "skip", "pass", false, 0, "") })
	t.Run("test failure despite package pass rejected", func(t *testing.T) { check(t, base, false, "fail", "pass", false, 0) })
	for _, identity := range identities {
		t.Run(identity[1]+" configured skip rejected", func(t *testing.T) { check(t, identity, true, "skip", "pass", false, 0) })
		t.Run(identity[1]+" missing input failure rejected", func(t *testing.T) { check(t, identity, false, "fail", "fail", false, 0) })
	}

}

func TestCIApexShardDataWeaveDeferrals(t *testing.T) {
	const deferred = "TestRunDataWeaveSourceSourceNames"
	const reason = "requires explicitly installed DataWeave toolchain"
	for _, tc := range []struct {
		name, test, cause, home string
		valid                   bool
	}{
		{"missing prerequisite", deferred, reason, "", true},
		{"configured prerequisite", deferred, reason, "/configured", false},
		{"wrong reason", deferred, "unrelated runtime problem", "", false},
		{"unrelated test", "TestUnrelated", reason, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GLADE_DATAWEAVE_APEX_TEST_HOME", tc.home)
			events := fmt.Sprintf("{\"Action\":\"output\",\"Package\":%q,\"Test\":%q,\"Output\":%q}\n", fixturePackage, tc.test, "    fixture_test.go:1: "+tc.cause+"\n") +
				fmt.Sprintf("{\"Action\":\"skip\",\"Package\":%q,\"Test\":%q}\n{\"Action\":\"pass\",\"Package\":%q}\n", fixturePackage, tc.test, fixturePackage)
			plan := strings.ReplaceAll(validFixturePlan(), "TestAlpha", tc.test)
			out, err, artifacts := runApexShardFixture(t, "0", tc.test+"\nTestBeta\n", 0, plan, 0, events, 0)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v\n%s", tc.valid, err, out)
			}
			if !tc.valid {
				return
			}
			var summary struct {
				Valid            bool
				Passed, Deferred []string
			}
			data, err := os.ReadFile(filepath.Join(artifacts, "validation-summary.json"))
			if err != nil || json.Unmarshal(data, &summary) != nil || !summary.Valid || len(summary.Passed) != 0 || !reflect.DeepEqual(summary.Deferred, []string{deferred}) {
				t.Fatalf("deferral must remain separate from passes: %v %s", err, data)
			}
			if !strings.Contains(out, "missing explicit prerequisites: GLADE_DATAWEAVE_APEX_TEST_HOME") {
				t.Fatalf("missing visible deferral reason: %s", out)
			}
		})
	}
}

func TestCIApexHistoryDeferralsKeepHistoryIncomplete(t *testing.T) {
	const deferred = "TestRunDataWeaveSourceSourceNames"
	for _, tc := range []struct {
		name, test, cause, home string
		valid                   bool
	}{
		{"missing prerequisite", deferred, "requires explicitly installed DataWeave toolchain", "", true},
		{"configured prerequisite", deferred, "requires explicitly installed DataWeave toolchain", "/configured", false},
		{"wrong reason", deferred, "unrelated failure", "", false},
		{"unrelated test", "TestUnrelated", "requires explicitly installed DataWeave toolchain", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GLADE_DATAWEAVE_APEX_TEST_HOME", tc.home)
			fixture := newApexHistoryFixtureWithCount(t, 4, [2]float64{0, 0})
			// Use the last name to keep discovery and shard order canonical.
			for _, dir := range fixture.shards {
				for _, name := range []string{"discovery.txt", "plan.json", "selected-shard.json", "validation-summary.json", "events.json"} {
					path := filepath.Join(dir, name)
					data, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "TestHistory003", tc.test)), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			dir := fixture.shards[1]
			writeJSONFixture(t, filepath.Join(dir, "validation-summary.json"), map[string]any{
				"valid": true, "expected": []string{"TestHistory002", tc.test}, "passed": []string{"TestHistory002"}, "deferred": []string{tc.test}, "errors": []string{},
			})
			events := fmt.Sprintf("{\"Action\":\"pass\",\"Package\":%q,\"Test\":\"TestHistory002\",\"Elapsed\":0}\n", fixturePackage) +
				fmt.Sprintf("{\"Action\":\"output\",\"Package\":%q,\"Test\":%q,\"Output\":%q}\n", fixturePackage, tc.test, "    fixture_test.go:1: "+tc.cause+"\n") +
				fmt.Sprintf("{\"Action\":\"skip\",\"Package\":%q,\"Test\":%q}\n{\"Action\":\"pass\",\"Package\":%q}\n", fixturePackage, tc.test, fixturePackage)
			if err := os.WriteFile(filepath.Join(dir, "events.json"), []byte(events), 0o600); err != nil {
				t.Fatal(err)
			}
			out, err := runApexHistoryRefresh(t, fixture)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v\n%s", tc.valid, err, out)
			}
			if !tc.valid {
				if _, err := os.Stat(fixture.output); !os.IsNotExist(err) {
					t.Fatalf("invalid history survived: %v", err)
				}
				return
			}
			var history struct {
				Complete bool
				Tests    []struct{ Name string }
			}
			data, err := os.ReadFile(fixture.output)
			if err != nil || json.Unmarshal(data, &history) != nil || history.Complete || len(history.Tests) != 3 {
				t.Fatalf("deferred history must remain incomplete: %v %s", err, data)
			}
			for _, test := range history.Tests {
				if test.Name == deferred {
					t.Fatalf("deferred test acquired a fabricated duration: %s", data)
				}
			}
			if !strings.Contains(out, "using deterministic scheduling fallback") {
				t.Fatalf("missing fallback explanation: %s", out)
			}
		})
	}
}

func TestCIRemainingGoSeparatesVisualforceBudgetAndPreservesFailures(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		remaining, visualforce int
		want                   int
	}{
		{"pass", 0, 0, 0}, {"remaining fails", 23, 0, 23},
		{"Visualforce fails", 0, 29, 29}, {"both fail", 23, 29, 23},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			goScript := `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FIXTURE_CALLS"
printf '%s\n' '{"Action":"pass","Package":"fixture"}'
if [[ "$*" == *"./internal/visualforce"* ]]; then exit "$FIXTURE_VISUALFORCE_RC"; fi
exit "$FIXTURE_REMAINING_RC"
`
			for name, body := range map[string]string{"go": goScript, "testlog": "#!/usr/bin/env bash\ncat >/dev/null\n"} {
				writeApexFixtureExecutable(t, filepath.Join(dir, name), body)
			}
			cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; package_lane_rows=$'remaining-go\t./internal/soql\nremaining-go\t./internal/visualforce'; run_package_lane remaining-go test 20m`)
			cmd.Env = append(ciFixtureEnv(t), "PATH="+dir+":"+os.Getenv("PATH"),
				"CI_TESTLOG_RENDERER="+filepath.Join(dir, "testlog"), "CI_GO_TEST_ARTIFACT_DIR="+dir,
				"FIXTURE_CALLS="+filepath.Join(dir, "calls"),
				fmt.Sprintf("FIXTURE_REMAINING_RC=%d", tc.remaining), fmt.Sprintf("FIXTURE_VISUALFORCE_RC=%d", tc.visualforce))
			out, err := cmd.CombinedOutput()
			if tc.want == 0 && err != nil {
				t.Fatalf("lane failed: %v\n%s", err, out)
			} else if tc.want != 0 {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.want {
					t.Fatalf("lane status = %v, want %d\n%s", err, tc.want, out)
				}
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			want := "test -json -vet=off -trimpath -timeout=20m ./internal/soql\ntest -json -vet=off -trimpath -timeout=70m ./internal/visualforce\n"
			if err != nil || string(calls) != want {
				t.Fatalf("package ownership/timeouts changed: %v\n%s", err, calls)
			}
			for _, name := range []string{"test-remaining-go.json", "test-remaining-go-visualforce.json"} {
				if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || len(data) == 0 {
					t.Fatalf("raw event artifact %s missing: %v", name, err)
				}
			}
		})
	}
}

func TestCILocalReleaseApexShardFailurePropagates(t *testing.T) {
	out, err, _, artifacts := runLocalReleaseApexFixture(t, "2", "", "TestApexGolf")
	if err == nil {
		t.Fatalf("local-release passed with a failing Apex test:\n%s", out)
	}
	data, readErr := os.ReadFile(filepath.Join(artifacts, "apex", "package-summary.json"))
	if readErr != nil || strings.Contains(string(data), `"valid": true`) {
		t.Fatalf("failed Apex lane left a valid summary: %v\n%s", readErr, data)
	}
}

func TestCILocalReleaseApexCoverageRejectsMissingAndDuplicateTests(t *testing.T) {
	write := func(dir, name string, value any) {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	build := func(shards [][]string, discovered []string) string {
		root := t.TempDir()
		for index, tests := range shards {
			dir := filepath.Join(root, fmt.Sprintf("apex-%d", index))
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "discovery.txt"), []byte(strings.Join(discovered, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			write(dir, "selected-shard.json", map[string]any{"tests": tests})
			write(dir, "validation-summary.json", map[string]any{"valid": true, "passed": tests})
			write(dir, "package-summary.json", map[string]any{"valid": true})
		}
		return root
	}
	check := func(root string, count int) error {
		cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; validate_local_release_apex_coverage "$1" "$2" "$1/apex/package-summary.json"`, "check", root, fmt.Sprint(count))
		cmd.Env = ciFixtureEnv(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, out)
		}
		return nil
	}
	all := []string{"TestA", "TestB", "TestC", "TestD"}
	if err := check(build([][]string{{"TestA", "TestB"}, {"TestC", "TestD"}}, all), 2); err != nil {
		t.Fatalf("complete coverage rejected: %v", err)
	}
	if err := check(build([][]string{{"TestA", "TestB"}, {"TestC"}}, all), 2); err == nil || !strings.Contains(err.Error(), "discovered tests in no shard: TestD") {
		t.Fatalf("missing test accepted: %v", err)
	}
	if err := check(build([][]string{{"TestA", "TestB"}, {"TestB", "TestC", "TestD"}}, all), 2); err == nil || !strings.Contains(err.Error(), "more than one shard: TestB") {
		t.Fatalf("duplicated test accepted: %v", err)
	}
	if err := check(build([][]string{{"TestA", "TestB"}, {"TestC", "TestD", "TestE"}}, all), 2); err == nil || !strings.Contains(err.Error(), "not discovered: TestE") {
		t.Fatalf("extra test accepted: %v", err)
	}
	if err := check(build([][]string{{"TestA", "TestB"}}, all), 2); err == nil || !strings.Contains(err.Error(), "shard 1: unreadable result") {
		t.Fatalf("missing shard accepted: %v", err)
	}
}

func TestCILocalReleaseApexSizing(t *testing.T) {
	sizing := func(shards string, env ...string) (string, error) {
		cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; local_release_apex_sizing "$1"`, "check", shards)
		clean := []string{}
		for _, kv := range ciFixtureEnv(t) {
			switch strings.SplitN(kv, "=", 2)[0] {
			case "GOMAXPROCS", "LOCAL_GO_TEST_JOBS", "LOCAL_RELEASE_CPUS", "LOCAL_RELEASE_CORES_PER_SHARD", "CI_LOCAL_RELEASE_APEX_TIMEOUT":
				continue
			}
			clean = append(clean, kv)
		}
		cmd.Env = append(clean, env...)
		var stdout strings.Builder
		var stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil {
			return stderr.String(), err
		}
		return strings.TrimSpace(stdout.String()) + "|" + strings.TrimSpace(stderr.String()), nil
	}
	for _, tc := range []struct {
		name   string
		shards string
		env    []string
		want   string
	}{
		// jobs gomaxprocs timeout | warning
		{"4 cores: one hosted-sized shard at a time", "6", []string{"LOCAL_RELEASE_CPUS=4"}, "1 4 90m|"},
		{"8 cores: two shards of 4", "6", []string{"LOCAL_RELEASE_CPUS=8"}, "2 4 90m|"},
		{"16 cores: four shards of 4", "6", []string{"LOCAL_RELEASE_CPUS=16"}, "4 4 90m|"},
		{"64 cores never exceed the shard count", "6", []string{"LOCAL_RELEASE_CPUS=64"}, "6 4 90m|"},
		{"2 shards cap jobs", "2", []string{"LOCAL_RELEASE_CPUS=16"}, "2 4 90m|"},
		{"2 cores: one job, timeout scaled by 4/2", "6", []string{"LOCAL_RELEASE_CPUS=2"}, "1 4 180m|"},
		{"3 cores: timeout rounds up", "6", []string{"LOCAL_RELEASE_CPUS=3"}, "1 4 120m|"},
		{"explicit GOMAXPROCS sizes the jobs", "6", []string{"LOCAL_RELEASE_CPUS=8", "GOMAXPROCS=2"}, "4 2 90m|"},
		{"explicit timeout wins", "6", []string{"LOCAL_RELEASE_CPUS=2", "CI_LOCAL_RELEASE_APEX_TIMEOUT=45m"}, "1 4 45m|"},
		{"cores per shard override", "6", []string{"LOCAL_RELEASE_CPUS=12", "LOCAL_RELEASE_CORES_PER_SHARD=2"}, "6 2 90m|"},
		{"explicit jobs within the CPUs, no warning", "6", []string{"LOCAL_RELEASE_CPUS=8", "LOCAL_GO_TEST_JOBS=2"}, "2 4 90m|"},
		{"explicit jobs bounded by shards", "2", []string{"LOCAL_RELEASE_CPUS=8", "LOCAL_GO_TEST_JOBS=99"}, "2 4 90m|"},
		{"oversubscribing override warns", "6", []string{"LOCAL_RELEASE_CPUS=8", "LOCAL_GO_TEST_JOBS=4"}, "4 4 90m|[ci] warning: 4 shard jobs x GOMAXPROCS=4 oversubscribe 8 CPUs; shards may exceed 90m"},
	} {
		got, err := sizing(tc.shards, tc.env...)
		if err != nil || got != tc.want {
			t.Fatalf("%s: got %q / %v, want %q", tc.name, got, err, tc.want)
		}
	}
	for _, env := range [][]string{{"LOCAL_GO_TEST_JOBS=0"}, {"LOCAL_GO_TEST_JOBS=x"}, {"LOCAL_RELEASE_CORES_PER_SHARD=0"}, {"GOMAXPROCS=0"}, {"CI_LOCAL_RELEASE_APEX_TIMEOUT=90"}} {
		if out, err := sizing("6", env...); err == nil {
			t.Fatalf("invalid %v accepted: %s", env, out)
		}
	}
	// Hosted runners do not use this sizing: their shards run apex-shard in
	// apex-ci mode with the workflow's own GOMAXPROCS and the unchanged 90m.
	body, err := os.ReadFile("ci-go-test.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := string(body)
	for _, want := range []string{
		"if [[ \"${mode}\" == \"apex-ci\" ]]; then\n\t\ttest_args=(-count=1 -timeout=90m)",
		"if [[ \"${mode}\" == \"local-release\" ]]; then\n\t\ttest_args=(-count=1 -timeout=\"${CI_LOCAL_RELEASE_APEX_TIMEOUT:-90m}\")",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("shard timeout wiring missing %q", want)
		}
	}
	// The local default is the Required CI Apex matrix count: fewer shards
	// would put more of the package behind each 90m shard timeout than CI does.
	workflow, err := os.ReadFile("../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	defaultCmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; local_release_apex_shards`)
	defaultCmd.Env = append(ciFixtureEnv(t), "CI_LOCAL_RELEASE_APEX_SHARDS=")
	if out, err := defaultCmd.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "24" ||
		!strings.Contains(string(workflow), `CI_APEXTEST_SHARDS: "24"`) {
		t.Fatalf("default local Apex shards = %q / %v, want the CI count 24", out, err)
	}
	for _, shards := range []string{"1", "3", "8", "x"} {
		cmd := exec.Command("bash", "-c", `source ./ci-go-test.sh; local_release_apex_shards`)
		cmd.Env = append(ciFixtureEnv(t), "CI_LOCAL_RELEASE_APEX_SHARDS="+shards)
		if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "must be 2, 6, 12, 16, or 24") {
			t.Fatalf("shard count %s accepted: %v / %s", shards, err, out)
		}
	}
}

func TestCISemaShardCountsFuzzFunctionsAsTopLevelTests(t *testing.T) {
	plan := `{"version":1,"package":"` + semaFixturePackage + `","historyUsed":false,"shards":[{"index":0,"tests":["FuzzAlpha","TestAlpha"],"estimatedDurationMillis":0,"regex":"^(?:FuzzAlpha|TestAlpha)$"},{"index":1,"tests":["TestBeta"],"estimatedDurationMillis":0,"regex":"^(?:TestBeta)$"}]}`
	events := semaPassEvent("FuzzAlpha") + semaPassEvent("TestAlpha")
	out, err, artifacts, _ := runSemaShardFixture(t, "0", "FuzzAlpha\nTestAlpha\nTestBeta\nok  \t"+semaFixturePackage+"\n", plan, events, 0)
	if err != nil {
		t.Fatalf("sema shard with Fuzz test failed: %v\n%s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(artifacts, "validation-summary.json"))
	if err != nil || !strings.Contains(string(b), `"valid": true`) && !strings.Contains(string(b), `"valid":true`) {
		t.Fatalf("invalid sema summary %s err=%v", b, err)
	}
	// A Fuzz result that was not selected is still an extra result.
	out, err, _, _ = runSemaShardFixture(t, "1", "FuzzAlpha\nTestAlpha\nTestBeta\nok  \t"+semaFixturePackage+"\n", plan, semaPassEvent("TestBeta")+semaPassEvent("FuzzAlpha"), 0)
	if err == nil {
		t.Fatalf("unselected Fuzz result accepted:\n%s", out)
	}
}
