//go:build unix

package apextest

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// A group-writable root that this user owns gets one short line with the
// command that fixes it. A world-writable root keeps the full warning.
func TestPersistedVisualforceDigestWarningText(t *testing.T) {
	if mode := os.Getenv("GLADE_TEST_DIGEST_WARNING_TEXT"); mode != "" {
		root := privateVisualforceDigestTestRoot(t)
		perm := os.FileMode(0775)
		if mode == "world" {
			perm = 0777
		}
		if err := os.Chmod(root, perm); err != nil {
			t.Fatal(err)
		}
		if err := loadVisualforceDigestCache(root, nil); err != nil {
			t.Fatal(err)
		}
		return
	}
	const full = "cannot verify project root"
	for mode, want := range map[string][]string{
		"group": {"warning: Visualforce digest cache is off, so each start is slower: project root ", " is group-writable. In that folder run: chmod g-w ."},
		"world": {"warning: Visualforce digest cache disabled: cannot verify project root ", "chmod go-w"},
	} {
		t.Run(mode, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestPersistedVisualforceDigestWarningText$")
			cmd.Env = append(os.Environ(), "GLADE_TEST_DIGEST_WARNING_TEXT="+mode)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("child: %v\n%s", err, out)
			}
			for _, part := range want {
				if !strings.Contains(string(out), part) {
					t.Fatalf("missing %q:\n%s", part, out)
				}
			}
			if strings.Count(string(out), "warning: ") != 1 || (mode == "group" && strings.Contains(string(out), full)) {
				t.Fatalf("want exactly the %s warning:\n%s", mode, out)
			}
		})
	}
}
