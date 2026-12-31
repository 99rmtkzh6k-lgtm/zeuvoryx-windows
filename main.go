package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zeuvoryx/zeuvoryx/audit"
	"github.com/zeuvoryx/zeuvoryx/engine"
	"github.com/zeuvoryx/zeuvoryx/scanplan"
	"github.com/zeuvoryx/zeuvoryx/ui"
	"github.com/zeuvoryx/zeuvoryx/updater"
)

type State struct {
	mu         sync.Mutex
	running    bool
	files      int
	bytes      int64
	cancel     context.CancelFunc
	scanDone   chan struct{}
	report     engine.Report
	err        string
	scanner    *engine.Scanner
	quarantine *engine.Quarantine
	token      string
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	reply(w, map[string]string{"error": msg})
}

func (s *State) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" && (r.URL.Path == "/assets/cover.jpg" || r.URL.Path == "/assets/dashboard.jpg") {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		if r.URL.Path == "/assets/cover.jpg" {
			_, _ = w.Write(ui.Cover)
		} else {
			_, _ = w.Write(ui.Dashboard)
		}
		return
	}

	if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
		fail(w, 403, "origem bloqueada")
		return
	}

	if r.URL.Query().Get("token") != s.token && r.Header.Get("X-Zeuvoryx-Token") != s.token {
		fail(w, 403, "sessão inválida")
		return
	}

	switch {
	case r.URL.Path == "/" && r.Method == "GET":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(ui.HTML)

	case r.URL.Path == "/api/default" && r.Method == "GET":
		home, err := os.UserHomeDir()
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		reply(w, map[string]string{
			"downloads": filepath.Join(home, "Downloads"),
		})

	case r.URL.Path == "/api/status" && r.Method == "GET":
		s.mu.Lock()
		report, total := s.reportSnapshotLocked(true)
		data := map[string]any{
			"running": s.running,
			"files":   report.Files,
			"bytes":   report.Bytes,
			"done":    !s.running && !report.Finished.IsZero(),
			"report":  report,
			"finding_total": total,
			"error":   s.err,
		}
		s.mu.Unlock()
		reply(w, data)

	case r.URL.Path == "/api/start" && r.Method == "POST":
		var p struct {
			Path string `json:"path"`
		}

		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&p); e != nil {
			fail(w, 400, "caminho inválido")
			return
		}

		if strings.TrimSpace(p.Path) == "" {
			fail(w, 400, "informe um caminho")
			return
		}

		if !s.startScan(p.Path, false) {
			fail(w, 409, "varredura em andamento")
			return
		}

		reply(w, map[string]bool{"started": true})

	case r.URL.Path == "/api/full" && r.Method == "POST":
		if !s.startScan("", true) {
			fail(w, 409, "varredura em andamento")
			return
		}

		reply(w, map[string]bool{"started": true})

	case r.URL.Path == "/api/stop" && r.Method == "POST":
		s.mu.Lock()
		if s.cancel != nil {
			s.cancel()
		}
		s.mu.Unlock()

		reply(w, map[string]bool{"stopping": true})

	case r.URL.Path == "/api/quarantine" && r.Method == "GET":
		items, e := s.quarantine.List()
		if e != nil {
			fail(w, 500, e.Error())
			return
		}

		reply(w, items)

	case r.URL.Path == "/api/quarantine" && r.Method == "POST":
		var p struct {
			Path string `json:"path"`
		}

		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&p); e != nil {
			fail(w, 400, "JSON inválido")
			return
		}

		if strings.Contains(p.Path, " :: ") {
			fail(w, 400, "não é possível isolar entradas internas de ZIP; extraia primeiro")
			return
		}

		s.mu.Lock()

		allowed := !s.running
		matched := -1

		for i, f := range s.report.Findings {
			if f.Path == p.Path && f.QuarantineEligible {
				matched = i
				break
			}
		}

		if !allowed || matched < 0 {
			s.mu.Unlock()
			fail(w, 403, "arquivo não consta na última varredura concluída")
			return
		}

		item, e := s.quarantine.AddVerified(s.report.Findings[matched])
		s.mu.Unlock()

		if e != nil {
			fail(w, 400, e.Error())
			return
		}

		reply(w, item)

	case r.URL.Path == "/api/restore" && r.Method == "POST":
		var p struct {
			ID string `json:"id"`
		}

		if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&p); e != nil {
			fail(w, 400, "JSON inválido")
			return
		}

		s.mu.Lock()

		if s.running {
			s.mu.Unlock()
			fail(w, 409, "aguarde ou cancele a varredura antes de restaurar")
			return
		}

		e := s.quarantine.Restore(p.ID)
		s.mu.Unlock()

		if e != nil {
			fail(w, 400, e.Error())
			return
		}

		reply(w, map[string]bool{"restored": true})

	case r.URL.Path == "/api/export" && r.Method == "GET":
		rep, ok := s.snapshotForExport()
		if !ok { fail(w, 409, "Nenhuma varredura iniciada"); return }

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=zeuvoryx-report.json")
		json.NewEncoder(w).Encode(rep)

	default:
		fail(w, 404, "endpoint indisponível")
	}
}

