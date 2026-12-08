package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/vm"
)

func TestNamedLookupMatrixNative(t *testing.T) {
	const dir = "testdata/conformance"
	classBody := func(path string) string {
		source := strings.TrimSpace(readFixtureFile(t, filepath.Join(dir, path)))
		_, body, ok := strings.Cut(source, "\n")
		if !ok || !strings.HasSuffix(body, "\n}") {
			t.Fatalf("invalid Apex class in %s", path)
		}
		return strings.TrimSuffix(body, "\n}")
	}
	const class = "NamedLookupProbe"
	source := "@IsTest private class " + class + " {\n" + strings.Join([]string{
		classBody("lookup_describe_version_facets/LookupDescribeFacets.cls"),
		classBody("g3fix_058_field_names/FieldNamesProbe.cls"),
		strings.TrimSpace(readFixtureFile(t, filepath.Join(dir, "g3fix_058_identity/runIdentity.apex"))),
		classBody("g3fix_058_setup/SetupProbe.cls"),
	}, "\n\n") + "\n}"
	type runKey struct{ api, route, method string }
	wants := map[runKey][]string{}
	add := func(api, route, method string, lines ...string) {
		key := runKey{api, route, method}
		wants[key] = append(wants[key], lines...)
	}
	rows := func(family string) [][]string {
		values, err := readTSV(filepath.Join(dir, family, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		return values[1:]
	}
	for _, r := range rows("g3fix_058_setup/serial") {
		add(r[0], "default", "runSetup", "SETUP058|"+r[1]+"|"+r[2])
	}
	for _, r := range rows("g3fix_058_field_names") {
		add(r[0], "default", "runFields", "FIELD-ORDER/"+r[1]+"/"+r[2], "FIELD-NAMES/"+r[1]+"/"+r[3], "FIELDS/"+r[1]+"/"+r[4])
	}
	facetNames := strings.Fields("relationshipOrder relationshipName cascadeDelete restrictedDelete namePointing idLookup groupable sortable filterable accessible createable updateable nillable permissionable defaultedOnCreate writeRequiresMasterRead custom type soapType")
	for _, r := range rows("lookup_describe_version_facets") {
		prefix := "G3058/" + r[1] + "/"
		if r[2] == "null" {
			add(r[0], "default", "runDescribe", prefix+"missing")
			continue
		}
		var facets map[string]json.RawMessage
		if err := json.Unmarshal([]byte(r[2]), &facets); err != nil {
			t.Fatal(err)
		}
		var flags []string
		for _, name := range facetNames {
			value, ok := facets[name]
			if !ok {
				t.Fatalf("missing native facet %s on %s", name, r[1])
			}
			flags = append(flags, string(value))
		}
		add(r[0], "default", "runDescribe", prefix+"flags/["+strings.Join(flags, ",")+"]", prefix+"refs/"+r[3])
	}
	for _, r := range rows("g3fix_058_identity") {
		add(r[0], r[1], "runIdentity", r[2])
	}
	for _, r := range rows("g3fix_058_controls") {
		if route, ok := strings.CutPrefix(r[1], "tab-"); ok {
			add(r[0], route, "runIdentity", r[3])
		}
	}

	for _, route := range []string{"default", "AppOnly", "TabOnly", "AppOneTab", "granted"} {
		t.Run(route, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(dir, "case159_component_tab_identity/project/force-app"), filepath.Join(root, "force-app"))
			base := filepath.Join(root, "force-app/main/default")
			copyTreePlain(t, filepath.Join(dir, "shapemisc_capture/project/force-app/main/default/objects/ProbeList__c"), filepath.Join(base, "objects/ProbeList__c"))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"Conformance"}`)
			writeFile(t, filepath.Join(base, "classes", class+".cls"), source)
			if route != "default" {
				const grant = "LookupTabAccess"
				var settings strings.Builder
				if route != "TabOnly" {
					settings.WriteString("<applicationVisibilities><application>RoadClassic</application><visible>true</visible></applicationVisibilities>")
				}
				settings.WriteString("<label>Lookup Tab Access</label>")
				tabs := []string{"RoadLwc", "RoadLwcAgain", "RoadLwcTwo", "RoadAura", "RoadAuraTwo"}
				if route == "AppOneTab" {
					tabs = tabs[:1]
				}
				if route != "AppOnly" {
					for _, tab := range tabs {
						fmt.Fprintf(&settings, "<tabSettings><tab>%s</tab><visibility>Visible</visibility></tabSettings>", tab)
					}
				}
				writeFile(t, filepath.Join(base, "permissionsets", grant+".permissionset-meta.xml"), `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">`+settings.String()+"</PermissionSet>")
				writeCapturedAssignments(t, root, grant)
			}
			for major := 50; major <= 68; major++ {
				api := fmt.Sprintf("%d.0", major)
				writeFile(t, filepath.Join(base, "classes", class+".cls-meta.xml"), gapClassMeta(api))
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				got := map[string][]string{}
				opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) { got[method] = slices.Clone(lines) }}
				methods := []string{"runDescribe", "runFields", "runIdentity", "runSetup"}
				if route != "default" {
					opts.SelectedMethod = "runIdentity"
					methods = []string{"runIdentity"}
				}
				result := Run(loadTestIndex(t, root), opts)
				if result.Summary().Passed != len(methods) {
					t.Fatalf("API %s: %+v", api, result.Summary())
				}
				for _, method := range methods {
					want := wants[runKey{api, route, method}]
					actual := got[method]
					if method == "runIdentity" {
						actual = namedLookupWireDebug(api, actual)
					}
					if len(want) == 0 || len(want) != len(actual) {
						t.Errorf("API %s %s returned %d debug rows, native %d", api, method, len(actual), len(want))
						continue
					}
					for i, line := range want {
						if actual[i] != line {
							t.Errorf("API %s %s row %d: got %q, native %q", api, method, i, actual[i], line)
						}
					}
				}
			}
		})
	}
}

