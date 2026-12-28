"""LAB item 20 only: exact C2PA custody and non-mutating composition extension."""
import argparse
import hashlib
import http.client
import io
import json
import os
import pathlib
import re
import shutil
import stat
import subprocess
import urllib.request
import zipfile
from lab.as00_product import compose as c, package_product as installer

ORIGIN=17505201827
ORIGIN_SHA="3ebe04db86cf68c39adda30714cd331296096616"
ORIGIN_ZIP="ae33013245aff17a1f667afa6b887e5428e47dbc4c2b1a81a1da5e2170f2ee36"
CUSTODY=18013944570
CUSTODY_ZIP="e051bfeee57d69670b33dcbde6e8aded3e3853f376a85a6450a44933c34ee54b"
TOOL_SHA="53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1"
TOOL_BYTES=29233152
LEAF="media-verifier/c2patool.exe"
LICENSES={"media-verifier/LICENSE-APACHE","media-verifier/LICENSE-MIT"}
RUNTIME_FILES=LICENSES|{LEAF,"media-verifier/README.md","media-verifier/CHANGELOG.md"}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def need(ok,reason):
    if not ok:
        raise ValueError(reason)

def read_json(path):
    c.ordinary(path)
    return json.loads(path.read_text(encoding="utf-8"))

def write_json(path,data):
    with path.open("x",encoding="utf-8") as stream:
        json.dump(data,stream,indent=2,sort_keys=True)
        stream.write("\n")

def collect(out):
    """Recover exact custody and only additional members of its original media folder."""
    out.mkdir(parents=True,exist_ok=False)
    repo=os.environ["GITHUB_REPOSITORY"]
    zdata=subprocess.check_output(["gh","api",f"repos/{repo}/actions/artifacts/{CUSTODY}/zip"])
    need(len(zdata)==11516342 and digest(zdata)==CUSTODY_ZIP,"custody ZIP identity mismatch")
    with zipfile.ZipFile(io.BytesIO(zdata)) as z:
        need(z.namelist()==["c2patool.exe.bin"],"custody member inventory differs")
        binary=z.read("c2patool.exe.bin")
    need(len(binary)==TOOL_BYTES and digest(binary)==TOOL_SHA,"custody executable identity mismatch")
    base=f"/repos/{repo}/actions/artifacts/{ORIGIN}"
    conn=http.client.HTTPSConnection("api.github.com",timeout=30)
    headers={"Authorization":"Bearer "+os.environ["GH_TOKEN"],"User-Agent":"zeuvoryx-lab-c2pa20"}
    conn.request("GET",base,headers=headers)
    r=conn.getresponse()
    need(r.status==200,"historical source metadata unavailable")
    meta=json.load(r)
    need(meta["workflow_run"]["head_sha"]==ORIGIN_SHA and meta["digest"]=="sha256:"+ORIGIN_ZIP and not meta["expired"],"historical source mismatch or expired")
    size=meta["size_in_bytes"]
    conn.request("GET",base+"/zip",headers=headers)
    r=conn.getresponse()
    need(r.status==302,"historical source redirect unavailable")
    url=r.getheader("Location")
    need(url and url.startswith("https://"),"invalid artifact redirect")
    conn.close()
    class Remote(io.RawIOBase):
        pos=0
        def tell(self): return self.pos
        def seekable(self): return True
        def seek(self,n,w=0):
            self.pos=[0,self.pos,size][w]+n
            return self.pos
        def read(self,n=-1):
            start=self.pos
            end=size if n<0 else min(start+n,size)
            if end<=start:return b""
            need(0<=start and end-start<4000000,"refuse broad source read")
            span=f"{start}-{end-1}"
            with urllib.request.urlopen(urllib.request.Request(url,headers={"Range":"bytes="+span}),timeout=90) as q:
                need(q.status==206 and q.headers["Content-Range"]==f"bytes {span}/{size}","artifact range refused")
                data=q.read(end-start)
            need(len(data)==end-start,"short source range")
            self.pos=end
            return data
    media=out/"media"
    folder=media/"media-verifier"
    folder.mkdir(parents=True)
    (folder/"c2patool.exe").write_bytes(binary)
    with zipfile.ZipFile(Remote()) as z:
        entries=[i for i in z.infolist() if i.filename.startswith("media-verifier/") and not i.is_dir()]
        names=[i.filename for i in entries]
        need(len(names)==len({n.casefold() for n in names}) and LEAF in names and LICENSES.issubset(names),"incomplete or duplicate original media inventory")
        need(next(i.file_size for i in entries if i.filename==LEAF)==TOOL_BYTES,"origin size differs")
        print("C2PA20_ORIGINAL_MEMBERS",json.dumps([(i.filename,i.file_size) for i in entries]),flush=True)
        # Original vendor sample directory contains test images and signing keys.
        # Verification calls the executable directly, with no sample trust configuration.
        # Keep the original artifact as-is; never copy example signing material into runtime.
        excluded=[{"path":i.filename,"bytes":i.file_size} for i in entries if i.filename.startswith("media-verifier/sample/")]
        need(set(names)==RUNTIME_FILES|{i["path"] for i in excluded},"unexpected non-sample media member")
        for entry in entries:
            if entry.filename==LEAF or entry.filename not in RUNTIME_FILES:continue
            parts=entry.filename.split("/")
            need(len(parts)==2 and all(x not in ("",".","..") for x in parts),"unsafe media member")
            c.safe(parts[1])
            need(not stat.S_ISLNK(entry.external_attr >> 16),"symlink media member")
            need(entry.file_size<=1000000,"unexpected large notice")
            data=z.read(entry)
            need(b"\x00" not in data,"unexpected binary notice")
            with (folder/parts[1]).open("xb") as stream:
                stream.write(data)
    files=c.inventory(media)
    need(files[LEAF]=={"sha256":TOOL_SHA,"bytes":TOOL_BYTES} and set(files)==RUNTIME_FILES,"media staging identity differs")
    receipt={"scope":"isolated C2PA 0.29.0 media custody, not signature trust","source_artifact":ORIGIN,"source_commit":ORIGIN_SHA,"source_zip_sha256_metadata":ORIGIN_ZIP,"custody_artifact":CUSTODY,"custody_zip_sha256_verified":CUSTODY_ZIP,"files":files,"excluded_vendor_samples":excluded}
    write_json(out/"media.json",receipt)
    print("C2PA20_MEDIA",json.dumps(receipt,sort_keys=True),flush=True)

