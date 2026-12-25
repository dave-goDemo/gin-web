package global

import "github.com/opentracing/opentracing-go"

// var (...) 是包级变量声明块：全进程只有一份，由 main.go 的 setupTracer() 赋值。
var (
	// Tracer 全局链路追踪器，供中间件创建 span、上报 Jaeger 使用。
	//
	// 关于 * 号：这里特意「没有 *」，因为 opentracing.Tracer 是接口（interface）类型，
	// 不是结构体。接口变量内部自己就保存了「动态类型 + 指向具体实现的指针」，
	// 属于引用语义，不需要也不能再加 *（写成 *opentracing.Tracer 就变成「指向接口的指针」，
	// 既多余又无法直接满足 opentracing.Tracer 接口）。
	// 对比：DBEngine *gorm.DB、Logger *logger.Logger 是具体结构体类型，所以需要 * 来共享实例。
	//
	// 为什么用全局接口变量：
	// tracer.NewJaegerTracer() 返回的就是 opentracing.Tracer 接口，直接赋值即可；
	// 保存为接口而非具体 Jaeger 类型，未来换成其他 OpenTracing 实现时无需改动使用方；
	// 未初始化时接口零值为 nil，调用其方法会 panic，必须在 setupTracer() 之后使用。
	Tracer opentracing.Tracer
)
