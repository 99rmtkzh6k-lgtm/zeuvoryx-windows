"""Item 23: first-install-only fixture, no release, no P-A mutation."""
import argparse
import json
import os
import pathlib
import shutil
from lab.as00_product import compose as c, package_product as installer
from lab.integracao327 import c2pa20 as custody

def require(ok,reason):
    if not ok:
        raise ValueError(reason)

def stage(base, media, work, repo):
    base_payload=base/"payload"
    require(set(c.inventory(base_payload))=={c.APP},"expected only isolated native harness")
    source=repo/"lab/nova-sala/gallery/art"
    dest=base_payload/"ClassicsRoom/nova-sala/gallery/art"
    dest.parent.mkdir(parents=True)
    original=c.inventory(source)
    require(len(original)==12 and all(n.endswith(".jpg") for n in original),"original gallery inventory differs")
    shutil.copytree(source,dest)
    require(c.inventory(dest)==original,"gallery copied bytes differ")
    audio=repo/"lab/music19/gods-of-greece-hades-by-ende-dot-app.mp3"
    target=base_payload/"lab/music19"/audio.name
    target.parent.mkdir(parents=True)
    shutil.copyfile(audio,target)
    require(c.runtime.digest(target)=="2094fc0e3fce9da7b9300ab1447f4d1ef4a78115f7b26ee39478815683b47419","approved audio digest differs")
    files=c.inventory(base_payload)
    require(len(files)==14,"base fixture count differs")
    src=(os.environ["GITHUB_SHA"],int(os.environ["GITHUB_RUN_ID"]),custody.RECOVERED_ARTIFACT)
    receipt={"scope":"item 23 first-install isolated test harness and preserved assets, not product or release",
             "fixture_only":True,"result":"PASS_COMPOSITION_ONLY","source_commit":src[0],"source_run":src[1],
             "source_artifact":src[2],"identity_exe_sha256":files[c.APP]["sha256"],
             "files":files,"file_count":len(files),"bytes":sum(x["bytes"] for x in files.values()),
             "installer_created":False,"release_authorized":False}
    p=base/"product-composition.json"
    custody.write_json(p,receipt)
    composite=custody.attach(base,media,work,c.runtime.digest(p),c.runtime.digest(media/"media.json"))
    require(composite["file_count"]==19,"combined fixture inventory differs")
    # Use the unchanged AS00 first-install-only composer, not P-A reinstall code.
    installer.build(work,repo/"lab/as00_identity/ZEUVORYX-original-exe.ico",exe_sha=receipt["identity_exe_sha256"],source=src)
    print("ITEM23_FIRST_INSTALL_FIXTURE_ONLY",composite["file_count"],flush=True)

def verify(work, installed, output):
    require(installed == pathlib.Path(os.environ["ProgramFiles"])/"ZEUVORYX","unexpected install directory")
    c.ordinary(installed.parent)
    receipt=work/"product-composition.json"
    expect=json.loads(receipt.read_text(encoding="utf-8"))
    require(expect["fixture_only"] is True and expect["file_count"]==19 and expect["release_authorized"] is False,"not expected fixture")
    files=c.inventory(installed)
    expected=expect["files"]
    require(all(files.get(n)==v for n,v in expected.items()),"installed payload missing or differs")
    extra=set(files)-set(expected)
    allowed={"product-composition.json","unins000.exe","unins000.dat","unins000.msg"}
    require({"product-composition.json","unins000.exe","unins000.dat"}<=extra<=allowed,"unknown installed files or missing uninstaller")
    require(files["product-composition.json"]["sha256"]==c.runtime.digest(receipt),"installed manifest changed")
    require(files[custody.LEAF]==custody.RECOVERED_FILES[custody.LEAF],"installed helper differs")
    c.require_pe(installed/"unins000.exe")
    record={"scope":"isolated first-install fixture, not full product","installed_files":files,
            "payload_count":len(expected),"extra":sorted(extra),"manifest_sha256":c.runtime.digest(receipt),
            "source_commit":expect["source_commit"],"source_run":expect["source_run"],
            "release_authorized":False}
    custody.write_json(output,record)
    print("ITEM23_INSTALLED_HASHES",len(expected),"exact payload files",flush=True)

if __name__=="__main__":
    require(os.environ.get("GITHUB_ACTIONS")=="true" and os.environ.get("RUNNER_OS")=="Windows","ephemeral Windows CI only")
    parser=argparse.ArgumentParser()
    cmds=parser.add_subparsers(dest="cmd",required=True)
    a=cmds.add_parser("stage")
    for n in ("base","media","work","repo"):a.add_argument(n,type=pathlib.Path)
    a=cmds.add_parser("verify")
    for n in ("work","installed","output"):a.add_argument(n,type=pathlib.Path)
    args=parser.parse_args()
    if args.cmd=="stage":stage(args.base,args.media,args.work,args.repo)
    else:verify(args.work,args.installed,args.output)
