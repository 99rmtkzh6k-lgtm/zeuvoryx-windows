"""Internal LAB staging only: exact pinned Vosk inventory, no installer or release."""
import hashlib
import json
import pathlib
import shutil
import subprocess
import sys
import tempfile
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from as01b_vosk_runtime_proof import stage

MANIFEST = pathlib.Path(__file__).with_name("as01b_vosk_files.json")

def inventory(root):
    result = {}
    for p in sorted(root.rglob("*")):
        if p.is_symlink() or p.is_junction():
            raise ValueError("unexpected link: " + str(p))
        if p.is_dir():
            continue
        if not p.is_file():
            raise ValueError("unexpected non-file")
        with p.open("rb") as f:
            digest = hashlib.file_digest(f, "sha256").hexdigest()
        result[p.relative_to(root).as_posix()] = {"bytes": p.stat().st_size, "sha256": digest}
    return result

def pinned():
    rows = json.loads(MANIFEST.read_text(encoding="utf-8"))["files"]
    result = {r["path"]: {"bytes": r["bytes"], "sha256": r["sha256"]} for r in rows}
    if len(rows) != 48 or len(result) != 48:
        raise ValueError("unexpected pinned Vosk inventory")
    return result

def main():
    root = pathlib.Path(sys.argv[1])
    if not root.is_absolute() or root.exists():
        raise ValueError("expected new absolute LAB root")
    expected = pinned()
    with tempfile.TemporaryDirectory(prefix="zvx-stt-protected-") as d:
        source = pathlib.Path(d)
        got = {}
        for key in ("engine", "pt", "en", "es"):
            component = stage(key, source)
            got.update({key + "/" + k: v for k, v in inventory(component).items()})
        if got != expected:
            raise ValueError("extracted files differ from prior pinned inventory")
        worker = source / "ZeusSTT.exe"
        if len(sys.argv) == 3:
            supplied = pathlib.Path(sys.argv[2]).resolve(strict=True)
            if supplied.name != "ZeusSTT.exe" or not supplied.is_file():
                raise ValueError("invalid build worker")
            shutil.copyfile(supplied, worker)
        else:
            subprocess.run(["go", "build", "-trimpath", "-o", str(worker), "./lab/as01b_stt_worker"], check=True, timeout=120)
        with worker.open("rb") as stream:
            worker_sha = hashlib.file_digest(stream, "sha256").hexdigest()
        expected["ZeusSTT.exe"] = {"bytes": worker.stat().st_size, "sha256": worker_sha}
        root.mkdir()
        try:
            for name in expected:
                dest = root / name
                dest.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source / name, dest)
            if inventory(root) != expected:
                raise ValueError("protected staging bytes differ")
        except BaseException:
            shutil.rmtree(root)
            raise
    print("AS01B_STAGE_PINNED_FILES=48; WORKER_SHA256=" + worker_sha, flush=True)

if __name__ == "__main__":
    main()
