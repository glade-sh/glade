package lsp

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// TestHandleJSONMalformedInputNeverPanics feeds hostile JSON-RPC frames to
// every method. A panic here would take down the language server process.
func TestHandleJSONMalformedInputNeverPanics(t *testing.T) {
	methods := []string{
		"initialize", "shutdown_skip", "textDocument/didOpen", "textDocument/didChange",
		"textDocument/didSave", "workspace/didChangeWatchedFiles", "textDocument/didClose",
		"textDocument/documentSymbol", "workspace/symbol", "textDocument/hover",
		"textDocument/completion", "textDocument/definition", "textDocument/references",
		"textDocument/prepareRename", "textDocument/rename", "textDocument/semanticTokens/full",
		"", "nope",
	}
	uris := []string{"", "file:///", "file:///nonexistent/a.cls", "://bad", "file://%zz", "untitled:x", "file:///a/b/../../c.cls"}
	texts := []string{"", "\x00", "public class A {", "class A { void m() { Account a = [SELECT", "}}}}", "\xff\xfe", "/* unterminated", "'unterminated"}
	positions := []string{`{"line":-1,"character":-1}`, `{"line":0,"character":0}`, `{"line":99999,"character":99999}`, `{"line":1,"character":3}`, `{}`, `null`, `"x"`}
	var frames []string
	for _, m := range methods {
		if m == "shutdown_skip" {
			continue
		}
		for _, raw := range []string{``, `null`, `[]`, `{}`, `1`, `"s"`, `{"textDocument":null}`, `{"textDocument":{}}`, `{"textDocument":{"uri":1}}`, `{"changes":[null]}`, `{"contentChanges":[{}]}`, `{"contentChanges":[{"range":{"start":{"line":-5,"character":2},"end":{"line":9,"character":-3}},"text":"x"}]}`} {
			frames = append(frames, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":%q,"params":%s}`, m, orNull(raw)))
		}
	}
	h := NewHandler(typesys.Index{})
	for _, u := range uris {
		for _, tx := range texts {
			ub, _ := json.Marshal(u)
			tb, _ := json.Marshal(tx)
			frames = append(frames, fmt.Sprintf(`{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":%s,"languageId":"apex","version":1,"text":%s}}}`, ub, tb))
			for _, pos := range positions {
				for _, m := range []string{"textDocument/hover", "textDocument/completion", "textDocument/definition", "textDocument/prepareRename"} {
					frames = append(frames, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":%q,"params":{"textDocument":{"uri":%s},"position":%s}}`, m, ub, pos))
				}
				frames = append(frames,
					fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"textDocument/rename","params":{"textDocument":{"uri":%s},"position":%s,"newName":""}}`, ub, pos),
					fmt.Sprintf(`{"jsonrpc":"2.0","id":4,"method":"textDocument/references","params":{"textDocument":{"uri":%s},"position":%s,"context":{"includeDeclaration":true}}}`, ub, pos),
				)
			}
			for _, m := range []string{"textDocument/documentSymbol", "textDocument/semanticTokens/full", "textDocument/didSave", "textDocument/didClose"} {
				frames = append(frames, fmt.Sprintf(`{"jsonrpc":"2.0","id":5,"method":%q,"params":{"textDocument":{"uri":%s}}}`, m, ub))
			}
			frames = append(frames, fmt.Sprintf(`{"jsonrpc":"2.0","method":"textDocument/didChange","params":{"textDocument":{"uri":%s,"version":2},"contentChanges":[{"range":{"start":{"line":0,"character":50},"end":{"line":0,"character":2}},"text":"zz"},{"text":%s}]}}`, ub, tb))
		}
	}
	frames = append(frames, `{`, `[]`, `null`, `{"id":{},"method":5}`, `{"id":1,"method":"workspace/symbol","params":{"query":1}}`)
	for _, f := range frames {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic %v on frame %.200s", r, f)
				}
			}()
			_, _ = h.HandleJSON([]byte(f))
		}()
	}
}

func orNull(s string) string {
	if s == "" {
		return "null"
	}
	return s
}
