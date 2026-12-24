# gin-web 发布文档（Linux / Ubuntu + 宝塔 + nginx + MySQL）

```shell
> go version # 版本
> go version go1.26.3 windows/amd64
```

## 源码目录结构（当前版本）与文件作用

仓库顶层：

```
gin-web/
├── README.md        # 本发布文档（部署步骤、运维、排错、源码说明）
├── LICENSE          # 开源许可证
├── service/         # Go 后端源码主目录，go.mod 所在，编译入口
├── deploy/          # Linux 部署文件（建表 SQL、配置模板、systemd/nginx 模板、已编译二进制）
└── .git/ .idea/ .workbuddy/   # 版本库、IDE 配置、工作区记录（非业务代码）
```

`service/` 完整目录树与逐文件说明：

```
service/
├── main.go                        # 程序入口：init() 依次初始化参数/配置/日志/DB/校验器/Jaeger；
│                                  # main() 启动 HTTP 服务并监听 SIGINT/SIGTERM 优雅关闭
│                                  # 注意：setupSetting 末尾有启动测试邮件代码，发失败会阻塞启动
├── go.mod / go.sum                # 模块名 gin-web.github.com、Go 1.26.3 及全部依赖版本锁定
├── configs/
│   ├── config.yaml                # 实际生效的配置文件（viper 从磁盘读取，支持热重载）
│   │                              # 敏感项留空，由环境变量 DATABASE_PASSWORD/JWT_SECRET/EMAIL_PASSWORD 提供
│   └── config.go                  # go-bindata 生成的嵌入资源文件，当前代码未引用（死代码）
├── storage/
│   ├── logs/                      # 运行日志：release 模式下按日期生成 YYYY-MM-DD.log
│   └── uploads/                   # 上传图片保存目录，由 Gin 的 /static 路由和 nginx 别名对外提供
├── global/                        # 全局状态容器（包级变量，供各层共享）
│   ├── setting.go                 # ServerSetting/AppSetting/EmailSetting/JWTSetting/DatabaseSetting、Logger
│   ├── db.go                      # DBEngine *gorm.DB，全局数据库连接
│   ├── tracer.go                  # Tracer，全局 OpenTracing/Jaeger 链路追踪器
│   └── validator.go               # Validator，全局自定义参数校验器
├── internal/                      # 业务代码，Go 限制只能被本项目 internal 上层导入
│   ├── routers/
│   │   ├── router.go              # 路由总装配：挂载中间件、/debug/vars、/upload/file、/auth、/static、/api/v1/*
│   │   │                          # /api/v1 分组挂载 JWT() 鉴权中间件
│   │   ├── api/
│   │   │   ├── auth.go            # POST /auth：校验 app_key/app_secret 并签发 JWT
│   │   │   ├── upload.go          # POST /upload/file：图片上传 handler，返回 file_access_url
│   │   │   ├── metrics.go         # /debug/vars：expvar 运行时指标（nginx 已屏蔽公网访问）
│   │   │   └── v1/
│   │   │       ├── tag.go         # 标签 GET/POST/PUT/DELETE handler
│   │   │       └── article.go     # 文章 GET/POST/PUT/DELETE handler
│   │   ├── middleware/            # Gin 中间件
│   │   │   ├── access_log.go      # release 模式访问日志，写入按日期分文件的 Logger
│   │   │   ├── recovery.go        # panic 恢复：记录日志并同步发送告警邮件，返回 500
│   │   │   ├── jwt.go             # JWT 鉴权：支持 Authorization: Bearer、query token、header token
│   │   │   ├── limiter.go         # 令牌桶限流中间件（对 /auth 限流）
│   │   │   ├── context_timeout.go # 为每个请求设置 context 超时
│   │   │   ├── tracer.go          # 创建 Jaeger span，并把 trace-id/span-id 写入 gin.Context
│   │   │   ├── translations.go    # 注册中文校验错误翻译器（context key "trans"）
│   │   │   └── app_info.go        # 注入应用信息响应头（已实现，当前未在 router 挂载）
│   │   ├── dto/                   # 数据传输对象层：按资源集中管理请求/响应 struct 与 form/json tag
│   │   │   ├── tag.go             # CountTagRequest / TagListRequest / CreateTagRequest
│   │   │   │                      # UpdateTagRequest / DeleteTagRequest
│   │   │   ├── article.go         # ArticleRequest / ArticleListRequest / CreateArticleRequest
│   │   │   │                      # UpdateArticleRequest / DeleteArticleRequest、Article（响应）
│   │   │   ├── auth.go            # AuthRequest（app_key / app_secret）
│   │   │   └── upload.go          # FileInfo（上传结果响应）
│   │   ├── service/               # 业务逻辑层：业务规则、多步 DAO 编排（不定义请求/响应 struct）
│   │   │   ├── service.go         # Service 结构体（持有 context 与 *dao.Dao）及 New()
│   │   │   ├── auth.go            # CheckAuth：校验 app_key/app_secret
│   │   │   ├── tag.go             # 标签计数、列表、创建、更新、删除
│   │   │   ├── article.go         # 文章查询、列表编排（查文章→查关联→查标签→内存拼接）、创建、更新、删除
│   │   │   └── upload.go          # UploadFile：校验文件类型/大小/写权限，保存并返回访问 URL
│   │   ├── dao/                   # 数据访问层：封装单表增删改查，供 service 调用
│   │   │   ├── dao.go             # Dao 结构体（持有 *gorm.DB）及 New()
│   │   │   ├── auth.go            # blog_auth 表查询
│   │   │   ├── tag.go             # blog_tag 表 CRUD 与 Count/List
│   │   │   ├── article.go         # blog_article 表 CRUD 与按标签统计/列表
│   │   │   └── article_tag.go     # blog_article_tag 文章-标签关联表操作
│   │   └── model/                 # 数据模型层：表结构定义与 GORM SQL 操作
│   │       ├── model.go           # 公共 Model 基类（id/created_by/.../is_del）、NewDBEngine 建连、
│   │       │                      # touchOnCreate/touchOnUpdate/softDelete 时间戳与软删除辅助
│   │       ├── auth.go            # blog_auth 表模型与 Get
│   │       ├── tag.go             # blog_tag 表模型、Count/List/ListByTagIDs/ListByIDs/Get/Create/Update/Delete
│   │       ├── article.go         # blog_article 表模型、ArticleBrief、List/CountByTagID（仅文章表查询）
│   │       └── article_tag.go     # blog_article_tag 关联表模型、ArticleTagBrief、ListByAIDs 等（仅关联表查询）
└── pkg/                           # 可复用的通用工具包（不依赖业务）
    ├── app/
    │   ├── app.go                 # 统一响应 Response（成功/列表/错误）、Pager 分页器
    │   ├── form.go                # BindAndValid：绑定请求参数并调用校验器，收集 ValidErrors
    │   ├── jwt.go                 # GenerateToken / ParseToken（golang-jwt/jwt/v5，HS256）
    │   └── pagination.go          # 从 query 解析 page/pageSize/offset
    ├── errcode/
    │   ├── errcode.go             # Error 类型、WithDetails、StatusCode() 到 HTTP 状态的映射
    │   ├── comman_code.go         # 通用错误码 0 / 1000xxxx（文件名拼写如此）
    │   └── module_code.go         # 业务错误码 200100xx 标签、200200xx 文章、200300xx 上传
    ├── setting/
    │   ├── setting.go             # viper 初始化、applyEnvOverrides 环境变量覆盖、WatchConfig 热重载
    │   └── section.go             # 各配置段结构体定义、ReadSection/ReloadAllSection
    ├── logger/
    │   ├── daily_writer.go        # 按日期生成日志文件的 io.Writer（内部用 lumberjack 轮转）
    │   └── logger.go              # 结构化 JSON 日志器，支持 WithFields/WithTrace/WithCaller
    ├── limiter/
    │   ├── limiter.go             # LimiterIface 接口、令牌桶与桶规则结构
    │   └── method_limiter.go      # 按请求方法+URI 分桶的限流实现
    ├── upload/file.go             # 文件名 MD5 化、扩展名/大小/写权限校验、保存文件
    ├── email/email.go             # SMTP 邮件发送（gomail，Send() 从 global.EmailSetting 读配置）
    ├── validator/custom_validator.go  # 实现 gin binding.Validator 接口的自定义校验器
    ├── tracer/tracer.go           # NewJaegerTracer：初始化 Jaeger UDP Tracer
    ├── convert/convert.go         # 字符串转 int / uint32 工具（StrTo）
    └── util/md5.go                # MD5 编码（用于上传文件名去重）
```

