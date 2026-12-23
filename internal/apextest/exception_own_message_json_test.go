package apextest

import (
	"path/filepath"
	"testing"
)

// JSON reads and writes the field or property named message that an exception
// class declares, never the text that setMessage and new X('text') store.
// From API 63 JSON refuses exceptions.
//
// NATIVE JSON of an exception's own message testdata/conformance/exception-own-message-json/org.tsv
func TestExceptionOwnMessageJSONNativeConformance(t *testing.T) {
	runIncrementNativeRows(t, filepath.Join("testdata", "conformance", "exception-own-message-json"))
}
