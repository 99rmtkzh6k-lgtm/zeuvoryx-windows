"""Exercise the candidate's embedded Defender controller using its fake runner."""
from pathlib import Path
import shutil
import subprocess
import tempfile

workflow = Path(".github/workflows/zeuvoryx-candidate-326.yml").read_text(encoding="utf8")
with tempfile.TemporaryDirectory() as home:
    root = Path(home)
    for name in ("engine_receipts.go", "reportfile315.go", "engine_receipts_test.go"):
        shutil.copyfile(name, root / name)
    for name in ("defender_ops.go", "defender_ops_test.go"):
        marker = "          '@\n          [IO.File]::WriteAllText((Join-Path $PWD '" + name + "')"
        if workflow.count(marker) != 1:
            raise ValueError("Unexpected embedded source " + name)
        raw = workflow.split(marker)[0].rsplit("          $source = @'\n", 1)[1]
        source = "\n".join(line.removeprefix("          ") for line in raw.splitlines())
        (root / name).write_text(source, encoding="utf8")
    subprocess.run(["go", "test", "-race", "-v", "-count=2",
                    *sorted(p.name for p in root.glob("*.go"))], cwd=root, check=True)
