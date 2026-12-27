"""P-A.1 only: assemble authenticated dormant 01 ClamAV; defer AS01C to P-D."""
import hashlib
import json
import shutil
import stat
import zipfile
from pathlib import Path

from lab.as00_product import compose as c

PIN = json.loads(Path(__file__).with_name("pa1-clamav-pin.json").read_text(encoding="utf-8"))
BASE_MANIFEST_SHA = "8ecb499077a502686cdcd7a820c327f8ca2300c9c2b73ec064e2b885efb42ace"
BASE_EXE_SHA = "021e8fcad59b9a8855195d8672bb1852b47cf2fbfabfa4592f53eaae31f133ca"
DEFERRED = {
    "component": "07 Dois robôs",
    "status": "DEFERRED_UNTIL_P_D",
    "source_commits": ["9e0c89aa0721c31fdc41b55ab7ed0bbb52fb89cb",
                       "78facecea972dc275101509404f2ec25a1b84f08"],
    "edge_run": 52043500768, "edge_evidence_artifact": 17948339437,
    "native_callbacks_proved": False, "code_in_payload": False,
}

def read_prior(path):
    c.ordinary(path)
    if c.runtime.digest(path) != BASE_MANIFEST_SHA:
        raise ValueError("historic 523-file manifest digest differs")
    return json.loads(path.read_bytes())

def verify_base(receipt, prior):
    fields = ("source_commit","source_run","source_artifact","identity_exe_sha256",
              "files","file_count","bytes","room","runtime_pinned_files","stt",
              "release_authorized","installer_created","license_review_complete")
    if (prior.get("result") != "PASS_COMPOSITION_ONLY"
        or receipt.get("result") != "PASS_COMPOSITION_ONLY"
        or prior.get("file_count") != 523
        or prior.get("identity_exe_sha256") != BASE_EXE_SHA
        or prior.get("release_authorized") is not False
        or any(receipt.get(k) != prior.get(k) for k in fields)):
        raise ValueError("prior exact hybrid base differs")

def verify_stage(root):
    files = c.inventory(root)
    if files != PIN["files"]:
        raise ValueError("01 ClamAV staged inventory or digest differs")
    for name in files:
        if name.endswith((".exe",".dll")):
            path = root / name
            c.require_pe(path)
            with path.open("rb") as f:
                f.seek(60)
                offset = int.from_bytes(f.read(4),"little")
                f.seek(offset+4)
                if f.read(2) != b"\x64\x86":
                    raise ValueError("non AMD64 executable: " + name)
    return files

def stage(archive, target):
    c.ordinary(archive)
    if archive.stat().st_size != PIN["archive_bytes"] or c.runtime.digest(archive) != PIN["archive_sha256"]:
        raise ValueError("signed 01 ClamAV release ZIP digest differs")
    expected = set(PIN["files"]) | set(PIN["omitted_files"])
    root = PIN["archive_root"]
    target.mkdir(parents=True,exist_ok=False)
    with zipfile.ZipFile(archive) as z:
        seen = set()
        for item in z.infolist():
            if not item.filename.startswith(root):
                raise ValueError("unexpected archive root")
            name = item.filename[len(root):].rstrip("/")
            if not name:
                if not item.is_dir(): raise ValueError("archive root not directory")
                continue
            for part in name.split("/"):
                c.safe(part)
            mode = stat.S_IFMT(item.external_attr >> 16)
            if mode not in (0,stat.S_IFDIR if item.is_dir() else stat.S_IFREG):
                raise ValueError("non ordinary archive member")
            if item.is_dir(): continue
            if name.casefold() in seen or name not in expected:
                raise ValueError("unexpected or duplicate archive member")
            seen.add(name.casefold())
            if name not in PIN["files"]: continue
            if item.file_size != PIN["files"][name]["bytes"]:
                raise ValueError("archive member length differs")
            dst = target / name
            dst.parent.mkdir(parents=True,exist_ok=True)
            with z.open(item) as src, dst.open("xb") as out:
                shutil.copyfileobj(src,out)
        if seen != {n.casefold() for n in expected}:
            raise ValueError("archive files incomplete")
    return verify_stage(target)

def reconcile(work, receipt, archive, prior_path):
    prior = read_prior(prior_path)
    verify_base(receipt, prior)
    payload = work / "payload"
    if c.inventory(payload) != prior["files"]:
        raise ValueError("actual hybrid payload differs from historical base")
    files = stage(archive, payload / "ClamAV")
    combined = {**prior["files"], **{"ClamAV/" + n: v for n,v in files.items()}}
    if c.inventory(payload) != combined:
        raise ValueError("P-A.1 composed payload differs")
    receipt.update({"scope":"P-A.1 internal composition only; no release",
                    "files":combined,"file_count":len(combined),
                    "bytes":sum(v["bytes"] for v in combined.values()),
                    "pa1":{"status":"PACKAGED_NOT_ACTIVATED",
                           "historical_base_files":523,
                           "historical_manifest_sha256":BASE_MANIFEST_SHA,
                           "clamav":{"component":"01 ClamAV",
                                     "version":PIN["version"],
                                     "source":PIN["source"],
                                     "archive_sha256":PIN["archive_sha256"],
                                     "signature_sha256":PIN["signature_sha256"],
                                     "signer_fingerprint":PIN["signer_fingerprint"],
                                     "files":files,"operational_proof":False,
                                     "database_seed":PIN["database_seed"],
                                     "license_review_complete":False},
                           "as01c":DEFERRED,
                           "mutable_data_root":"FOLDERID_LocalAppData/ZEUVORYX/ClamAV",
                           "release_authorized":False}})
    return receipt
