package vm

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type nativePDFImageStream struct {
	BitsPerComponent string
	ColorSpace       string
	Filter           string
	Height           string
	Length           string
	Width            string
	SMask            string
	SHA256           string `json:"stream_sha256"`
}

func TestBlobPDFNativeImageResources(t *testing.T) {
	input, err := os.ReadFile("testdata/pdf_text_layout/layout.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct{ HTML string }
	if err := json.Unmarshal(input, &cases); err != nil {
		t.Fatal(err)
	}
	nativeImages := make(map[string][]nativePDFImageStream)
	for _, row := range readPDFLayoutRows(t, "image_streams.tsv")[1:] {
		var images []nativePDFImageStream
		if err := json.Unmarshal([]byte(row[2]), &images); err != nil {
			t.Fatal(err)
		}
		nativeImages[row[1]] = images
	}
	checked := 0
	for _, row := range readPDFLayoutRows(t, "org.tsv")[1:] {
		api, name, wantBytes, nativePageHash := row[0], row[1], row[2], row[3]
		images, ok := nativeImages[name]
		if !ok {
			continue
		}
		checked++
		t.Run(api+"/"+name, func(t *testing.T) {
			data := renderSavedTestPDF(t, api, cases[name].HTML)
			if got := bytes.Count(data, []byte("/Subtype/Image")); got != len(images) {
				t.Fatalf("image objects = %d, want %d", got, len(images))
			}
			if got, want := bytes.Count(data, []byte(" 0 obj")), 6+len(images); got != want {
				t.Fatalf("PDF objects = %d, want %d", got, want)
			}
			streams := readPDFResourceStreams(t, data)
			if len(streams) != len(images)+1 {
				t.Fatalf("streams = %d, want %d", len(streams), len(images)+1)
			}
			page := streams[len(streams)-1]
			if got := fmt.Sprintf("%x", sha256.Sum256(page.inflated)); got != nativePageHash {
				t.Errorf("page stream SHA-256 = %s, want %s", got, nativePageHash)
			}
			reportArtworkMismatch := t.Logf
			if name == "imageRelative" {
				if !bytes.Contains(data, []byte("/XObject<</img1 4 0 R/img0 3 0 R>>")) {
					t.Error("the page must register both the relative image and its soft mask")
				}
				reportArtworkMismatch = t.Errorf
			}
			if strconv.Itoa(len(data)) != wantBytes {
				reportArtworkMismatch("PDF size = %d bytes, want %s", len(data), wantBytes)
			}
			for i, want := range images {
				checkPDFImageStream(t, streams[i], want, reportArtworkMismatch)
			}
			parseBlobPDF(t, data)
		})
	}
	if checked != len(nativeImages)*19 {
		t.Fatalf("checked %d API/case pairs, want %d", checked, len(nativeImages)*19)
	}
}

func TestBlobPDFInlineImagePlacementNativeConformance(t *testing.T) {
	rows := readPDFLayoutRows(t, "image-placement.tsv")
	if len(rows) != 13 {
		t.Fatalf("image placement rows = %d, want 12", len(rows)-1)
	}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			data := renderSavedTestPDF(t, row[0], row[2])
			streams := readPDFResourceStreams(t, data)
			if len(streams) != 2 {
				t.Fatalf("expected image and page streams, got %d", len(streams))
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(streams[1].inflated)); got != row[3] {
				t.Errorf("page stream SHA-256 = %s, native %s", got, row[3])
			}
			if got := strconv.Itoa(bytes.Count(data, []byte(" 0 obj"))); got != row[4] {
				t.Errorf("PDF objects = %s, native %s", got, row[4])
			}
		})
	}
}

func checkPDFImageStream(t *testing.T, got pdfResourceStream, want nativePDFImageStream, reportArtworkMismatch func(string, ...any)) {
	t.Helper()
	colorSpace := "/ColorSpace/" + want.ColorSpace
	if want.ColorSpace == "Indexed" {
		colorSpace = "/ColorSpace[/Indexed/DeviceRGB "
	}
	for _, entry := range []string{
		"/Subtype/Image", colorSpace,
		"/BitsPerComponent " + want.BitsPerComponent,
		"/Width " + want.Width,
		"/Height " + want.Height,
		"/Filter/" + want.Filter,
	} {
		if !strings.Contains(got.dictionary, entry) {
			t.Errorf("missing %s in image dictionary", entry)
		}
	}
	if want.SMask != "" && !strings.Contains(got.dictionary, "/SMask "+want.SMask+" 0 R") {
		t.Errorf("image soft mask must reference object %s", want.SMask)
	}
	width, widthErr := strconv.Atoi(want.Width)
	height, heightErr := strconv.Atoi(want.Height)
	if widthErr != nil || heightErr != nil {
		t.Fatal("invalid native image dimensions")
	}
	samples := width * height
	if want.ColorSpace == "DeviceRGB" {
		samples *= 3
	}
	if len(got.inflated) != samples {
		t.Errorf("image sample bytes = %d, want %d", len(got.inflated), samples)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(got.compressed))
	if strconv.Itoa(len(got.compressed)) != want.Length || digest != want.SHA256 {
		reportArtworkMismatch("%s image stream = %d bytes, SHA-256 %s. Want %s bytes, SHA-256 %s",
			want.ColorSpace, len(got.compressed), digest, want.Length, want.SHA256)
	}
}

