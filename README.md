# 曲谱服务

使用 Go 1.25.3 和 MySQL 8.4。在 server 目录执行命令。默认读取 conf/config.development.yaml，可用 DB_DSN 覆盖连接串，启用 charset=utf8mb4、parseTime=true 和 loc=Local。不要提交本机数据库密码。

```powershell
go run ./cmd/initdb
$env:SERVER_HOST = "127.0.0.1"
go run ./cmd
```

初始化命令只针对 music_score，按 conf/schema.sql 建库建表。已有表不会被覆盖，旧版 score 表需先迁移 score_type 和用户归属。已有 score.content 的数据库需要先执行 [曲谱拆表迁移](conf/migrations/README.md)，不能仅执行初始化命令。

开发端默认使用 http://127.0.0.1:9102，接口均不带 /api 前缀。生产环境设置 RUN_MODE=production 和独立的高熵 jwt.secret，使用 HTTPS 反向代理，限制 CORS 到可信前端。开发环境不提供 jwt.secret 或 JWT_SECRET 时重启会使旧登录失效。

## 使用

列表页登录，访客曲谱与账户曲谱分开存放，本机曲谱仅向 admin 开头的账号显示。每个账号仅保留最近一次登录。登录密码通过 RSA 传输加密，落库使用 bcrypt，连续 5 次输错锁定 30 分钟。登录后保存指法影响后续插入的同名和弦，既有曲谱保留原有指法快照。

- GET /get_public_key 返回 PEM 公钥。登录密码用该公钥 RSA 加密（PKCS1 v1.5，密文 base64）后提交，明文会被拒绝。密钥在进程启动时生成，重启后需重新获取。
- POST /auth/login 接收 username 和加密后的 password。其他接口携带 Authorization Bearer 令牌。
- POST /auth/register 默认不注册该路由。填写 register_token 或设置 REGISTER_TOKEN 后才会开放，请求必须携带 X-Register-Token 头，口令不符按 404 处理，仅用于运维自行建号。请求体只需 username 和加密后的 password，昵称默认与用户名相同。
- POST /auth/logout 注销当前会话。
- GET /score/list、GET /score/detail?id=1、POST /score/save、POST /score/delete 读写本人的曲谱。保存时传 title、artist、type 和序列化的 content，id 为 0 表示新增。
- GET /fingering/list、POST /fingering/save 读写本人的指法。name 区分大小写，frets 按六弦至一弦排列，取值 -1 至 24，baseFret 取值 1 至 21。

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

Docker 部署只打包 `conf/config.production.yaml`。`RUN_MODE` 只接受 `production` 和 `development`，默认使用 `development`。Dockerfile 指定 `production`。模式无效或配置文件缺失时启动失败。`DB_DSN` 优先于文件中的连接串。运行前需准备可登录的账号。

## Redis 登录会话

服务启动时检查 Redis 连接。生产默认使用 redis:6379，开发默认使用 127.0.0.1:6379。在生产 YAML 中填写 redis.username、redis.password 和 seaweedfs.filer_url。环境变量 REDIS_ADDR、REDIS_USERNAME、REDIS_PASSWORD、JWT_SECRET、SEAWEEDFS_FILER_URL、SERVER_HOST、SERVER_PORT 和 REGISTER_TOKEN 可覆盖文件值。

构建前填写部署目录 conf/config.production.yaml 的数据库、Redis、CORS 和 JWT 配置。首次可用 openssl rand -hex 32 生成 jwt.secret，后续保留原值。镜像包含凭据，仅限私有部署。

~~~bash
docker build -t music-score-server .
docker create --name music-score-server --restart unless-stopped --network music_score_default music-score-server
docker network connect mysql84_default music-score-server
docker network connect redis_default music-score-server
docker network connect weed_default music-score-server
docker start music-score-server
~~~

修改配置后重新构建镜像并替换容器，旧挂载会遮盖镜像内的配置。无需对外发布 6379。使用 Redis 6.2 或以上，允许 PING、SET、GET、PTTL、DEL、EVALSHA 和 EVAL。部署前先确认 Redis 已就绪。

每个用户只保留最近一次登录的令牌摘要，键为 music_score:session:<用户ID>。jwt.expire_hours 默认 24 小时。剩余有效期不足 6 小时时调用 /auth/refresh 会签发新的 24 小时令牌并续期会话，否则原样返回当前令牌。退出时删除当前会话。首次切换或 Redis 会话丢失后需要重新登录。旧 MySQL user.token 字段保留但不再用于鉴权。
