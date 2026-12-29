"""Lote 5 E. Read-only source and private LAB bundle verification. Never launches a probe."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

SOURCE = 'a96cd3f06a66926923806a7c797b089c56755a50'
BASE = '087b21f915ef1ee8b546aed56203c2d014b2cc74'
INDEX = 'docs/integracao-327/LOTE5-E-BASE-a96cd3f.json'
RECIPE = '.github/workflows/lab327-lot5-standard-startup-reboots.yml'
FILES = ('ZEUVORYX.exe', 'LabE.exe', 'build-lab.ps1', 'build48.txt', 'LabE.cs')


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def git(*args):
    return subprocess.check_output(['git', *args])


def verify_source(base, tree, ids):
    require(base['revision'] == SOURCE and tree == base['tree'], 'source revision/tree')
    fixed = base['fixed']
    cp = base['checkpoint']
    require(len(fixed) == 55 and cp['at'] == SOURCE and cp['path'] not in fixed, 'scope')
    for path, expected in fixed.items():
        require(ids.get(path) == expected, 'changed or missing: ' + path)
    require(ids.get(cp['path']) == cp['blob'], 'historical checkpoint')
    wf = base['sourceWorkflow']
    require(ids.get(wf['path']) == wf['blob'], 'regional workflow')
    require(fixed[RECIPE] == 'f9e1c0ccb9929c346aa0ae08f66b1dee388c52a5', 'recipe')


def source_check():
    base = json.loads(git('show', BASE + ':' + INDEX))
    ids = {}
    for entry in git('ls-tree', '-rtz', SOURCE).split(b'\0'):
        if entry:
            meta, name = entry.split(b'\t', 1)
            ids[name.decode()] = meta.split()[-1].decode()
    verify_source(base, git('rev-parse', SOURCE + '^{tree}').decode().strip(), ids)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def check_bundle(root, trusted):
    require(len(trusted) == 64 and all(c in '0123456789abcdef' for c in trusted), 'trusted receipt digest required')
    require(root.is_dir() and not root.is_symlink(), 'private directory required')
    require({p.name for p in root.iterdir()} == set(FILES) | {'build.json'}, 'bundle inventory')
    def read(name):
        p = root / name
        require(p.is_file() and not p.is_symlink() and not (getattr(p.stat(), 'st_file_attributes', 0) & 1024), 'unsafe file')
        data = p.read_bytes()
        require(data, 'empty ' + name)
        return data
    receipt = read('build.json')
    require(digest(receipt) == trusted, 'untrusted build receipt')
    record = json.loads(receipt)
    require(record['source'] == SOURCE and record['scope'] == 'LAB_ONLY' and record['buildId'], 'wrong build')
    require(set(record['sha256']) == set(FILES), 'digest inventory')
    for name in FILES:
        require(digest(read(name)) == record['sha256'][name], 'digest mismatch: ' + name)
    require(record['sha256']['build-lab.ps1'] == '93b7ee81d81ca5c1bc5e1421258148dc145147dc0df3b8abc73442b862e1024d', 'unreviewed plan')
    require(record['sha256']['ZEUVORYX.exe'] != record['sha256']['LabE.exe'], 'identical binaries')
    return record['sha256']


def build_plan(recipe):
    """Render only the reviewed preparation and Build48 steps. Never run them here."""
    import yaml
    require(hashlib.sha1(b'blob ' + str(len(recipe)).encode() + b'\0' + recipe).hexdigest()
            == 'f9e1c0ccb9929c346aa0ae08f66b1dee388c52a5', 'recipe bytes')
    steps = yaml.safe_load(recipe)['jobs']['native-setup']['steps']
    pre = r"""param([Parameter(Mandatory)][string]$PrivateRoot)
$ErrorActionPreference='Stop'
if(!$IsWindows -or $env:GITHUB_ACTIONS){throw 'Private Windows staging only'}
if((git rev-parse HEAD) -cne 'a96cd3f06a66926923806a7c797b089c56755a50'){throw 'Source mismatch'}
$dirty = git status --porcelain --ignored
if($LASTEXITCODE -ne 0 -or $dirty){throw 'Require clean disposable checkout'}
$dest=Get-Item -LiteralPath $PrivateRoot
if(!$dest.PSIsContainer -or $dest.FullName.StartsWith($PWD.Path,[StringComparison]::OrdinalIgnoreCase)){throw 'Separate private directory required'}
$id=[guid]::NewGuid().ToString()
$env:RUNNER_TEMP=(New-Item -ItemType Directory -Path (Join-Path $dest.FullName $id)).FullName
$env:GITHUB_SHA=(git rev-parse HEAD)
New-Item -ItemType Directory -Path (Join-Path $env:RUNNER_TEMP 'lab327-standard-reboot-receipts') | Out-Null
"""
    post = r"""
Copy-Item -LiteralPath $PSCommandPath -Destination (Join-Path $b 'build-lab.ps1')
Copy-Item -LiteralPath (Join-Path $r 'build48.txt') -Destination $b
$hashes=[ordered]@{}
foreach($name in @('ZEUVORYX.exe','LabE.exe','LabE.cs','build-lab.ps1','build48.txt')){
    $hashes[$name]=(Get-FileHash -LiteralPath (Join-Path $b $name) -Algorithm SHA256).Hash.ToLowerInvariant()
}
$receipt=Join-Path $b 'build.json'
[ordered]@{source=$env:GITHUB_SHA;scope='LAB_ONLY';buildId=$id;sha256=$hashes}|ConvertTo-Json -Depth 4|Set-Content -LiteralPath $receipt -Encoding utf8NoBOM
Get-FileHash -LiteralPath $receipt -Algorithm SHA256
"""
    return (pre + steps[3]['run'] + '\n' + steps[4]['run'] + post).encode('utf-8')


if __name__ == '__main__':
    result = dict(status='AMARELO', source=SOURCE, pair=None, guestProtections=None,
                  releaseAllowed=False, vmAllowed=False)
    try:
        source_check()
        if sys.argv[1:] == ['--print-build-plan']:
            sys.stdout.buffer.write(build_plan(git('show', SOURCE + ':' + RECIPE)))
            sys.exit(0)
        result['sourceChecks'] = 56
        require(len(sys.argv) == 3, 'private LAB bundle and independently trusted receipt SHA-256 missing')
        result['pair'] = check_bundle(Path(sys.argv[1]), sys.argv[2])
        result['status'] = 'FILES_MATCH_ONLY'
    except (ValueError, OSError, KeyError, TypeError, subprocess.CalledProcessError) as error:
        result['reason'] = str(error)
    print(json.dumps(result, sort_keys=True))
    sys.exit(0 if result['pair'] else 1)