**一次请求的调用链：**

```
HTTP 请求
  → internal/routers/router.go（路由匹配）
  → internal/middleware/*（日志、限流、超时、追踪、翻译、JWT）
  → internal/routers/api/*（用 internal/dto/* 绑定参数与构造响应）
  → internal/service/*（业务逻辑与跨表编排，参数与返回值均为 internal/dto/* 类型）
  → internal/dao/*（薄封装，传递 *gorm.DB 调用 model 方法）
  → internal/model/*（各表独立 GORM 查询，不跨表拼接）
  → MySQL（blog 库）
```

> 关键点：配置由 `pkg/setting` 从磁盘 `config.yaml` 读取并应用环境变量覆盖，`configs/config.go` 不参与运行；`global` 包保存所有初始化后的全局对象；`deploy/` 是部署产物，不参与 Go 编译。

---

本文档记录 `gin-web` 从 Windows 编译到 Linux 上线的完整流程、目录结构、每条命令的含义以及常见故障排查。

---

## 1. 目标环境与前置条件

| 项目 | 值 |
|---|---|
| 服务器系统 | Ubuntu（宝塔面板） |
| 代码目录 | `/www/wwwroot/blog` |
| 站点运行用户 / 组 | `www` / `www`（宝塔 Ubuntu 默认；用 `id www` 确认） |
| Web 服务器 | nginx（已安装，反代到本机 8000） |
| 数据库 | MySQL，库名 `blog`，账号 `blog`，密码由运维自行保管 |
| Go 版本 | `1.26.3`（**仅编译时需要**，Linux 上无需安装 Go） |
| 二进制架构 | `linux/amd64`（x86-64；若服务器是 ARM 需在服务器上重新编译） |
| 服务管理方式 | systemd，服务名 `gin-web` |