func parseFixedRoots(out string) []string {
	var roots []string
	seen := map[string]bool{}

	for _, line := range strings.Fields(out) {
		line = strings.ToUpper(line)

		if len(line) == 2 &&
			line[0] >= 'A' &&
			line[0] <= 'Z' &&
			line[1] == ':' &&
			!seen[line] {

			roots = append(roots, line+`\`)
			seen[line] = true
		}
	}

	sort.Strings(roots)
	return roots
}

func fixedRoots(ctx context.Context) ([]string, error) {
 return desktopFixedRoots(ctx)
}

func samePath(a, b string) bool {
	if b == "" {
		return false
	}

	a, b = filepath.Clean(a), filepath.Clean(b)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}

	return a == b
}

// scanRoots uses a bounded worker pool instead of a sequential per-file loop.
// publishLive takes an independent snapshot while the caller owns the worker lock.
func (s *State) scanRoots(ctx context.Context, roots []string, self string, progress func(int, int64)) engine.Report {
    if enabled,_ := ctx.Value(parallelKey314{}).(bool); enabled {
        inner := context.WithValue(ctx, parallelKey314{}, false)
        r,err := s.concurrent314(ctx,roots,func()(engine.Report,error){return s.scanRoots(inner,roots,self,progress),nil})
        if err != nil { r.ScanError = err.Error(); r.Partial = true }
        return r
    }
    r := engine.Report{Root: strings.Join(roots, "; "), SignatureRoots: append([]string(nil), roots...), Started: time.Now(), Findings: []engine.Finding{}}
    s.publishLiveFor(ctx,r)
    var mu sync.Mutex
    lastLive := time.Now()
    publish := func(force bool) { if force || time.Since(lastLive) >= 200*time.Millisecond { s.publishLiveFor(ctx,r); lastLive = time.Now() } }
    var wg sync.WaitGroup
    jobs := make(chan string, 32)
    addError := func(path string, err error) {
        // User cancellation is the report state, not an I/O or engine failure.
        if ctx.Err()!=nil && (errors.Is(err,context.Canceled) || errors.Is(err,context.DeadlineExceeded)) { return }
        mu.Lock(); defer mu.Unlock()
        r.Skipped++
        r.ErrorCount++
        engine.CountScanError(&r,err)
        engine.RecordSkipped(&r,path,err)
        if len(r.Errors) < 30 { r.Errors = append(r.Errors, path+": "+err.Error()) }
        publish(false)
    }
    workers := scanplan.CurrentWorkers(runtime.NumCPU())
    lastProgress := time.Time{}
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for path := range jobs {
                if ctx.Err() != nil { return }
                info, err := os.Lstat(path)
                if err != nil { addError(path, err); continue }
                if !info.Mode().IsRegular() { mu.Lock(); r.Skipped++; publish(false); mu.Unlock(); continue }
                hits, err := s.scanner.ExamineRegular(ctx, path, info.Size())
                if err != nil { addError(path, err); continue }
                if ctx.Err()!=nil { continue }
                mu.Lock()
                r.Files++; r.Bytes += info.Size(); 
                r.Findings = append(r.Findings, hits...)
                publish(len(hits)>0)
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
            if d.Type()&os.ModeSymlink != 0 { mu.Lock(); r.Skipped++; publish(false); mu.Unlock(); return nil }
            if d.IsDir() { return nil }
            if !d.Type().IsRegular() || samePath(path,self) { mu.Lock(); r.Skipped++; publish(false); mu.Unlock(); return nil }
            select { case jobs <- path: return nil; case <-ctx.Done(): return ctx.Err() }
        })
        if err != nil && ctx.Err() == nil { addError(root, err) }
    }
    close(jobs); wg.Wait()
    r.Cancelled = ctx.Err() != nil; r.Finished = time.Now()
    r.OmittedErrorDetails = r.ErrorCount-len(r.Errors)
    if progress != nil { progress(r.Files,r.Bytes) }
    sort.SliceStable(r.Findings, func(i,j int) bool { return r.Findings[i].Risk > r.Findings[j].Risk })
    s.publishLiveFor(ctx,r)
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

func (s *State) fullScan(
	ctx context.Context,
	progress func(int, int64),
) (engine.Report, error) {

	roots, e := fixedRoots(ctx)

	if e != nil {
		now := time.Now()

		return engine.Report{
			Root:      "Discos locais",
			Started:   now,
			Finished:  now,
			Cancelled: ctx.Err() != nil,
		}, e
	}

	self, _ := os.Executable()

	return s.scanRoots(ctx, roots, self, progress), nil
}

func (s *State) startScan(path string, automatic bool) bool {
	s.mu.Lock()

	if s.running {
		s.mu.Unlock()
		return false
	}

	ctx, cancel := context.WithCancel(context.Background())

	s.cancel = cancel
	done := make(chan struct{})
	s.scanDone = done
	s.running = true
	s.files = 0
	s.bytes = 0
	s.err = ""
	scanID, idErr := audit.NewID()
	mode := "custom"
	if automatic { mode = "full"; if path == ":quick:" { mode = "quick" } }
	started := time.Now()
	s.report = engine.Report{ScanID: scanID, ScanMode: mode, Started: started, Root: path, Partial: true, InProgress: true, SnapshotAt: started, Findings: []engine.Finding{}}

	s.mu.Unlock()

	go func() {
		defer close(done)
		defer cancel()
		stopAuto315 := s.startAutoReport315(scanID)
		store, storeErr := audit.Default()
		if idErr != nil { storeErr = idErr }
		if storeErr == nil { _, storeErr = store.Add(audit.Event{Kind: "scan_started", ScanID: scanID, Mode: mode}) }

		progress := func(n int, b int64) {
			s.mu.Lock()
			if s.running && s.report.ScanID == scanID && scanID != "" {
				s.files = n
				s.bytes = b
			}
			s.mu.Unlock()
		}

		ctx = context.WithValue(ctx, scanIdentity309{}, scanID)
		ctx = context.WithValue(ctx, parallelKey314{}, true)
		var rep engine.Report
		var e error

		if automatic && path == ":quick:" {
			rep, e = s.quickScan(ctx, progress)
		} else if automatic {
			rep, e = s.fullScan(ctx, progress)
		} else {
			rep, e = s.parallelCustom314(ctx, path, progress)
		}

		if !automatic && e == nil && rep.Root != "" { rep.SignatureRoots = []string{rep.Root} }
		rep.EnsureFindings()
		rep.InProgress = false
		rep.SnapshotAt = time.Now()
		rep.ScanID = scanID
		rep.ScanMode = mode
		if rep.Started.IsZero() { rep.Started = started }
		if rep.Finished.IsZero() { rep.Finished = time.Now() }
		if e != nil { rep.ScanError = e.Error() }
		if rep.ErrorCount < len(rep.Errors) { rep.ErrorCount = len(rep.Errors) }
		rep.OmittedErrorDetails = rep.ErrorCount-len(rep.Errors)
		rep.Summarize()
		if e != nil { rep.Partial = true }
		if storeErr == nil { storeErr = store.Finish(scanID, mode, rep, audit.Event{Files: rep.Files, Bytes: rep.Bytes, Skipped: rep.Skipped, Alerts: len(rep.Findings), ErrorCount: rep.ErrorCount, Cancelled: rep.Cancelled, Partial: rep.Partial, Error: rep.ScanError}) }
		if storeErr != nil { rep.AuditError = storeErr.Error() }
		// Join the periodic writer before releasing the scan lifecycle gate.
		stopAuto315(rep)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.report = rep
		s.files = rep.Files
		s.bytes = rep.Bytes
		s.running = false
		s.cancel = nil

		// Keep the public state consistent with the persisted scan receipt.
		s.err = rep.ScanError
	}()

	return true
}

func main() {
	version := flag.Bool("version", false, "mostra a versão LAB e encerra")
	scan := flag.String(
		"scan",
		"",
		"escaneia um arquivo ou diretório via linha de comando",
	)

	ioc := flag.String(
		"ioc",
		"",
		"caminho opcional para assinaturas SHA-256",
	)

	auto := flag.Bool(
		"auto",
		false,
		"varredura automática dos discos locais ao abrir",
	)

	startupMode := flag.String("windows-startup", "", "inicialização opcional Windows: enable, disable, status")
	flag.Parse()
	if *version {
		fmt.Println(updater.Current + "-lab")
		return
	}

	// Explicit startup control or Windows logon must not enter the interactive path.
	if *startupMode != "" {
		if flag.NFlag() != 1 || flag.NArg() != 0 {
			fmt.Fprintln(os.Stderr, "modo de inicialização Windows deve ser exclusivo")
			os.Exit(2)
		}
		message, err := windowsStartupAction(*startupMode)
		if err != nil {
			if *startupMode != "logon" { fmt.Fprintln(os.Stderr, err) }
			os.Exit(1)
		}
		if message != "" { fmt.Println(message) }
		return
	}

	// Hold the manual-session role before any confirmation or desktop state.
	// Version, scan and explicit startup controls retain their original paths.
	if runtime.GOOS == "windows" && *scan == "" {
		release, acquired, err := startupD3Acquire("manual")
		if err != nil { fmt.Fprintln(os.Stderr, err); return }
		if !acquired { return }
		defer release()
	}

	// Interactive Windows startup must complete the native entry before engine or WebView setup.
	if runtime.GOOS == "windows" && *scan == "" && !nativeEntryGate() { return }

	s := engine.New()

	if *ioc != "" {
		if e := s.LoadIOC(*ioc); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	} else {
		if exe, e := os.Executable(); e == nil {
			if e = s.LoadIOC(filepath.Join(filepath.Dir(exe), "signatures.sha256")); e != nil {
				log.Printf("Aviso: assinaturas não carregadas: %v", e)
			}
		}
	}

	if *scan != "" {
		r, e := s.Scan(context.Background(), *scan, nil)

		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}

		json.NewEncoder(os.Stdout).Encode(r)
		return
	}

	q, e := engine.NewQuarantine()

	if e != nil {
		log.Fatal(e)
	}

	var key [24]byte

	if _, e := rand.Read(key[:]); e != nil {
		log.Fatal(e)
	}

	state := &State{
		scanner:    s,
		quarantine: q,
		token:      hex.EncodeToString(key[:]),
	}

	if runtime.GOOS == "windows" {
 runDesktop(state, *auto)
 return
 }
 listener, e := net.Listen("tcp", "127.0.0.1:0")

	if e != nil {
		log.Fatal(e)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", state.serve)

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	url := fmt.Sprintf(
		"http://127.0.0.1:%d/?token=%s",
		listener.Addr().(*net.TCPAddr).Port,
		state.token,
	)

	fmt.Println("ZEUVORYX: " + url)

	if *auto {
		state.startScan("", true)
	}

	go func() {
		time.Sleep(300 * time.Millisecond)

		switch runtime.GOOS {
		case "windows":
			exec.Command(
				"rundll32.exe",
				"url.dll,FileProtocolHandler",
				url,
			).Start()

		case "darwin":
			exec.Command("open", url).Start()

		default:
			exec.Command("xdg-open", url).Start()
		}
	}()

	if e := server.Serve(listener); e != nil && e != http.ErrServerClosed {
		log.Fatal(e)
	}
}
