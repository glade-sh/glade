package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type paymentGateRow struct {
	id, route, outcome, detail, file string
	line                             int
}

const paymentGateDir = "testdata/conformance/g2p_payment_gate"

func TestPaymentGateNativeConformance(t *testing.T) {
	records, err := readTSV(filepath.Join(paymentGateDir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2405 || !slices.Equal(records[0], []string{"ledger_row", "case_id", "route", "api", "compiled", "outcome", "error", "source"}) {
		t.Fatal("missing payment observations")
	}
	byAPI := make(map[string][]paymentGateRow)
	for i, rec := range records[1:] {
		if len(rec) != 8 || (rec[4] != "true" && rec[4] != "false") || (rec[4] == "false") != (rec[5] == "CompileError") {
			t.Fatalf("invalid native compilation outcome at line %d", i+2)
		}
		byAPI[rec[3]] = append(byAPI[rec[3]], paymentGateRow{rec[1], rec[2], rec[5], rec[6], rec[7], i + 2})
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			rows := byAPI[api]
			// Six typed-null rows at 62/67 are already in neighbor-g4/G4-18.
			// Three additional controls are specific to 62, 63 and 67.
			wantCount := 127
			switch version {
			case 62, 67:
				wantCount = 122
			case 63:
				wantCount = 128
			}
			if len(rows) != wantCount {
				t.Fatalf("native API %s has %d rows, want %d", api, len(rows), wantCount)
			}
			classes := map[string]string{}
			sources := map[string]string{}
			for _, row := range rows {
				if _, duplicate := sources[row.file]; duplicate {
					t.Fatalf("duplicate source %s at %s", row.file, api)
				}
				source, err := os.ReadFile(filepath.Join(paymentGateDir, row.file))
				if err != nil {
					t.Fatal(err)
				}
				sources[row.file] = string(source)
				switch row.route {
				case "istest", "testmethod":
					classes[row.className()] = string(source)
				case "anonymous":
				default:
					t.Fatalf("invalid native route %q", row.route)
				}
			}
			index := nativeBoundaryIndex(t, api, nil, nil)
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			// Each named fixture owns one independent test method. Running them as a
			// project preserves class-specific compilation and shares the linked VM.
			named := Run(nativeBoundaryIndex(t, api, classes, nil), Options{Parallelism: 1, NoDiskCache: true})
			for _, row := range rows {
				t.Run(row.route+"/"+row.id, func(t *testing.T) {
					t.Logf("NATIVE %s %s %s internal/apextest/%s/org.tsv:%d %s %s", row.id, row.outcome, row.detail, paymentGateDir, row.line, row.route, api)
					var outcome, detail string
					if row.route == "anonymous" {
						outcome, detail = paymentGateAnonymous(t, api, index, runner, sources[row.file])
					} else {
						outcome, detail = paymentGateNamed(t, named, row.className())
					}
					if outcome != row.outcome || detail != row.detail {
						t.Fatalf("Glade %s %q, native %s %q", outcome, detail, row.outcome, row.detail)
					}
				})
			}
		})
	}
}

func (r paymentGateRow) className() string {
	return strings.TrimSuffix(filepath.Base(r.file), ".cls")
}

func paymentGateNamed(t *testing.T, run testreport.Run, class string) (string, string) {
	t.Helper()
	for _, ex := range run.ExcludedClasses {
		if ex.ClassName == class {
			return "CompileError", ex.Message
		}
	}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.ClassName != class || c.MethodName != "probe" {
				continue
			}
			if c.Status == testreport.StatusPass {
				return "Pass", ""
			}
			if c.Problem != nil && (c.Status == testreport.StatusFail || c.Status == testreport.StatusRuntimeError) {
				return "Exception", c.Problem.Type + ": " + c.Problem.NativeResultMessage()
			}
			t.Fatalf("Glade test status %s (%+v)", c.Status, c.Problem)
		}
	}
	t.Fatalf("Glade did not report %s.probe", class)
	return "", ""
}

func paymentGateAnonymous(t *testing.T, api string, index typesys.Index, runner *conformanceRunner, source string) (string, string) {
	t.Helper()
	prepared, err := PrepareAnonymousSource(source, index, api)
	if err != nil {
		var decl *AnonymousDeclarationAnalysisError
		if errors.As(err, &decl) {
			return "CompileError", anonymousNativeMessage(decl.Diagnostic)
		}
		t.Fatal(err)
	}
	defer prepared.Close()
	analysis := sema.AnalyzeAnonymous(prepared.Index, prepared.Body, api)
	for _, d := range analysis.Diagnostics {
		if d.Severity == diagnostic.Error {
			return "CompileError", anonymousNativeMessage(d)
		}
	}
	opts := vm.CompileOptions{APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(prepared.Index, prepared.Body, api)}
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, opts)
	if err != nil {
		t.Fatal(err)
	}
	machine := runner.newMachine()
	if err := prepared.RegisterRuntime(machine); err != nil {
		t.Fatal(err)
	}
	_, err = machine.Execute(program)
	if err == nil {
		return "Pass", ""
	}
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatal(err)
	}
	return "Exception", runtimeErr.TestExceptionType() + ": " + runtimeErr.ExceptionMessage()
}
