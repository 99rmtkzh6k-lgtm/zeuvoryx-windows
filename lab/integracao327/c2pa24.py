"""Item 24: use historical guard and exact parent fix only in generated LAB script."""
import argparse
import os
import pathlib
from lab.as00_product import compose as c
from lab.integracao327 import c2pa23
from lab.pa25.compose import attach_guard

def stage(base,media,work,repo):
    c2pa23.stage(base,media,work,repo)
    manifest=work/"product-composition.json"
    attach_guard(work,c.runtime.digest(manifest))
    p=work/"product.iss"
    text=p.read_text(encoding="utf-8")
    # Exact additions recovered from 0077e665c81dc55cc529dc35ad6e65db9d670b34.
    # Apply only to the temporary generated installer, never lab/pa25 source.
    extra=r'''function PA25Create(Key: LongWord; Name: String; Reserved, Cls, Options, AccessMask, Security: LongWord; var Handle, Disposition: LongWord): Integer;
  external 'RegCreateKeyExW@advapi32.dll stdcall setuponly';
function PA25Close(Handle: LongWord): Integer;
  external 'RegCloseKey@advapi32.dll stdcall setuponly';

function PA25OwnsNewParent: Boolean;
var
  Handle, Disposition: LongWord;
  Status: Integer;
begin
  Result := False;
  { Inno Setup 6 Win32, explicit 64-bit registry view. }
  Status := PA25Create(HKLM, 'SOFTWARE\ZEUVORYX', 0, 0, 0, $20119, 0, Handle, Disposition);
  if Status <> 0 then RaiseException('PA25 parent open failed: ' + IntToStr(Status));
  if PA25Close(Handle) <> 0 then RaiseException('PA25 parent close failed');
  if (Disposition <> 1) and (Disposition <> 2) then RaiseException('PA25 unknown registry disposition');
  Result := Disposition = 1;
  Log('PA25_PARENT_DISPOSITION=' + IntToStr(Disposition));
end;

'''
    anchor="function RunPA25Guard(Mode: String): Boolean;"
    if text.count(anchor)!=1 or text.count("[Registry]\n")!=1:
        raise ValueError("historical generated guard differs")
    text=text.replace(anchor,extra+"\n"+anchor,1)
    text=text.replace("[Registry]\n",r'''[Registry]
Root: HKLM64; Subkey: "SOFTWARE\ZEUVORYX"; Flags: uninsdeletekeyifempty; Check: PA25OwnsNewParent
''',1)
    if c.runtime.digest(work/"pa25-guard.ps1")!=c.runtime.digest(repo/"lab/pa25/pa25-guard.ps1"):
        raise ValueError("frozen guard changed")
    p.write_text(text,encoding="utf-8")
    print("C2PA24_EXACT_HISTORICAL_FIX_GENERATED_ONLY",flush=True)

if __name__=="__main__":
    if os.environ.get("GITHUB_ACTIONS")!="true" or os.environ.get("RUNNER_OS")!="Windows":
        raise RuntimeError("ephemeral Windows CI only")
    p=argparse.ArgumentParser()
    for name in ("base","media","work","repo"):p.add_argument(name,type=pathlib.Path)
    a=p.parse_args()
    stage(a.base,a.media,a.work,a.repo)
