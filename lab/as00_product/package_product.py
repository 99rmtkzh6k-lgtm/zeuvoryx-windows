"""Create the internal full offline installer from the pinned composed payload."""
import argparse
import json
import shutil
from pathlib import Path
from lab.as00_product import compose as c

PRODUCT = "ZEUVORYX-327-Product-AS00-LAB"
ICON_SHA = "4e0d5bb1cbcfdbeb058d361e440b4f3122579aaa3f87f33bb1f93b3afebd9d5f"


def build(work, icon, exe_sha=c.SOURCE_EXE_SHA256, icon_sha=ICON_SHA, source=None):
    source = source or (c.SOURCE_COMMIT, c.SOURCE_RUN, c.SOURCE_ARTIFACT)
    work = work.resolve(strict=True)
    payload = work / "payload"
    receipt = work / "product-composition.json"
    c.ordinary(receipt)
    r = json.loads(receipt.read_text(encoding="utf-8"))
    files = c.inventory(payload)
    if (r["result"] != "PASS_COMPOSITION_ONLY" or r["source_run"] != source[1]
        or r["source_artifact"] != source[2] or r["source_commit"] != source[0]
        or r["identity_exe_sha256"] != exe_sha or r["release_authorized"] is not False
        or r["installer_created"] is not False or r["files"] != files
        or files[c.APP]["sha256"] != exe_sha or r["file_count"] != len(files)
        or r["bytes"] != sum(f["bytes"] for f in files.values())):
        raise ValueError("composition receipt or identity-approved bytes differ")
    c.ordinary(icon)
    if c.runtime.digest(icon) != icon_sha:
        raise ValueError("original icon digest mismatch")
    if (work / "product.iss").exists() or (work / "original.ico").exists() or (work / "out").exists():
        raise ValueError("refuse stale installer workspace")
    entries = []
    for name in sorted(files):
        parts = name.split("/")
        for part in parts:
            c.safe(part)
        if parts[0].lower().startswith("unins") or name.casefold() == "product-composition.json":
            raise ValueError("payload collides with installer-generated files")
        dest = r"{app}" + ("\\" + "\\".join(parts[:-1]) if len(parts) > 1 else "")
        entries.append('Source: "payload\\' + "\\".join(parts) + '"; DestDir: "' + dest + '"; Flags: ignoreversion')
    entries.append('Source: "product-composition.json"; DestDir: "{app}"; Flags: ignoreversion')
    setup = r"""[Setup]
AppId=ZEUVORYX.Desktop.AS00.LAB
AppName=ZEUVORYX SHIELD 3.0.27 LAB
AppVersion=3.0.27
AppPublisher=Leonardo A Botelho
VersionInfoCompany=Leonardo A Botelho
VersionInfoVersion=3.0.27.0
VersionInfoProductName=ZEUVORYX SHIELD LAB
DefaultDirName={commonpf64}\ZEUVORYX
DefaultGroupName=ZEUVORYX SHIELD LAB
DisableStartupPrompt=no
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
UsePreviousAppDir=no
UsePreviousGroup=no
CreateAppDir=yes
CloseApplications=no
RestartApplications=no
Uninstallable=yes
UninstallDisplayName=ZEUVORYX SHIELD 3.0.27 LAB
UninstallDisplayIcon={app}\ZEUVORYX-3.0.27-LAB.exe
SetupIconFile=original.ico
OutputDir=out
OutputBaseFilename=ZEUVORYX-327-Product-AS00-LAB
Compression=lzma2/fast
SolidCompression=yes
WizardStyle=modern
[Languages]
Name: "brazilianportuguese"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
[Icons]
Name: "{commonprograms}\ZEUVORYX SHIELD LAB"; Filename: "{app}\ZEUVORYX-3.0.27-LAB.exe"; WorkingDir: "{app}"; IconFilename: "{app}\ZEUVORYX-3.0.27-LAB.exe"; IconIndex: 0
[Files]
""" + "\n".join(entries) + r"""
[Code]
function ExpectedRoot: String;
begin
  Result := ExpandConstant('{commonpf64}\ZEUVORYX');
end;
function InitializeSetup: Boolean;
begin
  Result := not DirExists(ExpectedRoot) and not FileExists(ExpectedRoot);
  if not Result then Log('AS00 LAB refuses an existing ZEUVORYX product directory.');
end;
function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := '';
  if (CompareText(ExpandConstant('{app}'), ExpectedRoot) <> 0)
     or DirExists(ExpectedRoot) or FileExists(ExpectedRoot) then
    Result := 'AS00 LAB permits only a previously absent fixed Program Files directory.';
end;
procedure RunACL(Args: String);
var Code: Integer;
begin
  if not Exec(ExpandConstant('{sys}\icacls.exe'), Args, '', SW_HIDE, ewWaitUntilTerminated, Code) then
    RaiseException('AS00 unable to start ACL tool');
  if Code <> 0 then RaiseException('AS00 protection failed, exit ' + IntToStr(Code));
end;
procedure CurStepChanged(CurStep: TSetupStep);
var P: String;
begin
  if CurStep = ssPostInstall then begin
    P := '"' + ExpectedRoot + '"';
    RunACL(P + ' /setowner *S-1-5-32-544 /T');
    RunACL(P + ' /inheritance:r /grant:r "*S-1-5-32-544:(OI)(CI)F" "*S-1-5-18:(OI)(CI)F" "*S-1-5-32-545:(OI)(CI)RX"');
    Log('AS00 fixed installation ACL sealed.');
  end;
end;
"""
    shutil.copyfile(icon, work / "original.ico")
    if c.runtime.digest(work / "original.ico") != icon_sha:
        raise ValueError("copied icon changed")
    (work / "product.iss").write_text(setup, encoding="utf-8")
    print("Prepared installer for", len(files), "verified payload files; release prohibited")


if __name__ == "__main__":
    a = argparse.ArgumentParser()
    a.add_argument("work", type=Path)
    a.add_argument("icon", type=Path)
    args = a.parse_args()
    build(args.work, args.icon)
