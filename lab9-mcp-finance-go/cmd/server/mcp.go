package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"sort"

	finance "github.com/cloud-ru/mcp-finance-go"
	"github.com/cloud-ru/mcp-finance-go/internal/config"
	"github.com/cloud-ru/mcp-finance-go/internal/tools"
	"go.opentelemetry.io/otel/trace"
)

const protocolVersion = "2025-06-18"

type property struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Enum        []string `json:"enum,omitempty"`
}

type inputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]property `json:"properties"`
	Required   []string            `json:"required"`
}

type toolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema inputSchema `json:"inputSchema"`
}

type mcpHandler struct {
	allowedOrigin string
	definitions   []toolDefinition
	handlers      map[string]tools.ToolHandler
}

func newMCPHandler(cfg *config.Config, tracer trace.Tracer) (*mcpHandler, error) {
	handler := &mcpHandler{allowedOrigin: cfg.AllowedOrigin, handlers: map[string]tools.ToolHandler{
		"loan_schedule_annuity":      tools.LoanScheduleAnnuityHandler(cfg, tracer),
		"loan_schedule_differential": tools.LoanScheduleDifferentialHandler(cfg, tracer),
		"deposit_schedule_compound":  tools.DepositScheduleCompoundHandler(cfg, tracer),
		"compare_loan_schedules":     tools.CompareLoanSchedulesHandler(cfg, tracer),
		"investment_calculator":      tools.InvestmentCalculatorHandler(cfg, tracer),
		"early_repayment":            tools.EarlyRepaymentHandler(cfg, tracer),
	}}
	var catalog struct {
		Tools []struct {
			Name        string
			Description string
			Parameters  map[string]struct {
				property
				Required bool
			}
		}
	}
	if err := json.Unmarshal(finance.ToolDefinitions, &catalog); err != nil {
		return nil, err
	}
	types := map[string]string{"float": "number", "int": "integer", "bool": "boolean", "string": "string"}
	seen := map[string]bool{}
	for _, tool := range catalog.Tools {
		if handler.handlers[tool.Name] == nil || seen[tool.Name] {
			return nil, fmt.Errorf("unexpected tool definition %q", tool.Name)
		}
		seen[tool.Name] = true
		schema := inputSchema{Type: "object", Properties: make(map[string]property)}
		for name, param := range tool.Parameters {
			kind, ok := types[param.Type]
			if !ok {
				return nil, fmt.Errorf("unknown schema type %q", param.Type)
			}
			param.Type = kind
			schema.Properties[name] = param.property
			if param.Required {
				schema.Required = append(schema.Required, name)
			}
		}
		sort.Strings(schema.Required)
		handler.definitions = append(handler.definitions, toolDefinition{tool.Name, tool.Description, schema})
	}
	if len(seen) != len(handler.handlers) {
		return nil, fmt.Errorf("tool definitions do not cover every handler")
	}
	return handler, nil
}

type rpcRequest struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func (h *mcpHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || (origin != h.allowedOrigin &&
			(u.Host != r.Host || !slices.Contains([]string{"localhost", "127.0.0.1", "::1"}, u.Hostname()))) ||
			(u.Scheme != "http" && u.Scheme != "https") {
			http.Error(w, "Forbidden Origin", http.StatusForbidden)
			return
		}
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if version := r.Header.Get("MCP-Protocol-Version"); version != "" && version != protocolVersion {
		http.Error(w, "Unsupported MCP protocol version", http.StatusBadRequest)
		return
	}
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if contentType != "application/json" {
		http.Error(w, "Expected application/json", http.StatusUnsupportedMediaType)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "Unable to read request body", http.StatusBadRequest)
		return
	}
	response := rpcResponse{Version: "2.0"}
	switch {
	case !json.Valid(body):
		response.Error = &rpcError{-32700, "Parse error"}
	default:
		var request rpcRequest
		if err := json.Unmarshal(body, &request); err != nil || request.Version != "2.0" ||
			request.Method == "" || !validID(request.ID) {
			response.Error = &rpcError{-32600, "Invalid Request"}
			break
		}
		if request.ID == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		response.ID = request.ID
		response.Result, response.Error = h.dispatch(r, request)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		encoded, _ = json.Marshal(rpcResponse{
			Version: "2.0", ID: response.ID, Error: &rpcError{-32603, "Internal error"},
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(encoded)
}

func validID(id json.RawMessage) bool {
	if id == nil {
		return true
	}
	var value interface{}
	if json.Unmarshal(id, &value) != nil {
		return false
	}
	switch value.(type) {
	case string, float64:
		return true
	default:
		return false
	}
}

func (h *mcpHandler) dispatch(r *http.Request, request rpcRequest) (interface{}, *rpcError) {
	switch request.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if json.Unmarshal(request.Params, &params) != nil || params.ProtocolVersion == "" {
			return nil, &rpcError{-32602, "Expected protocolVersion"}
		}
		return map[string]interface{}{
			"protocolVersion": protocolVersion,
			"capabilities":    map[string]interface{}{"tools": map[string]interface{}{}},
			"serverInfo":      map[string]string{"name": "mcp-finance-go", "version": "1.0.0"},
		}, nil
	case "ping":
		return map[string]interface{}{}, nil
	case "tools/list":
		return map[string]interface{}{"tools": h.definitions}, nil
	case "tools/call":
		var params struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		if json.Unmarshal(request.Params, &params) != nil || params.Name == "" {
			return nil, &rpcError{-32602, "Expected a tool name and arguments"}
		}
		for _, definition := range h.definitions {
			if definition.Name == params.Name {
				if err := definition.InputSchema.validate(params.Arguments); err != nil {
					return toolError(err), nil
				}
				result, err := h.handlers[params.Name](r.Context(), params.Arguments)
				if err != nil {
					return toolError(err), nil
				}
				data, err := json.Marshal(result)
				if err != nil {
					return nil, &rpcError{-32603, "Internal error"}
				}
				return map[string]interface{}{
					"content":           []textContent{{"text", string(data)}},
					"structuredContent": json.RawMessage(data),
				}, nil
			}
		}
		return nil, &rpcError{-32602, "Unknown tool"}
	default:
		return nil, &rpcError{-32601, "Method not found"}
	}
}

func (s inputSchema) validate(args map[string]interface{}) error {
	for _, name := range s.Required {
		value := args[name]
		var valid bool
		switch s.Properties[name].Type {
		case "number":
			_, valid = value.(float64)
		case "integer":
			number, ok := value.(float64)
			valid = ok && math.Trunc(number) == number && number == float64(int(number))
		case "boolean":
			_, valid = value.(bool)
		case "string":
			var str string
			str, valid = value.(string)
			if allowed := s.Properties[name].Enum; len(allowed) != 0 {
				valid = valid && slices.Contains(allowed, str)
			}
		}
		if !valid {
			return fmt.Errorf("invalid or missing parameter: %s", name)
		}
	}
	return nil
}

type textContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func toolError(err error) map[string]interface{} {
	return map[string]interface{}{"isError": true, "content": []textContent{{"text", err.Error()}}}
}
