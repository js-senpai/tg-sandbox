"""Prepare immutable targets for a protected, manually dispatched SDK release."""
import json
import os
import re
import tomllib
import urllib.error
import urllib.request
from pathlib import Path

VERSION = re.compile(r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)")
TAG = re.compile(r"(node|python)-v((?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))")


def targets(mode, tag, node, python):
    if mode == "release-all":
        if node != python or not VERSION.fullmatch(node):
            raise ValueError("Both packages must have the same stable version")
        return [{"tag": f"node-v{node}", "mode": "publish-npm"},
                {"tag": f"python-v{python}", "mode": "publish-pypi"}]
    match = TAG.fullmatch(tag)
    if not match or mode not in ("build-only", "stage-npm", "publish-npm", "publish-pypi"):
        raise ValueError("Invalid release target")
    engine, version = match.groups()
    if version != (node if engine == "node" else python):
        raise ValueError("Package version does not match tag")
    if mode != "build-only" and (engine, mode) not in (
            ("node", "stage-npm"), ("node", "publish-npm"), ("python", "publish-pypi")):
        raise ValueError("Mode does not match engine")
    return [{"tag": tag, "mode": mode}]


def request(path, token, data=None):
    req = urllib.request.Request(
        "https://api.github.com/repos/js-senpai/tg-sandbox/" + path,
        data=json.dumps(data).encode() if data is not None else None,
        headers={"Authorization": "Bearer " + token, "Accept": "application/vnd.github+json",
                 "Content-Type": "application/json", "X-GitHub-Api-Version": "2022-11-28"})
    with urllib.request.urlopen(req, timeout=30) as response:
        return json.load(response)


def ensure_tags(items, sha, token):
    remote = request("git/ref/heads/main", token)
    if remote["object"]["sha"] != sha:
        raise ValueError("Protected main moved since dispatch")
    missing = []
    for item in items:
        tag = item["tag"]
        if not TAG.fullmatch(tag):
            raise ValueError("Invalid tag")
        try:
            ref = request("git/ref/tags/" + tag, token)
        except urllib.error.HTTPError as error:
            if error.code != 404:
                raise
            missing.append(tag)
            continue
        obj = ref["object"]
        for _ in range(10):
            if obj["type"] != "tag":
                break
            obj = request("git/tags/" + obj["sha"], token)["object"]
        if obj["type"] != "commit" or obj["sha"] != sha:
            raise ValueError("Existing tag points elsewhere: " + tag)
    for tag in missing:
        request("git/refs", token, {"ref": "refs/tags/" + tag, "sha": sha})


def main():
    if (os.environ["GITHUB_REPOSITORY"] != "js-senpai/tg-sandbox"
            or os.environ["GITHUB_REF"] != "refs/heads/main"
            or os.environ["PROTECTED"] != "true"):
        raise SystemExit("Protected main required")
    mode = os.environ["MODE"]
    node = json.loads(Path("sdk/node/package.json").read_text())["version"]
    python = tomllib.loads(Path("sdk/python/pyproject.toml").read_text())["project"]["version"]
    items = targets(mode, os.environ["TAG"], node, python)
    if mode == "release-all" and os.environ.get("CREATE_TAGS") == "true":
        sha = os.environ["GITHUB_SHA"]
        if not re.fullmatch("[0-9a-f]{40}", sha):
            raise SystemExit("Invalid commit")
        ensure_tags(items, sha, os.environ["GH_TOKEN"])
    with open(os.environ["GITHUB_OUTPUT"], "a") as out:
        print("matrix=" + json.dumps({"include": items}), file=out)
        for engine in ("node", "python"):
            tag = next((i["tag"] for i in items if i["tag"].startswith(engine + "-")), "")
            print(engine + "_tag=" + tag, file=out)


if __name__ == "__main__":
    main()
