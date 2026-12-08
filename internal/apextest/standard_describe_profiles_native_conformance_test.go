package apextest

import (
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestStandardDescribeProfileNativeFields(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/"
	var plan struct {
		Samples               map[string][]string
		HistoricalExtraFields []struct{ Object, Field string } `json:"historical_extra_fields"`
	}
	raw, err := os.ReadFile(dir + "cases.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.HistoricalExtraFields) != 416 {
		t.Fatal("incomplete field recapture case table")
	}
	for _, api := range []string{"62", "67"} {
		t.Run(api+"/storage-describe", func(t *testing.T) {
			file, err := os.Open(dir + "P0/api" + api + "/granted/describes.json.gz")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			stream, err := gzip.NewReader(file)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			var bundle struct {
				Describes map[string]struct{ Fields []struct{ Name string } }
			}
			if err := json.NewDecoder(stream).Decode(&bundle); err != nil {
				t.Fatal(err)
			}
			wanted := map[string]map[string]bool{}
			for object, sampleFields := range plan.Samples {
				wanted[object] = map[string]bool{}
				for _, field := range sampleFields {
					if field != "*" {
						wanted[object][field] = true
					}
				}
			}
			for _, row := range plan.HistoricalExtraFields {
				if wanted[row.Object] == nil {
					wanted[row.Object] = map[string]bool{}
				}
				wanted[row.Object][row.Field] = true
			}
			for object, fields := range wanted {
				t.Run(object, func(t *testing.T) {
					captured, observed := bundle.Describes[object]
					if !observed {
						t.Log("no successful object describe in this profile; field gates remain unproven")
						return
					}
					native := standardDescribeNativeFieldMembership(t, dir, api, object, captured.Fields)
					definition, _ := storage.StandardObjectDefinition(object)
					storage.EnsureStandardObjectFieldsForFeatures(&definition, nil)
					var mismatches []string
					for field := range fields {
						_, local := storage.ResolveFieldName(definition, "", field)
						if local != native[field] {
							mismatches = append(mismatches, fmt.Sprintf("%s: native=%t Glade=%t", field, native[field], local))
						}
					}
					if len(mismatches) != 0 {
						sort.Strings(mismatches)
						t.Fatalf("%d captured field mismatches: %s", len(mismatches), strings.Join(mismatches, "; "))
					}
				})
			}
		})
	}
}

type standardDescribeObservation struct {
	line                                                int
	SourceSHA256                                        string `json:"source_sha256"`
	ID, API, Route, Context, Source, ClassName, Message string
	Compiled                                            bool
}

func standardDescribeObservations(t *testing.T) []standardDescribeObservation {
	t.Helper()
	return standardDescribeProfileObservations(t, "P0")
}

func standardDescribeProfileObservations(t *testing.T, profile string) []standardDescribeObservation {
	t.Helper()
	dir := filepath.Join("testdata/conformance/standard_describe_profiles", profile)
	var observations []standardDescribeObservation
	for _, api := range []string{"62", "67"} {
		for _, context := range []string{"default", "granted"} {
			raw, err := os.ReadFile(filepath.Join(dir, "api"+api, context, "slices.json"))
			if err != nil {
				t.Fatal(err)
			}
			var rows []standardDescribeObservation
			if err := json.Unmarshal(raw, &rows); err != nil {
				t.Fatal(err)
			}
			observations = append(observations, rows...)
		}
	}
	name := "org.tsv"
	if profile != "P0" {
		name = "slice-org.tsv"
	}
	file, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != "api,context,route,id,compiled,message,source_sha256" {
		t.Fatal("invalid native describe observations")
	}
	// At the additional source APIs the probe changes only the class name.
	// The anonymous body is identical. Each row carries its own source digest.
	templates := map[[3]string]standardDescribeObservation{}
	for _, obs := range observations {
		if obs.API == "62.0" && obs.Route != "test-runner" {
			templates[[3]string{obs.Context, obs.Route, obs.ID}] = obs
		}
	}

	original := observations
	observations = nil
	seen := map[string]bool{}
	for i, cols := range rows[1:] {
		var row standardDescribeObservation
		api, context, route, id := cols[0], cols[1], cols[2], cols[3]
		if api == "62.0" || api == "67.0" {
			if len(original) == 0 {
				t.Fatalf("unexpected native row %d", i+2)
			}
			row, original = original[0], original[1:]
			want := []string{row.API, row.Context, row.Route, row.ID, strconv.FormatBool(row.Compiled), row.Message, row.SourceSHA256}
			if strings.Join(cols, "\t") != strings.Join(want, "\t") {
				t.Fatalf("native row %d differs from captured source", i+2)
			}
		} else {
			major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
			if profile != "P0" || err != nil || major < 50 || major > 68 || api != fmt.Sprintf("%d.0", major) {
				t.Fatalf("unexpected native source API %s in row %d", api, i+2)
			}
			sourceRoute := route
			if route == "test-runner" {
				sourceRoute = "named"
			}
			template, ok := templates[[3]string{context, sourceRoute, id}]
			if !ok {
				t.Fatalf("unknown describe probe %s/%s/%s in row %d", context, route, id, i+2)
			}
			row = template
			row.API, row.Route = api, route
			if row.ClassName != "" {
				row.ClassName = strings.Replace(row.ClassName, "DescribeSlice62", fmt.Sprintf("DescribeSlice%d", major), 1)
				row.Source = strings.ReplaceAll(row.Source, template.ClassName, row.ClassName)
			}
			row.Compiled, err = strconv.ParseBool(cols[4])
			if err != nil || cols[4] != strconv.FormatBool(row.Compiled) {
				t.Fatalf("invalid compile outcome in row %d", i+2)
			}
			row.Message, row.SourceSHA256 = cols[5], cols[6]
		}
		key := strings.Join(cols[:4], "/")
		if seen[key] || row.Source == "" {
			t.Fatalf("duplicate or empty native source: %s", key)
		}
		digest := sha256.Sum256([]byte(row.Source))
		if hex.EncodeToString(digest[:]) != row.SourceSHA256 {
			t.Fatalf("captured source changed: %s", key)
		}
		seen[key] = true
		row.line = i + 2
		observations = append(observations, row)
	}
	if len(original) != 0 {
		t.Fatal("incomplete native describe observations")
	}
	return observations
}

func TestStandardDescribeProfileNativeCaptureIntegrity(t *testing.T) {
	for _, profile := range []string{"P0", "P11"} {
		t.Run(profile, func(t *testing.T) {
			rows := standardDescribeProfileObservations(t, profile)
			for major := 50; major <= 68; major++ {
				if profile == "P11" && major != 62 && major != 67 {
					continue
				}
				api := fmt.Sprintf("%d.0", major)
				for _, context := range []string{"default", "granted"} {
					anonymous, named, runnable, executed := 0, 0, 0, 0
					for _, row := range rows {
						if row.API != api || row.Context != context {
							continue
						}
						switch row.Route {
						case "anonymous":
							anonymous++
						case "named":
							named++
							if row.Compiled {
								runnable++
							}
						case "test-runner":
							executed++
						default:
							t.Fatalf("unknown captured route: %s", row.Route)
						}
					}
					want := 15
					if context == "granted" {
						want = 21
					}
					if anonymous != want || named != want || executed != runnable || runnable == 0 {
						t.Fatalf("incomplete %s/%s route matrix: anonymous=%d named=%d runnable=%d executed=%d", api, context, anonymous, named, runnable, executed)
					}
				}
			}

		})
	}
}

// Each permission assignment applies to all slices in one source API and context.
func runStandardDescribeSlices(t *testing.T, run func(*testing.T, []standardDescribeObservation, nativeBoundaryMetadata)) {
	t.Helper()
	grant, err := os.ReadFile("testdata/conformance/standard_describe_profiles/P0/setup/StandardDescribeAccess.permissionset-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	for rows := standardDescribeObservations(t); len(rows) > 0; {
		first := rows[0]
		n := 1
		for n < len(rows) && rows[n].API == first.API && rows[n].Context == first.Context {
			n++
		}
		t.Run(first.API+"/"+first.Context, func(t *testing.T) {
			setup := nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":[],"settings":{}}`}
			if first.Context == "granted" {
				setup.permissionSets = map[string]string{"StandardDescribeAccess": string(grant)}
			}
			run(t, rows[:n], setup)
		})
		rows = rows[n:]
	}
}

func TestStandardDescribeProfileNativeCompile(t *testing.T) {
	runStandardDescribeSlices(t, func(t *testing.T, rows []standardDescribeObservation, setup nativeBoundaryMetadata) {
		api := rows[0].API
		anonymousIndex := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil, setup)
		org := capturedFixtureOrg(t, anonymousIndex, api)
		machine := vm.New(nil)
		machine.SetOrg(&org)
		for _, row := range rows {
			if row.Route == "test-runner" {
				continue
			}
			t.Run(row.Route+"/"+row.ID, func(t *testing.T) {
				index := anonymousIndex
				var analysis sema.Result
				if row.Route == "anonymous" {
					index = sema.WithoutAnonymousHiddenFields(index, machine.AnonymousPolicyHiddenFields(api, row.Source))
					analysis = sema.AnalyzeAnonymousWithAccess(index, row.Source, api, false, machine.AnonymousConstructorFieldHidden)
				} else {
					index = nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{row.ClassName: row.Source}, nil, nil, setup)
					analysis = sema.Analyze(index)
				}
				compiled := !index.HasErrors() && !analysis.HasErrors()
				if compiled != row.Compiled {
					t.Fatalf("org.tsv:%d native compiled=%t (%s); Glade compiled=%t: %v %v", row.line, row.Compiled, row.Message, compiled, index.Diagnostics, analysis.Diagnostics)
				}
				if !compiled {
					problems := analysis.Diagnostics
					if len(index.Diagnostics) != 0 {
						problems = index.Diagnostics
					}
					if len(problems) == 0 || cmp.Or(problems[0].NativeMessage, problems[0].Message) != row.Message {
						t.Errorf("org.tsv:%d native compile error %q; Glade %v", row.line, row.Message, problems)
					}
				}
			})
		}
	})
}

