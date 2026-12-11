package redact

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestStreamMasksAtEveryWriteBoundary(t *testing.T) {
	// One secret is a prefix of the other, and both overlap ordinary text.
	home := filepath.Join(t.TempDir(), "home")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	r := New(fixtureSecret, fixtureSecret+"-longer")
	input := "start fix fixture " + fixtureSecret + " middle " + fixtureSecret + "-longer\npassword=\"kept as written\nend " + fixtureSecret
	input += " opened " + home + "/file; keep " + home + "land"
	want := r.DiagnosticText(input)
	for first := 0; first <= len(input); first++ {
		for second := first; second <= len(input); second += 7 {
			var out bytes.Buffer
			stream := r.DiagnosticStream(&out)
			for _, part := range []string{input[:first], input[first:second], input[second:]} {
				if n, err := stream.Write([]byte(part)); err != nil || n != len(part) {
					t.Fatal("could not write fixture")
				}
				if bytes.Contains(out.Bytes(), []byte("fixture-registered-value-0123456789")) {
					t.Fatalf("stream wrote a registered value at split %d,%d", first, second)
				}
			}
			if err := stream.Close(); err != nil {
				t.Fatal(err)
			}
			if out.String() != want {
				t.Fatalf("split %d,%d: got %q, want %q", first, second, out.String(), want)
			}
		}
	}
}

func TestStreamWritesTextWithoutWaitingForNewline(t *testing.T) {
	var out bytes.Buffer
	stream := New(fixtureSecret).Stream(&out)
	if _, err := stream.Write([]byte("Enter code: ")); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Enter code: " {
		t.Errorf("prompt was held back: %q", out.String())
	}
}

type shortWriter struct {
	out   bytes.Buffer
	limit int
}

func (w *shortWriter) Write(data []byte) (int, error) {
	n := min(w.limit, len(data))
	w.limit -= n
	w.out.Write(data[:n])
	if n < len(data) {
		return n, errors.New("sink is full")
	}
	return n, nil
}

func TestStreamRetryAfterShortWrite(t *testing.T) {
	sink := &shortWriter{limit: 4}
	stream := New(fixtureSecret).Stream(sink)
	input := []byte("first " + fixtureSecret + "\n")
	n, err := stream.Write(input)
	if err == nil || n < 0 || n > len(input) {
		t.Fatal("short write was not reported with a valid input count")
	}
	sink.limit = 1 << 10
	if _, err := stream.Write(input[n:]); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(stream, "second\n"); err != nil {
		t.Fatal(err)
	}
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if got, want := sink.out.String(), "first "+marker+"\nsecond\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStreamDeliversRepeatedOverlappingMatches(t *testing.T) {
	// Each occurrence overlaps the next, so the masked text never ends.
	r := New("fixture-ab-fixture-ab-")
	chunk := strings.Repeat("fixture-ab-", 400)
	var out bytes.Buffer
	stream := r.Stream(&out)
	for range 32 {
		if _, err := io.WriteString(stream, chunk); err != nil {
			t.Fatal(err)
		}
	}
	if out.Len() == 0 {
		t.Fatal("stream withheld the overlapping matches")
	}
	if _, err := io.WriteString(stream, " end\n"); err != nil {
		t.Fatal(err)
	}
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "[REDACTED] end\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStreamBracedAssignmentBoundaries(t *testing.T) {
	r := New(fixtureSecret)
	for text, want := range map[string]string{
		"notice;PWD \t= {two}}parts":              "notice;PWD \t= [REDACTED]",
		"prefix --client-secret  {a\nb":           "prefix --client-secret  [REDACTED]",
		"pwd={" + fixtureSecret + "} done":        "pwd={[REDACTED]} done",
		"ordinarypwd={value":                      "ordinarypwd={value",
		"finished pwd={hello}} ok}; sid={partial": "finished pwd={hello}} ok}; sid=[REDACTED]",
	} {
		for split := 0; split <= len(text); split++ {
			var out bytes.Buffer
			s := r.Stream(&out)
			for _, chunk := range []string{text[:split], text[split:]} {
				if _, err := io.WriteString(s, chunk); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if out.String() != want || r.Text(text) != want {
				t.Fatalf("stream disagrees with complete diagnostic at split %d", split)
			}
		}
	}
}

func TestStreamBoundsOpenBracedCredential(t *testing.T) {
	const prefix = "helper: pwd="
	const payloadSize = 2 << 20
	for _, tc := range []struct {
		name       string
		chunkSize  int
		tail       []string
		wantSuffix string
	}{
		{"chunked EOF", 4096, []string{"}", "}still inside"}, ""},
		{"single large write and close", payloadSize, []string{"}", "}still inside}", " ok; pwd={short}"}, " ok; pwd={short}"},
		{"registered match crosses closing brace", 4096, []string{"end}", "over", "lap done"}, " done"},
		{"partial match crosses closing brace", 4096, []string{"e", "nd}o", "X"}, "oX"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			s := Redactor{exact: []string{"end}overlap"}}.Stream(&out)
			write := func(data []byte) {
				t.Helper()
				n, err := s.Write(data)
				if err != nil || n != len(data) {
					t.Fatalf("write consumed %d of %d bytes: %v", n, len(data), err)
				}
				if cap(s.held) > 256<<10 {
					t.Fatalf("open credential retained a %d-byte buffer", cap(s.held))
				}
			}
			write([]byte(prefix + "{"))
			chunk := bytes.Repeat([]byte("x"), tc.chunkSize)
			for i := 0; i < payloadSize; i += len(chunk) {
				write(chunk)
			}
			for _, part := range tc.tail {
				write([]byte(part))
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if out.String() != prefix+marker+tc.wantSuffix {
				t.Errorf("expected one masked value followed by %q; got %d output bytes", tc.wantSuffix, out.Len())
			}
		})
	}
}
