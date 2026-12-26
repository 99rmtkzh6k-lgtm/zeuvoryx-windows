import io
import hashlib
import json
import pathlib
import tarfile
import tempfile
import unittest
import wave
from unittest.mock import patch
from lab.as01b_speech import diagnostic as d

def wav(n):
    buf = io.BytesIO()
    with wave.open(buf,"wb") as w:
        w.setparams((1,2,16000,n,"NONE",""))
        w.writeframes(b"\x01\x00"*n)
    return buf.getvalue()

class Response(io.BytesIO):
    def geturl(self):
        return "https://huggingface.co/test"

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
    def test_publisher_size_above_previous_limit(self):
        size = 600*1024*1024
        item = {"path":"data/pt_br/audio/test.tar.gz","type":"file","size":size,"lfs":{"size":size,"oid":"a"*64}}
        with patch.object(d.urllib.request,"urlopen",return_value=Response(json.dumps([item]).encode())):
            self.assertEqual(d.archive_metadata("pt_br")["bytes"],size)
    def test_publisher_metadata_fail_closed(self):
        for size, outer, oid in [(d.ARCHIVE_HARD_CAP+1,d.ARCHIVE_HARD_CAP+1,"a"*64),(20,21,"a"*64),(20,20,"missing")]:
            item = {"path":"data/pt_br/audio/test.tar.gz","type":"file","size":outer,"lfs":{"size":size,"oid":oid}}
            with patch.object(d.urllib.request,"urlopen",return_value=Response(json.dumps([item]).encode())):
                with self.assertRaises(ValueError): d.archive_metadata("pt_br")
    def test_verified_download_and_fail_closed(self):
        data = b"archive bytes"
        meta = {"bytes":len(data),"sha256":hashlib.sha256(data).hexdigest()}
        with tempfile.TemporaryDirectory() as tmp:
            dest = pathlib.Path(tmp)/"archive.tar.gz"
            with patch.object(d.urllib.request,"urlopen",return_value=Response(data)):
                result = d.fetch("https://huggingface.co/test",dest,len(data),meta)
                self.assertEqual(result["publisher_metadata"],meta)
                self.assertEqual(dest.read_bytes(),data)
            dest.unlink()
            for bad in (data+b"x",data[:-1],b"x"*len(data)):
                with patch.object(d.urllib.request,"urlopen",return_value=Response(bad)):
                    with self.assertRaises(ValueError): d.fetch("https://huggingface.co/test",dest,len(data),meta)
                    self.assertFalse(dest.exists())
    def test_bad_metadata(self):
        with self.assertRaises(ValueError): d.rows("invalid")
if __name__=="__main__": unittest.main()