RECOVERED_ARTIFACT=18073127033
RECOVERED_ZIP="fc6a0c9493127942171c907bb969ab0742d8c3141b95658ca276faf7433e67e9"
RECOVERED_FILES={"media-verifier/CHANGELOG.md":{"bytes":43315,"sha256":"082dab9b37af22901ec4a4636b1741655c6a4192e5d00e047d2fa9d6cbd9ac97"},"media-verifier/LICENSE-APACHE":{"bytes":11335,"sha256":"86bdd5dafab77451044b6fd6d2efab23e3410ce658eb097f04c04f4f54aed62f"},"media-verifier/LICENSE-MIT":{"bytes":1083,"sha256":"89375a50de90d2dcaa04406086da832ad452ebcaf6ab402ef3d51b8401a67c71"},"media-verifier/README.md":{"bytes":3826,"sha256":"294c8cf8456c6f40a7233788f8e622973ba481c7b33087681c0147667e30b4aa"},"media-verifier/c2patool.exe":{"bytes":29233152,"sha256":"53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1"}}

def restore(out):
    """Reuse the successful media recovery from run 52350362148, without reopening the historical source."""
    out.mkdir(parents=True,exist_ok=False)
    repo=os.environ["GITHUB_REPOSITORY"]
    data=subprocess.check_output(["gh","api",f"repos/{repo}/actions/artifacts/{RECOVERED_ARTIFACT}/zip"])
    need(len(data)==11533558 and digest(data)==RECOVERED_ZIP,"recovered media artifact identity mismatch")
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        names=[i.filename for i in z.infolist() if not i.is_dir()]
        expected={"media.json"}|{"media/"+n for n in RECOVERED_FILES}
        need(len(names)==len(expected) and set(names)==expected,"recovered media artifact inventory mismatch")
        for name in sorted(expected):
            target=out.joinpath(*name.split("/"))
            target.parent.mkdir(parents=True,exist_ok=True)
            with target.open("xb") as stream:
                stream.write(z.read(name))
    need(c.inventory(out/"media")==RECOVERED_FILES,"recovered media hash mismatch")
    receipt=read_json(out/"media.json")
    need(receipt["files"]==RECOVERED_FILES and receipt["source_artifact"]==ORIGIN and receipt["source_commit"]==ORIGIN_SHA and receipt["custody_artifact"]==CUSTODY and receipt["custody_zip_sha256_verified"]==CUSTODY_ZIP and receipt["source_zip_sha256_metadata"]==ORIGIN_ZIP,"recovered receipt mismatch")
    print("C2PA20_RECOVERED_MEDIA_REUSED",RECOVERED_ARTIFACT,RECOVERED_ZIP,flush=True)

