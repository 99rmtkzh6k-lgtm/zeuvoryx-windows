"""Build the isolated offline AS-00 LAB runtime installer from verified bytes.
Does not install, sign, publish or modify the historical setup.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import urllib.request
import zipfile

ROOT = Path(__file__).resolve().parents[2]
UPSTREAM = "3eb48dc7ea7bfedc76724ce88c37ac02825f268d"
MODEL_REV = "12145bd1d629190a4d44254073650877954d02c9"
LICENSE_SOURCES = {
    "llama.cpp-LICENSE.txt": f"https://raw.githubusercontent.com/ggml-org/llama.cpp/{UPSTREAM}/LICENSE",
    "Qwen-LICENSE.txt": f"https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/{MODEL_REV}/LICENSE",
}
COMPLETE_MODEL_REV = "91cad51170dc346986eccefdc2dd33a9da36ead9"
COMPLETE_LICENSE = "Qwen-Complete-LICENSE.txt"
COMPLETE_LICENSE_SHA256 = "832dd9e00a68dd83b3c3fb9f5588dad7dcf337a0db50f7d9483f310cd292e92e"
MODELS = {"model.gguf", "model-complete.gguf"}
CAP = 2 * 1024 * 1024


def license_sources(include_complete=False):
    sources = dict(LICENSE_SOURCES)
    if include_complete:
        sources[COMPLETE_LICENSE] = f"https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/resolve/{COMPLETE_MODEL_REV}/LICENSE"
    return sources


def digest(p):
    with p.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def pinned_inventory(root, include_complete=False):
    engine = (root / "zeus_runtime_lease_windows_amd64.go").read_text(encoding="utf-8")
    launcher = (root / "zeus_runtime_launcher_windows_amd64.go").read_text(encoding="utf-8")
    def constant(text, key):
        return re.search(r'const ' + key + r' = "([0-9a-f]{64})"', text)[1]
    files = {"bin/llama-server.exe": constant(engine, "zeusEngineSHA256"),
             "model.gguf": constant(launcher, "zeusBalancedModelSHA256")}
    if include_complete:
        files["model-complete.gguf"] = constant(launcher, "zeusCompleteModelSHA256")
        candidate = json.loads((root / "lab/complete_model_candidate.json").read_text(encoding="utf-8"))
        if (candidate["model"] != "Qwen2.5-1.5B-Instruct-Q4_K_M"
                or candidate["revision"] != COMPLETE_MODEL_REV
                or candidate["sha256"] != files["model-complete.gguf"]
                or candidate["bytes"] != 1117320736
                or candidate["license"] != "Apache-2.0"
                or candidate["license_url"] != license_sources(True)[COMPLETE_LICENSE]):
            raise ValueError("Complete candidate provenance differs")
    for name, sha in re.findall(r'\{"([a-z0-9-]+\.dll)", "([0-9a-f]{64})"\}', launcher):
        files["bin/" + name] = sha
    if len(files) != (25 if include_complete else 24):
        raise ValueError("production inventory count differs from the accepted AS-00 contract")
    return files


def validate_stage(stage, expected):
    actual = {"bin/" + p.name for p in (stage / "bin").iterdir()}
    if actual != {p for p in expected if p.startswith("bin/")}:
        raise ValueError("unexpected runtime binary inventory")
    if {p.name for p in stage.iterdir() if p.suffix.lower() == ".gguf"} != (set(expected) & MODELS):
        raise ValueError("unexpected or missing runtime model inventory")
    for name, sha in expected.items():
        p = stage / name
        if p.is_symlink() or not p.is_file() or digest(p) != sha:
            raise ValueError("production runtime digest mismatch: " + name)


def metadata_download(url, dest):
    from urllib.parse import urlsplit
    allowed = {"raw.githubusercontent.com", "huggingface.co", "cdn-lfs.huggingface.co",
               "cdn-lfs-us-1.huggingface.co", "cas-bridge.xethub.hf.co", "us.aws.cdn.hf.co"}
    def valid(u):
        p = urlsplit(u)
        return p.scheme == "https" and p.hostname in allowed and p.username is None and p.password is None and p.port in (None, 443)
    class Redirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, req, fp, code, msg, headers, newurl):
            if not valid(newurl):
                raise ValueError("unapproved metadata redirect")
            return super().redirect_request(req, fp, code, msg, headers, newurl)
    if not valid(url):
        raise ValueError("invalid metadata source")
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), Redirect())
    with opener.open(url, timeout=30) as r:
        if not valid(r.geturl()):
            raise ValueError("unapproved metadata destination")
        data = r.read(CAP + 1)
    if not data or len(data) > CAP or b"\x00" in data:
        raise ValueError("invalid license payload")
    text = data.decode("utf-8")
    if "<html" in text[:512].lower() or text.startswith("version https://git-lfs"):
        raise ValueError("license response is not text")
    dest.write_bytes(data)


def archive_notices(archive, dest):
    """Keep source archive notices, preserving original entry names in receipt."""
    records = []
    with zipfile.ZipFile(archive) as z:
        for entry in z.infolist():
            name = entry.filename.replace("\\", "/")
            leaf = name.rsplit("/", 1)[-1]
            if entry.is_dir() or not re.match(r"(?i)^(license|notice|copying)([._-]|$)", leaf):
                continue
            if entry.file_size > CAP or (entry.external_attr >> 16) & 0o170000 == 0o120000:
                raise ValueError("invalid notice entry")
            safe = f"archive-{len(records):03d}-{re.sub(r'[^A-Za-z0-9._-]', '_', leaf)}"
            p = dest / safe
            with z.open(entry) as f:
                data = f.read(CAP + 1)
            if len(data) != entry.file_size:
                raise ValueError("notice length mismatch")
            p.write_bytes(data)
            records.append({"entry": name, "file": "licenses/" + safe, "sha256": digest(p)})
    return records


def make_iss(payload):
    entries = []
    for p in sorted(payload.rglob("*")):
        if not p.is_file():
            continue
        rel = p.relative_to(payload)
        if any(not re.fullmatch(r"[A-Za-z0-9_.-]+", part) for part in rel.parts):
            raise ValueError("unsafe installer entry")
        dest = r"{app}\ZeusRuntime\b13689"
        if len(rel.parts) > 1:
            dest += "\\" + "\\".join(rel.parts[:-1])
        entries.append('Source: "payload\\' + "\\".join(rel.parts) + '"; DestDir: "' + dest + '"; Flags: ignoreversion')
    return """[Setup]
