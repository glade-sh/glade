package gladecli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestUpdateChannel(t *testing.T) {
	for _, tc := range []struct{ flag, version, want string }{
		{"", "v0.4.2", "stable"},
		{"", "0.0.0-dev", "stable"},
		{"", "v0.4.3-preview.2", "preview"},
		{"stable", "v0.4.3-preview.2", "stable"},
		{"preview", "v0.4.2", "preview"},
	} {
		got, err := updateChannel(tc.flag, tc.version)
		if err != nil || got != tc.want {
			t.Errorf("updateChannel(%q, %q) = %q, %v; want %q", tc.flag, tc.version, got, err, tc.want)
		}
	}
	if _, err := updateChannel("beta", "v0.4.2"); err == nil {
		t.Error("an unknown channel was accepted")
	}
}

func TestRunUpdateDryRunChannels(t *testing.T) {
	original := Version
	t.Cleanup(func() { Version = original })
	for _, tc := range []struct {
		version string
		args    []string
		preview bool
	}{
		{"v0.4.2", []string{"update", "--dry-run"}, false},
		{"v0.4.2", []string{"update", "--dry-run", "--channel", "preview"}, true},
		{"v0.4.3-preview.1", []string{"update", "--dry-run"}, true},
		{"v0.4.3-preview.1", []string{"update", "--dry-run", "--channel", "stable"}, false},
	} {
		Version = tc.version
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), tc.args, &stdout, &stderr); code != 0 {
			t.Fatalf("%v: code = %d stderr=%s", tc.args, code, stderr.String())
		}
		if got := strings.Contains(stdout.String(), " update --channel preview"); got != tc.preview {
			t.Errorf("%s %v: preview flag present = %v, want %v\n%s", tc.version, tc.args, got, tc.preview, stdout.String())
		}
		wantStable := tc.version == "v0.4.3-preview.1" && !tc.preview
		if got := strings.Contains(stdout.String(), " update --channel stable"); got != wantStable {
			t.Errorf("%s %v: stable flag present = %v, want %v\n%s", tc.version, tc.args, got, wantStable, stdout.String())
		}
		if !strings.Contains(stdout.String(), "glade "+tc.version) {
			t.Errorf("update output omits the running version %s:\n%s", tc.version, stdout.String())
		}
	}
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"update", "--dry-run", "--channel", "beta"}, &stdout, &stderr); code == 0 {
		t.Fatal("unknown update channel accepted")
	}
}
