"""Check generator wiring offline. No API, product, or Windows device is invoked."""
from pathlib import Path
import re
import subprocess
import prepare_companion as companion


def check(condition, message):
    if not condition:
        raise ValueError(message)


def check_generator():
    anchor = "const s=await window.getScanState(),r=s.report||{};"
    source = "<script>" + anchor + "</script></body></html>"
    script = Path("assistant_lab/companion.js").read_text(encoding="utf-8")
    output = companion.integrate_html(source, script)
    check(output.count("window.zvxAssistantObserve?.(s)") == 1, "refresh hook")
    for broken in ("", source + source, output):
        try:
            companion.integrate_html(broken, script)
        except ValueError:
            continue
        raise ValueError("missing or duplicate anchor accepted")
    go = companion.integrate_go('if !bind("getScanState", func() map[string]any {')
    for name in ("SystemMetrics", "AudioInventory", "ProfileLoad", "ProfileSave", "ProfileForget"):
        check(go.count('bind("zvxAssistant' + name + '"') == 1, name)
    audio = Path("assistant_lab/zeus_audio_windows.go.txt").read_text(encoding="utf-8")
    check("func zeusAudioInventory(" in audio, "missing audio function")


def check_candidate():
    path = Path(".github/workflows/zeuvoryx-candidate-326.yml")
    workflow = path.read_text(encoding="utf-8")
    triggers = workflow.split("permissions:", 1)[0]
    check("workflow_dispatch:" in triggers and "push:" not in triggers, "manual build only")
    for marker in ("needs: contracts", "python assistant_lab/prepare_companion.py",
                   "run_webview_audit.ps1 -Mode candidate", "TestBuild48"):
        check(marker in workflow, marker)
    if Path(".git").exists():
        message = subprocess.check_output(["git", "log", "-1", "--format=%B"], text=True)
        check(not re.search(r"\[(?:skip ci|ci skip|skip actions|actions skip|no ci)\]", message, re.I),
              "candidate has a CI skip directive")


if __name__ == "__main__":
    check_generator()
    check_candidate()
    print("PASS generator contracts and candidate wiring")
