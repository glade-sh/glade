package redact

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

const fixtureSecret = "fixture-registered-value-0123456789"

func TestTextMasksOnlyRegisteredValues(t *testing.T) {
	r := New(fixtureSecret)
	for input, want := range map[string]string{
		"token " + fixtureSecret + " rejected":      "token " + marker + " rejected",
		fixtureSecret + fixtureSecret:               marker + marker,
		"/work/" + fixtureSecret + "/bin":           "/work/" + marker + "/bin",
		"password=hunter2 pwd='x y' Bearer abc.def": "password=hunter2 pwd='x y' Bearer abc.def",
		"https://user:pass@example.test/path":       "https://user:pass@example.test/path",
		"force://id:value:refresh@example.test":     "force://id:value:refresh@example.test",
		"open /srv/fixture/repo/file.cls: no entry": "open /srv/fixture/repo/file.cls: no entry",
	} {
		if got := r.Text(input); got != want {
			t.Errorf("Text(%q) = %q, want %q", input, got, want)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		path := filepath.Join(home, "project", "Fixture.cls")
		if got := r.Text(path); got != path {
			t.Errorf("Text changed a home path: %q", got)
		}
	}
}

func TestTextMasksEntireUnterminatedBracedValue(t *testing.T) {
	r := Redactor{}
	for _, value := range []string{"{", "{x", "{two words;more", "{two}}parts;more"} {
		if got := r.Text("pwd=" + value); got != "pwd="+marker {
			t.Errorf("Text(%q) = %q", value, got)
		}
	}
	for _, ordinary := range []string{
		"pwd={ok}", "pwd={two}}parts};next", "pwd=ordinary", "note={unfinished",
		"open /src/pwd={fixture/Thing.cls:42", "long_password={fixture",
	} {
		if got := r.Text(ordinary); got != ordinary {
			t.Errorf("Text(%q) = %q", ordinary, got)
		}
	}
}

func TestShortAndCommonValuesAreNotSecrets(t *testing.T) {
	r := New("done", "parser", "1234567", "Password", "localhost", fixtureSecret)
	input := "done: parser 1234567 Password localhost " + fixtureSecret
	if got, want := r.Text(input), "done: parser 1234567 Password localhost "+marker; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
}

func TestRegistersSecretEnvAndAuthFiles(t *testing.T) {
	dir := t.TempDir()
	auth := `{"accessToken":"auth-file-access-value","refreshToken":"auth-file-refresh-value","instanceUrl":"https://fixture.example.test","loginUrl":"plain-login-value"}`
	if err := os.WriteFile(filepath.Join(dir, "fixture.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range secretEnv {
		t.Setenv(name, "")
	}
	for _, name := range secretEnv {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, fixtureSecret)
			if got := fromAuthDirs(nil).Text("value " + fixtureSecret); got != "value "+marker {
				t.Errorf("%s was not registered", name)
			}
		})
	}
	r := fromAuthDirs([]string{dir})
	input := "auth-file-access-value auth-file-refresh-value https://fixture.example.test plain-login-value"
	if got, want := r.Text(input), marker+" "+marker+" https://fixture.example.test plain-login-value"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
}

func TestJSONMasksValuesAndKeepsStructure(t *testing.T) {
	// The second value is also part of member names and of a structural field.
	r := New(fixtureSecret, "parserStatus")
	input := []byte(`{
  "kind": "parserStatus",
  "parserStatus": "ok",
  "parserStatusOK": true,
  "path": "/work/` + fixtureSecret + `/glade",
  "note": "parserStatus",
  "password": "not registered",
  "count": 1.50,
  "list": ["` + fixtureSecret + `", "plain \"quoted\" text"]
}`)
	want := []byte(`{
  "kind": "parserStatus",
  "parserStatus": "ok",
  "parserStatusOK": true,
  "path": "/work/` + marker + `/glade",
  "note": "` + marker + `",
  "password": "not registered",
  "count": 1.50,
  "list": ["` + marker + `", "plain \"quoted\" text"]
}`)
	got := r.JSON(input)
	if !json.Valid(got) || !bytes.Equal(got, want) {
		t.Errorf("JSON = %s", got)
	}
	if clean := []byte(`{"kind":"done","path":"/srv/fixture/repo"}`); !bytes.Equal(r.JSON(clean), clean) {
		t.Error("JSON changed a document with no registered value")
	}
}

