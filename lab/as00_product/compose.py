"""AS-00 composition proof; never executes or publishes an installer."""
import argparse
import json
import re
import shutil
import stat
from pathlib import Path
from lab.as00 import package_runtime as runtime

SOURCE_COMMIT = "e6c4008a4e9f3cac22ce20d4e4de113088ec1280"
SOURCE_RUN = 51991735834
SOURCE_ARTIFACT = 17929231433
SOURCE_EXE_SHA256 = "e9b2dedffc0888ae5e7da16e7ed8d5ae4b3f5b78f22d6b0e86094b6368dbd02c"
APP = "ZEUVORYX-3.0.27-LAB.exe"
RUNTIME = "ZeusRuntime/b13689"
TEXT = {".js", ".cjs", ".css", ".html", ".json", ".txt", ".md", ".py"}
RESERVED = {"CON", "PRN", "AUX", "NUL"} | {f"{p}{n}" for p in ("COM", "LPT") for n in range(1, 10)}


def safe(name):
    if name == "libstdc++-6.dll":
        return  # Exact pinned Vosk dependency; no general punctuation exception.
    if not re.fullmatch(r"[A-Za-z0-9_.-]+", name) or name.endswith(".") or name.split(".")[0].upper() in RESERVED:
        raise ValueError("unsafe Windows name: " + name)


def ordinary(path):
    s = path.lstat()
    if path.is_symlink() or getattr(s, "st_file_attributes", 0) & 0x400:
        raise ValueError("link or reparse point: " + str(path))
    if not (stat.S_ISDIR(s.st_mode) or stat.S_ISREG(s.st_mode)):
        raise ValueError("non-regular entry: " + str(path))


def inventory(root):
    ordinary(root)
    if not root.is_dir():
        raise ValueError("not a directory: " + str(root))
    files = {}
    seen = set()
    def visit(directory):
        for p in sorted(directory.iterdir()):
            safe(p.name)
            ordinary(p)
            rel = p.relative_to(root).as_posix()
            if rel.casefold() in seen:
                raise ValueError("Windows case collision: " + rel)
            seen.add(rel.casefold())
            if p.is_dir():
                visit(p)
            else:
                files[rel] = {"sha256": runtime.digest(p), "bytes": p.stat().st_size}
    visit(root)
    return files


def require_pe(path):
    with path.open("rb") as f:
        if f.read(2) != b"MZ":
            raise ValueError("missing DOS executable header: " + str(path))
        f.seek(60)
        offset = int.from_bytes(f.read(4), "little")
        if offset < 64 or offset > path.stat().st_size - 4:
            raise ValueError("invalid PE offset: " + str(path))
        f.seek(offset)
        if f.read(4) != b"PE\x00\x00":
            raise ValueError("invalid PE signature: " + str(path))


def verify_room(source, target):
    original, packaged = inventory(source), inventory(target)
    if original.keys() != packaged.keys() or len(original) != 51:
        raise ValueError("Classics source/package inventory differs from accepted 51 files")
    normalized = []
    for name in original:
        if original[name] == packaged[name]:
            continue
        a, b = source / name, target / name
        if a.suffix.lower() not in TEXT or a.read_bytes().replace(b"\r\n", b"\n") != b.read_bytes().replace(b"\r\n", b"\n"):
            raise ValueError("Classics asset or content modified: " + name)
        normalized.append(name)
    gallery = [n for n in original if n.startswith("gallery/art/") and n.endswith(".jpg")]
    catalog = json.loads((target / "catalog.json").read_text(encoding="utf-8"))
    if len(gallery) != 12 or not isinstance(catalog, list) or len(catalog) != 100 or len({x["id"] for x in catalog}) != 100:
        raise ValueError("Classics gallery/catalog contract differs")
    return {"files": len(original), "byte_identical": len(original)-len(normalized),
            "newline_only": normalized, "gallery_images": len(gallery), "catalog_entries": len(catalog)}


