package agentmcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func call(t *testing.T, method string, params string) map[string]any {
	t.Helper()
	req := `{"jsonrpc":"2.0","id":1,"method":"` + method + `"` + params + "}"
	out, code := Handle([]byte(req))
	if code == 0 {
		t.Fatal("请求不应被当作通知")
	}
	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		t.Fatalf("响应非合法 JSON: %v\n%s", err, out)
	}
	return resp
}

// TestDiscoverAndToolsList 校验无状态发现与工具清单。
func TestDiscoverAndToolsList(t *testing.T) {
	resp := call(t, "server/discover", "")
	result := resp["result"].(map[string]any)
	if result["protocolVersion"] != ProtocolVersion {
		t.Fatalf("协议版本错误: %v", result["protocolVersion"])
	}
	tools := call(t, "tools/list", "")
	list := tools["result"].(map[string]any)["tools"].([]any)
	if len(list) < 5 {
		t.Fatalf("工具数量不足: %d", len(list))
	}
}

// TestToolCallInspect 校验 tools/call 走同一工程核心。
func TestToolCallInspect(t *testing.T) {
	chdirProject(t)
	resp := call(t, "tools/call", `,"params":{"name":"project_inspect","arguments":{}}`)
	result := resp["result"].(map[string]any)
	if result["isError"] != false {
		t.Fatalf("工具调用失败: %v", result)
	}
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	var snap struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal([]byte(text), &snap); err != nil || snap.Kind == "" {
		t.Fatalf("结果非合法快照: %v %s", err, text)
	}
}

// chdirProject 切换到带 go.mod 的临时项目目录；inspect 只在项目内可执行。
func chdirProject(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/shop\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

// TestToolCallContract 校验契约工具与 CLI 等价。
func TestToolCallContract(t *testing.T) {
	resp := call(t, "tools/call", `,"params":{"name":"contract_get","arguments":{"topic":"api"}}`)
	text := resp["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "docs/API.md") {
		t.Fatalf("契约定位错误: %s", text)
	}
}

// TestUnknownToolAndMethod 负例：未知工具与未知方法返回协议错误。
func TestUnknownToolAndMethod(t *testing.T) {
	if _, hasErr := call(t, "tools/call", `,"params":{"name":"nope","arguments":{}}`)["error"]; !hasErr {
		t.Fatal("未知工具应返回错误")
	}
	if _, hasErr := call(t, "nope/method", "")["error"]; !hasErr {
		t.Fatal("未知方法应返回错误")
	}
}

// TestServeStdioLines 校验逐行无状态处理：通知不回包，坏行回解析错误。
func TestServeStdioLines(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/shop\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":1,"method":"server/discover"}`,
		`bad json`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	}, "\n")
	var out strings.Builder
	if err := ServeStdio(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	if got := len(strings.Split(strings.TrimSpace(out.String()), "\n")); got != 3 {
		t.Fatalf("应 3 行响应，实际 %d:\n%s", got, out.String())
	}
}
