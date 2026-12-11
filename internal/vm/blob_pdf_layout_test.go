package vm

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBlobPDFNativePageGeometry(t *testing.T) {
	testBlobPDFLayout(t, "plain", "a4", "landscape", "landscapeDefault", "zero", "ten", "helvetica")
}

func TestBlobPDFNativeStyledParagraph(t *testing.T) {
	testBlobPDFLayout(t, "styled", "para", "plain")
}

func TestBlobPDFNativeDocumentRoot(t *testing.T) {
	testBlobPDFLayout(t, "notHtml", "rootFixture", "rootBody", "rootBodyUnknown", "rootEntityLess",
		"rootLessBody", "rootLessLessUnknown", "rootLessParagraph", "rootLessPlain", "rootLessUnknown",
		"rootParagraph", "rootPlain", "rootRawText", "rootTextUnknown", "rootUnknown",
		"rootUnknownAttrs", "rootUnknownMixed", "rootUnknownOpen", "rootUnknownSpace")
}

func TestBlobPDFNativeWinAnsiText(t *testing.T) {
	testBlobPDFLayout(t, "accent", "plain")
}

func TestBlobPDFNativeParagraphLayout(t *testing.T) {
	testBlobPDFLayout(t, "brs", "para", "three", "longPara", "longParas", "breakBetween")
}

func TestBlobPDFNativeClippingControls(t *testing.T) {
	checkBlobPDFLayout(t, 4, "wrapTimes", "wrapHelvetica", "margin10", "longInlineHelvetica", "oversizeParagraphMargin")
}

func testBlobPDFLayout(t *testing.T, names ...string) {
	t.Helper()
	checkBlobPDFLayout(t, 19, names...)
}

func checkBlobPDFLayout(t *testing.T, apis int, names ...string) {
	t.Helper()
	input, err := os.ReadFile("testdata/pdf_text_layout/layout.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct{ HTML string }
	if err := json.Unmarshal(input, &cases); err != nil {
		t.Fatal(err)
	}
	rows := readPDFLayoutRows(t, "org.tsv")
	streamStart := regexp.MustCompile(`/Length (\d+)>>stream\n`)
	checked := 0
	for _, row := range rows[1:] {
		api, name := row[0], row[1]
		if !slices.Contains(names, name) {
			continue
		}
		t.Run(api+"/"+name, func(t *testing.T) {
			data := renderSavedTestPDF(t, api, cases[name].HTML)
			var hashes []string
			for _, match := range streamStart.FindAllSubmatchIndex(data, -1) {
				length, err := strconv.Atoi(string(data[match[2]:match[3]]))
				if err != nil || length > len(data)-match[1] {
					t.Fatal("invalid stream length")
				}
				stream, err := zlib.NewReader(bytes.NewReader(data[match[1] : match[1]+length]))
				if err != nil {
					t.Fatal(err)
				}
				content, err := io.ReadAll(stream)
				stream.Close()
				if err != nil {
					t.Fatal(err)
				}
				hashes = append(hashes, fmt.Sprintf("%x", sha256.Sum256(content)))
			}
			if strconv.Itoa(len(data)) != row[2] || strings.Join(hashes, ",") != row[3] {
				t.Errorf("document length %d, page hashes %v; native %s, %s", len(data), hashes, row[2], row[3])
			}
		})
		checked++
	}
	if checked != apis*len(names) {
		t.Fatalf("checked %d API/case pairs", checked)
	}
}

func readPDFLayoutRows(t *testing.T, file string) [][]string {
	t.Helper()
	f, err := os.Open("testdata/pdf_text_layout/" + file)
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
	return rows
}

func TestBlobPDFNativePaginatedParagraphs(t *testing.T) {
	paragraph := "<p>" + strings.Repeat("word ", 190) + "</p>"
	input := "<html><body>" + strings.Repeat(paragraph, 1000000/len(paragraph)) + "</body></html>"
	rows := readPDFLayoutRows(t, "pagination.tsv")
	if len(rows) != 4 {
		t.Fatalf("native pagination rows = %d", len(rows)-1)
	}
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			data := renderSavedTestPDF(t, row[0], input)
			prefix, _, ok := bytes.Cut(data, []byte("/ModDate("))
			if !ok || strconv.Itoa(len(data)) != row[2] || fmt.Sprintf("%x", sha256.Sum256(prefix)) != row[3] {
				t.Errorf("PDF length %d, prefix SHA-256 %x; native %s, %s", len(data), sha256.Sum256(prefix), row[2], row[3])
			}
		})
	}
}

func TestBlobPDFAnonymousImageAndClippingNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			const source = `Blob image = Blob.toPdf('<p>before</p><img width="96" height="24"/><p>after</p>');
				Blob empty = Blob.toPdf('<p style="margin:600pt">Invoice Total</p>');`
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := New(nil).Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			image := []byte(result.Vars["image"].Fields["value"].Text)
			if got := bytes.Count(image, []byte("/Subtype/Image")); got != 1 {
				t.Errorf("image objects = %d, want 1", got)
			}
			imagePage := inflatePDFResources(t, image)
			for _, command := range []string{"q 72 0 0 18 42 705.19 cm /img0 Do Q", "1 0 0 1 42 681 Tm\n(after)Tj"} {
				if !strings.Contains(imagePage, command) {
					t.Errorf("missing native drawing command %q", command)
				}
			}
			empty := []byte(result.Vars["empty"].Fields["value"].Text)
			if pages, text := parseBlobPDF(t, empty); pages != 1 || text != "" {
				t.Errorf("oversized paragraph produced %d pages and text %q", pages, text)
			}
		})
	}
}

func TestBlobPDFPageMarginLeavesRoomForGlyph(t *testing.T) {
	const input = `<style>@page{margin:10pt}@page{margin:299pt}</style><p>W</p>`
	for _, route := range []string{"static", "instance"} {
		t.Run(route, func(t *testing.T) {
			data := blobPDFThroughRoute(t, input, route, time.Time{})
			stream := inflatePDFResources(t, data)
			if !strings.Contains(stream, "10.01 781.99 m") || !strings.Contains(stream, "(W)Tj") {
				t.Fatalf("expected the last usable margin and a glyph: %s", stream)
			}
		})
	}
}
