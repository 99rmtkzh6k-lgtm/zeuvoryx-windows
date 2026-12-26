"""Local fixture tests of the exact inventory boundary (no Vosk execution)."""
import hashlib
import tempfile
import unittest
from pathlib import Path
from lab import as01b_stage_protected as s

class StageInventoryTests(unittest.TestCase):
    def test_pinned_source(self):
        rows = s.pinned()
        self.assertEqual(len(rows), 48)
        self.assertEqual(sum(v["bytes"] for v in rows.values()), 255021385)
        self.assertIn("engine/vosk-win64-0.3.45/libvosk.dll", rows)

    def test_inventory_detects_changed_and_extra_files(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            p = root / "engine.dll"
            p.write_bytes(b"one")
            base = s.inventory(root)
            self.assertEqual(base["engine.dll"]["sha256"], hashlib.sha256(b"one").hexdigest())
            p.write_bytes(b"two")
            self.assertNotEqual(s.inventory(root), base)
            p.write_bytes(b"one")
            (root / "extra.dll").write_bytes(b"extra")
            self.assertNotEqual(s.inventory(root), base)
