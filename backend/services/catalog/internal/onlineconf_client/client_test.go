package onlineconf_client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"go.uber.org/zap"
)

func TestClientStartRefreshesConfigsFlagsAndKeys(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != snapshotPath {
			t.Errorf("request = %s %s, want GET %s", r.Method, r.URL.Path, snapshotPath)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"configs": [
				{"scope":"catalog","key":"page_size","valueType":"integer","value":24},
				{"scope":"common","key":"currency","valueType":"string","value":"RUB"}
			],
			"flags": [
				{"scope":"catalog","key":"new_grid","enabled":true,"rolloutPercent":0,"whitelist":[42],"blacklist":[7]},
				{"scope":"common","key":"checkout","enabled":true,"rolloutPercent":100}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL+"///", zap.NewNop())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client.Start(ctx)

	if got, want := requests.Load(), int32(1); got != want {
		t.Fatalf("snapshot requests = %d, want %d", got, want)
	}
	if got, ok := client.GetConfigJSON("catalog", "page_size"); !ok || !reflect.DeepEqual(got, json.RawMessage("24")) {
		t.Fatalf("catalog.page_size = %s, %v; want 24, true", got, ok)
	}
	if got, ok := client.GetConfigJSON("order", "currency"); !ok || string(got) != `"RUB"` {
		t.Fatalf("order.currency = %s, %v; want %q, true", got, ok, `"RUB"`)
	}
	if _, ok := client.GetConfigJSON("catalog", "missing"); ok {
		t.Fatal("missing config unexpectedly found")
	}

	if !client.IsFlagEnabled("catalog", "new_grid", 42) {
		t.Fatal("whitelisted user should be enabled")
	}
	if client.IsFlagEnabled("catalog", "new_grid", 7) {
		t.Fatal("blacklisted user should be disabled")
	}
	if !client.IsFlagEnabled("order", "checkout", 1001) {
		t.Fatal("common flag with full rollout should be enabled")
	}
	if client.IsFlagEnabled("catalog", "missing", 42) {
		t.Fatal("missing flag should be disabled")
	}
}

func TestClientRefreshReplacesSnapshot(t *testing.T) {
	responses := []string{
		`{"configs":[{"scope":"common","key":"version","value":"one"}],"flags":[]}`,
		`{"configs":[{"scope":"common","key":"version","value":"two"}],"flags":[]}`,
	}
	var request int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := responses[request]
		request++
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	client.refresh(context.Background())
	client.refresh(context.Background())

	if got, ok := client.GetConfigJSON(commonScope, "version"); !ok || string(got) != `"two"` {
		t.Fatalf("version after refresh = %s, %v; want %q, true", got, ok, `"two"`)
	}
	if request != 2 {
		t.Fatalf("snapshot requests = %d, want 2", request)
	}
}

func TestClientRefreshErrorsKeepLastGoodSnapshot(t *testing.T) {
	var request atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch request.Add(1) {
		case 1:
			_, _ = w.Write([]byte(`{"configs":[{"scope":"common","key":"stable","value":true}],"flags":[]}`))
		case 2:
			w.WriteHeader(http.StatusBadGateway)
		case 3:
			_, _ = w.Write([]byte(`{"configs":`))
		}
	}))

	client := NewClient(server.URL, zap.NewNop())
	client.refresh(context.Background())
	client.refresh(context.Background())
	client.refresh(context.Background())
	server.Close()
	client.refresh(context.Background())

	if got, ok := client.GetConfigJSON("any", "stable"); !ok || string(got) != "true" {
		t.Fatalf("stable config after failed refreshes = %s, %v; want true, true", got, ok)
	}
	if request.Load() != 3 {
		t.Fatalf("snapshot requests = %d, want 3 successful server requests", request.Load())
	}
}
