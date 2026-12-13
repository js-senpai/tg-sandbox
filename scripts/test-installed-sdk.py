"""Offline installation smoke for staged, unpublished SDK artifacts."""
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
ARTIFACTS = ROOT / "dist" / "sdk"
NPM = shutil.which("npm")
NODE = shutil.which("node")

def run(args, cwd, env=None):
    subprocess.run([str(a) for a in args], cwd=cwd, env=env, check=True, timeout=120)

def main():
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
        print("Installed npm SDK: bundled runtime, CJS/ESM, command roundtrip passed", flush=True)
        venv = work / "venv"
        run([sys.executable, "-m", "venv", venv], work, env)
        python = venv / ("Scripts/python.exe" if os.name == "nt" else "bin/python")
        wheels = list(ARTIFACTS.glob("*.whl"))
        assert len(wheels) == 1
        run([python, "-m", "pip", "install", "--no-index", "--no-deps", wheels[0]], work, env)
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
        print("Installed Python wheel: bundled runtime, command roundtrip passed", flush=True)

if __name__ == "__main__":
    main()
