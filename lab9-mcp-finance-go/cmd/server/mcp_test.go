package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloud-ru/mcp-finance-go/internal/config"
	"go.opentelemetry.io/otel/trace"
)

func TestMCP(t *testing.T) {
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	handler, err := newMCPHandler(cfg, trace.NewNoopTracerProvider().Tracer("test"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, method, origin, body string
		status                     int
		rpcCode                    int
		want                       string
	}{
		{"negotiate", "POST", "", `{"jsonrpc":"2.0","id":"init","method":"initialize","params":{"protocolVersion":"unknown"}}`, 200, 0, protocolVersion},
		{"notification", "POST", "", `{"jsonrpc":"2.0","method":"notifications/initialized"}`, 202, 0, ""},
		{"list", "POST", "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, 200, 0, "inputSchema"},
		{"call", "POST", "", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"early_repayment","arguments":{"principal":1200,"annual_rate_percent":0,"months":12,"repayment_month":1,"extra_payment":250,"mode":"reduce_term"}}}`, 200, 0, `"new_months":10`},
		{"fractional months", "POST", "", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"loan_schedule_annuity","arguments":{"principal":1200,"annual_rate_percent":0,"months":12.5}}}`, 200, 0, `"isError":true`},
		{"parse error", "POST", "", "{", 200, -32700, ""},
		{"missing version", "POST", "", `{"id":1,"method":"ping"}`, 200, -32600, ""},
		{"unknown method", "POST", "", `{"jsonrpc":"2.0","id":1,"method":"unknown"}`, 200, -32601, ""},
		{"cross origin", "POST", "https://example.test", "", 403, 0, ""},
		{"optional SSE", "GET", "", "", 405, 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, "http://localhost/mcp", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			if tt.origin != "" {
				request.Header.Set("Origin", tt.origin)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tt.status || !strings.Contains(response.Body.String(), tt.want) {
				t.Fatalf("unexpected HTTP response: %d %s", response.Code, response.Body)
			}
			if tt.status == http.StatusAccepted && response.Body.Len() != 0 {
				t.Fatal("notification returned a body")
			}
			if tt.rpcCode != 0 {
				var reply rpcResponse
				if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil ||
					reply.Error == nil || reply.Error.Code != tt.rpcCode {
					t.Fatalf("unexpected JSON-RPC response: %s", response.Body)
				}
			}
		})
	}
}