func TestJSONMasksEscapedValue(t *testing.T) {
	secret := `fixture "quoted" value\with escapes`
	encoded, err := json.Marshal(map[string]string{"error": "rejected " + secret})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(New(secret).JSON(encoded), &got); err != nil || got["error"] != "rejected "+marker {
		t.Errorf("JSON = %q", got["error"])
	}
	// The same secret inside JSON that is itself embedded in a text message.
	if text := New(secret).Text(string(encoded)); text != `{"error":"rejected `+marker+`"}` {
		t.Errorf("Text = %q", text)
	}
}

func TestJSONKeepsStructuralTimestampAndMasksFreeText(t *testing.T) {
	// A registered value can coincide with part of a timestamp, and a numeric
	// secret can be the whole of a free-text field.
	r := New("2026-11-28", "8675309421")
	input := []byte(`{"kind":"warn","at":"2026-11-28T10:15:30.123456789Z","id":8675309421,"detail":"8675309421","label":"run 2026-11-28 failed"}`)
	want := []byte(`{"kind":"warn","at":"2026-11-28T10:15:30.123456789Z","id":8675309421,"detail":"` + marker + `","label":"run ` + marker + ` failed"}`)
	if got := r.JSON(input); !bytes.Equal(got, want) {
		t.Errorf("JSON = %s", got)
	}
}

func TestErrorMasksMessageAndKeepsCause(t *testing.T) {
	cause := errors.New("start " + fixtureSecret)
	err := New(fixtureSecret).Error(fmt.Errorf("helper failed: %w", cause))
	if err.Error() != "helper failed: start "+marker || !errors.Is(err, cause) {
		t.Errorf("Error = %q", err)
	}
	if New().Error(nil) != nil {
		t.Error("Error(nil) is not nil")
	}
}

// oneByteSink accepts a single byte per Write, as a full pipe might.
type oneByteSink struct{ out bytes.Buffer }

func (w *oneByteSink) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	w.out.WriteByte(data[0])
	if len(data) > 1 {
		return 1, io.ErrShortWrite
	}
	return 1, nil
}

func TestWritersNeverReportAnOffsetInsideTheInput(t *testing.T) {
	r := New(fixtureSecret)
	message := []byte("rejected " + fixtureSecret + " now\n")
	for name, writer := range map[string]func(io.Writer) io.Writer{
		"text": r.TextWriter,
		"json": func(w io.Writer) io.Writer { return r.JSONWriter(w) },
	} {
		sink := &oneByteSink{}
		w := writer(sink)
		input := message
		want := "rejected " + marker + " now\n"
		if name == "json" {
			input = []byte(`{"detail":"rejected ` + fixtureSecret + `"}` + "\n")
			want = `{"detail":"rejected ` + marker + `"}` + "\n"
		}
		// Retry the way io.Copy's callers and loggers do: from the reported offset.
		for rest := input; len(rest) > 0; {
			n, err := w.Write(rest)
			if n != 0 && n != len(rest) {
				t.Fatalf("%s writer reported %d of %d bytes consumed", name, n, len(rest))
			}
			rest = rest[n:]
			if err == nil {
				break
			}
		}
		for i := 0; i < len(want); i++ {
			w.Write(nil)
		}
		if got := sink.out.String(); got != want {
			t.Errorf("%s writer wrote %q, want %q", name, got, want)
		}
	}
}

func TestJSONMasksFirstStringInArrayUnderStructuralKey(t *testing.T) {
	r := New(fixtureSecret)
	input := []byte(`{"status":[["` + fixtureSecret + `"]],"kind":"` + fixtureSecret + `"}`)
	want := `{"status":[["[REDACTED]"]],"kind":"` + fixtureSecret + `"}`
	if got := string(r.JSON(input)); got != want {
		t.Fatal("JSON redaction did not distinguish a scalar discriminator from array contents")
	}
}
