package visualforce

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestBlobFieldBindingPreservesFileBytes(t *testing.T) {
	data := strings.Repeat("aGk=\xff\x00", 1<<16)
	got, ok := visualforceFieldStorageValue(vmValueFromStorageValue(storage.BlobValue(data)))
	if !ok || got.Kind != storage.ValueBlob || got.String != data {
		t.Fatal("binding changed file bytes")
	}
}
