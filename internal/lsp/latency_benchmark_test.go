package lsp

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// BenchmarkProjectLatency sends framed LSP messages through Serve. It measures
// initialize independently of project loading, as the CLI does. Editor
// requests run on an open, indexed project, after one warmup per request.
// The edit timings exclude the configurable debounce and include the semantic
// overlay and the publishDiagnostics notification.
func BenchmarkProjectLatency(b *testing.B) {
	const classes = 1000
	sources := make(map[string]string, classes)
	for i := range classes {
		name := fmt.Sprintf("Fixture%04d", i)
		var source strings.Builder
		fmt.Fprintf(&source, "public class %s {\n", name)
		for j := range 12 {
			fmt.Fprintf(&source, "    public Integer method%02d() { return %d; }\n", j, j)
		}
		source.WriteString("}\n")
		sources[name] = source.String()
	}
	p, uris := overlayServeProject(b, sources)
	const name = "Fixture0999"
	uri := uris[name]
	meta := schema.Schema{}
	index, artifacts := typesys.BuildWithArtifacts(p, meta)
	if index.HasErrors() || len(index.Types) != classes {
		b.Fatalf("fixture index has %d types and diagnostics %v", len(index.Types), index.Diagnostics)
	}
	base := Base{
		Index: index, Project: p, Artifacts: &artifacts,
		RebuildOverlay: func(_ context.Context, overlay *typesys.SourceOverlay) (typesys.Index, typesys.BuildArtifacts, error) {
			index, artifacts := typesys.BuildWithArtifactsOverlay(p, meta, overlay)
			return index, artifacts, nil
		},
	}
	doc := TextDocumentIdentifier{URI: uri}
	pos := Position{Line: 0, Character: len("public class ")}
	for _, operation := range []string{"initialize", "didChange", "completion", "hover", "definition", "references"} {
		b.Run(operation, func(b *testing.B) {
			handler := NewPendingHandler()
			handler.SetDiagnosticsDebounce(0)
			client := startServe(b, handler)
			if operation == "initialize" {
				benchmarkLatency(b, func(int) time.Duration {
					elapsed, payload := benchmarkRequest(client, "initialize", InitializeParams{RootURI: string(uriFromPath(p.Root))})
					var result InitializeResult
					if err := json.Unmarshal(payload, &result); err != nil || result.ServerInfo == nil || result.ServerInfo.Name != "glade" {
						b.Fatalf("initialize response = %s, %v", payload, err)
					}
					return elapsed
				})
			} else {
				config := base
				state := sema.NewIncrementalState()
				config.AnalyzeOverlay = func(i typesys.Index, a *typesys.BuildArtifacts) sema.Result {
					result, _ := state.Analyze(i, sema.AnalyzeOptions{Diagnostics: true, ExportTypes: true, BuildArtifacts: a})
					return result
				}
				config.Analyze = func(i typesys.Index) sema.Result { return config.AnalyzeOverlay(i, &artifacts) }
				handler.SetBase(config)
				client.send(openMessage(uri, sources[name]))
				waitBenchmarkDiagnostics(client, uri, 0)
				if operation == "didChange" {
					old := "0"
					benchmarkLatency(b, func(i int) time.Duration {
						next, want := "'wrong'", 1
						if i%2 != 0 {
							next, want = "1", 0
						}
						start := len("    public Integer method00() { return ")
						change := DidChangeTextDocumentParams{
							TextDocument: VersionedTextDocumentIdentifier{URI: uri, Version: i + 2},
							ContentChanges: []TextDocumentContentChangeEvent{{
								Range: &Range{Start: Position{Line: 1, Character: start}, End: Position{Line: 1, Character: start + len(old)}},
								Text:  next,
							}},
						}
						old = next
						begin := time.Now()
						client.send(map[string]any{"method": "textDocument/didChange", "params": change})
						waitBenchmarkDiagnostics(client, uri, want)
						return time.Since(begin)
					})
				} else {
					var params any
					switch operation {
					case "completion":
						params = CompletionParams{TextDocument: doc, Position: Position{Line: 0, Character: pos.Character + len("Fixture")}}
					case "hover":
						params = HoverParams{TextDocument: doc, Position: pos}
					case "definition":
						params = DefinitionParams{TextDocument: doc, Position: pos}
					case "references":
						params = ReferenceParams{TextDocument: doc, Position: pos, Context: ReferenceContext{IncludeDeclaration: true}}
					}
					method := "textDocument/" + operation
					_, expected := benchmarkRequest(client, method, params)
					if len(expected) == 0 || string(expected) == "null" || string(expected) == "[]" {
						b.Fatalf("%s returned no result", method)
					}
					benchmarkLatency(b, func(int) time.Duration {
						elapsed, payload := benchmarkRequest(client, method, params)
						if !slices.Equal(payload, expected) {
							b.Fatalf("%s response changed", method)
						}
						return elapsed
					})
				}
			}
			benchmarkRequest(client, "shutdown", nil)
			client.send(map[string]any{"method": "exit"})
			select {
			case err := <-client.served:
				if err != nil {
					b.Fatal(err)
				}
			case <-time.After(2 * time.Second):
				b.Fatal("server did not exit after benchmark")
			}
		})
	}
}

func benchmarkLatency(b *testing.B, operation func(int) time.Duration) {
	b.Helper()
	samples := make([]time.Duration, b.N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range samples {
		samples[i] = operation(i)
	}
	b.StopTimer()
	slices.Sort(samples)
	b.ReportMetric(float64(samples[(len(samples)-1)/2].Nanoseconds())/1000, "p50-us")
	b.ReportMetric(float64(samples[len(samples)-1-len(samples)/20].Nanoseconds())/1000, "p95-us")
}

func benchmarkRequest(client *serveClient, method string, params any) (time.Duration, json.RawMessage) {
	begin := time.Now()
	client.send(map[string]any{"id": 1, "method": method, "params": params})
	for {
		message := client.mustNext(30 * time.Second)
		if string(message["id"]) != "1" {
			continue
		}
		if message["error"] != nil {
			client.t.Fatalf("%s error = %s", method, message["error"])
		}
		return time.Since(begin), message["result"]
	}
}

func waitBenchmarkDiagnostics(client *serveClient, uri DocumentURI, want int) {
	for {
		message := client.mustNext(30 * time.Second)
		if string(message["method"]) != "\"textDocument/publishDiagnostics\"" {
			client.t.Fatalf("expected diagnostics, got %v", message)
		}
		var params PublishDiagnosticsParams
		if err := json.Unmarshal(message["params"], &params); err != nil {
			client.t.Fatal(err)
		}
		if params.URI == uri && len(params.Diagnostics) == want {
			return
		}
	}
}
