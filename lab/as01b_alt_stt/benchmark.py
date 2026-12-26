"""LAB-only offline Whisper comparison; same fixed natural PCM, no product changes."""
import ctypes
import hashlib
import json
import pathlib
import re
import stat
import subprocess
import sys
import time
import wave
import zipfile
from ctypes import wintypes
from lab.as01b_speech.diagnostic import fetch, norm, REV, LANGS, COUNT

RELEASE = "https://github.com/ggml-org/whisper.cpp/releases/download/v1.8.2/whisper-bin-x64.zip"
RELEASE_SHA = "b1514ebc099765e39fa37eb780b92a140a94c86bb0b3b3d98226b38825979732"
MODEL_BASE = "https://huggingface.co/ggerganov/whisper.cpp/resolve/c521a4b02f422512d734391fdf08bb08c0862f68/"
MODELS = {
    "base-q5_1": ("422f1ae452ade6f30a004d7e5c6a43195e4433bc370bf23fac9cc591f01a8898", 96*1024**2),
    "small-q5_1": ("ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb", 256*1024**2),
}
MAX_PCM = 192000
LIMIT_SECONDS = 25

def verified(url, path, cap, sha, size=None):
    receipt = fetch(url,path,cap)
    if receipt["observed_sha256"] != sha or (size is not None and receipt["bytes"] != size):
        path.unlink()
        raise ValueError("publisher identity mismatch")
    return receipt

def unpack(archive, dest):
    dest.mkdir()
    seen=set(); total=0
    with zipfile.ZipFile(archive) as z:
        for item in z.infolist():
            name=item.filename.rstrip("/")
            parts=name.split("/")
            if not name or "\\" in name or any(not re.fullmatch(r"[A-Za-z0-9_. -]+",p) or p in (".","..") or p.endswith((".", " ")) or p.split(".")[0].upper() in {"CON","PRN","AUX","NUL",*[f"COM{i}" for i in range(1,10)],*[f"LPT{i}" for i in range(1,10)]} for p in parts):
                raise ValueError("unsafe archive path")
            if name.casefold() in seen or stat.S_IFMT(item.external_attr >> 16) not in (0,stat.S_IFREG,stat.S_IFDIR):
                raise ValueError("duplicate or special archive entry")
            seen.add(name.casefold()); total+=item.file_size
            if len(seen)>256 or total>128*1024**2:
                raise ValueError("archive expansion cap")
            target=dest.joinpath(*parts)
            if item.is_dir():
                target.mkdir(parents=True,exist_ok=True)
            else:
                target.parent.mkdir(parents=True,exist_ok=True)
                with target.open("xb") as out, z.open(item) as src:
                    data=src.read(item.file_size+1)
                    if len(data)!=item.file_size: raise ValueError("archive member length mismatch")
                    out.write(data)
    exe=list(dest.rglob("whisper-cli.exe"))
    if len(exe)!=1: raise ValueError("unexpected CLI inventory")
    return exe[0]

def wav(path,data):
    if not data or len(data)>MAX_PCM or len(data)%2:
        raise ValueError("PCM bounds")
    with wave.open(str(path),"wb") as f:
        f.setparams((1,2,16000,0,"NONE",""))
        f.writeframes(data)

def errors(reference, actual):
    a,b=reference.split(),actual.split()
    row=list(range(len(b)+1))
    for i,x in enumerate(a,1):
        nxt=[i]
        for j,y in enumerate(b,1):
            nxt.append(min(row[j]+1,nxt[-1]+1,row[j-1]+(x!=y)))
        row=nxt
    return row[-1], len(a)

class Counter(ctypes.Structure):
    _fields_=[("cb",wintypes.DWORD),("PageFaultCount",wintypes.DWORD)]+[(x,ctypes.c_size_t) for x in ("PeakWorkingSetSize","WorkingSetSize","QuotaPeakPagedPoolUsage","QuotaPagedPoolUsage","QuotaPeakNonPagedPoolUsage","QuotaNonPagedPoolUsage","PagefileUsage","PeakPagefileUsage")]

def make_command(exe,model,lang,file,prefix,vad=None):
    command=[str(exe),"-m",str(model),"-f",str(file),"-l",lang,"-t","2","-ng","-nf","-tp","0","-oj","-of",str(prefix),"-np","-nt"]
    if vad is not None:
        command.extend(["--vad","-vm",str(vad)])
    return command

