package repoguard

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

// Visualforce cookie flags come from Apex. The public playground, loopback
// Slack preview and loopback owner sign-in session flags are pinned below. The
// owner sign-in serves plain HTTP on a loopback address, so it has no Secure.
const cookieSinkFile = "internal/server/visualforce.go"
const publicCookieSinkFile = "internal/playground/public_sessions.go"
const slackCookieSinkFile = "internal/server/slack_preview.go"
const ownerCookieSinkFile = "internal/server/owner_browser_link.go"

// cookieSinkScope reports whether the cookie-sink review scans rel: every
// non-test Go file of the working tree except the directories its walk
// skips. The shared walk already skips .git and node_modules.
func cookieSinkScope(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		switch part {
		case "third_party", "dist", "bin":
			return false
		}
	}
	return true
}

// cookieSinkFileScan holds a reviewed session cookie file's pinned flags.
type cookieSinkFileScan struct {
	literals       int
	setCookieCalls int
	safe           bool
}

// cookieSinkScanFile inspects one parsed non-test Go file for response cookie
// sinks. The returned uses are the file's http.SetCookie and http.Cookie
// references. The session cookie sinks also pin transport and SameSite flags.
func cookieSinkScanFile(rel string, file *ast.File) ([]string, *cookieSinkFileScan) {
	var sink *cookieSinkFileScan
	sameSite := "SameSiteLaxMode"
	if rel == publicCookieSinkFile || rel == slackCookieSinkFile || rel == ownerCookieSinkFile {
		sink = &cookieSinkFileScan{}
	}
	if rel == slackCookieSinkFile || rel == ownerCookieSinkFile {
		sameSite = "SameSiteStrictMode"
	}
	var uses []string
	ast.Inspect(file, func(node ast.Node) bool {
		if literal, ok := node.(*ast.CompositeLit); ok && sink != nil {
			if typ, ok := literal.Type.(*ast.SelectorExpr); ok && typ.Sel.Name == "Cookie" {
				if pkg, ok := typ.X.(*ast.Ident); ok && pkg.Name == "http" {
					sink.literals++
					flags := map[string]bool{}
					for _, element := range literal.Elts {
						kv, ok := element.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, ok := kv.Key.(*ast.Ident)
						if !ok {
							continue
						}
						flags[key.Name] = false
						switch value := kv.Value.(type) {
						case *ast.Ident:
							flags[key.Name] = value.Name == "true"
						case *ast.SelectorExpr:
							pkg, ok := value.X.(*ast.Ident)
							flags[key.Name] = ok && pkg.Name == "http" && value.Sel.Name == sameSite
						case *ast.BinaryExpr:
							if rel == slackCookieSinkFile && key.Name == "Secure" && value.Op == token.NEQ {
								field, hasField := value.X.(*ast.SelectorExpr)
								right, hasRight := value.Y.(*ast.Ident)
								flags[key.Name] = hasField && field.Sel.Name == "TLS" && hasRight && right.Name == "nil"
							}
						}
					}
					_, hasDomain := flags["Domain"]
					secure := flags["Secure"] || rel == ownerCookieSinkFile
					hostOnly := rel == publicCookieSinkFile || !hasDomain
					sink.safe = secure && flags["HttpOnly"] && flags["SameSite"] && hostOnly
				}
			}
		}
		switch n := node.(type) {
		case *ast.SelectorExpr:
			if pkg, ok := n.X.(*ast.Ident); ok && pkg.Name == "http" && (n.Sel.Name == "SetCookie" || n.Sel.Name == "Cookie") {
				uses = append(uses, rel+": http."+n.Sel.Name)
				if sink != nil && n.Sel.Name == "SetCookie" {
					sink.setCookieCalls++
				}
			}
		}
		return true
	})
	return uses, sink
}

// The shared scan walks the working tree once and parses each in-scope Go
// file once for both structural guards; this guard reports the cookie-sink
// review's findings from that parse.
func TestResponseCookieSinksAreReviewed(t *testing.T) {
	var found []string
	visualforceFound := false
	sessions := make(map[string]*cookieSinkFileScan)
	for _, file := range structuralScanFiles(t) {
		found = append(found, file.cookieUses...)
		if file.cookieSink != nil {
			sessions[file.rel] = file.cookieSink
		}
	}
	if len(found) == 0 {
		t.Fatalf("expected the cookie sink in %s; update this guard if it moved", cookieSinkFile)
	}
	for _, use := range found {
		if strings.HasPrefix(use, cookieSinkFile+":") {
			visualforceFound = true
		} else if !strings.HasPrefix(use, publicCookieSinkFile+":") && !strings.HasPrefix(use, slackCookieSinkFile+":") && !strings.HasPrefix(use, ownerCookieSinkFile+":") {
			t.Errorf("unreviewed response cookie sink %s", use)
		}
	}
	if !visualforceFound {
		t.Errorf("expected Visualforce cookie sink in %s", cookieSinkFile)
	}
	for _, policy := range []struct{ file, flags string }{
		{publicCookieSinkFile, "Secure, HttpOnly and SameSite=Lax"},
		{slackCookieSinkFile, "Secure for TLS, HttpOnly, host-only scope and SameSite=Strict"},
		{ownerCookieSinkFile, "HttpOnly, host-only scope and SameSite=Strict"},
	} {
		sink := sessions[policy.file]
		if sink == nil || sink.literals != 1 || sink.setCookieCalls != 1 || !sink.safe {
			t.Errorf("session cookie in %s must pin %s (scan=%+v)", policy.file, policy.flags, sink)
		}
	}
}