func TestStandardDescribeProfileNativeAnonymousRuntime(t *testing.T) {
	runStandardDescribeSlices(t, func(t *testing.T, rows []standardDescribeObservation, setup nativeBoundaryMetadata) {
		api := rows[0].API
		index := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil, setup)
		org := capturedFixtureOrg(t, index, api)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		for _, row := range rows {
			if row.Route != "anonymous" || !row.Compiled {
				continue
			}
			t.Run(row.ID, func(t *testing.T) {
				program, err := vm.CompileAnonymousWithOptions(row.Source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				want := "RESULT|" + row.Message
				if len(result.Debug) != 1 || result.Debug[0] != want {
					t.Fatalf("org.tsv:%d native %q; Glade %v", row.line, want, result.Debug)
				}
			})
		}
	})
}

func TestStandardDescribeProfileNativeProjectTestRunner(t *testing.T) {
	runStandardDescribeSlices(t, func(t *testing.T, rows []standardDescribeObservation, setup nativeBoundaryMetadata) {
		classes := map[string]string{}
		for _, row := range rows {
			if row.Route == "test-runner" {
				classes[row.ClassName] = row.Source
			}
		}
		index := nativeBoundaryIndexWithClassAPIs(t, rows[0].API, classes, nil, nil, setup)
		analysis := sema.Analyze(index)
		if index.HasErrors() || analysis.HasErrors() {
			t.Fatalf("native project compiled; Glade rejected: %v %v", index.Diagnostics, analysis.Diagnostics)
		}
		result := Run(index, Options{NoDiskCache: true, Parallelism: 1})
		if len(result.Suites) != len(classes) {
			t.Fatalf("expected %d native suites, got %+v", len(classes), result.Summary())
		}
		observed := map[string]string{}
		for _, suite := range result.Suites {
			if len(suite.Cases) != 1 || suite.Cases[0].MethodName != "sample" {
				t.Fatalf("expected exactly one sample in %s", suite.Name)
			}
			problem := suite.Cases[0].Problem
			if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
				t.Fatalf("%s missing native probe assertion: %+v", suite.Name, problem)
			}
			observed[suite.Name] = problem.Message
		}
		for _, row := range rows {
			if row.Route == "test-runner" && !strings.HasSuffix(observed[row.ClassName], "OBSERVED|"+row.Message) {
				t.Errorf("org.tsv:%d %s native OBSERVED|%s; Glade %s", row.line, row.ID, row.Message, observed[row.ClassName])
			}
		}
	})
}

