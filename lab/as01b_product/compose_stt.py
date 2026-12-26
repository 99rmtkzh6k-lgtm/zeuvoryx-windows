"""Compose the exact CI-approved application and STT bytes, internal LAB only."""
import argparse
import hashlib
import json
import shutil
from pathlib import Path
from lab.as00_product import compose as c, package_product as installer
from lab.as01b_stage_protected import pinned
from lab.as01b_verify_vosk import LICENSE_URL, LICENSE_BLOB

SOURCE = ("99666623fdaaaee444c6e6eead52e385e8b78817", 52012854433, 17937079412)
EXE_SHA = "1c436ad96a0b0522674a0c8a1023c6effe987fa97703123df57172a3f88dc854"
WORKER_SHA = "1305178e4df8bded748c000884f220241f6426c593d0fdacdae0fae07acfd94a"
WORKER_ARTIFACT = 17936898595
STT = "ZeusSTT"
LICENSE_SOURCE = Path(__file__).with_name("Vosk-API-COPYING.txt")
LICENSE_SHA256 = "bb618af833c817ab01c1564bd3ec75ba4b4f9cf30910a4a2168e30a674ee8cc6"


def copy_vosk_license(destination, source=LICENSE_SOURCE):
    """Validate the exact upstream Git blob before writing; no network needed."""
    c.ordinary(source)
    data = source.read_bytes()
    if (len(data) != 10173 or hashlib.sha256(data).hexdigest() != LICENSE_SHA256
            or hashlib.sha1(f"blob {len(data)}\0".encode()+data).hexdigest() != LICENSE_BLOB):
        raise ValueError("Vosk API license provenance differs")
    with destination.open("xb") as f:
        f.write(data)
    if c.runtime.digest(destination) != LICENSE_SHA256:
        raise ValueError("copied Vosk API license differs")

def verify_stt(root, worker_sha=WORKER_SHA, expected=None):
    expected = dict(pinned() if expected is None else expected)
    actual = c.inventory(root)
    worker = actual.pop("ZeusSTT.exe", None)
    if not worker or worker["sha256"] != worker_sha or worker["bytes"] <= 0 or actual != expected:
        raise ValueError("STT worker or pinned Vosk inventory differs")
    c.require_pe(root / "ZeusSTT.exe")
    return {**actual, "ZeusSTT.exe": worker}

def compose(app, rt, stt, work, icon):
    stt_files = verify_stt(stt)
    exe = app / c.APP
    c.ordinary(exe)
    if c.runtime.digest(exe) != EXE_SHA or WORKER_SHA.encode() not in exe.read_bytes():
        raise ValueError("approved application does not contain the exact worker digest")
    receipt = c.compose(app, rt, c.runtime.ROOT, work, c.runtime.pinned_inventory(c.runtime.ROOT, True), EXE_SHA, SOURCE)
    payload = work / "payload"
    shutil.copytree(stt, payload / STT)
    if verify_stt(payload / STT) != stt_files:
        raise ValueError("copied STT payload differs")
    notices = payload / "licenses" / "ZeusSTT"
    notices.mkdir(parents=True)
    license_file = notices / "Vosk-API-COPYING.txt"
    copy_vosk_license(license_file)
    provenance = {"scope":"internal LAB only; redistribution review incomplete",
                  "worker_artifact": WORKER_ARTIFACT,"worker_sha256":WORKER_SHA,
                  "source_run":SOURCE[1],"source_commit":SOURCE[0],
                  "pinned_files":len(stt_files),"api_license_git_blob":LICENSE_BLOB,
                  "api_license_sha256":LICENSE_SHA256,"api_license_source":LICENSE_URL,
                  "release_authorized":False}
    (notices / "provenance.json").write_text(json.dumps(provenance,indent=2)+"\n", encoding="utf-8")
    combined = {**receipt["files"], **{STT+"/"+n:v for n,v in stt_files.items()}}
    for p in notices.iterdir():
        combined[p.relative_to(payload).as_posix()] = {"sha256": c.runtime.digest(p), "bytes": p.stat().st_size}
    if c.inventory(payload) != combined:
        raise ValueError("combined product/STT payload mismatch")
    receipt.update({"scope":"AS01B internal full offline composition only", "files":combined,
                    "file_count":len(combined),"bytes":sum(x["bytes"] for x in combined.values()),
                    "stt":provenance,"license_review_complete":False})
    (work / "product-composition.json").write_text(json.dumps(receipt,indent=2)+"\n",encoding="utf-8")
    installer.build(work, icon, exe_sha=EXE_SHA, source=SOURCE)
    print("AS01B_FULL_OFFLINE_COMPOSITION_PASS",len(combined),"files; release prohibited")

if __name__ == "__main__":
    cli=argparse.ArgumentParser()
    for key in ("app","runtime","stt","work","icon"):
        cli.add_argument(key,type=Path)
    a=cli.parse_args()
    compose(a.app,a.runtime,a.stt,a.work,a.icon)
