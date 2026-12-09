package apextest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

const scalarCastFixture = "testdata/conformance/g2p_scalar_casts"

type scalarCastCase struct {
	line                                   int
	probe, api, route, variant, body, want string
}

func (c scalarCastCase) class() string {
	return "G4CastP" + strings.TrimPrefix(c.probe, "R3G4-") + "V" + strings.TrimSuffix(c.api, ".0") + c.variant
}

func TestG2PScalarCastsNativeConformance(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(scalarCastFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 569 || lines[0] != "probe\tapi\troute\tvariant\tsource\tobservation" {
		t.Fatalf("invalid cast fixture, got %d lines", len(lines))
	}
	byAPI := map[string][]scalarCastCase{}
	for i, line := range lines[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 6 {
			t.Fatalf("invalid cast fixture line %d", i+2)
		}
		c := scalarCastCase{i + 2, cells[0], cells[1], cells[2], cells[3], cells[4], cells[5]}
		byAPI[c.api] = append(byAPI[c.api], c)
	}
	for v := 49; v <= 68; v++ {
		api := strconv.Itoa(v) + ".0"
		t.Run(api, func(t *testing.T) { replayScalarCastVersion(t, v, byAPI[api]) })
	}
}

func replayScalarCastVersion(t *testing.T, version int, cases []scalarCastCase) {
	t.Helper()
	major := strconv.Itoa(version)
	api := major + ".0"
	edge := "50"
	if version < 62 {
		edge = "68"
	}
	load := func(name, v string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(scalarCastFixture, "source", name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.NewReplacer("__API__", v, "__EDGE__", edge).Replace(string(b))
	}
	classes := map[string]string{}
	apis := map[string]string{}
	for _, v := range []string{major, edge} {
		name := "G4CastCore" + v
		classes[name] = load("helper.cls", v)
		apis[name] = v + ".0"
	}
	objects := map[string]string{}
	for _, name := range []string{"G4CastRecord__c", "G4CastSetting__c", "G4CastCatalog__mdt", "G4CastSignal__e"} {
		objects[name] = load(name+".object-meta.xml", major)
	}
	developer := nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`}
	metadata := developer
	if version >= 50 {
		metadata.triggers = map[string]string{"G4CastTrigger" + major: load("trigger.trigger", major)}
	}
	sources := map[string]string{}
	var selected []string
	wrap := func(c scalarCastCase) string {
		return "@IsTest private class " + c.class() + " { @IsTest static void observe() {\n" + sources[c.body] + "\n} }"
	}
	for _, c := range cases {
		sources[c.body] = load(c.body, major)
		if c.route == "saved" && !strings.HasPrefix(c.want, "compile: ") {
			classes[c.class()] = wrap(c)
			selected = append(selected, c.class())
		}
	}
	idx := nativeBoundaryIndexWithClassAPIs(t, api, classes, objects, apis, metadata)
	if idx.HasErrors() {
		t.Fatalf("invalid fixture: %v", idx.Diagnostics)
	}
	if !slices.Contains(idx.OrgShapeFeatures, project.PlainDeveloperObjectShape) {
		t.Fatalf("expected plain Developer shape, got %v", idx.OrgShapeFeatures)
	}
	if a := sema.Analyze(idx); a.HasErrors() {
		t.Fatalf("saved class compilation: %v", a.Diagnostics)
	}
	saved := map[string]string{}
	result := Run(idx, Options{SelectedClasses: selected, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
	for _, s := range result.Suites {
		for _, tc := range s.Cases {
			if tc.Problem == nil || tc.Problem.Type != "System.AssertException" {
				t.Fatalf("%s observation missing: %+v", tc.ClassName, tc.Problem)
			}
			saved[tc.ClassName] = tc.Problem.Message
		}
	}
	org := capturedFixtureOrg(t, idx, api)
	rt := CompileProjectRuntimeForRequest(idx)
	runner := newConformanceRunner(t, idx, conformanceRunnerOptions{Org: &org, RequestRuntime: &rt})
	for _, c := range cases {
		t.Run(c.probe+"/"+c.route+"/"+c.variant, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", c.probe, scalarCastFixture, c.line, c.route, c.api)
			t.Log(citation)
			body := sources[c.body]
			if want, ok := strings.CutPrefix(c.want, "compile: "); ok {
				var analysis sema.Result
				if c.route == "saved" {
					isolated := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{c.class(): wrap(c)}, nil, nil, developer)
					analysis = sema.Analyze(isolated)
				} else {
					analysis = sema.AnalyzeAnonymous(idx, body, api)
				}
				if !analysis.HasErrors() {
					t.Fatalf("%s: expected compile error %q", citation, want)
				}
				for _, d := range analysis.Diagnostics {
					if d.NativeMessage == want || d.Message == want {
						return
					}
				}
				t.Fatalf("%s: expected %q, got %v", citation, want, analysis.Diagnostics)
			}
			observation := saved[c.class()]
			if c.route == "anonymous" {
				a := sema.AnalyzeAnonymous(idx, body, api)
				if a.HasErrors() {
					t.Fatalf("%s: %v", citation, a.Diagnostics)
				}
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", citation, err)
				}
				_, err = runner.execute(program)
				var runtimeErr *vm.RuntimeError
				if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.AssertException" {
					t.Fatalf("%s: %v", citation, err)
				}
				observation = runtimeErr.ExceptionMessage()
			}
			_, payload, ok := strings.Cut(observation, "G4CAST|")
			if !ok {
				t.Fatalf("%s: missing observation in %q", citation, observation)
			}
			var got map[string][]string
			if err := json.Unmarshal([]byte(payload), &got); err != nil {
				t.Fatalf("%s: %v", citation, err)
			}
			// The native capture sorts case labels within each observation.
			for _, labels := range got {
				slices.Sort(labels)
			}
			want := map[string][]string{}
			for _, group := range strings.Split(c.want, "; ") {
				keys, value, ok := strings.Cut(group, "=")
				if !ok {
					t.Fatalf("%s: invalid observation %q", citation, group)
				}
				want[value] = strings.Split(keys, ",")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: native %v, Glade %v", citation, want, got)
			}
		})
	}
}
