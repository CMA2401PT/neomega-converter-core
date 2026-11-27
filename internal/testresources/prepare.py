"""并行运行多个 Go 测试包时，在当前工作副本共用一次资源生成。"""

import os
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
CORE = HERE.parents[1]
OUT = HERE / "generated"
OUT.mkdir(exist_ok=True)
# 每个测试进程都可以请求这批数据。操作系统会在生成进程退出时释放锁。
with (OUT / "lock").open("a+b") as lock:
    if os.name == "nt":
        import msvcrt
        import time

        while True:
            try:
                lock.seek(0)
                msvcrt.locking(lock.fileno(), msvcrt.LK_NBLCK, 1)
                break
            except OSError:
                time.sleep(1)
    else:
        import fcntl

        fcntl.flock(lock, fcntl.LOCK_EX)
    blocks = CORE.parent / "neomega-blocks"
    sources = [
        Path(__file__),
        CORE / "examples/mappings.lock.json",
        CORE.parent / "neomega-blocks/uv.lock",
    ]
    for directory in [
        CORE / "resourcegen",
        CORE / "mapping",
        CORE.parent / "neomega-blocks/resourcegen",
    ]:
        sources.extend(
            p
            for p in directory.rglob("*")
            if p.is_file() and "__pycache__" not in p.parts
        )
    stamp = OUT / "ready"
    if not stamp.exists() or any(
        p.stat().st_mtime_ns > stamp.stat().st_mtime_ns for p in sources
    ):
        # 集成测试同时覆盖两个转换方向、修复器属性域和旧原理图。
        subprocess.run(
            [
                "uv",
                "run",
                "--locked",
                "--project",
                blocks,
                "python",
                blocks / "resourcegen/generate.py",
                "--java",
                "26.3",
                "--bedrock",
                "26.60",
                "--out",
                OUT,
            ],
            check=True,
        )
        subprocess.run(
            [
                sys.executable,
                CORE / "resourcegen/generate.py",
                "--lock",
                CORE / "examples/mappings.lock.json",
                "--out",
                OUT,
            ],
            check=True,
        )
        stamp.touch()
