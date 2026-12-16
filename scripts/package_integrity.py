"""Verify staged SDK bytes against the local build manifest, not a signature."""
import hashlib
import os
from pathlib import Path
import stat
import tarfile
import zipfile


def require(condition, message):
    if not condition:
        raise ValueError(message)


def digest(stream):
    result = hashlib.sha256()
    for block in iter(lambda: stream.read(1024 * 1024), b''):
        result.update(block)
    return result.hexdigest()


def binary_name(manifest):
    return 'sandbox.exe' if manifest['goos'] == 'windows' else 'sandbox'


def verify_artifacts(root, manifest):
    root = Path(root)
    expected = manifest['artifacts']
    files = {p.name: p for p in root.iterdir() if p.name != 'manifest.json'}
    require(set(files) == set(expected), 'Artifact set differs from manifest')
    require(len(files) == 3, 'Expected two npm archives and one wheel')
    for name, path in files.items():
        require(path.is_file() and not path.is_symlink(), 'Invalid artifact file')
        with path.open('rb') as stream:
            require(digest(stream) == expected[name], 'Artifact hash mismatch: ' + name)
    tarballs = [p for p in files.values() if p.suffix == '.tgz']
    wheels = [p for p in files.values() if p.suffix == '.whl']
    require(len(tarballs) == 2 and len(wheels) == 1, 'Unexpected archive types')
    name = binary_name(manifest)
    binary_hash = manifest['binary_sha256']
    found = 0
    for path in tarballs:
        with tarfile.open(path, 'r:gz') as archive:
            members = [m for m in archive.getmembers() if m.name.startswith('package/bin/') and not m.isdir()]
            if not members:
                continue
            require(len(members) == 1, 'Unexpected or duplicate npm binary')
            member = members[0]
            require(member.isfile() and member.name == 'package/bin/' + name, 'Invalid npm binary path or type')
            with archive.extractfile(member) as stream:
                require(digest(stream) == binary_hash, 'npm binary hash mismatch')
            found += 1
    require(found == 1, 'Expected exactly one npm native runtime')
    wheel = wheels[0]
    stem = wheel.stem.rsplit('-', 3)[0]
    require(stem.startswith('tg_sandbox-'), 'Unexpected wheel distribution')
    prefix = 'tg_sandbox/bin/'
    allowed = {p + name for p in (prefix, stem + '.data/purelib/' + prefix, stem + '.data/platlib/' + prefix)}
    with zipfile.ZipFile(wheel) as archive:
        members = [m for m in archive.infolist() if 'tg_sandbox/bin/' in m.filename and not m.is_dir()]
        require(len(members) == 1, 'Missing or duplicate wheel binary')
        member = members[0]
        require(member.filename in allowed and not stat.S_ISLNK(member.external_attr >> 16), 'Invalid wheel binary path or type')
        with archive.open(member) as stream:
            require(digest(stream) == binary_hash, 'Wheel binary hash mismatch')


def verify_installed_binary(path, manifest):
    path = Path(path)
    require(path.is_file() and not path.is_symlink(), 'Invalid installed binary')
    with path.open('rb') as stream:
        require(digest(stream) == manifest['binary_sha256'], 'Installed binary hash mismatch')
    if os.name != 'nt':
        require(os.access(path, os.X_OK), 'Installed binary is not executable')
