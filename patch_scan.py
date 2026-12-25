from pathlib import Path
import re

def replace_once(s, old, new):
    if s.count(old) != 1: raise RuntimeError('Unexpected source: '+old[:90])
    return s.replace(old,new,1)

def patch_scanner(s):
    a=s.index('\t// Hash the complete file')
    b=s.index('\tvar found []Finding', a)
    s=s[:a]+'''\t// Capture the heuristic prefix and compute the whole-file hash in a single pass.
\th := sha256.New()
\tlimit := s.MaxFileBytes
\tif limit <= 0 { limit = 32 << 20 }
\tb, e := io.ReadAll(io.TeeReader(io.LimitReader(f, limit), h))
\tif e != nil { return nil, e }
\tif _, e = io.Copy(h, f); e != nil { return nil, e }
\thash := hex.EncodeToString(h.Sum(nil))
'''+s[b:]
    s=replace_once(s, 'lower := strings.ToLower(string(data))', 'lower := ""\n\tif textSample(data) { lower = strings.ToLower(string(data)) }')
    s=replace_once(s, 'if bytes.Contains(data, []byte(', 'if len(data) <= 128 && bytes.Equal(bytes.TrimSpace(data), []byte(')
    s += r'''
// Text rules must not treat arbitrary machine code as a script.
func textSample(data []byte) bool {
    if len(data) >= 2 && data[0] == 'M' && data[1] == 'Z' { return false }
    n := len(data); if n > 8192 { n = 8192 }; if n == 0 { return true }
    controls := 0
    for _, b := range data[:n] { if b == 0 { return false }; if b < 32 && b != 9 && b != 10 && b != 13 && b != 12 { controls++ } }
    return controls*20 <= n
}
'''
    return s

def patch_main(s):
    a=s.index('func (s *State) scanRoots(')
    b=s.index('func (s *State) fullScan(',a)
    s=s[:a]+'''// scanRoots uses a bounded worker pool instead of a sequential per-file loop.
func (s *State) scanRoots(ctx context.Context, roots []string, self string, progress func(int, int64)) engine.Report {
    r := engine.Report{Root: strings.Join(roots, "; "), Started: time.Now(), Findings: []engine.Finding{}}
    var mu sync.Mutex
    var wg sync.WaitGroup
    jobs := make(chan string, 32)
    addError := func(path string, err error) {
        // User cancellation is the report state, not an I/O or engine failure.
        if ctx.Err()!=nil && (err==context.Canceled || err==context.DeadlineExceeded) { return }
        mu.Lock(); defer mu.Unlock()
        r.Skipped++
        if len(r.Errors) < 30 { r.Errors = append(r.Errors, path+": "+err.Error()) }
    }
    workers := runtime.NumCPU()
    if workers > 4 { workers = 4 }
    if workers < 1 { workers = 1 }
    lastProgress := time.Time{}
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for path := range jobs {
                if ctx.Err() != nil { return }
                info, err := os.Lstat(path)
                if err != nil { addError(path, err); continue }
                if !info.Mode().IsRegular() { mu.Lock(); r.Skipped++; mu.Unlock(); continue }
                one, err := s.scanner.Scan(ctx, path, nil)
                if err != nil { addError(path, err); continue }
                if one.Cancelled { continue }
                mu.Lock()
                r.Files += one.Files; r.Bytes += one.Bytes; r.Skipped += one.Skipped
                r.Findings = append(r.Findings, one.Findings...)
                if progress != nil && time.Since(lastProgress) >= 200*time.Millisecond {
                    progress(r.Files, r.Bytes); lastProgress = time.Now()
                }
                mu.Unlock()
            }
        }()
    }
    for _, root := range roots {
        if ctx.Err() != nil { break }
        err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
            if ctx.Err() != nil { return ctx.Err() }
            if err != nil { addError(path, err); return nil }
            if s.quarantine.IsQuarantined(path) { if d.IsDir() { return filepath.SkipDir }; return nil }
            if d.Type()&os.ModeSymlink != 0 { mu.Lock(); r.Skipped++; mu.Unlock(); return nil }
            if d.IsDir() { return nil }
            if !d.Type().IsRegular() || samePath(path,self) { mu.Lock(); r.Skipped++; mu.Unlock(); return nil }
            select { case jobs <- path: return nil; case <-ctx.Done(): return ctx.Err() }
        })
        if err != nil && ctx.Err() == nil { addError(root, err) }
    }
    close(jobs); wg.Wait()
    r.Cancelled = ctx.Err() != nil; r.Finished = time.Now()
    if progress != nil { progress(r.Files,r.Bytes) }
    sort.SliceStable(r.Findings, func(i,j int) bool { return r.Findings[i].Risk > r.Findings[j].Risk })
    return r
}

// Quick scan intentionally covers selected high-risk user locations, not the whole disk.
func (s *State) quickScan(ctx context.Context, progress func(int,int64)) (engine.Report,error) {
    home,err:=os.UserHomeDir(); if err!=nil{return engine.Report{},err}
    candidates:=[]string{filepath.Join(home,"Downloads"),filepath.Join(home,"Desktop"),os.TempDir()}
    if v:=os.Getenv("APPDATA");v!=""{candidates=append(candidates,filepath.Join(v,"Microsoft","Windows","Start Menu","Programs","Startup"))}
    if v:=os.Getenv("ProgramData");v!=""{candidates=append(candidates,filepath.Join(v,"Microsoft","Windows","Start Menu","Programs","Startup"))}
    var roots []string
    seen:=map[string]bool{}
    for _,p:=range candidates{p=filepath.Clean(p);key:=strings.ToLower(p);if seen[key]{continue};seen[key]=true; if info,e:=os.Lstat(p);e==nil&&info.IsDir()&&info.Mode()&os.ModeSymlink==0{roots=append(roots,p)}}
    if len(roots)==0{return engine.Report{},fmt.Errorf("nenhuma pasta de análise rápida acessível")}
    self,_:=os.Executable();return s.scanRoots(ctx,roots,self,progress),nil
}

'''+s[b:]
    s=replace_once(s,'if automatic {\n\t\t\trep, e = s.fullScan(ctx, progress)','if automatic && path == ":quick:" {\n\t\t\trep, e = s.quickScan(ctx, progress)\n\t\t} else if automatic {\n\t\t\trep, e = s.fullScan(ctx, progress)')
    s=replace_once(s,'"auto",\n\t\ttrue,','"auto",\n\t\tfalse,')
    return s

if __name__=='__main__':
    for path,fn in [(Path('engine/scanner.go'),patch_scanner),(Path('main.go'),patch_main)]:
        path.write_text(fn(path.read_text(encoding='utf-8')), encoding='utf-8')