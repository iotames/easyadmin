package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLIRunExitCodes(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"无参数输出用法", nil, 2},
		{"未知子命令", []string{"nope"}, 2},
		{"module add 占位", []string{"module", "add", "orders"}, 2},
		{"version", []string{"version"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runCLI(tc.args); got != tc.want {
				t.Fatalf("runCLI(%v) = %d, 期望 %d", tc.args, got, tc.want)
			}
		})
	}
}

func TestCLIBuildProject(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module temp.example\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte("package x\nfunc f() { return 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(wd) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	if got := buildProject(); got != 3 {
		t.Fatalf("编译失败应退出码 3，实际 %d", got)
	}
}
