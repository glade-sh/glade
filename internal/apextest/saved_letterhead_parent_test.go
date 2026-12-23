package apextest

import (
	"testing"
)

func TestSavedLetterheadParentNative(t *testing.T) {
	testHistoricalLookupTraces(t, "letterhead-parent/org.tsv", []string{"EmailTemplate_EnhancedLetterheadId"}, 62, 67, 68)
}
