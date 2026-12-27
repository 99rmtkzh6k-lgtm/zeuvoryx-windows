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
    def test_license_lf_and_windows_crlf(self):
        actual=(c.HERE/"whisper.cpp-LICENSE.txt").read_bytes()
        canonical=c.canonical_whisper_license(actual)
        self.assertEqual(c.canonical_whisper_license(canonical.replace(b"\n",b"\r\n")),canonical)
        self.assertNotIn(b"\r",canonical)
    def test_license_tamper_refused(self):
        canonical=c.canonical_whisper_license((c.HERE/"whisper.cpp-LICENSE.txt").read_bytes())
        for malicious in (canonical+b"x",canonical.replace(b"MIT",b"XYZ",1),canonical.replace(b"\n",b"\r")):
            with self.assertRaises(ValueError):c.canonical_whisper_license(malicious)
    def test_prior_base_inventory(self):
        fields=("source_commit","source_run","source_artifact","identity_exe_sha256","files","file_count","bytes","room","runtime_pinned_files")
        prior={k:k for k in fields};prior["result"]="PASS_COMPOSITION_ONLY"
        c.verify_prior_base(prior,dict(prior))
        with self.assertRaises(ValueError):c.verify_prior_base(prior,dict(prior,files={}))
    def test_reject_extra(self):
        f=dict(self.files,extra={"bytes":1,"sha256":"a"*64})
        with patch.object(c.c,"inventory",return_value=f),patch.object(c.c,"require_pe"):
            with self.assertRaises(ValueError):c.verify_hybrid(Path("fixture"))
