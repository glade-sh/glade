package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Native observations are in testdata/conformance/payment_gateway_adapter/response_interface/org.tsv.
func TestPaymentGatewayAdapterResponseInterfaceNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "payment_gateway_adapter", "response_interface")
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+14*len(paymentCaptureAPIs) {
		t.Fatalf("expected fourteen native rows per source API, got %d", len(rows)-1)
	}
	const adapter = "GatewayResponseProbeAdapter"
	const testClass = "GatewayResponseProbeTest"
	adapterSource := read(adapter + ".cls")
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		shape, api, route := row[0], row[1], row[2]
		key := strings.Join(row[:3], "/")
		if seen[key] ||
			!slices.Contains(paymentCaptureAPIs, api) ||
			(route != "anonymous" && route != "istest") || row[3] != "Pass" {
			t.Fatalf("unexpected native row %v", row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			var body string
			files := map[string]string{}
			switch shape {
			case "fresh", "returned":
				body = read(shape + ".apex")
				files[adapter] = adapterSource
			case "freshCast", "returnedCast":
				body = read(strings.TrimSuffix(shape, "Cast")+".apex") + "\n" + read("cast.apex")
				files[adapter] = adapterSource
			case "namespaceCheck", "namespaceCast", "tokenCheck":
				body = read(shape + ".apex")
				files["PaymentGatewayRequest"] = "public interface PaymentGatewayRequest {}"
				files["GatewayResponse"] = "public interface GatewayResponse {}"
			default:
				t.Fatalf("unexpected native probe %q", shape)
			}
			if route == "istest" {
				files[testClass] = "@IsTest private class " + testClass + " { @IsTest static void " + shape + "() {\n" + body + "\n} }"
			}
			index := nativeBoundaryIndex(t, api, files, nil)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native compiled; diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			if route == "istest" {
				run := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: shape, NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("native %v; Glade %+v, suites %+v", row, summary, run.Suites)
				}
				return
			}
			prepared := innerShapePrepareAnonymous(t, api, index, body)
			checkPaymentFlowCompilation(t, true, "", prepared.diagnostics)
			program, err := vm.CompileAnonymousWithOptions(prepared.body, vm.CompileOptions{
				APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(prepared.merged, prepared.body, api),
			})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err := runner.execute(program); err != nil {
				t.Fatalf("native %v; Glade: %v", row, err)
			}
		})
	}
}
