"""为存档应用生成所选转换能力实际读取的表，并交回几何生成器可复用的方块状态。"""

from pathlib import Path
import json
import runpy
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
BLOCKS = HERE.parents[1] / "neomega-blocks"

# 每行对应 conversiondata.Loader 的一组运行时输入。方块主题还可能产生仅供烘焙的中间表。
BLOCKS_TO_JAVA = {
    "bedrock_default_properties.json", "bedrock_hash_to_block.bin", "bedrock_block_upgrades.bin",
    "bedrock_hash_to_java_hash.bin", "java_hash_to_block.bin",
}
SCHEMA = "java_block_schema.list"
GROUPS = {
    "bedrock-to-java-blocks": ({"block-updater", "bedrock-to-java"}, BLOCKS_TO_JAVA, set()),
    "bedrock-to-java-chunk": (
        {"block-updater", "bedrock-to-java", "legacy-aux", "java-schema"},
        BLOCKS_TO_JAVA | {SCHEMA, "bedrock_legacy_name_aux_to_hash.bin", "bedrock_legacy_palette_by_hash.bin"},
        {"items", "patterns", "biomes", "entities"},
    ),
    "java-to-bedrock-chunk": (
        {"java-to-bedrock", "java-schema"},
        {SCHEMA, "java_default_properties.json", "bedrock_hash_to_block.bin", "java_hash_to_bedrock_hash.bin"},
        {"items", "patterns", "biomes", "entities"},
    ),
    "structure": ({"schematic"}, {"schematic_id_meta_to_java_block.json.gz"}, {"biomes"}),
    "java-schema": ({"java-schema"}, {SCHEMA}, set()),
    "java-block-states": (
        {"java-schema", "canon", "block-updater"},
        {SCHEMA, "java_states.list", "java_compatibility.list", "java_default_properties.json"},
        set(),
    ),
}


def generate(*, java: str, bedrock: str, mappings: dict, groups: set[str], out: Path, work: Path) -> Path:
    """把所选能力的表和来源声明交付到 out，返回完整方块生成目录供下游复用。"""
    block_topics: set[str] = set()
    runtime_files: set[str] = set()
    mapping_topics: set[str] = set()
    for group in groups:
        topics, files, nonblocks = GROUPS[group]
        block_topics.update(topics)
        runtime_files.update(files)
        mapping_topics.update(nonblocks)

    states = work / "blocks"
    command = [
        "uv", "run", "--locked", "--project", BLOCKS, "python",
        BLOCKS / "resourcegen/generate.py",
        "--java", java, "--bedrock", bedrock, "--out", states,
    ]
    for topic in sorted(block_topics):
        command.extend(["--topic", topic])
    subprocess.run(command, check=True)
    out.mkdir(parents=True, exist_ok=True)
    for name in runtime_files:
        shutil.copyfile(states / name, out / name)
    notice = BLOCKS / "resourcegen/pymc"
    shutil.copyfile(notice / "LICENSE", out / "LICENSE")
    shutil.copyfile(notice / "NOTICE.md", out / "blocks-NOTICE.md")
    if mapping_topics:
        lock = work / "mappings.lock.json"
        lock.write_text(json.dumps(mappings))
        build_mappings = runpy.run_path(str(HERE / "generate.py"))["generate"]
        build_mappings(
            lock=lock,
            topics=sorted(mapping_topics),
            out=out,
            source_dir=None,
            schema=None,
            work=work,
        )
        shutil.copyfile(HERE / "NOTICE.md", out / "mappings-NOTICE.md")
    return states
