package gladecli

import (
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/lsp"
)

func TestLSPShutdownSucceedsAfterProjectLoadFailure(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	handler := lsp.NewPendingHandler()
	done := make(chan error, 1)
	go func() {
		done <- serveLSP(server, server, handler)
		server.Close()
	}()

	if err := lsp.WriteMessage(client, lsp.Request{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "shutdown"}); err != nil {
		t.Fatal(err)
	}
	body, err := lsp.NewProtocolReader(client).Read()
	if err != nil {
		t.Fatal(err)
	}
	var response map[string]json.RawMessage
	if err := json.Unmarshal(body, &response); err != nil || string(response["id"]) != "1" ||
		string(response["result"]) != "null" || response["error"] != nil {
		t.Fatalf("shutdown response = %s, decode error = %v", body, err)
	}

	handler.Fail(errors.New("malformed project manifest"))
	if err := lsp.WriteMessage(client, lsp.Request{JSONRPC: "2.0", Method: "exit"}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("exit after acknowledged shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("LSP server did not return after exit")
	}
}
