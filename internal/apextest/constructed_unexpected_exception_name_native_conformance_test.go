package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConstructedUnexpectedExceptionNameNativeConformance(t *testing.T) {
	runSavedListNativeConformance(t, "constructed-unexpected-exception-name")
}

func TestReportCanonicalConstructedUnexpectedExceptionName(t *testing.T) {
	const class = "VersionProbef15995c22e6b"
	name := class + ".cls"
	body, err := os.ReadFile(filepath.Join("testdata", "conformance", "constructed-unexpected-exception-name", name))
	if err != nil {
		t.Fatal(err)
	}
	lowercase := strings.Replace(string(body), "new UnexpectedException(", "new unexpectedexception(", 1)
	if lowercase == string(body) {
		t.Fatal("fixture is missing the UnexpectedException constructor")
	}
	source := filepath.Join(t.TempDir(), name)
	writeFile(t, source, lowercase)
	for _, api := range []string{"50.0", "58.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			checkExceptionReportProblem(t, api, source, class, "probe", "System.UnexpectedException", "sample")
		})
	}
}
