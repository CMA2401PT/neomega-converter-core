"""根据应用选择的版本锁生成独立的 Minecraft 映射文件。"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
BLOCKS = ROOT.parent / "neomega-blocks"
INPUTS = {
    "items": ("items.json",),
    "biomes": ("biomes.json", "biome_id_map.json"),
    "patterns": ("banner_patterns.json",),
    "entities": ("entity_id_map.json",),
}


def generate(
    *,
    lock: Path,
    topics: list[str],
    out: Path,
    source_dir: Path | None,
    schema: Path | None,
    work: Path,
) -> None:
    versions = json.loads(lock.read_text())
    java = versions["java_version"]
    bedrock = versions["bedrock_version"]
    out.mkdir(parents=True, exist_ok=True)
    if "items" in topics and schema is None:
        subprocess.run(
            [
                "uv",
                "run",
                "--locked",
                "--project",
                BLOCKS,
                "python",
                BLOCKS / "resourcegen/generate.py",
                "--java",
                java,
                "--topic",
                "java-schema",
                "--out",
                work,
            ],
            check=True,
        )
        schema = work / "java_block_schema.list"
    for topic in topics:
        inputs = {}
        sources = []
        for source in versions["sources"]:
            files = {
                name: sha
                for name, sha in source["files"].items()
                if name in INPUTS[topic]
            }
            if files:
                sources.append({**source, "files": files})
            for name, sha in files.items():
                if source_dir is None:
                    url = f"https://raw.githubusercontent.com/{source['name']}/{source['commit']}/{name}"
                    raw = subprocess.check_output(
                        [
                            "curl",
                            "--fail",
                            "--silent",
                            "--show-error",
                            "--location",
                            "--retry",
                            "2",
                            url,
                        ]
                    )
                else:
                    raw = (source_dir / source["name"] / name).read_bytes()
                if hashlib.sha256(raw).hexdigest() != sha:
                    raise ValueError(f"{source['name']}/{name} 的内容与版本锁不符")
                inputs[name] = json.loads(raw)
        if missing := set(INPUTS[topic]) - inputs.keys():
            raise ValueError(f"{topic} 的版本锁缺少 {sorted(missing)}")
        request = {
            "topic": topic,
            "java_version": java,
            "bedrock_version": bedrock,
            "sources": sources,
            "inputs": inputs,
        }
        if topic != "biomes":
            rules = ROOT / "resourcegen" / topic / f"{java}-{bedrock}.json"
            request["supplements"] = json.loads(rules.read_text())
        if topic == "items":
            request["schemaPath"] = str(schema.resolve())
        archive = subprocess.run(
            ["go", "run", "./resourcegen"],
            cwd=ROOT,
            check=True,
            input=json.dumps(request).encode(),
            stdout=subprocess.PIPE,
        )
        # 写完再替换，让正在读取资源的程序总能打开完整文件。
        with tempfile.TemporaryDirectory(dir=out) as staging:
            target = Path(staging) / f"{topic}.json.gz"
            with (
                target.open("wb") as dest,
                gzip.GzipFile(filename="", fileobj=dest, mode="wb", mtime=0) as gz,
            ):
                gz.write(archive.stdout)
            target.replace(out / target.name)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--lock", required=True, type=Path)
    parser.add_argument("--topic", action="append", choices=INPUTS)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument(
        "--source-dir", type=Path, help="本地上游根目录，按组织名/仓库名存放"
    )
    parser.add_argument(
        "--schema", type=Path, help="物品校验使用的同版本 Java 方块属性域"
    )
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as temporary:
        generate(
            lock=args.lock,
            topics=args.topic or list(INPUTS),
            out=args.out,
            source_dir=args.source_dir,
            schema=args.schema,
            work=Path(temporary),
        )
