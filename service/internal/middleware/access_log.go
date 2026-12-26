package middleware

import (
	"bytes"
	"time"

	"gin-web.github.com/global"
	"gin-web.github.com/pkg/logger"
	"github.com/gin-gonic/gin"
)

// AccessLogWriter 是 gin.ResponseWriter 的装饰者（包装器）：
// 在不改变原有响应行为的前提下，额外把响应体复制一份到内存 buffer，供访问日志记录。
// 因为 gin.Context.Writer 的类型就是 gin.ResponseWriter，只有实现该接口才能替换 c.Writer。
type AccessLogWriter struct {
	// 匿名嵌入接口：自动"继承" Header()、WriteHeader()、Status()、Size() 等全部方法，
	// 只需重写 Write 一个方法即可满足 gin.ResponseWriter 接口；
	// 状态码等状态仍由被包装的底层 writer 维护，不必自己重复实现。
	gin.ResponseWriter
	// body 保存响应体副本；用指针是为了即使拷贝 AccessLogWriter 结构体，也仍共享同一块缓冲。
	body *bytes.Buffer
}

// Write 拦截每一次响应写出：先把数据写入内存副本，再原样转交给底层 ResponseWriter 发给客户端。
// 用值接收者即可满足接口：结构体里只有接口和指针两个引用型字段，拷贝成本低，
// 且两者都指向同一底层对象，写入仍会落到同一个 buffer 和同一个真实 writer 上。
// 必须同时写两处：只写 buffer 客户端就收不到响应；只写底层 writer 日志就拿不到响应体。
func (w AccessLogWriter) Write(b []byte) (int, error) {
	if n, err := w.body.Write(b); err != nil {
		return n, err
	}
	return w.ResponseWriter.Write(b)
}

// AccessLog 返回访问日志中间件，采用工厂函数形式以符合 gin 的 r.Use(gin.HandlerFunc) 签名。
// 挂载位置见 routers.NewRouter()：仅 release 模式启用，debug 模式改用 gin.Logger() 输出到控制台；
// 且它排在中间件链最前面，才能覆盖其后所有中间件和业务 handler 产生的响应。
//
// 使用注意：每个请求都会把完整响应体缓存在内存里，大文件下载（如 /static、/upload/file）
// 会带来额外内存开销；表单、响应体中的敏感字段也可能被明文写入日志，生产环境需按需脱敏。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 每个请求都新建独立的 AccessLogWriter 并替换 c.Writer：
		// 必须在请求内部创建（不能放到闭包外面复用），否则并发请求会共享同一个 buffer 导致日志串内容。
		// 替换后，后续 c.JSON / c.String 等写入都会经过它，被顺带复制一份。
		bodyWriter := &AccessLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = bodyWriter

		// c.Next() 执行后续中间件和最终业务 handler，是 gin 链式处理的关键；
		// 等它返回后再打日志，才能拿到最终状态码和完整响应体（包括 Recovery 捕获 panic 后写入的 500）。
		beginTime := time.Now()
		c.Next()

		endTime := time.Now()

		// 用结构化字段记录请求/响应内容，最终由 logger.JSONFormat 序列化为 JSON 的独立字段，便于按字段检索。
		// 响应体必须从 bodyWriter.body 取：原始响应已经写进 socket，无法再从 c.Writer 读回来。
		fields := logger.Fields{
			"request":  c.Request.PostForm.Encode(), // 表单请求体（URL 编码的 key=value）；仅对表单有效，JSON body 不会记录
			"response": bodyWriter.body.String(),    // 上面缓存下来的响应体副本
		}

		// 两个字符串常量相加会在编译期合并成一个常量，拆成两行只是为了方便换行阅读。
		// 注意：beginTime / endTime 是 time.Time，用 %d 格式化会得到 %!d(time.Time=...)，
		// 若要输出时间戳应传 beginTime.Unix() / UnixNano()，或把格式符改成 %v。
		s := "access_log: method: %s, status_code: %d, " + "begin_time: %d, end_time: %d"
		// WithFields 内部通过 clone() 返回新 Logger，不会污染 global.Logger，避免并发请求之间字段串扰；
		// 传入 c（*gin.Context 实现了 context.Context），Infof 内部的 WithTrace() 会自动取
		// Tracing 中间件写入的 trace_id / span_id 注入日志，实现访问日志与链路追踪关联。
		// 状态码直接取 bodyWriter.Status()，由嵌入的 gin.ResponseWriter 维护，无需自己记录。
		global.Logger.WithFields(fields).Infof(c, s, c.Request.Method, bodyWriter.Status(), beginTime, endTime)
	}
}
