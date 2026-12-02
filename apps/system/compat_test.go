package system

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/iotames/easyadmin/kernel/module"
)

// routeRegistrar 记录本模块注册的全部路由，供兼容守卫比对。
type routeRegistrar struct{ patterns []string }

func (r *routeRegistrar) Handle(p string, _ http.Handler) error {
	r.patterns = append(r.patterns, p)
	return nil
}
func (r *routeRegistrar) RegisterPage(module.PageMeta) error             { return nil }
func (r *routeRegistrar) RegisterPermission(module.PermissionMeta) error { return nil }

// parseCompatibilityRoutes 从 docs/COMPATIBILITY.md 提取本模块注册面路由（"METHOD /api/..."）。
func parseCompatibilityRoutes(t *testing.T) map[string]bool {
	t.Helper()
	f, err := os.Open("../../docs/COMPATIBILITY.md")
	if err != nil {
		t.Fatalf("打开兼容契约文档: %v", err)
	}
	defer f.Close()
	re := regexp.MustCompile(`(GET|POST|PUT|DELETE)((?:/(?:GET|POST|PUT|DELETE))*) (/api/(?:system|auth)/[A-Za-z0-9_/{}-]+)`)
	out := map[string]bool{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		for _, m := range re.FindAllStringSubmatch(s.Text(), -1) {
			for _, method := range strings.Split(m[1]+m[2], "/") {
				out[method+" "+m[3]] = true
			}
		}
	}
	if err := s.Err(); err != nil {
		t.Fatalf("读取契约文档: %v", err)
	}
	return out
}

// TestRoutesMatchCompatibilityDoc 是兼容守卫：契约文档与实际注册路由必须双向一致，
// 防止文档漂移与未声明公开面（字段只增不改的路由层对应物）。
func TestRoutesMatchCompatibilityDoc(t *testing.T) {
	d := openTestDB(t)
	sys, err := New(d, nil)
	if err != nil {
		t.Fatalf("构造系统模块: %v", err)
	}
	reg := &routeRegistrar{}
	if err := sys.Register(reg); err != nil {
		t.Fatalf("模块注册: %v", err)
	}
	registered := map[string]bool{}
	for _, p := range reg.patterns {
		registered[p] = true
	}
	expected := parseCompatibilityRoutes(t)
	var missing, extra []string
	for r := range expected {
		if !registered[r] {
			missing = append(missing, r)
		}
	}
	for r := range registered {
		if !expected[r] {
			extra = append(extra, r)
		}
	}
	if len(missing)+len(extra) > 0 {
		sort.Strings(missing)
		sort.Strings(extra)
		t.Fatalf("契约漂移：文档有但未注册=%v；注册但未写入文档=%v", missing, extra)
	}
}

// TestCompatFixtureAuthMeResponse 冻结 /api/auth/me 响应字段：
// 冻结字段必须存在且类型不变；新增字段放行，删除/改类型即失败。
func TestCompatFixtureAuthMeResponse(t *testing.T) {
	h, sys := newHTTP(t)
	t.Cleanup(func() { _ = sys.Stop(context.Background()) })
	rec := do(t, h, http.MethodPost, "/api/auth/setup", `{"username":"admin","display_name":"管理员","password":"password123"}`, nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("setup: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(t, h, http.MethodPost, "/api/auth/login", `{"username":"admin","password":"password123"}`, nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	var session *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "ea_session" {
			session = c
		}
	}
	if session == nil {
		t.Fatal("登录未返回会话 Cookie")
	}
	rec = do(t, h, http.MethodGet, "/api/auth/me", "", session, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(rec.Body.String()), &body); err != nil {
		t.Fatalf("响应非 JSON: %v", err)
	}
	if body["ok"] != true {
		t.Fatalf("ok != true: %v", body["ok"])
	}
	meta, _ := body["meta"].(map[string]any)
	if meta == nil || meta["request_id"] == "" {
		t.Fatalf("meta.request_id 缺失: %v", meta)
	}
	data, _ := body["data"].(map[string]any)
	if data == nil {
		t.Fatal("data 缺失")
	}
	if _, ok := data["permissions"].([]any); !ok {
		t.Fatal("data.permissions 类型漂移")
	}
	user, _ := data["user"].(map[string]any)
	frozen := map[string]string{
		"id": "float64", "username": "string", "display_name": "string",
		"status": "string", "roles": "[]interface {}",
	}
	for k, want := range frozen {
		v, ok := user[k]
		if !ok {
			t.Fatalf("冻结字段缺失: user.%s", k)
		}
		if got := fmt.Sprintf("%T", v); got != want {
			t.Fatalf("冻结字段类型漂移: user.%s=%s 期望 %s", k, got, want)
		}
	}
}
