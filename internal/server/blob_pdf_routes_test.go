package server

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/visualforce"
)

func TestVisualforcePDFLocalAndConfiguredHTTPRouteTwins(t *testing.T) {
	for _, external := range []bool{false, true} {
		for _, renderAs := range []bool{false, true} {
			t.Run(fmt.Sprintf("external=%v/renderAs=%v", external, renderAs), func(t *testing.T) {
				if external && runtime.GOOS == "windows" {
					t.Skip("external renderer fixture requires a POSIX executable script")
				}
				t.Setenv(visualforce.PDFCommandEnvironmentVariable, "")
				restore := visualforce.SetPDFRendererForTest(nil)
				defer restore()
				org := testOrg()
				source := testSourceMetadata(t)
				root := source.Project.Root
				if external {
					command := filepath.Join(t.TempDir(), "render-pdf")
					if err := os.WriteFile(command, []byte("#!/bin/sh\nwhile IFS= read -r line || [ -n \"$line\" ]; do :; done\nprintf '%%PDF-1.4 external renderer'\n"), 0700); err != nil {
						t.Fatal(err)
					}
					t.Setenv(visualforce.PDFCommandEnvironmentVariable, command)
				}
				attr := ""
				if renderAs {
					attr = ` renderAs="pdf"`
				}
				writeServerTestFile(t, filepath.Join(root, "force-app/main/default/pages/Invoice.page"), `<apex:page`+attr+`><style>@page{margin:400pt}</style><p>one</p><p>Invoice Total</p><p style="font-family:Helvetica">`+strings.Repeat("m", 26)+" "+strings.Repeat("m", 30)+`</p><div style="page-break-before:always"></div><p>two</p><select><option>United States</option><option>Canada</option></select></apex:page>`)
				reloaded, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				source, err = NewSourceMetadataFromProject(reloaded)
				if err != nil {
					t.Fatal(err)
				}
				handler := newVisualforceHTMLTestServer(t, &org, source)
				url := "/apex/Invoice"
				if !renderAs {
					url += "?renderAs=pdf"
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
				}
				if !external {
					var text strings.Builder
					data := rec.Body.Bytes()
					ids := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`).FindSubmatch(data)
					if ids == nil || !bytes.Equal(ids[1], ids[2]) {
						t.Fatal("expected matching IDs in a new Visualforce PDF")
					}
					for _, m := range regexp.MustCompile(`/Length (\d+)>>stream\n`).FindAllSubmatchIndex(data, -1) {
						n, _ := strconv.Atoi(string(data[m[2]:m[3]]))
						if n > len(data)-m[1] {
							t.Fatal("invalid stream length")
						}
						r, err := zlib.NewReader(bytes.NewReader(data[m[1] : m[1]+n]))
						if err != nil {
							t.Fatal(err)
						}
						content, err := io.ReadAll(r)
						r.Close()
						if err != nil {
							t.Fatal(err)
						}
						text.Write(content)
					}
					if got := text.String(); !strings.Contains(got, "36 756 m") || !strings.Contains(got, "(Invoice Total)Tj") ||
						!strings.Contains(got, "("+strings.Repeat("m", 26)+")Tj") || !strings.Contains(got, "("+strings.Repeat("m", 30)+")Tj") {
						t.Fatalf("HTTP PDF clipped invoice text: %q", got)
					}
					if !strings.Contains(text.String(), "(United States Canada)Tj") {
						t.Fatalf("HTTP PDF option text=%q", text.String())
					}
				}
				data := rec.Body.String()
				if external {
					if data != "%PDF-1.4 external renderer" {
						t.Fatal("configured renderer was not used")
					}
				} else if !strings.Contains(data, "/Type/Pages/Count 2") || !strings.Contains(data, "/BaseFont/Times-Roman") || !strings.Contains(data, "/Filter/FlateDecode") {
					t.Fatal("missing shared PDF layout")
				}
			})
		}
	}
}

// The logo and paragraph controls were captured through Tooling GET.
func TestToolingExecuteAnonymousBlobPDFNativeConformance(t *testing.T) {
	dates := regexp.MustCompile(`D:[0-9]{14}Z`)
	ids := regexp.MustCompile(`/ID \[<[a-f0-9]{32}><[a-f0-9]{32}>\]`)
	logo := `System.debug(EncodingUtil.base64Encode(Blob.toPdf('<html><body><p>before</p><img src="/img/logo190.png"/><p>after</p></body></html>')));`
	paragraphs := `String html = '<html><body>';
		for (Integer i = 0; i < 150; i++) { html += '<p>word </p>'; }
		System.debug(EncodingUtil.base64Encode(Blob.toPdf(html + '</body></html>')));`
	for _, c := range []struct {
		name, api, apex, cutoff, digest string
		size                            int
	}{
		{"logo", "50.0", logo, "", "953d36867335e0e665e1a5ea544a59e39812f103dca22555d649d319b33ac769", 16610},
		{"logo", "68.0", logo, "", "953d36867335e0e665e1a5ea544a59e39812f103dca22555d649d319b33ac769", 16610},
		{"paragraphs", "50.0", paragraphs, "/ModDate(", "ca5aa9daaa20ff24dd67bca1df2d6572b5b748d4e83ab32056c53c18b41381c7", 3692},
	} {
		t.Run(c.api+"/"+c.name, func(t *testing.T) {
			org := testOrg()
			rec := httptest.NewRecorder()
			path := "/services/data/v" + c.api + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(c.apex)
			New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			var result struct {
				Success, Compiled bool
				Logs              string
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || !result.Compiled || !result.Success {
				t.Fatalf("executeAnonymous status=%d response=%s", rec.Code, rec.Body)
			}
			doc, err := base64.StdEncoding.DecodeString(result.Logs)
			if err != nil {
				t.Fatal(err)
			}
			stable := ids.ReplaceAllLiteral(dates.ReplaceAllLiteral(doc, []byte("D:00000000000000Z")), []byte("/ID [<> <>]"))
			if c.cutoff != "" {
				prefix, _, ok := bytes.Cut(doc, []byte(c.cutoff))
				if !ok || !bytes.Contains(prefix, []byte("/Type/Pages/Count 6")) {
					t.Fatal("missing six-page tree")
				}
				stable = prefix
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(stable))
			if len(doc) != c.size || digest != c.digest {
				t.Errorf("PDF size=%d digest=%s, want %d and %s", len(doc), digest, c.size, c.digest)
			}
		})
	}
}
