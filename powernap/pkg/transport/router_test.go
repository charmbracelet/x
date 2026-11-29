package transport

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"
)

// TestConnectionRoutesServerMessages drives the router through a real
// jsonrpc2 connection, as a language server would.
func TestConnectionRoutesServerMessages(t *testing.T) {
	t.Parallel()

	client, server := net.Pipe()
	t.Cleanup(func() { server.Close() })
	conn, err := NewConnection(t.Context(), client, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	gotParams := make(chan json.RawMessage, 1)
	conn.RegisterHandler("workspace/configuration", func(context.Context, string, json.RawMessage) (any, error) {
		return []string{"cfg"}, nil
	})
	conn.RegisterHandler("shutdown", func(_ context.Context, _ string, params json.RawMessage) (any, error) {
		return string(params), nil
	})
	conn.RegisterNotificationHandler("exit", func(_ context.Context, _ string, params json.RawMessage) {
		gotParams <- params
	})

	codec := jsonrpc2.VSCodeObjectCodec{}
	r := bufio.NewReader(server)
	call := func(raw string) json.RawMessage {
		t.Helper()
		if err := codec.WriteObject(server, json.RawMessage(raw)); err != nil {
			t.Fatal(err)
		}
		var resp struct {
			Result json.RawMessage `json:"result"`
		}
		if err := codec.ReadObject(r, &resp); err != nil {
			t.Fatal(err)
		}
		return resp.Result
	}

	// A server's first request often has id 0, which is not a notification.
	if got := string(call(`{"jsonrpc":"2.0","id":0,"method":"workspace/configuration","params":{}}`)); got != `["cfg"]` {
		t.Fatalf("id 0 request answered with %s, want the handler's result", got)
	}
	// A request without params reaches its handler with null params.
	if got := string(call(`{"jsonrpc":"2.0","id":1,"method":"shutdown"}`)); got != `"null"` {
		t.Fatalf("request without params answered with %s", got)
	}
	// A notification without params reaches its handler instead of panicking.
	if err := codec.WriteObject(server, json.RawMessage(`{"jsonrpc":"2.0","method":"exit"}`)); err != nil {
		t.Fatal(err)
	}
	select {
	case params := <-gotParams:
		if string(params) != "null" {
			t.Fatalf("got params %s, want null", params)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("notification handler was not called")
	}
}
