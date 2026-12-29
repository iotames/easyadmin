package system

import (
	"context"
	"fmt"
	"net/http"

	"github.com/iotames/easyadmin/infra/conf"
	"github.com/iotames/easyadmin/infra/db"
	"github.com/iotames/easyadmin/infra/httpapi"
	"github.com/iotames/easyadmin/infra/storage"
	"github.com/iotames/easyadmin/infra/tasks"
	"github.com/iotames/easyadmin/kernel/module"
)

// permissionDefs 是内置权限定义，也是 Manifest 的唯一声明源。
func permissionDefs() []module.PermissionMeta {
	return []module.PermissionMeta{
		{Code: "system.user.read", Name: "查看用户"},
		{Code: "system.user.write", Name: "管理用户"},
		{Code: "system.role.read", Name: "查看角色"},
		{Code: "system.role.write", Name: "管理角色"},
		{Code: "system.audit.read", Name: "查看审计"},
		{Code: "system.config.read", Name: "查看配置"},
		{Code: "system.file.read", Name: "查看文件"},
		{Code: "system.file.write", Name: "管理文件"},
		{Code: "system.server.read", Name: "查看服务器"},
		{Code: "system.server.write", Name: "管理服务器"},
		{Code: "system.task.read", Name: "查看任务"},
		{Code: "system.task.write", Name: "管理任务"},
	}
}

// ManifestSource 汇总全部启用模块的 Manifest，由组合根在 Start 前注入。
// 权限同步统一由 system 模块执行，组合根不再逐个模块遍历。
type ManifestSource interface {
	Manifests() []module.Manifest
}

// Module 是内置系统模块：用户、角色、权限、会话与审计。
type Module struct {
	sys            *System
	adminPassword  *string
	credentialKey  *string
	manifestSource ManifestSource
	config         ConfigLister
	fileStorage    *storage.Local
	taskCenter     *tasks.PersistedCenter
	taskRegistry   *tasks.HandlerRegistry
	disabledPages  map[string]bool
}

// ConfigLister 提供只读配置元数据（通常由 infra/conf.Manager 实现）。
type ConfigLister interface {
	List() []conf.ConfigItem
}

// Option 调整系统模块的可选依赖。
type Option func(*Module)

// WithConfig 注入配置元数据来源；未注入时配置页返回空列表。
func WithConfig(l ConfigLister) Option {
	return func(m *Module) { m.config = l }
}

// WithFileStorage 注入本地文件存储；未注入时文件 API 返回 503。
func WithFileStorage(s *storage.Local) Option {
	return func(m *Module) { m.fileStorage = s }
}

// WithTasks 注入持久化任务中心与 handler 注册表；未注入时任务查询 API 返回 503。
func WithTasks(c *tasks.PersistedCenter, reg *tasks.HandlerRegistry) Option {
	return func(m *Module) { m.taskCenter, m.taskRegistry = c, reg }
}

// WithDisabledPages 禁用指定内置页面：Manifest 与菜单不再包含这些 Page ID；
// API 路由仍受权限保护，业务模块可登记新 Page ID 同路径替换入口。
func WithDisabledPages(ids ...string) Option {
	return func(m *Module) {
		if m.disabledPages == nil {
			m.disabledPages = map[string]bool{}
		}
		for _, id := range ids {
			m.disabledPages[id] = true
		}
	}
}

// New 创建系统模块。catalog 用于按权限过滤菜单。
func New(d *db.DB, catalog *httpapi.Catalog, opts ...Option) (*Module, error) {
	m := &Module{}
	for _, opt := range opts {
		opt(m)
	}
	known := map[string]bool{}
	for _, p := range pageDefs() {
		known[p.ID] = true
	}
	for id := range m.disabledPages {
		if !known[id] {
			return nil, fmt.Errorf("system: 禁用了不存在的页面 %s", id)
		}
	}
	m.sys = NewSystem(d, catalog, func() string {
		if m.adminPassword == nil {
			return ""
		}
		return *m.adminPassword
	})
	m.sys.SetConfig(m.config)
	m.sys.fileStorage = m.fileStorage
	if m.taskCenter != nil {
		m.sys.taskCenter = m.taskCenter
		m.sys.taskStore, m.sys.taskRegistry = m.taskCenter.Store(), m.taskRegistry
	}
	m.sys.servers = NewServerService(m.sys.store, func() string {
		if m.credentialKey == nil {
			return ""
		}
		return *m.credentialKey
	})
	return m, nil
}

// SetManifestSource 注入全部模块 Manifest 来源；须在 Start 前调用。
func (m *Module) SetManifestSource(src ManifestSource) { m.manifestSource = src }

