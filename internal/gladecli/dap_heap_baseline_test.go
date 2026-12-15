package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dap"
	"github.com/glade-sh/glade/internal/startupcache"
)

func TestDAPSavedTestUsesNativeHeapBaseline(t *testing.T) {
	const api, class, method = "62.0", "HeapLimitCheckpointTest", "blobSync"
	var archive struct {
		Cases []struct {
			ID                string
			Classes           map[string]string
			HeapBaselineBytes int
			Native            map[string]struct {
				Failures []struct{ Class, Method, Message string }
			}
		}
	}
	raw, err := os.ReadFile("../apextest/testdata/conformance/heap_limits.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &archive); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
		fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	var want string
	for _, row := range archive.Cases {
		if row.ID != "HEAP5-CHECKPOINTS" {
			continue
		}
		writeTestFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("test:\n  heapBaselineBytes: %d\n", row.HeapBaselineBytes))
		for name, source := range row.Classes {
			file := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeTestFile(t, file, source)
			writeTestFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		}
		for _, outcome := range row.Native[api].Failures {
			if outcome.Class == class && outcome.Method == method {
				want = outcome.Message
			}
		}
	}
	if want == "" {
		t.Fatal("missing native blobSync checkpoint")
	}

	launch := func(t *testing.T) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), dapTestTimeout)
		defer cancel()
		handler := dap.NewHandler(dap.Snapshot{})
		request := dap.LaunchRequest{ClassName: class, MethodName: method, Source: method + "();"}
		if err := handleDAPLaunch(ctx, handler, request, root, "", false); err != nil {
			t.Fatal(err)
		}
		handler.Handle(dap.Request{Command: dap.CommandConfigurationDone})
		var stderr string
		for {
			select {
			case event := <-handler.Events():
				switch event.Event {
				case "output":
					if output, ok := event.Body.(map[string]any); ok && output["category"] == "stderr" {
						stderr += fmt.Sprint(output["output"])
					}
				case "terminated":
					first, _, _ := strings.Cut(stderr, "\n")
					return first
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	cachePath := filepath.Join(root, startupcache.SubdirDAP, "startup.json")
	var coldCache os.FileInfo
	t.Run("cold", func(t *testing.T) {
		if got := launch(t); got != want {
			t.Errorf("DAP checkpoint = %q, native = %q", got, want)
		}
		coldCache, err = os.Stat(cachePath)
		if err != nil {
			t.Fatalf("cold launch did not publish a disk cache: %v", err)
		}
	})
	t.Run("disk-cache", func(t *testing.T) {
		if got := launch(t); got != want {
			t.Errorf("DAP checkpoint = %q, native = %q", got, want)
		}
		info, err := os.Stat(cachePath)
		if err != nil || coldCache == nil || !os.SameFile(coldCache, info) {
			t.Fatalf("warm launch did not reuse the disk cache: %v", err)
		}
	})
}
