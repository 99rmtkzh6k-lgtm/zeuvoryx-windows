"""K01 composition guard. Only controlled internal LAB evidence; never release.
The verified selected source manifest and build digest do not attest R03 origin,
rights, dependencies, or functional F-004. No fixture can become distributable.
"""
import argparse
import hashlib
import json
import os
import re
import stat
import subprocess
from pathlib import Path

BASE = "81ce49a9874509d78068d5127976c3229d8a9108"
REPO = "99rmtkzh6k-lgtm/zeuvoryx-windows"
BRANCH = "refs/heads/lab-327-f004-consentimento-20270101"
WORKFLOWS = {
    "lab327-direct-gate.yml", "lab327-pa25-matrix.yml",
    "lab327-pa25-consent-diagnostic.yml", "lab327-lot5-standard-startup-reboots.yml",
}
GENERATED = {
    "classics03_windows.go": "lab/classics03_windows.go.txt",
    "companion_profile_windows.go": "assistant_lab/companion_profile_windows.go.txt",
    "zeus_audio_windows.go": "assistant_lab/zeus_audio_windows.go.txt",
    "zeus_voice_windows.go": "assistant_lab/zeus_voice_windows.go.txt",
}
REQUIRED = {"desktop_windows.go", "desktop.html", "maintenance.go", "quarantine_consent_windows.go"}
HISTORICAL_ROOT = {"scanner.go", "quarantine.go", "pe.go", "ui.go", "index.html"}
LEGACY = ("cleanTemp", "deleteIsolated", "opt310Apply", "opt310Preview", "z310Maintenance", "z310Clean")
FILE_FIELDS = ("GoFiles", "CgoFiles", "CFiles", "CXXFiles", "MFiles", "HFiles", "FFiles",
               "SFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles", "EmbedFiles")

def ordinary(path):
    path = Path(path)
    for p in [path, *path.parents]:
        info = p.lstat()
        if stat.S_ISLNK(info.st_mode) or getattr(info, "st_file_attributes", 0) & 0x400:
            raise ValueError("reparse or symlink refused: " + str(p))
    if not path.is_file() or path.stat().st_nlink != 1:
        raise ValueError("nonordinary input: " + str(path))
    return path

