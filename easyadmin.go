// Package easyadmin 是业务项目的公共装配门面。
//
// 业务 cmd 只 import 本包与自己的模块，不复制框架私有适配器：
//
//	app := easyadmin.New()
//	app.Use(bizmod.New()).WithWebAssets(projectweb.Assets)
//	app.Run(ctx)
//
// 门面只做装配，不承载业务规则；kernel 不反向依赖本包。
package easyadmin

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/iotames/easyadmin/apps/console"
	"github.com/iotames/easyadmin/apps/system"
	"github.com/iotames/easyadmin/infra/conf"
	"github.com/iotames/easyadmin/infra/db"
	"github.com/iotames/easyadmin/infra/httpapi"
	"github.com/iotames/easyadmin/infra/logx"
	"github.com/iotames/easyadmin/infra/scheduler"
	"github.com/iotames/easyadmin/infra/storage"
	"github.com/iotames/easyadmin/infra/tasks"
	kernelapp "github.com/iotames/easyadmin/kernel/app"
	"github.com/iotames/easyadmin/kernel/module"
	"github.com/iotames/easyadmin/webui"
)

// Version 是框架与 CLI 的版本标识；CLI 与模板绑定同一版本。
// 发布时用 -ldflags "-X github.com/iotames/easyadmin.Version=v1.0.0" 注入；
// 未注入时保留开发占位值。
var Version = "dev-unversioned"

// App 是单次装配的句柄：收集业务扩展，Run 时完成全部默认装配。
type App struct {
	modules       []module.Module
	factories     []ModuleFactory
	assets        fs.FS
	systemOptions []system.Option
	ready         func(ctx context.Context, info ReadyInfo)
}

// ReadyInfo 描述 HTTP 服务已开始监听后的本机接入信息。
type ReadyInfo struct {
	// BaseURL 是本机可达的管理后台根地址，监听 0.0.0.0/:: 时已替换为 127.0.0.1。
	BaseURL string
	// DesktopTicket 为最早创建的启用超级管理员签发一次性本机登录票据；无可用超管时返回错误。
	DesktopTicket func(ctx context.Context) (string, error)
}

// RuntimeDeps 是框架托管资源的类型化集合；实例由唯一组合根创建并持有，
// 业务模块只能通过 ModuleFactory 接收窄接口，不得重复打开同类资源。
type RuntimeDeps struct {
	DB        *db.DB
	Logger    *logx.Logger
	Storage   *storage.Local
	Tasks     *tasks.PersistedCenter
	Scheduler *scheduler.Scheduler
}

// ModuleFactory 是显式模块工厂：组合根创建框架托管资源后调用，
// 工厂用类型化依赖构造业务模块；禁止字符串键查询或全局单例。
type ModuleFactory func(deps RuntimeDeps) (module.Module, error)

// registrar 把 kernel 的模块登记契约桥接到 httpapi 的路由与元信息目录。
// 桥接必须留在能同时看见 kernel 与 infra 的根包：架构守卫禁止 infra 依赖 kernel。
type registrar struct {
	router  *httpapi.Router
	catalog *httpapi.Catalog
}

// NewRegistrar 返回实现 module.Registrar 的桥接器，供自定义组合根装配。
func NewRegistrar(router *httpapi.Router, catalog *httpapi.Catalog) module.Registrar {
	return registrar{router: router, catalog: catalog}
}

func (r registrar) Handle(pattern string, h http.Handler) error {
	return r.router.Handle(pattern, h)
}

func (r registrar) RegisterPage(p module.PageMeta) error {
	return r.catalog.AddPage(httpapi.Page{
		ID: p.ID, Title: p.Title, Path: p.Path, Menu: p.Menu, Order: p.Order, Perm: p.Perm,
	})
}

func (r registrar) RegisterPermission(p module.PermissionMeta) error {
	return r.catalog.AddPermission(httpapi.Permission{Code: p.Code, Name: p.Name})
}

// New 创建装配句柄；不加载配置、不打开数据库、不启动 goroutine。
func New() *App { return &App{} }

// Use 显式登记业务模块；模块 ID 重复由 kernel 装配期校验。
func (a *App) Use(mods ...module.Module) *App {
	a.modules = append(a.modules, mods...)
	return a
}

// UseFactory 登记模块工厂；Run 时以框架托管资源构造模块实例。
func (a *App) UseFactory(factories ...ModuleFactory) *App {
	a.factories = append(a.factories, factories...)
	return a
}

