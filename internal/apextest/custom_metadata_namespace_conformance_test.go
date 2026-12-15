package apextest

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const metadataNamespaceFixture = "testdata/conformance/custom_metadata_namespace"

type metadataNamespaceCell struct {
	TemplateAPI                                                                       string
	versioned                                                                         bool
	position                                                                          *diagnostic.Position
	API, Route, Source, SourceSHA256, ClassName, Outcome, Expected, PrimaryDiagnostic string
	Deployment                                                                        *struct {
		Deployment struct {
			Status                string
			Success, CheckOnly    bool
			NumberComponentErrors int
			ComponentFailures     []struct{ Problem string }
		}
		Records []map[string]any
	}
}
type metadataNamespaceRow struct {
	ID, Group, Kind, Twin string
	Cells                 []metadataNamespaceCell
}
type metadataNamespaceData struct {
	APIVersions, Routes                []string
	ShapeCount, NativeObservationCount int
	Files                              []struct{ Path, SHA256 string }
	Rows                               []metadataNamespaceRow
}

func TestCustomMetadataRecordOwnershipOrgConformance(t *testing.T) {
	runMetadataNamespaceConformance(t, "ownership", 16)
}
func TestCustomMetadataGettersOrgConformance(t *testing.T) {
	runMetadataNamespaceConformance(t, "getters", 7)
}
func TestCustomMetadataNamespaceDescribeOrgConformance(t *testing.T) {
	runMetadataNamespaceConformance(t, "describe", 3)
}
func TestCustomMetadataIdentityDTOOrgConformance(t *testing.T) {
	runMetadataNamespaceConformance(t, "identity_dto", 4)
}
func TestCustomMetadataDeploymentOwnershipOrgConformance(t *testing.T) {
	runMetadataNamespaceConformance(t, "deployment", 2)
}

