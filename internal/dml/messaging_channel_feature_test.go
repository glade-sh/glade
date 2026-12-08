package dml

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/storage"
)

func TestMessagingChannelInsertAcceptsCaseInsensitiveFeatureConfig(t *testing.T) {
	for _, feature := range []string{"LiveMessageEnabled", "livemessageenabled"} {
		t.Run(feature, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "glade.yml")
			if err := os.WriteFile(path, []byte("org:\n  features: ["+feature+"]\n"), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.LoadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = "67.0"
			storage.ApplyOrgShape(&org, cfg.Org.Features)
			storage.EnsureStandardObject(&org, "MessagingChannel")
			engine := NewEngine(&org)
			result := engine.Insert([]storage.Record{{
				Object: "MessagingChannel",
				Fields: map[string]storage.Value{
					"DeveloperName":        storage.StringValue("Synthetic"),
					"MasterLabel":          storage.StringValue("Synthetic"),
					"MessageType":          storage.StringValue("Text"),
					"MessagingPlatformKey": storage.StringValue("Synthetic"),
				},
			}})[0]
			if !result.Success || result.ID == "" {
				t.Fatalf("MessagingChannel insert = %+v", result)
			}
		})
	}
}
