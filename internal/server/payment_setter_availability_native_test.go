package server

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestToolingPaymentSetterAvailabilityNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_payment_setter_availability/org.tsv"
	file, err := os.Open(fixture)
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

	org := testOrg()
	org.Features = []string{"PaymentPlatform", "OrderManagement"}
	handler := New(&org)
	replayed := 0
	for _, row := range rows[1:] {
		api, route, receiver, setter, argument, outcome := row[0], row[1], row[2], row[3], row[4], row[5]
		if route != "anonymous" {
			continue
		}
		replayed++
		t.Run(strings.Join([]string{api, receiver, setter, argument}, "/"), func(t *testing.T) {
			locals := receiver + " receiver = null; "
			arg := ""
			if argument != "" {
				locals += argument + " value = null; "
				arg = "value"
			}
			body := fmt.Sprintf("{ %sif (receiver != null) receiver.%s(%s); }", locals, setter, arg)
			got := toolingDeclarationResponse(t, handler, "tooling-rest", api, []byte(body))
			if outcome == "compiled" {
				if got["compiled"] != "true" || got["success"] != "true" {
					t.Fatalf("want successful execution, got %v", got)
				}
			} else if got["compiled"] != "false" || got["success"] != "false" || got["compileProblem"] != outcome {
				t.Fatalf("want compile failure %q, got %v", outcome, got)
			}
		})
	}
	if replayed != 19*44 {
		t.Fatalf("replayed %d Tooling rows, want %d", replayed, 19*44)
	}
}
