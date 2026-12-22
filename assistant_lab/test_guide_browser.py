"""Headless Edge: generated desktop DOM, simulated page navigation only."""
from pathlib import Path
import re
import sys
import unicodedata

# Pure contract: independent of browser/Playwright for lightweight negative tests.
def validate_target(s):
    assert s["ready"] == "complete" and s["guideReady"], "guide not ready"
    assert s["visible"] and s["enabled"] and s["messageVisible"], "target/message unavailable"
    assert "zGuideTarget" in s["classes"].split() and s["count"] == 1, "unique target missing"
    assert s["clicks"] == 0, "guide executed an action"
    r, v = s["rect"], s["viewport"]
    assert v["w"] > 0 and v["h"] > 0 and r["width"] > 0 and r["height"] > 0, "invalid geometry"
    assert r["left"] >= -1 and r["top"] >= -1 and r["right"] <= v["w"]+1 and r["bottom"] <= v["h"]+1, "target outside viewport"
    x = (r["left"]+r["right"])/(2*v["w"])
    y = (r["top"]+r["bottom"])/(2*v["h"])
    horizontal = "lado esquerdo" if x < 1/3 else "lado direito" if x > 2/3 else "no centro"
    vertical = "em cima" if y < 1/3 else "embaixo" if y > 2/3 else "na altura do meio"
    # Only typographic quote/whitespace normalization; never hide a wrong name, region or instruction.
    text = " ".join(unicodedata.normalize("NFC", s["message"]).translate(str.maketrans({"“": '"', "”": '"'})).split())
    expected = f'O botão "Varredura completa" fica {horizontal}, {vertical}. Passa o mouse em cima do contorno verde e clica no botão.'
    assert text.rstrip(".") == expected.rstrip("."), f"wrong guidance: {text!r}; expected {expected!r}"
    outline = s["outline"]
    assert outline["style"] == "solid" and outline["width"] >= 3 and re.sub(r"\s+", "", outline["color"]) == "rgb(35,183,123)", "green outline not rendered"

def contract_selftest():
    from copy import deepcopy
    positives = []
    for x, horizontal in ((200, "lado esquerdo"), (683, "no centro"), (1100, "lado direito")):
        for y, vertical in ((160, "em cima"), (450, "na altura do meio"), (750, "embaixo")):
            s = {"ready": "complete", "guideReady": True, "visible": True, "enabled": True,
                 "messageVisible": True, "classes": "button zGuideTarget", "count": 1, "clicks": 0,
                 "viewport": {"w": 1366, "h": 900},
                 "rect": {"left": x-50, "right": x+50, "top": y-20, "bottom": y+20, "width": 100, "height": 40},
                 "message": f'O botão “Varredura completa” fica {horizontal}, {vertical}. Passa o mouse em cima do contorno verde e clica no botão.',
                 "outline": {"style": "solid", "width": 3, "color": "rgb(35, 183, 123)"}}
            validate_target(s)
            positives.append(s)
    base = positives[0]
    negatives = [
        {"classes": "button"}, {"classes": "fakezGuideTarget"}, {"count": 2}, {"visible": False},
        {"enabled": False}, {"messageVisible": False}, {"message": base["message"].replace("Varredura completa", "Varredura rápida")},
        {"message": base["message"].replace("contorno verde", "botão")}, {"clicks": 1},
        {"message": base["message"].replace("lado esquerdo", "lado direito")},
        {"rect": {**base["rect"], "left": -200}}, {"rect": {**base["rect"], "width": 0}},
        {"outline": {**base["outline"], "style": "none"}}, {"outline": {**base["outline"], "width": 0}},
        {"outline": {**base["outline"], "color": "rgb(255, 0, 0)"}}, {"ready": "loading"}, {"guideReady": False},
    ]
    for changes in negatives:
        case = deepcopy(base)
        case.update(changes)
        try:
            validate_target(case)
        except AssertionError:
            continue
        raise AssertionError(f"negative test wrongly accepted: {changes}")
    print(f"PASS: navigation contract {len(positives)}/{len(positives)} positive positions, {len(negatives)}/{len(negatives)} negative cases")

if __name__ == "__main__" and "--contract-only" in sys.argv:
    contract_selftest()
    sys.exit(0)

from playwright.sync_api import sync_playwright, expect

