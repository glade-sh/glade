package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	ownerLinkTestOrigin     = "http://127.0.0.1:1789"
	ownerLinkTestCapability = "fixture-owner-credential"
)

func newOwnerLinkTestHandler(t *testing.T, target string) (*OwnerBrowserLink, http.Handler, *http.Header) {
	t.Helper()
	t.Setenv("GLADE_SERVER_CAPABILITY", "")
	t.Setenv("GLADE_SERVER_ALLOWED_HOSTS", "")
	t.Setenv("GLADE_SERVER_PROXY_ORIGINS", "")
	link, err := NewOwnerBrowserLink(ownerLinkTestOrigin + target)
	if err != nil {
		t.Fatal(err)
	}
	seen := http.Header{}
	handler := GuardHTTPAuthorityWithOptions(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Clone()
		w.WriteHeader(http.StatusNoContent)
	}), "127.0.0.1:1789", AuthorityOptions{OwnerCapability: ownerLinkTestCapability, BrowserLink: link})
	return link, handler, &seen
}

func ownerLinkRequest(handler http.Handler, method, url, site string, cookies ...*http.Cookie) *http.Response {
	req := httptest.NewRequest(method, url, nil)
	if site != "" {
		req.Header.Set("Sec-Fetch-Site", site)
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Result()
}

func openOwnerLink(t *testing.T, link *OwnerBrowserLink, handler http.Handler) *http.Cookie {
	t.Helper()
	resp := ownerLinkRequest(handler, http.MethodGet, link.URL(), "none")
	if resp.StatusCode != http.StatusSeeOther || len(resp.Cookies()) != 1 {
		t.Fatalf("sign-in link returned %d with %d cookies, want 303 with one", resp.StatusCode, len(resp.Cookies()))
	}
	return resp.Cookies()[0]
}

func TestOwnerBrowserLinkSignsInOnce(t *testing.T) {
	const target = "/playground/?example=refinement-service"
	link, handler, _ := newOwnerLinkTestHandler(t, target)
	if !strings.HasPrefix(link.URL(), ownerLinkTestOrigin+"/") || !strings.HasSuffix(link.URL(), target) {
		t.Fatalf("link = %q", link.URL())
	}
	resp := ownerLinkRequest(handler, http.MethodGet, link.URL(), "none")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != target || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("sign-in link returned %d to %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	cookies := resp.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("sign-in link set %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "" || !strings.HasSuffix(cookie.Name, "1789") {
		t.Fatalf("session cookie = %+v", cookie)
	}
	if strings.Contains(link.URL(), cookie.Value) || cookie.Value == ownerLinkTestCapability || strings.Contains(link.URL(), ownerLinkTestCapability) {
		t.Fatal("the link, the session and the owner credential must be separate values")
	}

	if resp := ownerLinkRequest(handler, http.MethodGet, link.URL(), "none"); resp.StatusCode != http.StatusUnauthorized || len(resp.Cookies()) != 0 {
		t.Fatalf("a used link without a session returned %d", resp.StatusCode)
	}
	if resp := ownerLinkRequest(handler, http.MethodGet, link.URL(), "none", cookie); resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("a used link in the signed-in browser returned %d", resp.StatusCode)
	}
	req := httptest.NewRequest(http.MethodGet, link.URL(), nil)
	req.Header.Set("Sec-Fetch-Site", "none")
	req.SetBasicAuth("glade", ownerLinkTestCapability)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("a used link with owner credentials returned %d", rec.Code)
	}
}

