import pathlib
import sys
from lab.as01b_alt_stt import vad_proof as v
root=pathlib.Path(sys.argv[1])
(root/"silence-6.pcm").write_bytes(b"\0"*192000)
for kind in ("noise-2","tone-2"):
    (root/(kind+".pcm")).write_bytes(v.non_speech_pcm(kind))