**需要准备的东西：**
- 已编译好的 Linux 二进制（仓库 `deploy/gin-web-server-linux-amd64`，或按第 3 步自行编译）
- MySQL 的 `blog` 库及 `blog` 账号（宝塔「数据库」里创建，字符集建议 `utf8mb4`）
- 三个环境变量的值：MySQL 密码、JWT 密钥（≥32 位随机串）、QQ 邮箱授权码
- 域名及 nginx 站点（宝塔「网站」里添加）

---

## 2. 目录结构

### 2.1 服务器上的目录

```
/www/wwwroot/blog/                 # 代码与运行根目录（WorkingDirectory）
├── gin-web-server                 # Go 编译后的可执行程序（由 gin-web-server-linux-amd64 改名）
├── configs/
│   └── config.yaml                # 生产配置文件（必须叫这个名字，viper 按 config.yaml 查找）
└── storage/
    ├── logs/                      # 运行日志：release 模式下按日期生成 2026-12-23.log
    └── uploads/                   # 上传的图片；nginx 的 /static 指向这里
```

系统级文件位置：

```
/etc/systemd/system/gin-web.service   # systemd 服务定义（不放在网站目录里，避免被下载）
/www/server/panel/vhost/nginx/        # 宝塔站点 nginx 配置文件目录（在此站点的「配置文件」中加反代规则）
```

### 2.2 本地仓库的部署文件

```
deploy/
├── init.sql                       # 建表 SQL（4 张业务表 + 一条示例 auth 记录）
├── config.yaml                    # 生产配置模板
├── gin-web.service                # systemd 服务模板
├── nginx.conf                     # nginx 反代模板
└── gin-web-server-linux-amd64     # 已交叉编译好的 Linux amd64 二进制
```

### 2.3 重要路径说明

- 配置读取：`main.go` 启动参数 `-config /www/wwwroot/blog/configs/`，viper 在该目录下找 `config` + `yaml`。
- `configs/config.go` 是 go-bindata 生成的**死代码**，程序没有引用它；**真正生效的是磁盘上的 `configs/config.yaml`**。
- `App.LogSavePath` / `App.UploadSavePath` 是相对路径，相对于 systemd 的 `WorkingDirectory`（即 `/www/wwwroot/blog`）。
- 代码里**没有自动建表（AutoMigrate）**，必须先手动执行 `init.sql`。

---

## 3. 部署前必读：4 个关键注意点

1. **启动时会发测试邮件**：`main.go:148` 的 `email.Send(...)` 在每次启动时执行，发送失败会导致 `init.setupSetting err` 并直接退出。必须保证 `EMAIL_PASSWORD` 有效且服务器可访问 `smtp.qq.com:587`，否则需注释掉该行再重新编译。
2. **敏感配置不写进 yaml**：`config.yaml` 中 `Database.Password`、`JWT.Secret`、`Email.Password` 保持空字符串，由 `pkg/setting/setting.go` 的 `applyEnvOverrides()` 从环境变量 `DATABASE_PASSWORD`、`JWT_SECRET`、`EMAIL_PASSWORD` 覆盖（viper v1.21 的 `UnmarshalKey` 不会自动应用环境变量，所以有这段显式覆盖）。
3. **`RunMode` 必须为 `release`**：debug 模式下 `AccessLog`、`Recovery` 中间件不挂载，不会产生日志文件；release 模式 GORM 也只记录慢查询和错误。
4. **不要把程序目录暴露给公网**：代码与站点根目录重合，nginx 必须禁止直接访问 `/configs`、`/storage` 和 `/gin-web-server`；8000 端口只供本机 nginx 反代，防火墙不要放行。

---

## 4. 上线步骤（含逐行命令说明）

### 第 1 步：本地编译 Linux 二进制（Windows 上执行）

如果直接使用仓库中已编译好的 `deploy/gin-web-server-linux-amd64`，可跳过本步。

```bash
cd D:/phpstudy_pro/WWW/go/src/gin-web/service
# 进入 Go 模块根目录（go.mod 所在目录）

GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../deploy/gin-web-server-linux-amd64 .
# GOOS=linux      目标操作系统为 Linux
# GOARCH=amd64    目标 CPU 架构为 x86-64（服务器是 arm64 则改成 arm64）
# CGO_ENABLED=0   关闭 CGO，产出静态链接二进制，不依赖服务器上的 glibc 版本
# -o ...          输出到 deploy 目录，文件名为 gin-web-server-linux-amd64
# 末尾的 .        编译当前目录的 main 包
```

