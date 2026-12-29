package system

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iotames/easyadmin/infra/auth"
)

func addSuperAdmin(t *testing.T, sys *System, username string) *User {
	t.Helper()
	ctx := context.Background()
	hash, err := auth.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	u := &User{Username: username, DisplayName: username, PasswordHash: hash, Status: "active"}
	err = sys.store.db.WithTx(ctx, func(tx *sql.Tx) error {
		id, err := sys.store.CreateUser(ctx, tx, u)
		if err != nil {
			return err
		}
		u.ID = id
		role, err := sys.store.GetRoleByCode(ctx, SuperAdminCode)
		if err != nil {
			return err
		}
		return sys.store.SetUserRole(ctx, tx, id, role.ID)
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestIssueDesktopTicketRequiresSuperAdmin(t *testing.T) {
	sys, _ := newSystem(t)
	if _, err := sys.IssueDesktopTicket(context.Background()); err == nil {
		t.Fatal("无超级管理员时不应签发桌面登录票据")
	}
}

func TestDesktopTicketSingleUseAndSession(t *testing.T) {
	sys, _ := newSystem(t)
	ctx := context.Background()
	admin, err := sys.Setup(ctx, "admin", "管理员", "password123", "127.0.0.1", "ua", "rid", true)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := sys.IssueDesktopTicket(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, u, perms, err := sys.ConsumeDesktopTicket(ctx, ticket, "127.0.0.1", "ua", "rid2")
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" || u.ID != admin.ID || len(perms) != 1 || perms[0] != "*" {
		t.Fatalf("票据换到的会话异常: user=%v perms=%v", u, perms)
	}
	if p, err := sys.Authenticate(ctx, raw); err != nil || p.User.ID != admin.ID {
		t.Fatalf("桌面会话无法认证: %v", err)
	}
	if _, _, _, err := sys.ConsumeDesktopTicket(ctx, ticket, "127.0.0.1", "ua", "rid3"); err == nil {
		t.Fatal("票据应只能使用一次")
	}
}

func TestDesktopTicketExpired(t *testing.T) {
	sys, _ := newSystem(t)
	ctx := context.Background()
	if _, err := sys.Setup(ctx, "admin", "管理员", "password123", "127.0.0.1", "ua", "rid", true); err != nil {
		t.Fatal(err)
	}
	ticket, err := sys.IssueDesktopTicket(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sys.desktopTickets.mu.Lock()
	sys.desktopTickets.tickets[0].expiresAt = time.Now().Add(-time.Second)
	sys.desktopTickets.mu.Unlock()
	if _, _, _, err := sys.ConsumeDesktopTicket(ctx, ticket, "127.0.0.1", "ua", "rid"); err == nil {
		t.Fatal("过期票据不应通过")
	}
}

func TestDesktopTicketEarliestSuperAdmin(t *testing.T) {
	sys, _ := newSystem(t)
	ctx := context.Background()
	first, err := sys.Setup(ctx, "admin", "管理员", "password123", "127.0.0.1", "ua", "rid", true)
	if err != nil {
		t.Fatal(err)
	}
	addSuperAdmin(t, sys, "admin2")
	ticket, err := sys.IssueDesktopTicket(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, u, _, err := sys.ConsumeDesktopTicket(ctx, ticket, "127.0.0.1", "ua", "rid")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != first.ID {
		t.Fatalf("票据应对应最早创建的超级管理员 %d，实际 %d", first.ID, u.ID)
	}
}

func desktopLoginRequest(t *testing.T, ticket, remoteAddr, origin string) *http.Request {
	t.Helper()
	body, err := json.Marshal(map[string]string{"ticket": ticket})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:19527/api/auth/desktop-login", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	return req
}

func TestDesktopLoginHandler(t *testing.T) {
	sys, _ := newSystem(t)
	ctx := context.Background()
	admin, err := sys.Setup(ctx, "admin", "管理员", "password123", "127.0.0.1", "ua", "rid", true)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := sys.IssueDesktopTicket(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	sys.handleDesktopLogin(rec, desktopLoginRequest(t, ticket, "127.0.0.1:5000", "http://127.0.0.1:19527"))
	if rec.Code != http.StatusOK {
		t.Fatalf("桌面登录应成功，实际 %d: %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	var raw string
	for _, c := range cookies {
		if c.Name == auth.CookieName {
			raw = c.Value
		}
	}
	if raw == "" {
		t.Fatal("桌面登录未设置会话 Cookie")
	}
	if p, err := sys.Authenticate(ctx, raw); err != nil || p.User.ID != admin.ID {
		t.Fatalf("桌面登录会话无法认证: %v", err)
	}
	rec2 := httptest.NewRecorder()
	sys.handleDesktopLogin(rec2, desktopLoginRequest(t, "whatever", "192.168.1.20:5000", ""))
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("非回环来源应返回 403，实际 %d", rec2.Code)
	}
	ticket2, _ := sys.IssueDesktopTicket(ctx)
	rec3 := httptest.NewRecorder()
	sys.handleDesktopLogin(rec3, desktopLoginRequest(t, ticket2, "127.0.0.1:5000", "http://evil.example"))
	if rec3.Code != http.StatusForbidden {
		t.Fatalf("跨站 Origin 应返回 403，实际 %d", rec3.Code)
	}
	rows, err := sys.ListAudit(ctx, 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	var success, forbidden bool
	for _, row := range rows {
		if row.Action != "auth.desktop_login" {
			continue
		}
		if row.Outcome == "success" {
			success = true
		}
		if row.Outcome == "denied" {
			forbidden = true
		}
	}
	if !success || !forbidden {
		t.Fatalf("桌面登录审计不完整: success=%v forbidden=%v", success, forbidden)
	}
}
