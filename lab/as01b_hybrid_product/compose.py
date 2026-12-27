"""Exact approved hybrid runtime + newly identity-gated desktop, LAB only."""
import argparse
import hashlib
import json
import shutil
from pathlib import Path

from lab.as00_product import compose as c, package_product as installer
from lab.as01b_product.compose_stt import copy_vosk_license
from lab.as01b_native_whisper.hybrid_stage import manifest_for
from lab.as01b_stage_protected import pinned

HERE=Path(__file__).resolve().parent
APPROVED=json.loads((HERE/"approved.json").read_text(encoding="utf-8"))
WORKER=APPROVED["worker_sha256"]

def verify_hybrid(root):
    actual=c.inventory(root)
    if manifest_for(actual,pinned())!=APPROVED:
        raise ValueError("runtime differs from protected hybrid evidence")
    c.require_pe(root/"ZeusSTT.exe")
    for name in actual:
        if name.endswith(".dll"):c.require_pe(root/name)
    return actual

def verify_new_app(app, sha):
    exe=app/c.APP
    c.ordinary(exe)
    if c.runtime.digest(exe)!=sha or len(sha)!=64:
        raise ValueError("new identity-gated EXE differs")
    data=exe.read_bytes()
    # Exact pinned bridge/worker/models must be compiled into this executable.
    if WORKER.encode() not in data or any(r["sha256"].encode() not in data for r in APPROVED["files"]):
        raise ValueError("new EXE does not contain all approved STT pins")
    c.require_pe(exe)

def canonical_whisper_license(data):
    # Windows checkout may materialize CRLF. Canonicalize line endings only,
    # then require BOTH exact authenticated upstream identities.
    canonical=data.replace(b"\r\n",b"\n")
    if (hashlib.sha1(f"blob {len(canonical)}\0".encode()+canonical).hexdigest()!="acb96ce78e0486e9dc7602cdcdd2f491c34f335a"
            or hashlib.sha256(canonical).hexdigest()!="e562a2ddfaf8280537795ac5ecd34e3012b6582a147ef69ba6a6a5c08c84757d"):
        raise ValueError("Whisper license canonical bytes differ")
    return canonical

def verify_prior_base(receipt, prior):
    fields=("source_commit","source_run","source_artifact","identity_exe_sha256","files","file_count","bytes","room","runtime_pinned_files")
    if prior.get("result")!="PASS_COMPOSITION_ONLY" or any(receipt[k]!=prior.get(k) for k in fields):
        raise ValueError("reconstructed base differs from prior verified composition")

def compose(app, rt, stt, work, icon, exe_sha, source, prior_base=None, pa1_archive=None, pa1_prior=None):
    if (pa1_archive is None) != (pa1_prior is None):
        raise ValueError("P-A.1 requires both authenticated archive and prior hybrid receipt")
    license_bytes=canonical_whisper_license((HERE/"whisper.cpp-LICENSE.txt").read_bytes())
    stt_files=verify_hybrid(stt)
    verify_new_app(app,exe_sha)
    receipt=c.compose(app,rt,c.runtime.ROOT,work,c.runtime.pinned_inventory(c.runtime.ROOT,True),exe_sha,source)
    if prior_base is not None:verify_prior_base(receipt,prior_base)
    payload=work/"payload"
    shutil.copytree(stt,payload/"ZeusSTT")
    if verify_hybrid(payload/"ZeusSTT")!=stt_files:raise ValueError("hybrid copy differs")
    notices=payload/"licenses"/"ZeusSTT";notices.mkdir(parents=True)
    copy_vosk_license(notices/"Vosk-API-COPYING.txt")
    (notices/"whisper.cpp-LICENSE.txt").write_bytes(license_bytes)
    provenance={"scope":"internal LAB only; distribution review incomplete",
                "hybrid_source_commit":"a80572efbc1c4ae09bbbf89fcb6d476ec3b63228",
                "hybrid_source_run":52029762838,"hybrid_runtime_artifact":17943059942,
                "hybrid_runtime_artifact_sha256":"262fd551de7321c06886c3479428e52dd554cb7fc98bb1f2f7d250d1cac64798",
                "worker_sha256":WORKER,"original_classics_artifact":17937079412,
                "whisper_source":"https://github.com/ggml-org/whisper.cpp/tree/4979e04f5dcaccb36057e059bbaed8a2f5288315",
                "whisper_model":"https://huggingface.co/ggerganov/whisper.cpp/tree/c521a4b02f422512d734391fdf08bb08c0862f68",
                "vad_model":"https://huggingface.co/ggml-org/whisper-vad/tree/e5614ed76a5dd4b03fad5068c89efcd2617a9d1e",
                "vosk_es_model":"vosk-model-small-es-0.42",
                "pending_review":["SDL2 third-party notices","model redistribution terms","all upstream dependency notices"],
                "release_authorized":False}
    (notices/"provenance.json").write_text(json.dumps(provenance,indent=2)+"\n",encoding="utf-8")
    combined={**receipt["files"],**{"ZeusSTT/"+k:v for k,v in stt_files.items()}}
    for p in notices.iterdir():
        combined[p.relative_to(payload).as_posix()]={"bytes":p.stat().st_size,"sha256":c.runtime.digest(p)}
    if c.inventory(payload)!=combined:raise ValueError("combined payload differs")
    receipt.update({"scope":"hybrid full product offline composition; no public release",
                    "files":combined,"file_count":len(combined),"bytes":sum(x["bytes"] for x in combined.values()),
                    "stt":provenance,"license_review_complete":False})
    if pa1_archive is not None:
        receipt=c.reconcile_pa1(work,receipt,pa1_archive,pa1_prior)
        combined=receipt["files"]
    (work/"product-composition.json").write_text(json.dumps(receipt,indent=2)+"\n",encoding="utf-8")
    installer.build(work,icon,exe_sha=exe_sha,source=source)
    print("HYBRID_FULL_OFFLINE_COMPOSITION_PASS",len(combined),"files",flush=True)

if __name__=="__main__":
    p=argparse.ArgumentParser()
    for k in ("app","runtime","stt","work","icon"):p.add_argument(k,type=Path)
    p.add_argument("sha");p.add_argument("commit");p.add_argument("run",type=int);p.add_argument("artifact",type=int)
    p.add_argument("--prior-base",type=Path)
    p.add_argument("--pa1-archive",type=Path)
    p.add_argument("--pa1-prior",type=Path)
    a=p.parse_args()
    prior=json.loads(a.prior_base.read_text(encoding="utf-8")) if a.prior_base else None
    compose(a.app,a.runtime,a.stt,a.work,a.icon,a.sha,(a.commit,a.run,a.artifact),prior,a.pa1_archive,a.pa1_prior)
