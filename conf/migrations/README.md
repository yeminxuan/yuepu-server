# MySQL 8.4 曲谱正文迁移

适用于 music_score 库和原 score 表已有 user_id、score_type、content 的部署。全新安装使用 conf/schema.sql。运行账号须能读写 score_content。迁移账号需要建表、修改表、创建和执行存储过程等权限。请先确保磁盘空间足够存放备份、正文副本及 DDL 临时文件。

## 部署顺序

在原后端部署目录解压升级包。沿用服务器上的 conf/config.production.yaml。保持生产镜像私有。若有其他程序写入曲谱，也须先停止。迁移期间不要启动任何旧服务。MySQL DDL 会隐式提交，出错时请保留现场。

~~~bash
docker build -t music-score-server:split .
docker stop music-score-server
docker exec -it mysql84 mysqldump -uroot -p --single-transaction --no-tablespaces --databases music_score --result-file=/tmp/music_score_before_split.sql
docker cp mysql84:/tmp/music_score_before_split.sql ./music_score_before_split.sql
chmod 600 music_score_before_split.sql
tail -n 2 music_score_before_split.sql
~~~

确保 mysqldump 成功且文件完整，另存一份到安全位置。已有同名备份时先改用新文件名。建议在隔离库验证可恢复性。将脚本复制到 MySQL 容器，用 mysql 命令行客户端执行，密码按提示输入。

~~~bash
docker cp conf/migrations/001_split_score_content.sql mysql84:/tmp/split.sql
docker exec -it mysql84 mysql -uroot -p --default-character-set=utf8mb4 -e "source /tmp/split.sql"
~~~

仅在没有 ERROR 且 migration_status 为 OK、scores 和 contents 一致时继续。脚本按原 ID 和时间复制，逐字节核对正文，校验后移除 score.content。原表快照 score_before_content_split 不参与业务查询，含私人曲谱，应限制访问，验收后按备份保留策略清理。正常完成后再运行只校验，不恢复已经删除的记录。

以下命令适用于当前四个 Docker 网络和 Web 内网代理的部署。若旧容器有额外端口映射、环境变量或挂载，请保留这些运行参数。后端使用新镜像，Web 无需重新打包。

~~~bash
docker rename music-score-server music-score-server-before-split
docker create --name music-score-server --network music_score_default --restart unless-stopped music-score-server:split
docker network connect mysql84_default music-score-server
docker network connect redis_default music-score-server
docker network connect weed_default music-score-server
docker start music-score-server
docker logs --tail 30 music-score-server
docker exec music-score-server wget -qO- http://127.0.0.1:9102/health
~~~

检查历史曲谱的列表、打开、播放、新建、修改、保存及重新打开。仅删除新建的测试曲谱。备份不随业务删除自动清除。

## 仅在成功拆表后需要回退时执行

停止所有写入，先另做一份当前库的独立备份。回退从最新 score_content 恢复正文，保留迁移后的修改，不覆盖旧快照。若正向迁移报错或已经存在回退备份表，请先检查表结构和数据，不要盲目执行回退。

~~~bash
docker stop music-score-server
docker cp conf/migrations/001_split_score_content.rollback.sql mysql84:/tmp/rollback-score.sql
docker exec -it mysql84 mysql -uroot -p --default-character-set=utf8mb4 -e "source /tmp/rollback-score.sql"
~~~

确认无错误且显示 ROLLBACK_OK 后再切回旧服务。

~~~bash
docker rename music-score-server music-score-server-split-stopped
docker rename music-score-server-before-split music-score-server
docker start music-score-server
~~~

回退后保留 score_content_before_rollback 和 score_before_content_split。若要再次拆表，先将旧快照另行归档并移出同名表，避免历史数据与新数据冲突。
