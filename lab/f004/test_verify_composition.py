"""Static-gate negative contracts; fixtures are not executable evidence."""
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from lab.f004 import verify_composition as g

class CompositionGuard(unittest.TestCase):
    def test_missing_core_or_historical_root(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            for selected in (set(),g.REQUIRED|{"scanner.go"}):
                with self.assertRaises(ValueError):g.check_active(root,selected)

    def test_legacy_binding_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            for name in g.REQUIRED:(root/name).write_text("",encoding="utf-8")
            (root/"desktop_windows.go").write_text('bind("deleteQuarantined", deleteIsolated)',encoding="utf-8")
            with self.assertRaises(ValueError):g.check_active(root,g.REQUIRED)

    def test_legacy_optimization_consumer_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            for name in g.REQUIRED:(root/name).write_text("",encoding="utf-8")
            (root/"desktop.html").write_text('window.z310Maintenance()',encoding="utf-8")
            with self.assertRaises(ValueError):g.check_active(root,g.REQUIRED)

    def test_receipt_tampered_and_stale_output_refused(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"receipt.json"
            g.write_new(p,{"release_authorized":False})
            sha=g.digest(p)
            self.assertEqual(g.read_pin(p,sha)["release_authorized"],False)
            with self.assertRaises(FileExistsError):g.write_new(p,{"release_authorized":True})
            p.write_text('{"release_authorized":true}',encoding="utf-8")
            with self.assertRaises(ValueError):g.read_pin(p,sha)

    def test_source_change_before_seal_refused(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);pre=root/"pre.json";candidate=root/"fixture.exe"
            candidate.write_bytes(b"not an executable");g.write_new(pre,{"files":{"a":"first"}})
            with patch.object(g,"manifest",return_value={"files":{"a":"changed"}}):
                with self.assertRaises(ValueError):
                    g.seal(root,pre,g.digest(pre),candidate,root/"output.json","")
            self.assertFalse((root/"output.json").exists())
            
if __name__=="__main__":unittest.main()
