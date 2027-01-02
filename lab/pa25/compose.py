"""P-A.2 only: re-pin a single newly built EXE, never relax historical P-A.1."""
import argparse
import json
import os
import re
import shutil
from pathlib import Path
from lab.as00_product import compose as c, package_product as installer
from lab.as00_identity import identity
from lab.as01b_hybrid_product import compose as hybrid
from lab.f004 import verify_composition as f004

BASE_RECEIPT = "6130003ef5a4307609d6d5c01e1c47d6c905fdd090186e818bbea57fba243aa3"
BASE_EXE = "021e8fcad59b9a8855195d8672bb1852b47cf2fbfabfa4592f53eaae31f133ca"
HERE=Path(__file__).resolve().parent

def record(path):
    c.ordinary(path)
    return json.loads(path.read_text(encoding="utf-8"))

def verify_pin(candidate, pin_path, pin_sha, commit, run):
    c.ordinary(candidate)
    if not re.fullmatch(r"[0-9a-f]{64}", pin_sha) or c.runtime.digest(pin_path)!=pin_sha:
        raise ValueError("build pin receipt identity differs")
    pin=record(pin_path)
    sha=pin.get("candidate_sha256","")
    if (pin.get("source_commit")!=commit or pin.get("source_run")!=run
        or pin.get("old_exe_sha256")!=BASE_EXE or pin.get("release_authorized") is not False
        or not re.fullmatch(r"[0-9a-f]{64}",sha) or sha==BASE_EXE
        or c.runtime.digest(candidate)!=sha or candidate.stat().st_size!=pin.get("candidate_bytes")):
        raise ValueError("candidate differs from independent build pin")
    return pin

def pin_build(old, candidate, output, commit, run, gate_path=None, gate_sha=None):
    if gate_path is None or gate_sha is None:
        raise ValueError("K01 controlled build receipt required before resource pin")
    build_gate=f004.verify_build(Path.cwd().resolve(),gate_path,gate_sha,candidate,commit,run)
    if c.runtime.digest(old)!=BASE_EXE or not re.fullmatch(r"[0-9a-f]{40}",commit):
        raise ValueError("approved identity base or commit differs")
    old_pe=identity.PE(old.read_bytes())
    before=identity.PE(candidate.read_bytes())
    if before.security!=(0,0) or before.resources():
        raise ValueError("candidate is not unsigned clean build")
    entries=old_pe.resources()
    if not entries or any(k[0] not in (3,14,16) for k in entries):
        raise ValueError("unexpected old resource inventory")
    identity.update_windows(candidate,entries)
    after=identity.PE(candidate.read_bytes())
    if after.resources()!=entries or after.text()!=before.text() or after.security!=(0,0):
        raise ValueError("resource parity or text integrity failed")
    app=candidate.parent
    if candidate.name!=c.APP:
        raise ValueError("unexpected candidate filename")
    digest=c.runtime.digest(candidate)
    hybrid.verify_new_app(app,digest)
    if b"cleanup-refusals-" not in after.data or b"CleanupAudit" not in after.data:
        raise ValueError("new log fingerprint missing")
    pin=dict(scope="in-run identity-pinned build, no binary exported",
             source_commit=commit,source_run=run,source_artifact=None,
             old_exe_sha256=BASE_EXE,candidate_sha256=digest,
             candidate_bytes=candidate.stat().st_size,resource_parity=True,
             text_section_sha256=after.text(),release_authorized=False,
             k01_scope="k01-lab-only",gate_sha256=gate_sha,raw_candidate_sha256=build_gate["raw_candidate_sha256"])
    f004.write_new(output,pin)

def compose(base, candidate, pin_path, pin_sha, commit, run, work, icon, gate_path=None, gate_sha=None):
    if gate_path is None or gate_sha is None:
        raise ValueError("K01 controlled build receipt required before composition")
    pin=verify_pin(candidate,pin_path,pin_sha,commit,run)
    gate=f004.require_internal_pin(Path.cwd().resolve(),pin,gate_path,gate_sha,commit,run)
    # The previously reconciled package is authenticated before replacing the sole file.
    prior_path=base/"product-composition.json"
    if c.runtime.digest(prior_path)!=BASE_RECEIPT:
        raise ValueError("historical P-A.1 receipt identity differs")
    prior=record(prior_path)
    if (prior.get("file_count")!=567 or prior["identity_exe_sha256"]!=BASE_EXE
        or prior.get("release_authorized") is not False or c.inventory(base/"payload")!=prior["files"]):
        raise ValueError("historical P-A.1 payload differs")
    if identity.PE(candidate.read_bytes()).resources()!=identity.PE((base/"payload"/c.APP).read_bytes()).resources():
        raise ValueError("original PE resource bytes differ")
    changed={**prior["files"]}
    changed[c.APP]={"sha256":pin["candidate_sha256"],"bytes":pin["candidate_bytes"]}
    work.mkdir(parents=True,exist_ok=False)
    shutil.copytree(base/"payload",work/"payload")
    shutil.copyfile(candidate,work/"payload"/c.APP)
    if c.inventory(work/"payload")!=changed:
        raise ValueError("only the pinned EXE may differ")
    gallery=[name for name in changed if name.startswith("ClassicsRoom/nova-sala/gallery/art/") and name.endswith(".jpg")]
    if len(gallery)!=12 or any(changed[n]!=prior["files"][n] for n in gallery):
        raise ValueError("12 image byte parity failed")
    receipt={**prior,"scope":"P-A.2 item 5 internal composition only; no release",
             "source_commit":commit,"source_run":run,"source_artifact":0,
             "identity_exe_sha256":pin["candidate_sha256"],"files":changed,
             "file_count":len(changed),"bytes":sum(x["bytes"] for x in changed.values()),
             "pa25":{"historical_receipt_sha256":BASE_RECEIPT,"previous_exe_sha256":BASE_EXE,
                     "build_pin_sha256":pin_sha,"build_pin":pin,"exact_unchanged_files":len(changed)-1,
                     "gallery_images":12,"source_artifact_explanation":"0 = built in same runner; no exported binary"}}
    receipt["f004"]={"mode":"k01-lab-only","release_authorized":False,"functional_f004":False,"native_origin_r03":False,
      "build_gate_sha256":gate_sha,"pin_sha256":pin_sha,"source_tree":gate["source_tree"],
      "manifest_sha256":gate["manifest_sha256"],"candidate_sha256":pin["candidate_sha256"]}
    path=work/"product-composition.json"
    f004.write_new(path,receipt)
    installer.build(work,icon,exe_sha=pin["candidate_sha256"],source=(commit,run,0),
      mode="k01-lab-only",pin_path=pin_path,pin_sha=pin_sha,gate_path=gate_path,gate_sha=gate_sha)
    attach_guard(work,c.runtime.digest(path))
    print("PA25_COMPOSITION_EXACT_EXE_CHANGE",pin["candidate_sha256"],"files",len(changed),flush=True)

