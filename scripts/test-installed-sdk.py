"""Offline installation smoke for staged, unpublished SDK artifacts."""
import os
import hashlib
import json
import tarfile
import zipfile
import pathlib
import shutil
import subprocess
import sys
import tempfile
from package_integrity import binary_name, verify_artifacts, verify_installed_binary

ROOT = pathlib.Path(__file__).resolve().parents[1]
ARTIFACTS = ROOT / "dist" / "sdk"
NPM = shutil.which("npm")
NODE = shutil.which("node")

def run(args, cwd, env=None):
    subprocess.run([str(a) for a in args], cwd=cwd, env=env, check=True, timeout=120)

def verify_notice_archives(tarballs, wheel, expected):
    assert expected and "inventory.json" in expected
    found = 0
    for path in tarballs:
        with tarfile.open(path, "r:gz") as archive:
            prefix = "package/third-party-notices/"
            members = [m for m in archive.getmembers() if m.isfile() and m.name.startswith(prefix)]
            if not members:
                continue
            found += 1
            assert len(members) == len(expected)
            actual = {m.name[len(prefix):]: hashlib.sha256(archive.extractfile(m).read()).hexdigest() for m in members}
            assert actual == expected, "Native npm notices missing or changed"
    assert found == 1, "Expected one native npm notice bundle"
    verify_wheel_notices(wheel, expected)
    print("Both native archives contain the byte-exact reviewed notice bundle", flush=True)

def verify_wheel_notices(wheel, expected):
    # Wheel .data/purelib and .data/platlib are spread into the installed
    # package directory by pip. Native wheels may place pure Python package
    # files there even when Root-Is-Purelib is false.
    stem = pathlib.Path(wheel).stem.rsplit("-", 3)[0]
    assert stem.startswith("tg_sandbox-"), "Unexpected wheel distribution"
    root = "tg_sandbox/third_party_notices/"
    prefixes = [root, stem + ".data/purelib/" + root, stem + ".data/platlib/" + root]
    with zipfile.ZipFile(wheel) as archive:
        actual = {}
        locations = set()
        candidates = [n for n in archive.namelist() if "third_party_notices/" in n and not n.endswith("/")]
        for name in candidates:
            prefix = next((p for p in prefixes if name.startswith(p)), None)
            assert prefix is not None, f"Unexpected wheel notice location: {name}"
            filename = name[len(prefix):]
            assert filename in expected and filename not in actual, f"Unexpected or duplicate wheel notice: {name}"
            actual[filename] = hashlib.sha256(archive.read(name)).hexdigest()
            locations.add(prefix)
        assert len(locations) == 1 and actual == expected, (
            f"Wheel notices missing or changed: expected {len(expected)}, found {len(actual)}; "
            f"archive notice paths: {candidates}; missing: {sorted(set(expected)-set(actual))}"
        )
        print(f"Verified {len(actual)} wheel notices at {next(iter(locations))}", flush=True)

def verify_project_license_archives(tarballs, wheel):
    expected = (ROOT / "LICENSE").read_bytes()
    scope = (ROOT / "sdk" / "node" / "PROJECT-LICENSE.md").read_bytes()
    for path in tarballs:
        with tarfile.open(path, "r:gz") as archive:
            for name, data in (("package/LICENSE", expected), ("package/PROJECT-LICENSE.md", scope)):
                matches = [m for m in archive.getmembers() if m.name == name]
                assert len(matches) == 1 and matches[0].isfile()
                assert archive.extractfile(matches[0]).read() == data, name
            meta = json.load(archive.extractfile("package/package.json"))
            assert meta["private"] is True
            assert meta["license"] == ("SEE LICENSE IN PROJECT-LICENSE.md" if meta["name"].startswith("@tg-sandbox/runtime-") else "Apache-2.0")
    with zipfile.ZipFile(wheel) as archive:
        names = archive.namelist()
        licenses = [n for n in names if n.endswith(".dist-info/LICENSE") or n.endswith(".dist-info/licenses/LICENSE")]
        scopes = [n for n in names if n.endswith("tg_sandbox/PROJECT-LICENSE.md")]
        assert len(licenses) == len(scopes) == 1, (licenses, scopes)
        assert archive.read(licenses[0]) == expected
        assert archive.read(scopes[0]) == scope
        meta = [n for n in names if n.endswith(".dist-info/METADATA")]
        assert len(meta) == 1
        assert b"Apache-2.0 for TG Sandbox project code" in archive.read(meta[0])
    print("Project license and scoped licensing metadata verified in all three archives", flush=True)


