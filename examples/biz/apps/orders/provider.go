// 消费方定义的最小 Provider 契约：orders 只关心"能存文件"这一件事，
// 不引入框架 storage 的完整面；实现方在 providers/ 独立包提供。
package orders

import "io"

// FileStore 是 orders 模块消费的存储窄接口。
type FileStore interface {
	// Put 写入一个文件；name 为业务侧相对路径。
	Put(name string, r io.Reader) error
}