// The shared conformanceRunner supplies a frozen API base and fresh VM/org per
// cell. Captured Apex bytes, route and source API remain separate dimensions.
// This is a source dependency representation of the installed CMT, not a 1GP
// package-manager implementation or an oracle for package lifecycle commands.
func runMetadataNamespaceConformance(t *testing.T, group string, shapes int) {
	t.Helper()
	var data metadataNamespaceData
	raw, err := os.ReadFile(filepath.Join(metadataNamespaceFixture, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if data.ShapeCount != 32 || data.NativeObservationCount != 192 || len(data.Rows) != 32 || strings.Join(data.APIVersions, ",") != "62.0,67.0,68.0" || strings.Join(data.Routes, ",") != "anonymous,isTest" {
		t.Fatal("incomplete native matrix")
	}
	listed := map[string]bool{}
	for _, file := range data.Files {
		if listed[file.Path] || filepath.IsAbs(file.Path) || strings.Contains(file.Path, "..") {
			t.Fatal("invalid native fixture file")
		}
		listed[file.Path] = true
		metadataNamespaceRead(t, file.Path, file.SHA256)
	}
	seen := map[string]bool{}
	rows := []metadataNamespaceRow{}
	for _, row := range data.Rows {
		if seen[row.ID] || row.ID == "" || len(row.Cells) != 6 {
			t.Fatal("invalid native row")
		}
		seen[row.ID] = true
		matrix := map[string]bool{}
		for _, cell := range row.Cells {
			key := cell.API + "/" + cell.Route
			if matrix[key] || !listed[cell.Source] || (cell.Route != "anonymous" && cell.Route != "isTest") || (cell.API != "62.0" && cell.API != "67.0" && cell.API != "68.0") {
				t.Fatal("invalid native cell")
			}
			matrix[key] = true
			metadataNamespaceRead(t, cell.Source, cell.SourceSHA256)
		}
		if row.Group == group {
			rows = append(rows, row)
		}
	}
	for _, row := range data.Rows {
		if !seen[row.Twin] {
			t.Fatal("missing captured twin")
		}
	}
	if len(rows) != shapes {
		t.Fatal("incomplete native cluster")
	}
	t.Run("independent", func(t *testing.T) { metadataNamespaceVersioned(t, data, group) })
	for _, api := range data.APIVersions {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			counts := newConformanceCountLog(t, "CustomMetadataNamespace_"+group, api)
			baseIndex := metadataNamespaceIndex(t, api, nil, data)
			org := orgFromIndex(baseIndex)
			org.APIVersion = api
			if org.Namespace != "" || len(org.Objects["gladens001__Ns113bFlag__mdt"].Records) != 4 || len(org.Objects["Ns113bLocal__mdt"].Records) != 1 {
				t.Fatal("synthetic subscriber fixture failed to load all five native setup records")
			}
			base := newConformanceRunner(t, baseIndex, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, row := range rows {
				t.Run(row.ID, func(t *testing.T) {
					for _, route := range data.Routes {
						t.Run(route, func(t *testing.T) {
							counts.TrackKind(t, route, "exact", 1)
							cell := metadataNamespaceFind(t, row, api, route)
							if route == "anonymous" {
								metadataNamespaceAnonymous(t, data, row, cell, base)
							} else {
								metadataNamespaceNamed(t, data, row, cell, base)
							}
						})
					}
				})
			}
		})
	}
	for _, api := range captureSourceAPIs() {
		t.Run("versioned/"+api, func(t *testing.T) {
			fresh := readMetadataNamespaceRecapture(t, api)
			index := metadataNamespaceIndex(t, api, nil, data)
			org := orgFromIndex(index)
			org.APIVersion = api
			base := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, row := range rows {
				// The C cases are in the separate archived compile.tsv capture.
				if strings.HasPrefix(row.ID, "C") {
					continue
				}
				t.Run(row.ID, func(t *testing.T) {
					cell := metadataNamespaceFind(t, row, "62.0", "anonymous")
					cell.API, cell.TemplateAPI = api, "62.0"
					result, ok := fresh[row.ID]
					if !ok {
						t.Fatal("missing versioned native observation")
					}
					cell.Outcome, cell.Expected, cell.PrimaryDiagnostic = result.Outcome, result.Expected, result.PrimaryDiagnostic
					cell.Deployment = result.Deployment
					metadataNamespaceAnonymous(t, data, row, cell, base)
				})
			}
		})
	}
}

func readMetadataNamespaceRecapture(t *testing.T, api string) map[string]metadataNamespaceCell {
	t.Helper()
	raw := versionedCaptureRows(t, metadataNamespaceFixture, "anonymous", api)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 30 || lines[0] != "id\toutcome\tobservation" {
		t.Fatal("incomplete versioned namespace capture")
	}
	cells := make(map[string]metadataNamespaceCell, 29)
	for _, line := range lines[1:] {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 || cells[fields[0]].Outcome != "" {
			t.Fatal("invalid versioned namespace row")
		}
		cell := metadataNamespaceCell{Outcome: fields[1]}
		var observed struct{ Value, Diagnostic string }
		if err := json.Unmarshal([]byte(fields[2]), &observed); err != nil {
			t.Fatal(err)
		}
		switch cell.Outcome {
		case "runtime":
			cell.Expected = observed.Value
		case "compile-rejected":
			cell.PrimaryDiagnostic = observed.Diagnostic
		case "deployment":
			if err := json.Unmarshal([]byte(fields[2]), &cell.Deployment); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("unknown native outcome %q", cell.Outcome)
		}
		cells[fields[0]] = cell
	}
	return cells
}

func metadataNamespaceSource(t *testing.T, cell metadataNamespaceCell) string {
	t.Helper()
	source := metadataNamespaceRead(t, cell.Source, cell.SourceSHA256)
	if cell.versioned && (strings.HasSuffix(cell.Source, "/E001.apex") || strings.HasSuffix(cell.Source, "/E002.apex")) {
		major := strings.TrimSuffix(cell.API, ".0")
		return strings.NewReplacer("Apex62", "Apex"+major, "Apex 62", "Apex "+major).Replace(source)
	}
	if cell.TemplateAPI == "" {
		return source
	}
	from, to := strings.TrimSuffix(cell.TemplateAPI, ".0"), strings.TrimSuffix(cell.API, ".0")
	return strings.NewReplacer("Apex"+from, "Apex"+to, "NS113B Apex "+from, "NS113B Apex "+to).Replace(source)
}

func metadataNamespaceRead(t *testing.T, name, digest string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(metadataNamespaceFixture, name))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != digest {
		t.Fatalf("native source/evidence changed: %s", name)
	}
	return string(raw)
}
func metadataNamespaceFind(t *testing.T, row metadataNamespaceRow, api, route string) metadataNamespaceCell {
	t.Helper()
	for _, cell := range row.Cells {
		if cell.API == api && cell.Route == route {
			return cell
		}
	}
	t.Fatal("missing native cell")
	return metadataNamespaceCell{}
}
func metadataNamespaceIndex(t *testing.T, api string, classes map[string]string, data metadataNamespaceData) typesys.Index {
	t.Helper()
	root := t.TempDir()
	for _, file := range data.Files {
		if !strings.HasPrefix(file.Path, "fixture/") {
			continue
		}
		text := metadataNamespaceRead(t, file.Path, file.SHA256)
		// Native caller source API varies; package metadata stays uploaded at68.
		if file.Path == "fixture/subscriber/sfdx-project.json" {
			var config map[string]any
			if err := json.Unmarshal([]byte(text), &config); err != nil {
				t.Fatal(err)
			}
			config["sourceApiVersion"] = api
			raw, err := json.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			text = string(raw)
		}
		writeFile(t, filepath.Join(root, strings.TrimPrefix(file.Path, "fixture/")), text)
	}
	for name, text := range classes {
		path := filepath.Join(root, "subscriber/force-app/main/default/classes", name+".cls")
		writeFile(t, path, text)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	return loadTestIndex(t, filepath.Join(root, "subscriber"))
}
func metadataNamespaceErrors(items []diagnostic.Diagnostic) bool {
	for _, item := range items {
		if item.Severity == diagnostic.Error {
			return true
		}
	}
	return false
}
func metadataNamespaceCompile(t *testing.T, cell metadataNamespaceCell, items []diagnostic.Diagnostic, compileErr error) bool {
	t.Helper()
	if cell.Outcome == "compile-rejected" {
		primary := ""
		var position diagnostic.Position
		for _, item := range items {
			if item.Severity == diagnostic.Error {
				if item.Range != nil {
					position = item.Range.Start
				}
				if item.NativePosition != nil {
					position = *item.NativePosition
				}
				if item.NativeLine != nil {
					position.Line = *item.NativeLine
				}
				primary = item.NativeMessage
				if primary == "" {
					primary = item.Message
				}
				break
			}
		}
		if primary == "" && compileErr != nil {
			primary = compileErr.Error()
		}
		if cell.position != nil && (position.Line != cell.position.Line || position.Column != cell.position.Column) {
			t.Errorf("native compile position %d:%d; Glade %d:%d", cell.position.Line, cell.position.Column, position.Line, position.Column)
		}
		if primary != cell.PrimaryDiagnostic {
			t.Fatalf("native primary <%s>; Glade <%s> diagnostics=%v compile=%v", cell.PrimaryDiagnostic, primary, items, compileErr)
		}
		return false
	}
	if metadataNamespaceErrors(items) || compileErr != nil {
		t.Fatalf("native compilation accepted; diagnostics=%v compile=%v", items, compileErr)
	}
	return cell.Outcome != "compiled"
}
func metadataNamespaceAnonymous(t *testing.T, data metadataNamespaceData, row metadataNamespaceRow, cell metadataNamespaceCell, base *conformanceRunner) {
	t.Helper()
	source := metadataNamespaceSource(t, cell)
	declarations, body := apexMetadataDeclarations(t, source)
	index := sema.WithAnonymousDeclarationContext(metadataNamespaceIndex(t, cell.API, declarations, data))
	diagnostics := sema.NativeLifecycleDiagnostics(index, index.Diagnostics)
	if !metadataNamespaceErrors(diagnostics) {
		diagnostics = append(diagnostics, sema.AnalyzeAnonymousDeclarations(index).Diagnostics...)
	}
	if !metadataNamespaceErrors(diagnostics) {
		diagnostics = append(diagnostics, sema.AnalyzeAnonymous(index, body, cell.API).Diagnostics...)
	}
	program, compileErr := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: cell.API, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(index, body, cell.API)})
	if !metadataNamespaceCompile(t, cell, diagnostics, compileErr) {
		return
	}
	runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
	if err != nil {
		t.Fatal(err)
	}
	org := base.newOrg()
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Base: base, RequestRuntime: &runtime, Org: &org})
	machine := runner.newMachine()
	if cell.Outcome == "deployment" {
		// E002's native readback is E001's preserved record. Keep that sequence on
		// this private cell VM; do not fabricate a separately observed baseline.
		if row.ID == "E002" {
			for _, seed := range data.Rows {
				if seed.ID == "E001" {
					templateAPI := cell.API
					if cell.TemplateAPI != "" {
						templateAPI = cell.TemplateAPI
					}
					prior := metadataNamespaceFind(t, seed, templateAPI, "anonymous")
					if cell.versioned && prior.Outcome != "deployment" {
						continue
					}
					prior.API, prior.TemplateAPI = cell.API, cell.TemplateAPI
					_, warmup := apexMetadataDeclarations(t, metadataNamespaceSource(t, prior))
					prep, e := vm.CompileAnonymousWithOptions(warmup, vm.CompileOptions{APIVersion: cell.API})
					if e != nil {
						t.Fatal(e)
					}
					result, e := machine.Execute(prep)
					if e != nil {
						t.Fatal(e)
					}
					metadataNamespaceEnqueueID(t, seed.ID, result)
				}
			}
		}
		result, e := machine.Execute(program)
		if e != nil {
			t.Fatal(e)
		}
		metadataNamespaceDeployment(t, row.ID, cell, machine, result)
		return
	}
	result, execErr := machine.Execute(program)
	if cell.versioned && row.Kind == "enqueue" {
		if execErr != nil {
			t.Fatal(execErr)
		}
		observed := metadataNamespaceEnqueueObservation(t, row.ID, result)
		if observed != cell.Expected {
			t.Fatalf("native enqueue %q; Glade %q", cell.Expected, observed)
		}
		return
	}
	metadataNamespaceObservation(t, row.ID, cell, execErr)
}
func metadataNamespaceNamed(t *testing.T, data metadataNamespaceData, row metadataNamespaceRow, cell metadataNamespaceCell, base *conformanceRunner) {
	t.Helper()
	source := metadataNamespaceSource(t, cell)
	index := metadataNamespaceIndex(t, cell.API, map[string]string{cell.ClassName: source}, data)
	diagnostics := append(append([]diagnostic.Diagnostic{}, index.Diagnostics...), sema.Analyze(index).Diagnostics...)
	if cell.Outcome == "compile-rejected" {
		metadataNamespaceCompile(t, cell, diagnostics, nil)
		return
	}
	if metadataNamespaceErrors(diagnostics) {
		t.Fatalf("native named compilation accepted; %v", diagnostics)
	}
	cases := Discover(index, Options{SelectedClasses: []string{cell.ClassName}, SelectedMethod: "observed"})
	if len(cases) != 1 {
		t.Fatal("one captured test method required")
	}
	methods, methodErrors := compileTestMethods(cases)
	programs, programErrors := compileTestInvokePrograms(cases)
	key := testCaseKey(cases[0])
	if methodErrors[key] != nil || programErrors[key] != nil {
		t.Fatalf("named compile: %v %v", methodErrors[key], programErrors[key])
	}
	if cell.Outcome == "compiled" {
		return
	}
	org := base.newOrg()
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Base: base, LinkProject: true, Org: &org})
	machine := runner.newMachine()
	machine.EnableTestContext()
	if err := machine.RegisterMethod(methods[key]); err != nil {
		t.Fatal(err)
	}
	_, execErr := machine.ExecuteInClass(programs[key], cases[0].ClassName)
	metadataNamespaceObservation(t, row.ID, cell, execErr)
}
func metadataNamespaceObservation(t *testing.T, id string, cell metadataNamespaceCell, execErr error) {
	t.Helper()
	var runtimeErr *vm.RuntimeError
	if execErr == nil || !errors.As(execErr, &runtimeErr) {
		t.Fatalf("captured observation transport missing: %v", execErr)
	}
	message := runtimeErr.ExceptionMessage()
	observed := ""
	if cell.Route == "anonymous" {
		if runtimeErr.Type != "FamilyProbeTransportException" && !strings.HasSuffix(runtimeErr.Type, ".FamilyProbeTransportException") {
			t.Fatalf("wrong observation transport: %v", execErr)
		}
		_, text, ok := strings.Cut(message, "GLADE_FAMILY_ROWS|")
		if !ok {
			t.Fatal("missing captured anonymous marker")
		}
		var lines []string
		if err := json.Unmarshal([]byte(text), &lines); err != nil || len(lines) != 1 {
			t.Fatalf("invalid row transport: %s", text)
		}
		var found bool
		_, observed, found = strings.Cut(lines[0], "P|"+id+"|")
		if !found {
			t.Fatal("wrong anonymous row marker")
		}
	} else {
		if runtimeErr.Type != "System.AssertException" {
			t.Fatalf("wrong named observation transport: %v", execErr)
		}
		_, text, ok := strings.Cut(message, "P|"+id+"|")
		if !ok {
			t.Fatal("missing captured named marker")
		}
		observed = text
	}
	if observed != cell.Expected {
		t.Fatalf("native <%s>; Glade <%s>", cell.Expected, observed)
	}
}
func metadataNamespaceEnqueueObservation(t *testing.T, id string, result vm.Result) string {
	t.Helper()
	prefix := "P64|" + id + "|"
	request := ""
	for _, event := range result.DebugEvents {
		if !strings.HasPrefix(event.Message, prefix) {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(event.Message, prefix))
		if err != nil {
			t.Fatal(err)
		}
		if request != "" {
			t.Fatal("duplicate enqueue observation")
		}
		request = string(raw)
	}
	if request == "" {
		t.Fatal("missing enqueue observation")
	}
	return request
}