def verify_runtime(payload, expected):
    actual = inventory(payload)
    receipt = json.loads((payload / "package-manifest.json").read_text(encoding="utf-8"))
    actual.pop("package-manifest.json")
    if actual != receipt["files"]:
        raise ValueError("runtime receipt and payload mismatch")
    if expected.keys() != {n for n in actual if n.startswith("bin/") or n in runtime.MODELS}:
        raise ValueError("runtime binary inventory mismatch")
    if any(actual[n]["sha256"] != sha for n, sha in expected.items()):
        raise ValueError("runtime pinned hash mismatch")
    required_licenses = runtime.license_sources("model-complete.gguf" in expected)
    if not set("licenses/" + n for n in required_licenses) <= actual.keys():
        raise ValueError("missing runtime license documents")
    if "model-complete.gguf" in expected and actual["licenses/" + runtime.COMPLETE_LICENSE]["sha256"] != runtime.COMPLETE_LICENSE_SHA256:
        raise ValueError("Complete license digest mismatch")
    if any(n not in expected and not n.startswith("licenses/") for n in actual):
        raise ValueError("unexpected runtime package path")
    return inventory(payload)


def compose(app, rt, root, work, expected, candidate_sha256=None, source=None):
    source = source or (SOURCE_COMMIT, SOURCE_RUN, SOURCE_ARTIFACT)
    if {p.name for p in app.iterdir()} != {APP, "ClassicsRoom"}:
        raise ValueError("unexpected source artifact root")
    app_files = inventory(app)
    if candidate_sha256 is not None and app_files[APP]["sha256"] != candidate_sha256:
        raise ValueError("approved main EXE digest mismatch")
    for name in (APP, "ClassicsRoom/ClassicsRoom.exe"):
        require_pe(app / name)
    for leaf in ("ClassicsRoom.dll", "ClassicsRoom.deps.json", "ClassicsRoom.runtimeconfig.json"):
        if "ClassicsRoom/" + leaf not in app_files:
            raise ValueError("missing self-contained host component: " + leaf)
    room = verify_room(root / "lab/nova-sala", app / "ClassicsRoom/nova-sala")
    rt_files = verify_runtime(rt, expected)
    sig = root / "signatures.sha256"
    ordinary(sig)
    combined = {**app_files, **{RUNTIME + "/" + n: v for n, v in rt_files.items()},
                "signatures.sha256": {"sha256": runtime.digest(sig), "bytes": sig.stat().st_size}}
    work.mkdir(parents=True, exist_ok=False)
    payload = work / "payload"
    shutil.copytree(app, payload)
    shutil.copytree(rt, payload / RUNTIME)
    shutil.copyfile(sig, payload / sig.name)
    if inventory(payload) != combined:
        raise ValueError("composed payload differs from verified inputs")
    receipt = {"scope": "composition only; not installer or installed product",
               "result": "PASS_COMPOSITION_ONLY", "source_commit": source[0],
               "source_run": source[1], "source_artifact": source[2],
               "room": room, "runtime_pinned_files": len(expected),
               "files": combined, "file_count": len(combined),
               "bytes": sum(v["bytes"] for v in combined.values()),
               "release_authorized": False, "installer_created": False,
               "identity_gate": "approved identity EXE digest preserved" if candidate_sha256 is not None else "not checked (fixture only)",
               "identity_exe_sha256": candidate_sha256,
               "license_review_complete": False}
    (work / "product-composition.json").write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")
    print("Verified combined payload:", receipt["file_count"], "files;", receipt["bytes"], "bytes")
    return receipt


def reconcile_pa1(work, receipt, clamav_archive, prior_hybrid):
    """Strict extension after the separately verified historical hybrid base."""
    from lab.as00_product.pa1_reconcile import reconcile
    return reconcile(work, receipt, clamav_archive, prior_hybrid)


if __name__ == "__main__":
    cli = argparse.ArgumentParser()
    for name in ("app", "runtime", "work"):
        cli.add_argument(name, type=Path)
    a = cli.parse_args()
    compose(a.app, a.runtime, runtime.ROOT, a.work, runtime.pinned_inventory(runtime.ROOT, include_complete=True), SOURCE_EXE_SHA256)