def attach_guard(work,manifest_sha):
    """Splice only the two existing guard functions; keep historical installer policy otherwise."""
    iss=work/"product.iss"
    text=iss.read_text(encoding="utf-8")
    start=text.index("function InitializeSetup: Boolean;")
    end=text.index("procedure RunACL(",start)
    if "AS00 LAB permits only a previously absent fixed Program Files directory." not in text[start:end]:
        raise ValueError("historical installer guard changed")
    guard=r'''function RunPA25Guard(Mode: String): Boolean;
var Code: Integer; Params, ScriptPath: String;
begin
  ScriptPath := ExpandConstant('{tmp}\pa25-guard.ps1');
  if not FileExists(ScriptPath) then ExtractTemporaryFile('pa25-guard.ps1');
  if CompareText(GetSHA256OfFile(ScriptPath), '__GUARD_SHA__') <> 0 then begin
    Result := False; Exit;
  end;
  Params := '-NoProfile -NonInteractive -File "' + ScriptPath + '" -Mode ' + Mode + ' -ManifestSha '+ '__MANIFEST_SHA__';
  Result := Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'), Params, '', SW_HIDE, ewWaitUntilTerminated, Code);
  if Result then Result := Code = 0;
  if not Result then Log('PA25 ownership guard refused: '+Mode);
end;
function InitializeSetup: Boolean;
begin
  Result := RunPA25Guard('Check');
end;
function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := '';
  if (CompareText(ExpandConstant('{app}'), ExpectedRoot) <> 0) or not RunPA25Guard('Check') then
    Result := 'PA25: root, ownership, manifest or installed integrity refused.';
end;
'''.replace("__MANIFEST_SHA__",manifest_sha).replace("__GUARD_SHA__",c.runtime.digest(HERE/"pa25-guard.ps1"))
    text=text[:start]+guard+text[end:]
    # Use a key dedicated to the new LAB installer, removed by its uninstaller.
    marker=r'''[Registry]
Root: HKLM64; Subkey: "SOFTWARE\ZEUVORYX\LAB327-PA25"; ValueType: string; ValueName: "ManifestSha"; ValueData: "__MANIFEST_SHA__"; Flags: uninsdeletekey
Root: HKLM64; Subkey: "SOFTWARE\ZEUVORYX\LAB327-PA25"; ValueType: string; ValueName: "Root"; ValueData: "{app}"
[Files]
Source: "pa25-guard.ps1"; DestDir: "{tmp}"; Flags: dontcopy
'''.replace("__MANIFEST_SHA__",manifest_sha)
    if text.count("[Files]\n")!=1:raise ValueError("installer file section differs")
    text=text.replace("[Files]\n",marker,1)
    old="    Log('AS00 fixed installation ACL sealed.');\n  end;\nend;"
    new="    Log('AS00 fixed installation ACL sealed.');\n  end;\n  if CurStep = ssDone then begin\n    if not RunPA25Guard('Seal') then RaiseException('PA25 ownership sealing failed');\n  end;\nend;"
    if text.count(old)!=1:raise ValueError("installer post-install contract differs")
    text=text.replace(old,new,1)
    shutil.copyfile(HERE/"pa25-guard.ps1",work/"pa25-guard.ps1")
    iss.write_text(text,encoding="utf-8")

if __name__=="__main__":
    p=argparse.ArgumentParser()
    sub=p.add_subparsers(dest="cmd",required=True)
    a=sub.add_parser("pin")
    for name in ("old","candidate","output"):a.add_argument(name,type=Path)
    a.add_argument("commit");a.add_argument("run",type=int)
    a.add_argument("--gate",type=Path,required=True);a.add_argument("--gate-sha",required=True)
    a=sub.add_parser("compose")
    for name in ("base","candidate","pin"):a.add_argument(name,type=Path)
    a.add_argument("pin_sha");a.add_argument("commit");a.add_argument("run",type=int)
    a.add_argument("work",type=Path);a.add_argument("icon",type=Path)
    a.add_argument("--gate",type=Path,required=True);a.add_argument("--gate-sha",required=True)
    a=p.parse_args()
    if a.cmd=="pin":pin_build(a.old,a.candidate,a.output,a.commit,a.run,a.gate,a.gate_sha)
    else:compose(a.base,a.candidate,a.pin,a.pin_sha,a.commit,a.run,a.work,a.icon,a.gate,a.gate_sha)
