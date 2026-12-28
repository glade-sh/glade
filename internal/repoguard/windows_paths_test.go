package repoguard

import (
	"os/exec"
	"strings"
	"testing"
)

// Use NUL separators so even paths containing newlines or quotes reach the check.
func TestTrackedPathsOnWindows(t *testing.T) {
	cmd := exec.Command("git", "ls-files", "--cached", "-z")
	cmd.Dir = repoRoot(t)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		t.Fatalf("git ls-files: %v (%d bytes)", err, len(out))
	}
	for _, path := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		for _, part := range strings.Split(path, "/") {
			if invalidWindowsComponent(part) {
				t.Errorf("invalid Windows path component %q in %q", part, path)
			}
		}
	}
}

func invalidWindowsComponent(name string) bool {
	if name == "" || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") || strings.ContainsAny(name, `<>:"\|?*`) || strings.IndexFunc(name, func(c rune) bool { return c < 32 }) >= 0 {
		return true
	}
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if n, ok := strings.CutPrefix(base, prefix); ok && n != "" && strings.Contains("123456789¹²³", n) && len([]rune(n)) == 1 {
			return true
		}
	}
	return false
}

func TestWindowsPathComponents(t *testing.T) {
	for _, part := range []string{"aUx", "con.txt", "nul .log", "COM2", "LPT³.zip", "bad?", "a:b", "b\\c", "a\nb", "trailing.", "space "} {
		if !invalidWindowsComponent(part) {
			t.Errorf("accepted %q", part)
		}
	}
	for _, part := range []string{"auxiliary", "component", "com10", "lpt", "data.aux", "example.txt"} {
		if invalidWindowsComponent(part) {
			t.Errorf("refused %q", part)
		}
	}
}
