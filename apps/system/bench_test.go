package system

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// benchRecorder 构造带会话的基准请求。
func benchRecorder(b *testing.B, h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	b.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// benchSession 完成初始化与登录，返回可用会话 Cookie。
func benchSession(b *testing.B, h http.Handler) *http.Cookie {
	b.Helper()
	rec := do(b, h, http.MethodPost, "/api/auth/setup", `{"username":"admin","display_name":"管理员","password":"password123"}`, nil, "")
	if rec.Code != http.StatusOK {
		b.Fatalf("setup: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(b, h, http.MethodPost, "/api/auth/login", `{"username":"admin","password":"password123"}`, nil, "")
	if rec.Code != http.StatusOK {
		b.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "ea_session" {
			return c
		}
	}
	b.Fatal("未返回会话 Cookie")
	return nil
}

// BenchmarkHTTPLogin 覆盖 HTTP→认证→密码哈希→DB 会话写链路。
// 回归阈值：bcrypt 哈希主导，本机参考值 ~75ms/次；超过 300ms/次必须排查。
func BenchmarkHTTPLogin(b *testing.B) {
	h, sys := newHTTP(b)
	defer func() { _ = sys.Stop(nil) }()
	benchSession(b, h)
	body := `{"username":"admin","password":"password123"}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := benchRecorder(b, h, http.MethodPost, "/api/auth/login", body, nil)
		if rec.Code != http.StatusOK {
			b.Fatalf("login: %d", rec.Code)
		}
	}
}

// BenchmarkHTTPListUsers 覆盖 HTTP→鉴权→DB 查询→JSON 信封链路。
// 回归阈值：本机参考值 ~2ms/次；超过 20ms/次（10x 恶化）必须排查。
func BenchmarkHTTPListUsers(b *testing.B) {
	h, sys := newHTTP(b)
	defer func() { _ = sys.Stop(nil) }()
	cookie := benchSession(b, h)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := benchRecorder(b, h, http.MethodGet, "/api/system/users", "", cookie)
		if rec.Code != http.StatusOK {
			b.Fatalf("list: %d", rec.Code)
		}
	}
}