> 若 Linux 服务器架构与 amd64 不同，把二进制上传到服务器后执行 `go build -o gin-web-server .` 直接在服务器上编译（需先安装 Go 1.26.3+）。

### 第 2 步：上传文件到服务器（本地执行 `scp`，或用宝塔文件管理器上传）

```bash
scp deploy/gin-web-server-linux-amd64 root@服务器IP:/www/wwwroot/blog/gin-web-server
# 上传二进制并改名为 gin-web-server（scp 源 目标）

scp deploy/config.yaml root@服务器IP:/www/wwwroot/blog/configs/config.yaml
# 上传生产配置到 configs 目录（目录不存在先 mkdir -p）

scp deploy/init.sql root@服务器IP:/tmp/init.sql
# 上传建表 SQL 到临时目录

scp deploy/gin-web.service root@服务器IP:/etc/systemd/system/gin-web.service
# 上传 systemd 服务定义到系统服务目录（注意不是网站目录）

scp deploy/nginx.conf root@服务器IP:/tmp/blog-nginx.conf
# 上传 nginx 配置模板供参考
```

> 宝塔环境如果没有开 SSH 密码登录，可直接在宝塔面板「文件」里上传，内容参考第 4、5、8 步。

### 第 3 步：MySQL 建库建表（服务器上执行）

```bash
mysql -ublog -p -e "CREATE DATABASE IF NOT EXISTS blog DEFAULT CHARACTER SET utf8mb4;"
# 以 blog 账号登录 MySQL 并执行建库语句；-p 会提示输入密码（不建议把密码直接写在命令行，会留在 history 里）
# 若宝塔里已建好 blog 库，本行可跳过

mysql -ublog -p blog < /tmp/init.sql
# 把 init.sql 导入 blog 库，创建 blog_auth、blog_tag、blog_article、blog_article_tag 四张表
# < 表示从文件读取 SQL 输入

mysql -ublog -p blog -e "show tables;"
# 确认 4 张表已创建成功
```

`init.sql` 末尾会插入一条初始鉴权记录（`app_key=blog_app`、`app_secret=...`），用于 `POST /auth` 换取 JWT；**上线前请把 `app_secret` 改成自己的随机串**。

### 第 4 步：放置并核对 `config.yaml`

路径必须是 **`/www/wwwroot/blog/configs/config.yaml`**。可用以下命令直接生成：

```bash
cat > /www/wwwroot/blog/configs/config.yaml <<'EOF'
# cat > 文件 <<'EOF' 表示把下面直到 EOF 之间的内容原样写入文件
Server:
  RunMode: release          # 生产模式：开启文件日志与 AccessLog/Recovery 中间件
  HttpPort: 8000            # Go 监听端口，仅对 nginx 开放
  ReadTimeout: 60           # 请求读取超时（秒）
  WriteTimeout: 60          # 响应写入超时（秒）
App:
  DefaultPageSize: 10       # 默认分页大小
  MaxPageSize: 100          # 最大分页大小
  DefaultContextTimeout: 60 # 请求上下文超时（秒）
  LogSavePath: storage/logs # 日志目录（相对 WorkingDirectory）
  LogFileName: app          # 保留字段，当前 dailyWriter 已改为按日期命名
  LogFileExt: .log          # 日志文件后缀，实际生成 storage/logs/YYYY-MM-DD.log
  UploadSavePath: storage/uploads      # 上传目录（相对 WorkingDirectory）
  UploadServerUrl: https://你的域名/static  # 上传接口返回的图片访问前缀，改成真实域名
  UploadImageMaxSize: 5     # 单张图片上限（MB）
  UploadImageAllowExts:     # 允许的图片扩展名
    - .jpg
    - .jpeg
    - .png
Email:
  Host: smtp.qq.com         # SMTP 服务器
  Port: 587                 # 587=STARTTLS，465=SSL/TLS
  UserName: dave.nie@foxmail.com  # 发件邮箱账号
  Password: ""              # 留空，由 EMAIL_PASSWORD 环境变量提供
  IsSSL: true               # 已废弃，加密方式由 Port 自动决定
  From: dave.nie@foxmail.com      # 发件人地址
  To:
    - 313478538@qq.com      # 异常告警收件人
JWT:
  Secret: ""                # 留空，由 JWT_SECRET 环境变量提供
  Issuer: blog-service      # JWT 签发者
  Expire: 7200              # token 有效期（秒）
Database:
  DBType: mysql             # 数据库类型
  UserName: blog            # 数据库账号
  Password: ""              # 留空，由 DATABASE_PASSWORD 环境变量提供
  Host: 127.0.0.1:3306      # 数据库地址（同机用 127.0.0.1）
  DBName: blog              # 数据库名
  TablePrefix: blog_        # 表名前缀
  Charset: utf8mb4          # 字符集，与建库保持一致
  ParseTime: True           # 时间字段解析
  MaxIdleConns: 10          # 连接池空闲连接数
  MaxOpenConns: 30          # 连接池最大连接数
EOF

chown www:www /www/wwwroot/blog/configs/config.yaml
# 把配置文件属主改为服务运行用户 www
```

