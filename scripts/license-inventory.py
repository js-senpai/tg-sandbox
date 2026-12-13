"""Collect candidate license/notice files for the actual linked Go modules.

Review evidence only, not a license-compliance certification or a release step.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]
LICENSE_NAME = re.compile(r"^(LICENSE|LICENCE|COPYING|COPYRIGHT|NOTICE|PATENTS|AUTHORS)(?:[._-].*)?$", re.I)
MAX_FILE = 1024 * 1024
MAX_TOTAL = 16 * 1024 * 1024

def go(*args, env=None):
    return subprocess.check_output(["go", *map(str, args)], cwd=ROOT, env=env, text=True, encoding="utf-8", timeout=180)

def dependencies(build_info):
    modules = {}
    for line in build_info.splitlines()[1:]:
        parts = line.strip().split("\t")
        if parts[0] == "=>":
            raise ValueError("replacement module requires manual review")
        if parts[0] != "dep":
            continue
        if len(parts) != 4 or not parts[3].startswith("h1:"):
            raise ValueError("unverified module in binary metadata")
        _, name, version, checksum = parts
        if name in modules or not name or not version:
            raise ValueError("invalid module metadata")
        modules[name] = {"version": version, "sum": checksum}
    if not modules:
        raise ValueError("no linked module metadata")
    return modules

def copy_candidates(source, dest, *, recursive=False):
    source = Path(source)
    files = source.rglob("*") if recursive else source.iterdir()
    records = []
    total = 0
    for path in sorted(files):
        if not LICENSE_NAME.fullmatch(path.name) or path.is_symlink() or not path.is_file():
            continue
        rel = path.relative_to(source)
        if any((source / Path(*rel.parts[:i])).is_symlink() for i in range(1, len(rel.parts))):
            continue
        size = path.stat().st_size
        total += size
        if not 0 < size <= MAX_FILE or total > MAX_TOTAL:
            raise ValueError("license inventory exceeds bounds")
        out = dest / rel
        out.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(path, out)
        records.append({"file": rel.as_posix(), "sha256": hashlib.sha256(out.read_bytes()).hexdigest(), "bytes": size})
    return records

def package_graph(raw):
    """Project go list -deps output without machine-specific source paths."""
    decoder = json.JSONDecoder()
    result = []
    while raw.strip():
        obj, end = decoder.raw_decode(raw.lstrip())
        raw = raw.lstrip()[end:]
        module = obj.get("Module") or {}
        files = sorted({name for field in ("GoFiles", "CgoFiles", "CFiles", "CXXFiles",
                       "MFiles", "HFiles", "FFiles", "SFiles", "SwigFiles",
                       "SwigCXXFiles", "SysoFiles", "EmbedFiles")
                        for name in obj.get(field, [])})
        result.append({"import_path": obj["ImportPath"], "module": module.get("Path"),
                       "version": module.get("Version"), "standard": bool(obj.get("Standard")),
                       "selected_files": files})
    if not result:
        raise ValueError("empty package graph")
    return sorted(result, key=lambda row: row["import_path"])

def collect(binary, dest):
    dest = Path(dest)
    if dest.exists():
        raise ValueError("review output must not already exist")
    dest.mkdir(parents=True)
    info = go("version", "-m", binary)
    modules = dependencies(info)
    env = dict(os.environ, GOTOOLCHAIN="local")
    inventory = {"scope": "candidate notices from linked modules; manual review required",
                 "compiler": go("env", "GOVERSION", env=env).strip(),
                 "build_info": info.splitlines()[1:],
                 "modules": []}
    # Match the packaged pure-Go build flags. This records selected package
    # files, not a proof of the provenance of every translated C fragment.
    graph_env = dict(env, CGO_ENABLED="0")
    graph = package_graph(go("list", "-deps", "-json", "./cmd/sandbox", env=graph_env))
    (dest / "package-graph.json").write_text(json.dumps(graph, indent=2) + "\n", encoding="utf-8")
    inventory["package_count"] = len(graph)
    inventory["testdata_selected"] = [
        {"import_path": row["import_path"], "file": filename}
        for row in graph for filename in row["selected_files"]
        if "testdata" in row["import_path"].split("/") or "testdata" in filename.replace("\\", "/").split("/")
    ]
    goroot = Path(go("env", "GOROOT", env=env).strip())
    inventory["go_toolchain"] = copy_candidates(goroot, dest / "go-toolchain")
    if not any(row["file"] == "LICENSE" for row in inventory["go_toolchain"]):
        raise ValueError("Go license missing")
    for index, (name, version) in enumerate(sorted(modules.items())):
        metadata = json.loads(go("mod", "download", "-json", name + "@" + version["version"], env=env))
        if metadata.get("Error") or metadata.get("Path") != name or metadata.get("Version") != version["version"] or metadata.get("Sum") != version["sum"]:
            raise ValueError("module checksum mismatch")
        directory = metadata.get("Dir")
        if not directory or not Path(directory).is_dir():
            raise ValueError("module source unavailable")
        key = f"module-{index:03d}"
        candidates = copy_candidates(Path(directory), dest / key, recursive=True)
        inventory["modules"].append({"path": name, **version, "directory": key,
                                     "candidates": candidates, "review_required": True})
    (dest / "inventory.json").write_text(json.dumps(inventory, indent=2) + "\n", encoding="utf-8")
    print(f"Collected notice candidates for {len(modules)} linked modules; review required")

if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: license-inventory.py BINARY NEW_OUTPUT_DIR")
    collect(Path(sys.argv[1]), Path(sys.argv[2]))
