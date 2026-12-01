// Package storage 受控本地文件存储：内容寻址对象（sha256 派生 object key）、原子写入、
// 大小限制与路径安全。对象 key 形如 ab/<64位十六进制>，不含任何用户输入路径。
package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// objectKeyPattern 内容寻址对象 key 的唯一合法形态（两级十六进制）。
var objectKeyPattern = regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f]{64}$`)

// ErrInvalidObjectKey 非法对象 key（拒绝一切用户输入形式的路径）。
var ErrInvalidObjectKey = errors.New("storage: 非法对象 key")

// Local 本地驱动。
type Local struct {
	root     string // 对象根目录（运行数据目录内显式定位）
	maxBytes int64  // 单对象大小上限；<=0 = 不限
}

// NewLocal 创建本地存储。root 必须是运行数据目录内的显式路径。
func NewLocal(root string, maxBytes int64) (*Local, error) {
	if root == "" {
		return nil, errors.New("storage: 缺少根目录")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("storage: 创建根目录失败: %w", err)
	}
	return &Local{root: root, maxBytes: maxBytes}, nil
}

// MaxBytes 返回单对象大小上限。
func (l *Local) MaxBytes() int64 { return l.maxBytes }

// Put 写入内容并返回 (objectKey, sha256, size)。同内容重复写入按对象文件存在性短路。
// 原子性：先写临时文件（同目录，保证 rename 同盘），再 rename 到目标。
func (l *Local) Put(r io.Reader) (string, string, int64, error) {
	tmp, err := os.CreateTemp(l.root, ".upload-*")
	if err != nil {
		return "", "", 0, fmt.Errorf("storage: 创建临时文件失败: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // 成功 rename 后 Remove 目标不存在，仅兜底清理
	digest := sha256.New()
	var size int64
	if l.maxBytes > 0 {
		// 限量拷贝：超限返回 ErrTooLarge；多读 1 字节用于判定超限。
		size, err = io.Copy(io.MultiWriter(tmp, digest), io.LimitReader(r, l.maxBytes+1))
	} else {
		size, err = io.Copy(io.MultiWriter(tmp, digest), r)
	}
	if err != nil {
		tmp.Close()
		return "", "", 0, fmt.Errorf("storage: 写入失败: %w", err)
	}
	if l.maxBytes > 0 && size > l.maxBytes {
		tmp.Close()
		return "", "", 0, ErrTooLarge
	}
	if err := tmp.Close(); err != nil {
		return "", "", 0, fmt.Errorf("storage: 落盘失败: %w", err)
	}
	sum := hex.EncodeToString(digest.Sum(nil))
	key := sum[:2] + "/" + sum
	dst := filepath.Join(l.root, filepath.FromSlash(key))
	if _, err := os.Stat(dst); err == nil {
		return key, sum, size, nil // 内容寻址：同对象已存在即复用
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", "", 0, fmt.Errorf("storage: 创建对象目录失败: %w", err)
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return "", "", 0, fmt.Errorf("storage: 对象提交失败: %w", err)
	}
	return key, sum, size, nil
}

// ErrTooLarge 超过大小上限（API 层映射 413）。
var ErrTooLarge = errors.New("storage: 内容超过大小限制")

// Open 打开对象只读流。key 必须匹配内容寻址形态，杜绝路径穿越。
func (l *Local) Open(key string) (*os.File, error) {
	if !objectKeyPattern.MatchString(key) {
		return nil, ErrInvalidObjectKey
	}
	f, err := os.Open(filepath.Join(l.root, filepath.FromSlash(key)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return f, err
}

// ErrNotFound 物理对象不存在。
var ErrNotFound = errors.New("storage: 对象不存在")

// Delete 删除物理对象（仅对象清理任务调用；记录状态由数据库裁决）。
func (l *Local) Delete(key string) error {
	if !objectKeyPattern.MatchString(key) {
		return ErrInvalidObjectKey
	}
	err := os.Remove(filepath.Join(l.root, filepath.FromSlash(key)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Exists 报告对象是否已存在（供引用账本清理判定）。
func (l *Local) Exists(key string) bool {
	if !objectKeyPattern.MatchString(key) {
		return false
	}
	_, err := os.Stat(filepath.Join(l.root, filepath.FromSlash(key)))
	return err == nil
}

// ValidObjectKey 供存储层之外的模块校验 key 形态。
func ValidObjectKey(key string) bool { return objectKeyPattern.MatchString(strings.TrimSpace(key)) }
