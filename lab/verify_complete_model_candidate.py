"""Isolated CI proof: one pinned complete model; no binary execution or product changes."""
import hashlib
import json
import pathlib
import struct
import sys
import tempfile
import time
import urllib.request

from verify_zeus_runtime import Redirect, allowed_url, download_verified

CANDIDATE = json.loads((pathlib.Path(__file__).parent / "complete_model_candidate.json").read_text(encoding="utf-8"))

def fetch_small(url, limit):
    if not allowed_url(url):
        raise ValueError("unexpected metadata origin")
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), Redirect())
    with opener.open(url, timeout=30) as response:
        if not allowed_url(response.geturl()):
            raise ValueError("unexpected metadata destination")
        data = response.read(limit + 1)
    if not data or len(data) > limit:
        raise ValueError("invalid metadata length")
    return data

def main():
    output = pathlib.Path(sys.argv[1])
    c = CANDIDATE
    report = {"scope": "candidate provenance and bytes only", "candidate": c,
              "model_bytes_verified": False, "runtime_execution_verified": False,
              "installed_ui_verified": False, "release_authorized": False}
    output.write_text(json.dumps(report, indent=2), encoding="utf-8")
    pointer = fetch_small(c["pointer"], 4096).decode("ascii").splitlines()
    if pointer != ["version https://git-lfs.github.com/spec/v1", "oid sha256:" + c["sha256"], "size " + str(c["bytes"])]:
        raise ValueError("pinned LFS pointer differs")
    license_bytes = fetch_small(c["license_url"], 64 * 1024)
    if b"Apache License" not in license_bytes or b"Version 2.0" not in license_bytes:
        raise ValueError("expected Apache-2.0 license text missing")
    report["license_text_sha256"] = hashlib.sha256(license_bytes).hexdigest()
    report["license_text_bytes"] = len(license_bytes)
    report["pointer_verified"] = True
    output.write_text(json.dumps(report, indent=2), encoding="utf-8")
    with tempfile.TemporaryDirectory(prefix="zvx-complete-") as work:
        model = pathlib.Path(work) / "complete.gguf"
        started = time.monotonic()
        observed = download_verified(c, model, c["bytes"])
        if observed["bytes"] != c["bytes"] or model.stat().st_size != c["bytes"]:
            raise ValueError("model length differs")
        with model.open("rb") as stream:
            magic, version, tensors, metadata = struct.unpack("<4sIQQ", stream.read(24))
        if magic != b"GGUF" or version not in (2, 3) or not 0 < tensors < 100000 or not 0 < metadata < 100000:
            raise ValueError("unexpected GGUF header")
        report.update({"observed": observed, "gguf_version": version, "tensors": tensors,
                       "metadata_entries": metadata, "elapsed_seconds": round(time.monotonic()-started, 3)})
    report["model_bytes_verified"] = True
    report["temporary_model_removed"] = True
    output.write_text(json.dumps(report, indent=2), encoding="utf-8")
    print(json.dumps(report, ensure_ascii=False), flush=True)

if __name__ == "__main__":
    main()