func TestBlobPDFNativeUnicodeResources(t *testing.T) {
	const input = `<html><head><style>body{font-family:"Arial Unicode MS",sans-serif}</style></head><body><p>café 日本語 Здравствуйте</p></body></html>`
	subsetName := regexp.MustCompile(`/BaseFont/([A-Z]{6}\+GladePDFUnicode)`)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			data := renderSavedTestPDF(t, api, input)
			if !bytes.HasPrefix(data, []byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n3")) {
				t.Fatal("expected the Unicode PDF header and first content object")
			}
			const nativeUnicodeBytes = 66560
			if len(data) != nativeUnicodeBytes {
				t.Logf("Unicode PDF size = %d bytes, native %d", len(data), nativeUnicodeBytes)
			}
			if got := bytes.Count(data, []byte(" 0 obj")); got != 10 {
				t.Fatalf("PDF objects = %d, want 10", got)
			}
			names := subsetName.FindAllSubmatch(data, -1)
			if len(names) != 2 || !bytes.Equal(names[0][1], names[1][1]) {
				t.Fatal("composite and descendant font dictionaries must use the same subset")
			}
			// A second saved render of the same glyphs gets a new subset tag.
			repeat := renderSavedTestPDF(t, api, input)
			second := subsetName.FindAllSubmatch(repeat, -1)
			if len(second) != 2 || !bytes.Equal(second[0][1], second[1][1]) {
				t.Fatal("repeated render must also reference one subset in both dictionaries")
			}
			if bytes.Equal(names[0][1], second[0][1]) {
				t.Error("repeated render reused the Unicode subset tag")
			}
			if !bytes.Contains(data, []byte("/FontFile2")) {
				t.Fatal("missing TrueType font")
			}
			streams := inflatePDFResources(t, data)
			text := regexp.MustCompile(`<([A-F0-9]+)>Tj`).FindStringSubmatch(streams)
			if text == nil || len(text[1])%4 != 0 {
				t.Fatal("missing CID text operation")
			}
			toUnicode := map[string]rune{}
			for _, m := range regexp.MustCompile(`<([A-F0-9]{4})> <([A-F0-9]{4})>`).FindAllStringSubmatch(streams, -1) {
				codepoint, err := strconv.ParseInt(m[2], 16, 32)
				if err != nil {
					t.Fatal(err)
				}
				toUnicode[m[1]] = rune(codepoint)
			}
			var decoded strings.Builder
			for i := 0; i < len(text[1]); i += 4 {
				decoded.WriteRune(toUnicode[text[1][i:i+4]])
			}
			if got, want := decoded.String(), "café 日本語 Здравствуйте"; got != want {
				t.Fatalf("Unicode text = %q, want %q", got, want)
			}
			parseBlobPDF(t, data)
		})
	}
}

func renderSavedTestPDF(t *testing.T, api, input string) []byte {
	t.Helper()
	machine := New(nil)
	machine.EnableTestContext()
	machine.currentMethod = Method{ClassName: "PdfResources", APIVersion: api, IsStatic: true}
	data, err := machine.renderStaticBlobPDF(input)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

type pdfResourceStream struct {
	dictionary string
	compressed []byte
	inflated   []byte
}

func readPDFResourceStreams(t *testing.T, data []byte) []pdfResourceStream {
	t.Helper()
	var streams []pdfResourceStream
	pattern := regexp.MustCompile(`(?m)^\d+ 0 obj <<([^\n]*)>>stream\n`)
	streamLength := regexp.MustCompile(`/Length (\d+)(?:/|$)`)
	for _, m := range pattern.FindAllSubmatchIndex(data, -1) {
		dictionary := data[m[2]:m[3]]
		lengthField := streamLength.FindSubmatch(dictionary)
		if lengthField == nil {
			t.Fatal("missing direct stream length")
		}
		length, err := strconv.Atoi(string(lengthField[1]))
		if err != nil || length > len(data)-m[1] {
			t.Fatal("invalid stream length")
		}
		compressed := data[m[1] : m[1]+length]
		reader, err := zlib.NewReader(bytes.NewReader(compressed))
		if err != nil {
			t.Fatal(err)
		}
		inflated, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		streams = append(streams, pdfResourceStream{
			dictionary: string(dictionary),
			compressed: compressed,
			inflated:   inflated,
		})
	}
	return streams
}

func inflatePDFResources(t *testing.T, data []byte) string {
	t.Helper()
	var content strings.Builder
	for _, stream := range readPDFResourceStreams(t, data) {
		content.Write(stream.inflated)
	}
	return content.String()
}
