package agentcore

import (
	"strings"
	"testing"
	"time"
)

// TestSafeRunGoVersion 正例：白名单内命令正常执行。
func TestSafeRunGoVersion(t *testing.T) {
	out, err := SafeRun(CommandSpec{Bin: "go", Args: []string{"version"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "go version") {
		t.Fatalf("意外输出: %s", out)
	}
}

// TestSafeRunRejectsUnknownBinary 负例：白名单外命令直接拒绝。
func TestSafeRunRejectsUnknownBinary(t *testing.T) {
	if _, err := SafeRun(CommandSpec{Bin: "sh", Args: []string{"-c", "echo hi"}}); err == nil {
		t.Fatal("白名单外命令应被拒绝")
	}
}

// TestSafeRunTimeout 负例：超时被截断。
func TestSafeRunTimeout(t *testing.T) {
	if _, err := SafeRun(CommandSpec{Bin: "go", Args: []string{"build", "./..."}, Timeout: time.Nanosecond}); err == nil {
		t.Fatal("应超时报错")
	}
}

// TestSafeRunEnvWhitelist 环境白名单：敏感变量不进子进程。
func TestSafeRunEnvWhitelist(t *testing.T) {
	t.Setenv("EASYADMIN_SECRET_PROBE", "leak")
	out, err := SafeRun(CommandSpec{Bin: "go", Args: []string{"env", "EASYADMIN_SECRET_PROBE"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "leak") {
		t.Fatalf("敏感环境变量泄漏: %s", out)
	}
}