func TestOwnerBrowserLinkOnlyOpensItsOwnPage(t *testing.T) {
	link, handler, _ := newOwnerLinkTestHandler(t, "/lwc")
	ticketURL := strings.TrimSuffix(link.URL(), "/lwc")
	for name, url := range map[string]string{
		"wrong ticket": ownerLinkTestOrigin + "/glade/open/not-the-ticket/lwc",
		"no ticket":    ownerLinkTestOrigin + "/glade/open/",
	} {
		if resp := ownerLinkRequest(handler, http.MethodGet, url, "none"); resp.StatusCode != http.StatusUnauthorized || len(resp.Cookies()) != 0 {
			t.Fatalf("%s returned %d", name, resp.StatusCode)
		}
	}
	for _, tc := range []struct{ method, site string }{
		{http.MethodPost, "none"}, {http.MethodHead, "none"}, {http.MethodGet, "cross-site"}, {http.MethodGet, "same-site"},
	} {
		if resp := ownerLinkRequest(handler, tc.method, link.URL(), tc.site); resp.StatusCode == http.StatusSeeOther || len(resp.Cookies()) != 0 {
			t.Fatalf("%s from %s signed in", tc.method, tc.site)
		}
	}
	// None of the refused requests used the ticket, and the path after it does
	// not choose the page.
	resp := ownerLinkRequest(handler, http.MethodGet, ticketURL+"//evil.example/lwc", "none")
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/lwc" {
		t.Fatalf("link returned %d to %q, want 303 to /lwc", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestOwnerBrowserSessionFollowsBasicRequestRules(t *testing.T) {
	link, handler, _ := newOwnerLinkTestHandler(t, "/lwc")
	cookie := openOwnerLink(t, link, handler)
	const page = ownerLinkTestOrigin + "/lwc/api/x"
	for _, tc := range []struct {
		name, method, site string
		cookie             *http.Cookie
		want               int
	}{
		{"typed address", http.MethodGet, "none", cookie, http.StatusNoContent},
		{"page request", http.MethodPost, "same-origin", cookie, http.StatusNoContent},
		{"another website", http.MethodGet, "cross-site", cookie, http.StatusForbidden},
		{"another local port", http.MethodPost, "same-site", cookie, http.StatusForbidden},
		{"no browser metadata", http.MethodGet, "", cookie, http.StatusForbidden},
		{"wrong session", http.MethodGet, "same-origin", &http.Cookie{Name: cookie.Name, Value: "guess"}, http.StatusUnauthorized},
		{"owner credential as session", http.MethodGet, "same-origin", &http.Cookie{Name: cookie.Name, Value: ownerLinkTestCapability}, http.StatusUnauthorized},
		{"another listener's name", http.MethodGet, "same-origin", &http.Cookie{Name: "glade_owner_1790", Value: cookie.Value}, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if resp := ownerLinkRequest(handler, tc.method, page, tc.site, tc.cookie); resp.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.want)
			}
		})
	}
	t.Run("shadowed cookie name", func(t *testing.T) {
		shadow := &http.Cookie{Name: cookie.Name, Value: "planted"}
		if resp := ownerLinkRequest(handler, http.MethodGet, page, "same-origin", shadow, cookie); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status = %d", resp.StatusCode)
		}
	})
}

func TestOwnerBrowserSessionStaysOutOfProjectCode(t *testing.T) {
	link, handler, seen := newOwnerLinkTestHandler(t, "/lwc")
	cookie := openOwnerLink(t, link, handler)
	const page = ownerLinkTestOrigin + "/apex/Probe"
	resp := ownerLinkRequest(handler, http.MethodGet, page, "same-origin",
		&http.Cookie{Name: "theme", Value: "dark"}, cookie, &http.Cookie{Name: "glade_owner_1790", Value: "other-listener"}, &http.Cookie{Name: "apex__visit", Value: "2"})
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if got := seen.Values("Cookie"); len(got) != 1 || got[0] != "theme=dark; apex__visit=2" {
		t.Fatalf("project code saw cookies %q", got)
	}
	if resp := ownerLinkRequest(handler, http.MethodGet, page, "same-origin", cookie); resp.StatusCode != http.StatusNoContent || seen.Values("Cookie") != nil {
		t.Fatalf("status = %d, project code saw cookies %q", resp.StatusCode, seen.Values("Cookie"))
	}
}

func TestOwnerBrowserLinkNeedsPrivateLoopbackListener(t *testing.T) {
	for _, target := range []string{"http://192.0.2.10:1789/lwc", "https://127.0.0.1:1789/lwc", "http://localhost:1789/lwc", "http://127.0.0.1:1789//evil.example", "/lwc"} {
		if _, err := NewOwnerBrowserLink(target); err == nil {
			t.Errorf("NewOwnerBrowserLink(%q) made a link", target)
		}
	}
	link, _, _ := newOwnerLinkTestHandler(t, "/lwc")
	exposed := GuardHTTPAuthorityWithOptions(http.NotFoundHandler(), "127.0.0.1:1789",
		AuthorityOptions{OwnerCapability: ownerLinkTestCapability, BrowserLink: link}, "0.0.0.0:1789")
	if resp := ownerLinkRequest(exposed, http.MethodGet, link.URL(), "none"); resp.StatusCode != http.StatusForbidden || len(resp.Cookies()) != 0 {
		t.Fatalf("a network listener accepted the sign-in link: %d", resp.StatusCode)
	}
}
