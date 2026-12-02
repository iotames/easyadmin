package system

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/iotames/easyadmin/infra/apperror"
	"github.com/iotames/easyadmin/infra/credential"
	"github.com/iotames/easyadmin/infra/db"
	"github.com/iotames/easyadmin/infra/httpapi"
)

// ServerService SSH 服务器管理：复用 infra/credential 的校验/加密/连接测试；
// 密码只以密文落库、永不回显。sys_datasource 尚未进入核心结构，删除保护留待该表落库时补充。
type ServerService struct {
	store *Store
	key   func() string // 凭据加密密钥（明文 key，只在内存）
}

func NewServerService(store *Store, key func() string) *ServerService {
	return &ServerService{store: store, key: key}
}

func scanServer(row interface{ Scan(...any) error }) (*credential.Server, error) {
	var s credential.Server
	var lastTest sql.NullString
	var created, updated string
	var testOK int
	if err := row.Scan(&s.ID, &s.Name, &s.ConnectType, &s.Host, &s.Port, &s.Username, &s.AuthType,
		&s.KeyPath, &s.PasswordEnc, &s.ConfigAlias, &s.Remark, &lastTest, &testOK, &s.LastTestError, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	s.HasPassword = s.PasswordEnc != ""
	s.LastTestOK = testOK == 1
	if lastTest.Valid && lastTest.String != "" {
		if t, err := db.ParseTime(lastTest.String); err == nil {
			s.LastTestAt = &t
		}
	}
	if t, err := db.ParseTime(created); err == nil {
		s.CreatedAt = t
	}
	if t, err := db.ParseTime(updated); err == nil {
		s.UpdatedAt = t
	}
	return &s, nil
}

const serverCols = `id, name, connect_type, host, port, username, auth_type, key_path, password_enc, config_alias, remark, last_test_at, last_test_ok, last_test_error, created_at, updated_at`

func (s *ServerService) List(ctx context.Context) ([]*credential.Server, error) {
	rows, err := s.store.q().Query(`SELECT ` + serverCols + ` FROM sys_server ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*credential.Server{}
	for rows.Next() {
		sv, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sv)
	}
	return out, rows.Err()
}

func (s *ServerService) Get(ctx context.Context, id int64) (*credential.Server, error) {
	return scanServer(s.store.q().QueryRow(`SELECT `+serverCols+` FROM sys_server WHERE id = ?`, id))
}

// Create 校验并加密密码后落库。
func (s *ServerService) Create(ctx context.Context, in credential.Input) (*credential.Server, error) {
	in, err := credential.Validate(in)
	if err != nil {
		return nil, err
	}
	sv := &credential.Server{Name: in.Name, ConnectType: in.ConnectType, Host: in.Host, Port: in.Port,
		Username: in.Username, AuthType: in.AuthType, KeyPath: in.KeyPath, ConfigAlias: in.ConfigAlias, Remark: in.Remark}
	if in.AuthType == credential.AuthPassword {
		if sv.PasswordEnc, err = s.encryptPassword(in.Password); err != nil {
			return nil, err
		}
		sv.HasPassword = true
	}
	now := db.NowText()
	if t, err := db.ParseTime(now); err == nil {
		sv.CreatedAt, sv.UpdatedAt = t, t
	}
	res, err := s.store.q().Exec(
		`INSERT INTO sys_server (name, connect_type, host, port, username, auth_type, key_path, password_enc, config_alias, remark, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sv.Name, sv.ConnectType, sv.Host, sv.Port, sv.Username, sv.AuthType, sv.KeyPath, sv.PasswordEnc, sv.ConfigAlias, sv.Remark, now, now)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("服务器名称 %q 已存在，请换一个名称", sv.Name)
		}
		return nil, err
	}
	sv.ID, _ = res.LastInsertId()
	return sv, nil
}

