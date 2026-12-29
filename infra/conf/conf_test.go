package conf

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRegisterGroup(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	var demo string
	if err := mgr.RegisterGroup("database", 20, &demo, "EASYADMIN_TEST_GROUP", "x", "测试项"); err != nil {
		t.Fatal(err)
	}
	for _, item := range mgr.List() {
		if item.Key == "EASYADMIN_TEST_GROUP" {
			if item.Group != "database" || item.Order != 20 {
				t.Fatalf("unexpected meta: %+v", item)
			}
			return
		}
	}
	t.Fatal("registered item not found")
}

func TestSyncFilesWritesLateRegisteredConfig(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	var siteListen string
	t.Setenv("SITECREATOR_SITE_LISTEN", "0.0.0.0:19528")
	if err := mgr.Register(&siteListen, "SITECREATOR_SITE_LISTEN", "127.0.0.1:19528", "公开站点监听地址"); err != nil {
		t.Fatal(err)
	}
	if siteListen != "0.0.0.0:19528" {
		t.Fatalf("后注册配置应读取环境变量覆盖值，实际 %q", siteListen)
	}
	if err := mgr.SyncFiles(); err != nil {
		t.Fatal(err)
	}

	envBytes, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	envText := string(envBytes)
	if !strings.Contains(envText, `SITECREATOR_SITE_LISTEN = "127.0.0.1:19528"`) {
		t.Fatalf("生成的 .env 缺少后注册配置项或其默认值: %s", envText)
	}
	if strings.Contains(envText, "0.0.0.0:19528") {
		t.Fatalf("环境变量覆盖值不应写入 .env: %s", envText)
	}
	defBytes, err := os.ReadFile(defaultEnvFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(defBytes), `SITECREATOR_SITE_LISTEN = "127.0.0.1:19528"`) {
		t.Fatalf("default.env 缺少后注册配置项: %s", string(defBytes))
	}
}

