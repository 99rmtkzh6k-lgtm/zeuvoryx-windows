"""Ephemeral Windows test of the pinned Vosk bytes, no microphone or product changes."""
import audioop
import ctypes
import json
import os
import pathlib
import shutil
import sys
import tempfile
import time
import wave
import zipfile
from as01b_verify_vosk import ASSETS,download,inspect

MANIFEST=json.loads(pathlib.Path(__file__).with_name("as01b_vosk_manifest.json").read_text(encoding="utf-8"))

def stage(key,root):
    expected=MANIFEST["components"][key]
    url,cap,_=ASSETS[key]
    archive=root/(key+".zip")
    actual=download(url,archive,cap,expected["bytes"])
    if actual["sha256"]!=expected["sha256"]:
        raise ValueError("pinned archive digest differs: "+key)
    checked=inspect(archive,key)
    into=root/key;into.mkdir()
    inventory={f["path"]:f for f in checked["files"]}
    import hashlib
    with zipfile.ZipFile(archive) as z:
        for item in z.infolist():
            if item.is_dir():continue
            name=item.filename.replace("\\","/").rstrip("/")
            info=inventory.pop(name)
            target=into.joinpath(*pathlib.PurePosixPath(name).parts)
            if not target.is_relative_to(into):raise ValueError("extraction escaped root")
            target.parent.mkdir(parents=True,exist_ok=True)
            with z.open(item) as source,target.open("xb") as dest:
                shutil.copyfileobj(source,dest)
            with target.open("rb") as stream:
                if hashlib.file_digest(stream,"sha256").hexdigest()!=info["sha256"] or target.stat().st_size!=info["bytes"]:
                    raise ValueError("extracted bytes differ")
    if inventory:raise ValueError("missing extracted inventory")
    return into

def pcm(path):
    with wave.open(str(path),"rb") as w:
        if w.getsampwidth()!=2 or w.getnchannels() not in (1,2) or w.getnframes()>w.getframerate()*15:
            raise ValueError("invalid speech fixture WAV")
        data=w.readframes(w.getnframes());rate=w.getframerate()
        if w.getnchannels()==2:data=audioop.tomono(data,2,.5,.5)
        if rate!=16000:data,_=audioop.ratecv(data,2,1,rate,16000,None)
        return data+b"\x00"*(16000*2)

def signatures(dll):
    for name,args,ret in [
        ("vosk_set_log_level",[ctypes.c_int],None),
        ("vosk_model_new",[ctypes.c_char_p],ctypes.c_void_p),
        ("vosk_model_free",[ctypes.c_void_p],None),
        ("vosk_recognizer_new",[ctypes.c_void_p,ctypes.c_float],ctypes.c_void_p),
        ("vosk_recognizer_accept_waveform",[ctypes.c_void_p,ctypes.c_char_p,ctypes.c_int],ctypes.c_int),
        ("vosk_recognizer_final_result",[ctypes.c_void_p],ctypes.c_char_p),
        ("vosk_recognizer_result",[ctypes.c_void_p],ctypes.c_char_p),
        ("vosk_recognizer_free",[ctypes.c_void_p],None),
    ]:
        f=getattr(dll,name);f.argtypes=args;f.restype=ret

def recognize(dll,model,data):
    r=dll.vosk_recognizer_new(model,16000.0)
    if not r:raise ValueError("recognizer creation failed")
    texts=[]
    try:
        for start in range(0,len(data),8000):
            chunk=data[start:start+8000]
            result=dll.vosk_recognizer_accept_waveform(r,chunk,len(chunk))
            if result<0:raise ValueError("recognizer rejected PCM")
            if result==1:texts.append(json.loads(dll.vosk_recognizer_result(r))["text"])
        texts.append(json.loads(dll.vosk_recognizer_final_result(r))["text"])
        return " ".join(t for t in texts if t).strip()
    finally:dll.vosk_recognizer_free(r)

def main():
    fixtures=pathlib.Path(sys.argv[1])
    report_path=pathlib.Path(sys.argv[2])
    report={"scope":"pinned native Vosk runtime, generated WAV and silence controls only","models":{},"microphone_capture_verified":False,"release_authorized":False}
    def save():report_path.write_text(json.dumps(report,indent=2)+"\n",encoding="utf-8")
    save()
    with tempfile.TemporaryDirectory(prefix="zvx-vosk-run-") as tmp:
        root=pathlib.Path(tmp)
        engine=stage("engine",root)
        lib=list(engine.rglob("libvosk.dll"))
        if len(lib)!=1:raise ValueError("runtime DLL inventory differs")
        with os.add_dll_directory(str(lib[0].parent)):
            dll=ctypes.CDLL(str(lib[0]),winmode=0x1100)
            signatures(dll);dll.vosk_set_log_level(-1)
            for lang in ("pt","en","es"):
                folder=stage(lang,root)
                model_files=list(folder.rglob("final.mdl"))
                if len(model_files)!=1:raise ValueError("model inventory differs")
                model_dir=model_files[0].parent
                if model_dir.name=="am":model_dir=model_dir.parent
                start=time.monotonic();m=dll.vosk_model_new(str(model_dir).encode("utf-8"))
                if not m:raise ValueError("model load failed: "+lang)
                try:
                    silence=recognize(dll,m,b"\x00"*(16000*2*2))
                    if silence:raise ValueError("silence hallucination: "+lang)
                    rec={"model_load":"PASS","silence":"PASS","positive":False}
                    fixture=fixtures/(lang+".wav")
                    if fixture.is_file():
                        text=recognize(dll,m,pcm(fixture))
                        expected={"en":("hello","how are you"),"pt":("olá","ola","bom dia"),"es":("hola","buenos días","buenos dias")}[lang]
                        if not any(word in text.lower() for word in expected):raise ValueError("speech fixture mismatch "+lang+": "+repr(text))
                        rec.update({"positive":True,"text":text})
                    elif lang=="en":raise ValueError("required English speech fixture unavailable")
                    else:rec["positive_limit"]="local SAPI locale unavailable"
                    rec["seconds"]=round(time.monotonic()-start,3)
                    report["models"][lang]=rec;save()
                    print(json.dumps({"language":lang,**rec},ensure_ascii=True),flush=True)
                finally:dll.vosk_model_free(m)
            # Explicit FreeLibrary before deleting the ephemeral DLL directory.
            ctypes.windll.kernel32.FreeLibrary.argtypes=[ctypes.c_void_p]
            ctypes.windll.kernel32.FreeLibrary.restype=ctypes.c_int
            if not ctypes.windll.kernel32.FreeLibrary(dll._handle):raise OSError("FreeLibrary failed")
    report["runtime_execution_verified"]=True
    report["temporary_bytes_removed"]=True
    save()

if __name__=="__main__":main()
