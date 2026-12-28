package storage

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestStoredFileBytesRoundTrip(t *testing.T) {
	const name = "ContentVersion"
	const id = ID("068000000000001")
	data := strings.Repeat("aGk=\x00\r\n☃", 1<<15)
	org := NewOrgState()
	obj := NewObjectState(ObjectDefinition{APIName: name, KeyPrefix: "068"})
	obj.PutRecord(id, Record{ID: id, Object: name, Fields: map[string]Value{
		"VersionData": BlobValue(data + "\xff"), "Title": StringValue(data), "Description": StringValue("aGk="),
	}})
	org.Objects[name] = obj
	check := func(t *testing.T, stage string, fields map[string]Value, want string) {
		t.Helper()
		if got := fields["VersionData"]; got.Kind != ValueBlob || got.String != want {
			t.Errorf("%s changed blob bytes (got %d bytes, want %d)", stage, len(got.String), len(want))
		}
		if fields["Title"].String != data || fields["Description"].String != "aGk=" {
			t.Errorf("%s changed neighboring text", stage)
		}
	}
	t.Run("fixture", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteFixture(&buf, FixtureFromOrg(org)); err != nil {
			t.Fatal(err)
		}
		fixture, err := ReadFixture(&buf)
		if err != nil {
			t.Fatal(err)
		}
		check(t, "export", fixture.Objects[0].Records[0].Fields, data+"\xff")
	})
	t.Run("database", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "data.db")
		store, err := OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
		loaded, err := store.LoadForSave()
		if err != nil {
			t.Fatal(err)
		}
		check(t, "load", loaded.Objects[name].Records[id].Fields, data+"\xff")
		for _, suffix := range []string{"\xfe", "aGk=", "\x80"} {
			state := loaded.Objects[name]
			row := state.Records[id].Clone()
			row.Fields["VersionData"] = BlobValue(data + suffix)
			state.PutRecord(id, row)
			loaded.Objects[name] = state
			if err := store.SaveIfChanged(loaded); err != nil {
				t.Fatal(err)
			}
			indexed, err := store.LoadRecordsByID(name, id)
			if err != nil {
				t.Fatal(err)
			}
			check(t, "indexed read", indexed[id].Fields, data+suffix)
			disk, err := LoadSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			check(t, "reopen", disk.Objects[name].Records[id].Fields, data+suffix)
		}
	})
}

func TestBlobJSONKeepsLiteralTextAndBinarySeparate(t *testing.T) {
	literal := BlobValue("aGk=")
	text, err := json.Marshal(literal)
	if err != nil || string(text) != `{"kind":"blob","string":"aGk="}` {
		t.Fatalf("legacy blob changed: %s, %v", text, err)
	}
	want := ListValue(BlobValue("\xff\x00"), literal, BlobValue(""), BlobValue("\ufffd"), NullValue())
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Value
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatal("mixed blob values changed on JSON round trip")
	}
}
