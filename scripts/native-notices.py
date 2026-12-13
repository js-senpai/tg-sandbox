"""Stage byte-exact, reviewed third-party notices for unpublished native artifacts."""
import hashlib
import json
from pathlib import Path, PurePosixPath
import sys

# Fingerprints of the complete reviewed candidate inventories from run 49116433624.
# This is a release-review gate, not a claim that all embedded code is cleared.
REVIEWED = {
    "linux/amd64": "39e897dfe86e181aa96796410b9a419487ba85bbbad74f35e84042031f9910a0",
    "darwin/arm64": "98a9f6793bfb3b7a83ade759cc2d2f726d23d8139303cff8c413f69b4e16cab0",
    "windows/amd64": "d9c1e7ba21ad74094039479d43671f0e59de4604e482ccf7d7c2aa2e611110a9",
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
    canon = {"compiler": obj["compiler"], "go_toolchain": file_map(obj["go_toolchain"]), "modules": modules}
    return sha(json.dumps(canon, sort_keys=True, separators=(",", ":")).encode("utf-8"))

def stage(root, out, obj, expected):
    root, out = Path(root), Path(out)
    if out.exists() or obj["testdata_selected"] or fingerprint(obj) != expected:
        raise ValueError("unreviewed notice inventory or selected testdata")
    contents = {}
    manifest = {"status": "unpublished development notice bundle; not legal clearance",
                "compiler": obj["compiler"], "inventory_sha256": expected,
                "go_toolchain": [], "modules": []}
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
    for index, module in enumerate(sorted(obj["modules"], key=lambda m: m["path"])):
        directory = f"module-{index:03d}"
        if module["directory"] != directory:
            raise ValueError("unexpected module directory")
        manifest["modules"].append({"path": module["path"], "version": module["version"],
                                     "sum": module["sum"], "files": add(directory, module["candidates"])})
    contents["inventory.json"] = (json.dumps(manifest, indent=2) + "\n").encode("utf-8")
    contents["README.txt"] = (
        "Third-party notices preserved from the reviewed native module inventory.\n"
        "These development artifacts are unpublished; the project license, generated code provenance,\n"
        "additional standard library notices and public redistribution approval remain release gates.\n"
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
