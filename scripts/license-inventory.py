"""Collect candidate license/notice files for the actual linked Go modules.

Review evidence only, not a license-compliance certification or a release step.
"""
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import subprocess
import sys
from license_context import collect_context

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

def local_path(root, name):
    """Resolve a selected relative source path without traversing symlinks."""
    rel = PurePosixPath(name)
    if not name or rel.is_absolute() or not rel.parts or ".." in rel.parts or "\\" in name or ":" in name:
        raise ValueError("invalid selected source path")
    root = Path(root).resolve()
    path = root.joinpath(*rel.parts)
    if not path.resolve().is_relative_to(root) or any(
            root.joinpath(*rel.parts[:i]).is_symlink() for i in range(1, len(rel.parts) + 1)):
        raise ValueError("selected source path escapes its root or is a symlink")
    return path

def selected_stdlib_notices(goroot, graph, dest):
    """Collect notice candidates in selected standard package directories/ancestors."""
    goroot = Path(goroot).resolve()
    dest = Path(dest)
    directories = set()
    for row in graph:
        if not row["standard"]:
            continue
        name = "src/" + row["import_path"]
        if "testdata" in PurePosixPath(name).parts:
            raise ValueError("selected standard package is in testdata")
        path = local_path(goroot, name)
        if not path.is_dir():
            raise ValueError("selected standard package directory unavailable")
        while path != goroot:
            directories.add(path.relative_to(goroot).as_posix())
            path = path.parent
    records = []
    total = 0
    for name in sorted(directories):
        rows = copy_candidates(local_path(goroot, name), dest / name)
        for row in rows:
            total += row["bytes"]
            if total > MAX_TOTAL:
                raise ValueError("standard library notice evidence exceeds bounds")
            records.append({**row, "file": name + "/" + row["file"]})
    return records

# Markers are review leads only. A reference to a license, code generator,
# C library, or project name is not proof of the license of linked code.
PROVENANCE_MARKERS = {
    "gnu-license": (b"gnu general public license", b"gnu lesser general public license",
                    b"gnu library general public license", b"gnu lgpl", b"spdx-license-identifier: gpl",
                    b"spdx-license-identifier: lgpl"),
    "musl": (b"musl",),
    "glibc": (b"glibc", b"gnu c library"),
    "public-domain": (b"public domain", b"public-domain"),
    "generated": (b"code generated", b"generated by", b"generated from"),
    "copyright": (b"copyright", b"spdx-license-identifier"),
}
MAX_SOURCE_FILE = 64 * 1024 * 1024
MAX_SOURCE_TOTAL = 512 * 1024 * 1024

def selected_source_provenance(root, module, graph):
    """Hash selected files and count bounded license/provenance marker positions."""
    root = Path(root).resolve()
    records = []
    seen = set()
    total = 0
    for row in graph:
        if row.get("module") != module:
            continue
        package = row["import_path"]
        if package != module and not package.startswith(module + "/"):
            raise ValueError("selected import path does not match module")
        relative_package = package[len(module):].lstrip("/")
        for filename in row["selected_files"]:
            if not filename or filename.startswith("/") or ".." in PurePosixPath(filename).parts:
                raise ValueError("invalid selected file")
            name = (relative_package + "/" if relative_package else "") + filename
            if name in seen:
                continue
            seen.add(name)
            path = local_path(root, name)
            if not path.is_file():
                raise ValueError("selected source file unavailable")
            size = path.stat().st_size
            total += size
            if size > MAX_SOURCE_FILE or total > MAX_SOURCE_TOTAL:
                raise ValueError("selected source evidence exceeds bounds")
            digest = hashlib.sha256()
            markers = {}
            length = 0
            with path.open("rb") as stream:
                for number, line in enumerate(stream, 1):
                    length += len(line)
                    if length > size:
                        raise ValueError("selected source changed during review")
                    digest.update(line)
                    lower = line.lower()
                    for label, patterns in PROVENANCE_MARKERS.items():
                        if any(pattern in lower for pattern in patterns):
                            item = markers.setdefault(label, {"count": 0, "first_lines": []})
                            item["count"] += 1
                            if len(item["first_lines"]) < 12:
                                item["first_lines"].append(number)
            if length != size:
                raise ValueError("selected source changed during review")
            records.append({"file": name, "bytes": size, "sha256": digest.hexdigest(), "markers": markers})
    return sorted(records, key=lambda row: row["file"])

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
    # Selected notices are subject to the reviewed native bundle fingerprint.
    # Generated source contexts remain separate manual-review evidence.
    inventory["stdlib_notice_candidates"] = selected_stdlib_notices(goroot, graph, dest / "stdlib-review")
    provenance = {}
    contexts = {}
    for index, (name, version) in enumerate(sorted(modules.items())):
        metadata = json.loads(go("mod", "download", "-json", name + "@" + version["version"], env=env))
        if metadata.get("Error") or metadata.get("Path") != name or metadata.get("Version") != version["version"] or metadata.get("Sum") != version["sum"]:
            raise ValueError("module checksum mismatch")
        directory = metadata.get("Dir")
        if not directory or not Path(directory).is_dir():
            raise ValueError("module source unavailable")
        key = f"module-{index:03d}"
        candidates = copy_candidates(Path(directory), dest / key, recursive=True)
        if name in {"modernc.org/libc", "modernc.org/sqlite"}:
            provenance[name] = selected_source_provenance(Path(directory), name, graph)
            contexts[name] = {"version": version["version"], "sum": version["sum"], "files": [
                {"file": row["file"], **collect_context(local_path(directory, row["file"]), row)}
                for row in provenance[name] if "gnu-license" in row["markers"]
            ]}
        inventory["modules"].append({"path": name, **version, "directory": key,
                                     "candidates": candidates, "review_required": True})
    (dest / "selected-source-provenance.json").write_text(json.dumps(provenance, indent=2) + "\n", encoding="utf-8")
    (dest / "selected-license-context.json").write_text(json.dumps(contexts, indent=2) + "\n", encoding="utf-8")
    (dest / "inventory.json").write_text(json.dumps(inventory, indent=2) + "\n", encoding="utf-8")
    print(f"Collected notice candidates for {len(modules)} linked modules; review required")

if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: license-inventory.py BINARY NEW_OUTPUT_DIR")
    collect(Path(sys.argv[1]), Path(sys.argv[2]))