func TestSyncFilesPreservesExistingConfig(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	initial := "EASYADMIN_LISTEN = \"0.0.0.0:19527\"\nSITECREATOR_SITE_LISTEN = \"0.0.0.0:19528\"\n"
	if err := os.WriteFile(envFile, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	var siteListen string
	if err := mgr.Register(&siteListen, "SITECREATOR_SITE_LISTEN", "127.0.0.1:19528", "公开站点监听地址"); err != nil {
		t.Fatal(err)
	}
	if siteListen != "0.0.0.0:19528" {
		t.Fatalf("已有 .env 配置应生效，实际 %q", siteListen)
	}
	if err := mgr.SyncFiles(); err != nil {
		t.Fatal(err)
	}
	envBytes, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	envText := string(envBytes)
	if !strings.Contains(envText, `SITECREATOR_SITE_LISTEN = "0.0.0.0:19528"`) {
		t.Fatalf("同步不应覆盖已有配置值: %s", envText)
	}
	if strings.Count(envText, "SITECREATOR_SITE_LISTEN =") != 1 {
		t.Fatalf("同步不应重复追加已有配置项: %s", envText)
	}
}

func TestSyncFilesDefaultSnapshotCoversAllRegisteredConfigs(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	var siteKey string
	if err := mgr.Register(&siteKey, "SITECREATOR_SITE_KEY", "demo", "站点项目标识"); err != nil {
		t.Fatal(err)
	}
	if err := mgr.SyncFiles(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(defaultEnvFile)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, item := range mgr.List() {
		if !strings.Contains(text, item.Key+" =") {
			t.Fatalf("default.env 缺少已注册配置项 %s: %s", item.Key, text)
		}
	}
	if _, ok := findItem(mgr.List(), "EASYADMIN_ADMIN"); ok {
		t.Fatal("死配置 EASYADMIN_ADMIN 不应再被注册")
	}
	if strings.Contains(text, "EASYADMIN_ADMIN =") {
		t.Fatalf("default.env 不应再生成 EASYADMIN_ADMIN: %s", text)
	}
}

func TestConfigFileOverridesWorkingEnv(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	if err := os.WriteFile(envFile, []byte("EASYADMIN_LISTEN = \"127.0.0.1:19527\"\nSITECREATOR_SITE_KEY = \"from-work-env\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(dir, "custom.env")
	if err := os.WriteFile(custom, []byte("EASYADMIN_LISTEN = \"127.0.0.1:19999\"\nSITECREATOR_SITE_KEY = \"from-custom\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr, err := defaultLoader([]string{"--config", custom})
	if err != nil {
		t.Fatal(err)
	}
	if got := mgr.Current().ListenAddr; got != "127.0.0.1:19999" {
		t.Fatalf("--config 文件应覆盖工作目录 .env，实际 %q", got)
	}
	var siteKey string
	if err := mgr.Register(&siteKey, "SITECREATOR_SITE_KEY", "demo", "站点项目标识"); err != nil {
		t.Fatal(err)
	}
	if siteKey != "from-custom" {
		t.Fatalf("后注册模块配置也应读取 --config 文件，实际 %q", siteKey)
	}
}

func TestDataDirDrivesDefaultRuntimePaths(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	runtimeDir := filepath.Join(dir, "runtime-data")
	t.Setenv("EASYADMIN_DATA_DIR", runtimeDir)
	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := mgr.Current()
	if want := filepath.ToSlash(filepath.Join(runtimeDir, "easyadmin.db")); cfg.DBDSN != want {
		t.Fatalf("默认 SQLite DSN 应跟随数据目录，want=%q got=%q", want, cfg.DBDSN)
	}
	if want := filepath.ToSlash(filepath.Join(runtimeDir, "logs", "easyadmin.log")); cfg.LogFile != want {
		t.Fatalf("默认日志路径应跟随数据目录，want=%q got=%q", want, cfg.LogFile)
	}

	customLog := filepath.Join(dir, "custom.log")
	t.Setenv("EASYADMIN_LOG_FILE", customLog)
	mgr, err = defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mgr.Current().LogFile; got != customLog {
		t.Fatalf("显式日志路径不应被数据目录覆盖，want=%q got=%q", customLog, got)
	}

	t.Setenv("EASYADMIN_LOG_MAX_SIZE", "7")
	mgr, err = defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mgr.Current().LogMaxSize; got != 7 {
		t.Fatalf("EASYADMIN_LOG_MAX_SIZE 未解析为整数 MB，want=7 got=%d", got)
	}
}

// TestBareBoolFlagSurvivesReload 覆盖两个回归点：
//  1. 裸开关 --EASYADMIN_LOG_TO_FILE 启动后为 true；
//  2. 热更重放命令行参数时保持 true（曾因按空串重放被翻成 false）；
//  3. StartWatcher 返回后立刻发生的配置修改必须被监听到（初始 mtime 曾在 goroutine 内抓取而漏掉）。
func TestBareBoolFlagSurvivesReload(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	mgr, err := defaultLoader([]string{"--EASYADMIN_LOG_TO_FILE"})
	if err != nil {
		t.Fatal(err)
	}
	if !mgr.Current().LogToFile {
		t.Fatal("裸开关启动后应为 true")
	}
	if err := mgr.StartWatcher(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = mgr.Shutdown(context.Background()) }()

	// StartWatcher 返回后立即修改 .env：这次修改必须触发一次重载。
	f, err := os.OpenFile(envFile, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\nEASYADMIN_LOG_LEVEL = \"debug\"\n"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.Current().LogLevel == "debug" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := mgr.Current().LogLevel; got != "debug" {
		t.Fatalf("热更未生效，LogLevel=%s", got)
	}
	if !mgr.Current().LogToFile {
		t.Fatal("热更重放命令行参数后裸开关被翻成 false")
	}
}

func findItem(items []ConfigItem, key string) (ConfigItem, bool) {
	for _, item := range items {
		if item.Key == key {
			return item, true
		}
	}
	return ConfigItem{}, false
}

func TestConfigSourceByLoadOrder(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	item, ok := findItem(mgr.List(), "EASYADMIN_LOG_LEVEL")
	if !ok || item.Source != "default" || item.HotReload != HotReloadRestart {
		t.Fatalf("默认真实来源/热更语义错误: %+v", item)
	}

	f, err := os.OpenFile(envFile, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\nEASYADMIN_LOG_LEVEL = \"debug\"\n"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := mgr.(*confManager).reloadFilesLocked(); err != nil {
		t.Fatal(err)
	}
	item, _ = findItem(mgr.List(), "EASYADMIN_LOG_LEVEL")
	if item.Source != "file" || item.Current != "debug" {
		t.Fatalf("文件来源判定错误: %+v", item)
	}

	t.Setenv("EASYADMIN_LOG_LEVEL", "warn")
	if err := mgr.(*confManager).reloadFilesLocked(); err != nil {
		t.Fatal(err)
	}
	item, _ = findItem(mgr.List(), "EASYADMIN_LOG_LEVEL")
	if item.Source != "environment" || item.Current != "warn" {
		t.Fatalf("环境变量来源判定错误: %+v", item)
	}

	mgrCLI, err := defaultLoader([]string{"--EASYADMIN_LOG_LEVEL=error"})
	if err != nil {
		t.Fatal(err)
	}
	item, _ = findItem(mgrCLI.List(), "EASYADMIN_LOG_LEVEL")
	if item.Source != "command_line" || item.Current != "error" {
		t.Fatalf("命令行来源判定错误: %+v", item)
	}
}

func TestConfigSecretMaskedAndMetaValidated(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(old) }()

	t.Setenv("EASYADMIN_DB_DSN", "sqlite:secret.db")
	mgr, err := defaultLoader([]string{})
	if err != nil {
		t.Fatal(err)
	}
	item, ok := findItem(mgr.List(), "EASYADMIN_DB_DSN")
	if !ok || !item.Secret || item.Current != "" || !item.Configured {
		t.Fatalf("敏感项遮蔽错误: %+v", item)
	}
	if strings.Contains(item.Current, "secret") || item.Writable {
		t.Fatalf("敏感项不应回显值或可写: %+v", item)
	}
	if err := mgr.RegisterWith(new(string), "EASYADMIN_BAD_HOT", "", "坏项", Meta{HotReload: "soon"}); err == nil {
		t.Fatal("非法热更语义应失败")
	}
}
