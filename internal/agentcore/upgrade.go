package agentcore

import (
	"fmt"
	"strconv"
	"strings"
)

// UpgradeImpact 是只读升级影响报告；不写业务源码与数据库。
type UpgradeImpact struct {
	Schema         int      `json:"schema"`
	Kind           string   `json:"kind"`
	CurrentVersion string   `json:"current_version,omitempty"`
	TargetVersion  string   `json:"target_version,omitempty"`
	Source         string   `json:"source,omitempty"`
	Verdict        string   `json:"verdict"`
	Advisories     []string `json:"advisories"`
	ManualChecks   []string `json:"manual_checks"`
}

// AnalyzeUpgrade 汇总当前依赖状态与目标版本的只读影响分析。
func AnalyzeUpgrade(snap *Snapshot, target string) *UpgradeImpact {
	rep := &UpgradeImpact{Schema: SchemaVersion, Kind: snap.Kind, TargetVersion: target, ManualChecks: []string{
		"对照目标版本 CHANGELOG 逐条核对 API/配置/数据结构变更",
		"升级前备份业务数据并演练回滚",
		"运行项目内 go build ./... 与 go test ./...",
	}}
	if snap.Kind != KindBusiness {
		rep.Verdict = "not-applicable"
		rep.Advisories = append(rep.Advisories, "当前不是业务消费项目，无 EasyAdmin 依赖版本可升级")
		return rep
	}
	rep.CurrentVersion = snap.EasyAdmin.Required
	rep.Source = snap.EasyAdmin.Source
	if snap.EasyAdmin.Source == SourceReplace {
		rep.Advisories = append(rep.Advisories, "go.mod 使用 replace 指向本地源码，版本前移不生效；升级前先移除 replace")
	}
	cur, curOK := parseSemver(snap.EasyAdmin.Required)
	tgt, tgtOK := parseSemver(target)
	if !curOK || !tgtOK {
		rep.Verdict = "needs-review"
		rep.Advisories = append(rep.Advisories, "版本号无法解析为三段语义版本，需要人工核对")
		return rep
	}
	switch compareSemver(cur, tgt) {
	case 0:
		rep.Verdict = "no-op"
		rep.Advisories = append(rep.Advisories, "当前版本与目标版本一致，无需升级")
	case 1:
		rep.Verdict = "blocked-downgrade"
		rep.Advisories = append(rep.Advisories, fmt.Sprintf("目标 %s 低于当前 %s，禁止降级", target, snap.EasyAdmin.Required))
	default:
		rep.Verdict = "upgrade-ready"
		rep.Advisories = append(rep.Advisories, "框架公开契约向下兼容（只增不改）；跨多个版本升级时逐版本演练")
	}
	return rep
}

// parseSemver 解析 v 前缀三段版本；无法解析返回 nil。
func parseSemver(v string) ([3]int, bool) {
	v = strings.TrimPrefix(v, "v")
	parts := strings.Split(v, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		if p == "" {
			return [3]int{}, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

func compareSemver(a, b [3]int) int {
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			if a[i] > b[i] {
				return 1
			}
			return -1
		}
	}
	return 0
}
