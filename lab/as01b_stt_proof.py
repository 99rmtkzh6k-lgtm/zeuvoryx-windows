"""LAB only: exact pinned Vosk bytes and local speech through the Go recognizer."""
import os
import pathlib
import subprocess
import sys
import tempfile
from as01b_vosk_runtime_proof import stage, pcm

def main():
    fixture=pathlib.Path(sys.argv[1])
    with tempfile.TemporaryDirectory(prefix="zvx-stt-go-") as d:
        root=pathlib.Path(d)
        for key in ("engine","pt","en","es"):
            stage(key,root)
        (root/"en.pcm").write_bytes(pcm(fixture))
        env=dict(os.environ,ZEUS_STT_LAB_ROOT=str(root),CGO_ENABLED="0")
        subprocess.run(["go","test","-count=1","-v","-timeout","150s","./lab/as01b_stt"],env=env,check=True,timeout=190)
    print("AS01B_GO_STT_TEMPORARY_BYTES_REMOVED")

if __name__=="__main__":
    main()
