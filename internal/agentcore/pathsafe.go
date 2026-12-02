package agentcore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolveWithin 把 target 解析为 root 内的绝对路径；拒绝目录穿越与符号链接逃逸。
// 返回值未通过校验时为空串。安全边界由此函数实施，不由提示词保障。
func ResolveWithin(root, target string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("解析根目录: %w", err)
	}
	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		return "", err
	}
	resolvedRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(filepath.Join(absRoot, target))
	if err != nil {
		return "", err
	}
	// 逐级解析符号链接；尚未存在的末段按已存在前缀校验。
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		if !os.IsNotExist(err) {
			return "", err
		}
		resolved = abs
		// 校验已存在的最长父级。
		parent := filepath.Dir(resolved)
		for {
			if p, err := filepath.EvalSymlinks(parent); err == nil {
				resolved = filepath.Join(p, filepath.Base(resolved))
				break
			}
			upper := filepath.Dir(parent)
			if upper == parent {
				break
			}
			parent = upper
		}
	}
	if !within(resolvedRoot, resolved) {
		return "", fmt.Errorf("路径 %s 越出工作区 %s", target, root)
	}
	return resolved, nil
}

// within 判断 path 是否等于 root 或位于其下。
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel))
}
