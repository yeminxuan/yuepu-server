# 曲谱服务

使用 Go 1.25.3 和 MySQL 8.4。在 server 目录执行命令。默认读取 conf/config.development.yaml，可用 DB_DSN 覆盖连接串，启用 charset=utf8mb4、parseTime=true 和 loc=Local。不要提交本机数据库密码。

```powershell
go run ./cmd/initdb
$env:SERVER_HOST = "127.0.0.1"
go run ./cmd
```

初始化命令只针对 music_score，按 conf/schema.sql 建库建表。已有表不会被覆盖，旧版 score 表需先迁移 score_type 和用户归属。运行服务仅需三张表的查询、插入、更新和删除权限。

开发端默认使用 http://127.0.0.1:9102/api。GET /health 为健康检查。生产环境设置 RUN_MODE=production 和独立的高熵 JWT_SECRET，使用 HTTPS 反向代理 /api，限制 CORS 到可信前端。开发环境不提供 JWT_SECRET 时重启会使旧登录失效。

## 使用

列表页注册并登录，访客曲谱与账户曲谱分开存放。每个账号仅保留最近一次登录。密码使用 bcrypt，连续 5 次输错锁定 30 分钟。登录后保存指法影响后续插入的同名和弦，既有曲谱保留原有指法快照。

- POST /api/auth/register、/api/auth/login 接收 username 和 password。其他接口携带 Authorization Bearer 令牌。
- GET /api/auth/me、POST /api/auth/logout 查询或注销当前会话。
- GET /api/score/list、GET /api/score/detail?id=1、POST /api/score/save、POST /api/score/delete 读写本人的曲谱。保存时传 title、artist、type 和序列化的 content，id 为 0 表示新增。
- GET /api/fingering/list、POST /api/fingering/save 读写本人的指法。name 区分大小写，frets 按六弦至一弦排列，取值 -1 至 24，baseFret 取值 1 至 21。

## 打包

运行 build.py 或 build.sh 生成 dist 目录，包含 bin/music-score-server、conf、Dockerfile 和 .dockerignore，可直接作为 api 镜像的构建上下文。两个脚本各自独立完成打包，产物为 linux/amd64。

```bash
python3 build.py     # 或 bash build.sh
```

Linux 上手工打包时把产物放进 dist/bin：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-w -s" -o dist/bin/music-score-server ./cmd
```
## 测试

在开发库执行以下命令。集成测试创建随机测试用户，结束时清除测试数据。

```powershell
$env:TEST_MYSQL = "1"
go test ./... -count=1
go vet ./...
```

Docker 部署只打包 `conf/config.production.yaml`。`RUN_MODE` 只接受 `production` 和 `development`，默认使用 `development`。Dockerfile 指定 `production`。模式无效或配置文件缺失时启动失败。`DB_DSN` 优先于文件中的连接串。账号通过注册创建。
