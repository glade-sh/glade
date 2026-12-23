package gladecli

import (
	"html"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Without Node.js no LWC preview can compile. The terminal must not call the
// shell ready, and a browser must get the reason as a page, not as JSON.
func TestDevLWCWithoutNodeSaysSoInTheTerminalAndTheBrowser(t *testing.T) {
	for _, tc := range []struct{ name, node string }{
		{"not installed", ""},
		{"override with markup", "<script>node"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			t.Setenv("GLADE_NODE", tc.node)
			var progress strings.Builder
			ready, output := startPreviewWithProgress(t, &progress, "dev", "lwc", "--project", writePreviewProject(t), "--progress")
			var sentence string
			for _, line := range strings.Split(output, "\n") {
				if strings.HasPrefix(line, "LWC previews cannot compile: ") {
					sentence = line
				}
			}
			if sentence == "" {
				t.Fatalf("startup output does not say why:\n%s", output)
			}
			if got := progress.String(); strings.Contains(got, "Shell ready") || strings.Contains(got, "dev lwc ready") {
				t.Errorf("progress calls the shell ready:\n%s", got)
			}
			match := signInLinkLine.FindStringSubmatch(output)
			if match == nil {
				t.Fatalf("startup output has no sign-in link:\n%s", output)
			}
			browser := newBrowser(t)
			openInBrowser(t, browser, match[1])
			for _, route := range []string{"/lwc", "/lwc/preview/component/c/signInProbe"} {
				resp, body := getAccepting(t, browser, ready.URL+route, "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
				if resp.StatusCode != http.StatusNotImplemented || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
					t.Fatalf("%s: browser got %d %q %s", route, resp.StatusCode, resp.Header.Get("Content-Type"), body)
				}
				if !strings.Contains(html.UnescapeString(body), sentence) || strings.Contains(body, "UNSUPPORTED_FEATURE") || strings.Contains(body, "<script") {
					t.Errorf("%s: page does not give the terminal sentence %q safely:\n%s", route, sentence, body)
				}
				for header, want := range map[string]string{
					"Content-Security-Policy": "default-src 'none'",
					"X-Content-Type-Options":  "nosniff",
					"Cache-Control":           "no-store",
				} {
					if !strings.Contains(resp.Header.Get(header), want) {
						t.Errorf("%s: %s = %q, want %q", route, header, resp.Header.Get(header), want)
					}
				}
				resp, body = getAccepting(t, browser, ready.URL+route, "*/*")
				if resp.StatusCode != http.StatusNotImplemented || !strings.Contains(body, `"errorCode":"UNSUPPORTED_FEATURE"`) {
					t.Errorf("%s: other requests got %d %s", route, resp.StatusCode, body)
				}
			}
		})
	}
}

func getAccepting(t *testing.T, client *http.Client, url, accept string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(body)
}
