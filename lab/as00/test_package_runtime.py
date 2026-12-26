import hashlib
import pathlib
import tempfile
import unittest
import zipfile

import package_runtime as p


class RuntimePackaging(unittest.TestCase):
    def test_inventory_rejects_unexpected_or_modified(self):
        with tempfile.TemporaryDirectory() as d:
            root = pathlib.Path(d)
            (root / "bin").mkdir()
            (root / "bin/a.dll").write_bytes(b"dll")
            (root / "model.gguf").write_bytes(b"gguf")
            expected = {"bin/a.dll": hashlib.sha256(b"dll").hexdigest(),
                        "model.gguf": hashlib.sha256(b"gguf").hexdigest()}
            p.validate_stage(root, expected)
            (root / "bin/other.dll").write_bytes(b"extra")
            with self.assertRaises(ValueError):
                p.validate_stage(root, expected)
            (root / "bin/other.dll").unlink()
            (root / "model.gguf").write_bytes(b"bad")
            with self.assertRaises(ValueError):
                p.validate_stage(root, expected)

    def test_dual_model_inventory_requires_each_distinct_verified_file(self):
        with tempfile.TemporaryDirectory() as d:
            root = pathlib.Path(d)
            (root / "bin").mkdir()
            (root / "bin/a.dll").write_bytes(b"dll")
            (root / "model.gguf").write_bytes(b"balanced")
            (root / "model-complete.gguf").write_bytes(b"complete")
            expected = {name: p.digest(root / name) for name in ("bin/a.dll", "model.gguf", "model-complete.gguf")}
            p.validate_stage(root, expected)
            with self.assertRaises(ValueError):
                p.validate_stage(root, {n: v for n, v in expected.items() if n != "model-complete.gguf"})
            (root / "model-complete.gguf").write_bytes(b"balanced")
            with self.assertRaises(ValueError):
                p.validate_stage(root, expected)
            (root / "model-complete.gguf").unlink()
            with self.assertRaises(ValueError):
                p.validate_stage(root, expected)

    def test_exact_installer_entries_and_fixed_root(self):
        with tempfile.TemporaryDirectory() as d:
            root = pathlib.Path(d)
            (root / "bin").mkdir()
            (root / "bin/a.dll").write_bytes(b"a")
            (root / "model.gguf").write_bytes(b"b")
            iss = p.make_iss(root)
            self.assertEqual(iss.count("Source:"), 2)
            self.assertIn("PrivilegesRequired=admin", iss)
            self.assertIn("PrepareToInstall", iss)
            self.assertIn("DefaultDirName={commonpf64}\\ZEUVORYX", iss)
            self.assertNotIn("[Run]", iss)
            self.assertNotIn("[UninstallDelete]", iss)

    def test_archive_notice_not_extracted_by_path(self):
        with tempfile.TemporaryDirectory() as d:
            root = pathlib.Path(d)
            with zipfile.ZipFile(root / "test.zip", "w") as z:
                z.writestr("nested/LICENSE.txt", "notice")
                z.writestr("ignored.dll", "binary")
            out = root / "out"; out.mkdir()
            records = p.archive_notices(root / "test.zip", out)
            self.assertEqual(len(records), 1)
            self.assertEqual(records[0]["entry"], "nested/LICENSE.txt")
            self.assertEqual(next(out.iterdir()).read_text(), "notice")


if __name__ == "__main__":
    unittest.main()
