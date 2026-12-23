package main // 声明本包为可执行程序入口包

import (
	"context"   // 优雅关闭时创建带超时的 Context
	_ "expvar"  // 空白导入：仅注册 /debug/vars 运行时监控端点
	"flag"      // 解析命令行参数
	"log"       // 标准库日志：输出到控制台，不写入项目日志文件
	"net/http"  // HTTP 服务器及相关类型
	"os"        // 操作系统交互
	"os/signal" // 接收系统退出信号
	"strings"   // 字符串处理：按逗号拆分配置路径
	"syscall"   // 系统信号常量 SIGINT / SIGTERM
	"time"      // 时间：设置关闭超时

	"gin-web.github.com/global"           // 全局状态容器：配置、DB、Logger、Tracer 等
	"gin-web.github.com/internal/model"   // 模型层：NewDBEngine 创建数据库连接
	"gin-web.github.com/internal/routers" // 路由层：NewRouter 构建 gin 引擎
	"gin-web.github.com/pkg/email"
	"gin-web.github.com/pkg/logger"    // 日志包：按日期分文件写入
	"gin-web.github.com/pkg/setting"   // 配置包：viper 读取 yaml
	"gin-web.github.com/pkg/tracer"    // 链路追踪：Jaeger
	"gin-web.github.com/pkg/validator" // 自定义参数校验器
	"github.com/gin-gonic/gin"         // gin Web 框架
	"github.com/gin-gonic/gin/binding" // gin 绑定层：用于替换全局校验器
)

// 命令行参数对应的包级变量
var (
	port      string // -port：指定启动端口
	runMode   string // -mode：指定运行模式（debug/release）
	config    string // -config：指定配置文件路径，默认 configs/
	isVersion bool   // -version：是否输出编译信息
)

// init 在 main 执行前自动调用，按顺序完成所有初始化；
// 任一步失败都用 log.Fatalf 打印错误并终止进程。
func init() {
	err := setupFlag() // 第 1 步：解析命令行参数
	if err != nil {    // 解析失败则退出
		log.Fatalf("init.setupFlag err: %v", err)
	}
	err = setupSetting() // 第 2 步：加载配置文件到全局变量
	if err != nil {
		log.Fatalf("init.setupSetting err: %v", err)
	}
	err = setupLogger() // 第 3 步：初始化日志写入器
	if err != nil {
		log.Fatalf("init.setupLogger err: %v", err)
	}
	err = setupDBEngine() // 第 4 步：建立数据库连接
	if err != nil {
		log.Fatalf("init.setupDBEngine err: %v", err)
	}
	err = setupValidator() // 第 5 步：注册 gin 参数校验器
	if err != nil {
		log.Fatalf("init.setupValidator err: %v", err)
	}
	err = setupTracer() // 第 6 步：初始化 Jaeger 链路追踪
	if err != nil {
		log.Fatalf("init.setupTracer err: %v", err)
	}
}

// main 程序入口：启动 HTTP 服务，并等待退出信号做优雅关闭。
func main() {
	//global.Logger.Info(context.Background(), "cecece") // 注释掉的调试日志（历史残留）

	gin.SetMode(global.ServerSetting.RunMode) // 设置 gin 运行模式（debug/release）
	router := routers.NewRouter()             // 构建路由引擎：挂载全部中间件和接口

	s := &http.Server{ // 定义 HTTP 服务器
		Addr:           ":" + global.ServerSetting.HttpPort, // 监听地址：端口来自配置
		Handler:        router,                              // 请求处理器：上面的路由引擎
		ReadTimeout:    global.ServerSetting.ReadTimeout,    // 读取请求超时
		WriteTimeout:   global.ServerSetting.WriteTimeout,   // 写响应超时
		MaxHeaderBytes: 1 << 20,                             // 请求头最大字节数：1MB
	}

	go func() { // 在新 goroutine 中启动服务，避免阻塞主流程
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed { // 非正常关闭的错误才视为故障
			log.Fatalf("s.ListenAndServe err: %v", err) // 启动失败则退出进程
		}
	}()

	quit := make(chan os.Signal, 1)                      // 创建带 1 个缓冲的退出信号通道，避免信号丢失并通过 go vet
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 将 Ctrl+C / 终止信号转发到 quit
	<-quit                                               // 阻塞主 goroutine，直到收到退出信号
	log.Println("Shuting down server...")                // 打印关闭提示（走标准库 log，只输出控制台）

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // 创建 5 秒超时的关闭上下文
	defer cancel()                                                          // 函数返回时释放 context 资源
	if err := s.Shutdown(ctx); err != nil {                                 // 优雅关闭：停收新请求，等待在途请求完成
		log.Fatal("Server forced to shutdown:", err) // 超时或出错：强制退出
	}

	log.Println("Server exiting") // 打印最终退出提示
}

