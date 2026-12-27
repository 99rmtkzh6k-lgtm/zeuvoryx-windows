"""Minimal installer contract fixture only; never a ZEUVORYX product binary."""
import argparse,json,os
from pathlib import Path
from lab.as00_product import compose as c, package_product as p
from lab.pa25.compose import attach_guard

def main(work, rollback=False):
    payload=work/"payload";payload.mkdir(parents=True,exist_ok=False)
    (payload/c.APP).write_bytes(b"LAB contract fixture; not an executable product")
    (payload/"ClassicsRoom").mkdir()
    (payload/"ClassicsRoom"/"fixture.txt").write_bytes(b"owned fixture")
    if rollback:
        # Only the disposable rollback fixture, so the external fault has a deterministic window.
        with (payload/"rollback-padding.bin").open("xb") as f:
            for _ in range(64): f.write(os.urandom(1024*1024))
    files=c.inventory(payload)
    meta=dict(result="PASS_COMPOSITION_ONLY",source_run=c.SOURCE_RUN,source_artifact=c.SOURCE_ARTIFACT,
        source_commit=c.SOURCE_COMMIT,identity_exe_sha256=files[c.APP]["sha256"],release_authorized=False,
        installer_created=False,files=files,file_count=len(files),bytes=sum(x["bytes"] for x in files.values()))
    receipt=work/"product-composition.json"
    receipt.write_text(json.dumps(meta,indent=2)+"\n",encoding="utf-8")
    icon=c.runtime.ROOT/"lab/as00_identity/ZEUVORYX-original-exe.ico"
    p.build(work,icon,exe_sha=files[c.APP]["sha256"])
    attach_guard(work,c.runtime.digest(receipt))
    # Diagnosis only: capture the exact pre-existing guard invocation in the disposable fixture.
    iss=work/"product.iss"
    script=iss.read_text(encoding="utf-8")
    old=r"var Code: Integer; Params, ScriptPath: String;"
    new=r"var Code, I: Integer; Params, ScriptPath, ChildPath: String; Output: TExecOutput;"
    if script.count(old)!=1: raise ValueError("diagnostic declaration differs")
    script=script.replace(old,new,1)
    old=r"  Result := Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'), Params, '', SW_HIDE, ewWaitUntilTerminated, Code);"
    new=r"""  ChildPath := ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe');
  Log('PA25_DIAG mode='+Mode+' exe='+ChildPath+' params='+Params);
  Code := -1;
  Result := ExecAndCaptureOutput(ChildPath, Params, '', SW_HIDE, ewWaitUntilTerminated, Code, Output);
  Log('PA25_DIAG child code='+IntToStr(Code));
  if Result then Log('PA25_DIAG launched=true') else Log('PA25_DIAG launched=false');
  if Output.Error then Log('PA25_DIAG capture_error=true');
  for I := 0 to GetArrayLength(Output.StdOut)-1 do Log('PA25_DIAG stdout: '+Output.StdOut[I]);
  for I := 0 to GetArrayLength(Output.StdErr)-1 do Log('PA25_DIAG stderr: '+Output.StdErr[I]);"""
    if script.count(old)!=1: raise ValueError("diagnostic invocation differs")
    iss.write_text(script.replace(old,new,1),encoding="utf-8")
if __name__=="__main__":
    a=argparse.ArgumentParser();a.add_argument("work",type=Path);a.add_argument("--rollback",action="store_true");args=a.parse_args();main(args.work,args.rollback)
