from pathlib import Path
p=Path('engine/scanner.go');s=p.read_text(encoding='utf-8')
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError('Unexpected scanner structure: '+a)
 s=s.replace(a,b,1)
one('func (s *Scanner) examine(path string, size int64)', 'func (s *Scanner) examine(ctx context.Context, path string, size int64)')
one('import (', 'import (\n "github.com/zeuvoryx/zeuvoryx/scanretry"')
one('f, e := os.Open(path)', 'f, e := scanretry.Open(ctx, path)')
one('io.LimitReader(f, limit)', 'io.LimitReader(guardedReader{ctx, f}, limit)')
one('io.Copy(h, f)', 'io.Copy(h, guardedReader{ctx, f})')
one('io.LimitReader(r, entryMax+1)', 'io.LimitReader(guardedReader{ctx, r}, entryMax+1)')
one('if textSample(data) {', 'sample := normalizeScriptSample(data)\n\tif textSample(sample) {')
one('lower = strings.ToLower(string(data))', 'lower = strings.ToLower(string(sample))')
if s.count('s.examine(')!=2:raise RuntimeError('Unexpected calls to examine')
s=s.replace('s.examine(', 's.examine(ctx, ')
# A cancelled file must not be reported as fully scanned.
one('report.Files = 1', 'if ctx.Err() != nil { report.Cancelled = true; report.Finished = time.Now(); return report, nil }; report.Files = 1')
p.write_text(s,encoding='utf-8')