func metadataNamespaceEnqueueID(t *testing.T, id string, result vm.Result) string {
	t.Helper()
	request := metadataNamespaceEnqueueObservation(t, id, result)
	if strings.HasPrefix(request, "EXC|") {
		t.Fatalf("native enqueue accepted; local observation <%s>", request)
	}
	return request
}
func metadataNamespaceDeployment(t *testing.T, id string, cell metadataNamespaceCell, machine *vm.VM, result vm.Result) {
	t.Helper()
	request := metadataNamespaceEnqueueID(t, id, result)
	if cell.Deployment == nil {
		t.Fatal("missing captured deployment/readback")
	}
	// LOCAL readback adapter: native status came from CLI deploy-report, not an
	// extra Apex checkDeployStatus oracle. No callback is added to captured code.
	observer := fmt.Sprintf("Metadata.DeployResult replayResult=Metadata.Operations.checkDeployStatus(%s);", conformanceApexString(request))
	program, err := vm.CompileAnonymousWithOptions(observer, vm.CompileOptions{APIVersion: cell.API})
	if err != nil {
		t.Fatal(err)
	}
	status, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	value := status.Vars["replayResult"]
	want := cell.Deployment.Deployment
	if value.Fields["status"].Text != want.Status || value.Fields["success"].Bool != want.Success || value.Fields["checkOnly"].Bool != want.CheckOnly || value.Fields["numberComponentErrors"].Int != int64(want.NumberComponentErrors) {
		t.Fatalf("native deploy status=%s success=%v checkOnly=%v errors=%d; local=%v", want.Status, want.Success, want.CheckOnly, want.NumberComponentErrors, value)
	}
	if len(want.ComponentFailures) > 0 {
		failure := ""
		for _, event := range result.Trace {
			if event.Name == "apex.metadata.deploy.enqueue" {
				failure, _ = event.Args["error"].(string)
			}
		}
		if failure != want.ComponentFailures[0].Problem {
			t.Fatalf("native component failure <%s>; local <%s>", want.ComponentFailures[0].Problem, failure)
		}
	}
	name := "Apex" + strings.TrimSuffix(cell.API, ".0")
	actual := []map[string]any{}
	for _, record := range machine.Org.Objects["gladens001__Ns113bFlag__mdt"].Records {
		developer, _ := record.GetField("DeveloperName")
		if developer.String != name {
			continue
		}
		observed := map[string]any{}
		for _, field := range []string{"DeveloperName", "NamespacePrefix", "QualifiedApiName", "gladens001__Enabled__c"} {
			v, ok := record.GetField(field)
			if !ok {
				t.Fatalf("missing native readback field %s", field)
			}
			switch v.Kind {
			case storage.ValueNull:
				observed[field] = nil
			case storage.ValueString:
				observed[field] = v.String
			case storage.ValueBoolean:
				observed[field] = v.Boolean
			default:
				t.Fatalf("unexpected readback field kind %s", v.Kind)
			}
		}
		actual = append(actual, observed)
	}
	sort.Slice(actual, func(i, j int) bool {
		return fmt.Sprint(actual[i]["DeveloperName"]) < fmt.Sprint(actual[j]["DeveloperName"])
	})
	if !reflect.DeepEqual(actual, cell.Deployment.Records) {
		t.Fatalf("native deployed/preserved record=%v; local=%v", cell.Deployment.Records, actual)
	}
	if id == "E002" {
		if _, exists := machine.Org.Objects["ns113wrong__Ns113bAbsent__mdt"]; exists {
			t.Fatal("native missing-type rejection must not synthesize a type")
		}
	}
}