def attach(base,media_bundle,work,receipt_sha,media_receipt_sha):
    """Extend a verified composition into a separate LAB copy; no installation."""
    c.ordinary(base)
    c.ordinary(media_bundle)
    rp=base/"product-composition.json"
    mp=media_bundle/"media.json"
    need(re.fullmatch("[0-9a-f]{64}",receipt_sha) and c.runtime.digest(rp)==receipt_sha,"base receipt identity differs")
    need(re.fullmatch("[0-9a-f]{64}",media_receipt_sha) and c.runtime.digest(mp)==media_receipt_sha,"media receipt identity differs")
    r=read_json(rp)
    m=read_json(mp)
    before=c.inventory(base/"payload")
    extra=c.inventory(media_bundle/"media")
    need(r["result"]=="PASS_COMPOSITION_ONLY" and r["installer_created"] is False and r["release_authorized"] is False and r["files"]==before and r["file_count"]==len(before) and r["bytes"]==sum(v["bytes"] for v in before.values()),"base composition mismatch")
    need(before[c.APP]["sha256"]==r["identity_exe_sha256"],"base EXE mismatch")
    c.require_pe(base/"payload"/c.APP)
    need(extra==m["files"] and extra[LEAF]=={"sha256":TOOL_SHA,"bytes":TOOL_BYTES} and set(extra)==RUNTIME_FILES and m["source_artifact"]==ORIGIN and m["source_commit"]==ORIGIN_SHA and m["source_zip_sha256_metadata"]==ORIGIN_ZIP and m["custody_artifact"]==CUSTODY and m["custody_zip_sha256_verified"]==CUSTODY_ZIP,"media composition mismatch")
    need(all(n.startswith("media-verifier/") for n in extra) and not any(n.casefold().startswith("media-verifier/") or n.casefold()=="media-verifier" for n in before),"refuse existing helper or collision")
    c.require_pe(media_bundle/"media"/LEAF)
    work.mkdir(parents=True,exist_ok=False)
    shutil.copytree(base/"payload",work/"payload")
    shutil.copytree(media_bundle/"media"/"media-verifier",work/"payload"/"media-verifier")
    combined={**before,**extra}
    need(c.inventory(work/"payload")==combined and c.inventory(base/"payload")==before and c.runtime.digest(rp)==receipt_sha,"composition parity failed")
    receipt={**r,"scope":r["scope"]+"; isolated C2PA20 extension, no release","files":combined,"file_count":len(combined),"bytes":sum(v["bytes"] for v in combined.values()),"c2pa20":{"base_receipt_sha256":receipt_sha,"media_receipt_sha256":media_receipt_sha,"source":m,"unchanged_files":len(before)}}
    write_json(work/"product-composition.json",receipt)
    print("C2PA20_COMPOSITION",len(before),"unchanged;",len(extra),"exact added files",flush=True)
    return receipt

def proof(base,media,work,icon):
    # Current native test harness and real preserved assets, NOT a full installed product.
    payload=base/"payload"
    files=c.inventory(payload)
    gallery=[n for n in files if n.startswith("ClassicsRoom/nova-sala/gallery/art/") and n.endswith(".jpg")]
    need(len(gallery)==12,"fixture gallery differs")
    source=(os.environ["GITHUB_SHA"],int(os.environ["GITHUB_RUN_ID"]),0)
    receipt={"scope":"current integration test harness and frozen assets; not full bundle","result":"PASS_COMPOSITION_ONLY","source_commit":source[0],"source_run":source[1],"source_artifact":source[2],"identity_exe_sha256":files[c.APP]["sha256"],"file_count":len(files),"bytes":sum(v["bytes"] for v in files.values()),"files":files,"installer_created":False,"release_authorized":False}
    write_json(base/"product-composition.json",receipt)
    sha=c.runtime.digest(base/"product-composition.json")
    media_sha=c.runtime.digest(media/"media.json")
    result=attach(base,media,work,sha,media_sha)
    # Prove the unchanged installer composer consumes the extended manifest, without compiling it.
    installer.build(work,icon,exe_sha=receipt["identity_exe_sha256"],source=source)
    iss=(work/"product.iss").read_text(encoding="utf-8")
    for n in result["c2pa20"]["source"]["files"]:
        need(('Source: "payload\\'+n.replace("/","\\")+'"') in iss,"installer source missing: "+n)
    print("C2PA20_INSTALLER_LIST_PASS (not compiled or installed)",flush=True)
    try: attach(work,media,work.parent/"duplicate",c.runtime.digest(work/"product-composition.json"),media_sha)
    except ValueError as e:
        need("existing helper" in str(e),"unexpected duplicate refusal: "+str(e))
        print("C2PA20_DUPLICATE_REFUSED",flush=True)
    else: raise ValueError("duplicate helper accepted")
    # Test corrupted input receipt without mutating the originals.
    try: attach(base,media,work.parent/"badpin",sha,"0"*64)
    except ValueError as e:
        need("media receipt identity" in str(e),"unexpected corrupt receipt refusal")
        print("C2PA20_BAD_PIN_REFUSED",flush=True)
    else: raise ValueError("bad pin accepted")

if __name__=="__main__":
    p=argparse.ArgumentParser()
    sub=p.add_subparsers(dest="cmd",required=True)
    a=sub.add_parser("collect");a.add_argument("out",type=pathlib.Path)
    a=sub.add_parser("restore");a.add_argument("out",type=pathlib.Path)
    a=sub.add_parser("proof")
    for n in ("base","media","work","icon"):a.add_argument(n,type=pathlib.Path)
    a=sub.add_parser("attach")
    for n in ("base","media","work"):a.add_argument(n,type=pathlib.Path)
    a.add_argument("receipt_sha");a.add_argument("media_receipt_sha")
    a=p.parse_args()
    if a.cmd=="collect":collect(a.out)
    elif a.cmd=="restore":restore(a.out)
    elif a.cmd=="proof":proof(a.base,a.media,a.work,a.icon)
    else:attach(a.base,a.media,a.work,a.receipt_sha,a.media_receipt_sha)
