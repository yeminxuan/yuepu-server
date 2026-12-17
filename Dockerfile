FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/server ./server
COPY conf/config.docker.yaml ./conf/config.production.yaml
ENV RUN_MODE=production GIN_MODE=release SERVER_PORT=9308
USER 65532:65532
EXPOSE 9308
ENTRYPOINT ["/app/server"]
