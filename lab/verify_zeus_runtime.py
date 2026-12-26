"""Read-only candidate acquisition evidence. Never extract or execute binaries."""
import hashlib
import json
import pathlib
import re
import sys
import tempfile
import urllib.request
import zipfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "zeuscore/lab-runtime-manifest.json"
CHUNK = 1024 * 1024
ALLOWED_HOSTS = {
    "github.com", "release-assets.githubusercontent.com",
    "objects.githubusercontent.com", "huggingface.co",
    "cdn-lfs.huggingface.co", "cdn-lfs-us-1.huggingface.co",
    "cas-bridge.xethub.hf.co",
    # Official HF CDN documented at https://huggingface.co/docs/hub/en/models-downloading
    "us.aws.cdn.hf.co",
}

def allowed_url(url):
    from urllib.parse import urlsplit
    p = urlsplit(url)
    return (p.scheme == "https" and p.hostname in ALLOWED_HOSTS
            and p.username is None and p.password is None
            and p.port in (None, 443))

class Redirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if not allowed_url(newurl):
            from urllib.parse import urlsplit
            host = urlsplit(newurl).hostname or "missing"
            safe_host = host if re.fullmatch(r"[a-zA-Z0-9.:-]{1,253}", host) else "invalid"
            raise ValueError("unapproved redirect hostname: " + safe_host)
        return super().redirect_request(req, fp, code, msg, headers, newurl)

def download_verified(component, dest, cap):
    url, expected = component["url"], component["sha256"]
    if not allowed_url(url) or not re.fullmatch(r"[0-9a-f]{64}", expected):
        raise ValueError("invalid candidate manifest")
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), Redirect())
    digest = hashlib.sha256()
    count = 0
    with opener.open(url, timeout=30) as response, dest.open("xb") as output:
        if not allowed_url(response.geturl()):
            raise ValueError("invalid final destination")
        while True:
            data = response.read(CHUNK)
            if not data:
                break
            count += len(data)
            if count > cap:
                raise ValueError("candidate exceeds size cap")
            digest.update(data)
            output.write(data)
    if count == 0 or digest.hexdigest() != expected:
        raise ValueError("candidate SHA256 mismatch")
    return {"bytes": count, "sha256": digest.hexdigest()}

def inspect_archive(path):
    entries = []
    seen = set()
    total = 0
    with zipfile.ZipFile(path) as archive:
        for item in archive.infolist():
            name = item.filename.replace("\\", "/")
            parts = pathlib.PurePosixPath(name).parts
            if not parts or name.startswith("/") or ".." in parts or ":" in name:
                raise ValueError("unsafe archive path")
            key = name.casefold().rstrip("/")
            if key in seen:
                raise ValueError("duplicate archive path")
            seen.add(key)
            if (item.external_attr >> 16) & 0o170000 == 0o120000:
                raise ValueError("archive symlink")
            total += item.file_size
            if total > 2 * 1024**3 or len(seen) > 4096:
                raise ValueError("archive expansion limit")
            if item.is_dir():
                continue
            digest = hashlib.sha256()
            with archive.open(item) as stream:
                for data in iter(lambda: stream.read(CHUNK), b""):
                    digest.update(data)
            entries.append({"path": name, "bytes": item.file_size,
                            "sha256": digest.hexdigest()})
    if sum(pathlib.PurePosixPath(e["path"]).name.lower() == "llama-server.exe" for e in entries) != 1:
        raise ValueError("expected exactly one llama-server executable")
    return entries

def main():
    manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))
    report = {"status": "CANDIDATE_BYTES_VERIFIED_ONLY",
              "execution_verified": False, "release_authorized": False}
    with tempfile.TemporaryDirectory() as directory:
        root = pathlib.Path(directory)
        runtime = root / "runtime.zip"
        model = root / "model.gguf"
        report["runtime"] = download_verified(manifest["runtime"], runtime, 512 * 1024**2)
        report["runtime_files"] = inspect_archive(runtime)
        # Preserve independently verified runtime evidence even if the model fails.
        report["status"] = "RUNTIME_BYTES_VERIFIED_MODEL_PENDING"
        pathlib.Path(sys.argv[1]).write_text(json.dumps(report, indent=2), encoding="utf-8")
        report["balanced"] = download_verified(manifest["balanced"], model, 2 * 1024**3)
        with model.open("rb") as stream:
            if stream.read(4) != b"GGUF":
                raise ValueError("invalid GGUF magic")
        report["complete"] = "PENDING"
        report["status"] = "CANDIDATE_BYTES_VERIFIED_ONLY"
    pathlib.Path(sys.argv[1]).write_text(json.dumps(report, indent=2), encoding="utf-8")

if __name__ == "__main__":
    main()
