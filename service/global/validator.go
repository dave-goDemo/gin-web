package global

import "gin-web.github.com/pkg/validator"

// var (...) 是包级变量声明块：全进程只有一份，由 main.go 的 setupValidator() 赋值。
var (
	// Validator 全局自定义参数校验器，实现了 gin 的 binding.StructValidator 接口。
	//
	// 关于 * 号：*validator.CustomValidator 表示「指向 CustomValidator 结构体的指针」，
	// 变量里存的是地址而不是结构体副本；未赋值时为 nil，直接调用方法会 panic。
	//
	// 为什么用指针：
	// 1. validator.NewCustomValidator() 返回的就是 *CustomValidator（即 &CustomValidator{}）；
	// 2. CustomValidator 内部持有 lazyinit 的 validator 实例，属于带状态的对象，
	//    用指针才能原地懒初始化，如果按值复制，初始化结果不会反映到共享实例上；
	// 3. main.go 会执行 binding.Validator = global.Validator，把同一个指针交给 gin，
	//    使所有 binding:"..." 标签共用这一份校验器，避免重复创建校验引擎。
	Validator *validator.CustomValidator
)
