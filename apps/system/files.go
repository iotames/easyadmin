package system

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/iotames/easyadmin/infra/apperror"
	"github.com/iotames/easyadmin/infra/db"
	"github.com/iotames/easyadmin/infra/httpapi"
	"github.com/iotames/easyadmin/infra/storage"
)

// FileRecord 逻辑文件记录（sys_file 行即引用账本；物理内容按 object_key 内容寻址共享）。
type FileRecord struct {
	ID           int64
	ObjectKey    string
	OriginalName string
	MimeType     string
	Size         int64
	SHA256       string
	Driver       string
	CreatedBy    *int64
	CreatedAt    time.Time
	DeletedAt    *time.Time
}

// FileFilter 查询过滤（零值 = 不过滤；时间范围上限 31 天由 handler 保证）。
type FileFilter struct {
	IncludeDeleted bool
	CreatedMin     *time.Time
	CreatedMax     *time.Time
	Offset         int
	Limit          int
}

// ---- 仓储（复用 System 内部 store 连接）----

const fileCols = `id, object_key, original_name, mime_type, size, sha256, driver, created_by, created_at, deleted_at`

func scanFile(row interface{ Scan(...any) error }) (*FileRecord, error) {
	var f FileRecord
	var createdBy sql.NullInt64
	var created, deleted sql.NullString
	if err := row.Scan(&f.ID, &f.ObjectKey, &f.OriginalName, &f.MimeType, &f.Size, &f.SHA256,
		&f.Driver, &createdBy, &created, &deleted); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if createdBy.Valid {
		v := createdBy.Int64
		f.CreatedBy = &v
	}
	if t, err := db.ParseTime(created.String); err == nil {
		f.CreatedAt = t
	}
	if deleted.Valid && deleted.String != "" {
		if t, err := db.ParseTime(deleted.String); err == nil {
			f.DeletedAt = &t
		}
	}
	return &f, nil
}

func (s *Store) InsertFile(ctx context.Context, f *FileRecord) error {
	res, err := s.q().Exec(
		`INSERT INTO sys_file (object_key, original_name, mime_type, size, sha256, driver, created_by, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ObjectKey, f.OriginalName, f.MimeType, f.Size, f.SHA256, f.Driver, f.CreatedBy, db.NowText())
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		f.ID = id
	}
	return nil
}

func (s *Store) GetFile(ctx context.Context, id int64) (*FileRecord, error) {
	return scanFile(s.q().QueryRow(`SELECT `+fileCols+` FROM sys_file WHERE id = ?`, id))
}

// ListFiles 分页查询（软删默认隐藏）。
func (s *Store) ListFiles(ctx context.Context, fl FileFilter) ([]*FileRecord, int, error) {
	where, args := []string{"1=1"}, []any{}
	if !fl.IncludeDeleted {
		where = append(where, "deleted_at IS NULL")
	}
	if fl.CreatedMin != nil {
		where = append(where, "created_at >= ?")
		args = append(args, db.FormatTime(*fl.CreatedMin))
	}
	if fl.CreatedMax != nil {
		where = append(where, "created_at <= ?")
		args = append(args, db.FormatTime(*fl.CreatedMax))
	}
	cond := strings.Join(where, " AND ")
	var total int
	if err := s.q().QueryRow(`SELECT COUNT(*) FROM sys_file WHERE `+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := fl.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := fl.Offset
	if offset < 0 {
		offset = 0
	}
	rows, err := s.q().Query(
		`SELECT `+fileCols+` FROM sys_file WHERE `+cond+` ORDER BY id DESC LIMIT ? OFFSET ?`, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []*FileRecord{}
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, f)
	}
	return out, total, rows.Err()
}

// SoftDeleteFile 软删（幂等：已删返回 0 行不报错）。
func (s *Store) SoftDeleteFile(ctx context.Context, id int64) error {
	_, err := s.q().Exec(
		`UPDATE sys_file SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, db.NowText(), id)
	return err
}

// CountAliveByObjectKey 某 object_key 下未删除记录数（物理清理引用账本判据）。
func (s *Store) CountAliveByObjectKey(ctx context.Context, key string) (int, error) {
	var n int
	err := s.q().QueryRow(
		`SELECT COUNT(*) FROM sys_file WHERE object_key = ? AND deleted_at IS NULL`, key).Scan(&n)
	return n, err
}

// ---- HTTP handler（上传/列表/下载/软删）----

// fileBrief API 输出（不含任何物理路径）。
func fileBrief(f *FileRecord) map[string]any {
	out := map[string]any{
		"id": f.ID, "object_key": f.ObjectKey, "original_name": f.OriginalName,
		"mime_type": f.MimeType, "size": f.Size, "sha256": f.SHA256,
		"created_at": db.FormatTime(f.CreatedAt),
	}
	if f.CreatedBy != nil {
		out["created_by"] = *f.CreatedBy
	}
	if f.DeletedAt != nil {
		out["deleted_at"] = db.FormatTime(*f.DeletedAt)
	}
	return out
}

