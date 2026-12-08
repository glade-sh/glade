package gladecli

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// A printed command must reach the program with the same arguments after a
// POSIX shell reads it.
func TestShellCommandRoundTripsThroughSh(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	args := []string{
		"#saved.sqlite", "~/org.sqlite", "a b", "it's", "x=1", "%v", "",
		"plain/path.sqlite", "semi;colon", "tab\there", "back\\slash", "ünïcode",
	}
	command := shellCommand(append([]string{"printf", "%s\\n"}, args...)...)
	out, err := exec.Command("sh", "-c", command).Output()
	if err != nil {
		t.Fatalf("sh -c %q: %v", command, err)
	}
	got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if !slices.Equal(got, args) {
		t.Fatalf("sh -c %q\n got %q\nwant %q", command, got, args)
	}
}

func TestDestructiveSchemaRefreshBackupCommandQuotesCommentStart(t *testing.T) {
	message := destructiveSchemaRefreshError("#saved.sqlite", "#project", map[string]int{"UpgradeLocal__c": 1}).Error()
	want := "Export a backup first: glade db export --db '#saved.sqlite' --project '#project' > exported-fixture.json"
	if !strings.Contains(message, want) {
		t.Fatalf("backup command not quoted:\n%s\nwant line %q", message, want)
	}
}
