"""Separate offline voice detection from unmodified decoder input (LAB only)."""
import hashlib
import json
import pathlib
import re
import subprocess
import sys
import time
import wave
from lab.as01b_alt_stt import benchmark as b
from lab.as01b_alt_stt import vad_proof as v

# Upstream v1.8.2 examples/vad-speech-segments/speech.cpp prints this exact
# machine-checked result. Its CMake target is in the official release build.
DETECTION_LIMIT=8
WITNESSES={"pt":(2,5),"en":(2,3)}
HEADER=re.compile(r"Detected (\d+) speech segments:")
SEGMENT=re.compile(r"Speech segment (\d+): start = (\d+\.\d+), end = (\d+\.\d+)")

def parse_segments(stdout):
    lines=[line.strip() for line in stdout.splitlines() if line.strip()]
    if not lines:
        raise ValueError("missing independent VAD receipt")
    h=HEADER.fullmatch(lines[0])
    if not h:
        raise ValueError("invalid independent VAD receipt")
    n=int(h.group(1))
    if n>100 or len(lines)!=n+1:
        raise ValueError("invalid VAD segment count")
    segments=[]
    for i,line in enumerate(lines[1:]):
        m=SEGMENT.fullmatch(line)
        if not m or int(m.group(1))!=i:
            raise ValueError("invalid VAD segment")
        start,end=map(float,m.groups()[1:])
        # v1.8.2 C API reports centiseconds; capture is bounded to 6s.
        if not 0<=start<end<=650:
            raise ValueError("VAD segment outside bounded input")
        segments.append([start,end])
    return segments

def pcm_digest(file):
    with wave.open(str(file),"rb") as w:
        if (w.getnchannels(),w.getsampwidth(),w.getframerate())!=(1,2,16000) or not 0<w.getnframes()<=96000:
            raise ValueError("invalid PCM input")
        return hashlib.sha256(w.readframes(w.getnframes())).hexdigest()

def detect(exe,model,file):
    start=time.monotonic()
    result=subprocess.run([str(exe),"-f",str(file),"-vm",str(model),"-t","2","-np"],cwd=exe.parent,capture_output=True,timeout=DETECTION_LIMIT,check=True)
    if len(result.stdout)>32768:
        raise ValueError("oversized VAD receipt")
    segments=parse_segments(result.stdout.decode("utf-8",errors="strict"))
    return {"speech":bool(segments),"segments_centiseconds":segments,"seconds":round(time.monotonic()-start,3)}

def route(file,expected_sha,detector,decoder):
    """The no-speech branch never calls the decoder; speech receives same file."""
    start=time.monotonic()
    if pcm_digest(file)!=expected_sha:
        raise ValueError("input PCM digest mismatch")
    detection=detector(file)
    if pcm_digest(file)!=expected_sha:
        raise ValueError("detector changed PCM input")
    if not isinstance(detection.get("speech"),bool):
        raise ValueError("unknown detector result")
    if not detection["speech"]:
        return {"status":"silence","text":"","decoder_invoked":False,"detection":detection,"seconds":round(time.monotonic()-start,3)}
    result=decoder(file)
    if pcm_digest(file)!=expected_sha:
        raise ValueError("decoder changed PCM input")
    elapsed=round(time.monotonic()-start,3)
    if elapsed>b.LIMIT_SECONDS:
        raise TimeoutError("combined recognition budget exceeded")
    return {"status":"ready","text":result["text"],"decoder_invoked":True,"detection":detection,"decoder":result,"seconds":elapsed}

def proof(fixtures,work):
    work.mkdir()
    report={"scope":"isolated independent VAD gate; full original decoder input; no physical microphone or production approval","previous_vad_run":52026954765,"previous_vad_receipt":17942573609,"unchanged_decoder_run":52026073867,"unchanged_decoder_receipt":17942721884,"negative_controls":[],"positive_detection":{},"end_to_end":{},"proof_pass":False,"release_authorized":False}
    def save(): (work/"separate-vad-proof.json").write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding="utf-8")
    def emit(record):
        print(json.dumps(record,ensure_ascii=True),flush=True)
        save()
    save()
    files=b.load_fixtures(fixtures,work)
    for kind in v.NEGATIVES[2:]:b.wav(work/(kind+".wav"),v.non_speech_pcm(kind))
    archive=work/"cli.zip"
    report["cli"]=b.verified(b.RELEASE,archive,8*1024**2,b.RELEASE_SHA,3832432)
    exe=b.unpack(archive,work/"cli")
    detectors=list((work/"cli").rglob("vad-speech-segments.exe"))
    if len(detectors)!=1:
        raise ValueError("official VAD executable missing; stop before model acquisition")
    detector=detectors[0]
    vad=work/"ggml-silero-v5.1.2.bin"
    report["vad_model"]=b.verified(v.VAD_URL,vad,2*1024**2,v.VAD_SHA)
    report["detector_sha256"]=hashlib.sha256(detector.read_bytes()).hexdigest()
    save()
    def detection(file):return detect(detector,vad,file)
    def forbidden_decoder(file):raise ValueError("non-speech control improperly reached decoder")
    # Gate all 4 language-independent negative inputs before downloading the ASR model.
    for kind in v.NEGATIVES:
        file=work/(kind+".wav")
        result=route(file,pcm_digest(file),detection,forbidden_decoder)
        report["negative_controls"].append({"control":kind,**result})
        emit({"control":kind,**result})
    # Every baseline clip must be admitted, byte-identical. No ASR re-run here.
    for lang,clips in files.items():
        report["positive_detection"][lang]=[]
        for i,(file,ref,sha) in enumerate(clips):
            if pcm_digest(file)!=sha:
                raise ValueError("baseline audio changed")
            result=detection(file)
            if pcm_digest(file)!=sha or not result["speech"]:
                raise ValueError(f"VAD dropped or altered baseline speech {lang}-{i}")
            report["positive_detection"][lang].append({"index":i,"fixture_sha256":sha,**result})
            emit({"language":lang,"index":i,**result})
    model=work/("ggml-"+v.MODEL_NAME+".bin")
    sha,cap=b.MODELS[v.MODEL_NAME]
    report["model"]=b.verified(b.MODEL_BASE+model.name,model,cap,sha)
    save()
    # Regression witnesses were fixed by previous full baseline results, not
    # chosen from this new run. We verify composition rather than rebenchmarking.
    for lang,indices in WITNESSES.items():
        report["end_to_end"][lang]=[]
        for i in indices:
            file,ref,sha=files[lang][i]
            def decode(f):return b.invoke(exe,model,lang,f,work/f"{lang}-integrated-{i}")
            result=route(file,sha,detection,decode)
            result.update({"index":i,"reference":ref,"fixture_sha256":sha,"exact":result["status"]=="ready" and b.norm(result["text"])==ref})
            report["end_to_end"][lang].append(result)
            emit({"language":lang,**result})
    report["proof_pass"]=(
        len(report["negative_controls"])==4 and all(r["status"]=="silence" and not r["decoder_invoked"] for r in report["negative_controls"])
        and all(len(vv)==6 for vv in report["positive_detection"].values())
        and len(report["positive_detection"])==2
        and len(report["end_to_end"])==2
        and all(len(vv)==2 and all(r["exact"] for r in vv) for vv in report["end_to_end"].values())
    )
    save()
    if not report["proof_pass"]:raise SystemExit("separate gate failed; no product integration")

if __name__=="__main__":proof(*(pathlib.Path(x).resolve() for x in sys.argv[1:]))
