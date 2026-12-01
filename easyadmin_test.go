package easyadmin

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/iotames/easyadmin/infra/httpapi"

	"github.com/iotames/easyadmin/kernel/module"
)

// fakeMod 构造最小模块，用于装配语义断言。
type fakeMod struct {
	id    string
	pages []module.PageMeta
}

func (m fakeMod) Manifest() module.Manifest {
	return module.Manifest{ID: m.id, Version: "0.1.0", Pages: m.pages}
}
func (fakeMod) Declare(module.ConfigRegistrar) error { return nil }
func (fakeMod) Register(module.Registrar) error      { return nil }

func TestAppUseCollectsModules(t *testing.T) {
	app := New().Use(fakeMod{id: "biz"}, fakeMod{id: "biz2"})
	if len(app.modules) != 2 {
		t.Fatalf("Use 应收集 2 个业务模块，实际 %d", len(app.modules))
	}
	if app.modules[0].Manifest().ID != "biz" {
		t.Fatalf("模块登记顺序被破坏: %s", app.modules[0].Manifest().ID)
	}
}

func TestAppWithWebAssets(t *testing.T) {
	assets := fstest.MapFS{"pages.js": &fstest.MapFile{Data: []byte("export default {}")}}
	app := New().WithWebAssets(assets)
	if app.assets == nil {
		t.Fatal("WithWebAssets 未生效")
	}
}

func TestNewRegistrarBridge(t *testing.T) {
	router := httpapi.NewRouter()
	catalog := httpapi.NewCatalog()
	reg := NewRegistrar(router, catalog)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	if err := reg.Handle("/api/demo", handler); err != nil {
		t.Fatalf("登记路由: %v", err)
	}
	if err := reg.Handle("/api/demo", handler); err == nil {
		t.Fatal("重复路由应报错")
	}
	page := module.PageMeta{ID: "demo", Title: "演示", Path: "/demo"}
	if err := reg.RegisterPage(page); err != nil {
		t.Fatalf("登记页面: %v", err)
	}
	if err := reg.RegisterPage(page); err == nil {
		t.Fatal("重复 Page ID 应报错")
	}
	if err := reg.RegisterPermission(module.PermissionMeta{Code: "demo.read", Name: "读演示"}); err != nil {
		t.Fatalf("登记权限: %v", err)
	}
	if err := reg.RegisterPermission(module.PermissionMeta{Code: "demo.read", Name: "重复"}); err == nil {
		t.Fatal("重复权限码应报错")
	}
	rec := httptest.NewRecorder()
	router.Mux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("路由未生效: %d", rec.Code)
	}
}

// TestPageReplacementSamePath 验证替换语义：禁用内置页后，业务模块以新 Page ID 登记同路径可行。
func TestPageReplacementSamePath(t *testing.T) {
	catalog := httpapi.NewCatalog()
	reg := NewRegistrar(httpapi.NewRouter(), catalog)
	if err := reg.RegisterPage(module.PageMeta{ID: "profile", Title: "个人资料", Path: "/profile"}); err != nil {
		t.Fatal(err)
	}
	if err := reg.RegisterPage(module.PageMeta{ID: "biz.profile", Title: "业务资料", Path: "/profile"}); err != nil {
		t.Fatalf("同路径新 Page ID 应可登记（替换语义）: %v", err)
	}
}
