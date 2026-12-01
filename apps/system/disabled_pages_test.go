package system

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/iotames/easyadmin/infra/db"
	"github.com/iotames/easyadmin/infra/httpapi"
)

func newTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open("sqlite", filepath.Join(t.TempDir(), "sys.db"), CoreSource())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func TestDisabledPagesFilteredFromManifest(t *testing.T) {
	d := newTestDB(t)
	m, err := New(d, httpapi.NewCatalog(), WithDisabledPages("system.audit", "system.files"))
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, p := range m.Manifest().Pages {
		ids[p.ID] = true
	}
	if ids["system.audit"] || ids["system.files"] {
		t.Fatal("禁用页面不应出现在 Manifest")
	}
	if !ids["system.users"] || !ids["profile"] {
		t.Fatal("未禁用页面被误删")
	}
}

func TestDisabledPagesUnknownIDRejected(t *testing.T) {
	d := newTestDB(t)
	if _, err := New(d, httpapi.NewCatalog(), WithDisabledPages("nope")); err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("未知 Page ID 应报错，实际 %v", err)
	}
}
