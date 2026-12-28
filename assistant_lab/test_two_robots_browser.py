"""Item 15: compare original renderer and prove two live, independent DOM instances.
Native scanner/voice responses in this Edge fixture are controlled; the native
Windows test separately proves the real getScanState path."""
import argparse
import json
from pathlib import Path
import subprocess
from playwright.sync_api import sync_playwright, expect
from prepare_companion import bundle

PRIMARY = "#zCompanionRobot3D"
SECOND = "#zCompanionRobot3DSecond"
BASE = "4e6ae599ed1336e9a790b019f0e6316143718d52"

def prove(browser, evidence):
    old = browser.new_page()
    old.set_content("<html><body></body></html>")
    old.add_script_tag(content=subprocess.check_output(
        ["git","show",BASE+":assistant_lab/robot3d.js"],encoding="utf-8"))
    baseline = old.evaluate("""() => {
        const x=window.ZvxRobot3D.mount(document);document.body.append(x.element);
        return Object.fromEntries(['idle','listening','processing','speaking'].map(s=>{
            x.setState(s);return [s,x.element.outerHTML]
        }));
    }""")
    old.close()
    page = browser.new_page(viewport={"width":1366,"height":900},reduced_motion="no-preference")
    errors, requests = [], []
    page.on("pageerror",lambda e:errors.append(str(e)))
    page.on("request",lambda r:requests.append(r.url) if r.url.startswith(("http:","https:")) else None)
    page.route("http*://**",lambda route:route.abort())
    page.set_content('<html lang="pt"><head></head><body><main><header>ZEUVORYX</header></main></body></html>')
    page.evaluate("""() => {
      window.zvxAssistantProfileLoad=async()=>({name:'',voice:false,reminders:true});
      window.zvxAssistantSTTStart=async()=>true;
      window.zvxAssistantSTTCancel=async()=>true;
      window.zvxAssistantSTTPoll=()=>new Promise(r=>{window.resolveMic=r});
      window.zvxAssistantVoiceRender=async()=>({status:'ready',language:'pt',wav:'AAAA'});
      window.Audio=class {constructor(){window.testAudio=this}play(){return Promise.resolve()}pause(){}load(){}removeAttribute(){}};
    }""")
    page.add_script_tag(content=bundle())
    first, second, portrait = page.locator(PRIMARY), page.locator(SECOND), page.locator("#zCompanionPortrait")
    for robot in (first,second):
        expect(robot).to_be_visible()
        expect(robot.locator(".zr-box")).to_have_count(11)
        expect(robot.locator(".zr-face")).to_have_count(66)
        assert robot.locator(".zr-face").evaluate_all("(els)=>els.every(n=>getComputedStyle(n).transform !== 'none')")
    assert first.evaluate("(e)=>e.outerHTML")==baseline["idle"],"original renderer DOM changed"
    assert second.evaluate("(e)=>e.outerHTML.replaceAll('zCompanionRobot3DSecond','zCompanionRobot3D')")==baseline["idle"],"second renderer is not the same geometry/style"
    assert page.evaluate("window.ZvxRobot3D.mount(document)===null&&window.ZvxRobot3D.mount(document,'zCompanionRobot3DSecond')===null")
    expect(portrait).to_be_visible()
    page.wait_for_function("document.getElementById('zCompanionPortrait').naturalWidth>0")
    portrait_src=portrait.get_attribute("src")
    state=lambda a,b:(expect(first).to_have_attribute("data-state",a),expect(second).to_have_attribute("data-state",b))
    state("idle","idle")
    page.locator("#zCompanionToggle").click()
    page.locator("#zCompanionName").fill("Leonardo")
    page.locator("#zCompanionUse").click()
    page.evaluate("""() => window.zvxAssistantObserve({running:true,done:false,report:{scan_id:'lab15-scan',scan_mode:'custom',partial:true}})""")
    state("idle","processing")
    expect(second.locator(".zr-core")).to_have_css("animation-name","zr-pulse")
    expect(first.locator(".zr-core")).to_have_css("animation-name","none")
    page.locator("#zCompanionMic").click()
    state("listening","processing")
    expect(first.locator(".zr-head")).to_have_css("animation-name","zr-nod")
    expect(second.locator(".zr-head")).to_have_css("animation-name","none")
    expect(second.locator(".zr-core")).to_have_css("animation-name","zr-pulse")
    assert first.evaluate("(e)=>e.outerHTML")==baseline["listening"]
    assert second.evaluate("(e)=>e.outerHTML.replaceAll('zCompanionRobot3DSecond','zCompanionRobot3D')")==baseline["processing"]
    a,b=first.bounding_box(),second.bounding_box()
    assert a and b and (a["x"]+a["width"]<=b["x"] or b["x"]+b["width"]<=a["x"] or a["y"]+a["height"]<=b["y"] or b["y"]+b["height"]<=a["y"]),"robots overlap"
    page.locator("#zCompanionTop").screenshot(path=evidence/"15-listening-processing.png")
    record={"first":"listening","second":"processing","first_animation":"zr-nod","second_animation":"zr-pulse","first_geometry":11,"second_geometry":11,"source":"production companion bundle; controlled native callbacks in Edge"}
    page.wait_for_function("typeof window.resolveMic==='function'")
    page.evaluate("""() => window.zvxAssistantObserve({running:false,done:true,report:{scan_id:'lab15-scan',scan_mode:'custom',cancelled:true,finished:new Date().toISOString(),partial:true}})""")
    state("listening","idle")
    page.locator("#zCompanionTop").screenshot(path=evidence/"15-listening-idle.png")
    page.evaluate("""() => window.zvxAssistantObserve({running:true,done:false,report:{scan_id:'lab15-next',scan_mode:'custom',partial:true}})""")
    state("listening","processing")
    page.locator("#zCompanionMicCancel").click()
    state("idle","processing")
    page.evaluate("window.resolveMic({status:'ready',text:'late'})")
    expect(page.locator("#zCompanionQuestion")).to_have_value("")
    page.locator("#zCompanionTop").screenshot(path=evidence/"15-idle-processing.png")
    page.emulate_media(reduced_motion="reduce")
    expect(second.locator(".zr-core")).to_have_css("animation-name","none")
    state("idle","processing")
    page.evaluate("window.zvxAssistantObserve({running:true,report:{scan_id:''}})")
    state("idle","idle")
    page.set_viewport_size({"width":360,"height":740})
    for node in (first,second,portrait):
        expect(node).to_be_visible();box=node.bounding_box()
        assert box and box["x"]>=0 and box["x"]+box["width"]<=360
    assert portrait.get_attribute("src")==portrait_src
    page.locator("#zCompanionTop").screenshot(path=evidence/"15-narrow.png")
    assert not errors,errors
    assert not requests,requests
    (evidence/"15-edge-receipt.json").write_text(json.dumps(record,indent=2),encoding="utf-8")
    print("ITEM15 EDGE PASS: identical original geometry, separate IDs, simultaneous listening/processing, separate animation/cancellation, reduced motion, 360px, no HTTP")
    page.close()

if __name__=="__main__":
    ap=argparse.ArgumentParser()
    ap.add_argument("--evidence-dir",type=Path,required=True)
    args=ap.parse_args();args.evidence_dir.mkdir(parents=True,exist_ok=True)
    with sync_playwright() as pw:
        browser=pw.chromium.launch(channel="msedge",headless=True)
        try:prove(browser,args.evidence_dir)
        finally:browser.close()
