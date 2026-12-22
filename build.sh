#!/usr/bin/env bash
# 服务端打包：交叉编译到目标平台，并把运行时所需文件整理到 dist
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
out_name="dist"

while [[ $# -gt 0 ]]; do
	case "$1" in
		-o|--output) out_name="${2:?--output 需要目录参数}"; shift 2 ;;
		-h|--help) echo "用法: $0 [-o 输出目录]"; exit 0 ;;
		*) echo "未知参数: $1" >&2; exit 1 ;;
	esac
done

out="$root/$out_name"
rm -rf "$out"
mkdir -p "$out/bin" "$out/conf"

(
	cd "$root"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build -trimpath -ldflags="-w -s" -o "$out/bin/music-score-server" ./cmd
)

cp "$root/conf/config.production.yaml" "$out/conf/"
cp "$root/Dockerfile" "$root/.dockerignore" "$out/"

size="$(wc -c < "$out/bin/music-score-server" | tr -d '[:space:]')"
echo "打包完成：$out (linux/amd64)，$size 字节"
(cd "$out" && find . -type f | sort | sed 's|^\./|  |')
