"""Stage native, unpublished npm/Python artifacts for the current host."""
import hashlib
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
OUT = ROOT / "dist" / "sdk"
NPM = shutil.which("npm")
NODE = shutil.which("node")

def run(args, cwd=ROOT, env=None):
    subprocess.run([str(a) for a in args], cwd=cwd, env=env, check=True, timeout=180)

def main():
    if OUT.exists() and any(OUT.iterdir()):
        raise RuntimeError("dist/sdk is not empty; use a clean build directory")
    OUT.mkdir(parents=True, exist_ok=True)
    goos, goarch, goversion = subprocess.check_output(["go", "env", "GOOS", "GOARCH", "GOVERSION"], text=True).splitlines()
    nodeos, nodearch = subprocess.check_output([NODE, "-p", "process.platform+' '+process.arch"], text=True).split()
    expected = {"linux":"linux", "darwin":"darwin", "windows":"win32"}
    arches = {"amd64":"x64", "arm64":"arm64"}
    if expected.get(goos) != nodeos or arches.get(goarch) != nodearch:
        raise RuntimeError("Go and Node target mismatch or unsupported target")
    tag_arch = "x86_64" if goarch == "amd64" else "arm64"
    if goos == "linux":
        wheel_tag = "linux_" + ("x86_64" if goarch == "amd64" else "aarch64")
    elif goos == "darwin":
        wheel_tag = "macosx_11_0_" + tag_arch
    elif goos == "windows":
        wheel_tag = "win_" + ("amd64" if goarch == "amd64" else "arm64")
    else:
        raise RuntimeError("Unsupported host")
    filename = "sandbox.exe" if goos == "windows" else "sandbox"
    env = dict(os.environ, CGO_ENABLED="0")
    with tempfile.TemporaryDirectory(prefix="tg-sdk-build-") as temp:
        work = pathlib.Path(temp)
        binary = work / filename
        run(["go", "build", "-trimpath", "-o", binary, "./cmd/sandbox"], env=env)
        binary.chmod(0o755)
        review_dir = pathlib.Path(os.environ.get("TG_SANDBOX_LICENSE_REVIEW_DIR", str(work / "license-review")))
        run([sys.executable, ROOT / "scripts" / "license-inventory.py", binary, review_dir], env=env)
        notice_dir = work / "third-party-notices"
        run([sys.executable, ROOT / "scripts" / "native-notices.py", review_dir, notice_dir, f"{goos}/{goarch}"], env=env)
        notice_hashes = {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted(notice_dir.iterdir())}
        node_stage = work / "node-sdk"
        shutil.copytree(ROOT / "sdk" / "node", node_stage, ignore=shutil.ignore_patterns("test", "node_modules"))
        package = json.loads((node_stage / "package.json").read_text(encoding="utf-8"))
        version = package["version"]
        runtime_stage = work / "runtime-package"
        (runtime_stage / "bin").mkdir(parents=True)
        shutil.copy2(binary, runtime_stage / "bin" / filename)
        shutil.copytree(notice_dir, runtime_stage / "third-party-notices")
        shutil.copy2(ROOT / "LICENSE", runtime_stage / "LICENSE")
        shutil.copy2(ROOT / "sdk" / "node" / "PROJECT-LICENSE.md", runtime_stage / "PROJECT-LICENSE.md")
        runtime_name = f"@tg-sandbox/runtime-{nodeos}-{nodearch}"
        (runtime_stage / "package.json").write_text(json.dumps({
            "name":runtime_name, "version":version, "private":True,
            "description":"Unpublished TG Sandbox native runtime",
            "license":"SEE LICENSE IN PROJECT-LICENSE.md",
            "os":[nodeos], "cpu":[nodearch], "files":["bin/", "third-party-notices/", "LICENSE", "PROJECT-LICENSE.md"]
        }), encoding="utf-8")
        run([NPM, "pack", "--ignore-scripts", "--pack-destination", OUT], runtime_stage)
        run([NPM, "pack", "--ignore-scripts", "--pack-destination", OUT], node_stage)
        python_stage = work / "python-sdk"
        shutil.copytree(ROOT / "sdk" / "python", python_stage, ignore=shutil.ignore_patterns("tests", "__pycache__", "*.egg-info", "build", "dist"))
        destination = python_stage / "tg_sandbox" / "bin"
        destination.mkdir()
        shutil.copy2(binary, destination / filename)
        shutil.copytree(notice_dir, python_stage / "tg_sandbox" / "third_party_notices")
        shutil.copy2(ROOT / "sdk" / "node" / "PROJECT-LICENSE.md", python_stage / "tg_sandbox" / "PROJECT-LICENSE.md")
        with (python_stage / "pyproject.toml").open("a", encoding="utf-8") as f:
            f.write("\n[tool.setuptools.package-data]\ntg_sandbox = [\"bin/*\", \"third_party_notices/*\", \"PROJECT-LICENSE.md\"]\n")
        (python_stage / "setup.py").write_text(
            "from setuptools import setup\n"
            "from wheel.bdist_wheel import bdist_wheel\n"
            "class NativeWheel(bdist_wheel):\n"
            "    def finalize_options(self):\n"
            "        super().finalize_options()\n"
            "        self.root_is_pure = False\n"
            "    def get_tag(self):\n"
            f"        return ('py3', 'none', {wheel_tag!r})\n"
            "setup(cmdclass={'bdist_wheel': NativeWheel})\n",
            encoding="utf-8")
        run([sys.executable, "-m", "pip", "wheel", "--no-deps", "--no-build-isolation", "--wheel-dir", OUT, python_stage])
        files = sorted(p for p in OUT.iterdir() if p.is_file())
        manifest = {
            "goos":goos,"goarch":goarch,"go_version":goversion,"node_platform":nodeos,"node_arch":nodearch,
            "python_wheel_tag":wheel_tag, "binary_sha256":hashlib.sha256(binary.read_bytes()).hexdigest(),
            "artifacts":{p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in files},
            "third_party_notice_sha256":notice_hashes,
            "publication":"unpublished development artifacts"
        }
        (OUT / "manifest.json").write_text(json.dumps(manifest,indent=2)+"\n", encoding="utf-8")
        print(f"Staged npm and Python artifacts for {goos}/{goarch}", flush=True)

if __name__ == "__main__":
    main()

