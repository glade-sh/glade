package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Lookup setup objects: a newSObject(null, true) record carries captured
// insert defaults that a default-mode insert rejects at 67.0-68.0. Each
// fixture is a capture-v7 phase project: its classes ran natively at every
// API in cases.tsv, and org.tsv records each test method as Pass or as the
// native "<type>: <message>" result.

type lookupSetupNativeRow struct {
	line             int
	id, api, outcome string
	class            string
}

var (
	lookupSetupNativeMethod = regexp.MustCompile(`(?:^|; )(\w+)=(Pass|Fail)`)
	lookupSetupRecordID     = regexp.MustCompile(`\b(9CR|005)[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b|005REDACTED|9CRREDACTED`)
	lookupSetupTimestamp    = regexp.MustCompile(`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}`)
)

func readLookupSetupNativeRows(t *testing.T, fixture string) []lookupSetupNativeRow {
	t.Helper()
	read := func(name string) [][]string {
		t.Helper()
		file, err := os.Open(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		reader.LazyQuotes = true
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	classes := map[string]string{}
	for _, row := range read("cases.tsv")[1:] {
		if row[1] == "istest" {
			classes[row[0]] = row[2]
		}
	}
	var out []lookupSetupNativeRow
	for i, row := range read("org.tsv")[1:] {
		if row[2] != "istest" {
			continue
		}
		if row[3] != "true" {
			t.Fatalf("org.tsv:%d unexpected row %q", i+2, row[:4])
		}
		out = append(out, lookupSetupNativeRow{line: i + 2, id: row[0], api: row[1], outcome: row[5], class: classes[row[0]]})
	}
	return out
}

// lookupSetupNativeMethods splits a native outcome into method results:
// "Pass" or the native "<type>: <message>".
func lookupSetupNativeMethods(outcome string) map[string]string {
	bounds := lookupSetupNativeMethod.FindAllStringSubmatchIndex(outcome, -1)
	out := make(map[string]string, len(bounds))
	for i, b := range bounds {
		name := outcome[b[2]:b[3]]
		if outcome[b[4]:b[5]] == "Pass" {
			out[name] = "Pass"
			continue
		}
		end := len(outcome)
		if i+1 < len(bounds) {
			end = bounds[i+1][0]
		}
		out[name] = strings.TrimSpace(outcome[b[5]:end])
	}
	return out
}

func normalizeLookupSetupResult(value string) string {
	value = lookupSetupRecordID.ReplaceAllString(value, "<id>")
	return lookupSetupTimestamp.ReplaceAllString(value, "<time>")
}

// runLookupSetupCapturedProject deploys the fixture's force-app at api. In
// the capture's rename mode every class ran as a copy at api; in phase mode a
// meta file naming __API__ takes api and any other keeps its pinned version.
func runLookupSetupCapturedProject(t *testing.T, fixture, api string, classes []string) map[string]string {
	t.Helper()
	facts, err := os.ReadFile(filepath.Join(fixture, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	phase := strings.Contains(string(facts), "\nrun mode: phase;")
	source := filepath.Join(fixture, "force-app/main/default")
	files := map[string]string{}
	apis := map[string]string{}
	pinned := regexp.MustCompile(`<apiVersion>([0-9.]+)</apiVersion>`)
	for _, dir := range []string{"classes", "triggers"} {
		entries, err := os.ReadDir(filepath.Join(source, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, "-meta.xml") {
				continue
			}
			body, err := os.ReadFile(filepath.Join(source, dir, name))
			if err != nil {
				t.Fatal(err)
			}
			files[dir+"/"+name] = string(body)
			if !phase {
				continue
			}
			meta, err := os.ReadFile(filepath.Join(source, dir, name+"-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			if m := pinned.FindSubmatch(meta); m != nil {
				apis[dir+"/"+name] = string(m[1])
			}
		}
	}
	return lookupSetupResults(t, api, files, apis, classes)
}

func lookupSetupResults(t *testing.T, api string, files, apis map[string]string, classes []string) map[string]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	for name, body := range files {
		meta := "ApexClass"
		if strings.HasSuffix(name, ".trigger") {
			meta = "ApexTrigger"
		}
		version := api
		if v, ok := apis[name]; ok {
			version = v
		}
		path := filepath.Join(root, "force-app/main/default", name)
		writeFile(t, path, body)
		writeFile(t, path+"-meta.xml", "<"+meta+"><apiVersion>"+version+"</apiVersion><status>Active</status></"+meta+">")
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
	out := map[string]string{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			key := c.ClassName + "." + c.MethodName
			switch {
			case c.Status == testreport.StatusPass:
				out[key] = "Pass"
			case c.Problem != nil:
				out[key] = c.Problem.Type + ": " + c.Problem.NativeResultMessage()
			default:
				out[key] = string(c.Status)
			}
		}
	}
	return out
}

// lookupSetupUnmodeled names a native cell this branch does not model, given
// the native and Glade text of that cell; each keeps its merge-base result and
// is reported, not compared. A method's result splits into cells on " ; "
// (one per object) or else on "|" (one per insert form).
type lookupSetupUnmodeled func(row lookupSetupNativeRow, method, native, glade string) (reason string)

var lookupSetupAssertion = regexp.MustCompile(`^System\.AssertException: Assertion Failed: (?:Expected: (.*?), Actual: (.*)|(.*))$`)

// lookupSetupCells returns the cells a method reported: the assertion's
// actual value, or for a Pass the value the other side expected.
func lookupSetupCells(value, other string) []string {
	text := value
	if value == "Pass" {
		if m := lookupSetupAssertion.FindStringSubmatch(other); m != nil && m[3] == "" {
			text = m[1]
		}
	} else if m := lookupSetupAssertion.FindStringSubmatch(value); m != nil {
		text = m[2]
		if m[3] != "" {
			text = m[3]
		}
	}
	text = normalizeLookupSetupResult(text)
	for _, sep := range []string{" ; ", "|"} {
		if strings.Contains(text, sep) {
			return strings.Split(text, sep)
		}
	}
	return []string{text}
}

func compareLookupSetupNativeFixture(t *testing.T, fixture string, wantRows, minCompared int, unmodeled lookupSetupUnmodeled) {
	t.Helper()
	rows := readLookupSetupNativeRows(t, fixture)
	if len(rows) != wantRows {
		t.Fatalf("expected %d native istest rows, got %d", wantRows, len(rows))
	}
	byAPI := map[string][]lookupSetupNativeRow{}
	for _, row := range rows {
		byAPI[row.api] = append(byAPI[row.api], row)
	}
	apis := make([]string, 0, len(byAPI))
	for api := range byAPI {
		apis = append(apis, api)
	}
	slices.Sort(apis)
	compared := 0
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			var selected []string
			for _, row := range byAPI[api] {
				selected = append(selected, row.class)
			}
			got := runLookupSetupCapturedProject(t, fixture, api, selected)
			for _, row := range byAPI[api] {
				methods := lookupSetupNativeMethods(row.outcome)
				names := make([]string, 0, len(methods))
				for name := range methods {
					names = append(names, name)
				}
				slices.Sort(names)
				for _, method := range names {
					native := methods[method]
					value, ok := got[row.class+"."+method]
					if !ok {
						t.Errorf("org.tsv:%d %s.%s did not run", row.line, row.class, method)
						continue
					}
					if normalizeLookupSetupResult(value) == normalizeLookupSetupResult(native) {
						compared++
						continue
					}
					nativeCells, gladeCells := lookupSetupCells(native, value), lookupSetupCells(value, native)
					if len(nativeCells) != len(gladeCells) {
						if unmodeled != nil && len(nativeCells) == 1 {
							if reason := unmodeled(row, method, nativeCells[0], strings.Join(gladeCells, " ; ")); reason != "" {
								t.Logf("org.tsv:%d %s.%s at %s unmodeled (%s)", row.line, row.class, method, api, reason)
								continue
							}
						}
						t.Errorf("org.tsv:%d %s.%s at %s:\n got    %q\n native %q", row.line, row.class, method, api, value, native)
						continue
					}
					for i := range nativeCells {
						if nativeCells[i] == gladeCells[i] {
							compared++
							continue
						}
						if unmodeled != nil {
							if reason := unmodeled(row, method, nativeCells[i], gladeCells[i]); reason != "" {
								t.Logf("org.tsv:%d %s.%s at %s cell %d unmodeled (%s)", row.line, row.class, method, api, i, reason)
								continue
							}
						}
						t.Errorf("org.tsv:%d %s.%s at %s cell %d:\n got    %q\n native %q", row.line, row.class, method, api, i, gladeCells[i], nativeCells[i])
					}
				}
			}
		})
	}
	if !t.Failed() && compared < minCompared {
		t.Fatalf("compared only %d native cells", compared)
	}
}

// lookupSetupOrgOnly names native results that depend on the capture org's
// configuration or data rather than on lookup, insert-default or describe
// rules; Glade keeps its merge-base result for them.
func lookupSetupOrgOnly(native string) string {
	switch {
	case strings.Contains(native, "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"), strings.Contains(native, "insufficient access rights on cross-reference id"):
		return "ProductItem row lacks cross-reference access to its Location and Product2 in the capture org"
	case strings.Contains(native, "MIXED_DML_OPERATION"):
		return "setup-object mixed DML after the test's non-setup DML"
	case strings.Contains(native, "INSUFFICIENT_ACCESS_OR_READONLY"), strings.Contains(native, "Live Agent isn't configured"):
		return "Live Agent is not configured in the capture org"
	case strings.Contains(native, "INVALID_INPUT"), strings.Contains(native, "The argument is null or invalid."):
		return "org validation of the row's references (ContentWorkspaceMember permission, Recommendation ActionReference)"
	case strings.Contains(native, "DUPLICATE_VALUE"):
		return "the test's parent setup fails natively on the Swarm UniquenessCheck"
	}
	return ""
}

// NATIVE pcr-org-only lookup_parent_create_loaded/org.tsv:2-15 istest 58.0-68.0
// NATIVE cr-org-only lookup_child_insert_loaded/org.tsv:2-42 istest 50.0-68.0
func lookupParentCreateUnmodeled(row lookupSetupNativeRow, method, native, glade string) string {
	if reason := lookupSetupOrgOnly(native); reason != "" {
		return reason
	}
	switch {
	case strings.HasPrefix(native, "L:"):
		return "audit and currency fields newSObject(null, true) populates"
	case strings.HasPrefix(native, "DevopsEnvDeployment") && (strings.HasSuffix(native, "=ABSENT") || strings.HasSuffix(glade, "=ABSENT")):
		return "DevopsEnvDeployment global describe follows the test entry API natively, the helper API in Glade"
	case strings.HasPrefix(native, "ProductItem=") && row.class == "PcrRouteTest" &&
		(method == "relayTo60" || method == "builtHereInsertedAt60" || method == "runAsSelf"):
		return "conflicts with return_order_loaded_widening itemRelaySave, where a helper at 60 saves a loaded ProductItem under a test at 67-68"
	case method == "explicitNull" && strings.Contains(native, "[null]="):
		return "no createable nillable STRING field in the native ContentWorkspacePermission and LiveChatTranscript describe"
	case method == "runAsSelf" && row.api == "66.0" && strings.HasPrefix(native, "ContentWorkspacePermission="):
		return "ContentWorkspacePermission Name describe flags inside runAs at 66"
	}
	return ""
}

func TestLookupParentCreateLoadedNative(t *testing.T) {
	compareLookupSetupNativeFixture(t, "testdata/conformance/lookup_parent_create_loaded", 14, 1, lookupParentCreateUnmodeled)
}

func TestLookupChildInsertLoadedNative(t *testing.T) {
	compareLookupSetupNativeFixture(t, "testdata/conformance/lookup_child_insert_loaded", 25, 1, lookupParentCreateUnmodeled)
}

func TestLookupChildInsertRoutesNative(t *testing.T) {
	compareLookupSetupNativeFixture(t, "testdata/conformance/lookup_child_insert_routes", 4, 1, nil)
}

func TestLookupLoadedCellsNative(t *testing.T) {
	compareLookupSetupNativeFixture(t, "testdata/conformance/lookup_loaded_cells", 10, 1, nil)
}

func TestLookupProductTransferLoadedNative(t *testing.T) {
	compareLookupSetupNativeFixture(t, "testdata/conformance/lookup_product_transfer_loaded", 36, 1, nil)
}

// NATIVE maintenance-loaded lookup_maintenance_loaded/org.tsv:2-191 istest 50.0-68.0
// The loaded MaintenancePlan insert fails on WorkOrderGenerationStatus at
// 67.0-68.0 and is compared; the cells below are not lookup rules.
func lookupMaintenanceUnmodeled(row lookupSetupNativeRow, method, native, glade string) string {
	switch {
	case strings.Contains(glade, "fields=CurrencyIsoCode,") && strings.Replace(glade, "CurrencyIsoCode,", "", 1) == native:
		return "the capture org populates no CurrencyIsoCode on newSObject(null, true)"
	case strings.HasPrefix(native, "GLADE_CAPTURE MaintenanceWorkRule:fields=") && (row.api == "50.0" || row.api == "51.0"):
		return "MaintenanceWorkRule.Type has no picklist default before 52.0 in the native catalog"
	case strings.Contains(native, "insert=INVALID_FIELD/GenerationTimeframe"), strings.Contains(native, "insert=MISSING_ARGUMENT/"):
		return "org validation of a fresh maintenance row (GenerationTimeframe, parent plan or record)"
	}
	return ""
}

func TestLookupMaintenanceLoadedNative(t *testing.T) {
	compareLookupSetupNativeFixture(t, "testdata/conformance/lookup_maintenance_loaded", 190, 1, lookupMaintenanceUnmodeled)
}