with sync_playwright() as p:
    browser = p.chromium.launch(channel="chrome" if "--chrome" in sys.argv else "msedge", headless=True)
    page = browser.new_page(viewport={"width": 1366, "height": 900}, reduced_motion="reduce")
    errors = []
    remote = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    def guard(route):
        if route.request.url.startswith(("http://", "https://")):
            remote.append(route.request.url)
            route.abort()
        else:
            route.continue_()
    page.route("**/*", guard)
    try:
        page.goto(Path("assistant_lab/generated-guide-fixture.html").resolve().as_uri())
        page.locator("#zGuideOpen").click()
        msg=page.locator("#zGuideMessage")
        def ask(q):
            page.locator("#zGuideQuestion").fill(q)
            page.locator("#zGuideAsk").click()
        full=page.locator("#start")
        quick=page.locator("#quick")
        ask("Como faço uma varredura completa?")
        expect(full).to_have_class(re.compile(r".*zGuideTarget.*"))
        expect(msg).to_contain_text("indisponível")
        assert page.evaluate("window.guideTestClicks")==0
        page.evaluate("document.getElementById('start').disabled=false;document.getElementById('quick').disabled=false")
        ask("Como faço uma varredura completa?")
        expect(full).to_be_visible()
        expect(full).to_be_enabled()
        expect(full).to_have_class(re.compile(r"(?:^|\s)zGuideTarget(?:\s|$)"))
        expect(page.locator(".zGuideTarget")).to_have_count(1)
        expect(msg).to_be_visible()
        snapshot = full.evaluate("""n => {
          const s=getComputedStyle(n), r=n.getBoundingClientRect(), m=document.querySelector('#zGuideMessage');
          return {ready:document.readyState,guideReady:typeof window.zvxGuideRequest==='function',
            visible:n.isConnected&&n.getClientRects().length>0&&s.visibility==='visible',
            enabled:!n.disabled&&n.getAttribute('aria-disabled')!=='true',
            messageVisible:m.getClientRects().length>0&&getComputedStyle(m).visibility==='visible',
            classes:n.className,count:document.querySelectorAll('.zGuideTarget').length,
            clicks:window.guideTestClicks,message:m.innerText,
            rect:{left:r.left,right:r.right,top:r.top,bottom:r.bottom,width:r.width,height:r.height},
            viewport:{w:innerWidth,h:innerHeight},
            outline:{style:s.outlineStyle,width:parseFloat(s.outlineWidth),color:s.outlineColor}};
        }""")
        print("GUIDE_CONTRACT", snapshot)
        validate_target(snapshot)
        highlighted_outline = snapshot["outline"]
        quick.hover()
        expect(msg).to_contain_text("Ainda não")
        full.hover()
        expect(msg).to_contain_text("Isso mesmo")
        assert page.evaluate("window.guideTestClicks")==0
        # An artificial click must NOT be acknowledged as a genuine selection.
        page.evaluate("document.querySelector('#start').dispatchEvent(new MouseEvent('click',{bubbles:true}))")
        expect(full).to_have_class(re.compile(r".*zGuideTarget.*"))
        assert page.evaluate("window.guideTestClicks")==1
        full.click()
        expect(msg).to_contain_text("Você selecionou")
        assert page.evaluate("window.guideTestClicks")==2
        expect(page.locator(".zGuideTarget")).to_have_count(0)
        after_outline = full.evaluate("n=>{const s=getComputedStyle(n);return {style:s.outlineStyle,width:parseFloat(s.outlineWidth),color:s.outlineColor}}")
        assert after_outline != highlighted_outline, "outline did not change after genuine selection"
        print("PASS: disabled, incorrect and correct hover, genuine click only")
        page.locator('nav button[data-page="alerts"]').click()
        expect(full).to_be_hidden()
        ask("varredura completa")
        route=page.locator('nav button[data-page="overview"]')
        expect(route).to_have_class(re.compile(r".*zGuideTarget.*"))
        expect(msg).to_contain_text("item")
        route.click()
        expect(full).to_have_class(re.compile(r".*zGuideTarget.*"))
        expect(full).to_be_visible()
        print("PASS: route through actual sidebar to target")
        # Reorder a real navigation item, then verify index is recomputed.
        quarantine=page.locator('nav button[data-page="quarantine"]')
        page.evaluate("let n=document.querySelector('nav');n.prepend(n.querySelector('[data-page=quarantine]'))")
        ask("onde está a quarentena?")
        expect(quarantine).to_have_class(re.compile(r".*zGuideTarget.*"))
        expect(msg).to_contain_text("item 1")
        quarantine.focus()
        expect(msg).to_contain_text("Isso mesmo")
        print("PASS: dynamic position and keyboard focus")
        ask("<script>window.evil=true</script>")
        expect(msg).to_contain_text("Não reconheci")
        expect(page.locator(".zGuideTarget")).to_have_count(0)
        assert page.evaluate("typeof window.evil")== "undefined"
        page.evaluate("document.documentElement.lang='en-US'")
        expect(page.locator("#zGuideTitle")).to_have_text("How can I help?")
        ask("full scan")
        expect(msg).to_contain_text("Find the highlighted")
        page.evaluate("document.documentElement.lang='es-ES'")
        expect(page.locator("#zGuideTitle")).to_have_text("¿Cómo puedo ayudarte?")
        page.evaluate("document.documentElement.lang='pt-BR'")
        route.click()
        ask("varredura completa")
        ms=page.evaluate("""() => {const a=document.querySelector('#start'),b=document.querySelector('#quick');const t=performance.now();for(let i=0;i<1000;i++){(i%2?a:b).dispatchEvent(new PointerEvent('pointerover',{bubbles:true}));}return performance.now()-t;}""")
        print(f"PASS: 1000 simulated hover events; elapsed_ms={ms:.1f}")
        assert ms < 5000
        expect(page.locator("#zGuideVoice")).not_to_be_checked()
        assert page.evaluate("window.guideTestClicks")==2
        page.locator("#zGuideClose").click()
        expect(page.locator(".zGuideTarget")).to_have_count(0)
        expect(page.locator("#zGuidePanel")).to_be_hidden()
        assert not errors, errors
        assert not remote, remote
        print("PASS: multilingual, injection rejected, no HTTP requests, close clears target")
    except Exception:
        try:
            print("GUIDE_FAILURE_SNAPSHOT", page.evaluate("""() => ({
              ready:document.readyState, guideReady:typeof window.zvxGuideRequest==='function',
              text:document.querySelector('#zGuideMessage')?.innerText,
              targets:[...document.querySelectorAll('.zGuideTarget')].map(n=>({id:n.id,tag:n.tagName,rect:n.getBoundingClientRect().toJSON(),outline:getComputedStyle(n).outline}))
            })"""), "pageerrors", errors, "remoteRequests", len(remote))
            page.screenshot(path="assistant_lab/guide-failure.png", full_page=True, timeout=5000)
        except Exception as diagnostic_error:
            print("Failure capture unavailable:", repr(diagnostic_error))
        raise
    finally:
        browser.close()
