package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const paymentSetterFixture = "internal/apextest/testdata/conformance/g2p_payment_setter_availability/org.tsv"

type paymentSetterCase struct{ receiver, setter, argument string }

type paymentSetterObservation struct {
	paymentSetterCase
	route, outcome string
	line           int
}

func readPaymentSetterObservations(t *testing.T) map[string][]paymentSetterObservation {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", paymentSetterFixture))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*2*44 || !slices.Equal(rows[0], []string{"api", "route", "receiver", "setter", "argument", "outcome"}) {
		t.Fatal("expected 44 calls on each of two routes at every API from 50 through 68")
	}
	byAPI := map[string][]paymentSetterObservation{}
	for i, row := range rows[1:] {
		byAPI[row[0]] = append(byAPI[row[0]], paymentSetterObservation{
			paymentSetterCase: paymentSetterCase{row[2], row[3], row[4]},
			route:             row[1], outcome: row[5], line: i + 2,
		})
	}
	return byAPI
}

func (obs paymentSetterObservation) check(t *testing.T, api string, diagnostics []diagnostic.Diagnostic) {
	t.Helper()
	var errors []string
	for _, d := range diagnostics {
		if d.Severity == diagnostic.Error {
			errors = append(errors, semaNativeDiagnosticText(d))
			// executeAnonymous returns one compileProblem. Metadata deploy returns every componentFailure.
			if obs.route == "anonymous" {
				break
			}
		}
	}
	got := "compiled"
	if len(errors) != 0 {
		got = strings.Join(errors, " | ")
	}
	if got != obs.outcome {
		t.Errorf("NATIVE %s.%s(%s) %s:%d %s %s: want %q, got %q", obs.receiver, obs.setter, obs.argument, paymentSetterFixture, obs.line, obs.route, api, obs.outcome, got)
	}
}

func TestPaymentSetterAvailabilityNative(t *testing.T) {
	byAPI := readPaymentSetterObservations(t)
	cases := map[paymentSetterCase]bool{}
	for _, obs := range byAPI["50.0"] {
		if obs.route == "class-deploy" {
			cases[obs.paymentSetterCase] = true
		}
	}
	if len(cases) != 44 {
		t.Fatal("incomplete set of native calls")
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			files := map[string]string{}
			byFile := map[string]paymentSetterObservation{}
			seen := map[string]map[paymentSetterCase]bool{"anonymous": {}, "class-deploy": {}}
			index := typesys.Build(project.Project{Root: t.TempDir(), SourceAPIVersion: api}, schema.Schema{})
			for _, obs := range byAPI[api] {
				group := seen[obs.route]
				if group == nil || group[obs.paymentSetterCase] || !cases[obs.paymentSetterCase] {
					t.Fatalf("unexpected or duplicate native case at line %d", obs.line)
				}
				group[obs.paymentSetterCase] = true
				params := obs.receiver + " receiver"
				locals := obs.receiver + " receiver = null; "
				arg := ""
				if obs.argument != "" {
					params += ", " + obs.argument + " value"
					locals += obs.argument + " value = null; "
					arg = "value"
				}
				call := fmt.Sprintf("receiver.%s(%s);", obs.setter, arg)
				if obs.route == "anonymous" {
					body := "{ " + locals + "if (receiver != null) " + call + " }"
					obs.check(t, api, AnalyzeAnonymous(index, body, api).Diagnostics)
					continue
				}
				name := fmt.Sprintf("PaymentSetter%02d", len(files))
				path := name + ".cls"
				files[path] = fmt.Sprintf("public class %s { public static void probe(%s) { %s } }\n", name, params, call)
				byFile[path] = obs
			}
			if len(seen["anonymous"]) != len(cases) || len(byFile) != len(cases) {
				t.Fatal("missing native rows")
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, files, api)
			byPath := map[string][]diagnostic.Diagnostic{}
			for _, d := range result.Diagnostics {
				path := filepath.Base(d.File)
				if _, ok := byFile[path]; !ok {
					t.Fatalf("unexpected diagnostic: %+v", d)
				}
				byPath[path] = append(byPath[path], d)
			}
			for path, obs := range byFile {
				obs.check(t, api, byPath[path])
			}
		})
	}
}
