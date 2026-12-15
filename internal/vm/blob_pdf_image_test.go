package vm

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	nethtml "golang.org/x/net/html"
)

func TestBlobPDFBuiltInImageBytes(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/blob_pdf_rendering/image-layout.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]string{
		"known":    `<p>before</p><img src="/img/logo190.png"/><p>after</p>`,
		"baseline": `<p>before</p><p>after</p>`,
	}
	dates := regexp.MustCompile(`D:[0-9]{14}Z`)
	ids := regexp.MustCompile(`/ID \[<[a-f0-9]{32}><[a-f0-9]{32}>\]`)
	for _, row := range rows[1:] {
		input, ok := body[row[1]]
		if !ok {
			continue
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			machine := New(nil)
			machine.SetToolingExecuteAnonymous(true)
			machine.anonymousEntry = true
			machine.currentMethod.APIVersion = row[0]
			machine.fakeNow = time.Unix(0, 0)
			got, err := machine.renderStaticBlobPDF("<html><body>" + input + "</body></html>")
			if err != nil {
				t.Fatal(err)
			}
			stable := ids.ReplaceAllLiteral(dates.ReplaceAllLiteral(got, []byte("D:00000000000000Z")), []byte("/ID [<> <>]"))
			if strconv.Itoa(len(got)) != row[2] || fmt.Sprintf("%x", sha256.Sum256(stable)) != row[3] {
				t.Errorf("PDF bytes=%d normalized SHA-256=%x, want %s and %s", len(got), sha256.Sum256(stable), row[2], row[3])
			}
		})
	}
}

func TestBlobPDFMissingImagePlacement(t *testing.T) {
	f, err := os.Open("../apextest/testdata/conformance/blob_pdf_rendering/image-placement.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			machine := New(nil)
			machine.SetToolingExecuteAnonymous(true)
			machine.anonymousEntry = true
			machine.currentMethod.APIVersion = row[0]
			doc, err := machine.renderStaticBlobPDF("<html><body>" + row[2] + "</body></html>")
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Count(doc, []byte(" 0 obj")); strconv.Itoa(got) != row[4] {
				t.Errorf("PDF objects=%d, want %s", got, row[4])
			}
			if !bytes.Contains(doc, []byte("/ColorSpace[/Indexed/DeviceRGB")) ||
				!bytes.Contains(doc, []byte("/Subtype/Image/Height 48")) ||
				!bytes.Contains(doc, []byte("/Type/XObject/Width 48")) {
				t.Error("missing indexed 48 by 48 image")
			}
			paint := richPDFPageStreams(t, doc)[0]
			if got := fmt.Sprintf("%x", sha256.Sum256([]byte(paint))); got != row[3] {
				t.Errorf("page content SHA-256=%s, want %s", got, row[3])
			}
		})
	}
}

func TestRichBlobPDFRejectsOversizedLengths(t *testing.T) {
	for _, length := range []string{"1e100pt", "-1e100pt"} {
		if _, ok := pdfCSSLength(length); ok {
			t.Errorf("accepted oversized CSS length %s", length)
		}
	}
	img := &nethtml.Node{Attr: []nethtml.Attribute{{Key: "width", Val: "1e100"}}}
	if width := pdfNumericAttribute(img, "width", -1); width != -1 {
		t.Errorf("oversized image width parsed as %g", width)
	}
	for _, input := range []string{
		`<style>@page{margin:350pt}</style>large`,
		`<p style="font-size:32767pt">large</p>`,
		`<p style="margin-left:32767pt">large</p>`,
		`<p style="margin:533.999pt">large</p>`,
		`<p style="margin-left:533.999pt">large</p>`,
		`<p style="margin:527.999pt">large</p>`,
		`<p style="margin:527.95pt">large</p>`,
		`<p style="margin-left:-350pt">large</p>`,
		`<p style="font-size:1e100pt">large</p>`,
		`<p style="margin-left:-1e100pt">large</p>`,
		`<p>large<img src="/img/logo190.png" width="1e100"></p>`,
	} {
		t.Run(input, func(t *testing.T) {
			doc := renderTextPDF(input, time.Time{}, producerString(), true, &pdfRenderState{})
			paint := strings.Join(richPDFPageStreams(t, doc), "")
			if strings.Contains(input, "<img ") {
				if got := len(richPDFImageDraw.FindAllStringSubmatch(paint, -1)); got != 1 {
					t.Fatalf("got %d image draws, want one", got)
				}
			}
			assertRichPDFBaseline(t, paint, "large")
			if strings.Contains(paint, "Inf") || strings.Contains(paint, "NaN") || !strings.Contains(paint, "1 0 0 1 42 ") || !strings.Contains(paint, "(large)Tj") {
				t.Fatalf("invalid page contents: %s", paint)
			}
		})
	}
}

func TestRichBlobPDFRejectsOversizedDerivedImageLength(t *testing.T) {
	machine := newSavedToolingPDFMachine("62.0")
	doc, err := machine.renderStaticBlobPDF(`<p>large<img src="/img/logo190.png" height="43689"></p>`)
	if err != nil {
		t.Fatal(err)
	}
	paint := strings.Join(richPDFPageStreams(t, doc), "")
	if !strings.Contains(paint, "(large)Tj") {
		t.Fatalf("missing adjacent text: %s", paint)
	}
	images := richPDFImageDraw.FindAllStringSubmatch(paint, -1)
	if len(images) != 1 {
		t.Fatalf("got %d image draws, want one", len(images))
	}
	for _, dimension := range images[0][1:3] {
		value, err := strconv.ParseFloat(dimension, 64)
		if err != nil || !(value > 0 && value <= maxPDFCSSLength) {
			t.Errorf("invalid image dimension %s pt", dimension)
		}
	}
}

func richPDFPageStreams(t *testing.T, doc []byte) []string {
	t.Helper()
	var pages []string
	for _, match := range regexp.MustCompile(`<</Filter/FlateDecode/Length [0-9]+>>stream\n`).FindAllIndex(doc, -1) {
		reader, err := zlib.NewReader(bytes.NewReader(doc[match[1]:]))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		pages = append(pages, string(body))
	}
	if len(pages) == 0 {
		t.Fatal("missing page streams")
	}
	return pages
}
