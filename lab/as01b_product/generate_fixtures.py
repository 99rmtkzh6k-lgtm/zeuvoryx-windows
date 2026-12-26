"""Generate original, non-user speech as bounded PCM with Ubuntu eSpeak NG."""
import audioop
import pathlib
import subprocess
import sys
import tempfile
import wave

PHRASES = {
    "pt": ("pt-br", ("bom dia", "olá", "boa tarde")),
    "en": ("en-us", ("hello", "good morning", "how are you")),
    "es": ("es", ("hola", "buenos días", "buenas tardes")),
}
def main():
    root=pathlib.Path(sys.argv[1]);root.mkdir()
    with tempfile.TemporaryDirectory() as d:
        for lang,(voice,phrases) in PHRASES.items():
            for i,phrase in enumerate(phrases):
                wav=pathlib.Path(d)/"speech.wav"
                subprocess.run(["espeak-ng","-v",voice,"-s",str(140+10*i),"-w",str(wav),phrase],check=True,timeout=15)
                with wave.open(str(wav),"rb") as w:
                    if w.getsampwidth()!=2 or w.getnchannels()!=1: raise ValueError("unexpected synthetic WAV")
                    data=w.readframes(w.getnframes());rate=w.getframerate()
                pcm,_=audioop.ratecv(data,2,1,rate,16000,None)
                pcm+=b"\0"*32000
                if len(pcm)>192000 or len(pcm)<32000:raise ValueError("invalid fixture length")
                (root/f"{lang}-{i}.pcm").write_bytes(pcm)
                print(lang,i,phrase,len(pcm))
if __name__=="__main__":main()
