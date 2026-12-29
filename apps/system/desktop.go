package system

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/iotames/easyadmin/infra/apperror"
	"github.com/iotames/easyadmin/infra/audit"
	"github.com/iotames/easyadmin/infra/auth"
	"github.com/iotames/easyadmin/infra/httpapi"
)

const (
	// desktopTicketTTL 是本机桌面快捷登录票据的有效期。
	desktopTicketTTL = 120 * time.Second
	// desktopTicketMax 限制内存中同时存在的票据数量。
	desktopTicketMax = 32
	desktopTicketLen = 32
)

type desktopTicket struct {
	hash      [sha256.Size]byte
	userID    int64
	expiresAt time.Time
}

type desktopTicketStore struct {
	mu      sync.Mutex
	tickets []desktopTicket
}

func (s *desktopTicketStore) issue(userID int64) (string, error) {
	raw := make([]byte, desktopTicketLen)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.tickets[:0]
	for _, t := range s.tickets {
		if now.Before(t.expiresAt) {
			kept = append(kept, t)
		}
	}
	s.tickets = kept
	if len(s.tickets) >= desktopTicketMax {
		oldest := 0
		for i, t := range s.tickets {
			if t.expiresAt.Before(s.tickets[oldest].expiresAt) {
				oldest = i
			}
		}
		s.tickets = append(s.tickets[:oldest], s.tickets[oldest+1:]...)
	}
	s.tickets = append(s.tickets, desktopTicket{
		hash:      sha256.Sum256([]byte(token)),
		userID:    userID,
		expiresAt: now.Add(desktopTicketTTL),
	})
	return token, nil
}

// consume 常量时间比对并作废票据，返回绑定的用户 ID。
func (s *desktopTicketStore) consume(token string) (int64, bool) {
	if token == "" {
		return 0, false
	}
	sum := sha256.Sum256([]byte(token))
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	match := -1
	for i := range s.tickets {
		if subtle.ConstantTimeCompare(s.tickets[i].hash[:], sum[:]) == 1 {
			match = i
		}
	}
	if match < 0 {
		return 0, false
	}
	t := s.tickets[match]
	s.tickets = append(s.tickets[:match], s.tickets[match+1:]...)
	if !now.Before(t.expiresAt) {
		return 0, false
	}
	return t.userID, true
}

// IssueDesktopTicket 为最早创建的启用超级管理员签发一次性本机快捷登录票据。
// 没有启用中的超级管理员时返回错误，调用方应退回普通登录页。
func (s *System) IssueDesktopTicket(ctx context.Context) (string, error) {
	users, err := s.store.ListUsers(ctx, "", "active")
	if err != nil {
		return "", apperror.Internal("读取用户失败").WithCause(err)
	}
	for _, u := range users {
		roles, err := s.store.GetUserRoles(ctx, u.ID)
		if err != nil {
			return "", apperror.Internal("读取用户角色失败").WithCause(err)
		}
		if containsRole(roles, SuperAdminCode) {
			token, err := s.desktopTickets.issue(u.ID)
			if err != nil {
				return "", apperror.Internal("生成桌面登录票据失败").WithCause(err)
			}
			return token, nil
		}
	}
	return "", apperror.Conflict("AUTH_DESKTOP_UNAVAILABLE", "没有可用的超级管理员")
}

// ConsumeDesktopTicket 校验一次性票据，创建与常规登录相同的会话并写审计。
func (s *System) ConsumeDesktopTicket(ctx context.Context, ticket, ip, ua, reqID string) (string, *User, []string, error) {
	invalid := apperror.Unauthorized("AUTH_DESKTOP_TICKET_INVALID", "本机快捷登录已失效，请手动登录")
	userID, ok := s.desktopTickets.consume(strings.TrimSpace(ticket))
	if !ok {
		s.record(ctx, nil, "", "auth.desktop_login", audit.OutcomeFailure, "user", "", "桌面快捷登录票据无效", ip, ua, reqID)
		return "", nil, nil, invalid
	}
	u, err := s.store.GetUserByID(ctx, userID)
	if errors.Is(err, ErrNotFound) || (err == nil && !u.Active()) {
		s.record(ctx, &userID, "", "auth.desktop_login", audit.OutcomeDenied, "user", "", "桌面快捷登录账号不可用", ip, ua, reqID)
		return "", nil, nil, invalid
	}
	if err != nil {
		return "", nil, nil, apperror.Internal("读取用户失败").WithCause(err)
	}
	roles, err := s.store.GetUserRoles(ctx, u.ID)
	if err != nil {
		return "", nil, nil, apperror.Internal("读取用户角色失败").WithCause(err)
	}
	if !containsRole(roles, SuperAdminCode) {
		s.record(ctx, &u.ID, u.Username, "auth.desktop_login", audit.OutcomeDenied, "user", u.Username, "桌面快捷登录账号不是超级管理员", ip, ua, reqID)
		return "", nil, nil, invalid
	}
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		return "", nil, nil, apperror.Internal("生成会话失败").WithCause(err)
	}
	if err := s.store.CreateSession(ctx, Session{ID: hash, UserID: u.ID, ExpiresAt: time.Now().Add(sessionTTL)}, ip, ua); err != nil {
		return "", nil, nil, apperror.Internal("创建会话失败").WithCause(err)
	}
	_ = s.store.UpdateLastLogin(ctx, u.ID)
	perms, err := s.store.GetUserPermissions(ctx, u.ID)
	if err != nil {
		return "", nil, nil, apperror.Internal("读取权限失败").WithCause(err)
	}
	u.Roles = roles
	s.record(ctx, &u.ID, u.Username, "auth.desktop_login", audit.OutcomeSuccess, "user", u.Username, "桌面快捷登录成功", ip, ua, reqID)
	return raw, u, perms, nil
}

type desktopLoginReq struct {
	Ticket string `json:"ticket"`
}

func (s *System) handleDesktopLogin(w http.ResponseWriter, r *http.Request) {
	if !IsLoopback(r.RemoteAddr) || !isLoopbackHost(r.Host) || !sameOriginLoopback(r) {
		s.record(r.Context(), nil, "", "auth.desktop_login", audit.OutcomeDenied, "user", "", "非回环来源的桌面快捷登录", clientIP(r), r.UserAgent(), httpapi.RequestIDFrom(r))
		httpapi.WriteError(w, r, http.StatusForbidden, "AUTH_DESKTOP_FORBIDDEN", "仅允许本机访问该接口")
		return
	}
	var req desktopLoginReq
	if err := httpapi.DecodeJSON(r, &req); err != nil {
		httpapi.WriteAppError(w, r, err)
		return
	}
	raw, u, perms, err := s.ConsumeDesktopTicket(r.Context(), req.Ticket, clientIP(r), r.UserAgent(), httpapi.RequestIDFrom(r))
	if err != nil {
		httpapi.WriteAppError(w, r, err)
		return
	}
	setSessionCookie(w, r, raw)
	httpapi.WriteOK(w, r, map[string]any{"user": userBrief(u), "permissions": perms})
}

func isLoopbackHost(hostport string) bool {
	host := strings.TrimSpace(hostport)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	} else {
		host = strings.Trim(host, "[]")
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func sameOriginLoopback(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}
	if !isLoopbackHost(u.Host) {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}
