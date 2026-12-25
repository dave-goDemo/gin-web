// Package global 是全局状态容器包：这里只声明包级变量，不做任何初始化。
// 真正的赋值集中在 main.go 的 init() 中，按「配置 → 日志 → DB → 校验器 → Tracer」顺序完成；
// 其他包 import 后通过 global.Xxx 访问同一份实例，免去层层传参。
package global

import "gorm.io/gorm"

// var (...) 是包级变量声明块：变量属于包而不是某个函数，
// 程序启动时即存在、生命周期贯穿整个进程，且全进程只有一份（所有包共享）。
var (
	// DBEngine 全局 GORM 数据库引擎，是业务代码操作数据库的统一入口。
	//
	// 关于 * 号：类型前的 * 表示「指针类型」，即 *gorm.DB 存的是 gorm.DB 对象的内存地址，
	// 而不是对象本身。未赋值时它的零值是 nil（空指针），此时调用方法会 panic，
	// 所以只能在 main.go 的 setupDBEngine() 执行成功之后使用。
	// 注意区分：*T 出现在类型位置是指针类型，*p 出现在表达式位置是解引用，&x 是取地址。
	//
	// 为什么用指针：
	// 1. model.NewDBEngine() / gorm.Open() 返回的就是 *gorm.DB，直接接住即可；
	// 2. gorm.DB 内部持有数据库连接池、锁等不可复制的状态，按值传递会复制出错误的副本；
	// 3. 全程序共享一个指针，所有 DAO 复用同一个连接池，不会重复建连。
	DBEngine *gorm.DB
)
