package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPaymentNeighborNativeRows(t *testing.T) {
	const evidenceDir = "internal/apextest/testdata/conformance"
	for _, fixture := range []struct{ probe, topic string }{
		{"09", "g2p_payment_gateway"},
		{"10", "g2p_payment_mode"},
	} {
		dir := filepath.Join("..", "apextest", "testdata", "conformance", fixture.topic)
		source, err := os.ReadFile(filepath.Join(dir, fixture.probe+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		rows := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
		const header = "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue"
		if rows[0] != header {
			t.Fatalf("%s: invalid native evidence header %q", fixture.topic, rows[0])
		}
		seen := make(map[string]bool)
		for i, row := range rows[1:] {
			fields := strings.Split(row, "\t")
			if len(fields) != 9 {
				t.Fatalf("%s/org.tsv:%d has %d columns", fixture.topic, i+2, len(fields))
			}
			api, route := fields[1], fields[2]
			key := api + "/" + route
			if seen[key] {
				t.Fatalf("%s duplicate native row %s", fixture.topic, key)
			}
			seen[key] = true
			t.Run(fixture.topic+"/"+key, func(t *testing.T) {
				cite := fmt.Sprintf("NATIVE %s %s/%s/org.tsv:%d %s %s", fixture.topic, evidenceDir, fixture.topic, i+2, route, api)
				if fields[0] != "R5G2-"+strings.TrimPrefix(fixture.probe, "0") || fields[3] != "true" || fields[4] != "true" {
					t.Fatalf("%s: unexpected native probe or run status", cite)
				}
				if route != "anonymous" && route != "saved class" || route == "saved class" && fields[6] != api {
					t.Fatalf("%s: invalid native route or class API", cite)
				}
				debug := executePaymentNeighbor(t, string(source), api, route)
				marker := "R5G2|" + fixture.probe + "|"
				want := strings.Split(fields[5], "; ")
				if len(debug) != len(want) {
					t.Fatalf("%s: got %d observations, want %d", cite, len(debug), len(want))
				}
				for n, line := range debug {
					got, found := strings.CutPrefix(line, marker)
					if !found {
						t.Fatalf("%s: unexpected debug marker at observation %d: %s", cite, n+1, line)
					}
					if fixture.probe == "09" {
						// The archived native diagnostics retain only the length of each ID.
						got = paymentGatewayDiagnosticID.ReplaceAllStringFunc(got, func(id string) string { return fmt.Sprintf("<id:%d>", len(id)) })
					}
					if got != want[n] {
						t.Errorf("%s observation %d\n got %q\nwant %q", cite, n+1, got, want[n])
					}
				}
			})
		}
		for version := 50; version <= 68; version++ {
			api := strconv.Itoa(version) + ".0"
			routes := []string{"anonymous"}
			if fixture.probe == "09" {
				routes = append(routes, "saved class")
				if version == 62 || version == 67 {
					routes = []string{"saved class"}
				}
			}
			for _, route := range routes {
				key := api + "/" + route
				if !seen[key] {
					t.Errorf("%s missing native row %s", fixture.topic, key)
				}
			}
		}
	}
}

var paymentGatewayDiagnosticID = regexp.MustCompile(`\b(?:001|0cJ|0XA)[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b`)

func executePaymentNeighbor(t *testing.T, source, api, route string) []string {
	t.Helper()
	org := storage.NewOrgState()
	org.APIVersion = api
	for _, name := range []string{"PaymentGateway", "PaymentGatewayProvider", "NamedCredential", "AlternativePaymentMethod", "CardPaymentMethod", "DigitalWallet", "Payment", "PaymentAuthorization", "PaymentAuthAdjustment", "Refund"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	if route == "saved class" {
		method := Method{Name: "PaymentNeighbor.run", ClassName: "PaymentNeighbor", IsStatic: true, APIVersion: api, SourceContextBound: true, Program: program}
		if err := machine.RegisterClass(Class{Name: "PaymentNeighbor", APIVersion: api, Methods: map[string]Method{"run": method}}); err != nil {
			t.Fatal(err)
		}
		_, err = machine.callMethod(method, nil, &result)
	} else {
		result, err = machine.Execute(program)
	}
	if err != nil {
		t.Fatal(err)
	}
	return result.Debug
}
