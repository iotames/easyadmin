package templates

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// ScaffoldData 是模板变量集；只保留必要项，不加配置开关。
type ScaffoldData struct {
	AppName          string
	ModulePath       string
	EasyAdminModule  string
	EasyAdminVersion string
	GoVersion        string
}

const appDirPlaceholder = "{{.AppName}}"

// Render 把脚手架渲染到 dir（必须已存在且为空），路径与内容都做变量替换。
func Render(data ScaffoldData, dir string) error {
	return fs.WalkDir(AppFS, "app", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("app", p)
		if err != nil || rel == "." {
			return err
		}
		rel = strings.ReplaceAll(rel, appDirPlaceholder, data.AppName)
		rel = strings.TrimSuffix(rel, ".tmpl")
		out := filepath.Join(dir, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		src, err := fs.ReadFile(AppFS, p)
		if err != nil {
			return err
		}
		tmpl, err := template.New(d.Name()).Parse(string(src))
		if err != nil {
			return fmt.Errorf("解析模板 %s: %w", p, err)
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		return tmpl.Execute(f, data)
	})
}
