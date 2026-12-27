import copy
import unittest
from unittest.mock import patch
from pathlib import Path
from lab.as01b_hybrid_product import compose as c

class HybridCompose(unittest.TestCase):
    def setUp(self):
        self.files={r["path"]:{"bytes":r["bytes"],"sha256":r["sha256"]} for r in c.APPROVED["files"]}
        self.files["ZeusSTT.exe"]={"bytes":100,"sha256":c.WORKER}
    def test_accept_exact(self):
        with patch.object(c.c,"inventory",return_value=self.files),patch.object(c.c,"require_pe"):
            self.assertEqual(c.verify_hybrid(Path("fixture")),self.files)
    def test_reject_different_local_binaries(self):
        for k in ("ZeusSTT.exe","whisper/bin/ZeusWhisperBridge.dll","whisper/models/ggml-small-q5_1.bin"):
            f=copy.deepcopy(self.files);f[k]["sha256"]="f"*64
            with patch.object(c.c,"inventory",return_value=f),patch.object(c.c,"require_pe"):
                with self.assertRaises(ValueError):c.verify_hybrid(Path("fixture"))
    def test_reject_extra(self):
        f=dict(self.files,extra={"bytes":1,"sha256":"a"*64})
        with patch.object(c.c,"inventory",return_value=f),patch.object(c.c,"require_pe"):
            with self.assertRaises(ValueError):c.verify_hybrid(Path("fixture"))
