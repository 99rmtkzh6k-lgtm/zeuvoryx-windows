"""Assemble the exact hybrid runtime for the isolated Windows gate."""
import hashlib
import json
import pathlib
import shutil
import sys

from lab.as01b_alt_stt import benchmark as b, vad_proof as v
from lab.as01b_stage_protected import inventory, pinned, stage

# From the authenticated receipt 17943895332; only freshly compiled local
# binaries may differ. Every third-party file must keep its proven identity.
KNOWN = {
 "whisper/bin/ggml-base.dll": "3eefa9a256a7ef4774ec07d553ccecb771498a92000d0db7ab3443d79b795e86",
 "whisper/bin/ggml-cpu.dll": "91240f9a352783312430e3b5d816621675afd2dfb9df28161bea235c4b7f1ce3",
 "whisper/bin/ggml.dll": "4f681cca3014879e623b9b44f69b0864a9ddd530c32ce05c106105f4eec0897a",
 "whisper/bin/SDL2.dll": "de23db1694a3c7a4a735e7ecd3d214b2023cc2267922c6c35d30c7fc7370d677",
 "whisper/bin/whisper.dll": "4155edb6868810b56423cb0089fee85f4e8739fb86053b269f4e7c6350ec61ff",
 "whisper/models/ggml-silero-v5.1.2.bin": v.VAD_SHA,
 "whisper/models/ggml-small-q5_1.bin": b.MODELS["small-q5_1"][0],
}
LOCAL = {"ZeusSTT.exe", "whisper/bin/ZeusWhisperBridge.dll"}

def manifest_for(actual, legacy):
    expected = {p: r for p, r in legacy.items() if p.startswith(("engine/", "es/"))}
    if len(expected) != 20 or set(actual) != set(expected) | set(KNOWN) | LOCAL:
        raise ValueError("hybrid inventory coverage differs")
    for p, row in actual.items():
        if row["bytes"] <= 0 or len(row["sha256"]) != 64:
            raise ValueError("invalid file metadata")
        if p in expected and row != expected[p]:
            raise ValueError("Vosk bytes differ: " + p)
        if p in KNOWN and row["sha256"] != KNOWN[p]:
            raise ValueError("Whisper bytes differ: " + p)
    return {"scope":"trusted CI-built hybrid candidate; internal LAB only",
            "files":[{"path":k, **actual[k]} for k in sorted(actual) if k != "ZeusSTT.exe"],
            "worker_sha256":actual["ZeusSTT.exe"]["sha256"],
            "release_authorized":False}

def main(root, scratch, bridge, worker, manifest):
    root.mkdir()
    scratch.mkdir()
    for key in ("engine", "es"):
        shutil.copytree(stage(key, scratch), root/key)
    archive = scratch/"whisper.zip"
    b.verified(b.RELEASE, archive, 8*1024**2, b.RELEASE_SHA, 3832432)
    exe = b.unpack(archive, scratch/"release")
    bin = root/"whisper/bin"; bin.mkdir(parents=True)
    for name in KNOWN:
        if name.startswith("whisper/bin/"):
            shutil.copyfile(exe.parent/pathlib.PurePosixPath(name).name,root/name)
    shutil.copyfile(bridge,bin/"ZeusWhisperBridge.dll")
    models=root/"whisper/models"; models.mkdir()
    model=models/"ggml-small-q5_1.bin"; digest,cap=b.MODELS["small-q5_1"]
    b.verified(b.MODEL_BASE+model.name,model,cap,digest)
    b.verified(v.VAD_URL,models/"ggml-silero-v5.1.2.bin",2*1024**2,v.VAD_SHA)
    shutil.copyfile(worker,root/"ZeusSTT.exe")
    report=manifest_for(inventory(root),pinned())
    manifest.write_text(json.dumps(report,indent=2)+"\n",encoding="utf-8")
    print("HYBRID_29_FILES_PINNED", report["worker_sha256"],flush=True)

if __name__=="__main__":
    main(*(pathlib.Path(x).resolve() for x in sys.argv[1:]))
