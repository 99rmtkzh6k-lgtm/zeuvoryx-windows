import json
import tempfile
import unittest
from pathlib import Path
from lab.pa25 import compose as p
from lab.as00_product import compose as c

class PinContract(unittest.TestCase):
    def test_independent_pin_rejects_substituted_exe(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp); exe=root/c.APP
            exe.write_bytes(b"controlled candidate")
            pin=root/"pin.json"; commit="a"*40; run=123
            data=dict(source_commit=commit,source_run=run,old_exe_sha256=p.BASE_EXE,
                candidate_sha256=c.runtime.digest(exe),candidate_bytes=exe.stat().st_size,release_authorized=False)
            pin.write_text(json.dumps(data))
            digest=c.runtime.digest(pin)
            p.verify_pin(exe,pin,digest,commit,run)
            exe.write_bytes(b"substitute binary")
            with self.assertRaises(ValueError):p.verify_pin(exe,pin,digest,commit,run)
            data.update(candidate_sha256=c.runtime.digest(exe),candidate_bytes=exe.stat().st_size)
            pin.write_text(json.dumps(data))
            with self.assertRaises(ValueError):p.verify_pin(exe,pin,digest,commit,run)

    def test_no_controlled_gate_no_current_pin_or_composition(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);missing=root/"missing";output=root/"pin.json"
            # Must reject before opening or modifying either executable.
            with self.assertRaises(ValueError):
                p.pin_build(missing,missing,output,"a"*40,123)
            with self.assertRaises(ValueError):
                p.compose(root,missing,output,"a"*64,"a"*40,123,root/"work",missing)
            self.assertFalse(output.exists())
            self.assertFalse((root/"work").exists())

if __name__=="__main__": unittest.main()