> 修改 `config.yaml` 后 viper 会**热加载**生效；但环境变量来自 systemd，改了需重启服务。

### 第 5 步：配置 systemd 服务（填三个环境变量）

第 2 步已经把 `gin-web.service` 上传到了 `/etc/systemd/system/`，所以这里**不是重新创建文件，而是编辑它**，把三个 `Environment` 占位符换成真实密码/密钥。

#### 方式 A：用 nano 编辑器修改（推荐，对应你实际的操作）

```bash
apt install -y nano
# 若提示 nano: command not found，先安装编辑器；已安装可跳过

nano /etc/systemd/system/gin-web.service
# 用 nano 打开 systemd 服务配置文件进行修改
# 文件已存在则打开编辑；不存在则会新建一个同名文件
```

打开后按方向键移动光标，把下面三行等号后面的占位符改成真实值，其余行保持不动：

```ini
Environment="DATABASE_PASSWORD=填MySQL密码"
Environment="JWT_SECRET=填至少32位随机字符串"
Environment="EMAIL_PASSWORD=填QQ邮箱授权码"
```

nano 的保存与退出（底部两行会显示快捷键提示，`^` 代表 `Ctrl`）：

| 按键 | 作用 |
|---|---|
| `Ctrl + O` | Write Out，保存文件；按完会提示文件名，直接按 `Enter` 确认即可 |
| `Ctrl + X` | 退出 nano；若未保存会问 `Save modified buffer?`，按 `Y` 保存、`N` 放弃 |
| `Ctrl + W` | 在文件内搜索关键字（如搜 `Environment` 快速定位） |
| `Ctrl + K` / `Ctrl + U` | 剪切当前行 / 粘贴刚剪切的行 |

保存退出后，紧接着执行：

```bash
chmod 600 /etc/systemd/system/gin-web.service
# 仅 root 可读写，防止其他用户看到环境变量里的密码

systemctl daemon-reload
# 让 systemd 重新读取刚修改过的服务文件（不执行则后续 restart 仍用旧环境变量）

systemctl restart gin-web
# 重启服务使新的环境变量生效
```

> 注意：如果这个文件是刚从 `/www/wwwroot/blog/` 手动 `mv` 过来的，不要再执行一次 `mv`，否则会报 `cannot stat: No such file or directory`——文件已经在 `/etc/systemd/system/` 了，直接用 `nano` 打开即可。

#### 方式 B：不用编辑器，整份覆盖写入

如果没提前上传模板，也可以直接把完整配置写进文件，再改权限：

```bash
cat > /etc/systemd/system/gin-web.service <<'EOF'
[Unit]
Description=Gin Web Blog Service                     # 服务描述
After=network-online.target mysql.service mariadb.service  # 等网络和 MySQL 启动后再启动本服务
Wants=network-online.target                          # 弱依赖网络就绪

[Service]
Type=simple                                          # 前台运行模式（进程本身不 fork）
User=www                                             # 以 www 用户运行（Ubuntu 宝塔默认；用 id www 确认）
Group=www                                            # 以 www 组运行
WorkingDirectory=/www/wwwroot/blog                   # 工作目录：日志和上传的相对路径都基于此
ExecStart=/www/wwwroot/blog/gin-web-server -config /www/wwwroot/blog/configs/ -mode release
# 启动命令：二进制路径 + 配置目录 + 强制 release 模式
Restart=always                                       # 进程异常退出时总是自动重启
RestartSec=3                                         # 重启前等待 3 秒
LimitNOFILE=65535                                    # 文件描述符上限
Environment="DATABASE_PASSWORD=填MySQL密码"          # 注入数据库密码（不要用明文写进 yaml）
Environment="JWT_SECRET=填至少32位随机字符串"        # 注入 JWT 签名密钥
Environment="EMAIL_PASSWORD=填QQ邮箱授权码"          # 注入 SMTP 授权码（启动测试邮件需要）
StandardOutput=journal                               # 标准输出写入 systemd journal
StandardError=journal                                # 标准错误写入 systemd journal
SyslogIdentifier=gin-web                             # 日志标识符，便于 journalctl -u gin-web 过滤

[Install]
WantedBy=multi-user.target                           # 多用户运行级别下开机自启
EOF

chmod 600 /etc/systemd/system/gin-web.service
# 仅 root 可读写，防止其他用户看到环境变量里的密码
```

