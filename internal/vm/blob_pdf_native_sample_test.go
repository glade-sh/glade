package vm

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// The capture's clock is known. The two trailer identifiers are properties
// of the individual render. Check their relation separately from the bytes.
func TestBlobPDFNativeSampleBytes(t *testing.T) {
	captured, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/sample62.0_TEST.pdf")
	if err != nil {
		t.Fatal(err)
	}
	checkPDFSampleBytes(t, "62.0", time.Date(2026, 10, 22, 2, 18, 44, 0, time.UTC), captured)
}

func checkPDFSampleBytes(t *testing.T, api string, clock time.Time, captured []byte) {
	t.Helper()
	input := "<html><body><p>Hello PDF world</p></body></html>"
	machine := newSavedToolingPDFMachine(api)
	machine.fakeNow = clock
	got, err := machine.renderStaticBlobPDF(input)
	if err != nil {
		t.Fatal(err)
	}
	ids := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`)
	for _, document := range [][]byte{captured, got} {
		pair := ids.FindSubmatch(document)
		if pair == nil || bytes.Equal(pair[1], pair[2]) {
			t.Fatal("expected two distinct 16-byte trailer IDs")
		}
	}
	if !bytes.Equal(ids.ReplaceAllLiteral(got, nil), ids.ReplaceAllLiteral(captured, nil)) {
		t.Fatal("sample PDF differs outside its document IDs")
	}
}

// Use each saved test's creation time so the comparison covers the entire
// document, including both dates. Fresh trailer IDs are checked separately.
func TestBlobPDFSavedSampleAPIVersions(t *testing.T) {
	data, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/native-api-matrix.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[string]string)
	for line := range strings.Lines(string(data)) {
		cols := strings.SplitN(strings.TrimSuffix(line, "\n"), "\t", 3)
		if len(cols) != 3 {
			t.Fatal("malformed native PDF matrix row")
		}
		if cols[1] == "sample" {
			if _, exists := rows[cols[0]]; exists {
				t.Fatalf("duplicate sample for API %s", cols[0])
			}
			rows[cols[0]] = cols[2]
		}
	}
	date := regexp.MustCompile(`/CreationDate\(D:([0-9]{14})Z\)`)
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			encoded, ok := strings.CutPrefix(rows[api], "System.AssertException: Assertion Failed: SAMPLE_TEST_ROUTE:")
			if !ok {
				t.Fatal("missing native sample assertion")
			}
			captured, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				t.Fatal(err)
			}
			match := date.FindSubmatch(captured)
			if match == nil {
				t.Fatal("missing PDF creation time")
			}
			clock, err := time.Parse("20060102150405", string(match[1]))
			if err != nil {
				t.Fatal(err)
			}
			checkPDFSampleBytes(t, api, clock, captured)
		})
	}
}

// Exact lengths and compressed page contents from API 62.0 executeAnonymous
// renders. Trailer IDs and Info timestamps occur outside the Flate stream.
func TestBlobPDFNativeFormattedContent(t *testing.T) {
	for _, tc := range []struct {
		name, input  string
		size         int
		streamSHA256 string
	}{
		{"malformed_html", "<html><body><p>unclosed <b>bold<p>next</body>", 1111, "74f87debe94f71a3b00881edbd0970a497bc4c3b6adba6223b40ebd5e530d550"},
		{"table", "<html><body><table border=\"1\"><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table></body></html>", 1381, "9df964eb6231b839dc284bc862299c2f847523ec17da3cfe95471d6b06f39b9f"},
		{"css", "<html><head><style>body{font-family:Arial;color:#f00} p{margin:40px}</style></head><body><p>styled</p></body></html>", 958, "096880fda7a3da2b84df6ebf36a82038449e8ad26557a1a8f2383c194386738d"},
		{"simple_html", "<html><body><h1>Title</h1><p>Hello <b>bold</b> world</p></body></html>", 1120, "3aca56230e437a0b76542e223f2df6a2b8287790cca0dc9c99d3ed8f129c3e26"},
		{"not_html", "<<<<not html >>>> & stuff", 962, "47c0f70ee483d49aa3a7007349eace2de1f04f272acf15f3878bc4d3889b2307"},
		{"non_ascii", "<html><body><p>café naïve € 日本語 Здравствуй</p></body></html>", 968, "da7aec003b6b0472cc31edcb08fcfb19767299a1744ba72d7a5f65ae1bafa600"},
		{"helvetica_font", "<html><head><style>body{font-family:Helvetica,sans-serif}</style></head><body><p>helv</p></body></html>", 955, "3e47deaf3d9ad406612d2b589ca5e13498c8f9cf845baa943f5e771485dccd9f"},
		{"landscape_css", "<html><head><style>@page{size:landscape;margin:0}</style></head><body><p>wide</p></body></html>", 951, "0ee91bd51113680c5a81fba730609d35a584e86cda8352ab73db1da508bed21e"},
		{"a4_css", "<html><head><style>@page{size:A4}</style></head><body><p>a4</p></body></html>", 968, "ea9f3718dbdb916f52da9b94af67fa25e92a9634be537fe46080e650f1f622ce"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pdf := renderTextPDF(tc.input, time.Unix(0, 0), "iText 2.0.8 (by lowagie.com)", true, &pdfRenderState{})
			pattern := regexp.MustCompile(`/Length (\d+)>>stream\n`)
			match := pattern.FindSubmatchIndex(pdf)
			if len(match) == 0 {
				t.Fatal("missing content stream")
			}
			length, err := strconv.Atoi(string(pdf[match[2]:match[3]]))
			if err != nil || length > len(pdf)-match[1] {
				t.Fatal("invalid stream length")
			}
			hash := fmt.Sprintf("%x", sha256.Sum256(pdf[match[1]:match[1]+length]))
			if len(pdf) != tc.size || hash != tc.streamSHA256 {
				t.Fatalf("size=%d, stream SHA-256=%s, want %d and %s", len(pdf), hash, tc.size, tc.streamSHA256)
			}
		})
	}
}

func TestBlobPDFSavedRendersUseFreshDocumentIDs(t *testing.T) {
	machine := newSavedToolingPDFMachine("50.0")
	machine.fakeNow = time.Unix(0, 0)
	id := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`)
	seen := map[string]bool{}
	for range 2 {
		doc, err := machine.renderStaticBlobPDF("same")
		if err != nil {
			t.Fatal(err)
		}
		pair := id.FindSubmatch(doc)
		if len(pair) != 3 {
			t.Fatal("missing trailer IDs")
		}
		for _, value := range pair[1:] {
			if seen[string(value)] {
				t.Fatal("reused trailer ID")
			}
			seen[string(value)] = true
		}
	}
}

func newSavedToolingPDFMachine(api string) *VM {
	org := storage.OrgState{}
	org.SetTestToolingAPIVersion(api)
	machine := New(nil)
	machine.SetOrg(&org)
	machine.EnableTestContext()
	machine.currentMethod.ClassName = "Sample"
	machine.currentMethod.APIVersion = api
	return machine
}
