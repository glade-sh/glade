package vm

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestBlobPDFSavedLayoutNativeBytes(t *testing.T) {
	const folder = "testdata/conformance/saved_blob_pdf_layout"
	data, err := os.ReadFile(folder + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	para := "<p>" + strings.Repeat("word ", 190) + "</p>"
	page := func(body string) string { return "<html><body>" + body + "</body></html>" }
	inputs := map[string]Value{
		"one_mb_text_run": String(page(strings.Repeat("x", 1000000))),
		"one_mb_paras":    String(page(strings.Repeat(para, 1000000/len(para)))),
		"same1":           String("<p>same</p>"),
		"same2":           String("<p>same</p>"),
		"empty":           String(""),
		"small_paras":     String(page(strings.Repeat(para, 2))),
		"boundary_page":   String(page(strings.Repeat(para, 6))),
		"null":            Null,
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if rows[0] != "api_version\tcase\toutcome\tbyte_length\tsha256\tpdf_gzip_hex" {
		t.Fatal("unexpected capture header")
	}
	seen := make(map[string]bool)
	for _, line := range rows[1:] {
		r := strings.Split(line, "\t")
		if len(r) != 6 {
			t.Fatal("invalid PDF capture row")
		}
		api, name := r[0], r[1]
		input, ok := inputs[name]
		key := api + "/" + name
		if !ok || seen[key] {
			t.Fatalf("unexpected capture %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			machine := New(nil)
			machine.EnableTestContext()
			machine.Globals["htmlInput"] = input
			opts := CompileOptions{APIVersion: api}
			body, err := CompileAnonymousWithOptions("return Blob.toPdf(markup);", opts)
			if err != nil {
				t.Fatal(err)
			}
			err = machine.RegisterMethod(Method{
				Name: "PDFLayoutTest.render", ClassName: "PDFLayoutTest",
				IsStatic: true, Access: "public", ReturnType: "Blob", APIVersion: api,
				Params: []Param{{Name: "markup", Type: "String"}}, Program: body,
			})
			if err != nil {
				t.Fatal(err)
			}
			invoke, err := CompileAnonymousWithOptions("Blob pdf=PDFLayoutTest.render(htmlInput);", opts)
			if err != nil {
				t.Fatal(err)
			}
			var native []byte
			if name != "null" {
				if r[2] != "PDF" {
					t.Fatal("missing native PDF")
				}
				native = decodeCapturedPDF(t, r[3], r[4], r[5])
				machine.fakeNow = capturedPDFTime(t, native)
			}
			result, err := machine.ExecuteInClass(invoke, "PDFLayoutTest")
			if name == "null" {
				var fault *RuntimeError
				if !errors.As(err, &fault) {
					t.Fatalf("expected captured exception, got %v", err)
				}
				if got := fault.Type + "|" + fault.ExceptionMessage(); got != r[2] {
					t.Fatalf("got %s, want %s", got, r[2])
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			assertCapturedPDFBytes(t, []byte(result.Vars["pdf"].Fields["value"].Text), native)
		})
	}
	for v := 50; v <= 68; v++ {
		for name := range inputs {
			if !seen[fmt.Sprintf("%d.0/%s", v, name)] {
				t.Fatalf("missing API %d case %s", v, name)
			}
		}
	}
}

func decodeCapturedPDF(t *testing.T, length, digest, encoded string) []byte {
	t.Helper()
	packed, err := hex.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		t.Fatal(err)
	}
	native, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(len(native)) != length || fmt.Sprintf("%x", sha256.Sum256(native)) != digest {
		t.Fatal("captured PDF integrity check failed")
	}
	return native
}