// Update 编辑记录：PasswordSet=false 表示保持原密码。
func (s *ServerService) Update(ctx context.Context, id int64, in credential.Input) (*credential.Server, error) {
	old, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Password != "" && in.AuthType == credential.AuthPassword {
		in.PasswordSet = true
	}
	in.Name = old.Name
	if in.AuthType == credential.AuthPassword && !in.PasswordSet {
		// 保持原密码：解密旧值仅供形状校验，不重新加密。
		key, err := credential.ParseKey(s.key())
		if err != nil {
			return nil, err
		}
		if in.Password, err = credential.Decrypt(old.PasswordEnc, key); err != nil {
			return nil, err
		}
		in.PasswordSet = true
	}
	if _, err := credential.Validate(in); err != nil {
		return nil, err
	}
	passwordEnc := old.PasswordEnc
	if in.AuthType == credential.AuthPassword && in.PasswordSet {
		if passwordEnc, err = s.encryptPassword(in.Password); err != nil {
			return nil, err
		}
	}
	if in.AuthType != credential.AuthPassword {
		passwordEnc = ""
	}
	_, err = s.store.q().Exec(
		`UPDATE sys_server SET connect_type = ?, host = ?, port = ?, username = ?, auth_type = ?,
		   key_path = ?, password_enc = ?, config_alias = ?, remark = ?, updated_at = ? WHERE id = ?`,
		in.ConnectType, in.Host, in.Port, in.Username, in.AuthType, in.KeyPath, passwordEnc, in.ConfigAlias, in.Remark, db.NowText(), id)
	if err != nil {
		return nil, err
	}
	if in.AuthType == credential.AuthPassword && !in.PasswordSet {
		key, err := credential.ParseKey(s.key())
		if err != nil {
			return nil, err
		}
		if in.Password, err = credential.Decrypt(old.PasswordEnc, key); err != nil {
			return nil, err
		}
		in.PasswordSet = true
		if _, err := credential.Validate(in); err != nil {
			return nil, err
		}
	}
	return s.Get(ctx, id)
}

func (s *ServerService) encryptPassword(plain string) (string, error) {
	key, err := credential.ParseKey(s.key())
	if err != nil {
		return "", err
	}
	return credential.Encrypt(plain, key)
}

