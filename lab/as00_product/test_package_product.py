import json
import tempfile
import unittest
from pathlib import Path
from lab.as00_product import compose as c, package_product as p


class ProductInstaller(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.work = Path(temp.name)
        self.payload = self.work / "payload"
        self.payload.mkdir()
        (self.payload / c.APP).write_bytes(b"approved")
        (self.payload / "ClassicsRoom").mkdir()
        (self.payload / "ClassicsRoom/ClassicsRoom.exe").write_bytes(b"classics")
        self.icon = self.work / "historical.ico"
        self.icon.write_bytes(b"icon")
        self.sha = c.runtime.digest(self.payload / c.APP)
        self.ico = c.runtime.digest(self.icon)
        self.receipt = self.work / "product-composition.json"
        self.refresh()

    def refresh(self):
        files = c.inventory(self.payload)
        self.data = dict(result="PASS_COMPOSITION_ONLY", source_run=c.SOURCE_RUN,
            source_artifact=c.SOURCE_ARTIFACT, source_commit=c.SOURCE_COMMIT,
            identity_exe_sha256=self.sha, release_authorized=False, installer_created=False,
            files=files, file_count=len(files), bytes=sum(v["bytes"] for v in files.values()))
        self.receipt.write_text(json.dumps(self.data))

    def run_build(self):
        return p.build(self.work,self.icon,self.sha,self.ico)

    def test_full_file_mapping_and_protected_root(self):
        self.run_build()
        iss = (self.work / "product.iss").read_text()
        self.assertIn(r'Source: "payload\ClassicsRoom\ClassicsRoom.exe"; DestDir: "{app}\ClassicsRoom"', iss)
        self.assertIn(r'Source: "product-composition.json"; DestDir: "{app}"', iss)
        self.assertIn('PrivilegesRequired=admin', iss)
        self.assertIn(r'DefaultDirName={commonpf64}\ZEUVORYX', iss)
        self.assertIn('SetupIconFile=original.ico', iss)
        self.assertNotIn('[Run]', iss)
        self.assertNotIn('[UninstallDelete]', iss)
        self.assertEqual(c.runtime.digest(self.work / "original.ico"), self.ico)
        self.assertIn("K01_SCOPE=historical-fixture",iss)
        self.assertIn("HISTORICAL-FIXTURE",iss)
        scope=json.loads((self.work/"f004-scope.json").read_text())
        self.assertEqual(scope["mode"],"historical-fixture")
        self.assertFalse(scope["release_authorized"])
        self.assertFalse(scope["native_origin_r03"])

    def test_tampered_exe(self):
        (self.payload / c.APP).write_bytes(b"other")
        with self.assertRaises(ValueError): self.run_build()

    def test_forged_receipt_cannot_override_pin(self):
        (self.payload / c.APP).write_bytes(b"other")
        self.refresh()
        with self.assertRaises(ValueError): self.run_build()

    def test_extra_file(self):
        (self.payload / "extra.dll").touch()
        with self.assertRaises(ValueError): self.run_build()

    def test_generated_file_collision(self):
        (self.payload / "unins000.exe").touch()
        self.refresh()
        with self.assertRaises(ValueError): self.run_build()

    def test_wrong_icon(self):
        self.icon.write_bytes(b"other")
        with self.assertRaises(ValueError): self.run_build()

    def test_stale_output(self):
        self.run_build()
        with self.assertRaises(ValueError): self.run_build()

    def test_release_flag(self):
        self.data["release_authorized"] = True
        self.receipt.write_text(json.dumps(self.data))
        with self.assertRaises(ValueError): self.run_build()

    def test_wrong_artifact(self):
        self.data["source_artifact"] += 1
        self.receipt.write_text(json.dumps(self.data))
        with self.assertRaises(ValueError): self.run_build()

    def test_distribution_mode_is_blocked(self):
        with self.assertRaises(ValueError):
            p.build(self.work,self.icon,self.sha,self.ico,mode="distributable")
        self.assertFalse((self.work/"product.iss").exists())

    def test_current_build_without_controlled_receipts_is_blocked(self):
        source=("a"*40,123,0)
        with self.assertRaises(ValueError):
            p.build(self.work,self.icon,self.sha,self.ico,source=source,mode="k01-lab-only")
        with self.assertRaises(ValueError):
            p.build(self.work,self.icon,self.sha,self.ico,source=source)
        self.assertFalse((self.work/"product.iss").exists())

    def test_current_receipt_cannot_be_relabelled_fixture(self):
        self.data["f004"]={"mode":"k01-lab-only","release_authorized":False}
        self.receipt.write_text(json.dumps(self.data))
        with self.assertRaises(ValueError):self.run_build()
