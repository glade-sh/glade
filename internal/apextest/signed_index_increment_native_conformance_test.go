package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
)

func TestSignedIndexIncrementNativeConformanceAPIThrough54(t *testing.T) {
	checkSignedIndexIncrementNativeConformance(t, apexversion.Range{Until: 55})
}

func TestSignedIndexIncrementNativeConformanceAPI55To59(t *testing.T) {
	checkSignedIndexIncrementNativeConformance(t, apexversion.Range{Since: 55, Until: 60})
}

func TestSignedIndexIncrementNativeConformanceAPI60To64(t *testing.T) {
	checkSignedIndexIncrementNativeConformance(t, apexversion.Range{Since: 60, Until: 65})
}

func TestSignedIndexIncrementNativeConformanceAPI65AndLater(t *testing.T) {
	checkSignedIndexIncrementNativeConformance(t, apexversion.Range{Since: 65})
}

func checkSignedIndexIncrementNativeConformance(t *testing.T, versions apexversion.Range) {
	t.Helper()
	replayCapturedApexObservations(t, "testdata/conformance/final_collection_increment/signed-index", versions, matchesCapturedCompileDiagnostic)
}