写完后同样按方式 A 里的 `systemctl daemon-reload` + `systemctl restart gin-web` 让其生效，再继续第 6 步。

> 若服务器没有 `www` 用户（用 `id www` 检查），改成 `www-data`，并同步修改第 6 步的 `chown`。

### 第 6 步：建目录、赋权、赋可执行权限

```bash
mkdir -p /www/wwwroot/blog/storage/logs /www/wwwroot/blog/storage/uploads
# -p 递归创建日志和上传目录，已存在不报错

chown -R www:www /www/wwwroot/blog
# -R 递归把整个代码目录的属主/属组改为 www，保证服务能写日志和上传文件

chmod +x /www/wwwroot/blog/gin-web-server
# 给二进制加可执行权限（上传的文件默认通常没有 x 权限）
```

### 第 7 步：启动服务并检查

```bash
systemctl daemon-reload
# 重新加载 systemd 配置，让它识别新增/修改的 gin-web.service

systemctl enable --now gin-web
# enable 设置开机自启；--now 同时立即启动

systemctl status gin-web --no-pager
# 查看服务状态；出现 Active: active (running) 表示成功（--no-pager 不分页，便于截图/复制）

journalctl -u gin-web -n 50 --no-pager
# 查看该服务最近 50 行日志；启动失败时这里会给出具体原因

curl -i http://127.0.0.1:8000/debug/vars
# 本机请求 Go 的运行时监控端点；返回 HTTP/1.1 200 OK 即服务正常监听 8000
```

### 第 8 步：配置 nginx 反向代理

在宝塔 → 网站 → 对应站点 → **设置 → 配置文件**，把下面这段加入已有的 `server { ... }` 块内（放在其他 `location` 规则前面）：

```nginx
    client_max_body_size 10m;   # 允许最大请求体 10MB（图片上限 5MB，留 multipart 余量）

    location ~ ^/(configs|storage|gin-web-server) { deny all; }
    # 正则匹配：禁止公网直接下载配置文件、存储目录和二进制

    location /static/ {
        alias /www/wwwroot/blog/storage/uploads/;  # /static/xxx 映射到上传目录的 xxx 文件
        expires 7d;                                # 静态资源缓存 7 天
    }

    location = /debug/vars { return 404; }
    # 精确匹配，屏蔽对公网暴露 Go 运行时信息

    location / {
        proxy_pass http://127.0.0.1:8000;                     # 其余请求转发给本机 Go 服务
        proxy_http_version 1.1;                               # 使用 HTTP/1.1
        proxy_set_header Host $host;                          # 传递原始域名
        proxy_set_header X-Real-IP $remote_addr;              # 传递客户端真实 IP
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;  # 传递代理链 IP
        proxy_set_header X-Forwarded-Proto $scheme;           # 传递 http/https 协议
        proxy_connect_timeout 10s;                            # 连接后端超时
        proxy_read_timeout 75s;                               # 读后端响应超时（> 服务端 60s）
        proxy_send_timeout 75s;                               # 发送请求给后端超时
    }
```

```bash
nginx -t
# 检查 nginx 配置文件语法是否正确

systemctl reload nginx
# 平滑重载 nginx，不中断现有连接
```

> 完整模板见 `deploy/nginx.conf`。若站点已开启 HTTPS，nginx 的 SSL 配置保持不变，只需加入上述 `location` 规则，并把 `config.yaml` 的 `UploadServerUrl` 设为 `https://你的域名/static`。

### 第 9 步：业务链路验证

```bash
curl -s -X POST http://127.0.0.1:8000/auth -d 'app_key=blog_app&app_secret=你设置的app_secret'
# 调用鉴权接口换取 JWT；-X POST 指定方法，-d 提交表单参数
# 返回 JSON 中的 token 字段即为后续要用的 JWT

curl -H "Authorization: Bearer <上面返回的token>" http://127.0.0.1:8000/api/v1/tags
# -H 添加请求头携带 token；/api/v1/* 全部需要 JWT 鉴权

curl -i https://你的域名/api/v1/tags -H "Authorization: Bearer <token>"
# 通过域名 + nginx 访问，确认反代链路打通
```

上传图片测试（表单字段 `file` 为图片，`type=1` 表示图片）：

```bash
curl -X POST http://127.0.0.1:8000/upload/file -F "type=1" -F "file=@/path/to/test.jpg"
# -F 以 multipart/form-data 提交；返回的 file_access_url 应可通过 /static/ 打开
```

---

## 5. 日常运维：改代码、重新编译与重启

### 5.1 服务管理常用命令

```bash
systemctl restart gin-web             # 重启服务（替换二进制或改环境变量后执行）
systemctl stop gin-web                # 停止服务
systemctl start gin-web               # 启动服务
systemctl status gin-web --no-pager   # 查看运行状态（Active: active (running) 为正常）
journalctl -u gin-web -f              # 实时跟踪 systemd 日志（Ctrl+C 退出）
journalctl -u gin-web --since today   # 查看今天的 systemd 日志
tail -f /www/wwwroot/blog/storage/logs/$(date +%F).log   # 实时查看当天应用日志文件
```

