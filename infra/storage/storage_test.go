package storage

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestPutOpenDeleteRoundtrip(t *testing.T) {
	l, err := NewLocal(t.TempDir(), 1024)
	if err != nil {
		t.Fatal(err)
	}
	content := "hello world"
	key, sum, size, err := l.Put(strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if size != int64(len(content)) || len(sum) != 64 {
		t.Fatalf("size/sum 不符: %d/%s", size, sum)
	}
	if !ValidObjectKey(key) {
		t.Fatalf("key 形态不合法: %s", key)
	}
	// 同内容重复写入复用对象。
	key2, sum2, _, err := l.Put(strings.NewReader(content))
	if err != nil || key2 != key || sum2 != sum {
		t.Fatalf("同内容应复用对象: %s/%s vs %s/%s (err=%v)", key, sum, key2, sum2, err)
	}
	f, err := l.Open(key)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(f)
	f.Close()
	if string(got) != content {
		t.Fatalf("内容不符: %q", got)
	}
	if err := l.Delete(key); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Open(key); !errors.Is(err, ErrNotFound) {
		t.Fatalf("删除后应 ErrNotFound: %v", err)
	}
}

func TestPutTooLarge(t *testing.T) {
	l, err := NewLocal(t.TempDir(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := l.Put(strings.NewReader("12345")); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("应 ErrTooLarge: %v", err)
	}
}

func TestOpenRejectsInvalidKey(t *testing.T) {
	l, _ := NewLocal(t.TempDir(), 0)
	for _, key := range []string{"../etc/passwd", "ab/short", "ab/" + strings.Repeat("g", 64), ""} {
		if _, err := l.Open(key); !errors.Is(err, ErrInvalidObjectKey) {
			t.Fatalf("key %q 应拒绝: %v", key, err)
		}
	}
	if err := l.Delete(""); !errors.Is(err, ErrInvalidObjectKey) {
		t.Fatalf("Delete 空串应拒绝")
	}
	if l.Exists("../x") {
		t.Fatal("非法 key Exists 应 false")
	}
}
