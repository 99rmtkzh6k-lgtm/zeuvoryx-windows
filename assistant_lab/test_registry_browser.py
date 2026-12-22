"""Registry P1 audit against the generated desktop fixture, never native actions."""
import json
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

base = Path(__file__).resolve().parent
registry = json.loads((base / "zeus_registry.json").read_text(encoding="utf-8"))
# Intent inputs are test vectors, not an alternative target map.
queries = ["varredura rápida", "varredura completa", "cancelar varredura",
           "quarentena", "alertas", "Defender", "varredura rápida Defender",
           "varredura completa Defender", "consultar proteção", "ClamAV",
           "mensagem suspeita", "examinar link", "relatórios", "atualização",
           "sala de jogos", "ajuda", "autenticidade de vídeo", "ferramentas",
           "ameaças", "motor"]
labels = {"pt":"Descrição cadastrada", "en":"Registered description", "es":"Descripción registrada"}
with sync_playwright() as p:
    channel = "chrome" if "--chrome" in sys.argv else "msedge"
    browser = p.chromium.launch(channel=channel, headless=True)
    page = browser.new_page(viewport={"width":1366,"height":900}, reduced_motion="reduce")
    errors, remote = [], []
    page.on("pageerror", lambda e: errors.append(str(e)))
    def guard(route):
        if route.request.url.startswith(("http://","https://")):
            remote.append(route.request.url)
            route.abort()
        else:
            route.continue_()
    page.route("**/*", guard)
    try:
        page.goto((base / "generated-guide-fixture.html").as_uri())
        # No click is issued during requests, including native scan operations.
        page.evaluate("""() => {window.p1Clicks=0;document.addEventListener('click',()=>window.p1Clicks++,true)}""")
        assert page.evaluate("document.readyState") == "complete"
        assert page.evaluate("window.zvxGuideRegistry") == registry
        detail = page.locator("#zGuideDetails")
        # The guide fixture strips all original scripts. Exercise the missing-target
        # behavior first, then mount ONLY the original local Help payload, which
        # creates #zHelpOpen dynamically. Never fabricate a control or a binding.
        expect(page.locator("#zHelpOpen")).to_have_count(0)
        page.evaluate("window.zvxGuideRequest('ajuda')")
        expect(detail).to_have_text(labels["pt"]+": "+next(c for c in registry["controls"] if c["id"]=="help")["description"]["pt"])
        expect(page.locator("#zGuideMessage")).to_contain_text("não está disponível")
        expect(page.locator(".zGuideTarget")).to_have_count(0)
        repo = base.parent
        # Later desktop generators can transform source text, so obtain this
        # exact script from the FINAL generated desktop rather than reconstruct it.
        import hashlib
        generated = (repo / "desktop.html").read_text(encoding="utf-8")
        marker = "button.id='zHelpOpen'"
        assert generated.count(marker) == 1, "Unique generated Help mount required"
        pos = generated.index(marker)
        start_marker = "(function(){'use strict';"
        start = generated.rfind(start_marker,0,pos)
        end = generated.index("\n})();",pos)+len("\n})();")
        assert start >= 0 and start < pos < end
        payload = generated[start:end]
        assert "function search(rows,query)" in payload and "const data=" in payload
        assert "locale.onchange=render;render();" in payload
        assert "window." not in payload and "fetch(" not in payload, "Help must stay local"
        print("HELP_GENERATED_SHA256",hashlib.sha256(payload.encode("utf-8")).hexdigest())
        page.add_script_tag(content=payload)
        expect(page.locator("#zHelpOpen")).to_have_count(1)
        print("PASS original generated desktop Help payload mounted; absent target failed closed")
        for language, label in labels.items():
            page.evaluate("(l)=>document.documentElement.lang=l",language)
            for c, q in zip(registry["controls"],queries,strict=True):
                page.evaluate("(q)=>window.zvxGuideRequest(q)",q)
                expect(detail).to_be_visible()
                expect(detail).to_have_text(label+": "+c["description"][language])
                expect(detail).to_have_attribute("data-registry-status",c["status"])
                snap = page.evaluate("""sel=>{
                  const all=[...document.querySelectorAll(sel)], n=all[0];
                  const highlighted=[...document.querySelectorAll('.zGuideTarget')];
                  const route=n?.closest('section[id]');
                  return {selectorCount:all.length, highlightCount:highlighted.length,
                    target:highlighted[0]===n&&!!n,
                    route:!!(route&&highlighted[0]?.dataset.page===route.id),
                    visible:!!(n&&n.getClientRects().length), message:document.querySelector('#zGuideMessage').innerText,
                    clicks:window.p1Clicks,scanClicks:window.guideTestClicks};
                }""",c["selector"])
                assert snap["selectorCount"] == 1, (c["id"],snap)
                assert snap["highlightCount"] == 1 and (snap["target"] or snap["route"]), (c["id"],snap)
                assert snap["clicks"] == snap["scanClicks"] == 0, snap
                print("REGISTRY",channel,language,c["id"],c["status"],json.dumps(detail.inner_text(),ensure_ascii=True),json.dumps(snap,ensure_ascii=True))
        page.evaluate("()=>{const n=document.querySelector('#start').cloneNode(true);n.dataset.p1Duplicate='yes';document.querySelector('#start').after(n);window.zvxGuideRequest('varredura completa')}")
        expect(page.locator(".zGuideTarget")).to_have_count(0)
        expect(detail).to_be_visible()
        expect(page.locator("#zGuideMessage")).to_contain_text("no está disponible")
        page.evaluate("document.querySelector('[data-p1-duplicate]').remove()")
        page.evaluate("window.zvxGuideRequest('<script>window.evil=true</script>')")
        expect(detail).to_be_hidden()
        expect(page.locator(".zGuideTarget")).to_have_count(0)
        assert page.evaluate("typeof window.evil") == "undefined"
        assert not errors and not remote,(errors,remote)
        print(f"PASS {channel}: 20/20 unique selectors, 20/20 statuses, 60/60 descriptions, 0 clicks, 0 JS errors, 0 HTTP")
    except Exception:
        print("REGISTRY_FAILURE",channel,errors,remote)
        page.screenshot(path=str(base / ("registry-failure-"+channel+".png")),full_page=True,timeout=5000)
        raise
    finally:
        browser.close()
