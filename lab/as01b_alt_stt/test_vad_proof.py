import pathlib, struct, unittest
from lab.as01b_alt_stt import benchmark as b
from lab.as01b_alt_stt import vad_proof as v

class VADContracts(unittest.TestCase):
    def test_only_vad_flags_changed(self):
        args=[pathlib.Path("cli.exe"),pathlib.Path("model.bin"),"pt",pathlib.Path("sample.wav"),pathlib.Path("out")]
        original=b.make_command(*args)
        self.assertEqual(b.make_command(*args,vad=pathlib.Path("vad.bin")),original+["--vad","-vm","vad.bin"])
        self.assertNotIn("--vad",original)
    def test_non_speech_outputs_are_not_filtered(self):
        for text in ("you","[MÚSICA DE FUNDO]","[música]","!","ola"):
            self.assertFalse(v.no_transcription({"text":text}))
        self.assertTrue(v.no_transcription({"text":""}))
        self.assertFalse(v.no_transcription({}))
    def test_deterministic_noise_and_tone_are_audible_and_bounded(self):
        for kind in ("noise-2","tone-2"):
            data=v.non_speech_pcm(kind)
            self.assertEqual(data,v.non_speech_pcm(kind));self.assertEqual(len(data),64000)
            vals=struct.unpack("<32000h",data)
            self.assertGreater(max(vals),300);self.assertLessEqual(max(abs(n) for n in vals),512)
            self.assertGreater(sum(n*n for n in vals),0)
    def test_model_choice_and_budget(self):
        self.assertEqual(v.MODEL_NAME,"small-q5_1")
        self.assertEqual(b.LIMIT_SECONDS,25)
        self.assertEqual(len(v.VAD_SHA),64)
if __name__=="__main__":unittest.main()
