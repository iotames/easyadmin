package agentcore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func businessSnapshot(t *testing.T, require string) *Snapshot {
	t.Helper()
	dir := t.TempDir()
	line := ""
	if require != "" {
		line = "\nrequire github.com/iotames/easyadmin " + require + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/shop\ngo 1.26\n"+line), 0o644); err != nil {
		t.Fatal(err)
	}
	snap, err := Inspect(dir)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// TestUpgradeImpactVerdicts 校验可升级/无操作/降级/非业务四类结论。
func TestUpgradeImpactVerdicts(t *testing.T) {
	cases := []struct {
		require, target, verdict string
	}{
		{"v0.6.0", "v0.7.0", "upgrade-ready"},
		{"v0.6.0", "v0.6.0", "no-op"},
		{"v0.6.0", "v0.5.0", "blocked-downgrade"},
		{"v0.6.0", "v1.0.0", "upgrade-ready"},
	}
	for _, c := range cases {
		rep := AnalyzeUpgrade(businessSnapshot(t, c.require), c.target)
		if rep.Verdict != c.verdict {
			t.Fatalf("require=%s target=%s 应为 %s，实际 %s", c.require, c.target, c.verdict, rep.Verdict)
		}
	}
	rep := AnalyzeUpgrade(businessSnapshot(t, ""), "v1.0.0")
	if rep.Verdict != "not-applicable" {
		t.Fatalf("非业务项目应为 not-applicable，实际 %s", rep.Verdict)
	}
}

// TestUpgradeImpactReplaceWarning 校验 replace 来源提示人工处理。
func TestUpgradeImpactReplaceWarning(t *testing.T) {
	dir := t.TempDir()
	goMod := "module example.com/shop\ngo 1.26\n\nrequire github.com/iotames/easyadmin v0.6.0\n\nreplace github.com/iotames/easyadmin => ../../easyadmin\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	snap, err := Inspect(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep := AnalyzeUpgrade(snap, "v1.0.0")
	if rep.Source != SourceReplace {
		t.Fatalf("应识别 replace 来源: %+v", snap.EasyAdmin)
	}
	found := false
	for _, a := range rep.Advisories {
		if strings.Contains(a, "replace") {
			found = true
		}
	}
	if !found {
		t.Fatal("缺少 replace 提示")
	}
}
