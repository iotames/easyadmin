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

const moduleDirPlaceholder = "{{.Module}}"

// ModuleData 是模块模板变量集。
type ModuleData struct {
	Module string
	Title  string
}

// renderTree 把 root 下的模板树渲染到 dir；占位符同时替换路径与内容。
func renderTree(fsys fs.FS, root string, data any, pathVars map[string]string, dir string) error {
	// 先渲染到临时暂存目录，全部成功后再落位；中途失败清理暂存，不留半成品。
	stagingRoot, err := os.MkdirTemp(dir, ".render-staging-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stagingRoot)

	if err := fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil || rel == "." {
			return err
		}
		for placeholder, value := range pathVars {
			rel = strings.ReplaceAll(rel, placeholder, value)
		}
		rel = strings.TrimSuffix(rel, ".tmpl")
		out := filepath.Join(stagingRoot, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		src, err := fs.ReadFile(fsys, p)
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
	}); err != nil {
		return err
	}

	files := make([]string, 0, 16)
	if err := filepath.WalkDir(stagingRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(stagingRoot, p)
		if err != nil || rel == "." {
			return err
		}
		if d.IsDir() {
			return nil
		}
		files = append(files, rel)
		return nil
	}); err != nil {
		return err
	}
	for _, rel := range files {
		out := filepath.Join(dir, rel)
		if _, err := os.Lstat(out); err == nil {
			return fmt.Errorf("目标已存在，拒绝覆盖: %s", rel)
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(stagingRoot, rel), out); err != nil {
			return err
		}
	}
	return nil
}

// Render 把脚手架渲染到 dir（必须已存在且为空）。
func Render(data ScaffoldData, dir string) error {
	return renderTree(AppFS, "app", data, map[string]string{appDirPlaceholder: data.AppName}, dir)
}

// RenderModule 把模块骨架渲染到 dir（业务项目根目录；模板树自带 apps/ 与 webui/ 层级）。
func RenderModule(data ModuleData, dir string) error {
	return renderTree(ModuleFS, "module", data, map[string]string{
		"_module_": data.Module,
		"_page_":   data.Module,
	}, dir)
}

// AppendPageEntry 在项目的 webui/pages.js 入口表登记业务页面；重复 Page ID 拒绝。
func AppendPageEntry(pagesPath, id string) error {
	src, err := os.ReadFile(pagesPath)
	if err != nil {
		return err
	}
	text := string(src)
	entry := "'" + id + "': () => import('./assets/pages/" + id + "/index.js'),"
	if strings.Contains(text, "'"+id+"'") {
		return fmt.Errorf("pages.js 已存在 Page ID %q", id)
	}
	const open = "export default {"
	idx := strings.Index(text, open)
	if idx < 0 {
		return fmt.Errorf("pages.js 缺少入口表声明 %q", open)
	}
	insertAt := idx + len(open)
	out := text[:insertAt] + "\n  " + entry + text[insertAt:]
	return os.WriteFile(pagesPath, []byte(out), 0o644)
}
