"""Inject a read-only navigation guide after existing desktop generators.
LAB preflight only: no scanner/native binding change, no version promotion.
"""
from pathlib import Path
import re
import json
import sys

def integrate(html, source):
    anchor = "</script></body></html>"
    if html.count(anchor) != 1 or "zGuideOpen" in html:
        raise ValueError("Unexpected or already-patched desktop")
    if "</script" in source.lower():
        raise ValueError("Unsafe script terminator in guide")
    return html.replace(anchor, "</script><script>\n"+source+"\n"+anchor, 1)

if __name__ == "__main__":
    actual = Path("desktop.html")
    html = actual.read_text(encoding="utf-8")
    guide = Path("assistant_lab/guide.js").read_text(encoding="utf-8")
    registry = json.loads(Path("assistant_lab/zeus_registry.json").read_text(encoding="utf-8"))
    guide = "window.zvxGuideRegistry = " + json.dumps(registry, ensure_ascii=True).replace("<", "\\u003c") + ";\n" + guide
    result = integrate(html, guide)
    actual.write_text(result, encoding="utf-8")
    # Browser contract fixture: SAME generated desktop markup and styles;
    # remove original native-binding scripts, simulate only visible page routing.
    # This is explicitly NOT the running native WebView2 executable.
    fixture = re.sub(r"<script\b[^>]*>[\s\S]*?</script\s*>", "", html, flags=re.I)
    fixture = fixture.replace("</body></html>", '''<script>
    document.querySelectorAll('nav button[data-page]').forEach(b=>b.addEventListener('click',()=>{
      document.querySelectorAll('main > section[id]').forEach(s=>s.classList.toggle('hidden',s.id!==b.dataset.page));
    }));
    window.guideTestClicks=0;
    document.getElementById('start').addEventListener('click',()=>window.guideTestClicks++);
    </script><script>'''+guide+"</script></body></html>",1)
    if "zGuideOpen" not in fixture: raise ValueError("Fixture guide anchor missing")
    Path("assistant_lab/generated-guide-fixture.html").write_text(fixture, encoding="utf-8")
    print("Guide injected into generated desktop; isolated browser fixture ready.")
