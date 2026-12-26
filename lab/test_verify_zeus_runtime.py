import pathlib
import tempfile
import unittest
import zipfile
from verify_zeus_runtime import allowed_url, inspect_archive

class RuntimeEvidenceTests(unittest.TestCase):
    def test_url_policy(self):
        self.assertTrue(allowed_url("https://github.com/example"))
        self.assertTrue(allowed_url("https://us.aws.cdn.hf.co/model"))
        self.assertFalse(allowed_url("https://us.aws.cdn.hf.co.evil.example/model"))
        self.assertFalse(allowed_url("http://us.aws.cdn.hf.co/model"))
        for url in ("http://github.com/a", "https://github.com.evil.example/a",
                    "https://user@github.com/a", "https://github.com:444/a",
                    "https://127.0.0.1/a"):
            self.assertFalse(allowed_url(url))

    def test_archive_inventory(self):
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "fixture.zip"
            with zipfile.ZipFile(path, "w") as archive:
                archive.writestr("bin/llama-server.exe", b"fixture")
                archive.writestr("bin/runtime.dll", b"fixture dll")
            self.assertEqual(len(inspect_archive(path)), 2)

    def test_unsafe_archive(self):
        for name in ("../bad", "/absolute", "C:/bad", "bin/../bad"):
            with self.subTest(name=name), tempfile.TemporaryDirectory() as directory:
                path = pathlib.Path(directory) / "fixture.zip"
                with zipfile.ZipFile(path, "w") as archive:
                    archive.writestr("llama-server.exe", b"fixture")
                    archive.writestr(name, b"bad")
                with self.assertRaises(ValueError):
                    inspect_archive(path)

if __name__ == "__main__":
    unittest.main()
