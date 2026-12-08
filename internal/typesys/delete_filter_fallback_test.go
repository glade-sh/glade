package typesys

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
)

func TestVersionEvidenceDeleteFilterSymbolFallback(t *testing.T) {
	symbols := StandardPlatformSymbols()
	symbol := requireStandardSymbol(t, symbols, "Database.DeleteFilter")
	if symbol.Kind != apexast.DeclarationEnum {
		t.Fatalf("kind = %v, want enum", symbol.Kind)
	}
}
