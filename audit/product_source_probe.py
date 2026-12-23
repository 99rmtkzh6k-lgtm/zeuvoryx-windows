"""Reproduce the exact current product source-generation path; never build or patch it."""
from pathlib import Path
import hashlib, json, shutil, subprocess, sys, tempfile

BASE = "bf633fe1a640174ece4e3872fde3bcd54adf59a4"
WF = ".github/workflows/zeuvoryx-candidate-326.yml"
WF_BLOB = "122889c5a04b289c38c41dbe6e068ec5a20bd83e"
PATCH_HASH = "410227f736c1ed28aa5d98782e8a4779590b828ad90854810756ae013d26a69b"
STAGES = [
    (54,67,"Organize project"), (67,212,"Optimize scanner and add quick scan"),
    (212,719,"Prepare modern desktop and icon"), (719,978,"Prepare layered security diagnostics"),
    (978,1204,"Prepare Defender operations"), (1204,1638,"Strengthen threat intelligence and scan resilience"),
    (1638,1710,"Prepare fraud prevention and verified remediation"), (1710,2055,"Persist threat intelligence and add optional ClamAV"),
    (2055,2376,"Prepare opt-in local test diagnostics"), (2376,2383,"Apply scanner hardening for ZEUVORYX 3.0.25 LAB"),
    (2383,2478,"Integrate experimental AI and three-language desktop"),
    (2478,2493,"Integrate guide in generated desktop and test assistant"),
    (2522,2527,"Finalize version 3.0.26 LAB"),
]
def git(root,*args):
    return subprocess.check_output(["git", *args], cwd=root)
def hashes(root):
    return {p.relative_to(root).as_posix():hashlib.sha256(p.read_bytes()).hexdigest()
            for p in sorted(root.rglob("*")) if p.is_file() and ".git" not in p.relative_to(root).parts}
def manifest(path, items):
    path.write_bytes("".join(f"{h}  {k}\n" for k,h in sorted(items.items())).encode())
def main(product,audit,patch_repo):
    audit.mkdir(parents=True,exist_ok=False)
    result={"base":BASE,"workflow_blob":WF_BLOB,"stages":[],"status":"BLOCKED","product_build":False,"patch_applied":False}
    def save():
        (audit/"REPORT.json").write_text(json.dumps(result,indent=2)+"\n",encoding="utf-8")
    save()
    if git(product,"rev-parse","HEAD").decode().strip()!=BASE or git(product,"rev-parse",f"HEAD:{WF}").decode().strip()!=WF_BLOB:
        raise RuntimeError("Product baseline mismatch")
    workflow=git(product,"show",f"HEAD:{WF}").decode("utf-8").splitlines()
    patch=git(patch_repo,"show","HEAD:audit/pr2-reference.patch")
    if hashlib.sha256(patch).hexdigest()!=PATCH_HASH:
        raise RuntimeError("PR2 reference mismatch")
    orig=hashes(product)
    manifest(audit/"ORIGINAL_SHA256.txt",orig)
    with tempfile.TemporaryDirectory(prefix="zvx-source-probe-") as tmp:
        tmp=Path(tmp); generated=tmp/"generated"
        shutil.copytree(product, generated, ignore=shutil.ignore_patterns(".git"))
        try:
            for i,(start,end,name) in enumerate(STAGES,1):
                section=workflow[start-1:end-1]
                if section[0]!="      - name: "+name or section[1]!="        shell: pwsh" or section[2]!="        run: |":
                    raise RuntimeError(f"Unreviewed stage boundary: {name}")
                body="\n".join(x[10:] for x in section[3:]).rstrip()+"\n"
                # Generation ends after companion formatting; the Node and browser
                # regression tests are already proved on this product branch.
                if i==12:
                    anchor="node --check assistant_lab/companion.js"
                    if body.count(anchor)!=1: raise RuntimeError("Ambiguous generation boundary")
                    body=body[:body.index(anchor)]
                ps=tmp/f"stage-{i:02d}.ps1"; ps.write_text(body,encoding="utf-8")
                print(f"Generating stage {i}: {name}",flush=True)
                p=subprocess.run(["pwsh","-NoProfile","-NonInteractive","-File",str(ps)],cwd=generated,capture_output=True,timeout=600)
                (audit/f"stage-{i:02d}.log").write_bytes(p.stdout+b"\n"+p.stderr)
                result["stages"].append({"name":name,"rc":p.returncode})
                save()
                if p.returncode:
                    raise RuntimeError(f"Source generation blocked at stage {i}: {name}")
            for name in ("main.go","engine/scanner.go","engine/scan_upgrade.go","desktop_windows.go","desktop.html","assistant_lab/companion.js","assistant_lab/guide.js","lab/nova-sala/tunnel.js","lab/nova-sala/gallery/catalog.js"):
                if not (generated/name).is_file(): raise RuntimeError(f"Missing generated product source: {name}")
            final=hashes(generated)
            manifest(audit/"GENERATED_SHA256.txt",final)
            patch_file=tmp/"reviewed.patch"; patch_file.write_bytes(patch)
            if subprocess.run(["git","rev-parse","--is-inside-work-tree"],cwd=generated,capture_output=True).returncode==0:
                raise RuntimeError("Probe target unexpectedly inside Git checkout")
            p=subprocess.run(["git","apply","--check","--ignore-space-change",str(patch_file)],cwd=generated,capture_output=True)
            (audit/"PATCH_CHECK.log").write_bytes(p.stdout+b"\n"+p.stderr)
            result.update(status="SOURCE_REPLAY_PASS",patch_compatible=p.returncode==0,patch_check_rc=p.returncode,
                          files=len(final),patch_sha256=PATCH_HASH,original_unchanged=orig==hashes(product))
            if not result["original_unchanged"]: raise RuntimeError("Original changed")
            # This is a source snapshot only; no application executable.
            shutil.copytree(generated,audit/"generated")
            if hashes(audit/"generated")!=final: raise RuntimeError("Snapshot copy mismatch")
            save()
            print(json.dumps(result,indent=2),flush=True)
            print((audit/"PATCH_CHECK.log").read_text(encoding="utf-8",errors="replace"),flush=True)
        except Exception:
            result["status"]="BLOCKED"
            save()
            raise

if __name__=="__main__":
    main(*(Path(s).resolve() for s in sys.argv[1:]))
