import io
import pathlib
import tarfile
import tempfile
import unittest
import wave
from lab.as01b_speech import diagnostic as d

def wav(n):
    buf = io.BytesIO()
    with wave.open(buf,"wb") as w:
        w.setparams((1,2,16000,n,"NONE",""))
        w.writeframes(b"\x01\x00"*n)
    return buf.getvalue()

class Contracts(unittest.TestCase):
    def test_normalize(self):
        self.assertEqual(d.norm("Olá, BOM DÍA!"), "ola bom dia")
    def test_pcm_bound(self):
        self.assertEqual(len(d.pcm(wav(d.MAX_SAMPLES))),192000)
        self.assertIsNone(d.pcm(wav(d.MAX_SAMPLES+1)))
    def test_selection_deterministic(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=pathlib.Path(tmp)/"test.tar.gz"
            tsv=[]
            with tarfile.open(p,"w:gz") as t:
                for i in reversed(range(8)):
                    name=f"{i}.wav"
                    data=wav(32000+i)
                    item=tarfile.TarInfo("test/"+name); item.size=len(data)
                    t.addfile(item,io.BytesIO(data))
                    tsv.append(f"{i}\t{name}\tWord number {i}\tword number {i}\t1,2,3\t{32000+i}\tF")
            result=d.select("\n".join(tsv),p)
            self.assertEqual([x[0] for x in result],[f"{i}.wav" for i in range(d.COUNT)])
            self.assertEqual(len(result),d.COUNT)
    def test_bad_metadata(self):
        with self.assertRaises(ValueError): d.rows("invalid")
if __name__=="__main__": unittest.main()