def digest(path):
    h = hashlib.sha256()
    with ordinary(path).open("rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()

def valid_hash(x, n=64):
    return isinstance(x, str) and re.fullmatch("[0-9a-f]{%d}" % n, x) is not None

def command(root, *args, env=None):
    r = subprocess.run(args, cwd=root, env=env, check=True, stdout=subprocess.PIPE,
                       stderr=subprocess.PIPE, timeout=120)
    return r.stdout

def git(root,*args):
    return command(root,"git",*args)

def context(root):
    env = os.environ
    commit = git(root,"rev-parse","HEAD").decode().strip()
    tree = git(root,"rev-parse","HEAD^{tree}").decode().strip()
    if not valid_hash(commit,40) or not valid_hash(tree,40):
        raise ValueError("source identity unavailable")
    if (env.get("GITHUB_ACTIONS") != "true" or env.get("GITHUB_REPOSITORY") != REPO
        or env.get("GITHUB_SHA") != commit or env.get("GITHUB_REF") != BRANCH
        or Path(env.get("GITHUB_WORKSPACE","")).resolve() != root.resolve()
        or not env.get("GITHUB_RUN_ID","").isdigit() or not env.get("GITHUB_RUN_ATTEMPT","").isdigit()):
        raise ValueError("K01 requires an explicitly authorized controlled LAB run")
    ref = env.get("GITHUB_WORKFLOW_REF","")
    allowed = {REPO+"/.github/workflows/"+w+"@"+BRANCH for w in WORKFLOWS}
    if ref not in allowed or not env.get("GITHUB_JOB"):
        raise ValueError("unrecognized controlled workflow")
    git(root,"merge-base","--is-ancestor",BASE,commit)
    return dict(source_commit=commit,source_tree=tree,source_run=int(env["GITHUB_RUN_ID"]),
                attempt=int(env["GITHUB_RUN_ATTEMPT"]),workflow_ref=ref,job=env["GITHUB_JOB"],
                branch=BRANCH,mode="k01-lab-only",release_authorized=False,
                functional_f004=False,native_origin_r03=False)

def normalized(data):
    return data.replace(b"\r\n", b"\n")

def locked_source(root,rel):
    return normalized(git(root,"show","HEAD:"+rel))

def check_active(root, selected):
    if not REQUIRED <= set(selected) or HISTORICAL_ROOT & set(selected):
        raise ValueError("required K01 files absent or historical root selected")
    for rel in selected:
        if not rel.endswith((".go",".html",".js")):
            continue
        data=ordinary(root/rel).read_text(encoding="utf-8")
        # Only the fail-closed compatibility stubs and the unused historical
        # opt310 implementation declarations may contain these names.
        for token in LEGACY:
            if rel=="maintenance.go" and token in ("cleanTemp","deleteIsolated"):
                data_without_declaration=re.sub(r"\bfunc\s+"+token+r"\s*\(", "func (",data,count=1)
            elif rel=="optimization310_windows.go" and token in ("opt310Apply","opt310Preview"):
                data_without_declaration=re.sub(r"\bfunc\s+"+token+r"\s*\(", "func (",data,count=1)
            else:
                data_without_declaration=data
            if re.search(r"\b"+token+r"\b",data_without_declaration):
                raise ValueError("legacy destructive consumer selected: "+rel+" "+token)
        if re.search(r'bind\s*\(\s*"deleteQuarantined"|window\.deleteQuarantined\b',data):
            raise ValueError("unguarded legacy binding selected")
    for rel in ("quarantine_consent_windows.go","maintenance.go"):
        if normalized(ordinary(root/rel).read_bytes())!=locked_source(root,rel):
            raise ValueError("K01 core source replaced after checkout")
    # The approved generators augment desktop Go and HTML. They must retain
    # the exact consent-binding block from the committed desktop source.
    before=locked_source(root,"desktop_windows.go")
    after=normalized(ordinary(root/"desktop_windows.go").read_bytes())
    begin=b"    // F-004 K01: request-only renderer."
    end=b'    if !bind("cancelQuarantineDelete",quarantineConsent.cancel){return}'
    pos=before.find(begin); stop=before.find(end,pos)
    if pos<0 or stop<0 or after.count(before[pos:stop+len(end)])!=1:
        raise ValueError("native consent binding changed by materialization")
    before=locked_source(root,"desktop.html");after=normalized(ordinary(root/"desktop.html").read_bytes())
    begin=b"const p=await window.previewQuarantineDelete(q.id);"
    stop=b"else{el('msg').textContent=zT("
    pos=before.find(begin);last=before.find(stop,pos)
    if pos<0 or last<0 or after.count(before[pos:last])!=1:
        raise ValueError("renderer consent path changed by materialization")

def manifest(root,tags):
    if tags not in ("","zeus_stt_hybrid_lab"):
        raise ValueError("unapproved build tags")
    if os.environ.get("GOFLAGS",""):
        raise ValueError("unreviewed GOFLAGS")
    if any(os.environ.get(k) not in ("",None,v) for k,v in (("GOOS","windows"),("GOARCH","amd64"),("CGO_ENABLED","0"))):
        raise ValueError("build platform mismatch")
    env=dict(os.environ,GOOS="windows",GOARCH="amd64",CGO_ENABLED="0",GOPROXY="off",GOSUMDB="off")
    args=["go","list","-deps","-json"]
    if tags: args.extend(["-tags",tags])
    args.append(".")
    raw=command(root,*args,env=env).decode("utf-8");decoder=json.JSONDecoder()
    packages=[];i=0
    while i<len(raw):
        while i<len(raw) and raw[i].isspace(): i+=1
        if i==len(raw): break
        pkg,i=decoder.raw_decode(raw,i);packages.append(pkg)
    tracked=set(git(root,"ls-tree","-r","--name-only","HEAD").decode().splitlines())
    selected=set();external=set();root_found=False
    for pkg in packages:
        if pkg.get("Error") or pkg.get("DepsErrors"): raise ValueError("go list incomplete")
        directory=Path(pkg["Dir"]).resolve()
        if not directory.is_relative_to(root):
            module=pkg.get("Module") or {}
            if not pkg.get("Standard"):
                external.add((module.get("Path",""),module.get("Version",""),pkg.get("ImportPath","")))
            continue
        if directory==root: root_found=True
        for field in FILE_FIELDS:
            for name in pkg.get(field) or []:
                path=(directory/name).absolute()
                if not path.is_relative_to(root) or ".." in Path(name).parts:
                    raise ValueError("selected source outside workspace")
                rel=path.relative_to(root).as_posix()
                if rel not in tracked and rel not in GENERATED:
                    raise ValueError("untracked generated compiler input: "+rel)
                if rel in GENERATED and normalized(ordinary(path).read_bytes())!=normalized(ordinary(root/GENERATED[rel]).read_bytes()):
                    raise ValueError("unexpected generated template bytes: "+rel)
                selected.add(rel)
        module=pkg.get("Module") or {}
        mod_path=module.get("GoMod")
        if mod_path:
            candidate=Path(mod_path).resolve()
            if candidate.is_relative_to(root):
                selected.add(candidate.relative_to(root).as_posix())
                if candidate.with_name("go.sum").exists():selected.add(candidate.with_name("go.sum").relative_to(root).as_posix())
    if not root_found:raise ValueError("product root not listed")
    check_active(root,selected)
    files={p:{"sha256":digest(root/p),"bytes":ordinary(root/p).stat().st_size} for p in sorted(selected)}
    return dict(context(root),tags=tags,goos="windows",goarch="amd64",cgo_enabled="0",
                files=files,external_modules=[list(x) for x in sorted(external)],
                evidence="selected-source-manifest-only")

def write_new(path,data):
    with Path(path).open("x",encoding="utf-8",newline="\n") as f:
        json.dump(data,f,sort_keys=True,indent=2);f.write("\n");f.flush();os.fsync(f.fileno())

def read_pin(path,expected):
    if not valid_hash(expected) or digest(path)!=expected:
        raise ValueError("independent workflow receipt digest mismatch")
    return json.loads(ordinary(path).read_text(encoding="utf-8"))

def prepare(root,output,tags):
    write_new(output,manifest(root,tags))

def seal(root,pre,pre_sha,candidate,output,tags):
    before=read_pin(pre,pre_sha)
    if before!=manifest(root,tags):raise ValueError("effective source changed around build")
    receipt=dict(before,evidence="controlled-lab-build-only",manifest_sha256=pre_sha,
                 raw_candidate_sha256=digest(candidate),raw_candidate_bytes=ordinary(candidate).stat().st_size)
    write_new(output,receipt)

def verify_build(root,receipt,expected,candidate,commit,run):
    r=read_pin(receipt,expected)
    want=context(root)
    if any(r.get(k)!=v for k,v in want.items()) or r.get("evidence")!="controlled-lab-build-only":
        raise ValueError("build gate context differs")
    if (r.get("source_commit")!=commit or r.get("source_run")!=run
        or not valid_hash(r.get("manifest_sha256")) or r.get("raw_candidate_sha256")!=digest(candidate)
        or r.get("raw_candidate_bytes")!=ordinary(candidate).stat().st_size):
        raise ValueError("candidate does not match controlled build")
    fresh=manifest(root,r["tags"])
    if any(r.get(k)!=v for k,v in fresh.items() if k!="evidence"):
        raise ValueError("source manifest differs at composition")
    return r

def require_internal_pin(root,pin,gate_path,gate_sha,commit,run):
    r=read_pin(gate_path,gate_sha)
    want=context(root)
    if any(r.get(k)!=v for k,v in want.items()) or r.get("evidence")!="controlled-lab-build-only":
        raise ValueError("pin not from controlled K01 build")
    if (pin.get("k01_scope")!="k01-lab-only" or pin.get("gate_sha256")!=gate_sha
        or pin.get("source_commit")!=commit or pin.get("source_run")!=run
        or r.get("source_commit")!=commit or r.get("source_run")!=run
        or pin.get("raw_candidate_sha256")!=r.get("raw_candidate_sha256")
        or not valid_hash(r.get("manifest_sha256")) or pin.get("release_authorized") is not False):
        raise ValueError("pin or build source differs")
    fresh=manifest(root,r["tags"])
    if any(r.get(k)!=v for k,v in fresh.items() if k!="evidence"):
        raise ValueError("composition source manifest differs")
    return r

if __name__=="__main__":
    p=argparse.ArgumentParser()
    sub=p.add_subparsers(dest="operation",required=True)
    a=sub.add_parser("prepare");a.add_argument("output",type=Path);a.add_argument("--tags",default="")
    a=sub.add_parser("seal")
    a.add_argument("pre",type=Path);a.add_argument("pre_sha")
    a.add_argument("candidate",type=Path);a.add_argument("output",type=Path);a.add_argument("--tags",default="")
    args=p.parse_args()
    root=Path.cwd().resolve()
    if args.operation=="prepare":prepare(root,args.output,args.tags)
    else:seal(root,args.pre,args.pre_sha,args.candidate,args.output,args.tags)
