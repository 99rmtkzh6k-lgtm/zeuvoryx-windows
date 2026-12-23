"""PR-1 isolated source replay. No product build. Windows CI only."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

BASE = "0bc833b65cc6d28b436465f77c89ff37bbd32a60"
ROOT = Path(__file__).resolve().parents[1]
AUDIT = ROOT / "pr1-audit-bundle"
OUT = ROOT / "generated"
LINES = [49,62,205,707,950,1152,1584,1656,2001,2322,2329,2361]
EXCLUDE = {".git", "generated", "pr1-audit-bundle"}

def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT)

def hashes(root):
    return {p.relative_to(root).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
            for p in sorted(root.rglob("*")) if p.is_file()}

def manifest(name, data):
    (AUDIT / name).write_text("".join(f"{v}  {k}\n" for k,v in sorted(data.items())), encoding="utf-8")

def report(rows, status):
    (AUDIT / "STAGE_REPORT.json").write_text(json.dumps({"status":status,"stages":rows},indent=2),encoding="utf-8")

def main():
    AUDIT.mkdir(exist_ok=False)
    rows = []
    report(rows,"BLOCKED")
    if git("rev-parse",BASE+"^{commit}").decode().strip() != BASE:
        raise RuntimeError("baseline mismatch")
    if git("branch","--show-current").decode().strip() != "lab-stability-3.0.27":
        raise RuntimeError("wrong branch")
    head = git("rev-parse","HEAD").decode().strip()
    (AUDIT/"BASELINE.diff").write_bytes(git("diff","--binary",BASE,head))
    pack = json.loads((ROOT/"pr1-source-audit/original-stages.json").read_text(encoding="utf-8"))
    original = git("show",BASE+":.github/workflows/windows-build.yml").decode("utf-8").splitlines()
    if pack["baseline"] != BASE or len(pack["stages"]) != 12:
        raise RuntimeError("invalid stage pack")
    for i,stage in enumerate(pack["stages"]):
        end = LINES[i+1]-1 if i<11 else 2374
        block = original[LINES[i]-1:end]
        start = block.index("        run: |")
        body = "\n".join(x[10:] for x in block[start+1:]).rstrip()+"\n"
        if stage["stage"] != i+1 or stage["line"] != LINES[i] or stage["body"] != body:
            raise RuntimeError("stage provenance mismatch")
    with tempfile.TemporaryDirectory(prefix="zeuvoryx-pr1-") as tmp:
        work = Path(tmp)
        orig, stage_root = work/"orig", work/"stage"
        shutil.copytree(ROOT,orig,ignore=shutil.ignore_patterns(*EXCLUDE))
        shutil.copytree(orig,stage_root)
        pre = hashes(orig)
        manifest("SHA256_ORIG_PRE.txt",pre)
        complete = False
        try:
            for s in pack["stages"]:
                n=s["stage"]
                # Explicit review gate: never execute unreviewed original blocks.
                # A separate audited approval manifest is required before replay.
                if n not in range(1, 13):
                    raise RuntimeError(f"stage {n}: execution review not yet recorded")
                script = work / f"stage{n:02d}.ps1"
                script.write_text(s["body"], encoding="utf-8")
                before = hashes(stage_root)
                p = subprocess.run(["pwsh","-NoProfile","-NonInteractive","-File",str(script)],
                                   cwd=stage_root,capture_output=True,text=True,encoding='utf-8',errors='replace',timeout=600)
                (AUDIT/f"stage{n:02d}.log").write_text(p.stdout+"\n"+p.stderr,encoding="utf-8")
                after = hashes(stage_root)
                changed = sorted(k for k in before.keys() | after.keys() if before.get(k)!=after.get(k))
                valid = p.returncode == 0 and (stage_root/"engine/scanner.go").is_file() and not (stage_root/"scanner.go").exists()
                if n == 2:
                    scanner = (stage_root/"engine/scanner.go").read_text(encoding="utf-8")
                    main_source = (stage_root/"main.go").read_text(encoding="utf-8")
                    valid = valid and "func textSample(" in scanner and "func (s *State) quickScan(" in main_source and (stage_root/"olympus_test.go").is_file()
                if n == 3:
                    valid = valid and all((stage_root/name).is_file() for name in ("desktop_windows.go","desktop.html","ZEUVORYX.ico","rsrc_windows_amd64.syso","go.sum"))
                targets = {4: ("linkcheck.go","linkcheck_test.go","security_windows.go"), 5: ("defender_ops.go","defender_ops_windows.go","defender_ops_test.go"), 6: ("intel.go","intel_test.go","engine/readguard.go","engine/readguard_test.go","patch_guard.py"), 7: ("fraud.go","fraud_test.go"), 8: ("persistent.go","reputation.go","clam_windows.go","persistent_test.go"), 9: ("diagnostics.go","diagnostics_test.go","prepare_diagnostics.py")}
                if n in targets:
                    valid = valid and all((stage_root/name).is_file() and (stage_root/name).stat().st_size > 0 for name in targets[n])
                if n == 6:
                    valid = valid and "guardedReader" in (stage_root/"engine/scanner.go").read_text(encoding="utf-8")
                if n == 9:
                    valid = valid and "diagStart" in (stage_root/"desktop_windows.go").read_text(encoding="utf-8") and "diagRefresh" in (stage_root/"desktop.html").read_text(encoding="utf-8")
                if n == 10:
                    valid = valid and (stage_root/"engine/scan_upgrade.go").is_file()
                if n == 11:
                    valid = valid and all((stage_root/name).exists() for name in ("adaptive","updater/check.go","desktop-syntax.js","language_windows.go"))
                rows.append({"stage":n,"status":"PASS" if valid else "FAIL","rc":p.returncode,"changed":changed})
                if not valid:
                    raise RuntimeError(f"stage {n} validation failed")
            shutil.copytree(stage_root, OUT)
            generated = hashes(OUT)
            manifest("SHA256SUMS.txt",generated)
            if generated != hashes(stage_root) or generated != hashes(OUT):
                raise RuntimeError("generated hash mismatch")
            diff = subprocess.run(["git","diff","--no-index","--binary","--",str(orig),str(stage_root)],cwd=work,capture_output=True)
            if diff.returncode not in (0,1):
                raise RuntimeError("transformed diff failed")
            (AUDIT/"TRANSFORMED.diff").write_bytes(diff.stdout)
            shutil.copytree(OUT,AUDIT/"generated")
            if hashes(AUDIT/"generated") != generated:
                raise RuntimeError("artifact copy hash mismatch")
            complete = True
        finally:
            post = hashes(orig)
            manifest("SHA256_ORIG_POS.txt",post)
            integrity = post == pre
            (AUDIT/"ORIG_INTEGRITY.json").write_text(json.dumps({"unchanged":integrity,"added":sorted(post.keys()-pre.keys()),"removed":sorted(pre.keys()-post.keys()),"modified":sorted(k for k in pre.keys() & post.keys() if pre[k]!=post[k])},indent=2),encoding="utf-8")
            report(rows,"PASS" if complete and integrity else "BLOCKED")
            (AUDIT/"GENERATED_PROVENANCE.md").write_text(
                f"Base: {BASE}\nHEAD: {head}\nStatus: {'PASS' if complete and integrity else 'BLOCKED'}.\nNo product build.\n",encoding="utf-8")
            if not integrity:
                raise RuntimeError("original changed")

if __name__ == "__main__":
    main()
