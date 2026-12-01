// Package orders 是业务示例模块：演示公开门面装配、Provider 窄接口与页面接入。
package orders

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/iotames/easyadmin/kernel/module"
)

// Module 是订单示例模块。
type Module struct {
	store FileStore
}

// Option 调整模块可选依赖。
type Option func(*Module) error

// WithFileStore 注入消费方存储 Provider；重复注入视为装配错误。
func WithFileStore(s FileStore) Option {
	return func(m *Module) error {
		if m.store != nil {
			return errors.New("orders: FileStore 重复注入")
		}
		m.store = s
		return nil
	}
}

// New 创建订单模块；装配错误在组合根显式失败，不静默降级。
func New(opts ...Option) (*Module, error) {
	m := &Module{}
	for _, opt := range opts {
		if err := opt(m); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// Manifest 声明页面与权限；Page ID 与 webui/pages.js 入口一一对应。
func (*Module) Manifest() module.Manifest {
	return module.Manifest{
		ID:          "orders",
		Version:     "0.1.0",
		Description: "订单业务示例",
		Pages: []module.PageMeta{
			{ID: "orders", Title: "订单", Path: "/orders", Order: 5},
		},
		Permissions: []module.PermissionMeta{
			{Code: "orders.read", Name: "查看订单"},
		},
	}
}

// Declare 无业务配置项。
func (*Module) Declare(module.ConfigRegistrar) error { return nil }

// Register 登记路由；store 缺失时接口显式失败，不伪造成功。
func (m *Module) Register(reg module.Registrar) error {
	return reg.Handle("/api/orders/ping", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if m.store == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"ok":false,"error":{"code":"ORDERS.STORE_MISSING","message":"FileStore 未注入"}}`))
			return
		}
		_, _ = fmt.Fprintf(w, `{"ok":true,"data":{"module":"orders"}}`)
	}))
}
