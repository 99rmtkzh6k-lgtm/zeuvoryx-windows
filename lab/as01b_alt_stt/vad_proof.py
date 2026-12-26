"""Isolated correction of observed non-speech hallucination, not product integration."""
import hashlib
import json
import math
import pathlib
import random
import struct
import sys
from lab.as01b_alt_stt import benchmark as b

# v1.8.2 README explicitly documents this VAD version and the -vm/--vad flags.
VAD_URL = "https://huggingface.co/ggml-org/whisper-vad/resolve/e5614ed76a5dd4b03fad5068c89efcd2617a9d1e/ggml-silero-v5.1.2.bin"
VAD_SHA = "29940d98d42b91fbd05ce489f3ecf7c72f0a42f027e4875919a28fb4c04ea2cf"
MODEL_NAME = "small-q5_1"
NEGATIVES = ("silence-2", "silence-6", "noise-2", "tone-2")

def non_speech_pcm(kind):
    if kind == "noise-2":
        rng = random.Random(327)
        values = [rng.randint(-512,512) for _ in range(32000)]
    elif kind == "tone-2":
        values = [round(512*math.sin(2*math.pi*440*i/16000)) for i in range(32000)]
    else:
        raise ValueError("unknown non-speech control")
    return struct.pack("<"+"h"*len(values),*values)

def no_transcription(result):
    # No keyword, bracket, punctuation or language-specific output filters.
    return isinstance(result.get("text"),str) and not result["text"].strip()

def proof(fixtures,work):
    work.mkdir()
    report={
        "scope":"isolated VAD correction; no product integration, release or physical microphone approval",
        "baseline_runs":[52026073867,52026112186],
        "baseline_receipts":[17942721884,17942373368],
        "baseline":{"pt":{"exact":2,"wer":9/63,"silence":"[MÚSICA DE FUNDO]"},"en":{"exact":2,"wer":10/57,"silence":"you"}},
        "configuration":{"model":MODEL_NAME,"vad":"silero-v5.1.2","vad_parameters":"upstream v1.8.2 defaults","cpu_threads":2,"no_output_filter":True,"worker_timeout_seconds":25},
        "language_results":{},
        "release_authorized":False,
        "proof_pass":False
    }
    def save():
        (work/"vad-proof.json").write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding="utf-8")
    def emit(record):
        print(json.dumps(record,ensure_ascii=True),flush=True)
        save()
    save()
    files=b.load_fixtures(fixtures,work)
    for kind in NEGATIVES[2:]:b.wav(work/(kind+".wav"),non_speech_pcm(kind))
    archive=work/"cli.zip"
    report["cli"]=b.verified(b.RELEASE,archive,8*1024**2,b.RELEASE_SHA,3832432)
    exe=b.unpack(archive,work/"cli")
    model=work/("ggml-"+MODEL_NAME+".bin")
    sha,cap=b.MODELS[MODEL_NAME]
    report["model"]=b.verified(b.MODEL_BASE+model.name,model,cap,sha)
    vad=work/"ggml-silero-v5.1.2.bin"
    report["vad_model"]=b.verified(VAD_URL,vad,2*1024**2,VAD_SHA)
    save()
    # Controls first: stop before expensive speech inference if the proven defect remains.
    for lang in b.LANGS:
        res={"controls":[],"clips":[]}
        report["language_results"][lang]=res
        for kind in NEGATIVES:
            file=work/(kind+".wav")
            reply=b.invoke(exe,model,lang,file,work/f"{lang}-{kind}",vad=vad)
            reply.update({"control":kind,"input_sha256":hashlib.sha256(file.read_bytes()).hexdigest(),"passed":no_transcription(reply)})
            res["controls"].append(reply)
            emit({"language":lang,**reply})
        res["controls_pass"]=all(r["passed"] for r in res["controls"])
    save()
    if not all(r["controls_pass"] for r in report["language_results"].values()):
        raise SystemExit("VAD did not eliminate non-speech output; stop without speech rerun")
    # The modified input pipeline must re-demonstrate positives on the identical clips.
    for lang in b.LANGS:
        res=report["language_results"][lang]
        for i,(file,ref,sha) in enumerate(files[lang]):
            reply=b.invoke(exe,model,lang,file,work/f"{lang}-speech-{i}",vad=vad)
            actual=b.norm(reply["text"]);e,n=b.errors(ref,actual)
            reply.update({"reference":ref,"fixture_sha256":sha,"exact":actual==ref,"word_errors":e,"reference_words":n})
            res["clips"].append(reply)
            emit({"language":lang,**reply})
        res["exact_count"]=sum(c["exact"] for c in res["clips"])
        res["wer"]=sum(c["word_errors"] for c in res["clips"])/sum(c["reference_words"] for c in res["clips"])
        save()
    report["proof_pass"]=all(r["controls_pass"] and r["exact_count"]>=1 for r in report["language_results"].values())
    save()
    if not report["proof_pass"]:
        raise SystemExit("VAD candidate did not preserve unchanged speech acceptance")

if __name__=="__main__":proof(*(pathlib.Path(x).resolve() for x in sys.argv[1:]))
