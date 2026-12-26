import tempfile
import unittest
from pathlib import Path
from lab.as01b_product import compose_stt as s

class STTComposition(unittest.TestCase):
    def setUp(self):
        d=tempfile.TemporaryDirectory();self.addCleanup(d.cleanup)
        self.root=Path(d.name)
        self.worker=self.root/"ZeusSTT.exe"
        self.worker.write_bytes(b"MZ"+bytes(58)+(64).to_bytes(4,"little")+b"PE\0\0")
        dll=self.root/"engine/libstdc++-6.dll";dll.parent.mkdir();dll.write_bytes(b"fixture")
        entries=s.c.inventory(self.root)
        self.worker_sha=entries.pop("ZeusSTT.exe")["sha256"]
        self.expected=entries
    def test_valid_exact_dependency_name(self):
        self.assertEqual(len(s.verify_stt(self.root,self.worker_sha,self.expected)),2)
    def test_wrong_worker(self):
        with self.assertRaises(ValueError):s.verify_stt(self.root,"0"*64,self.expected)
    def test_extra_file(self):
        (self.root/"extra.dll").write_bytes(b"extra")
        with self.assertRaises(ValueError):s.verify_stt(self.root,self.worker_sha,self.expected)
    def test_tamper_model(self):
        (self.root/"engine/libstdc++-6.dll").write_bytes(b"modified")
        with self.assertRaises(ValueError):s.verify_stt(self.root,self.worker_sha,self.expected)

    def test_vendored_license_exact_bytes_offline(self):
        destination=self.root/"copying.txt"
        s.copy_vosk_license(destination)
        self.assertEqual(s.c.runtime.digest(destination),s.LICENSE_SHA256)
        self.assertEqual(destination.stat().st_size,10173)
    def test_modified_license_refused_before_write(self):
        source=self.root/"bad-license.txt"
        source.write_bytes(s.LICENSE_SOURCE.read_bytes()+b"changed")
        destination=self.root/"copying.txt"
        with self.assertRaisesRegex(ValueError,"license provenance"):
            s.copy_vosk_license(destination,source)
        self.assertFalse(destination.exists())
