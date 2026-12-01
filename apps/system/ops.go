package system

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/iotames/easyadmin/infra/apperror"
	"github.com/iotames/easyadmin/infra/httpapi"
	"github.com/iotames/easyadmin/infra/tasks"
)

func taskBrief(r tasks.TaskRecord) map[string]any {
	out := map[string]any{
		"task_no": r.TaskNo, "kind": r.Kind, "title": r.Title, "status": r.Status,
		"created_by": r.CreatedBy, "attempt_no": r.AttemptNo,
		"error_code": r.ErrorCode, "error_text": r.ErrorText,
		"created_at": r.CreatedAt.Format(time.RFC3339),
	}
	if r.StartedAt != nil {
		out["started_at"] = r.StartedAt.Format(time.RFC3339)
	}
	if r.FinishedAt != nil {
		out["finished_at"] = r.FinishedAt.Format(time.RFC3339)
	}
	return out
}

func (s *System) handleListTasks(w http.ResponseWriter, r *http.Request, _ *Principal) {
	if s.taskStore == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "TASK_CENTER_UNAVAILABLE", "任务中心未启用")
		return
	}
	q := r.URL.Query()
	fl := tasks.TaskFilter{Kind: q.Get("kind"), Status: q.Get("status"), CreatedBy: q.Get("created_by")}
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
		httpapi.WriteError(w, r, http.StatusUnprocessableEntity, "TASK_RANGE_TOO_WIDE", "时间范围不能超过 31 天")
		return
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	fl.Limit, fl.Offset = limit, offset
	records, total, err := s.taskStore.ListTasks(r.Context(), fl)
	if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "TASK_LIST_FAILED", "任务查询失败").WithCause(err))
		return
	}
	items := make([]map[string]any, 0, len(records))
	kinds := s.taskRegistry.Kinds()
	for _, rec := range records {
		items = append(items, taskBrief(rec))
	}
	httpapi.WriteOK(w, r, map[string]any{"items": items, "total": total, "kinds": kinds})
}

func (s *System) handleTaskLogs(w http.ResponseWriter, r *http.Request, _ *Principal) {
	if s.taskStore == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "TASK_CENTER_UNAVAILABLE", "任务中心未启用")
		return
	}
	taskNo := r.PathValue("no")
	if taskNo == "" {
		httpapi.WriteError(w, r, http.StatusBadRequest, "TASK_NO_INVALID", "任务号不合法")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	logs, err := s.taskStore.ListLogs(r.Context(), taskNo, limit)
	if err != nil {
		httpapi.WriteAppError(w, r, apperror.New(http.StatusInternalServerError, "TASK_LOGS_FAILED", "任务日志查询失败").WithCause(err))
		return
	}
	items := make([]map[string]any, 0, len(logs))
	for _, l := range logs {
		items = append(items, map[string]any{
			"seq": l.Seq, "level": l.Level, "message": l.Message,
			"created_at": l.CreatedAt.Format(time.RFC3339),
		})
	}
	httpapi.WriteOK(w, r, map[string]any{"items": items})
}

func (s *System) handleGetTask(w http.ResponseWriter, r *http.Request, _ *Principal) {
	if s.taskStore == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "TASK_CENTER_UNAVAILABLE", "任务中心未启用")
		return
	}
	rec, err := s.taskStore.GetTask(r.Context(), r.PathValue("no"))
	if err != nil {
		httpapi.WriteError(w, r, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在")
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"task": taskBrief(rec)})
}

func (s *System) handleCancelTask(w http.ResponseWriter, r *http.Request, _ *Principal) {
	if s.taskCenter == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "TASK_CENTER_UNAVAILABLE", "任务中心未启用")
		return
	}
	_, msg, ok := s.taskCenter.Cancel(r.PathValue("no"))
	if !ok {
		httpapi.WriteError(w, r, http.StatusNotFound, "TASK_NOT_FOUND", "任务不存在或已结束并被内存淘汰")
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"message": msg})
}

func (s *System) handleRetryTask(w http.ResponseWriter, r *http.Request, _ *Principal) {
	if s.taskCenter == nil {
		httpapi.WriteError(w, r, http.StatusServiceUnavailable, "TASK_CENTER_UNAVAILABLE", "任务中心未启用")
		return
	}
	var body struct {
		PayloadSummary string `json:"payload_summary"`
	}
	if r.ContentLength > 0 {
		if err := httpapi.DecodeJSON(r, &body); err != nil {
			httpapi.WriteError(w, r, http.StatusBadRequest, "TASK_RETRY_INPUT_INVALID", "请求体不合法")
			return
		}
	}
	newNo, err := s.taskCenter.Retry(r.Context(), r.PathValue("no"), body.PayloadSummary)
	if errors.Is(err, tasks.ErrBusyPersist) {
		httpapi.WriteError(w, r, http.StatusConflict, "TASK_BUSY", "同类型任务正在运行，稍后重试")
		return
	}
	if err != nil {
		httpapi.WriteError(w, r, http.StatusUnprocessableEntity, "TASK_NOT_RETRYABLE", err.Error())
		return
	}
	httpapi.WriteOK(w, r, map[string]any{"task_no": newNo})
}