// WithWebAssets 挂载业务 /assets/app/ 资源（含 webui/pages.js）。
func (a *App) WithWebAssets(assets fs.FS) *App {
	a.assets = assets
	return a
}

// DisableSystemPages 禁用指定内置系统页面；Page ID 全集见 apps/system pageDefs。
func (a *App) DisableSystemPages(ids ...string) *App {
	a.systemOptions = append(a.systemOptions, system.WithDisabledPages(ids...))
	return a
}

// WithReady 登记监听就绪回调：net.Listen 成功且 HTTP 服务开始接受请求后调用一次。
// 回调在独立 goroutine 中执行，不得阻塞服务主循环；监听失败不会触发。
func (a *App) WithReady(fn func(ctx context.Context, info ReadyInfo)) *App {
	a.ready = fn
	return a
}

// Run 完成配置加载、数据库打开、模块登记、HTTP 监听与优雅停机。
// 命令行参数取 os.Args[1:]（conf 支持 --listen、--data-dir 等）。
func (a *App) Run(ctx context.Context) error {
	return a.RunArgs(ctx, os.Args[1:])
}

// RunArgs 与 Run 相同，但显式给定配置参数，供 CLI 子命令分发调用。
func (a *App) RunArgs(ctx context.Context, args []string) error {
	return run(args, ctx, a)
}

// confRegistrar 把 kernel 的配置声明契约桥接到 conf.Manager。
type confRegistrar struct{ manager conf.Manager }

func (c confRegistrar) Register(pval any, name, defval, title string, meta module.ConfigMeta, usage ...string) error {
	return c.manager.RegisterWith(pval, name, defval, title, conf.Meta{
		Group: meta.Group, Order: meta.Order, Secret: meta.Secret, HotReload: meta.HotReload,
	}, usage...)
}

// BuiltinModules 返回内置模块清单；测试与组合根共用同一来源，避免双份清单漂移。
func BuiltinModules(sysModule *system.Module) []module.Module {
	return []module.Module{console.New(), sysModule}
}

func sqliteDSN(cfg *conf.Config) (string, error) {
	dsn := cfg.DBDSN
	if dsn == "" {
		return "", errors.New("EASYADMIN_DB_DSN 为空")
	}
	path := dsn
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", fmt.Errorf("创建数据目录 %s: %w", dir, err)
		}
	}
	if strings.Contains(dsn, "?") {
		return dsn + "&_pragma=foreign_keys(1)", nil
	}
	return dsn + "?_pragma=foreign_keys(1)", nil
}

