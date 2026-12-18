"""Build and test source-only registry candidates. Never upload or publish packages."""
import argparse
import hashlib
import json
import os
import platform
import re
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import tomllib
import zipfile
from email.parser import BytesParser
from registry_release_policy import release_versions, RC1_TAG

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "dist" / "registry-preflight"
NPM_FILES = (
    "index.cjs", "index.mjs", "index.d.ts", "webapp.mjs", "webapp.d.ts",
    "browser.mjs", "browser.d.ts", "LICENSE",
)
NPM_KEYWORDS = ("telegram", "telegram-bot", "telegram-bot-api", "bot-testing",
                "emulator", "sandbox", "mock-server", "integration-testing",
                "telegraf", "grammy", "mini-apps", "mcp", "ci")
NPM_DESCRIPTION = "Local Telegram Bot API emulator and testing SDK for Node.js, TypeScript, CI and AI agents."
PY_DESCRIPTION = "Local Telegram Bot API emulator and testing SDK for Python, aiogram, CI and AI agents."
PY_KEYWORDS = ("telegram", "telegram-bot", "telegram-bot-api", "bot-testing", "emulator",
               "sandbox", "mock-server", "integration-testing", "aiogram",
               "python-telegram-bot", "mini-apps", "mcp", "ci")
PY_CLASSIFIERS = ("Programming Language :: Python :: 3",
                  "Topic :: Software Development :: Testing",
                  "Topic :: Software Development :: Libraries :: Python Modules",
                  "License :: OSI Approved :: Apache Software License")
PY_URLS = {"Homepage": "https://tg-sandbox.pages.dev/",
           "Documentation": "https://tg-sandbox.pages.dev/docs/installation/python/",
           "Repository": "https://github.com/js-senpai/tg-sandbox",
           "Issues": "https://github.com/js-senpai/tg-sandbox/issues"}
NPM_VERSION = "0.1.0-rc.1"
PY_VERSION = "0.1.0rc1"
def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def run(args, cwd, env=None):
    subprocess.run([str(a) for a in args], cwd=cwd, env=env, check=True, timeout=300)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def npm_readme(source_tag, release_candidate):
    template = (ROOT / "sdk" / "node" / "registry-description.md").read_text(encoding="utf-8")
    version = release_versions(source_tag)["npm_version"]
    text = (template.replace("@NPM_VERSION@", version)
            .replace("@SOURCE_TAG@", source_tag)
            .replace("@RELEASE_NOTE@", "Use the matching released source." if release_candidate
                     else "Unpublished build-only candidate; installation instructions apply only after publication."))
    require(not re.search(r"@[A-Z_]+@", text), "Unresolved npm README placeholder")
    require("npm install --save-dev tg-sandbox@" + version in text, "README version mismatch")
    require("git clone --branch " + source_tag + " " in text, "README source tag mismatch")
    return text


def python_readme(source_tag, release_candidate):
    template = (ROOT / "sdk" / "python" / "README.registry.md").read_text(encoding="utf-8")
    version = release_versions(source_tag)["python_version"]
    text = (template.replace("@PY_VERSION@", version)
            .replace("@SOURCE_TAG@", source_tag)
            .replace("@RELEASE_NOTE@", "Use the matching released source." if release_candidate
                     else "Unpublished build-only candidate; installation instructions apply only after publication."))
    require(not re.search(r"@[A-Z_]+@", text), "Unresolved Python README placeholder")
    require("python -m pip install tg-sandbox==" + version in text, "Python README version mismatch")
    require("git clone --branch " + source_tag + " " in text, "Python README source tag mismatch")
    return text


