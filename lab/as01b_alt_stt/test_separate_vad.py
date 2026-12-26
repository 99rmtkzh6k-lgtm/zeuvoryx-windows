import hashlib,pathlib,tempfile,unittest
from unittest.mock import Mock
from lab.as01b_alt_stt import benchmark as b
from lab.as01b_alt_stt import separate_vad as s

class Contracts(unittest.TestCase):
    def test_exact_upstream_output_format(self):
        self.assertEqual(s.parse_segments("\nDetected 0 speech segments:\n\n"),[])
        self.assertEqual(s.parse_segments("Detected 2 speech segments:\nSpeech segment 0: start = 1.00, end = 31.00\nSpeech segment 1: start = 70.00, end = 190.00"),[[1,31],[70,190]])
    def test_failure_not_silence(self):
        for output in ("","error: unknown argument","Detected 2 speech segments:\n","Detected 1 speech segments:\nSpeech segment 0: start = 52.00, end = 5.00","Detected 0 speech segments:\nincorrect"):
            with self.assertRaises(ValueError):s.parse_segments(output)
    def test_route_keeps_input_bytes_and_does_not_decode_silence(self):
        with tempfile.TemporaryDirectory() as t:
            file=pathlib.Path(t)/"audio.wav";data=b"\x01\x00"*32000;b.wav(file,data)
            sha=hashlib.sha256(data).hexdigest();decoder=Mock(return_value={"text":"hello"})
            result=s.route(file,sha,lambda f:{"speech":False},decoder)
            decoder.assert_not_called();self.assertEqual(result["status"],"silence")
            result=s.route(file,sha,lambda f:{"speech":True},decoder)
            decoder.assert_called_once_with(file);self.assertEqual(result["text"],"hello")
            self.assertEqual(s.pcm_digest(file),sha)
    def test_detector_error_fail_closed(self):
        with tempfile.TemporaryDirectory() as t:
            file=pathlib.Path(t)/"audio.wav";data=b"\x01\x00"*32000;b.wav(file,data)
            sha=hashlib.sha256(data).hexdigest();decoder=Mock()
            with self.assertRaises(ValueError):s.route(file,sha,lambda f:{"speech":None},decoder)
            decoder.assert_not_called()
    def test_detector_mutation_fail_closed(self):
        with tempfile.TemporaryDirectory() as t:
            file=pathlib.Path(t)/"audio.wav";data=b"\x01\x00"*32000;b.wav(file,data)
            sha=hashlib.sha256(data).hexdigest();decoder=Mock()
            def modify(f):
                b.wav(f,b"\0\0"*32000)
                return {"speech":True}
            with self.assertRaises(ValueError):s.route(file,sha,modify,decoder)
            decoder.assert_not_called()
if __name__=="__main__":unittest.main()
