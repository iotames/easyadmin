// Package agentcore 提供 Agent 工程核心：项目快照与公开能力目录。
//
// 核心只做确定性、可测试的工程操作：离线静态事实解析、能力条目登记。
// 不调用模型、不存储会话记忆、不含任何协议（CLI/MCP）逻辑。
package agentcore

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

// SchemaVersion 是快照结构版本；只做向后兼容扩展。
const SchemaVersion = 1

// 项目类型：框架源码仓库 / 外部业务消费项目 / 无法判定。
const (
	KindFramework = "framework"
	KindBusiness  = "business"
	KindUnknown   = "unknown"
)

// EasyAdminSource 描述业务项目对 EasyAdmin 的依赖解析来源。
const (
	SourceModule  = "module"
	SourceReplace = "replace"
	SourceUnknown = "unknown"
	SourceAbsent  = ""
)

// Snapshot 是离线静态项目快照；只读 go.mod 与 Git 状态，不启动应用、不连数据库。
type Snapshot struct {
	Schema       int               `json:"schema"`
	Kind         string            `json:"kind"`
	ModulePath   string            `json:"module_path,omitempty"`
	GoVersion    string            `json:"go_version,omitempty"`
	EasyAdmin    EasyAdminDep      `json:"easyadmin,omitempty"`
	Git          GitState          `json:"git"`
	Availability map[string]string `json:"availability"`
}

// EasyAdminDep 是 EasyAdmin 依赖解析结果。
type EasyAdminDep struct {
	Required string `json:"required,omitempty"`
	Source   string `json:"source,omitempty"`
}

// GitState 是工作树摘要；不含敏感内容。
type GitState struct {
	Branch   string `json:"branch,omitempty"`
	Dirty    bool   `json:"dirty"`
	UpToDate bool   `json:"up_to_date,omitempty"`
}

// easyadminModulePath 是框架自身的 module path。
const easyadminModulePath = "github.com/iotames/easyadmin"

// Inspect 解析 dir 的离线静态快照。dir 必须已存在。
func Inspect(dir string) (*Snapshot, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("读取 go.mod: %w", err)
	}
	// fix 兜底：Go 工具链允许 require 版本为 latest 等待解析值，
	// 非语义版本替换为占位值即可两者兼容；不能用 ParseLax，它不解析 replace。
	mf, err := modfile.Parse("go.mod", data, func(_, vers string) (string, error) {
		if strings.HasPrefix(vers, "v") {
			return vers, nil
		}
		return "v0.0.0", nil
	})
	if err != nil {
		return nil, fmt.Errorf("解析 go.mod: %w", err)
	}
	snap := &Snapshot{
		Schema:     SchemaVersion,
		ModulePath: mf.Module.Mod.Path,
		Availability: map[string]string{
			"module":    "collected",
			"manifests": "not_collected",
			"config":    "not_collected",
			"routes":    "not_collected",
		},
	}
	if mf.Go != nil {
		snap.GoVersion = mf.Go.Version
	}
	switch mf.Module.Mod.Path {
	case easyadminModulePath:
		snap.Kind = KindFramework
	default:
		snap.Kind = KindUnknown
	}
	for _, req := range mf.Require {
		if req.Mod.Path == easyadminModulePath {
			snap.Kind = KindBusiness
			snap.EasyAdmin.Required = req.Mod.Version
			snap.EasyAdmin.Source = SourceModule
			break
		}
	}
	for _, rep := range mf.Replace {
		if rep.Old.Path == easyadminModulePath {
			snap.Kind = KindBusiness
			snap.EasyAdmin.Required = rep.New.Version
			snap.EasyAdmin.Source = SourceReplace
			break
		}
	}
	snap.Git = gitState(dir)
	return snap, nil
}

// gitState 读取 Git 工作树摘要；非 Git 目录返回空值，不视为错误。
func gitState(dir string) GitState {
	run := func(args ...string) (string, bool) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err == nil
	}
	var state GitState
	if branch, ok := run("rev-parse", "--abbrev-ref", "HEAD"); ok {
		state.Branch = branch
	} else {
		return state
	}
	if out, ok := run("status", "--porcelain"); ok {
		state.Dirty = out != ""
	}
	if _, err := exec.Command("git", "-C", dir, "rev-parse", "@{u}").Output(); err == nil {
		if out, ok := run("status", "--porcelain", "-b"); ok {
			state.UpToDate = !strings.Contains(out, "[behind") && !strings.Contains(out, "[ahead")
		}
	}
	return state
}
