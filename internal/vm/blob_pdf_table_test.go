package vm

import (
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestBlobPDFNativeTableLayout(t *testing.T) {
	testBlobPDFLayout(t, "tableData", "plain")
}

func TestBlobPDFTablePaginationNativeConformance(t *testing.T) {
	table := func(n int) string {
		return `<table border="1">` + strings.Repeat("<tr><td>x</td></tr>", n) + "</table>"
	}
	inputs := map[string]string{"plain39": table(39), "plain40": table(40), "heading40": "<h1>before</h1>" + table(40), "paragraph40": "<p>before</p>" + table(40)}
	rows := readPDFLayoutRows(t, "table_pagination/org.tsv")[1:]
	if len(rows) != 92 {
		t.Fatalf("expected 92 native table observations, got %d", len(rows))
	}
	for _, row := range rows {
		api, route, name, wantRows, wantHashes := row[0], row[1], row[2], row[4], row[5]
		input, ok := inputs[name]
		if !ok {
			t.Fatalf("unknown table input %q", name)
		}
		wantBytes, err := strconv.Atoi(row[3])
		if err != nil {
			t.Fatal(err)
		}
		t.Run(route+"/"+api+"/"+name, func(t *testing.T) {
			var data []byte
			if route == "istest" {
				data = renderSavedTestPDF(t, api, input)
			} else {
				program, err := CompileAnonymousWithOptions("Blob pdf = Blob.toPdf('"+input+"');", CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := New(nil).Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				data = []byte(result.Vars["pdf"].Fields["value"].Text)
			}
			if len(data) != wantBytes {
				t.Errorf("PDF length = %d, native %d", len(data), wantBytes)
			}
			var counts, hashes []string
			for _, page := range readPDFResourceStreams(t, data) {
				hashes = append(hashes, fmt.Sprintf("%x", sha256.Sum256(page.inflated)))
				counts = append(counts, strconv.Itoa(strings.Count(string(page.inflated), "(x)Tj")))
			}
			if got := strings.Join(hashes, ","); wantHashes != "-" && got != wantHashes {
				t.Errorf("page stream SHA-256 = %s, native %s", got, wantHashes)
			}
			if got := strings.Join(counts, ","); got != wantRows {
				t.Errorf("rows per PDF page = %s, native %s", got, wantRows)
			}
		})
	}
}
