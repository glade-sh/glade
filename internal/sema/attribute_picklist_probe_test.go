package sema

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// R5G2-17 captures the AttributePicklist type boundary independently of DML.
func TestAttributePicklistProbeAPIBoundary(t *testing.T) {
	const source = "AttributePicklist choices = new AttributePicklist(Name='Choices', Code='Choices');"
	for api := 50; api <= 68; api++ {
		t.Run(fmt.Sprint(api), func(t *testing.T) {
			result := AnalyzeAnonymous(typesys.Index{}, source, fmt.Sprintf("%d.0", api))
			if result.HasErrors() != (api < 57) {
				t.Fatalf("diagnostics: %+v", result.Diagnostics)
			}
			if api < 57 {
				for _, item := range result.Diagnostics {
					if item.NativeMessage == "Invalid type: AttributePicklist" {
						return
					}
				}
				t.Fatalf("diagnostics: %+v", result.Diagnostics)
			}
		})
	}
}
