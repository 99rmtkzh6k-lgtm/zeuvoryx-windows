"""LAB only: independently verified Vosk archives, process isolation, and inventory."""
import hashlib
import json
import os
import pathlib
import subprocess
import sys
import tempfile
from as01b_vosk_runtime_proof import stage, pcm

def main():
    fixture=pathlib.Path(sys.argv[1])
    with tempfile.TemporaryDirectory(prefix="zvx-stt-worker-") as d:
        root=pathlib.Path(d)
        for key in ("engine","pt","en","es"):
            component=stage(key,root)
            for path in sorted(component.rglob("*")):
                if path.is_file():
                    with path.open("rb") as stream:
                        digest=hashlib.file_digest(stream,"sha256").hexdigest()
                    print("AS01B_PINNED_FILE "+json.dumps({"path":path.relative_to(root).as_posix(),"bytes":path.stat().st_size,"sha256":digest}),flush=True)
        (root/"en.pcm").write_bytes(pcm(fixture))
        exe=root/"ZeusSTT.exe"
        env=dict(os.environ,ZEUS_STT_LAB_ROOT=str(root),ZEUS_STT_LAB_WORKER=str(exe),CGO_ENABLED="0")
        subprocess.run(["go","build","-trimpath","-o",str(exe),"./lab/as01b_stt_worker"],env=env,check=True,timeout=120)
        subprocess.run(["go","test","-count=1","-v","-timeout","150s","-run","^TestWorkerRealLAB$","./lab/as01b_stt"],env=env,check=True,timeout=190)
    print("AS01B_WORKER_TEMPORARY_BYTES_REMOVED")

if __name__=="__main__":
    main()
