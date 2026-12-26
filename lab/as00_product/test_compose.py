import json
from pathlib import Path
import tempfile
import unittest
from lab.as00_product import compose as c


class Composition(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.app = self.root / "app"
        self.room = self.root / "lab/nova-sala"
        self.dest = self.app / "ClassicsRoom/nova-sala"
        self.rt = self.root / "runtime"
        self.work = self.root / "work"
        self.room.mkdir(parents=True)
        def put(p, data):
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_bytes(data)
        put(self.room / "catalog.json", json.dumps([{"id": i} for i in range(100)]).encode())
        for i in range(12):
            put(self.room / f"gallery/art/{i}.jpg", bytes([i, 0, 13, 10]))
        for i in range(38):
            put(self.room / f"{i}.js", b"example\n")
        import shutil
        shutil.copytree(self.room, self.dest)
        pe = b"MZ" + bytes(58) + (64).to_bytes(4, "little") + b"PE\x00\x00"
        put(self.app / c.APP, pe)
        put(self.app / "ClassicsRoom/ClassicsRoom.exe", pe)
        for leaf in ("ClassicsRoom.dll", "ClassicsRoom.deps.json", "ClassicsRoom.runtimeconfig.json"):
            put(self.app / "ClassicsRoom" / leaf, b"fixture")
        put(self.root / "signatures.sha256", b"# fixture\n")
        put(self.rt / "bin/llama-server.exe", b"runtime")
        put(self.rt / "model.gguf", b"model")
        for n in c.runtime.LICENSE_SOURCES:
            put(self.rt / "licenses" / n, b"license fixture")
        files = c.inventory(self.rt)
        self.expected = {n: v["sha256"] for n, v in files.items() if not n.startswith("licenses/")}
        put(self.rt / "package-manifest.json", json.dumps({"files": files}).encode())

    def run_composition(self):
        return c.compose(self.app, self.rt, self.root, self.work, self.expected)

    def test_valid(self):
        result = self.run_composition()
        self.assertFalse(result["release_authorized"])
        self.assertEqual(result["room"]["byte_identical"], 51)
        self.assertEqual(result["files"], c.inventory(self.work / "payload"))

    def test_pinned_exe_preserved(self):
        sha = c.runtime.digest(self.app / c.APP)
        result = c.compose(self.app, self.rt, self.root, self.work, self.expected, sha)
        self.assertEqual(result["identity_exe_sha256"], sha)
        self.assertEqual(result["files"][c.APP]["sha256"], sha)
        self.assertEqual(c.runtime.digest(self.work / "payload" / c.APP), sha)

    def test_dual_model_and_license_required(self):
        from unittest.mock import patch
        path = self.rt / "model-complete.gguf"
        path.write_bytes(b"complete fixture")
        self.expected["model-complete.gguf"] = c.runtime.digest(path)
        license_path = self.rt / "licenses" / c.runtime.COMPLETE_LICENSE
        license_path.write_bytes(b"Complete Apache fixture")
        receipt = self.rt / "package-manifest.json"
        receipt.unlink()
        receipt.write_text(json.dumps({"files": c.inventory(self.rt)}))
        with patch.object(c.runtime, "COMPLETE_LICENSE_SHA256", c.runtime.digest(license_path)):
            self.assertEqual(self.run_composition()["runtime_pinned_files"], 3)

    def test_dual_model_missing_license_rejected(self):
        path = self.rt / "model-complete.gguf"
        path.write_bytes(b"complete fixture")
        self.expected["model-complete.gguf"] = c.runtime.digest(path)
        receipt = self.rt / "package-manifest.json"
        receipt.unlink()
        receipt.write_text(json.dumps({"files": c.inventory(self.rt)}))
        with self.assertRaisesRegex(ValueError, "missing runtime license"):
            self.run_composition()

    def test_wrong_exe_pin(self):
        with self.assertRaisesRegex(ValueError, "approved main EXE digest mismatch"):
            c.compose(self.app, self.rt, self.root, self.work, self.expected, "0" * 64)
        self.assertFalse(self.work.exists())

    def test_crlf_only(self):
        (self.dest / "0.js").write_bytes(b"example\r\n")
        self.assertEqual(self.run_composition()["room"]["newline_only"], ["0.js"])

    def test_modified_image(self):
        (self.dest / "gallery/art/0.jpg").write_bytes(b"modified")
        with self.assertRaises(ValueError): self.run_composition()

    def test_missing_room(self):
        (self.dest / "0.js").unlink()
        with self.assertRaises(ValueError): self.run_composition()

    def test_extra_room(self):
        (self.dest / "unexpected.js").touch()
        with self.assertRaises(ValueError): self.run_composition()

    def test_changed_text(self):
        (self.dest / "0.js").write_bytes(b"modified")
        with self.assertRaises(ValueError): self.run_composition()

    def test_modified_runtime(self):
        (self.rt / "model.gguf").write_bytes(b"other")
        with self.assertRaises(ValueError): self.run_composition()

    def test_forged_runtime_receipt(self):
        (self.rt / "model.gguf").write_bytes(b"other")
        receipt = self.rt / "package-manifest.json"
        receipt.unlink()
        receipt.write_text(json.dumps({"files": c.inventory(self.rt)}))
        with self.assertRaises(ValueError): self.run_composition()

    def test_extra_root(self):
        (self.app / "unknown.exe").touch()
        with self.assertRaises(ValueError): self.run_composition()

    def test_invalid_pe(self):
        (self.app / c.APP).write_bytes(b"MZ")
        with self.assertRaises(ValueError): self.run_composition()

    def test_existing_output(self):
        self.work.mkdir()
        with self.assertRaises(FileExistsError): self.run_composition()

    def test_unsafe_windows_names(self):
        for name in ("CON.txt", "file.", "..", "a:b", "COM9.log", "a b"):
            with self.subTest(name=name), self.assertRaises(ValueError): c.safe(name)
