"""Minimal installer contract fixture only; never a ZEUVORYX product binary."""
import argparse,json
from pathlib import Path
from lab.as00_product import compose as c, package_product as p
from lab.pa25.compose import attach_guard

def main(work):
    payload=work/"payload";payload.mkdir(parents=True,exist_ok=False)
    (payload/c.APP).write_bytes(b"LAB contract fixture; not an executable product")
    (payload/"ClassicsRoom").mkdir()
    (payload/"ClassicsRoom"/"fixture.txt").write_bytes(b"owned fixture")
    files=c.inventory(payload)
    meta=dict(result="PASS_COMPOSITION_ONLY",source_run=c.SOURCE_RUN,source_artifact=c.SOURCE_ARTIFACT,
        source_commit=c.SOURCE_COMMIT,identity_exe_sha256=files[c.APP]["sha256"],release_authorized=False,
        installer_created=False,files=files,file_count=len(files),bytes=sum(x["bytes"] for x in files.values()))
    receipt=work/"product-composition.json"
    receipt.write_text(json.dumps(meta,indent=2)+"\n",encoding="utf-8")
    icon=c.runtime.ROOT/"lab/as00_identity/ZEUVORYX-original-exe.ico"
    p.build(work,icon,exe_sha=files[c.APP]["sha256"])
    attach_guard(work,c.runtime.digest(receipt))
if __name__=="__main__":
    a=argparse.ArgumentParser();a.add_argument("work",type=Path);main(a.parse_args().work)
