"""Source-wrapper release policy. Validates release identity and tested artifacts, never uploads."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest
from unittest.mock import patch
from urllib.error import HTTPError
from urllib.request import Request, urlopen

RC1_TAG = "v0.1.0-rc.1"
RC1_SHA = "b24f0e640fd1474901c87eba1a615df4637c7b4e"
NUMBER = r"(0|[1-9][0-9]{0,5})"
TAG_PATTERN = re.compile(r"v" + NUMBER + r"\." + NUMBER + r"\." + NUMBER + r"(?:-rc\.([1-9][0-9]{0,5}))?")
MODES = {"build-only", "stage-npm", "testpypi", "publish-pypi", "publish-both"}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def release_versions(tag):
    match = TAG_PATTERN.fullmatch(tag)
    require(match is not None, "Use vMAJOR.MINOR.PATCH or vMAJOR.MINOR.PATCH-rc.N (canonical version)")
    major, minor, patch, rc = match.groups()
    core = ".".join((major, minor, patch))
    key = (int(major), int(minor), int(patch), rc is None, int(rc or 0))
    require(key >= (0, 1, 0, False, 1), "Version predates public RC1")
    npm = core + ("-rc." + rc if rc else "")
    python = core + ("rc" + rc if rc else "")
    return {"source_tag": tag, "npm_version": npm, "python_version": python,
            "npm_file": "tg-sandbox-" + npm + ".tgz",
            "python_file": "tg_sandbox-" + python + "-py3-none-any.whl",
            "dist_tag": "next" if rc else "latest"}


def policy(tag, sha, mode, stable_confirmed=False):
    result = release_versions(tag)
    require(re.fullmatch(r"[0-9a-f]{40}", sha) is not None, "Expected exact lowercase source SHA")
    require(mode in MODES, "Invalid release mode")
    if tag == RC1_TAG:
        require(sha == RC1_SHA and mode == "build-only", "RC1 is immutable and already published; build-only permitted")
    if mode != "build-only" and result["dist_tag"] == "latest":
        require(stable_confirmed, "Stable source-wrapper release requires explicit confirmation")
    return {**result, "source_sha": sha, "mode": mode}


def verify_checkout(event, tag, sha, mode, actual, workflow_sha):
    require(actual == workflow_sha == sha, "Source SHA must equal the immutable workflow checkout")
    if event == "pull_request":
        require(tag == "v0.1.0-rc.2" and mode == "build-only",
                "PR uses a nonpublishing version-mapping fixture, never selects release source")
    else:
        require(event == "workflow_dispatch", "Unexpected workflow event")


def prepare(tag, sha, mode, stable_confirmed):
    result = policy(tag, sha, mode, stable_confirmed)
    event = os.environ.get("GITHUB_EVENT_NAME")
    # The checkout action uses its own workflow commit, never a user input or job output.
    actual = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
    verify_checkout(event, tag, sha, mode, actual, os.environ.get("GITHUB_SHA"))
    if event != "pull_request":
        require(event == "workflow_dispatch" and os.environ.get("GITHUB_REPOSITORY") == "js-senpai/tg-sandbox"
                and os.environ.get("GITHUB_REF") == "refs/heads/main"
                and os.environ.get("TG_REF_PROTECTED") == "true", "Manual release requires protected main")
        tagged = subprocess.check_output(["git", "rev-parse", "--verify", "refs/tags/" + tag + "^{commit}"], text=True).strip()
        require(tagged == actual, "Source tag must point to the exact workflow checkout")
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
        for key, value in result.items():
            output.write(f"{key}={value}\n")
    print("Verified fixed workflow checkout and release policy. PR version is only a fixture. No publication.")


def verify_artifacts(root, result):
    names = {result["npm_file"], result["python_file"]}
    require({p.name for p in root.iterdir()} == names | {"manifest.json"}, "Unexpected artifact set")
    require(all(p.is_file() and not p.is_symlink() for p in root.iterdir()), "Unexpected artifact member")
    manifest = json.loads((root / "manifest.json").read_text(encoding="utf-8"))
    require(manifest["commit"] == result["source_sha"] and manifest["source_tag"] == result["source_tag"]
            and manifest["npm_version"] == result["npm_version"] and manifest["python_version"] == result["python_version"]
            and manifest["release_candidate"] is True and manifest["publication"] == "disabled", "Unexpected tested build identity")
    require(set(manifest["artifacts"]) == names, "Unexpected tested package set")
    for name in names:
        require(hashlib.sha256((root / name).read_bytes()).hexdigest() == manifest["artifacts"][name], "Tested archive hash mismatch")
    return names


def require_new_version(registry, result):
    if registry == "npm":
        root = "https://registry.npmjs.org/tg-sandbox"
        version = root + "/" + result["npm_version"]
    elif registry in {"pypi", "testpypi"}:
        root = ("https://pypi.org" if registry == "pypi" else "https://test.pypi.org") + "/pypi/tg-sandbox"
        version = root + "/" + result["python_version"] + "/json"
        root += "/json"
    else:
        raise ValueError("Unknown registry")
    # The production package must already exist; only the exact new version may be missing.
    # OIDC enforces actual ownership. TestPyPI can have a separate pending publisher.
    if registry != "testpypi":
        with urlopen(Request(root, headers={"Accept": "application/json", "User-Agent": "tg-sandbox-release/1"}), timeout=20) as response:
            require(response.status == 200, "Existing production project required")
    try:
        with urlopen(Request(version, headers={"User-Agent": "tg-sandbox-release/1"}), timeout=20):
            raise ValueError("Exact release version already exists; do not overwrite or retry blindly")
    except HTTPError as error:
        if error.code != 404:
            raise


def check_upload(root, registry, tag, sha, mode, stable_confirmed, destination):
    result = policy(tag, sha, mode, stable_confirmed)
    permitted = {"npm": {"stage-npm", "publish-both"}, "pypi": {"publish-pypi", "publish-both"}, "testpypi": {"testpypi"}}
    require(mode in permitted[registry], "Registry not selected in dispatch")
    verify_artifacts(root, result)
    require_new_version(registry, result)
    filename = result["npm_file"] if registry == "npm" else result["python_file"]
    destination.mkdir()
    shutil.copyfile(root / filename, destination / filename)
    print("Exact tested source-wrapper archive verified; target version not observed in registry. OIDC upload still required.")


class TestPolicy(unittest.TestCase):
    def test_versions(self):
        for tag, node, py, dist in (("v0.1.0-rc.2", "0.1.0-rc.2", "0.1.0rc2", "next"),
                                     ("v1.2.3", "1.2.3", "1.2.3", "latest")):
            result = release_versions(tag)
            self.assertEqual((result["npm_version"], result["python_version"], result["dist_tag"]), (node, py, dist))

    def test_invalid_versions(self):
        for tag in ("main", "v0.1.0-rc.0", "v01.2.3", "v0.0.9", "v1.0.0+abc", "v1.0.0-rc.1\nunsafe"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                release_versions(tag)

    def test_rc1_immutable(self):
        policy(RC1_TAG, RC1_SHA, "build-only")
        for mode in MODES - {"build-only"}:
            with self.assertRaises(ValueError):
                policy(RC1_TAG, RC1_SHA, mode)
        with self.assertRaises(ValueError):
            policy(RC1_TAG, "a" * 40, "build-only")

    def test_future_gate(self):
        self.assertEqual(policy("v0.1.0-rc.2", "a" * 40, "stage-npm")["dist_tag"], "next")
        with self.assertRaises(ValueError):
            policy("v0.1.0", "a" * 40, "publish-both")
        policy("v0.1.0", "a" * 40, "publish-both", True)
        with self.assertRaises(ValueError):
            policy("v0.1.0-rc.2", "bad", "stage-npm")

    def test_checkout_cannot_be_selected_by_input(self):
        sha = "a" * 40
        verify_checkout("workflow_dispatch", "v0.1.0-rc.2", sha, "build-only", sha, sha)
        verify_checkout("pull_request", "v0.1.0-rc.2", sha, "build-only", sha, sha)
        with self.assertRaises(ValueError):
            verify_checkout("workflow_dispatch", "v0.1.0-rc.2", "b" * 40, "build-only", sha, sha)
        with self.assertRaises(ValueError):
            verify_checkout("workflow_dispatch", "v0.1.0-rc.2", sha, "build-only", sha, "b" * 40)
        with self.assertRaises(ValueError):
            verify_checkout("pull_request", "v0.1.0-rc.2", sha, "stage-npm", sha, sha)
        with self.assertRaises(ValueError):
            verify_checkout("pull_request", RC1_TAG, sha, "build-only", sha, sha)
        with self.assertRaises(ValueError):
            verify_checkout("push", "v0.1.0-rc.2", sha, "build-only", sha, sha)

    def test_exact_artifact_set_and_digest(self):
        result = policy("v0.1.0-rc.2", "a" * 40, "stage-npm")
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            files = {result["npm_file"], result["python_file"]}
            for name in files:
                (root / name).write_bytes(name.encode())
            manifest = {"commit": result["source_sha"], "source_tag": result["source_tag"],
                        "npm_version": result["npm_version"], "python_version": result["python_version"],
                        "release_candidate": True, "publication": "disabled",
                        "artifacts": {name: hashlib.sha256((root / name).read_bytes()).hexdigest() for name in files}}
            (root / "manifest.json").write_text(json.dumps(manifest))
            self.assertEqual(verify_artifacts(root, result), files)
            (root / result["npm_file"]).write_bytes(b"tampered")
            with self.assertRaises(ValueError):
                verify_artifacts(root, result)

    def test_registry_duplicate_and_network_fail_closed(self):
        result = policy("v0.1.0-rc.2", "a" * 40, "stage-npm")
        with patch(__name__ + ".urlopen") as opener:
            opener.return_value.__enter__.return_value.status = 200
            with self.assertRaises(ValueError):
                require_new_version("npm", result)
            opener.side_effect = [opener.return_value, HTTPError("https://registry.npmjs.org/tg-sandbox/0.1.0-rc.2", 404, "missing", {}, None)]
            require_new_version("npm", result)
            opener.side_effect = [opener.return_value, HTTPError("https://registry.npmjs.org/tg-sandbox/0.1.0-rc.2", 503, "down", {}, None)]
            with self.assertRaises(HTTPError):
                require_new_version("npm", result)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--self-test", action="store_true")
    parser.add_argument("--prepare", action="store_true")
    parser.add_argument("--verify-upload", choices=["npm", "pypi", "testpypi"])
    parser.add_argument("--tag", default=RC1_TAG)
    parser.add_argument("--sha", default=RC1_SHA)
    parser.add_argument("--mode", default="build-only")
    parser.add_argument("--confirm-stable", default="false", choices=["true", "false"])
    parser.add_argument("--artifacts", type=Path, default=Path("verified"))
    parser.add_argument("--destination", type=Path, default=Path("publish-dist"))
    args = parser.parse_args()
    if args.self_test:
        unittest.main(argv=["registry_release_policy.py"], verbosity=2)
    elif args.prepare:
        prepare(args.tag, args.sha, args.mode, args.confirm_stable == "true")
    elif args.verify_upload:
        check_upload(args.artifacts, args.verify_upload, args.tag, args.sha, args.mode, args.confirm_stable == "true", args.destination)
    else:
        parser.error("Select a policy operation")
