package agentcore

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// 命令白名单：固定命令注册表，不接收任意 Shell 拼接字符串。
var allowBinaries = map[string]bool{"go": true, "git": true}

// 环境变量白名单：不在名单内的变量不传入子进程，避免 DSN/Token 泄漏。
var allowEnvPrefixes = []string{
	"PATH=", "HOME=", "USERPROFILE=", "APPDATA=", "LOCALAPPDATA=",
	"GOPATH=", "GOCACHE=", "GOMODCACHE=", "GOFLAGS=", "GOPROXY=", "GOSUMDB=", "GOTOOLCHAIN=",
	"TEMP=", "TMP=", "SYSTEMROOT=", "COMSPEC=", "PATHEXT=", "SYSTEMDRIVE=",
	"LANG=", "LC_ALL=", "PROGRAMFILES=", "WINDIR=", "PROCESSOR_ARCHITECTURE=",
}

// CommandSpec 是一次受控命令执行。
type CommandSpec struct {
	Bin      string
	Args     []string
	Dir      string
	Timeout  time.Duration // 零值默认 10 分钟
	MaxBytes int64         // 输出上限，零值默认 1 MiB
}

// SafeRun 在白名单、环境过滤、超时与输出上限约束下执行命令。
// 返回合并输出（超限时截断并标注）；错误信息不含白名单外环境变量值。
func SafeRun(spec CommandSpec) (string, error) {
	if !allowBinaries[spec.Bin] {
		return "", fmt.Errorf("命令 %q 不在白名单", spec.Bin)
	}
	bin, err := exec.LookPath(spec.Bin)
	if err != nil {
		return "", fmt.Errorf("命令 %q 不可用: %w", spec.Bin, err)
	}
	timeout := spec.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	maxBytes := spec.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, spec.Args...)
	if spec.Dir != "" {
		cmd.Dir = spec.Dir
	}
	cmd.Env = filteredEnv()
	out, err := cmd.CombinedOutput()
	if len(out) > int(maxBytes) {
		out = append(out[:maxBytes], []byte("\n[输出截断]")...)
	}
	if ctx.Err() != nil {
		return string(out), fmt.Errorf("命令超时（>%s）", timeout)
	}
	return string(out), err
}

func filteredEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		for _, prefix := range allowEnvPrefixes {
			if strings.HasPrefix(kv, prefix) {
				env = append(env, kv)
				break
			}
		}
	}
	return env
}
