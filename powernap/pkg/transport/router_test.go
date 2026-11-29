package transport

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/sourcegraph/jsonrpc2"
)

func TestRouteRequestWithIDZero(t *testing.T) {
	t.Parallel()

	r := NewRouter()
	r.Handle("workspace/configuration", func(context.Context, string, json.RawMessage) (any, error) {
		return "handled", nil
	})
	r.HandleNotification("workspace/configuration", func(context.Context, string, json.RawMessage) {
		t.Error("request with id 0 was routed as a notification")
	})

	params := json.RawMessage(`{}`)
	got, err := r.Route(t.Context(), &jsonrpc2.Request{
		Method: "workspace/configuration",
		Params: &params,
		ID:     jsonrpc2.ID{Num: 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "handled" {
		t.Fatalf("got %v, want the request handler's result", got)
	}
}

func TestRouteNotification(t *testing.T) {
	t.Parallel()

	r := NewRouter()
	called := false
	r.HandleNotification("window/logMessage", func(context.Context, string, json.RawMessage) {
		called = true
	})

	params := json.RawMessage(`{}`)
	got, err := r.Route(t.Context(), &jsonrpc2.Request{Method: "window/logMessage", Params: &params, Notif: true})
	if err != nil || got != nil {
		t.Fatalf("got %v, %v; want nil, nil", got, err)
	}
	if !called {
		t.Fatal("notification handler was not called")
	}
}

func TestRouteWithoutParams(t *testing.T) {
	t.Parallel()

	r := NewRouter()
	r.Handle("shutdown", func(_ context.Context, _ string, params json.RawMessage) (any, error) {
		if params != nil {
			t.Errorf("got params %s, want nil", params)
		}
		return nil, nil
	})
	r.HandleNotification("exit", func(context.Context, string, json.RawMessage) {})

	if _, err := r.Route(t.Context(), &jsonrpc2.Request{Method: "shutdown", ID: jsonrpc2.ID{Num: 1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Route(t.Context(), &jsonrpc2.Request{Method: "exit", Notif: true}); err != nil {
		t.Fatal(err)
	}
}
