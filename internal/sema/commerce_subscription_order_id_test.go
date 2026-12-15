package sema

import (
	"strings"
	"testing"
)

// capi4_output_json/props.tsv records the native introduction and last
// readable version of each subscription orderId property.
func TestCommerceSubscriptionOrderIDRead(t *testing.T) {
	for _, output := range []string{"Amend", "Cancel", "Renew"} {
		owner := "ConnectApi.CommerceSubscription" + output + "Output"
		source := "public class Probe { public String read(" + owner + " value) { return value.orderId; } }"
		for _, api := range []string{"62.0", "67.0", "68.0"} {
			t.Run(output+"/"+api, func(t *testing.T) {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
				if api == "67.0" {
					if result.HasErrors() {
						t.Fatalf("orderId read rejected: %v", result.Diagnostics)
					}
					return
				}
				for _, d := range result.Diagnostics {
					if strings.Contains(strings.ToLower(d.Message), "orderid") && result.HasErrors() {
						return
					}
				}
				t.Fatalf("missing orderId rejection: %v", result.Diagnostics)
			})
		}
	}
}
