package vm

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestPDFNativeParagraphPagination(t *testing.T) {
	// These are the byte size and digest of every object through the catalog
	// from the version 50.0 executeAnonymous controls. The Info object follows.
	for _, tc := range []struct {
		paragraphs, words, size int
		digest                  string
	}{
		{44, 20, 2191, "2f61af32c48057929a77688a15cf57b3e8429fb477c68093b6562e6cc9e76ce0"},
		{33, 65, 2950, "70452bdf5170be8e1c77180fa7a6d1bbfdf05cf6759641916f971079b7b585eb"},
		{4, 1900, 5904, "d52b0ebb860c70a55c4061804f51973c0e0e7ddad5a5c3557c7a9709e3b315ee"},
		{1, 190, 1018, "9eadf6e21a7d27c08de95a2c9b64d6929d39cc3e2a12232d7188706f6725f571"},
		{9, 190, 1839, "a4848ab8d4545671348f155dc9b686fe78bbf0871986f78dadb896b34bac7fc3"},
		{77, 190, 11695, "da6c14652763fb0402fdb1990be1fb840fa966355e6d5b9950893431d5436343"},
		{1044, 190, 147764, "ed13facb29098660c7c86db40652cc5201e99faa7c4fcb7bd6423d366aa0ae8a"},
		{150, 1, 3692, "ca5aa9daaa20ff24dd67bca1df2d6572b5b748d4e83ab32056c53c18b41381c7"},
	} {
		t.Run(fmt.Sprintf("%dx%d", tc.paragraphs, tc.words), func(t *testing.T) {
			p := "<p>" + strings.Repeat("word ", tc.words) + "</p>"
			input := "<html><body>" + strings.Repeat(p, tc.paragraphs) + "</body></html>"
			data := renderTextPDF(input, time.Unix(0, 0), "iText 2.0.8 (by lowagie.com)", true, &pdfRenderState{})
			body, _, ok := bytes.Cut(data, []byte("/ModDate("))
			digest := fmt.Sprintf("%x", sha256.Sum256(body))
			if !ok || len(data) != tc.size || digest != tc.digest {
				t.Fatalf("PDF size=%d body SHA-256=%s, want %d and %s", len(data), digest, tc.size, tc.digest)
			}
		})
	}
}

func TestPDFPageClipPreservesTextInk(t *testing.T) {
	for _, tc := range []struct {
		name, input, word string
		ascent, depth     float64
	}{
		{"bottom/image", `<style>@page{size:A4}</style><img src="/img/logo190.png" width="20" height="1015">gypq`, "gypq", 0, 2.616},
		{"bottom/rich-vertical-bar", `<p style="margin:706.575pt">first</p><p><img src="/img/logo190.png" width="20" height="2000">|</p>`, "|", 0, 2.988},
		{"bottom/plain-vertical-bar", strings.Repeat("<p>"+strings.Repeat("| ", 100)+"</p>", 36), "|", 0, 2.988},
		{"top/helvetica-accent", `<p>one</p><div style="page-break-before:always;font-family:Helvetica">Ê</div>`, "\xca", 11.28, 0},
		{"bottom/plain", strings.Repeat("<p>word</p>", 41) + "<p>" + strings.Repeat("gypq ", 475) + "</p>", "gypq", 0, 2.616},
		{"top/break", `<p>one</p><div style="page-break-before:always">Ångström</div>`, "\xc5ngstr\xf6m", 10.98, 0},
		{"top/plain", "<p>" + strings.Repeat("Ångström ", 900) + "</p>", "\xc5ngstr\xf6m", 10.98, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := renderTextPDF(tc.input, time.Time{}, producerString(), true, &pdfRenderState{})
			baseline := regexp.MustCompile(`1 0 0 1 [-0-9.]+ ([-0-9.]+) Tm\n\((?:` + regexp.QuoteMeta(strings.ToValidUTF8(tc.word, "�")) + ` ?)+\)Tj`)
			found := false
			for _, page := range richPDFPageStreams(t, doc) {
				clip := richPDFCoordinates(t, richPDFClip.FindStringSubmatch(page)[1:])
				for _, match := range baseline.FindAllStringSubmatch(page, -1) {
					found = true
					y := richPDFCoordinates(t, match[1:])[0]
					if y-tc.depth < clip[3] || y+tc.ascent > clip[1] {
						t.Errorf("baseline %g puts %q outside page clip %v", y, tc.word, clip)
					}
				}
			}
			if !found {
				t.Fatalf("missing rendered text %q", tc.word)
			}
		})
	}
}
