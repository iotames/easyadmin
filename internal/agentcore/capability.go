package agentcore

import "fmt"

// Capability 是公开能力目录条目：只登记稳定公开入口，不枚举内部函数。
type Capability struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Import      string `json:"import"`
	Description string `json:"description"`
	Boundary    string `json:"boundary"`
}

// capabilityCatalog 是唯一能力登记点；新增条目必须同步守护测试。
var capabilityCatalog = []Capability{
	{"app.facade", "装配", "github.com/iotames/easyadmin", "业务项目公共组合根门面（New/Use/UseFactory/WithWebAssets/Run）", "只在组合根显式装配"},
	{"kernel.module", "Kernel", "github.com/iotames/easyadmin/kernel/module", "模块契约：Manifest/Declare/Register 与页面、权限元数据", "不 import infra"},
	{"infra.conf", "基础设施", "github.com/iotames/easyadmin/infra/conf", "启动配置加载与注册", "业务代码不得 os.Getenv"},
	{"infra.db", "基础设施", "github.com/iotames/easyadmin/infra/db", "数据源/SQL/事务", "SQL-first，不引 ORM"},
	{"infra.logx", "基础设施", "github.com/iotames/easyadmin/infra/logx", "结构化应用日志", "不使用 fmt.Println 打日志"},
	{"infra.apperror", "基础设施", "github.com/iotames/easyadmin/infra/apperror", "业务错误：稳定 Code 与可读 Message", "内部 Cause 只进日志"},
	{"infra.httpapi", "基础设施", "github.com/iotames/easyadmin/infra/httpapi", "HTTP 路由/中间件/统一响应", "API 前缀统一 /api/"},
	{"infra.auth", "基础设施", "github.com/iotames/easyadmin/infra/auth", "登录/会话/授权", "不自建平行会话"},
	{"infra.audit", "基础设施", "github.com/iotames/easyadmin/infra/audit", "关键操作审计", "与应用日志分离"},
	{"infra.tasks", "基础设施", "github.com/iotames/easyadmin/infra/tasks", "长任务中心", "不建第二套任务状态库"},
	{"infra.scheduler", "基础设施", "github.com/iotames/easyadmin/infra/scheduler", "周期调度", "只到期判断与提交任务"},
	{"infra.storage", "基础设施", "github.com/iotames/easyadmin/infra/storage", "本地文件存储", "经统一门面访问"},
	{"infra.credential", "基础设施", "github.com/iotames/easyadmin/infra/credential", "凭据加密存取", "敏感值不进日志"},
	{"webui.core", "WebUI", "github.com/iotames/easyadmin/webui", "前端内核与双模式资源交付", "原生 ESM，零构建"},
}

// Capabilities 返回能力目录副本。
func Capabilities() []Capability {
	out := make([]Capability, len(capabilityCatalog))
	copy(out, capabilityCatalog)
	return out
}

// FindCapability 按 ID 查询能力条目；未找到返回错误。
func FindCapability(id string) (Capability, error) {
	for _, c := range capabilityCatalog {
		if c.ID == id {
			return c, nil
		}
	}
	return Capability{}, fmt.Errorf("能力 %q 未登记", id)
}