def main():
    manifest = json.loads((ARTIFACTS / "manifest.json").read_text(encoding="utf-8"))
    verify_artifacts(ARTIFACTS, manifest)
    print("Artifact and embedded runtime hashes verified", flush=True)
    expected = manifest["third_party_notice_sha256"]
    wheels = list(ARTIFACTS.glob("*.whl"))
    assert len(wheels) == 1
    verify_notice_archives(sorted(ARTIFACTS.glob("*.tgz")), wheels[0], expected)
    verify_project_license_archives(sorted(ARTIFACTS.glob("*.tgz")), wheels[0])
    env = dict(os.environ)
    env.pop("PYTHONPATH", None)
    env.pop("TG_SANDBOX_BINARY", None)
    with tempfile.TemporaryDirectory(prefix="tg-sdk-install-") as temp:
        work = pathlib.Path(temp)
        node_dir = work / "node"
        node_dir.mkdir()
        (node_dir / "package.json").write_text('{"private":true}', encoding="utf-8")
        tarballs = sorted(ARTIFACTS.glob("*.tgz"))
        assert len(tarballs) == 2, "Expected SDK and native runtime tarballs"
        run([NPM, "install", "--offline", "--ignore-scripts", "--no-audit", "--no-fund", *tarballs], node_dir, env)
        runtime_dir = node_dir / "node_modules" / "@tg-sandbox" / f"runtime-{manifest['node_platform']}-{manifest['node_arch']}"
        verify_installed_binary(runtime_dir / "bin" / binary_name(manifest), manifest)
        run([NODE, "-e", """
const assert=require('node:assert/strict');
const {Sandbox}=require('tg-sandbox');
(async()=>{const s=await Sandbox.start();try{
  assert.equal((await s.botApi('getMe')).is_bot,true);
  await s.sendMessage('/start');
  assert.equal((await s.messages())[0].text,'/start');
  const esm=await import('tg-sandbox');
  assert.equal(esm.Sandbox,Sandbox);
  assert.equal(typeof (await import('tg-sandbox/webapp')).installWebApp,'function');
  assert.equal(typeof (await import('tg-sandbox/browser')).launchMiniAppBrowser,'function');
}finally{await s.stop()}})().catch(e=>{console.error(e.message);process.exitCode=1});
"""], node_dir, env)
        installed = node_dir / "node_modules" / "@tg-sandbox" / f"runtime-{manifest['node_platform']}-{manifest['node_arch']}" / "third-party-notices"
        assert {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in installed.iterdir()} == expected
        print("Installed npm SDK: bundled runtime, CJS/ESM, command roundtrip and notices passed", flush=True)
        venv = work / "venv"
        run([sys.executable, "-m", "venv", venv], work, env)
        python = venv / ("Scripts/python.exe" if os.name == "nt" else "bin/python")
        wheels = list(ARTIFACTS.glob("*.whl"))
        assert len(wheels) == 1
        run([python, "-m", "pip", "install", "--no-index", "--no-deps", wheels[0]], work, env)
        package_dir = pathlib.Path(subprocess.check_output([str(python), "-c", "import tg_sandbox; from pathlib import Path; print(Path(tg_sandbox.__file__).parent)"], text=True).strip())
        verify_installed_binary(package_dir / "bin" / binary_name(manifest), manifest)
        run([python, "-c", """
from tg_sandbox import Sandbox
for session in range(3):
    with Sandbox.start() as s:
        for _ in range(30):
            assert s.bot_api("getMe")["is_bot"]
        s.send_message("/start")
        assert [m["text"] for m in s.messages()] == ["/start"]
        print(f"Installed wheel session {session + 1}: 30 reads and one mutation passed", flush=True)
"""], work, env)
        installed = pathlib.Path(subprocess.check_output([str(python), "-c", "import tg_sandbox; from pathlib import Path; print(Path(tg_sandbox.__file__).parent / 'third_party_notices')"], text=True).strip())
        assert {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in installed.iterdir()} == expected
        print("Installed Python wheel: bundled runtime, command roundtrip and notices passed", flush=True)

if __name__ == "__main__":
    main()
