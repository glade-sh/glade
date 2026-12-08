//go:build goexperiment.jsonv2

package gladecli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
)

func parseJSONBenchmarkEnvelope() cliJSONEnvelope {
	result := apexast.Result{Files: make([]apexast.File, 0, 1000)}
	for i := 0; i < 1000; i++ {
		decl := apexast.Declaration{Kind: apexast.DeclarationClass, Name: fmt.Sprintf("Example%d", i)}
		for j := 0; j < 20; j++ {
			decl.Members = append(decl.Members, apexast.Declaration{Kind: apexast.DeclarationMethod, Name: fmt.Sprintf("method%d", j), Type: "String"})
		}
		result.Files = append(result.Files, apexast.File{Path: fmt.Sprintf("src/Example%d.cls", i), Kind: apexast.FileKindClass, Declarations: []apexast.Declaration{decl}})
	}
	return cliJSONEnvelope{SchemaVersion: "1.0", Command: "parse", Status: "passed", Data: result}
}

func TestMarshalCLIJSONEnvelopeCompatibility(t *testing.T) {
	for name, env := range map[string]cliJSONEnvelope{
		"parse":  parseJSONBenchmarkEnvelope(),
		"empty":  {SchemaVersion: "1.0", Command: "version", Status: "passed"},
		"values": {SchemaVersion: "1.0", Data: map[string]any{"html": "<&>\u2028", "invalid": string([]byte{0xff}), "raw": json.RawMessage(`{"b":2,"a":1}`), "nil": []string(nil), "empty": []string{}}},
		"error":  {Data: math.NaN()},
	} {
		t.Run(name, func(t *testing.T) {
			var want bytes.Buffer
			encoder := json.NewEncoder(&want)
			encoder.SetIndent("", "  ")
			wantErr := encoder.Encode(env)
			got, gotErr := marshalCLIJSONEnvelope(env)
			if (gotErr == nil) != (wantErr == nil) || (gotErr != nil && gotErr.Error() != wantErr.Error()) {
				t.Fatalf("errors: got %v, want %v", gotErr, wantErr)
			}
			if !bytes.Equal(got, want.Bytes()) {
				t.Fatalf("output differs: got %x, want %x", sha256.Sum256(got), sha256.Sum256(want.Bytes()))
			}
			if name == "parse" {
				t.Logf("parse output sha256 %x", sha256.Sum256(got))
			}
		})
	}
}

func TestWriteParseCLIJSONEnvelopeWriterError(t *testing.T) {
	w := &jsonErrorWriter{}
	err := writeParseCLIJSONEnvelope(w, cliJSONEnvelope{Command: "parse"})
	if !errors.Is(err, io.ErrClosedPipe) || w.writes != 1 {
		t.Fatalf("error = %v, writes = %d", err, w.writes)
	}
	w = &jsonErrorWriter{}
	err = writeParseCLIJSONEnvelope(w, cliJSONEnvelope{Data: math.NaN()})
	if err == nil || w.writes != 0 {
		t.Fatalf("marshal error = %v, writes = %d", err, w.writes)
	}
}

type dbQueryWriteCapture struct {
	output   bytes.Buffer
	maxWrite int
}

func (w *dbQueryWriteCapture) Write(p []byte) (int, error) {
	w.maxWrite = max(w.maxWrite, len(p))
	return w.output.Write(p)
}

func TestStreamDBQueryJSONEnvelopeCompatibility(t *testing.T) {
	row := map[string]any{"Name": "<&>\u2028", "Description": nil, "Related": []any{"child"}}
	env := cliJSONEnvelope{Command: "db query", Status: "passed", Data: dbQueryJSON{
		Query:     "SELECT Name, Description FROM Account",
		TotalSize: 256,
		Done:      true,
		Columns:   []string{"Name", "Description", "Related"},
		Records:   slices.Repeat([]map[string]any{row}, 256),
	}}
	var want, got bytes.Buffer
	if err := writeCLIJSONEnvelope(&want, env); err != nil {
		t.Fatal(err)
	}
	if err := streamCLIJSONEnvelope(struct{ io.Writer }{&got}, env); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatalf("output differs: got %x, want %x", sha256.Sum256(got.Bytes()), sha256.Sum256(want.Bytes()))
	}
	w := &jsonErrorWriter{}
	if err := streamCLIJSONEnvelope(w, env); err != io.ErrClosedPipe || w.writes != 1 {
		t.Fatalf("error = %v, writes = %d", err, w.writes)
	}

	t.Run("bounded writes", func(t *testing.T) {
		const rows = 512
		const maxWrite = 8 << 10
		const record = `{"fields":{"Name":{"kind":"string","string":"Streaming test account"}}}`
		root := t.TempDir()
		db := filepath.Join(root, "stream.sqlite")
		fixture := filepath.Join(root, "fixture.json")
		writeTestFile(t, fixture, `{"version":"glade.storage.v1","objects":[{"name":"Account","records":[`+
			record+strings.Repeat(","+record, rows-1)+`]}]}`)

		var stderr bytes.Buffer
		if code := Run(t.Context(), []string{"db", "seed", "--project", root, "--db", db, "--json", fixture}, io.Discard, &stderr); code != 0 {
			t.Fatalf("seed exit code = %d, stderr = %q", code, stderr.String())
		}
		var stdout dbQueryWriteCapture
		if code := Run(t.Context(), []string{"db", "query", "--project", root, "--db", db, "--json", "SELECT Id, Name FROM Account"}, &stdout, &stderr); code != 0 {
			t.Fatalf("query exit code = %d, stderr = %q", code, stderr.String())
		}

		var result dbQueryJSON
		decodeCLIEnvelopeData(t, stdout.output.Bytes(), "db query", &result)
		if result.TotalSize != rows || len(result.Records) != rows || stdout.output.Len() <= maxWrite {
			t.Fatalf("expected %d rows and a response larger than %d bytes, got %d records, totalSize %d, %d bytes",
				rows, maxWrite, len(result.Records), result.TotalSize, stdout.output.Len())
		}
		if stdout.maxWrite > maxWrite {
			t.Fatalf("largest query write = %d bytes, want at most %d (response = %d bytes)", stdout.maxWrite, maxWrite, stdout.output.Len())
		}
	})
}

func BenchmarkWriteCLIJSONEnvelopeParse(b *testing.B) {
	env := parseJSONBenchmarkEnvelope()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := writeParseCLIJSONEnvelope(io.Discard, env); err != nil {
			b.Fatal(err)
		}
	}
}