// setupFlag 解析命令行参数，结果回写到包级变量。
func setupFlag() error {
	flag.StringVar(&port, "port", "", "启动端口")                     // 定义 -port，绑定到 port
	flag.StringVar(&runMode, "mode", "", "启动模式")                  // 定义 -mode，绑定到 runMode
	flag.StringVar(&config, "config", "configs/", "指定要使用的配置文件路径") // 定义 -config，默认 configs/
	flag.BoolVar(&isVersion, "version", false, "编译信息")            // 定义 -version，绑定到 isVersion
	flag.Parse()                                                  // 执行解析

	return nil // 解析不会失败，恒返回 nil
}

// setupSetting 读取配置文件各段，填充到 global 的全局设置中。
func setupSetting() error {
	s, err := setting.NewSetting(strings.Split(config, ",")...) // 按逗号拆分路径，创建设置对象
	if err != nil {                                             // 创建失败（如文件不存在）
		return err
	}
	err = s.ReadSection("Server", &global.ServerSetting) // 读取 Server 段：端口、模式、超时
	if err != nil {
		return err
	}
	err = s.ReadSection("App", &global.AppSetting) // 读取 App 段：日志路径、上下文超时等
	if err != nil {
		return err
	}
	err = s.ReadSection("Database", &global.DatabaseSetting) // 读取 Database 段：DB 连接信息
	if err != nil {
		return err
	}
	err = s.ReadSection("JWT", &global.JWTSetting) // 读取 JWT 段：密钥、签发者、过期时间
	if err != nil {
		return err
	}
	err = s.ReadSection("Email", &global.EmailSetting) // 读取 Email 段：SMTP 配置
	if err != nil {
		return err
	}

	global.AppSetting.DefaultContextTimeout *= time.Second // 配置里是数字秒，换算成 time.Duration
	global.JWTSetting.Expire *= time.Second                // JWT 过期时间换算成秒
	global.ServerSetting.ReadTimeout *= time.Second        // 读超时换算成秒
	global.ServerSetting.WriteTimeout *= time.Second       // 写超时换算成秒
	if port != "" {                                        // 命令行 -port 优先，覆盖配置文件
		global.ServerSetting.HttpPort = port
	}
	if runMode != "" { // 命令行 -mode 优先，覆盖配置文件
		global.ServerSetting.RunMode = runMode
	}

	err = email.Send([]string{"183778738@qq.com", "313478538@qq.com"}, "标题测试1", "正文") // 注释掉的启动测试邮件（历史残留）
	if err != nil {
		return err
	}

	return nil // 全部读取成功
}

// setupLogger 初始化全局日志写入器。
func setupLogger() error {
	writer := logger.NewDailyWriter( // 创建按日期分文件的 writer（如 2026-12-22.log）
		global.AppSetting.LogSavePath, // 日志目录
		global.AppSetting.LogFileExt,  // 文件扩展名
	)
	global.Logger = logger.NewLogger(writer, "", log.LstdFlags).WithCaller(2) // 构造全局 logger，带标准时间格式和调用层级

	return nil // 初始化不会失败
}

// setupDBEngine 建立数据库连接，存入全局 DBEngine。
func setupDBEngine() error {
	var err error                                                    // 声明错误变量（下面用 = 而非 :=）
	global.DBEngine, err = model.NewDBEngine(global.DatabaseSetting) // 用配置创建 GORM 引擎
	if err != nil {                                                  // 连接失败（如端口拒接、账号错误）
		return err
	}

	return nil // 连接成功
}

// setupValidator 创建自定义校验器并替换 gin 的全局校验器。
func setupValidator() error {
	global.Validator = validator.NewCustomValidator() // 创建自定义校验器
	global.Validator.Engine()                         // 调用 Engine() 触发内部懒初始化
	binding.Validator = global.Validator              // 设为 gin 全局校验器，使 binding:"" 标签生效

	return nil // 初始化不会失败
}

// setupTracer 初始化 Jaeger 链路追踪器。
func setupTracer() error {
	jaegerTracer, _, err := tracer.NewJaegerTracer("blog-service", "127.0.0.1:6831") // 创建 tracer：服务名 + Agent 地址
	if err != nil {                                                                  // 创建失败
		return err
	}
	global.Tracer = jaegerTracer // 存入全局，供中间件创建 span

	return nil // 初始化成功
}
