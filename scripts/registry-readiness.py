"""Read-only registry name observations for the proposed source SDK release."""
import argparse
from datetime import datetime, timezone
import json
from pathlib import Path
import unittest
from unittest.mock import patch
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

ENDPOINTS = {
    "npm": "https://registry.npmjs.org/tg-sandbox",
    "pypi": "https://pypi.org/pypi/tg-sandbox/json",
}
RELEASE_TAG = "v0.1.0-rc.1"
RELEASE_SHA = "b24f0e640fd1474901c87eba1a615df4637c7b4e"


def observe(url):
    # No credentials, writes, or package content processing.
    try:
        with urlopen(Request(url, headers={"Accept": "application/json", "User-Agent": "TG-Sandbox-Registry-Readiness/1"}), timeout=20) as response:
            status = response.status
    except HTTPError as error:
        status = error.code
    except (URLError, TimeoutError, OSError):
        return {"status": "unverified", "http_status": None}
    return {"status": {200: "exists", 404: "not-found"}.get(status, "unverified"), "http_status": status}


def verify_release(tag, expected_sha, actual_sha):
    if tag != RELEASE_TAG or expected_sha != RELEASE_SHA or actual_sha != RELEASE_SHA:
        raise ValueError("Source release tag or immutable commit does not match the approved RC1")


def report():
    return {
        "observed_at_utc": datetime.now(timezone.utc).isoformat(),
        "release_tag": RELEASE_TAG,
        "release_sha": RELEASE_SHA,
        "names": {name: {"url": url, **observe(url)} for name, url in ENDPOINTS.items()},
        "ownership_verified": False,
        "publication": "disabled",
        "note": "HTTP 404 is an observation, not proof of availability or reservation; existing names require owner verification.",
    }


class TestReadiness(unittest.TestCase):
    def test_exists(self):
        with patch(__name__ + ".urlopen") as opener:
            opener.return_value.__enter__.return_value.status = 200
            self.assertEqual(observe(ENDPOINTS["npm"]), {"status": "exists", "http_status": 200})

    def test_http_errors(self):
        for status, expected in ((404, "not-found"), (403, "unverified"), (429, "unverified"), (503, "unverified")):
            with self.subTest(status=status), patch(__name__ + ".urlopen", side_effect=HTTPError(ENDPOINTS["pypi"], status, "test", {}, None)):
                self.assertEqual(observe(ENDPOINTS["pypi"]), {"status": expected, "http_status": status})

    def test_network_error(self):
        with patch(__name__ + ".urlopen", side_effect=URLError("offline")):
            self.assertEqual(observe(ENDPOINTS["npm"]), {"status": "unverified", "http_status": None})

    def test_exact_source_gate(self):
        verify_release(RELEASE_TAG, RELEASE_SHA, RELEASE_SHA)
        for args in (("main", RELEASE_SHA, RELEASE_SHA), (RELEASE_TAG, "wrong", RELEASE_SHA), (RELEASE_TAG, RELEASE_SHA, "wrong")):
            with self.subTest(args=args), self.assertRaises(ValueError):
                verify_release(*args)

    def test_report_never_authorizes_publication(self):
        with patch(__name__ + ".observe", return_value={"status": "not-found", "http_status": 404}):
            result = report()
            self.assertFalse(result["ownership_verified"])
            self.assertEqual(result["publication"], "disabled")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--self-test", action="store_true")
    parser.add_argument("--output", type=Path)
    parser.add_argument("--verify-source", nargs=3, metavar=("TAG", "EXPECTED_SHA", "ACTUAL_SHA"))
    args = parser.parse_args()
    if args.self_test:
        unittest.main(argv=["registry-readiness.py"], verbosity=2)
    elif args.verify_source:
        verify_release(*args.verify_source)
        print("Exact source release identity verified.")
    else:
        result = report()
        output = json.dumps(result, indent=2) + "\n"
        if args.output:
            args.output.parent.mkdir(parents=True, exist_ok=True)
            args.output.write_text(output, encoding="utf-8")
        print(output, end="")
