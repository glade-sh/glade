package storage

import (
	"path/filepath"
	"strings"
	"testing"
)

// modernc.org/sqlite v1.63.0 reads a zero-length BLOB as []byte{} where it
// used to read nil. Glade stores definitions and records as JSON in BLOB NOT
// NULL columns and never treats a nil scan as absent, so a zero-length payload
// must keep failing to load with the decode error under either driver behavior.
func TestSQLiteZeroLengthBlobPayloadIsRejected(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup string
		want  string
	}{
		{
			name:  "definition",
			setup: `insert into object_definitions(name, definition_json) values('Thing__c', x'')`,
			want:  "decode object definition Thing__c",
		},
		{
			name: "record",
			setup: `insert into object_definitions(name, definition_json) values('Thing__c', cast('{}' as blob));
				insert into records(object_name, id, record_json) values('Thing__c', 'a00000000000001AAA', x'')`,
			want: "decode record Thing__c/a00000000000001AAA",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.db")
			store, err := OpenSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.db.Exec(tc.setup); err != nil {
				store.Close()
				t.Fatal(err)
			}
			var length int
			var isBlob bool
			if err := store.db.QueryRow(`select length(`+tc.name+`_json), typeof(`+tc.name+`_json) = 'blob' from `+
				map[string]string{"definition": "object_definitions", "record": "records"}[tc.name]).Scan(&length, &isBlob); err != nil || length != 0 || !isBlob {
				store.Close()
				t.Fatalf("setup did not store a zero-length BLOB: length %d, blob %t, error %v", length, isBlob, err)
			}
			if _, err := store.Load(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Load with a zero-length %s BLOB: got error %v, want %q", tc.name, err, tc.want)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadSQLite(path); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("LoadSQLite with a zero-length %s BLOB: got error %v, want %q", tc.name, err, tc.want)
			}
		})
	}
}