### 5.2 修改代码后重新上线（Windows 本地开发 → 发布到 Linux）

> **核心原则**：Go 是编译型语言，改完 `.go` 源码**不会自动生效**，必须「重新编译 → 上传新二进制 → 重启服务」三步都做完。只改源码不重启，跑的还是旧程序。

#### 第 1 步：本地改完代码后先编译检查

```powershell
cd D:/phpstudy_pro/WWW/go/src/gin-web/service
# 进入 go.mod 所在的模块根目录

go build ./...
# 先按本机平台编译全部包，检查语法/依赖是否正确（不产出部署文件）

go vet ./...
# 静态检查常见错误，进一步排除隐患
```

#### 第 2 步：交叉编译出 Linux 二进制

```powershell
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../deploy/gin-web-server-linux-amd64 .
# GOOS=linux      目标系统 Linux；GOARCH=amd64 目标架构 x86-64
# CGO_ENABLED=0   静态链接，不依赖服务器 glibc 版本
# -o ...          输出到 deploy 目录，覆盖旧二进制
# 若 go.mod / go.sum 有变动，先执行 go mod tidy 再编译
```

#### 第 3 步：服务器上停服务、备份、替换、重启

```bash
systemctl stop gin-web
# 必须先停服务：一是避免 "Text file busy" 无法覆盖正在运行的二进制，
# 二是防止重启前的请求打到新旧两个进程

cp /www/wwwroot/blog/gin-web-server /www/wwwroot/blog/gin-web-server.bak
# 备份当前可正常运行的二进制，出问题时可快速回滚

scp deploy/gin-web-server-linux-amd64 root@服务器IP:/www/wwwroot/blog/gin-web-server
# 在 Windows 本地执行 scp，上传新二进制覆盖旧文件
# （若用宝塔文件管理器上传，同样传到 /www/wwwroot/blog/gin-web-server）

chmod +x /www/wwwroot/blog/gin-web-server && chown www:www /www/wwwroot/blog/gin-web-server
# 重新确认可执行权限与属主（scp 覆盖后权限可能变化，www 用户无法执行就会启动失败）

systemctl start gin-web
# 启动新版本服务

systemctl status gin-web --no-pager
# 确认 Active: active (running)

journalctl -u gin-web -n 30 --no-pager
# 查看启动日志，确认没有 panic 或 init.setup* err
```

#### 第 4 步：验证新代码是否真的生效

```bash
curl -i http://127.0.0.1:8000/debug/vars
# 确认 8000 端口已由新进程监听

curl -s -X POST http://127.0.0.1:8000/auth -d 'app_key=blog_app&app_secret=你设置的app_secret'
curl -H "Authorization: Bearer <token>" http://127.0.0.1:8000/api/v1/tags
# 实际调一次改动涉及的接口，确认返回符合预期
```

**回滚（新版本异常时）：**

```bash
systemctl stop gin-web
# 停掉异常的新版本

cp /www/wwwroot/blog/gin-web-server.bak /www/wwwroot/blog/gin-web-server
# 用备份覆盖回旧二进制

chmod +x /www/wwwroot/blog/gin-web-server && chown www:www /www/wwwroot/blog/gin-web-server
# 恢复权限与属主

systemctl start gin-web && systemctl status gin-web --no-pager
# 启动并确认恢复正常
```

### 5.3 直接在 Linux 服务器上改代码并编译（可选）

如果不想每次从 Windows 传二进制，也可以在服务器装 Go 后直接改代码编译：

```bash
wget https://go.dev/dl/go1.26.3.linux-amd64.tar.gz
# 下载 Linux amd64 的 Go 安装包（版本需 >= go.mod 中声明的 1.26.3；架构不同请换对应包）

tar -C /usr/local -xzf go1.26.3.linux-amd64.tar.gz
# 解压到 /usr/local/go

echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile && source /etc/profile
# 把 go 加入 PATH 并立即在当前终端生效

go version
# 确认输出 go1.26.3 linux/amd64

cd /www/wwwroot/blog
# 进入代码目录（需把 service/ 下的 *.go、go.mod、go.sum、configs/ 一并放到这里）
```

> 注意：当前线上目录 `/www/wwwroot/blog` 只有运行所需的二进制、`configs/` 和 `storage/`，**没有源码**。若要在服务器直接改代码，建议把源码放到独立目录（如 `/opt/gin-web-src`），编译后把产物复制到 `/www/wwwroot/blog/gin-web-server`，避免源码和配置文件暴露在网站根目录。

