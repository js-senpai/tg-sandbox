"""Stage byte-exact, reviewed third-party notices for unpublished native artifacts."""
import hashlib
import json
from pathlib import Path, PurePosixPath
import sys

# Fingerprints of the complete reviewed candidate inventories from run 49126756221.
# This is a release-review gate, not a claim that all embedded code is cleared.
REVIEWED = {
    "linux/amd64": "85c25e168753c9dbc9a11f6bf25aa1f5e43b889eb97e2ae0b99e08f427198d2c",
    "darwin/arm64": "15c1a929828b710535bd832f87463c2a3269dfc5b1bcf88f8e0013a7713e66bc",
    "windows/amd64": "75e9703305bcd06f9f4fed68742811c16614852ce89eaad8e3ba8729e7277a8b",
}

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def file_map(rows):
    result = {}
    for row in rows:
        name = row["file"]
        if name in result:
            raise ValueError("duplicate notice candidate")
        result[name] = row["sha256"]
    return result

def fingerprint(obj):
    modules = {}
    for module in obj["modules"]:
        key = module["path"] + "@" + module["version"]
        if key in modules:
            raise ValueError("duplicate linked module")
        modules[key] = {"sum": module["sum"], "files": file_map(module["candidates"])}
    canon = {"compiler": obj["compiler"], "go_toolchain": file_map(obj["go_toolchain"]), "modules": modules,
             "stdlib": file_map(obj["stdlib_notice_candidates"])}
    return sha(json.dumps(canon, sort_keys=True, separators=(",", ":")).encode("utf-8"))

def stage(root, out, obj, expected):
    root, out = Path(root), Path(out)
    if out.exists() or obj["testdata_selected"] or fingerprint(obj) != expected:
        raise ValueError("unreviewed notice inventory or selected testdata")
    contents = {}
    manifest = {"status": "unpublished development notice bundle; not legal clearance",
                "compiler": obj["compiler"], "inventory_sha256": expected,
                "go_toolchain": [], "stdlib_candidates": [], "modules": []}
    def add(directory, rows):
        records = []
        for row in rows:
            name = row["file"]
            path = PurePosixPath(name)
            if path.is_absolute() or ".." in path.parts or "\\" in name:
                raise ValueError("invalid notice candidate path")
            source = root / directory / path
            if not source.is_file() or source.is_symlink() or not source.resolve().is_relative_to(root.resolve()):
                raise ValueError("invalid notice source")
            raw = source.read_bytes()
            if len(raw) != row["bytes"] or sha(raw) != row["sha256"]:
                raise ValueError("notice bytes changed")
            if "testdata" in path.parts:
                continue
            dest = directory + "__" + "__".join(path.parts)
            if dest in contents:
                raise ValueError("notice filename collision")
            contents[dest] = raw
            records.append({"source": name, "file": dest, "sha256": sha(raw)})
        return records
    manifest["go_toolchain"] = add("go-toolchain", obj["go_toolchain"])
    manifest["stdlib_candidates"] = add("stdlib-review", obj["stdlib_notice_candidates"])
    for index, module in enumerate(sorted(obj["modules"], key=lambda m: m["path"])):
        directory = f"module-{index:03d}"
        if module["directory"] != directory:
            raise ValueError("unexpected module directory")
        manifest["modules"].append({"path": module["path"], "version": module["version"],
                                     "sum": module["sum"], "files": add(directory, module["candidates"])})
    contents["inventory.json"] = (json.dumps(manifest, indent=2) + "\n").encode("utf-8")
    contents["README.txt"] = (
        "Third-party notices preserved from the reviewed native module and selected standard library inventories.\n"
        "These development artifacts are unpublished; the project license, generated code provenance,\n"
        "complete notice coverage and public redistribution approval remain release gates.\n"
        "Conditional notices are preserved as candidates; inclusion does not establish linked code.\n"
        "See inventory.json for exact source names and hashes.\n"
    ).encode("utf-8")
    out.mkdir(parents=True)
    for name, raw in sorted(contents.items()):
        (out / name).write_bytes(raw)
    return {name: sha(raw) for name, raw in sorted(contents.items())}

if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("usage: native-notices.py REVIEW_DIR NEW_OUTPUT_DIR GOOS/GOARCH")
    root, out, target = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
    if target not in REVIEWED:
        raise SystemExit("native notice review required for target " + target)
    obj = json.loads((root / "inventory.json").read_text(encoding="utf-8"))
    stage(root, out, obj, REVIEWED[target])
