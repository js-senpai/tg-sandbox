"""Read-only verification of the exact first RC1 registry downloads."""
import argparse
import hashlib
import io
import json
from pathlib import Path
import tarfile
import urllib.error
import urllib.parse
import urllib.request
import zipfile

PY_SHA = "0ac1891ebc2bd3817666e2f44777633eb9a8e31afa41a70bbd327587cab6fdb0"
NPM_SHA256 = "d31321f653712af0ee05c8b965d57721da9bd328cd29054d118eaeac9e0a84a1"
NPM_SHA1 = "4f4000f5ba633254d7d95a9662717dab46708b75"
WHEEL = "tg_sandbox-0.1.0rc1-py3-none-any.whl"
TGZ = "tg-sandbox-0.1.0-rc.1.tgz"
LIMIT = 2 * 1024 * 1024


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def get(url, host):
    parsed = urllib.parse.urlsplit(url)
    require(parsed.scheme == "https" and parsed.netloc == host, "Unexpected registry host")
    request = urllib.request.Request(url, headers={"User-Agent": "tg-sandbox-public-rc1-verifier/1", "Cache-Control": "no-cache"})
    with urllib.request.urlopen(request, timeout=30) as response:
        require(urllib.parse.urlsplit(response.geturl()).netloc == host, "Unexpected redirect")
        data = response.read(LIMIT + 1)
        require(len(data) <= LIMIT, "Registry response exceeds budget")
        return data


def verify_python(wheel_out=None):
    meta = json.loads(get("https://pypi.org/pypi/tg-sandbox/0.1.0rc1/json", "pypi.org"))
    require(meta["info"]["name"] == "tg-sandbox" and meta["info"]["version"] == "0.1.0rc1", "Wrong PyPI project/version")
    urls = meta["urls"]
    require(len(urls) == 1 and urls[0]["filename"] == WHEEL and not urls[0]["yanked"], "Unexpected PyPI files")
    file = urls[0]
    require(file["digests"]["sha256"] == PY_SHA, "PyPI metadata hash differs from publication")
    data = get(file["url"], "files.pythonhosted.org")
    require(hashlib.sha256(data).hexdigest() == PY_SHA, "PyPI wheel digest mismatch")
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        names = archive.namelist()
        prefix = "tg_sandbox-0.1.0rc1.dist-info/"
        required = {"tg_sandbox/__init__.py", prefix + "METADATA", prefix + "WHEEL", prefix + "RECORD", prefix + "top_level.txt"}
        licenses = set(names) & {prefix + "LICENSE", prefix + "licenses/LICENSE"}
        require(len(names) == len(set(names)) and len(licenses) == 1 and set(names) == required | licenses, "Unexpected wheel members")
    if wheel_out is not None:
        require(wheel_out.name == WHEEL, "Unexpected wheel output filename")
        with wheel_out.open("xb") as file:
            file.write(data)
    print("PYPI_PUBLIC_DOWNLOAD_VERIFIED sha256=" + PY_SHA, flush=True)


def verify_npm(tarball_out=None):
    try:
        meta = json.loads(get("https://registry.npmjs.org/tg-sandbox/0.1.0-rc.1", "registry.npmjs.org"))
    except urllib.error.HTTPError as error:
        if error.code != 404:
            raise
        raise RuntimeError("Previously verified npm RC1 is no longer available") from error
    require(meta["name"] == "tg-sandbox" and meta["version"] == "0.1.0-rc.1", "Wrong npm package/version")
    dist = meta["dist"]
    require(dist["shasum"] == NPM_SHA1, "npm metadata differs from stage log")
    require(dist["tarball"] == "https://registry.npmjs.org/tg-sandbox/-/" + TGZ, "Unexpected npm download URL")
    data = get(dist["tarball"], "registry.npmjs.org")
    require(hashlib.sha1(data).hexdigest() == NPM_SHA1, "npm stage SHA-1 mismatch")
    require(hashlib.sha256(data).hexdigest() == NPM_SHA256, "npm public SHA-256 mismatch")
    import base64
    require(dist["integrity"] == "sha512-" + base64.b64encode(hashlib.sha512(data).digest()).decode(), "npm SHA-512 integrity mismatch")
    names = {"package/" + f for f in ("index.cjs", "index.mjs", "index.d.ts", "webapp.mjs", "webapp.d.ts", "browser.mjs", "browser.d.ts", "LICENSE", "README.md", "package.json")}
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as archive:
        members = archive.getmembers()
        require(len(members) == len(names) and all(m.isfile() for m in members) and {m.name for m in members} == names, "Unexpected npm archive members")
        pkg = json.load(archive.extractfile("package/package.json"))
        require(pkg["name"] == "tg-sandbox" and pkg["version"] == "0.1.0-rc.1" and not pkg.get("private"), "Unexpected npm identity")
        require(not any(k in pkg for k in ("scripts", "dependencies", "optionalDependencies", "bundledDependencies", "bundleDependencies", "peerDependencies")), "Unexpected npm scripts/dependencies")
    if tarball_out is not None:
        require(tarball_out.name == TGZ, "Unexpected npm output filename")
        with tarball_out.open("xb") as file:
            file.write(data)
    print("NPM_PUBLIC_DOWNLOAD_VERIFIED sha256=" + NPM_SHA256, flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--wheel-out", type=Path, help="Save only the hash-verified public PyPI wheel for isolated install testing")
    parser.add_argument("--tarball-out", type=Path, help="Save only the hash-verified public npm tarball for isolated install testing")
    args = parser.parse_args()
    verify_npm(args.tarball_out)
    verify_python(args.wheel_out)
    print("Read-only registry observations complete. No package code executed or publication attempted.", flush=True)
