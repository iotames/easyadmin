package agentcore

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// ContractDoc 是一份正式契约文档的定位；核心只做定位与片段获取，不解析 Markdown。
type ContractDoc struct {
	Topic       string `json:"topic"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

// contractDocs 是唯一契约定位登记点；路径相对框架仓库根。
var contractDocs = map[string]ContractDoc{
	"api":        {"api", "docs/API.md", "API 契约：路径、请求/响应结构、错误码"},
	"data":       {"data", "docs/DATA_DICT.md", "数据字典：表、字段、枚举"},
	"config":     {"config", "docs/CONFIGURATION_DESIGN.md", "配置注册制与热更语义"},
	"modules":    {"modules", "docs/COMPONENTS.md", "组件与模块职责"},
	"frontend":   {"frontend", "docs/FRONTEND.md", "WebUI 契约与统一入口"},
	"logging":    {"logging", "docs/LOGGING_DESIGN.md", "日志与审计语义"},
	"workflow":   {"workflow", "docs/plan/README.md", "工程任务工作流宪法"},
	"upgrade":    {"upgrade", "docs/UPGRADE.md", "升级与兼容"},
	"compatible": {"compatible", "docs/COMPATIBILITY.md", "公开兼容契约"},
}

// ContractTopics 返回全部已登记主题（按字母序）。
func ContractTopics() []string {
	topics := make([]string, 0, len(contractDocs))
	for t := range contractDocs {
		topics = append(topics, t)
	}
	sort.Strings(topics)
	return topics
}

// GetContract 返回契约文档定位；root 用于校验文档真实存在。
func GetContract(root, topic string) (ContractDoc, error) {
	doc, ok := contractDocs[topic]
	if !ok {
		return ContractDoc{}, fmt.Errorf("契约主题 %q 未登记，可用: %v", topic, ContractTopics())
	}
	full := filepath.Join(root, doc.Path)
	if _, err := os.Stat(full); err != nil {
		return ContractDoc{}, fmt.Errorf("契约文档缺失 %s: %w", doc.Path, err)
	}
	return doc, nil
}