def inspect_npm(archive, expected, release_candidate=False):
    with tarfile.open(archive, "r:gz") as tar:
        members = tar.getmembers()
        require(all(m.isfile() for m in members), "npm archive contains non-file entries")
        names = [m.name for m in members]
        require(len(names) == len(set(names)) and set(names) == set(expected), "Unexpected npm archive members")
        for member in members:
            require(tar.extractfile(member).read() == expected[member.name], "npm file differs from staging: " + member.name)
        meta = json.loads(expected["package/package.json"])
        require(meta["name"] == "tg-sandbox" and meta["version"] == NPM_VERSION and meta["private"] is (not release_candidate), "Unexpected npm identity")
        require(not any(k in meta for k in ("dependencies", "optionalDependencies", "peerDependencies", "scripts", "bundledDependencies", "bundleDependencies")), "Unexpected npm dependencies or scripts")
        require(meta["keywords"] == list(NPM_KEYWORDS) and meta["description"] == NPM_DESCRIPTION,
                "Unexpected npm discoverability metadata")
        require(meta["bugs"] == {"url": "https://github.com/js-senpai/tg-sandbox/issues"}, "Unexpected npm issue URL")
        readme = expected["package/README.md"].decode("utf-8")
        require(readme.startswith("# TG Sandbox — Local Telegram Bot API Emulator") and "## Quick start" in readme
                and "## License" in readme and "tg-sandbox@" + NPM_VERSION in readme, "Incomplete npm README")


def inspect_wheel(archive, source, license_bytes, readme):
    prefix = "tg_sandbox-" + PY_VERSION + ".dist-info/"
    required = {"tg_sandbox/__init__.py", prefix + "METADATA", prefix + "WHEEL", prefix + "RECORD", prefix + "top_level.txt"}
    with zipfile.ZipFile(archive) as wheel:
        names = wheel.namelist()
        license_names = {n for n in names if n in {prefix + "LICENSE", prefix + "licenses/LICENSE"}}
        require(len(names) == len(set(names)) and len(license_names) == 1 and set(names) == required | license_names, "Unexpected Python wheel members")
        require(wheel.read("tg_sandbox/__init__.py") == source, "Python source differs from staging")
        require(wheel.read(next(iter(license_names))) == license_bytes, "Python license mismatch")
        meta = BytesParser().parsebytes(wheel.read(prefix + "METADATA"))
        require(meta["Name"] == "tg-sandbox" and meta["Version"] == PY_VERSION and meta["License"] == "Apache-2.0", "Unexpected Python identity")
        require(meta["Summary"] == PY_DESCRIPTION, "Unexpected Python summary")
        require(meta["Description-Content-Type"] == "text/markdown", "Python description must be Markdown")
        payload = meta.get_payload(decode=True).decode("utf-8").replace("\r\n", "\n")
        require(payload.strip() == readme.strip() and "## Quick start" in payload
                and "## License" in payload, "Python wheel description differs from README")
        require(set(re.split(r"[,\s]+", meta["Keywords"])) == set(PY_KEYWORDS), "Unexpected Python keywords")
        require(set(meta.get_all("Classifier", [])) == set(PY_CLASSIFIERS), "Unexpected Python classifiers")
        require(set(meta.get_all("Project-URL", [])) == {name + ", " + url for name, url in PY_URLS.items()},
                "Unexpected Python project links")
        requirements = meta.get_all("Requires-Dist", [])
        require(meta.get_all("Provides-Extra", []) == ["aiogram"], "Unexpected Python extras")
        require(len(requirements) == 1 and re.fullmatch(
            r"""aiogram(?:<4,>=3|>=3,<4)\s*;\s*extra\s*==\s*["']aiogram["']""",
            requirements[0]), "Unexpected Python wheel dependencies")
        info = BytesParser().parsebytes(wheel.read(prefix + "WHEEL"))
        require(info["Root-Is-Purelib"] == "true" and info.get_all("Tag") == ["py3-none-any"], "Wheel must be pure Python")


