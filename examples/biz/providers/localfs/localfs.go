// Package localfs 是 orders.FileStore 的本地文件实现示例：Provider 实现方独立包，不依赖消费方内部。
package localfs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Store 把文件落到本地目录。
type Store struct{ root string }

// New 创建本地目录存储；目录惰性创建。
func New(root string) *Store { return &Store{root: root} }

// Put 写入文件；拒绝路径穿越。
func (s *Store) Put(name string, r io.Reader) error {
	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) || filepath.HasPrefix(clean, "..") {
		return fmt.Errorf("localfs: 非法文件名 %q", name)
	}
	target := filepath.Join(s.root, clean)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, r)
	return err
}