func TestIdentityFieldOnShadowingContactClass(t *testing.T) {
	index := standardDescribeDeclaredBoundaryIndex(t, "56.0", map[string]string{
		"Contact": `public class Contact {
			public String GenderIdentity = 'local';
			public String get(String key) { return GenderIdentity; }
		}`,
		"ShadowTest": `@IsTest private class ShadowTest {
			@IsTest static void read() { System.assertEquals('local', new Contact().get('GenderIdentity')); }
		}`,
	}, nil)
	run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("project-defined Contact field: %+v", run.Suites)
	}
}

// Named Apex can expose non-permissionable fields omitted by granted REST.
// Use positive observations from both routes; REST absence is not a rejection.
func standardDescribeNativeFieldMembership(t *testing.T, dir, api, object string, fields []struct{ Name string }) map[string]bool {
	t.Helper()
	native := map[string]bool{}
	for _, field := range fields {
		native[field.Name] = true
	}
	file, err := os.Open(filepath.Join(dir, "P0", "api"+api, "default", "named-fields.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		if row[0] == object && row[1] != "" && row[2] == "true" {
			native[row[1]] = true
		}
	}

	return native
}

func TestCollaborationGroupNativeNamedFieldMap(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles"
	const source = `@IsTest private class GroupFieldsProbe {
		@IsTest static void sample() {
			Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get('CollaborationGroup').getDescribe().fields.getMap();
			System.assert(fields.containsKey('Id'));
			System.assert(!fields.containsKey('G3MissingField__c'));
			List<String> names = new List<String>();
			for (Schema.SObjectField field : fields.values()) names.add(field.getDescribe().getName());
			System.debug(JSON.serialize(names));
		}
	}`
	for _, version := range []string{"62", "67"} {
		t.Run(version, func(t *testing.T) {
			want := standardDescribeNativeFieldMembership(t, dir, version, "CollaborationGroup", nil)
			debug, problem := runTier2SavedProbe(t, version+".0", map[string]string{"GroupFieldsProbe": source}, "GroupFieldsProbe", "sample")
			if problem != nil || len(debug) != 1 {
				t.Fatalf("missing field list: debug %v, problem %+v", debug, problem)
			}
			var got []string
			if err := json.Unmarshal([]byte(debug[0]), &got); err != nil {
				t.Fatal(err)
			}
			slices.Sort(got)
			if native := slices.Sorted(maps.Keys(want)); !slices.Equal(got, native) {
				t.Errorf("field names: got %v, want %v", got, native)
			}
		})
	}
}

