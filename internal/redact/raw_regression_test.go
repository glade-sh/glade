package redact

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"
)

func TestRawRedactionMasksGoJSONEscapes(t *testing.T) {
	const credential = "fixture-json-<&>-\x01-\u2028-credential"
	r := New(credential)
	for _, escapeHTML := range []bool{true, false} {
		var encoded bytes.Buffer
		encoder := json.NewEncoder(&encoded)
		encoder.SetEscapeHTML(escapeHTML)
		if err := encoder.Encode("rejected " + credential + " try again"); err != nil {
			t.Fatal(err)
		}
		assertRawRedaction(t, r, encoded.String(), "\"rejected [REDACTED] try again\"\n")
	}
	assertRawRedaction(t, r, `"unrelated fixture-json-\u0026"`, `"unrelated fixture-json-\u0026"`)
}

func TestRawRedactionMasksUnfinishedEqualsFlag(t *testing.T) {
	r := New()
	assertRawRedaction(t, r, "helper: --password={private}}fixture", "helper: --password=[REDACTED]")
	assertRawRedaction(t, r, "helper: --password={complete}}fixture}", "helper: --password={complete}}fixture}")
	assertRawRedaction(t, r, "helper: --description={unfinished", "helper: --description={unfinished")
}

func assertRawRedaction(t *testing.T, r Redactor, input, want string) {
	t.Helper()
	if got := r.Text(input); got != want {
		t.Errorf("complete text = %q, want %q", got, want)
	}
	for split := 0; split <= len(input); split++ {
		var out bytes.Buffer
		stream := r.Stream(&out)
		if _, err := io.WriteString(stream, input[:split]); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(stream, input[split:]); err != nil {
			t.Fatal(err)
		}
		if err := stream.Close(); err != nil {
			t.Fatal(err)
		}
		if got := out.String(); got != want {
			t.Fatalf("capture split %d = %q, want %q", split, got, want)
		}
	}
}
