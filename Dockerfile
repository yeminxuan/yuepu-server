FROM alpine:3.22

WORKDIR /app

COPY bin/music-score-server ./bin/music-score-server
COPY conf/config.production.yaml ./conf/config.production.yaml

RUN chmod 755 ./bin/music-score-server

ENV TZ=Asia/Shanghai \
    RUN_MODE=production \
    GIN_MODE=release

EXPOSE 9102

ENTRYPOINT ["/app/bin/music-score-server"]