func TestStandardDescribeProfileNativeNamedMapMembershipRoutes(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/"
	for _, api := range []string{"62", "67"} {
		t.Run(api+"/named-map-versus-rest", func(t *testing.T) {
			file, err := os.Open(dir + "P0/api" + api + "/default/named-fields.tsv")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			reader := csv.NewReader(file)
			reader.Comma = '\t'
			rows, err := reader.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			observed := false
			for _, row := range rows[1:] {
				if row[0] == "Opportunity" && row[1] == "IqScore" && row[2] == "true" {
					observed = true
				}
			}
			if !observed {
				t.Fatal("missing native named-map presence row")
			}
			// An empty REST field list cannot disprove a captured named-map field.
			fields := standardDescribeNativeFieldMembership(t, dir, api, "Opportunity", nil)
			if !fields["IqScore"] {
				t.Fatal("REST absence incorrectly overrides native named-map presence for Opportunity.IqScore")
			}
			if fields["SyntheticAbsentField"] {
				t.Fatal("uncaptured field became present")
			}
			summary, err := os.Open(dir + "P0/historical-extra-fields.tsv")
			if err != nil {
				t.Fatal(err)
			}
			defer summary.Close()
			reader = csv.NewReader(summary)
			reader.Comma = '\t'
			rows, err = reader.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(rows[0], ",") != "api,object,field,rest_observation,named_map_present,effective_membership" {
				t.Fatal("historical summary must preserve both REST absence and named-map presence")
			}
			found := false
			for _, row := range rows[1:] {
				if row[0] == api+".0" && row[1] == "Opportunity" && row[2] == "IqScore" {
					found = true
					if row[3] != "absent-from-granted-describe" || row[4] != "true" || row[5] != "present" {
						t.Fatalf("incorrect named-only historical summary: %v", row)
					}
				}
			}
			if !found {
				t.Fatal("missing historical IqScore observation")
			}

		})
	}
}

