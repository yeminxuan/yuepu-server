# 运行时镜像：构建上下文只需 bin/music-score-server 与 conf/，二进制在包外预先编译好
FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY bin/music-score-server ./bin/music-score-server
COPY conf/config.production.yaml ./conf/config.production.yaml
RUN chmod 755 ./bin/music-score-server
ENV RUN_MODE=production GIN_MODE=release SERVER_PORT=9102
USER 65532:65532
EXPOSE 9102
ENTRYPOINT ["/app/bin/music-score-server"]
