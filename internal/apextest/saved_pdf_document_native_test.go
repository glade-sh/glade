package apextest

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The saved sample carries the entire PDF. Compare every byte outside the
// two UTC dates and two opaque trailer IDs, including producer and xref offsets.
func TestSavedPDFNativeDocument(t *testing.T) {
	dates := regexp.MustCompile(`/ModDate\(D:([0-9]{14}Z)\)/CreationDate\(D:([0-9]{14}Z)\)`)
	ids := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`)
	document := func(t *testing.T, message string) ([]byte, [3]string) {
		t.Helper()
		encoded, ok := strings.CutPrefix(message, "Assertion Failed: SAMPLE_TEST_ROUTE:")
		if !ok {
			t.Fatal("missing saved PDF assertion")
		}
		pdf, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		d, i := dates.FindAllSubmatch(pdf, -1), ids.FindAllSubmatch(pdf, -1)
		if len(d) != 1 || !bytes.Equal(d[0][1], d[0][2]) || len(i) != 1 || bytes.Equal(i[0][1], i[0][2]) {
			t.Fatal("invalid PDF date or document/revision identifier pair")
		}
		if _, err := time.Parse("20060102150405Z", string(d[0][1])); err != nil {
			t.Fatal(err)
		}
		return ids.ReplaceAllLiteral(dates.ReplaceAllLiteral(pdf, []byte("DATES")), []byte("IDS")), [3]string{string(d[0][1]), string(i[0][1]), string(i[0][2])}
	}
	checkRepeatedSavedAssertions(t, "U0158", "blob_pdf_rendering/project/main/default/classes", 50, 68, []string{"PdfProbeTest.sample"}, func(t *testing.T, got string, native []string) {
		actual, values := document(t, got)
		var observed [3][]string
		for _, row := range native {
			want, fields := document(t, row)
			for i, value := range fields {
				observed[i] = append(observed[i], value)
			}
			if !bytes.Equal(want, actual) {
				t.Fatal("saved PDF differs outside capture dates and trailer IDs")
			}
		}
		for i, label := range []string{"document date", "file ID", "revision ID"} {
			checkNativeConstant(t, label, values[i], observed[i])
		}
	})
}
