package dbmanager_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dbmanager"
	"github.com/glade-sh/glade/internal/storage"
)

func TestEditorRoundTripsBlobBytes(t *testing.T) {
	field := storage.Field{APIName: "VersionData", Type: storage.FieldBlob}
	for _, raw := range []string{"aGk=", "plain ☃", "\nfirst", "a\r\nb", "a\x00b", strings.Repeat("a\xff\r\n\x00", 1<<16)} {
		input := dbmanager.FieldInputFromStorageValue(field, storage.BlobValue(raw))
		encoded, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		var received dbmanager.FieldInput
		if err := json.Unmarshal(encoded, &received); err != nil {
			t.Fatal(err)
		}
		got, null, err := dbmanager.FieldInputToStorageValue(field, received)
		if err != nil || null || got.Kind != storage.ValueBlob || got.String != raw {
			t.Errorf("editor returned %d bytes, want %d, null=%v, err=%v", len(got.String), len(raw), null, err)
		}
	}
}
