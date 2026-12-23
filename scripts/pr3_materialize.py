"""PR-3 source handoff proof; no compilation, execution or release of ZEUVORYX."""
import hashlib
import json
from pathlib import Path, PurePosixPath
import shutil
import subprocess
import sys

BASE = "0bc833b65cc6d28b436465f77c89ff37bbd32a60"
PR1_HEAD = "b8dcf972e4a48c66d6a700d2cc38f005b7f8495b"
PR2_HEAD = "1590bd997ac643ce6f917f50ecfdaf46a81de01a"
PATCH_HASH = "410227f736c1ed28aa5d98782e8a4779590b828ad90854810756ae013d26a69b"
EXPECTED = {
    "engine/archive_pr2.go", "engine/archive_pr2_test.go",
    "engine/full_memory_pr2_test.go", "engine/progress_pr2.go",
    "engine/progress_pr2_test.go", "engine/scan_upgrade_integration_test.go",
    "engine/scanner.go", "main.go", "olympus_test.go",
}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def inventory(root):
    result = {}
    for p in sorted(root.rglob("*")):
        if p.is_symlink():
            raise RuntimeError(f"Unexpected symlink: {p}")
        if p.is_file():
            result[p.relative_to(root).as_posix()] = digest(p.read_bytes())
    return result

def read_manifest(path):
    result = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        value, name = line.split("  ", 1)
        p = PurePosixPath(name)
        if len(value) != 64 or any(c not in "0123456789abcdef" for c in value):
            raise RuntimeError(f"Invalid SHA256 in manifest: {name}")
        if p.is_absolute() or ".." in p.parts or p.as_posix() != name or name in result or "\\" in name or ":" in name:
            raise RuntimeError(f"Invalid or duplicate manifest path: {name}")
        result[name] = value
    if not result:
        raise RuntimeError("Empty manifest")
    return result

def write_manifest(path, items):
    path.write_bytes("".join(f"{h}  {name}\n" for name, h in sorted(items.items())).encode("utf-8"))

def run_git(root, *args):
    return subprocess.run(["git", *args], cwd=root, check=True, capture_output=True).stdout

def apply(root, patch):
    if subprocess.run(["git", "rev-parse", "--is-inside-work-tree"], cwd=root, capture_output=True).returncode == 0:
        raise RuntimeError("Refusing to patch a Git checkout")
    run_git(root, "apply", "--check", "--ignore-space-change", str(patch))
    run_git(root, "apply", "--ignore-space-change", str(patch))
    run_git(root, "apply", "--reverse", "--check", "--ignore-space-change", str(patch))

def materialize(source, output, patch_bytes, expected_hash=PATCH_HASH, expected_paths=EXPECTED):
    if digest(patch_bytes) != expected_hash:
        raise RuntimeError("Patch exact-byte SHA256 mismatch")
    baseline = read_manifest(source / "SHA256SUMS.txt")
    stage = json.loads((source / "STAGE_REPORT.json").read_text(encoding="utf-8"))
    if stage.get("status") != "PASS" or [s.get("stage") for s in stage["stages"]] != list(range(1, 13)) or any(s.get("status") != "PASS" or s.get("rc") != 0 for s in stage["stages"]):
        raise RuntimeError("PR1 twelve-stage proof absent")
    if json.loads((source / "ORIG_INTEGRITY.json").read_text(encoding="utf-8")).get("unchanged") is not True:
        raise RuntimeError("PR1 original integrity absent")
    provenance = (source / "GENERATED_PROVENANCE.md").read_text(encoding="utf-8")
    if f"Base: {BASE}\n" not in provenance or f"HEAD: {PR1_HEAD}\n" not in provenance or "Status: PASS." not in provenance:
        raise RuntimeError("PR1 provenance mismatch")
    generated = source / "generated"
    if baseline != inventory(generated):
        raise RuntimeError("PR1 complete tree manifest mismatch")
    output.mkdir(parents=True, exist_ok=False)
    patch = output / "verified-pr2.patch"
    patch.write_bytes(patch_bytes)
    first = output / "generated"
    second = output / "repeat-check"
    shutil.copytree(generated, first)
    shutil.copytree(generated, second)
    apply(first, patch)
    apply(second, patch)
    result = inventory(first)
    if result != inventory(second):
        raise RuntimeError("Independent patch applications disagreed")
    changed = {name for name in baseline.keys() | result.keys() if baseline.get(name) != result.get(name)}
    if changed != expected_paths:
        raise RuntimeError(f"Unexpected delta: {sorted(changed ^ expected_paths)}")
    if set(baseline) - set(result):
        raise RuntimeError("Unexpected file removal")
    if baseline != inventory(generated):
        raise RuntimeError("PR1 source was modified")
    shutil.rmtree(second)
    write_manifest(output / "SHA256SUMS.txt", result)
    shutil.copyfile(source / "SHA256SUMS.txt", output / "PR1_SHA256SUMS.txt")
    summary = {"status":"PASS", "base":BASE, "pr1_commit":PR1_HEAD, "pr1_run":51346470617,
               "pr1_artifact":17668202049, "pr2_commit":PR2_HEAD, "pr2_run":51384092574,
               "patch_sha256":expected_hash, "files_before":len(baseline), "files_after":len(result),
               "delta": {k:{"before":baseline.get(k), "after":result.get(k)} for k in sorted(changed)},
               "independent_applications_equal":True, "original_unchanged":True, "product_build":False}
    (output / "PROVENANCE.json").write_text(json.dumps(summary,indent=2)+"\n",encoding="utf-8")
    print(json.dumps(summary, indent=2))

if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("usage: pr3_materialize.py PR1_BUNDLE OUTPUT")
    repo = Path(__file__).resolve().parents[1]
    patch_bytes = run_git(repo, "show", "HEAD:pr2-validation.patch")
    materialize(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve(), patch_bytes)
