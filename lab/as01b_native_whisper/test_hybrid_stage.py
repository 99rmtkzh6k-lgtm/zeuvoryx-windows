import copy
import unittest
from lab.as01b_native_whisper.hybrid_stage import KNOWN, LOCAL, manifest_for
from lab.as01b_stage_protected import pinned

class HybridManifest(unittest.TestCase):
    def setUp(self):
        self.legacy=pinned()
        self.actual={k:v for k,v in self.legacy.items() if k.startswith(("engine/","es/"))}
        self.actual.update({k:{"bytes":1,"sha256":d} for k,d in KNOWN.items()})
        self.actual.update({k:{"bytes":1,"sha256":"a"*64} for k in LOCAL})
    def test_exact(self):
        m=manifest_for(self.actual,self.legacy)
        self.assertEqual(len(m["files"]),28)
        self.assertFalse(m["release_authorized"])
    def test_wrong(self):
        for kind in ("missing","extra","altered_legacy","altered_whisper"):
            with self.subTest(kind=kind):
                actual=copy.deepcopy(self.actual)
                if kind=="missing": actual.pop("ZeusSTT.exe")
                elif kind=="extra": actual["other.dll"]={"bytes":1,"sha256":"a"*64}
                elif kind=="altered_legacy": actual[next(iter(actual))]["sha256"]="f"*64
                else: actual[next(iter(KNOWN))]["sha256"]="f"*64
                with self.assertRaises(ValueError):manifest_for(actual,self.legacy)
