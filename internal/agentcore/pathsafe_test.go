package agentcore

import (
	"os"
	"path/filepath"
	"testing"
)

// TestResolveWithinAllowsNested 正例：根内嵌套路径正常解析。
func TestResolveWithinAllowsNested(t *testing.T) {
	root := t.TempDir()
	p, err := ResolveWithin(root, filepath.Join("a", "b", "c.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !within(p, p) {
		t.Fatal("自检失败")
	}
	if _, err := os.Stat(filepath.Dir(p)); err != nil {
		t.Fatalf("父目录未创建: %v", err)
	}
}

// TestResolveWithinRejectsTraversal 负例：目录穿越被拒绝。
func TestResolveWithinRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	if _, err := ResolveWithin(root, filepath.Join("..", "escape.txt")); err == nil {
		t.Fatal("穿越路径应被拒绝")
	}
}

// TestResolveWithinRejectsSymlinkEscape 负例：符号链接指向根外被拒绝。
func TestResolveWithinRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("当前环境不支持符号链接: %v", err)
	}
	if _, err := ResolveWithin(root, filepath.Join("escape", "leak.txt")); err == nil {
		t.Fatal("符号链接逃逸应被拒绝")
	}
}