func (s *System) handleUploadFile(w http.ResponseWriter, r *http.Request, p *Principal) {
	if s.fileStorage == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "FILE_STORAGE_UNAVAILABLE", "文件存储未启用")
		return
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "FILE_FORM_INVALID", "上传表单不合法")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "FILE_FIELD_MISSING", "缺少 file 字段")
		return
	}
	defer file.Close()
	key, sum, size, err := s.fileStorage.Put(file)
	if errors.Is(err, storage.ErrTooLarge) {
		httpapi.WriteError(w, r, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE",
			fmt.Sprintf("文件超过大小限制（%d 字节）", s.fileStorage.MaxBytes()))
		return
	}
	if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_UPLOAD_FAILED", "文件保存失败，请稍后重试").WithCause(err))
		return
	}
	createdBy := p.User.ID
	rec := &FileRecord{ObjectKey: key, OriginalName: header.Filename, MimeType: detectMime(header.Filename, header.Header.Get("Content-Type")),
		Size: size, SHA256: sum, Driver: "local", CreatedBy: &createdBy}
	if err := s.store.InsertFile(r.Context(), rec); err != nil {
		_ = s.fileStorage.Delete(key) // 记录落库失败则物理对象成为无引用孤儿，立即回收
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_RECORD_FAILED", "文件记录写入失败").WithCause(err))
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"file": fileBrief(rec)})
}

func detectMime(name, contentType string) string {
	if contentType != "" && contentType != "application/octet-stream" {
		return contentType
	}
	ext := "."
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		ext = strings.ToLower(name[i:])
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return "application/octet-stream"
}

func (s *System) handleListFiles(w http.ResponseWriter, r *http.Request, _ *Principal) {
	q := r.URL.Query()
	fl := FileFilter{IncludeDeleted: q.Get("include_deleted") == "true"}
	if v := q.Get("created_min"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			fl.CreatedMin = &t
		}
	}
	if v := q.Get("created_max"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			fl.CreatedMax = &t
		}
	}
	if fl.CreatedMin != nil && fl.CreatedMax != nil && fl.CreatedMax.Sub(*fl.CreatedMin) > 31*24*time.Hour {
		httpapi.WriteError(w, r, http.StatusUnprocessableEntity, "FILE_RANGE_TOO_WIDE", "时间范围不能超过 31 天")
		return
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	fl.Limit, fl.Offset = limit, offset
	files, total, err := s.store.ListFiles(r.Context(), fl)
	if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_LIST_FAILED", "文件查询失败").WithCause(err))
		return
	}
	items := make([]map[string]any, 0, len(files))
	for _, f := range files {
		items = append(items, fileBrief(f))
	}
	httpapi.WriteOK(w, r, map[string]any{"items": items, "total": total})
}

func (s *System) handleDownloadFile(w http.ResponseWriter, r *http.Request, _ *Principal) {
	if s.fileStorage == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "FILE_STORAGE_UNAVAILABLE", "文件存储未启用")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpapi.WriteError(w, r, http.StatusBadRequest, "FILE_ID_INVALID", "文件 ID 不合法")
		return
	}
	f, err := s.store.GetFile(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		httpapi.WriteError(w, r, http.StatusNotFound, "FILE_NOT_FOUND", "文件不存在")
		return
	}
	if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_QUERY_FAILED", "文件查询失败").WithCause(err))
		return
	}
	if f.DeletedAt != nil {
		httpapi.WriteError(w, r, http.StatusNotFound, "FILE_DELETED", "文件已删除")
		return
	}
	fp, err := s.fileStorage.Open(f.ObjectKey)
	if errors.Is(err, storage.ErrNotFound) {
		httpapi.WriteError(w, r, http.StatusNotFound, "FILE_OBJECT_MISSING", "文件内容不存在")
		return
	}
	if err != nil {
		// key 形态已在存储层校验；此处错误是磁盘 IO 等内部故障，按 500 上报。
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_OPEN_FAILED", "文件内容读取失败").WithCause(err))
		return
	}
	defer fp.Close()
	w.Header().Set("Content-Type", f.MimeType)
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(f.OriginalName))
	http.ServeContent(w, r, f.OriginalName, f.CreatedAt, fp)
}

func (s *System) handleDeleteFile(w http.ResponseWriter, r *http.Request, _ *Principal) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpapi.WriteError(w, r, http.StatusBadRequest, "FILE_ID_INVALID", "文件 ID 不合法")
		return
	}
	if _, err := s.store.GetFile(r.Context(), id); errors.Is(err, ErrNotFound) {
		httpapi.WriteError(w, r, http.StatusNotFound, "FILE_NOT_FOUND", "文件不存在")
		return
	} else if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_QUERY_FAILED", "文件查询失败").WithCause(err))
		return
	}
	if err := s.store.SoftDeleteFile(r.Context(), id); err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "FILE_DELETE_FAILED", "删除失败").WithCause(err))
		return
	}
	httpapi.WriteOK(w, r, map[string]any{})
}
