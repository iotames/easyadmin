package orders

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iotames/easyadmin"
	"github.com/iotames/easyadmin/infra/httpapi"
)

func TestNewRejectsDuplicateFileStore(t *testing.T) {
	if _, err := New(WithFileStore(stubStore{}), WithFileStore(stubStore{})); err == nil {
		t.Fatal("重复注入 FileStore 应报错")
	}
}

func TestManifestEntryConsistent(t *testing.T) {
	m, err := New()
	if err != nil {
		t.Fatal(err)
	}
	pages := m.Manifest().Pages
	if len(pages) != 1 || pages[0].ID != "orders" {
		t.Fatalf("Page ID 应为 orders: %+v", pages)
	}
}

func TestPingStoreContract(t *testing.T) {
	assertPing(t, nil, http.StatusServiceUnavailable, "未注入 store 应 503")
	assertPing(t, stubStore{}, http.StatusOK, "已注入 store 应 200")
}

func assertPing(t *testing.T, store FileStore, wantCode int, msg string) {
	t.Helper()
	var m *Module
	var err error
	if store == nil {
		m, err = New()
	} else {
		m, err = New(WithFileStore(store))
	}
	if err != nil {
		t.Fatal(err)
	}
	r := httpapi.NewRouter()
	if err := m.Register(easyadmin.NewRegistrar(r, httpapi.NewCatalog())); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	r.Mux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/orders/ping", nil))
	if rec.Code != wantCode {
		t.Fatalf("%s，实际 %d", msg, rec.Code)
	}
}

// stubStore 是 FileStore 最小假实现。
type stubStore struct{}

func (stubStore) Put(string, io.Reader) error { return nil }
