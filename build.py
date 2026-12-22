#!/usr/bin/env python3
"""服务端打包：交叉编译到目标平台，并把运行时所需文件整理到 dist。"""

import argparse
import os
import shutil
import subprocess

ROOT = os.path.dirname(os.path.abspath(__file__))
BINARY = "music-score-server"


def main():
    parser = argparse.ArgumentParser(description="打包服务端到 dist 目录")
    parser.add_argument("-o", "--output", default="dist", help="输出目录，默认 dist")
    args = parser.parse_args()

    out = os.path.join(ROOT, args.output)
    if os.path.isdir(out):
        shutil.rmtree(out)
    for name in ("bin", "conf"):
        os.makedirs(os.path.join(out, name))

    env = dict(os.environ, CGO_ENABLED="0", GOOS="linux", GOARCH="amd64")
    target = os.path.join(out, "bin", BINARY)
    subprocess.run(
        ["go", "build", "-trimpath", "-ldflags=-w -s", "-o", target, "./cmd"],
        cwd=ROOT,
        env=env,
        check=True,
    )

    shutil.copy2(os.path.join(ROOT, "conf", "config.production.yaml"), os.path.join(out, "conf"))
    for name in ("Dockerfile", ".dockerignore"):
        shutil.copy2(os.path.join(ROOT, name), out)

    print(f"打包完成：{out} (linux/amd64)，{os.path.getsize(target)} 字节")
    for current, _, files in os.walk(out):
        for name in sorted(files):
            print("  " + os.path.relpath(os.path.join(current, name), out))


if __name__ == "__main__":
    main()
