package apextest

import (
	"path/filepath"
	"testing"
)

// An exception class may declare its own field or property named message. It is
// a variable apart from the text that setMessage and new X('text') store, so
// only a second write to the declared member itself breaks a final one.
//
// NATIVE final and other members named message of an exception testdata/conformance/exception-own-message/org.tsv
func TestExceptionOwnMessageFinalFieldNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		runIncrementNativeRows(t, filepath.Join("testdata", "conformance", "exception-own-message"))
	})
}