// The native exception and tab rows retain the USER_DEBUG wire encoding.
func namedLookupWireDebug(api string, messages []string) []string {
	var result vm.Result
	for _, message := range messages {
		result.DebugEvents = append(result.DebugEvents, vm.DebugEvent{Message: message})
	}
	var payloads []string
	for line := range strings.SplitSeq(apexlog.Format(&result, nil, apexlog.Options{APIVersion: api}), "\n") {
		if _, event, ok := strings.Cut(line, "|USER_DEBUG|"); ok {
			_, message, ok := strings.Cut(event, "|DEBUG|")
			if ok {
				payloads = append(payloads, message)
			}
		}
	}
	return payloads
}

func TestNamedLookupControlsNative(t *testing.T) {
	const dir = "testdata/conformance"
	rows, err := readTSV(filepath.Join(dir, "g3fix_058_controls/org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ api, probe string }
	want := map[key][]string{}
	for _, r := range rows[1:] {
		k := key{r[0], r[1]}
		want[k] = append(want[k], strings.ReplaceAll(r[3], "&#124;", "|"))
	}
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	copyTreePlain(t, filepath.Join(dir, "shapemisc_capture/project/force-app/main/default/objects/ProbeList__c"), filepath.Join(base, "objects/ProbeList__c"))
	for _, obj := range []string{"GateDirect", "GateActivity"} {
		enabled := "<enableActivities>false</enableActivities>"
		if obj == "GateActivity" {
			enabled = "<enableActivities>true</enableActivities>"
		}
		writeFile(t, filepath.Join(base, "objects", obj+"__c", obj+"__c.object-meta.xml"), gapObject(obj, enabled))
	}
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"Conformance"}`)
	probes := []string{"Access", "Object", "Extra", "Modes", "Financial", "Required"}
	var classes []string
	for _, probe := range probes {
		class := "Lookup" + probe
		classes = append(classes, class)
		copyTreePlain(t, filepath.Join("testdata/lookup_describe_controls", class+".cls"), filepath.Join(base, "classes", class+".cls"))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
		for _, class := range classes {
			writeFile(t, filepath.Join(base, "classes", class+".cls-meta.xml"), gapClassMeta(api))
		}
		got := map[string][]string{}
		opts := Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1, debugSink: func(class, _ string, lines []string) { got[strings.TrimPrefix(class, "Lookup")] = slices.Clone(lines) }}
		result := Run(loadTestIndex(t, root), opts)
		if result.Summary().Passed != len(probes) {
			t.Fatalf("API %s: %+v", api, result.Summary())
		}
		for _, probe := range probes {
			expected := want[key{api, probe}]
			actual := got[probe]
			// The profile query does not specify ORDER BY. Compare the observations
			// for each principal in their original order.
			if probe == "Access" {
				byProfile := func(a, b string) int {
					return strings.Compare(strings.SplitN(a, "/", 3)[1], strings.SplitN(b, "/", 3)[1])
				}
				slices.SortStableFunc(expected, byProfile)
				slices.SortStableFunc(actual, byProfile)
			}
			if len(expected) == 0 || len(expected) != len(actual) {
				t.Errorf("API %s %s returned %d rows, native %d", api, probe, len(actual), len(expected))
				continue
			}
			for i, line := range expected {
				if actual[i] != line {
					t.Errorf("API %s %s row %d: got %q, native %q", api, probe, i, actual[i], line)
				}
			}
		}
	}
}

func TestSavedPrivacyPolicyInsertLimits(t *testing.T) {
	const source = `@IsTest private class PrivacyLimits {
		@IsTest static void probe() {
			SObject policy = Schema.getGlobalDescribe().get('PrivacyPolicyDefinition').newSObject(null, true);
			try {
				Database.SaveResult result = Database.insert(policy, false);
				System.debug(result.getErrors()[0].getStatusCode());
			} catch (TypeException e) { System.debug(e.getTypeName()); }
			System.debug(Limits.getDmlStatements());
			System.debug(Limits.getDmlRows());
		}
	}`
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			lines, problem := runTier2SavedProbe(t, api, map[string]string{"PrivacyLimits": source}, "PrivacyLimits", "probe")
			if problem != nil || !slices.Equal(lines, []string{"CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", "1", "1"}) {
				t.Errorf("refusal, DML statements and rows = %v (problem %v)", lines, problem)
			}
		})
	}
}