func metadataNamespaceVersioned(t *testing.T, original metadataNamespaceData, group string) {
	t.Helper()
	const file = metadataNamespaceFixture + "/versioned.tsv"
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	if lines[0] != "api\troute\tid\toutcome\tvalue" || len(lines)-1 != 19*29 {
		t.Fatal("incomplete versioned CMDT observations")
	}
	versions := map[string]bool{}
	var data metadataNamespaceData
	data.Files = original.Files
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		versions[api] = true
		data.APIVersions = append(data.APIVersions, api)
	}
	type observedCase struct {
		row      int
		template metadataNamespaceCell
	}
	cases := map[string]observedCase{}
	for _, row := range original.Rows {
		// The standalone compile controls are recorded in compile.tsv. The
		// three original org.tsv tables consist of the runtime/enqueue observers.
		if row.Kind == "compile" {
			continue
		}
		template := metadataNamespaceFind(t, row, "62.0", "anonymous")
		cases[row.ID] = observedCase{len(data.Rows), template}
		row.Cells = nil
		data.Rows = append(data.Rows, row)
	}
	if len(cases) != 29 {
		t.Fatal("expected 29 original anonymous observers")
	}
	seen := map[[2]string]bool{}
	for _, line := range lines[1:] {
		f := strings.SplitN(line, "\t", 5)
		if len(f) != 5 {
			t.Fatal("invalid versioned CMDT row")
		}
		api, route, id, outcome, raw := f[0], f[1], f[2], f[3], []byte(f[4])
		ref, ok := cases[id]
		key := [2]string{api, id}
		if !ok || !versions[api] || route != "anonymous" || seen[key] {
			t.Fatalf("unexpected or duplicate CMDT row %v", key)
		}
		seen[key] = true
		cell := metadataNamespaceCell{API: api, Route: route, Source: ref.template.Source, SourceSHA256: ref.template.SourceSHA256, Outcome: outcome, versioned: true}
		switch outcome {
		case "runtime":
			if err := json.Unmarshal(raw, &cell.Expected); err != nil {
				t.Fatal(err)
			}
			if data.Rows[ref.row].Kind == "enqueue" && !strings.HasPrefix(cell.Expected, "EXC|") {
				t.Fatalf("invalid enqueue observation for %v", key)
			}
		case "async":
			if data.Rows[ref.row].Kind != "enqueue" {
				t.Fatalf("unexpected deployment for %v", key)
			}
			cell.Outcome = "deployment"
			if err := json.Unmarshal(raw, &cell.Deployment); err != nil {
				t.Fatal(err)
			}
			if cell.Deployment == nil || cell.Deployment.Deployment.Status == "" || cell.Deployment.Records == nil {
				t.Fatalf("missing deployment or readback for %v", key)
			}
		case "compile-rejected":
			var rejection struct {
				Line, Column int
				Problem      string
			}
			if err := json.Unmarshal(raw, &rejection); err != nil {
				t.Fatal(err)
			}
			if rejection.Problem == "" || rejection.Line < 1 || rejection.Column < 1 {
				t.Fatalf("invalid compiler diagnostic for %v", key)
			}
			cell.PrimaryDiagnostic = rejection.Problem
			cell.position = &diagnostic.Position{Line: rejection.Line, Column: rejection.Column}
		default:
			t.Fatalf("unexpected native CMDT outcome %q", outcome)
		}
		data.Rows[ref.row].Cells = append(data.Rows[ref.row].Cells, cell)
	}
	for _, api := range data.APIVersions {
		t.Run(api, func(t *testing.T) {
			index := metadataNamespaceIndex(t, api, nil, data)
			org := orgFromIndex(index)
			org.APIVersion = api
			if org.Namespace != "" || len(org.Objects["gladens001__Ns113bFlag__mdt"].Records) != 4 || len(org.Objects["Ns113bLocal__mdt"].Records) != 1 {
				t.Fatal("invalid subscriber fixture")
			}
			base := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for _, row := range data.Rows {
				if row.Group == group {
					t.Run(row.ID, func(t *testing.T) {
						cell := metadataNamespaceFind(t, row, api, "anonymous")
						metadataNamespaceAnonymous(t, data, row, cell, base)
					})
				}
			}
		})
	}
}
