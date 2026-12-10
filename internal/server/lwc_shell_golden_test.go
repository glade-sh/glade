package server

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/lwcshell"
	"github.com/glade-sh/glade/internal/project"
)

// The reference document is the pre-versioning shell with the app and component
// names removed from its two console errors. Only the asset URLs gain a version query.
func TestLWCShellDocumentOnlyAssetURLsChange(t *testing.T) {
	body := renderLWCShellDocument(project.Project{}, lwcbrowser.PageConfig{}, lwcshell.ShellPage{}, "/lwc/builder", "001000000000001AAA")
	versioned := regexp.MustCompile(`(/lightning/runtime/shell/(?:glade-shell\.css|app\.js))\?v=[0-9a-f]{16}`)
	if got := len(versioned.FindAllString(body, -1)); got != 2 {
		t.Fatalf("versioned asset URLs = %d, want 2", got)
	}
	plain := versioned.ReplaceAllString(body, "$1")
	if strings.Contains(plain, "?v=") {
		t.Fatal("unexpected version query outside the two shell assets")
	}
	const want = "fd807e014b8d697ed1817a2e3d2a41f9a6080689de98f349255cfb17599a2616"
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(plain))); got != want {
		t.Fatalf("document digest without version queries = %s, want %s", got, want)
	}
}
