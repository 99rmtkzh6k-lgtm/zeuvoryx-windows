"""LAB-only: attach companion after guide, reuse existing real refresh and native profile store."""
from pathlib import Path
import base64, json, re

root=Path("assistant_lab")
def once(s,old,new):
    if s.count(old)!=1: raise ValueError("unexpected source anchor "+old[:100]+" count="+str(s.count(old)))
    return s.replace(old,new,1)
def safe_script(s):
    if "</script" in s.lower(): raise ValueError("unsafe script terminator")
    return s
def bundle():
    core=(root/"core.cjs").read_text(encoding="utf-8")
    core=once(core,"module.exports={profile,welcome,alerts,answer};","window.ZvxCompanionCore={profile,welcome,alerts,answer};")
    articles=json.loads(Path("help_articles.json").read_text(encoding="utf-8"))
    local={"pt":articles["pt-br"],"en":articles["en"],"es":articles["es"]}
    helpdata=json.dumps(local,ensure_ascii=True,separators=(",",":")).replace("<",r"\u003c")
    art=Path("lab/nova-sala/assets/guide-robot.webp").read_bytes()
    if len(art)>512*1024 or art[:4]!=b"RIFF" or art[8:12]!=b"WEBP":raise ValueError("original robot asset unavailable")
    robot=json.dumps("data:image/webp;base64,"+base64.b64encode(art).decode("ascii"))
    js="window.ZvxCompanionRobot="+robot+";\n"+"(function(){\n"+core+"\n})();\nwindow.ZvxCompanionHelp="+helpdata+";\n"+(root/"robot3d.js").read_text(encoding="utf-8")+"\n"+(root/"companion.js").read_text(encoding="utf-8")
    return safe_script(js)
def attach(html,js):
    if "id=\"zCompanion\"" in html or "window.ZvxCompanionCore=" in html:raise ValueError("already attached")
    return once(html,"</script></body></html>","</script><script>\n"+js+"\n</script></body></html>")
def integrate_html(html,js):
    anchor="const s=await window.getScanState(),r=s.report||{};"
    # Existing native refresh already gets the real report, no extra polling,
    # no mutation and a companion failure cannot interrupt scanner rendering.
    if "window.zvxAssistantObserve?.(s)" in html:
        raise ValueError("duplicate observer")
    html=once(html,anchor,anchor+"try{window.zvxAssistantObserve?.(s)}catch(_assistantError){};")
    return attach(html,js)
def integrate_go(go):
    # Three fixed profile-only methods under current Windows user. No scanner or system actions.
    a='if !bind("getScanState", func() map[string]any {'
    b='''companionProfileDisk := companionDefaultStore()
    companionMetrics := &pSampler{}
    if !bind("zvxAssistantSystemMetrics", companionMetrics.sample) { return }
    if !bind("zvxAssistantAudioInventory", zeusAudioInventory) { return }
    companionVoice := newZeusVoiceService(nativeCtx)
    defer companionVoice.close()
    if err := registerZeusVoiceBindings(bind, companionVoice); err != nil { return }
    if !bind("zvxAssistantProfileLoad", companionProfileDisk.load) { return }
    if !bind("zvxAssistantProfileSave", companionProfileDisk.save) { return }
    if !bind("zvxAssistantProfileForget", companionProfileDisk.forget) { return }
    '''
    return once(go,a,b+a)
if __name__=="__main__":
    js=bundle()
    html=Path("desktop.html")
    html.write_text(integrate_html(html.read_text(encoding="utf-8"),js),encoding="utf-8")
    desktop=Path("desktop_windows.go")
    desktop.write_text(integrate_go(desktop.read_text(encoding="utf-8")),encoding="utf-8")
    for name in ("companion_profile_windows.go","companion_profile_windows_test.go","zeus_audio_windows.go","zeus_voice_windows.go","zeus_voice_windows_test.go"):
        Path(name).write_text((root/(name+".txt")).read_text(encoding="utf-8"),encoding="utf-8")
    fixture=root/"generated-guide-fixture.html"
    (root/"generated-companion-fixture.html").write_text(attach(fixture.read_text(encoding="utf-8"),js),encoding="utf-8")
    print("Companion connected to native refresh and current-user profile; fixture ready.")