def invoke(exe,model,lang,file,prefix,vad=None):
    command=make_command(exe,model,lang,file,prefix,vad)
    args=(ctypes.WinDLL("psapi").GetProcessMemoryInfo)
    args.argtypes=[wintypes.HANDLE,ctypes.POINTER(Counter),wintypes.DWORD];args.restype=wintypes.BOOL
    t=time.monotonic();peak=0
    with prefix.with_suffix(".stdout").open("wb") as out,prefix.with_suffix(".stderr").open("wb") as err:
        proc=subprocess.Popen(command,cwd=exe.parent,stdout=out,stderr=err)
        try:
            while True:
                m=Counter(); m.cb=ctypes.sizeof(m)
                if args(int(proc._handle),ctypes.byref(m),m.cb):peak=max(peak,m.PeakWorkingSetSize)
                if proc.poll() is not None:break
                if time.monotonic()-t>LIMIT_SECONDS:
                    raise TimeoutError("candidate exceeds existing worker budget")
                time.sleep(.05)
            if proc.returncode: raise ValueError(f"CLI exit {proc.returncode}")
        finally:
            if proc.poll() is None:proc.kill();proc.wait()
    result=prefix.with_suffix(".json")
    if not result.is_file() or result.stat().st_size>1024**2:raise ValueError("invalid CLI JSON")
    obj=json.loads(result.read_text(encoding="utf-8"))
    segments=obj["transcription"]
    if not isinstance(segments,list) or any(not isinstance(s.get("text"),str) for s in segments):
        raise ValueError("unexpected transcription shape")
    text=" ".join(s["text"].strip() for s in segments).strip()
    return {"text":text,"seconds":round(time.monotonic()-t,3),"peak_working_set_bytes":peak or None}

def load_fixtures(fixtures,work):
    manifest=json.loads((fixtures/"manifest.json").read_text(encoding="utf-8"))
    if manifest["revision"]!=REV or set(manifest["languages"])!=set(LANGS):raise ValueError("fixture manifest mismatch")
    files={}
    for lang in LANGS:
        clips=manifest["languages"][lang]["clips"]
        if len(clips)!=COUNT or len({c["reference"] for c in clips})!=COUNT:raise ValueError("invalid fixture count")
        files[lang]=[]
        for i,c in enumerate(clips):
            if c["file"]!=f"{lang}-{i}.pcm":raise ValueError("fixture path mismatch")
            data=(fixtures/c["file"]).read_bytes()
            if len(data)!=c["bytes"] or hashlib.sha256(data).hexdigest()!=c["sha256"]:raise ValueError("fixture pin mismatch")
            file=work/f"{lang}-{i}.wav";wav(file,data)
            files[lang].append((file,c["reference"],c["sha256"]))
    for sec in (2,6):wav(work/f"silence-{sec}.wav",b"\0"*(32000*sec))
    return files

def main(fixtures,work):
    work.mkdir()
    report={"scope":"isolated comparison; no production changes; same 12 FLEURS fixtures as run 52025035458","baseline":{"run":52025035458,"pt_exact":0,"en_exact":0},"release_authorized":False,"candidates":{}}
    def save():
        (work/"benchmark.json").write_text(json.dumps(report,ensure_ascii=False,indent=2),encoding="utf-8")
    save()
    files=load_fixtures(fixtures,work)
    archive=work/"cli.zip"
    report["cli"]=verified(RELEASE,archive,8*1024**2,RELEASE_SHA,3832432);save()
    exe=unpack(archive,work/"cli")
    for name,(digest,cap) in MODELS.items():
        rec={"languages":{},"pass":False};report["candidates"][name]=rec;save()
        model=work/("ggml-"+name+".bin")
        try:
            rec["model"]=verified(MODEL_BASE+model.name,model,cap,digest);save()
            for lang in LANGS:
                res={"silence":[],"clips":[]};rec["languages"][lang]=res
                for sec in (2,6):
                    r=invoke(exe,model,lang,work/f"silence-{sec}.wav",work/f"{name}-{lang}-silence-{sec}")
                    res["silence"].append(r);save()
                for i,(file,ref,sha) in enumerate(files[lang]):
                    r=invoke(exe,model,lang,file,work/f"{name}-{lang}-{i}")
                    actual=norm(r["text"]);e,n=errors(ref,actual)
                    r.update({"reference":ref,"fixture_sha256":sha,"exact":actual==ref,"word_errors":e,"reference_words":n})
                    res["clips"].append(r);print(json.dumps({"model":name,"language":lang,**r},ensure_ascii=True),flush=True);save()
                res["exact_count"]=sum(c["exact"] for c in res["clips"])
                res["wer"]=sum(c["word_errors"] for c in res["clips"])/sum(c["reference_words"] for c in res["clips"])
                res["silence_pass"]=all(not r["text"].strip() for r in res["silence"])
            rec["pass"]=all(r["exact_count"]>=1 and r["silence_pass"] for r in rec["languages"].values())
        except Exception as e:
            rec["error"]=str(e);print(f"{name}: {e}",flush=True)
        finally:
            model.unlink(missing_ok=True);save()
    report["candidate_pass"]=any(c["pass"] for c in report["candidates"].values());save()
    if not report["candidate_pass"]:raise SystemExit("Neither candidate meets unchanged acceptance")

if __name__=="__main__":main(*(pathlib.Path(x).resolve() for x in sys.argv[1:]))