func TestStandardDescribeProfileNativeExportPrivacyRoutes(t *testing.T) {
	var paths []string
	err := filepath.WalkDir("testdata/conformance/standard_describe_profiles", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == "describes.json.gz" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no describe exports")
	}
	for _, path := range paths {
		t.Run(strings.TrimSuffix(path, "/describes.json.gz"), func(t *testing.T) {
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			stream, err := gzip.NewReader(file)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			var bundle struct{ Describes map[string]json.RawMessage }
			if err := json.NewDecoder(stream).Decode(&bundle); err != nil {
				t.Fatal(err)
			}
			for object, body := range bundle.Describes {
				if strings.Contains(string(body), ".scratch.my.salesforce.com") || strings.Contains(string(body), ".scratch.my.site.com") {
					t.Errorf("%s retains a scratch hostname in describe metadata", object)
				}
			}
		})
	}
}

func TestStandardDescribeProfileNativeFeatureCaptureMatrix(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/"
	file, err := os.Open(dir + "profile-status.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 14 {
		t.Fatalf("expected thirteen profiles, got %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			if row[1] != "captured" {
				t.Fatalf("profile remains %s", row[1])
			}
			definition, err := os.ReadFile(filepath.Join(dir, "profiles", row[0]+".json"))
			if err != nil {
				t.Fatal(err)
			}
			digest := sha256.Sum256(definition)
			if len(row) != 11 || row[5] != hex.EncodeToString(digest[:]) {
				t.Fatal("profile definition is not bound to the captured status")
			}
			if _, err := os.Stat(dir + row[0] + "/org.tsv"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Feature deltas are observations between isolated orgs, not runtime gate rules.
func TestStandardDescribeProfileNativeFeatureSetDifferences(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/"
	file, err := os.Open(dir + "feature-set-differences.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || strings.Join(rows[0], ",") != "api,profile,baseline_profile,route,object,field,change" {
		t.Fatal("missing feature set differences")
	}
	actual := map[string]bool{}
	for _, row := range rows[1:] {
		key := strings.Join(row, "\t")
		if actual[key] {
			t.Fatalf("duplicate delta %s", key)
		}
		actual[key] = true
	}
	expected := map[string]bool{}
	for _, api := range []string{"62", "67"} {
		for _, route := range []string{"anonymous-default", "anonymous-granted", "named-default", "effective-membership"} {
			base := standardDescribeProfileFieldSet(t, dir, "P0", api, route)
			for _, profile := range []string{"P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9", "P10", "P11", "PU"} {
				t.Run(api+"/"+profile+"/"+route, func(t *testing.T) {
					baselineProfile := "P0"
					baseline := base
					if profile == "P10" {
						baselineProfile = "P4"
						baseline = standardDescribeProfileFieldSet(t, dir, baselineProfile, api, route)
					}
					fields := standardDescribeProfileFieldSet(t, dir, profile, api, route)
					for field := range fields {
						if !baseline[field] {
							expected[api+".0\t"+profile+"\t"+baselineProfile+"\t"+route+"\t"+field+"\tadded"] = true
						}
					}
					for field := range baseline {
						if !fields[field] {
							expected[api+".0\t"+profile+"\t"+baselineProfile+"\t"+route+"\t"+field+"\tremoved"] = true
						}
					}
				})
			}
		}
	}
	for row := range expected {
		if !actual[row] {
			t.Errorf("missing observed difference: %s", row)
		}
	}
	for row := range actual {
		if !expected[row] {
			t.Errorf("unbacked difference: %s", row)
		}
	}
}

func standardDescribeProfileFieldSet(t *testing.T, dir, profile, api, route string) map[string]bool {
	t.Helper()
	context, name := "default", "apex-fields.tsv"
	if route == "anonymous-granted" {
		context = "granted"
	}
	if route == "named-default" || route == "effective-membership" {
		name = "named-fields.tsv"
	}
	file, err := os.Open(filepath.Join(dir, profile, "api"+api, context, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]bool{}
	objects := map[string]bool{}
	for _, row := range rows[1:] {
		objects[row[0]] = true
		if row[2] == "true" && row[1] != "" {
			fields[row[0]+"\t"+row[1]] = true
		}
	}
	if route == "effective-membership" {
		bundleFile, err := os.Open(filepath.Join(dir, profile, "api"+api, "granted", "describes.json.gz"))
		if err != nil {
			t.Fatal(err)
		}
		defer bundleFile.Close()
		stream, err := gzip.NewReader(bundleFile)
		if err != nil {
			t.Fatal(err)
		}
		defer stream.Close()
		var bundle struct {
			Describes map[string]struct{ Fields []struct{ Name string } }
		}
		if err := json.NewDecoder(stream).Decode(&bundle); err != nil {
			t.Fatal(err)
		}
		for object, body := range bundle.Describes {
			if objects[object] {
				for _, field := range body.Fields {
					fields[object+"\t"+field.Name] = true
				}
			}
		}
	}
	return fields
}

func TestStandardDescribeProfileNativeCommercePrerequisite(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/"
	raw, err := os.ReadFile(dir + "P10/capture-blocked.json")
	if err != nil {
		t.Fatal(err)
	}
	var rejection struct{ Name, Message string }
	if err := json.Unmarshal(raw, &rejection); err != nil {
		t.Fatal(err)
	}
	if rejection.Name != "MISSING_ARGUMENT" || !strings.Contains(rejection.Message, "COMMUNITIES") {
		t.Fatal("missing native Commerce prerequisite rejection")
	}
	raw, err = os.ReadFile(dir + "profiles/P10.json")
	if err != nil {
		t.Fatal(err)
	}
	var definition struct {
		Features []string
		Settings struct {
			CommunitiesSettings struct{ EnableNetworksEnabled bool }
		}
	}
	if err := json.Unmarshal(raw, &definition); err != nil {
		t.Fatal(err)
	}
	features := map[string]bool{}
	for _, feature := range definition.Features {
		features[feature] = true
	}
	if len(features) != 2 || !features["B2BCommerce"] || !features["Communities"] || !definition.Settings.CommunitiesSettings.EnableNetworksEnabled {
		t.Fatal("native requires Communities; Commerce must use the matched Communities baseline")
	}
}

// These captures explicitly describe a fresh Developer scratch org.
func standardDescribeDeclaredBoundaryIndex(t *testing.T, api string, classes, objects map[string]string) typesys.Index {
	t.Helper()
	index := nativeBoundaryIndex(t, api, classes, objects)
	writeFile(t, filepath.Join(index.Project.Root, "config/project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}}`)
	return loadTestIndex(t, index.Project.Root)
}