def main():
    global NPM_VERSION, PY_VERSION
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--release-candidate", action="store_true", help="Build publishable metadata; never upload")
    parser.add_argument("--source-tag", default=RC1_TAG, help="Validated source release tag; default preserves RC1 preflight")
    args = parser.parse_args()
    versions = release_versions(args.source_tag)
    NPM_VERSION, PY_VERSION = versions["npm_version"], versions["python_version"]
    release_candidate = args.release_candidate
    readme = python_readme(args.source_tag, release_candidate)
    require(not OUT.exists(), "Use a clean checkout; preflight output already exists")
    OUT.mkdir(parents=True)
    npm = shutil.which("npm")
    node = shutil.which("node")
    require(npm and node, "Node and npm required")
    license_bytes = (ROOT / "LICENSE").read_bytes()
    clean_env = dict(os.environ)
    for key in ("PYTHONPATH", "TG_SANDBOX_BINARY", "NODE_PATH"):
        clean_env.pop(key, None)
    with tempfile.TemporaryDirectory(prefix="tg-registry-preflight-") as temp:
        work = Path(temp)
        node_stage = work / "node-stage"
        node_stage.mkdir()
        for name in NPM_FILES:
            shutil.copy2(ROOT / "sdk" / "node" / name, node_stage / name)
        require((node_stage / "LICENSE").read_bytes() == license_bytes, "Node license mismatch")
        meta = json.loads((ROOT / "sdk" / "node" / "package.json").read_text())
        meta = {k: meta[k] for k in ("name", "main", "module", "types", "exports", "engines", "license")}
        meta.update(version=NPM_VERSION, private=not release_candidate, description=NPM_DESCRIPTION,
                    keywords=list(NPM_KEYWORDS), bugs={"url": "https://github.com/js-senpai/tg-sandbox/issues"},
                    files=[*NPM_FILES, "README.md"], homepage="https://tg-sandbox.pages.dev/",
                    repository={"type": "git", "url": "git+https://github.com/js-senpai/tg-sandbox.git", "directory": "sdk/node"})
        (node_stage / "package.json").write_text(json.dumps(meta, indent=2) + "\n", encoding="utf-8")
        (node_stage / "README.md").write_text(npm_readme(args.source_tag, release_candidate), encoding="utf-8")
        run([npm, "pack", "--ignore-scripts", "--pack-destination", OUT], node_stage, clean_env)
        tgz = OUT / ("tg-sandbox-" + NPM_VERSION + ".tgz")
        inspect_npm(tgz, {"package/" + p.name: p.read_bytes() for p in node_stage.iterdir()}, release_candidate)
        python_stage = work / "python-stage"
        (python_stage / "tg_sandbox").mkdir(parents=True)
        source = (ROOT / "sdk" / "python" / "tg_sandbox" / "__init__.py").read_bytes()
        (python_stage / "tg_sandbox" / "__init__.py").write_bytes(source)
        (python_stage / "LICENSE").write_bytes(license_bytes)
        (python_stage / "README.md").write_text(readme, encoding="utf-8")
        python_meta = tomllib.loads((ROOT / "sdk" / "python" / "pyproject.toml").read_text(encoding="utf-8"))["project"]
        require(python_meta.get("dependencies") == [] and python_meta.get("optional-dependencies") == {"aiogram": ["aiogram>=3,<4"]},
                "Source Python dependency declaration changed; review preflight metadata")
        (python_stage / "pyproject.toml").write_text(
            '[build-system]\nrequires = ["setuptools==75.8.0", "wheel==0.45.1"]\nbuild-backend = "setuptools.build_meta"\n\n'
            '[project]\nname = "tg-sandbox"\nversion = "' + PY_VERSION + '"\n'
            'description = ' + json.dumps(PY_DESCRIPTION) + '\n'
            'readme = {file = "README.md", content-type = "text/markdown"}\n'
            'keywords = ' + json.dumps(list(PY_KEYWORDS)) + '\n'
            'classifiers = ' + json.dumps(list(PY_CLASSIFIERS)) + '\n'
            'license = {text = "Apache-2.0"}\nrequires-python = ">=3.10"\ndependencies = []\n\n'
            '[project.optional-dependencies]\naiogram = ["aiogram>=3,<4"]\n\n'
            '[project.urls]\n' + ''.join(name + ' = ' + json.dumps(url) + '\n' for name, url in PY_URLS.items()) + '\n'
            '[tool.setuptools.packages.find]\ninclude = ["tg_sandbox"]\n',
            encoding="utf-8")
        run([sys.executable, "-m", "pip", "wheel", "--no-deps", "--no-build-isolation", "--wheel-dir", OUT, python_stage], work, clean_env)
        wheel = OUT / ("tg_sandbox-" + PY_VERSION + "-py3-none-any.whl")
        inspect_wheel(wheel, source, license_bytes, readme)
        require({p.name for p in OUT.iterdir()} == {tgz.name, wheel.name}, "Unexpected output artifacts")
        # Build the runtime for local smoke testing only; never copy it into either archive.
        binary = work / "sandbox-sdk.exe"
        run(["go", "build", "-mod=readonly", "-trimpath", "-o", binary, "./cmd/sandbox"], ROOT, dict(clean_env, CGO_ENABLED="0"))
        node_install = work / "node-install"
        node_install.mkdir()
        (node_install / "package.json").write_text('{"private":true}', encoding="utf-8")
        run([npm, "install", "--offline", "--ignore-scripts", "--no-audit", "--no-fund", tgz], node_install, clean_env)
        smoke_env = dict(clean_env, PREFLIGHT_BINARY=str(binary))
        run([node, "-e", """
const assert = require('node:assert/strict');
const {Sandbox} = require('tg-sandbox');
(async () => {
  await assert.rejects(Sandbox.start(), /explicit executable path/);
  const s = await Sandbox.start({binary: process.env.PREFLIGHT_BINARY});
  try {
    assert.equal((await s.botApi('getMe')).is_bot, true);
    await s.sendMessage('/start');
    assert.equal((await s.messages())[0].text, '/start');
    const updates = await s.botApi('getUpdates', { timeout: 0 });
    const incoming = updates[0].message;
    assert.equal(incoming.text, '/start');
    await s.botApi('sendMessage', { chat_id: incoming.chat.id, text: 'Hello from the local sandbox!' });
    assert.deepEqual((await s.messages()).map(m => m.text), ['/start', 'Hello from the local sandbox!']);
    assert.equal((await import('tg-sandbox')).Sandbox, Sandbox);
    assert.equal(typeof (await import('tg-sandbox/webapp')).installWebApp, 'function');
    assert.equal(typeof (await import('tg-sandbox/browser')).launchMiniAppBrowser, 'function');
  } finally { await s.stop(); }
})().catch(e => { console.error(e.message); process.exitCode = 1; });
"""], node_install, smoke_env)
        venv = work / "venv"
        run([sys.executable, "-m", "venv", venv], work, clean_env)
        py = venv / ("Scripts/python.exe" if os.name == "nt" else "bin/python")
        run([py, "-m", "pip", "install", "--no-index", "--no-deps", wheel], work, clean_env)
        run([py, "-c", """
import os
from tg_sandbox import Sandbox
try:
    Sandbox.start()
except FileNotFoundError as e:
    assert 'explicit executable path' in str(e)
else:
    raise AssertionError('Unexpected bundled runtime')
with Sandbox.start(os.environ['PREFLIGHT_BINARY']) as s:
    assert s.bot_api('getMe')['is_bot']
    s.send_message('/start')
    assert [m['text'] for m in s.messages()] == ['/start']
    updates = s.bot_api('getUpdates', timeout=0)
    incoming = updates[0]['message']
    assert incoming['text'] == '/start'
    s.bot_api('sendMessage', chat_id=incoming['chat']['id'], text='Hello from the local sandbox!')
    assert [m['text'] for m in s.messages()] == ['/start', 'Hello from the local sandbox!']
"""], work, smoke_env)
        manifest = {
            "mode": "source-wrapper-only; unpublished; no native runtime in packages",
            "release_candidate": release_candidate,
            "source_tag": args.source_tag,
            "npm_version": NPM_VERSION,
            "python_version": PY_VERSION,
            "commit": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip(),
            "host": {"os": platform.system(), "arch": platform.machine(),
                     "python": platform.python_version(),
                     "node": subprocess.check_output([node, "--version"], text=True).strip(),
                     "go": subprocess.check_output(["go", "env", "GOVERSION"], text=True).strip()},
            "artifacts": {p.name: digest(p) for p in (tgz, wheel)},
            "checks": ["exact archive members", "project license", "no bundled runtime", "aiogram extra metadata", "offline base installs", "explicit runtime path", "getMe and /start roundtrip"],
            "runtime_test_sha256": digest(binary),
            "publication": "disabled",
        }
        (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    print("Source-wrapper archive, offline installation and real runtime smoke passed; no publication.", flush=True)


if __name__ == "__main__":
    main()