// Delete 删除服务器记录。
func (s *ServerService) Delete(ctx context.Context, id int64) error {
	res, err := s.store.q().Exec(`DELETE FROM sys_server WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// TestConnection 解密密码并做 SSH 连接测试，落库测试结论（脱敏）。
func (s *ServerService) TestConnection(ctx context.Context, id int64) (*credential.TestResult, error) {
	sv, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	var password string
	if sv.HasPassword {
		key, err := credential.ParseKey(s.key())
		if err != nil {
			return nil, err
		}
		if password, err = credential.Decrypt(sv.PasswordEnc, key); err != nil {
			return nil, err
		}
	}
	result, err := credential.Test(ctx, credential.TestOptions{Server: *sv, Password: password, Timeout: 10 * time.Second})
	if err != nil && result.Error == "" && !result.OK {
		return nil, err
	}
	msg := result.Error
	if len([]rune(msg)) > 500 {
		msg = string([]rune(msg)[:500])
	}
	testOK := 0
	if result.OK {
		testOK = 1
	}
	_, _ = s.store.q().Exec(`UPDATE sys_server SET last_test_at = ?, last_test_ok = ?, last_test_error = ? WHERE id = ?`,
		db.NowText(), testOK, msg, id)
	return &result, nil
}

// ---- HTTP handler ----

func serverBrief(sv *credential.Server) map[string]any {
	out := map[string]any{
		"id": sv.ID, "name": sv.Name, "connect_type": sv.ConnectType, "host": sv.Host,
		"port": sv.Port, "username": sv.Username, "auth_type": sv.AuthType,
		"key_path": sv.KeyPath, "config_alias": sv.ConfigAlias, "remark": sv.Remark,
		"has_password": sv.HasPassword, "last_test_ok": sv.LastTestOK,
		"created_at": db.FormatTime(sv.CreatedAt), "updated_at": db.FormatTime(sv.UpdatedAt),
	}
	if sv.LastTestAt != nil {
		out["last_test_at"] = db.FormatTime(*sv.LastTestAt)
	}
	if sv.LastTestError != "" {
		out["last_test_error"] = sv.LastTestError
	}
	return out
}

func (s *System) handleListServers(w http.ResponseWriter, r *http.Request, _ *Principal) {
	servers, err := s.servers.List(r.Context())
	if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "SERVER_LIST_FAILED", "服务器查询失败").WithCause(err))
		return
	}
	items := make([]map[string]any, 0, len(servers))
	for _, sv := range servers {
		items = append(items, serverBrief(sv))
	}
	httpapi.WriteOK(w, r, map[string]any{"items": items, "total": len(items)})
}

func (s *System) serverInput(r *http.Request) (credential.Input, error) {
	var in credential.Input
	if err := httpapi.DecodeJSON(r, &in); err != nil {
		return in, err
	}
	return in, nil
}

func (s *System) handleCreateServer(w http.ResponseWriter, r *http.Request, _ *Principal) {
	in, err := s.serverInput(r)
	if err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "SERVER_INPUT_INVALID", "请求体不合法")
		return
	}
	in.PasswordSet = true
	sv, err := s.servers.Create(r.Context(), in)
	if err != nil {
		writeServerError(w, r, err)
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"server": serverBrief(sv)})
}

func (s *System) handleUpdateServer(w http.ResponseWriter, r *http.Request, _ *Principal) {
	id, ok := parseServerID(r)
	if !ok {
		httpapi.WriteError(w, r, http.StatusBadRequest, "SERVER_ID_INVALID", "服务器 ID 不合法")
		return
	}
	in, err := s.serverInput(r)
	if err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "SERVER_INPUT_INVALID", "请求体不合法")
		return
	}
	sv, err := s.servers.Update(r.Context(), id, in)
	if err != nil {
		writeServerError(w, r, err)
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"server": serverBrief(sv)})
}

func (s *System) handleDeleteServer(w http.ResponseWriter, r *http.Request, _ *Principal) {
	id, ok := parseServerID(r)
	if !ok {
		httpapi.WriteError(w, r, http.StatusBadRequest, "SERVER_ID_INVALID", "服务器 ID 不合法")
		return
	}
	if err := s.servers.Delete(r.Context(), id); errors.Is(err, ErrNotFound) {
		httpapi.WriteError(w, r, http.StatusNotFound, "SERVER_NOT_FOUND", "服务器不存在")
		return
	} else if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "SERVER_DELETE_FAILED", "删除失败").WithCause(err))
		return
	}
	httpapi.WriteOK(w, r, map[string]any{})
}

func (s *System) handleTestServer(w http.ResponseWriter, r *http.Request, _ *Principal) {
	id, ok := parseServerID(r)
	if !ok {
		httpapi.WriteError(w, r, http.StatusBadRequest, "SERVER_ID_INVALID", "服务器 ID 不合法")
		return
	}
	result, err := s.servers.TestConnection(r.Context(), id)
	if err != nil {
		writeServerError(w, r, err)
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"result": result})
}

func parseServerID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// writeServerError 区分校验类错误（422/400）与内部错误（500），Cause 只进日志。
func writeServerError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, credential.ErrInvalid) {
		httpapi.WriteError(w, r, http.StatusUnprocessableEntity, "SERVER_INVALID", err.Error())
		return
	}
	if errors.Is(err, credential.ErrKeyMissing) || errors.Is(err, credential.ErrKeyInvalid) {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusServiceUnavailable, "CREDENTIAL_KEY_UNAVAILABLE",
			"凭据加密密钥未配置或不合法，无法处理密码凭据").WithCause(err))
		return
	}
	if errors.Is(err, ErrNotFound) {
		httpapi.WriteError(w, r, http.StatusNotFound, "SERVER_NOT_FOUND", "服务器不存在")
		return
	}
	httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "SERVER_FAILED", "服务器操作失败").WithCause(err))
}