```bash
cd /opt/gin-web-src
# 进入服务器上的 Go 源码目录

go build -o /www/wwwroot/blog/gin-web-server.new .
# 在服务器本地编译出新二进制（.new 后缀，避免覆盖正在运行的文件）

systemctl stop gin-web
# 停服务

mv /www/wwwroot/blog/gin-web-server.new /www/wwwroot/blog/gin-web-server
# 原子替换：mv 在同分区内是原子操作，不会出现半写入的文件

chmod +x /www/wwwroot/blog/gin-web-server && chown www:www /www/wwwroot/blog/gin-web-server
# 确认权限与属主

systemctl start gin-web && systemctl status gin-web --no-pager
# 启动并确认正常
```

### 5.4 不同改动对应的生效方式

| 改了什么 | 是否需要重新编译 | 如何生效 |
|---|---|---|
| `.go` 业务代码、依赖 `go.mod`/`go.sum` | **需要** | 按 5.2 或 5.3 重新编译、替换二进制、重启服务 |
| `configs/config.yaml` 里的业务项（分页、上传大小、邮箱/DB/JWT 等） | 不需要 | viper 热加载自动生效；**端口、RunMode、日志/上传路径等启动期参数需 `systemctl restart gin-web`** |
| `/etc/systemd/system/gin-web.service` 里的环境变量 | 不需要 | `systemctl daemon-reload && systemctl restart gin-web` |
| nginx 站点配置 | 不需要 | `nginx -t && systemctl reload nginx` |
| `init.sql` / 数据库表 | 不需要 | 执行 `mysql -ublog -p blog < init.sql`；已有表不会重复创建，改表结构需手写 `ALTER TABLE` |

> 排错提醒：如果你「明明改了代码却没生效」，先确认三件事——① 改的是不是线上这份源码；② 有没有重新编译并上传到 `/www/wwwroot/blog/gin-web-server`；③ 有没有 `systemctl restart gin-web` 让新二进制跑起来。可用 `ls -l /www/wwwroot/blog/gin-web-server` 看文件修改时间是否与刚刚编译的时间一致。

---

## 6. 故障排查速查表

| 现象 / 报错 | 原因 | 处理 |
|---|---|---|
| `Config File "config" Not Found in "[/www/wwwroot/blog/configs]"` | `configs/config.yaml` 缺失或文件名不对 | 按第 4 步放置 `config.yaml` |
| `init.setupSetting err: ... smtp ...` / `535 Login Fail` | `main.go:148` 的启动测试邮件发送失败 | 检查 `EMAIL_PASSWORD`、服务器能否连 `smtp.qq.com:587`，或注释该行重编译 |
| `init.setupDBEngine err: Access denied for user 'blog'` | `DATABASE_PASSWORD` 与 MySQL 实际密码不符 | 核对 systemd 中的 `DATABASE_PASSWORD`，`mysql -ublog -p blog` 验证 |
| `Error 1146: Table 'blog.blog_tag' doesn't exist` | 未导入建表 SQL | 执行 `mysql -ublog -p blog < /tmp/init.sql` |
| `curl: (7) Failed to connect to 127.0.0.1 port 8000` | 服务未启动或启动即退出 | `systemctl status gin-web`、`journalctl -u gin-web -n 50` |
| `Active: activating (auto-restart)` / `status=1/FAILURE` | 进程反复启动失败 | 同上，看 `journalctl` 中 `init.setup* err` 的具体信息 |
| 上传报 `insufficient file permissions` | `storage/uploads` 不可写 | `chown -R www:www /www/wwwroot/blog` |
| 上传图片 URL 打不开 | `UploadServerUrl` 还是占位域名，或 nginx `/static/` 未配置 | 改成真实域名并配置 nginx `/static/` |
| `POST /api/v1/*` 返回 401 | 未携带 JWT | 先 `POST /auth` 获取 token，请求头带 `Authorization: Bearer <token>` |
| `mv: cannot stat '/www/wwwroot/blog/gin-web.service'` | 文件已经移动过 | 跳过 `mv`，确认文件在 `/etc/systemd/system/` |
| `-bash: nano: command not found` | 系统未装 nano | `apt install -y nano`，或用 `cat > 文件 <<'EOF'` 写入 |
| 无日志文件产生 | `RunMode` 是 debug | 设为 `release` 并重启服务 |

---

## 7. 附：本地 Windows 开发说明

```powershell
# 安装 go-bindata（仅用于重新生成 configs/config.go 嵌入资源，部署时不使用）
go install github.com/go-bindata/go-bindata/go-bindata@latest
& "C:\Users\HBLT1135\go\bin\go-bindata.exe" -o configs/config.go -pkg configs configs/config.yaml

# 设置环境变量后本地启动
$env:DATABASE_PASSWORD="你的MySQL密码"
$env:JWT_SECRET="你的JWT密钥"
$env:EMAIL_PASSWORD="你的QQ邮箱授权码"
go run .\main.go
```

> 敏感信息（数据库密码、JWT 密钥、邮箱授权码）不要提交到 Git 或写入 README / config.yaml。
