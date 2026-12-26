import pathlib,tempfile,unittest,wave,zipfile
from lab.as01b_alt_stt import benchmark as b

class Contracts(unittest.TestCase):
    def test_word_errors(self):
        self.assertEqual(b.errors("a b c","a x c"),(1,3))
        self.assertEqual(b.errors("a b c","b c"),(1,3))
        self.assertEqual(b.errors("a b","a b"),(0,2))
    def test_wav_preserves_pcm(self):
        with tempfile.TemporaryDirectory() as t:
            p=pathlib.Path(t)/"whole.wav";data=b"\x01\0"*96000;b.wav(p,data)
            with wave.open(str(p),"rb") as f:self.assertEqual(f.readframes(f.getnframes()),data)
            with self.assertRaises(ValueError):b.wav(p,data+b"\0\0")
    def test_zip_traversal(self):
        with tempfile.TemporaryDirectory() as t:
            p=pathlib.Path(t);z=p/"c.zip"
            with zipfile.ZipFile(z,"w") as f:f.writestr("../escape.exe",b"x")
            with self.assertRaises(ValueError):b.unpack(z,p/"out")
    def test_zip_valid(self):
        with tempfile.TemporaryDirectory() as t:
            p=pathlib.Path(t);z=p/"c.zip"
            with zipfile.ZipFile(z,"w") as f:f.writestr("Release/whisper-cli.exe",b"x")
            self.assertEqual(b.unpack(z,p/"out").read_bytes(),b"x")
if __name__=="__main__":unittest.main()