// pageDefs 是内置页面清单的唯一声明源。
func pageDefs() []module.PageMeta {
	return []module.PageMeta{
		{ID: "system.users", Title: "用户管理", Path: "/system/users", Menu: "系统", Order: 10, Perm: "system.user.read"},
		{ID: "system.roles", Title: "角色管理", Path: "/system/roles", Menu: "系统", Order: 20, Perm: "system.role.read"},
		{ID: "system.audit", Title: "审计日志", Path: "/system/audit", Menu: "系统", Order: 30, Perm: "system.audit.read"},
		{ID: "system.config", Title: "配置中心", Path: "/system/config", Menu: "系统", Order: 40, Perm: "system.config.read"},
		{ID: "system.tasks", Title: "任务中心", Path: "/system/tasks", Menu: "系统", Order: 50, Perm: "system.task.read"},
		{ID: "system.files", Title: "文件管理", Path: "/system/files", Menu: "系统", Order: 60, Perm: "system.file.read"},
		{ID: "system.servers", Title: "服务器管理", Path: "/system/servers", Menu: "系统", Order: 70, Perm: "system.server.read"},
		{ID: "profile", Title: "个人资料", Path: "/profile", Order: 99},
	}
}

// Manifest 声明系统页面与权限；禁用页面不进 Manifest（菜单与权限目录随之收敛）。
func (m *Module) Manifest() module.Manifest {
	base := module.Manifest{
		ID:          "system",
		Version:     "0.1.0",
		Description: "内置用户、角色、权限与审计",
		Permissions: permissionDefs(),
	}
	for _, p := range pageDefs() {
		if !m.disabledPages[p.ID] {
			base.Pages = append(base.Pages, p)
		}
	}
	return base
}

// Declare 登记初始管理员口令配置。
func (m *Module) Declare(reg module.ConfigRegistrar) error {
	m.adminPassword = new(string)
	if err := reg.Register(m.adminPassword, "EASYADMIN_ADMIN_PASSWORD", "", "初始管理员口令",
		module.ConfigMeta{Group: "system", Order: 10, Secret: true, HotReload: module.HotReloadRestart},
		"非回环地址首次初始化时必填；同时作为确认口令"); err != nil {
		return err
	}
	m.credentialKey = new(string)
	return reg.Register(m.credentialKey, "APP_CREDENTIAL_KEY", "", "凭据加密密钥",
		module.ConfigMeta{Group: "system", Order: 11, Secret: true, HotReload: module.HotReloadRestart},
		"base64 编码的 32 字节随机值（openssl rand -base64 32）；服务器密码凭据加密用")
}

// Register 登记认证与系统 API 路由。
func (m *Module) Register(reg module.Registrar) error { return m.sys.registerRoutes(reg) }

// Start 幂等准备系统角色，并统一同步全部模块 Manifest 权限，不执行 DDL。
func (m *Module) Start(ctx context.Context) error {
	if err := m.sys.Bootstrap(ctx); err != nil {
		return err
	}
	return m.syncManifestPermissions(ctx)
}

// manifestPermissions 返回全部启用模块声明的权限；未注入来源时退回本模块 Manifest。
func (m *Module) manifestPermissions() []module.PermissionMeta {
	if m.manifestSource == nil {
		return m.Manifest().Permissions
	}
	seen := map[string]bool{}
	out := make([]module.PermissionMeta, 0)
	for _, mf := range m.manifestSource.Manifests() {
		for _, p := range mf.Permissions {
			if p.Code == "" || seen[p.Code] {
				continue
			}
			seen[p.Code] = true
			out = append(out, p)
		}
	}
	return out
}

// syncManifestPermissions 幂等写入全部权限码，并把不再声明的权限标记为 orphaned。
func (m *Module) syncManifestPermissions(ctx context.Context) error {
	perms := m.manifestPermissions()
	codes := make([]string, 0, len(perms))
	for _, p := range perms {
		codes = append(codes, p.Code)
		if err := m.sys.RegisterPermission(ctx, p.Code, p.Name); err != nil {
			return err
		}
	}
	return m.sys.MarkOrphanedPermissions(ctx, codes)
}

// Stop 无后台资源。
func (m *Module) Stop(context.Context) error { return nil }

// Meta 实现 httpapi.MetaSource。
func (m *Module) Meta(ctx context.Context, r *http.Request) (httpapi.MetaValues, error) {
	return m.sys.meta(ctx, r)
}

// MarkOrphanedPermissions 标记当前 Manifest 未声明的权限为 orphaned。
func (m *Module) MarkOrphanedPermissions(ctx context.Context, codes []string) error {
	return m.sys.MarkOrphanedPermissions(ctx, codes)
}

// RegisterPermission 幂等同步单个权限码。
func (m *Module) RegisterPermission(ctx context.Context, code, name string) error {
	return m.sys.RegisterPermission(ctx, code, name)
}

// IssueDesktopTicket 为最早创建的启用超级管理员签发一次性本机桌面登录票据。
func (m *Module) IssueDesktopTicket(ctx context.Context) (string, error) {
	return m.sys.IssueDesktopTicket(ctx)
}
