"""Finalize the generated 3.0.26 LAB build AFTER the verified 3.0.25 generation pipeline."""
from pathlib import Path
for p in list(Path('.').rglob('*.go'))+[Path('desktop.html'),Path('setup309.iss')]:
    if '.git' in p.parts: continue
    old=p.read_text(encoding='utf-8')
    new=old.replace('3.0.25','3.0.26')
    if p.name=='desktop.html':
        new=new.replace('Licença e fonte correspondente também acompanham o pacote LAB.', 'ClamAV é opcional e não incluído nesta compilação portátil de validação; consulte a fonte e a licença oficiais.')
    if new!=old:p.write_text(new,encoding='utf-8')
for f in ('desktop.html','desktop_windows.go','engine/scan_upgrade.go','updater/check.go','audit/audit.go','setup309.iss'):
    s=Path(f).read_text(encoding='utf-8')
    if '3.0.26' not in s:raise RuntimeError('Version identity missing: '+f)
print('Finalized 3.0.26 LAB candidate source identity; no stable release.')
