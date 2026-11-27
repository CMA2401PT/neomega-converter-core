"""生成整根区块转换示例所用的方块与非方块表。"""

import argparse
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
CORE = HERE.parents[1]
BLOCKS = CORE.parent / "neomega-blocks"


def generate(out: Path) -> None:
    blocks = [
        "uv",
        "run",
        "--locked",
        "--project",
        BLOCKS,
        "python",
        BLOCKS / "resourcegen/generate.py",
        "--out",
        out,
    ]
    # 状态对齐和旧物品变体只使用源侧的 Bedrock 版本。
    subprocess.run(
        [
            *blocks,
            "--bedrock",
            "26.60",
            "--topic",
            "block-updater",
            "--topic",
            "legacy-aux",
        ],
        check=True,
    )
    # 方向映射选择两侧版本。花盆等规则还会查询目标 Java 的属性域。
    subprocess.run(
        [
            *blocks,
            "--bedrock",
            "26.60",
            "--java",
            "26.3",
            "--topic",
            "bedrock-to-java",
            "--topic",
            "java-schema",
        ],
        check=True,
    )
    subprocess.run(
        [
            sys.executable,
            CORE / "resourcegen/generate.py",
            "--lock",
            HERE.parent / "mappings.lock.json",
            "--out",
            out,
        ],
        check=True,
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, required=True)
    generate(parser.parse_args().out.resolve())