// run 是装配主链：加载配置 → 打开数据库 → 装配运营设施 → 登记模块 → 服务与停机。
func run(args []string, parent context.Context, app *App) (runErr error) {
	manager, err := conf.Load(args)
	if err != nil {
		return fmt.Errorf("加载配置: %w", err)
	}
	cfg := manager.Current()
	logger, err := logx.NewWithConfig(logx.Config{
		Level:     cfg.LogLevel,
		ToFile:    cfg.LogToFile,
		File:      cfg.LogFile,
		MaxSizeMB: cfg.LogMaxSize,
	})
	if err != nil {
		return fmt.Errorf("初始化日志: %w", err)
	}
	defer func() { runErr = errors.Join(runErr, logger.Close()) }()

	dsn := cfg.DBDSN
	if cfg.DBDriver == "sqlite" {
		dsn, err = sqliteDSN(cfg)
		if err != nil {
			return fmt.Errorf("初始化 SQLite DSN: %w", err)
		}
	}
	database, err := db.Open(cfg.DBDriver, dsn, system.CoreSource())
	if err != nil {
		return fmt.Errorf("打开数据库: %w", err)
	}
	defer database.Close()
	if err := system.EnsureSchema(database); err != nil {
		return fmt.Errorf("同步核心结构: %w", err)
	}

	router := httpapi.NewRouter()
	catalog := httpapi.NewCatalog()
	taskRegistry := tasks.NewHandlerRegistry()
	taskCenter := tasks.New(time.Now().Unix())
	persisted := tasks.NewPersistedCenter(taskCenter, tasks.NewSQLStore(database), taskRegistry)
	fileStore, err := storage.NewLocal(filepath.Join(cfg.DataDir, "files"), 100<<20)
	if err != nil {
		return fmt.Errorf("初始化文件存储: %w", err)
	}
	sched, err := scheduler.New(scheduler.Deps{
		Store:    scheduler.NewSQLStore(database, func(string) (string, bool) { return "", false }),
		Tasks:    taskCenter,
		Config:   func(string) (string, bool) { return "", false },
		Location: time.Local,
	})
	if err != nil {
		return fmt.Errorf("装配调度器: %w", err)
	}
	sysModule, err := system.New(database, catalog, append([]system.Option{
		system.WithConfig(manager),
		system.WithFileStorage(fileStore),
		system.WithTasks(persisted, taskRegistry),
	}, app.systemOptions...)...)
	if err != nil {
		return fmt.Errorf("装配系统模块: %w", err)
	}
	deps := RuntimeDeps{
		DB:        database,
		Logger:    logger,
		Storage:   fileStore,
		Tasks:     persisted,
		Scheduler: sched,
	}
	factoryModules := make([]module.Module, 0, len(app.factories))
	for i, factory := range app.factories {
		mod, err := factory(deps)
		if err != nil {
			return fmt.Errorf("模块工厂 %d 装配失败: %w", i, err)
		}
		if mod == nil {
			return fmt.Errorf("模块工厂 %d 返回空模块", i)
		}
		factoryModules = append(factoryModules, mod)
	}
	modules := append(BuiltinModules(sysModule), append(app.modules, factoryModules...)...)

	runtime, err := kernelapp.New(kernelapp.Options{Name: "easyadmin", Version: Version, Modules: modules})
	if err != nil {
		return fmt.Errorf("装配应用: %w", err)
	}
	sysModule.SetManifestSource(runtime)
	declareReg := confRegistrar{manager: manager}
	if err := runtime.Declare(declareReg); err != nil {
		return fmt.Errorf("声明模块配置: %w", err)
	}
	if err := manager.SyncFiles(); err != nil {
		return fmt.Errorf("同步配置文件: %w", err)
	}
	if err := runtime.Register(NewRegistrar(router, catalog)); err != nil {
		return fmt.Errorf("登记模块资源: %w", err)
	}
	// Built-in and business module factories have now registered their task handlers.
	// Seal the catalog before recovery and request handling begin.
	persisted.FreezeHandlers()
	if err := persisted.RecoverInterrupted(context.Background()); err != nil {
		return fmt.Errorf("任务恢复收口: %w", err)
	}

	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("监听 %s: %w", cfg.ListenAddr, err)
	}

	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runtime.Start(ctx); err != nil {
		_ = listener.Close()
		return fmt.Errorf("启动应用: %w", err)
	}
	if err := sched.Start(ctx); err != nil {
		return errors.Join(
			fmt.Errorf("启动调度器: %w", err),
			listener.Close(),
			runtime.Stop(context.Background()),
		)
	}
	server := &http.Server{
		Handler: httpapi.NewHandler(httpapi.HandlerOptions{
			Info:      httpapi.AppInfo{Name: runtime.Name(), Version: runtime.Version()},
			Readiness: runtime,
			Assets:    webui.FS(),
			AppAssets: app.assets,
			Logger:    logger,
			Router:    router,
			Catalog:   catalog,
			Features:  map[string]bool{"auth": true},
			Meta:      sysModule,
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		logger.Info("EasyAdmin 已启动，浏览器访问该地址进入管理后台；首次使用将引导创建管理员账号", "addr", "http://"+listener.Addr().String())
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()
	if app.ready != nil {
		info := ReadyInfo{
			BaseURL:       localBaseURL(listener.Addr()),
			DesktopTicket: sysModule.IssueDesktopTicket,
		}
		go app.ready(ctx, info)
	}

	select {
	case <-ctx.Done():
		logger.Info("收到退出信号，开始优雅停机")
	case runErr = <-serveErr:
		logger.Error("HTTP 服务异常退出", "err", runErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	shutdownErr := errors.Join(runErr, server.Shutdown(shutdownCtx), runtime.Stop(shutdownCtx))
	sched.Stop()
	return shutdownErr
}

// localBaseURL 由监听地址还原本机可访问的管理后台根地址。
func localBaseURL(addr net.Addr) string {
	host, port := "127.0.0.1", ""
	switch a := addr.(type) {
	case *net.TCPAddr:
		if a.IP != nil && !a.IP.IsUnspecified() {
			host = a.IP.String()
		}
		port = strconv.Itoa(a.Port)
	default:
		if h, p, err := net.SplitHostPort(addr.String()); err == nil {
			if ip := net.ParseIP(h); ip != nil && !ip.IsUnspecified() {
				host = h
			}
			port = p
		}
	}
	return "http://" + net.JoinHostPort(host, port)
}
