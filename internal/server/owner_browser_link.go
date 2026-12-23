package server

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
)

const (
	ownerBrowserLinkPrefix   = "/glade/open/"
	ownerBrowserCookiePrefix = "glade_owner_"
)

// OwnerBrowserLink signs the owner's browser in to one private loopback
// listener without a credential prompt. The link carries a random ticket that
// works once. Opening it sets a session cookie and continues to a page fixed
// when the link was made. The cookie holds its own random value, never the
// owner capability: browsers send a cookie to every port on the same host.
type OwnerBrowserLink struct {
	origin  string
	target  string
	ticket  string
	cookie  string
	session string
	used    atomic.Bool
}

// NewOwnerBrowserLink returns a link that signs in and continues to target, an
// absolute URL on the listener.
func NewOwnerBrowserLink(target string) (*OwnerBrowserLink, error) {
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("sign-in link target: %w", err)
	}
	host, port, err := net.SplitHostPort(parsed.Host)
	if err != nil || parsed.Scheme != "http" || parsed.User != nil || !net.ParseIP(host).IsLoopback() || strings.HasPrefix(parsed.Path, "//") {
		return nil, fmt.Errorf("sign-in link target must be a page on a loopback listener: %q", target)
	}
	var random [64]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, fmt.Errorf("generate sign-in link: %w", err)
	}
	return &OwnerBrowserLink{
		origin:  "http://" + parsed.Host,
		target:  parsed.RequestURI(),
		ticket:  base64.RawURLEncoding.EncodeToString(random[:32]),
		cookie:  ownerBrowserCookiePrefix + port,
		session: base64.RawURLEncoding.EncodeToString(random[32:]),
	}, nil
}

// URL returns the one-time link. It ends with the page it opens, so a person
// can see where it goes.
func (l *OwnerBrowserLink) URL() string {
	return l.origin + ownerBrowserLinkPrefix + l.ticket + l.target
}

// matches reports whether the request opens this link, used or not.
func (l *OwnerBrowserLink) matches(r *http.Request) bool {
	if l == nil || r.Method != http.MethodGet {
		return false
	}
	rest, ok := strings.CutPrefix(r.URL.Path, ownerBrowserLinkPrefix)
	if !ok {
		return false
	}
	ticket, _, _ := strings.Cut(rest, "/")
	return capabilityMatches(ticket, l.ticket)
}

// redeem reports whether this call used the ticket. Only one call can.
func (l *OwnerBrowserLink) redeem() bool {
	return l.used.CompareAndSwap(false, true)
}

func (l *OwnerBrowserLink) hasSession(r *http.Request) bool {
	if l == nil {
		return false
	}
	for _, cookie := range r.CookiesNamed(l.cookie) {
		if capabilityMatches(cookie.Value, l.session) {
			return true
		}
	}
	return false
}

// open signs the browser in and continues to the page. The page never comes
// from the request, so the link cannot send the browser anywhere else.
func (l *OwnerBrowserLink) open(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: l.cookie, Value: l.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Location", l.target)
	w.WriteHeader(http.StatusSeeOther)
}

// withoutOwnerBrowserCookies removes every Glade sign-in cookie, including one
// for another listener on this host, and keeps the project's own cookies.
func withoutOwnerBrowserCookies(r *http.Request) *http.Request {
	headers := r.Header.Values("Cookie")
	if !strings.Contains(strings.Join(headers, ";"), ownerBrowserCookiePrefix) {
		return r
	}
	kept := make([]string, 0, len(headers))
	for _, header := range headers {
		for _, part := range strings.Split(header, ";") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.HasPrefix(part, ownerBrowserCookiePrefix) {
				kept = append(kept, part)
			}
		}
	}
	r = r.Clone(r.Context())
	r.Header.Del("Cookie")
	if len(kept) != 0 {
		r.Header.Set("Cookie", strings.Join(kept, "; "))
	}
	return r
}
