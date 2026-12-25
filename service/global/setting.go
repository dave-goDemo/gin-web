package global

import (
	"gin-web.github.com/pkg/logger"
	"gin-web.github.com/pkg/setting"
)

// 包级变量块：这些变量在程序启动时创建、整个进程生命周期内存在，
// 由 main.go 的 setupSetting() / setupLogger() 赋值，供所有包直接读取。
//
// 关于 * 号（重点）：
//   - 类型前的 * 表示「指针类型」，例如 *setting.ServerSettingS 存的是
//     setting.ServerSettingS 结构体的内存地址，而不是结构体本身；
//   - 指针的零值是 nil，表示「尚未初始化」，因此必须在 init() 之后使用；
//   - 注意 main.go 里写的是 &global.ServerSetting（取地址）：
//     global.ServerSetting 本身已经是 *T，再取地址就得到 **T（指向指针的指针），
//     这样 viper.UnmarshalKey 才能通过这层地址修改指针本身指向的对象；
//   - 对比：Tracer 没有 *，因为 opentracing.Tracer 是接口类型，本身是引用语义。
//
// 为什么配置要用指针（而不是直接写 setting.ServerSettingS 值）：
//  1. viper.UnmarshalKey(k, v) 要求传入可写的指针，才能把 yaml 解码结果写进去；
//  2. pkg/setting 的 sections map 缓存的是这些指针，配置文件变更触发热重载
//     ReloadAllSection() 时，会在「同一块内存」上重新解码，
//     所有已经持有 global.Xxx 的地方立即可见新配置，无需重新传递或替换引用；
//  3. 共享同一份实例，避免复制出多份配置导致各处值不一致；
//  4. nil 还能表达「初始化是否完成」，便于排查初始化顺序问题；
//  5. Logger 同理：logger.NewLogger() 返回 *logger.Logger，内部含标准库 log.Logger（带互斥锁和 writer），
//     用指针共享同一个写入器，避免复制锁和文件句柄。
var (
	ServerSetting   *setting.ServerSettingS   // 服务器配置（[Server] 段）：运行模式、端口、读写超时
	AppSetting      *setting.AppSettingS      // 应用配置（[App] 段）：分页、上下文超时、日志与上传路径
	EmailSetting    *setting.EmailSettingS    // 邮件配置（[Email] 段）：SMTP 主机、端口、账号密码
	JWTSetting      *setting.JWTSettingS      // JWT 配置（[JWT] 段）：签名密钥、签发者、过期时间
	DatabaseSetting *setting.DatabaseSettingS // 数据库配置（[Database] 段）：DSN 连接信息与连接池参数
	Logger          *logger.Logger            // 全局日志写入器：按日期分文件写入，由 setupLogger() 创建
)
