"""LAB only: record official Vosk candidate bytes; do not extract or execute."""
import hashlib
import json
import pathlib
import re
import stat
import sys
import tempfile
import urllib.request
import zipfile
from urllib.parse import urlsplit

ASSETS = {
    "engine": ("https://github.com/alphacep/vosk-api/releases/download/v0.3.45/vosk-win64-0.3.45.zip", 64*1024**2, 14882445),
    "pt": ("https://alphacephei.com/vosk/models/vosk-model-small-pt-0.3.zip", 96*1024**2, None),
    "en": ("https://alphacephei.com/vosk/models/vosk-model-small-en-us-0.15.zip", 96*1024**2, None),
    "es": ("https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip", 96*1024**2, None),
}
LICENSE_URL = "https://raw.githubusercontent.com/alphacep/vosk-api/cf2560c9f8a49d3d366b433fdabd78c518231bec/COPYING"
LICENSE_BLOB = "ab6497f4aa0723b6f3bf344a4dc1a1f186bcc310"
HOSTS = {"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com", "raw.githubusercontent.com", "alphacephei.com", "www.alphacephei.com"}
CHUNK = 1024*1024

def allowed(url):
    p = urlsplit(url)
    return p.scheme == "https" and p.hostname in HOSTS and p.username is None and p.password is None and p.port in (None,443)

class Redirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if not allowed(newurl):
            raise ValueError("non-official redirect host: " + str(urlsplit(newurl).hostname))
        return super().redirect_request(req, fp, code, msg, headers, newurl)

def download(url, target, cap, expected_size=None):
    if not allowed(url):
        raise ValueError("non-official source")
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), Redirect())
    digest = hashlib.sha256()
    size = 0
    with opener.open(url, timeout=45) as response, target.open("xb") as out:
        if not allowed(response.geturl()):
            raise ValueError("non-official final host")
        while data := response.read(CHUNK):
            size += len(data)
            if size > cap:
                raise ValueError("download size limit")
            digest.update(data);out.write(data)
    if size == 0 or (expected_size is not None and size != expected_size):
        raise ValueError("wrong candidate byte count")
    return {"url":url,"bytes":size,"sha256":digest.hexdigest()}

def inspect(path,kind):
    names=set();files=[];total=0
    with zipfile.ZipFile(path) as bundle:
        for entry in bundle.infolist():
            name=entry.filename.replace("\\","/").rstrip("/")
            # A ZIP may contain an explicit current-directory marker. It has
            # no payload and is not an extraction path. Reject all other empty roots.
            if entry.is_dir() and entry.file_size==0 and name==".":
                continue
            parts=pathlib.PurePosixPath(name).parts
            norm=name.casefold()
            if not parts or name.startswith("/") or any(p in (".","..") or (not re.fullmatch(r"[A-Za-z0-9_. -]+",p) and not (kind=="engine" and p=="libstdc++-6.dll")) or p.endswith((".", " ")) or p.split(".")[0].upper() in {"CON","PRN","AUX","NUL",*[f"COM{i}" for i in range(1,10)],*[f"LPT{i}" for i in range(1,10)]} for p in parts) or norm in names:
                raise ValueError("unsafe or duplicate archive path in "+kind+": "+repr(name[:240]))
            names.add(norm)
            if stat.S_IFMT(entry.external_attr>>16) not in (0,stat.S_IFREG,stat.S_IFDIR):
                raise ValueError("special archive entry")
            total+=entry.file_size
            if total>512*1024**2 or len(names)>4096:
                raise ValueError("archive expansion limit")
            if entry.is_dir():
                continue
            h=hashlib.sha256();size=0
            with bundle.open(entry) as source:
                while data:=source.read(CHUNK):
                    size+=len(data)
                    if size>entry.file_size:raise ValueError("entry size overflow")
                    h.update(data)
            if size!=entry.file_size:raise ValueError("entry size mismatch")
            files.append({"path":name,"bytes":size,"sha256":h.hexdigest()})
    leaves=[pathlib.PurePosixPath(f["path"]).name.lower() for f in files]
    if kind=="engine":
        if leaves.count("libvosk.dll")!=1:raise ValueError("expected one libvosk.dll")
    elif "final.mdl" not in leaves or not any(n.endswith(".fst") for n in leaves) or not any(n.endswith(".conf") for n in leaves):
        raise ValueError("incomplete model archive")
    return {"expanded_bytes":total,"files":files,"notice_files":[f["path"] for f in files if re.match(r"(?i)^(license|notice|copying)([._-]|$)",pathlib.PurePosixPath(f["path"]).name)]}

def main():
    output=pathlib.Path(sys.argv[1])
    report={"scope":"official candidate provenance and bytes only","catalog":"https://alphacephei.com/vosk/models","api_revision":"cf2560c9f8a49d3d366b433fdabd78c518231bec","upstream_model_license_classification":"Apache-2.0","artifacts":{},"execution_verified":False,"microphone_verified":False,"release_authorized":False}
    def save():output.write_text(json.dumps(report,indent=2)+"\n",encoding="utf-8")
    save()
    with tempfile.TemporaryDirectory(prefix="zvx-vosklab-") as tmp:
        root=pathlib.Path(tmp);lic=root/"COPYING"
        rec=download(LICENSE_URL,lic,64*1024,10173)
        data=lic.read_bytes()
        if hashlib.sha1(f"blob {len(data)}\0".encode()+data).hexdigest()!=LICENSE_BLOB or b"Apache License" not in data:raise ValueError("API license blob differs")
        report["api_license"]={**rec,"git_blob":LICENSE_BLOB};save()
        for key,(url,cap,size) in ASSETS.items():
            p=root/(key+".zip")
            rec=download(url,p,cap,size)
            report["artifacts"][key]={**rec,**inspect(p,key)}
            print(json.dumps({"candidate":key,**rec,"file_count":len(report["artifacts"][key]["files"]),"notice_files":report["artifacts"][key]["notice_files"]}),flush=True)
            save()
    report["candidate_bytes_verified"]=True
    report["temporary_bytes_removed"]=True
    save()
if __name__=="__main__":main()