AppId=ZEUVORYX.ZeusRuntime.AS00.LAB.b13689
AppName=ZEUVORYX Zeus Runtime 3.0.27 LAB
AppVersion=3.0.27
AppPublisher=Leonardo A Botelho
VersionInfoCompany=Leonardo A Botelho
VersionInfoVersion=3.0.27.0
DefaultDirName={commonpf64}\\ZEUVORYX
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
UsePreviousAppDir=no
CreateAppDir=yes
CloseApplications=no
RestartApplications=no
Uninstallable=yes
UninstallDisplayName=ZEUVORYX Zeus Runtime 3.0.27 LAB
OutputDir=out
OutputBaseFilename=ZEUVORYX-327-ZeusRuntime-AS00-LAB
Compression=lzma2/fast
SolidCompression=yes
WizardStyle=modern
[Languages]
Name: "brazilianportuguese"; MessagesFile: "compiler:Languages\\BrazilianPortuguese.isl"
[Files]
""" + "\n".join(entries) + """
[Code]
function ExpectedRoot: String;
begin
  Result := ExpandConstant('{commonpf64}\\ZEUVORYX');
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
  if not Exec(ExpandConstant('{sys}\\icacls.exe'), Args, '', SW_HIDE, ewWaitUntilTerminated, Code) then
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


def package(stage, work, root=ROOT, include_complete=False):
    stage = stage.resolve(strict=True)
    work.mkdir(parents=True, exist_ok=False)
    expected = pinned_inventory(root, include_complete)
    validate_stage(stage, expected)
    manifest = json.loads((root / "zeuscore/lab-runtime-manifest.json").read_text(encoding="utf-8"))
    archive = stage / "runtime.zip"
    if digest(archive) != manifest["runtime"]["sha256"]:
        raise ValueError("runtime archive hash differs from pinned manifest")
    payload = work / "payload"
    payload.mkdir()
    for name in expected:
        p = payload / name
        p.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(stage / name, p)
    validate_stage(payload, expected)
    licenses = payload / "licenses"
    licenses.mkdir()
    sources = license_sources(include_complete)
    for name, url in sources.items():
        metadata_download(url, licenses / name)
    if include_complete:
        if digest(licenses / COMPLETE_LICENSE) != COMPLETE_LICENSE_SHA256:
            raise ValueError("Complete license differs from verified provenance")
        manifest["complete"] = json.loads((root / "lab/complete_model_candidate.json").read_text(encoding="utf-8"))
    notices = archive_notices(archive, licenses)
    receipt = {"scope": "offline internal LAB runtime payload; no release authorization",
               "version": "3.0.27", "runtime_commit": UPSTREAM, "model_revision": MODEL_REV,
               "models": sorted(set(expected) & MODELS),
               "source_manifest": manifest, "license_sources": sources,
               "archive_notices": notices,
               "files": {p.relative_to(payload).as_posix(): {"sha256": digest(p), "bytes": p.stat().st_size}
                         for p in sorted(payload.rglob("*")) if p.is_file()},
               "license_review_complete": False, "official_signature": False}
    (payload / "package-manifest.json").write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")
    (work / "runtime.iss").write_text(make_iss(payload), encoding="utf-8")
    print("AS00 offline payload verified:", len(expected), "runtime files; license/provenance records:", len(receipt["files"]) - len(expected))


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("stage", type=Path)
    ap.add_argument("work", type=Path)
    ap.add_argument("--complete", action="store_true", help="require both pinned models and licenses")
    a = ap.parse_args()
    package(a.stage, a.work, include_complete=a.complete)
