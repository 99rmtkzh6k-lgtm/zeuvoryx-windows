"""Contraprovas with actual signed archive and actual historic receipt only."""
import argparse
import copy
import json
import tempfile
from pathlib import Path

from lab.as00_product import pa1_reconcile as p

def rejected(fn, label):
    try:
        fn()
    except (ValueError, FileNotFoundError) as e:
        print("REJECT",label, str(e),flush=True)
    else:
        raise AssertionError("not rejected: " + label)

def main(archive, prior_path):
    prior = p.read_prior(prior_path)
    p.verify_base(prior, prior)
    for label in ("frozen image", "early AS01C", "missing dependency"):
        bad = copy.deepcopy(prior)
        if label == "frozen image":
            n=next(n for n in bad["files"] if n.endswith("guide-robot.webp"))
            bad["files"][n]["sha256"] = "0"*64
        elif label == "early AS01C":
            bad["files"]["assistant_lab/robot3d.js"]={"bytes":1,"sha256":"0"*64}
        else:
            del bad["files"][next(iter(bad["files"]))]
        rejected(lambda: p.verify_base(bad,prior), label)
    with tempfile.TemporaryDirectory() as work:
        work=Path(work)
        target=work/"stage"
        files=p.stage(archive,target)
        dll=target/"libclamav.dll"
        before=dll.read_bytes()
        with dll.open("r+b") as f:
            f.seek(256); b=f.read(1); f.seek(256);f.write(bytes([b[0]^1]))
        rejected(lambda:p.verify_stage(target),"tampered real DLL")
        dll.write_bytes(before)
        dll.rename(target/"removed.dll")
        rejected(lambda:p.verify_stage(target),"missing real DLL")
        (target/"removed.dll").rename(dll)
        (target/"robot3d.js").write_text("not permitted")
        rejected(lambda:p.verify_stage(target),"unexpected AS01C file")
        (target/"robot3d.js").unlink()
        assert p.verify_stage(target)==files
        bad=work/"unauthenticated.zip"
        bad.write_bytes(b"not a signed release")
        rejected(lambda:p.stage(bad,work/"badstage"),"unauthenticated ZIP")
        print(json.dumps({"status":"PASS_REAL_ARCHIVE_AND_NEGATIVE_CONTROLS",
                          "files":len(files),"bytes":sum(f["bytes"] for f in files.values()),
                          "scope":"archive and historic-receipt validation, not installed Windows"}))
if __name__=="__main__":
    cli=argparse.ArgumentParser()
    cli.add_argument("archive",type=Path);cli.add_argument("prior",type=Path)
    a=cli.parse_args();main(a.archive,a.prior)
