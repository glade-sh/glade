package vm

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingChannelDMLNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/messaging_channel_dml"
	probe, err := os.ReadFile(filepath.Join(dir, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 262 {
		t.Fatalf("MessagingChannel observations: %d rows, %v", len(rows), err)
	}

	for _, row := range rows[1:] {
		if row[6] != "anonymous" {
			continue
		}
		api, shape, variant, status, fields, message := row[0], row[1], row[2], row[3], row[4], row[5]
		if message == "-" {
			message = ""
		}
		t.Run(api+"/"+shape+"/"+variant, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			if shape != "plain" {
				configDir := filepath.Join(t.TempDir(), "config")
				if err := os.Mkdir(configDir, 0700); err != nil {
					t.Fatal(err)
				}
				settings := `{"edition":"Developer","features":["LiveMessage"]}`
				if shape == "enabled" {
					settings = `{"edition":"Developer","features":["LiveMessage"],"settings":{"liveMessageSettings":{"enableLiveMessage":true}}}`
				}
				if err := os.WriteFile(filepath.Join(configDir, "project-scratch-def.json"), []byte(settings), 0600); err != nil {
					t.Fatal(err)
				}
				storage.ApplyOrgShape(&org, project.OrgShapeFeatures(filepath.Dir(configDir)))
			}
			for _, object := range []string{"MessagingChannel", "Group", "User"} {
				storage.EnsureStandardObject(&org, object)
			}
			machine := New(nil)
			machine.SetOrg(&org)
			body := strings.NewReplacer("VARIANT", variant, "PROBENUM", "12").Replace(string(probe))
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if status == "platform-fault" {
				var fault *RuntimeError
				if !errors.As(err, &fault) || !fault.PlatformFault || len(result.Debug) != 0 {
					t.Fatalf("execute = %v, %v, want an opaque failure without a save result", result.Debug, err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := "R4G2|12|" + status
				if status != "OK" {
					want += "[" + fields + "]:" + message
				}
				if len(result.Debug) != 1 || !strings.HasPrefix(result.Debug[0], want) ||
					((status == "OK" || message != "") && result.Debug[0] != want) {
					t.Fatalf("execute = %v, want %q", result.Debug, want)
				}
			}
			wantRows := 0
			if status == "OK" {
				wantRows = 1
			}
			if got := len(org.Objects["MessagingChannel"].Records); got != wantRows {
				t.Fatalf("saved %d MessagingChannel rows after %s, want %d", got, status, wantRows)
			}
		})
	}
}
