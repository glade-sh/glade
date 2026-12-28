package gladecli

import (
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/dap"
)

// The debugger runs anonymous Apex of a project before API 50 at the version
// the project names, as glade exec does: a text that is no Id reads null from
// a Map by Id. The second launch starts from the startup cache.
func TestDAPAnonymousKeepsTheProjectVersion(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"49.0","packageDirectories":[{"path":".","default":true}]}`)
	for _, state := range []string{"cold", "warm"} {
		inR, inW := io.Pipe()
		outR, outW := io.Pipe()
		done := make(chan error, 1)
		go func() {
			done <- runDAP(context.Background(), nil, inR, outW)
		}()
		messages := make(chan map[string]any, 16)
		go readDAPMessages(t, outR, messages)

		writeDAPRequest(t, inW, dap.CommandInitialize, 1, nil)
		writeDAPRequest(t, inW, dap.CommandLaunch, 2, map[string]any{
			"projectRoot":   root,
			"anonymousBody": "String k = 'broken'; Map<Id,String> m = new Map<Id,String>(); System.assertEquals(null, m.get(k));",
		})
		writeDAPRequest(t, inW, dap.CommandConfigurationDone, 3, nil)
		stderr := waitForDAPTerminatedAndStderr(t, messages)
		writeDAPRequest(t, inW, dap.CommandDisconnect, 4, nil)
		_ = inW.Close()
		_ = outW.Close()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(dapTestTimeout):
			t.Fatal("DAP server did not stop")
		}
		if stderr != "" {
			t.Errorf("%s: %s", state, stderr)
		}
	}
}
