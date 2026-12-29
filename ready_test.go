package easyadmin

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestWithReadyCalledOnceAfterListen(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	readyCh := make(chan ReadyInfo, 4)
	app := New().WithReady(func(_ context.Context, info ReadyInfo) { readyCh <- info })
	done := make(chan error, 1)
	go func() {
		done <- app.RunArgs(ctx, []string{"--listen=127.0.0.1:0", "--data-dir=" + filepath.Join(dir, "data")})
	}()
	var info ReadyInfo
	select {
	case info = <-readyCh:
	case err := <-done:
		t.Fatalf("服务在就绪回调前退出: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatal("等待 Ready 回调超时")
	}
	if !strings.HasPrefix(info.BaseURL, "http://127.0.0.1:") {
		t.Fatalf("BaseURL 应为 127.0.0.1 回环地址，实际 %q", info.BaseURL)
	}
	resp, err := http.Get(info.BaseURL + "/api/meta")
	if err != nil {
		t.Fatalf("就绪后访问 /api/meta 失败: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/api/meta 状态码 = %d，期望 200", resp.StatusCode)
	}
	if info.DesktopTicket == nil {
		t.Fatal("ReadyInfo.DesktopTicket 不应为空")
	}
	if _, err := info.DesktopTicket(context.Background()); err == nil {
		t.Fatal("空库没有超级管理员，不应签发桌面登录票据")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("停机错误: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("等待停机超时")
	}
	select {
	case <-readyCh:
		t.Fatal("Ready 回调只能调用一次")
	default:
	}
}
