"""Etapa C: exact approved Zeus artwork in the composition; no release."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import tempfile
from lab.as00_product import compose as c, package_product as installer

NAME = "zeuvoryx_brand.jpg"
PIN = {"sha256": "c0ae621b1784260b67f8f8953d9ad96ac6cb2a5c9b96cd66f3125f22ef9de754", "bytes": 351522}

def need(ok, reason):
    if not ok:
        raise ValueError(reason)

def exact(path):
    c.ordinary(path)
    need(path.is_file() and path.stat().st_size == PIN["bytes"], "Zeus artwork missing or wrong length")
    need(c.runtime.digest(path) == PIN["sha256"], "Zeus artwork hash differs")

def write_json(path, obj):
    path.write_text(json.dumps(obj, indent=2) + "\n", encoding="utf-8")

def include(repo, work):
    """Run before generating any installer. Reuse exact existing payload, never overwrite."""
    source = repo / NAME
    exact(source)
    payload = work / "payload"
    receipt = work / "product-composition.json"
    c.ordinary(work)
    c.ordinary(receipt)
    need(not any((work / p).exists() for p in ("product.iss", "out", "original.ico")), "installer already prepared")
    r = json.loads(receipt.read_text(encoding="utf-8"))
    files = c.inventory(payload)
    need(r["result"] == "PASS_COMPOSITION_ONLY" and r["release_authorized"] is False and r["installer_created"] is False, "wrong composition scope")
    need(r["files"] == files and r["file_count"] == len(files) and r["bytes"] == sum(v["bytes"] for v in files.values()), "composition differs")
    target = payload / NAME
    if NAME in files:
        exact(target)
        mode = "already_present"
    else:
        need(not any(n.casefold() == NAME.casefold() for n in files), "case collision")
        with source.open("rb") as src, target.open("xb") as dst:
            shutil.copyfileobj(src, dst)
        exact(target)
        mode = "copied_missing"
        expected = dict(files)
        expected[NAME] = PIN
        need(c.inventory(payload) == expected, "unexpected payload change")
        r["files"] = expected
        r["file_count"] = len(expected)
        r["bytes"] = sum(v["bytes"] for v in expected.values())
        r["zeus_brand"] = PIN
        write_json(receipt, r)
    exact(source)
    exact(target)
    print("ZEUS_C", mode, PIN, flush=True)
    return mode

def negative_cases(repo, work, evidence):
    original = (repo / NAME).read_bytes()
    with tempfile.TemporaryDirectory(dir=work.parent) as tmp:
        tmp = Path(tmp)
        fake_repo = tmp / "source"
        fake_repo.mkdir()
        fake_work = tmp / "composed"
        shutil.copytree(work, fake_work)
        target = fake_work / "payload" / NAME
        receipt = fake_work / "product-composition.json"
        before_receipt = receipt.read_bytes()
        def reject(label, source, tamper_target=False):
            if source is not None:
                (fake_repo / NAME).write_bytes(source)
            if tamper_target:
                target.write_bytes(bytes([original[0] ^ 1]) + original[1:])
                # Even a self-consistent manifest cannot authorize an unapproved image.
                r = json.loads(receipt.read_text(encoding="utf-8"))
                r["files"][NAME] = {"bytes": len(original), "sha256": hashlib.sha256(target.read_bytes()).hexdigest()}
                write_json(receipt, r)
            snapshots = (target.read_bytes(), receipt.read_bytes())
            try:
                include(fake_repo, fake_work)
            except (ValueError, FileNotFoundError) as e:
                need((target.read_bytes(), receipt.read_bytes()) == snapshots, "refusal modified fixture")
                print("ZEUS_C_NEGATIVE_PASS", label, str(e), flush=True)
                return {"case": label, "refused": True, "reason": str(e)}
            raise ValueError("unexpected acceptance: " + label)
        bad = bytes([original[0] ^ 1]) + original[1:]
        results = [reject("missing_source", None), reject("tampered_source", bad), reject("tampered_existing_destination", original, True)]
        need(before_receipt == (work / "product-composition.json").read_bytes(), "real composition changed by counterproof")
    write_json(evidence / "negative.json", results)

def stage(repo, work, evidence):
    source_id = (os.environ["GITHUB_SHA"], int(os.environ["GITHUB_RUN_ID"]), 0)
    files = c.inventory(work / "payload")
    need(set(files) == {c.APP}, "isolated harness expected")
    c.require_pe(work / "payload" / c.APP)
    r = {"scope": "C isolated native harness with exact approved Zeus asset; not full product", "fixture_only": True,
         "result": "PASS_COMPOSITION_ONLY", "source_commit": source_id[0], "source_run": source_id[1],
         "source_artifact": source_id[2], "identity_exe_sha256": files[c.APP]["sha256"],
         "files": files, "file_count": len(files), "bytes": sum(v["bytes"] for v in files.values()),
         "installer_created": False, "release_authorized": False}
    write_json(work / "product-composition.json", r)
    need(include(repo, work) == "copied_missing", "missing branch not exercised")
    target = work / "payload" / NAME
    receipt = work / "product-composition.json"
    before = (target.stat().st_mtime_ns, target.read_bytes(), receipt.read_bytes())
    need(include(repo, work) == "already_present", "present branch not exercised")
    need(before == (target.stat().st_mtime_ns, target.read_bytes(), receipt.read_bytes()), "existing exact file was rewritten")
    negative_cases(repo, work, evidence)
    installer.build(work, repo / "lab/as00_identity/ZEUVORYX-original-exe.ico",
                    exe_sha=files[c.APP]["sha256"], source=source_id)
    shutil.copyfile(receipt, evidence / "product-composition.json")
    exact(repo / NAME)

def verify(work, installed, evidence):
    need(installed == Path(os.environ["ProgramFiles"]) / "ZEUVORYX", "unexpected installation path")
    c.ordinary(installed.parent)
    r = json.loads((work / "product-composition.json").read_text(encoding="utf-8"))
    need(r["fixture_only"] is True and r["files"][NAME] == PIN, "unexpected receipt")
    files = c.inventory(installed)
    need(all(files.get(n) == v for n, v in r["files"].items()), "installed payload differs")
    extras = set(files) - set(r["files"])
    need({"product-composition.json", "unins000.exe", "unins000.dat"} <= extras <= {"product-composition.json", "unins000.exe", "unins000.dat", "unins000.msg"}, "unexpected installed extras")
    need(files["product-composition.json"]["sha256"] == c.runtime.digest(work / "product-composition.json"), "installed manifest mismatch")
    exact(installed / NAME)
    write_json(evidence / "installed-inventory.json", {"scope": r["scope"], "path": str(installed), "source_commit": r["source_commit"], "source_run": r["source_run"], "installed_files": files, "release_authorized": False})
    print("ZEUS_C_INSTALLED_EXACT", PIN, flush=True)

if __name__ == "__main__":
    need(os.environ.get("GITHUB_ACTIONS") == "true" and os.environ.get("RUNNER_OS") == "Windows", "ephemeral Windows CI only")
    p = argparse.ArgumentParser()
    p.add_argument("mode", choices=("stage", "verify"))
    p.add_argument("first", type=Path)
    p.add_argument("second", type=Path)
    p.add_argument("evidence", type=Path)
    a = p.parse_args()
    if a.mode == "stage":
        stage(a.first, a.second, a.evidence)
    else:
        verify(a.first, a.second, a.evidence)
