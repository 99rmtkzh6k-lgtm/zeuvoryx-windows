"""Native ABI/worker proof, using the previous exact PCM artifacts."""
import base64
import hashlib
import json
import pathlib
import shutil
import subprocess
import sys
import time
from lab.as01b_alt_stt import benchmark as b, vad_proof as v, separate_vad as s

def run(exe,root,lang,pcm,consent=True):
    request=json.dumps({"language":lang,"mode":"pcm","consent":consent,"pcm":base64.b64encode(pcm).decode("ascii")}).encode()
    start=time.monotonic()
    p=subprocess.run([str(exe),str(root)],input=request,capture_output=True,timeout=30,check=True)
    if len(p.stdout)>32768:raise ValueError("worker output cap")
    result=json.loads(p.stdout)
    if result.get("status") not in ("ready","silence","unavailable","rejected"):raise ValueError("unknown worker reply")
    if result["status"]!="ready" and result.get("text",""):raise ValueError("unexpected non-ready transcript")
    result["seconds"]=round(time.monotonic()-start,3)
    return result

def main(fixtures,root,bridge,worker):
    root.mkdir()
    report={"scope":"new LAB native worker, PCM in memory; no product installation, ACL lease, physical capture or release claim","release_authorized":False,"negative":[],"positive":[],"proof_pass":False}
    def save():(root.parent/"native-whisper-proof.json").write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding="utf-8")
    def emit(x):print(json.dumps(x,ensure_ascii=True),flush=True);save()
    save()
    # Verify exact known runtime and model identities before executing anything.
    archive=root.parent/"whisper-native.zip"
    report["release"]=b.verified(b.RELEASE,archive,8*1024**2,b.RELEASE_SHA,3832432)
    src=b.unpack(archive,root.parent/"whisper-native-release")
    bin=root/"whisper"/"bin";bin.mkdir(parents=True)
    for dll in src.parent.glob("*.dll"):shutil.copyfile(dll,bin/dll.name)
    for name in ("whisper.dll","ggml.dll"):
        if not (bin/name).is_file():raise ValueError("official dependency missing: "+name)
    shutil.copyfile(bridge,bin/"ZeusWhisperBridge.dll")
    models=root/"whisper"/"models";models.mkdir()
    model=models/"ggml-small-q5_1.bin";sha,cap=b.MODELS["small-q5_1"]
    report["model"]=b.verified(b.MODEL_BASE+model.name,model,cap,sha)
    vad=models/"ggml-silero-v5.1.2.bin";report["vad"]=b.verified(v.VAD_URL,vad,2*1024**2,v.VAD_SHA)
    exe=root/"ZeusSTT.exe";shutil.copyfile(worker,exe)
    def inventory():
        result={}
        for p in root.rglob("*"):
            if p.is_file():
                with p.open("rb") as f:result[str(p.relative_to(root))]=hashlib.file_digest(f,"sha256").hexdigest()
        return result
    before=inventory();report["inventory"]=before;save()
    # Explicit negative consent and missing runtime before capture.
    rejection=run(exe,root,"pt",b"\0"*64000,False)
    if rejection["status"]!="rejected":raise ValueError("no-consent request was not rejected")
    report["consent_rejection"]=rejection
    missing=run(exe,root.parent/"missing-runtime","pt",b"\0"*64000)
    if missing["status"]!="unavailable":raise ValueError("missing runtime did not fail closed")
    report["missing_runtime"]=missing;save()
    for lang in b.LANGS:
        for kind in v.NEGATIVES:
            pcm=b"\0"*(64000 if kind=="silence-2" else 192000) if kind.startswith("silence") else v.non_speech_pcm(kind)
            reply=run(exe,root,lang,pcm)
            record={"language":lang,"control":kind,**reply};report["negative"].append(record);emit(record)
            if reply["status"]!="silence":raise ValueError("native silence gate failed")
    manifest=json.loads((fixtures/"manifest.json").read_text(encoding="utf-8"))
    if manifest["revision"]!=b.REV:raise ValueError("fixture revision mismatch")
    for lang,indices in s.WITNESSES.items():
        for i in indices:
            c=manifest["languages"][lang]["clips"][i]
            if c["file"]!=f"{lang}-{i}.pcm":raise ValueError("fixture path mismatch")
            pcm=(fixtures/c["file"]).read_bytes()
            if len(pcm)!=c["bytes"] or hashlib.sha256(pcm).hexdigest()!=c["sha256"]:raise ValueError("fixture identity mismatch")
            reply=run(exe,root,lang,pcm)
            record={"language":lang,"index":i,"reference":c["reference"],"exact":reply["status"]=="ready" and b.norm(reply.get("text",""))==c["reference"],**reply}
            report["positive"].append(record);emit(record)
    # No persistent files or changes in the runtime. No audio file is ever
    # supplied to the worker; all requests travel via bounded stdin PCM.
    report["runtime_unchanged"]=inventory()==before
    report["proof_pass"]=report["runtime_unchanged"] and all(r["exact"] for r in report["positive"]) and len(report["positive"])==4 and len(report["negative"])==8
    save()
    if not report["proof_pass"]:raise SystemExit("native worker proof failed")

if __name__=="__main__":main(*(pathlib.Path(x).resolve() for x in sys.argv[1:]))
