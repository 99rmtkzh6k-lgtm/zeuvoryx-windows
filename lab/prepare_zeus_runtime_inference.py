"""LAB only: stage already-pinned runtime candidates outside the checkout."""
import hashlib
import json
import pathlib
import re
import shutil
import sys
import time
import zipfile

from verify_zeus_runtime import MANIFEST, download_verified, inspect_archive

ENGINE_SHA256 = "da6030048199e330adbf4201945d604986543ea35ecc3736f8be2d5fafd2455d"
# Match the pinned production launcher inventory. Do not stage unused tools.
REQUIRED_BINARIES = {
    "llama-server.exe",
    "llama-server-impl.dll",
    "llama-common.dll",
    "llama.dll",
    "mtmd.dll",
    "ggml.dll",
    "ggml-base.dll",
    "ggml-rpc.dll",
    "libomp.dll",
    "ggml-cpu-alderlake.dll",
    "ggml-cpu-cannonlake.dll",
    "ggml-cpu-cascadelake.dll",
    "ggml-cpu-cooperlake.dll",
    "ggml-cpu-haswell.dll",
    "ggml-cpu-icelake.dll",
    "ggml-cpu-ivybridge.dll",
    "ggml-cpu-piledriver.dll",
    "ggml-cpu-sandybridge.dll",
    "ggml-cpu-sapphirerapids.dll",
    "ggml-cpu-skylakex.dll",
    "ggml-cpu-sse42.dll",
    "ggml-cpu-x64.dll",
    "ggml-cpu-zen4.dll",
}


def main():
    root = pathlib.Path(sys.argv[1]).resolve(strict=True)
    if not root.is_dir() or any(root.iterdir()):
        raise ValueError("LAB staging directory must be empty")
    manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))
    if (manifest["runtime"]["version"] != "b13689"
            or manifest["balanced"]["model"] != "Qwen2.5-0.5B-Instruct-Q4_K_M"
            or manifest["complete"]["status"] != "PENDING"):
        raise ValueError("unexpected runtime candidate")
    archive = root / "runtime.zip"
    model = root / "model.gguf"
    for key, destination, cap in (
        ("runtime", archive, 512 * 1024**2),
        ("balanced", model, 2 * 1024**3),
    ):
        start = time.monotonic()
        evidence = download_verified(manifest[key], destination, cap)
        print(json.dumps({"download": key, "url": manifest[key]["url"],
                          "expected_sha256": manifest[key]["sha256"],
                          "seconds": time.monotonic() - start, **evidence}), flush=True)
    with model.open("rb") as stream:
        if stream.read(4) != b"GGUF":
            raise ValueError("invalid GGUF magic")
    inventory = {item["path"]: item for item in inspect_archive(archive)}
    binary_dir = root / "bin"
    binary_dir.mkdir()
    names = set()
    with zipfile.ZipFile(archive) as bundle:
        for item in bundle.infolist():
            if item.is_dir():
                continue
            name = item.filename.replace("\\", "/")
            leaf = pathlib.PurePosixPath(name).name
            if leaf not in REQUIRED_BINARIES:
                continue
            if not re.fullmatch(r"[A-Za-z0-9_.-]+", leaf) or leaf.casefold() in names:
                raise ValueError("unexpected or duplicate binary basename: " + leaf)
            names.add(leaf.casefold())
            dest = binary_dir / leaf
            with bundle.open(item) as src, dest.open("xb") as dst:
                shutil.copyfileobj(src, dst)
            with dest.open("rb") as stream:
                digest = hashlib.file_digest(stream, "sha256").hexdigest()
            if digest != inventory[name]["sha256"] or dest.stat().st_size != inventory[name]["bytes"]:
                raise ValueError("extracted file mismatch: " + leaf)
            if leaf == "llama-server.exe" and digest != ENGINE_SHA256:
                raise ValueError("unexpected llama-server.exe SHA256")
            print(json.dumps({"extracted": leaf, "sha256": digest,
                              "bytes": dest.stat().st_size}), flush=True)
    if names != REQUIRED_BINARIES:
        raise ValueError("runtime inventory mismatch: " + str(sorted(REQUIRED_BINARIES - names)))


if __name__ == "__main__":
    main()
