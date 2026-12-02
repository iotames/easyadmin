// Package agentmcp 是 P07 的 MCP 协议适配器：将 agentcore 工程核心映射为 MCP 工具。
//
// 按 MCP 2026-07-28 无状态规范：无 initialize/initialized 握手、无会话；
// 每个请求自包含；server/discover 供客户端按需发现能力。
// 适配器只做协议、参数与结果映射，不持有第二份业务逻辑。
package agentmcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/iotames/easyadmin/internal/agentcore"
)

// ProtocolVersion 是适配器实现的目标规范版本。
const ProtocolVersion = "2026-07-28"

// ServerName 与 ServerVersion 标识 MCP 服务。
const (
	ServerName    = "easyadmin-agent"
	ServerVersion = "0.1.0"
)

// Tool 是映射到工程核心的一个 MCP 工具；Handler 接收 arguments 并返回可序列化结果。
type Tool struct {
	Name        string                                  `json:"name"`
	Description string                                  `json:"description"`
	InputSchema map[string]any                          `json:"inputSchema"`
	Handler     func(args json.RawMessage) (any, error) `json:"-"`
}

// tools 返回工具清单；全部映射到 agentcore 同一函数。
func tools() []Tool {
	objectSchema := func(props map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	}
	inspect := func(json.RawMessage) (any, error) {
		snap, err := agentcore.Inspect(".")
		if err != nil {
			return nil, err
		}
		return snap, nil
	}
	capabilities := func(json.RawMessage) (any, error) { return agentcore.Capabilities(), nil }
	contract := func(args json.RawMessage) (any, error) {
		var p struct {
			Topic string `json:"topic"`
		}
		if err := json.Unmarshal(args, &p); err != nil || p.Topic == "" {
			return nil, fmt.Errorf("缺少 topic 参数")
		}
		return agentcore.GetContract(".", p.Topic)
	}
	lint := func(json.RawMessage) (any, error) {
		return agentcore.NewReport("lint", agentcore.LintChecks(".")), nil
	}
	doctor := func(json.RawMessage) (any, error) {
		return agentcore.NewReport("doctor", agentcore.DoctorChecks()), nil
	}
	return []Tool{
		{Name: "project_inspect", Description: "输出项目上下文快照（框架/业务识别、EasyAdmin 依赖来源、Git 摘要）", InputSchema: objectSchema(nil), Handler: inspect},
		{Name: "capabilities", Description: "输出公开能力目录", InputSchema: objectSchema(nil), Handler: capabilities},
		{Name: "contract_get", Description: "定位正式契约文档", InputSchema: objectSchema(map[string]any{
			"topic": map[string]any{"type": "string", "description": "api|data|config|modules|frontend|logging|workflow|upgrade|compatible"},
		}), Handler: contract},
		{Name: "lint", Description: "页面入口一致性检查报告", InputSchema: objectSchema(nil), Handler: lint},
		{Name: "doctor", Description: "运行环境检查报告", InputSchema: objectSchema(nil), Handler: doctor},
	}
}

// request 是 JSON-RPC 2.0 请求。
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// response 是 JSON-RPC 2.0 响应。
type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// 错误码：JSON-RPC 2.0 标准。
const (
	codeParseError     = -32700
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
)

// ServeStdio 逐行读取 JSON-RPC 请求并写回响应；无状态，每个请求独立处理。
func ServeStdio(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		out, _ := Handle([]byte(line))
		if out == nil {
			continue // 通知（无 ID）不回包，也不输出空行
		}
		if _, err := w.Write(append(out, '\n')); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Handle 处理单条 JSON-RPC 请求；通知（无 ID）不回包。
func Handle(data []byte) ([]byte, int) {
	var req request
	if err := json.Unmarshal(data, &req); err != nil {
		return mustJSON(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeParseError, "解析错误"}}), 1
	}
	if len(req.ID) == 0 {
		return nil, 0
	}
	switch req.Method {
	case "server/discover":
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"serverInfo":      map[string]string{"name": ServerName, "version": ServerVersion},
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"tools":           toolListJSON(),
		}}), 1
	case "tools/list":
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": tools()}}), 1
	case "tools/call":
		return handleToolCall(req), 1
	default:
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID,
			Error: &rpcError{codeMethodNotFound, fmt.Sprintf("未知方法 %q", req.Method)}}), 1
	}
}

func handleToolCall(req request) []byte {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeInvalidParams, "参数解析失败"}})
	}
	if params.Arguments == nil {
		params.Arguments = json.RawMessage("{}")
	}
	for _, t := range tools() {
		if t.Name != params.Name {
			continue
		}
		result, err := t.Handler(params.Arguments)
		text := result
		isError := false
		if err != nil {
			text, isError = err.Error(), true
		} else if data, mErr := json.Marshal(result); mErr == nil {
			text = string(data)
		}
		return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"content": []map[string]string{{"type": "text", "text": fmt.Sprint(text)}},
			"isError": isError,
		}})
	}
	return mustJSON(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{codeInvalidParams, fmt.Sprintf("未知工具 %q", params.Name)}})
}

func toolListJSON() []map[string]string {
	names := []string{"capabilities", "contract_get", "doctor", "lint", "project_inspect"}
	out := make([]map[string]string, 0, len(names))
	for _, n := range names {
		out = append(out, map[string]string{"name": n})
	}
	return out
}

func mustJSON(v any) []byte {
	data, _ := json.Marshal(v)
	return data
}
