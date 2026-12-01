package system

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/iotames/easyadmin/infra/httpapi"
	"github.com/iotames/easyadmin/infra/storage"
)

func newFileTestSystem(t *testing.T) (*System, *storage.Local) {
	t.Helper()
	d := openTestDB(t)
	l, err := storage.NewLocal(t.TempDir(), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	m, err := New(d, httpapi.NewCatalog(), WithFileStorage(l))
	if err != nil {
		t.Fatal(err)
	}
	return m.sys, l
}

func multipartUpload(t *testing.T, name, content string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(fw, content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/system/files", &buf)
	r.Header.Set("Content-Type", w.FormDataContentType())
	return r
}

func decodeOK(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var env struct {
		OK   bool           `json:"ok"`
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("响应解析失败: %v body=%s", err, rec.Body.String())
	}
	if !env.OK {
		t.Fatalf("响应应为 ok:true: %s", rec.Body.String())
	}
	return env.Data
}

func fileRequest(method, path string, id int64) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.SetPathValue("id", strconv.FormatInt(id, 10))
	return r
}

func TestFileUploadListDownloadDelete(t *testing.T) {
	s, st := newFileTestSystem(t)
	p := &Principal{User: &User{ID: 7}}
	rec := httptest.NewRecorder()
	s.handleUploadFile(rec, multipartUpload(t, "hello.txt", "file-content"), p)
	if rec.Code != http.StatusOK {
		t.Fatalf("上传失败: %d %s", rec.Code, rec.Body.String())
	}
	data := decodeOK(t, rec)
	file := data["file"].(map[string]any)
	id := int64(file["id"].(float64))
	if file["original_name"] != "hello.txt" {
		t.Fatalf("文件名不符: %v", file)
	}
	rec = httptest.NewRecorder()
	s.handleListFiles(rec, httptest.NewRequest(http.MethodGet, "/api/system/files", nil), p)
	data = decodeOK(t, rec)
	if int(data["total"].(float64)) != 1 {
		t.Fatalf("列表应 1 条: %v", data)
	}
	rec = httptest.NewRecorder()
	s.handleDownloadFile(rec, fileRequest(http.MethodGet, "/api/system/files/1/download", id), p)
	if rec.Code != http.StatusOK {
		t.Fatalf("下载失败: %d %s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != "file-content" {
		t.Fatalf("下载内容不符: %q", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.handleDeleteFile(rec, fileRequest(http.MethodDelete, "/api/system/files/1", id), p)
	if rec.Code != http.StatusOK {
		t.Fatalf("软删失败: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.handleDownloadFile(rec, fileRequest(http.MethodGet, "/api/system/files/1/download", id), p)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("软删后下载应 404: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.handleListFiles(rec, httptest.NewRequest(http.MethodGet, "/api/system/files", nil), p)
	data = decodeOK(t, rec)
	if int(data["total"].(float64)) != 0 {
		t.Fatalf("软删后列表应 0 条: %v", data)
	}
	if !st.Exists(file["object_key"].(string)) {
		t.Fatal("软删不应删物理对象")
	}
}
