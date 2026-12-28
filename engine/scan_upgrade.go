package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const ScanEngineVersion = "3.0.1-competitive-beta"
const maxSampleBytes int64 = 32 << 20

var hashBuffers = sync.Pool{New: func() any { return make([]byte, 128<<10) }}

type upgradeReader struct {
	ctx context.Context
	r   io.Reader
}

func (r upgradeReader) Read(b []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	// Bound individual reads, including the heuristic prefix; poll cancellation between chunks.
	if len(b) > 256<<10 { b = b[:256<<10] }
	return r.r.Read(b)
}

// Allocate only the required prefix; hash the whole file in one pass, even with a short prefix.
func readScanContent(ctx context.Context, r io.Reader, size, limit int64) ([]byte, string, error) {
	if size < 0 {
		return nil, "", errors.New("tamanho inválido")
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if limit <= 0 || limit > maxSampleBytes {
		limit = maxSampleBytes
	}
	n := size
	if n > limit {
		n = limit
	}
	sample := make([]byte, int(n))
	rd := upgradeReader{ctx, r}
	h := sha256.New()
	if _, e := io.ReadFull(rd, sample); e != nil {
		return nil, "", e
	}
	_, _ = h.Write(sample)
    var tail int64
    var e error
    if size > n {
        buf:=hashBuffers.Get().([]byte)
        tail,e=io.CopyBuffer(h,io.LimitReader(rd,size-n),buf)
        hashBuffers.Put(buf)
    }
	if e != nil {
		return nil, "", e
	}
	if tail != size-n {
		return nil, "", errors.New("arquivo mudou de tamanho durante a leitura")
	}
	var extra [1]byte
	if count, err := io.ReadFull(rd, extra[:]); count != 0 || err != io.EOF {
		if err != nil && err != io.EOF {
			return nil, "", err
		}
		return nil, "", errors.New("arquivo cresceu durante a leitura")
	}
	if e = ctx.Err(); e != nil {
		return nil, "", e
	}
	return sample, hex.EncodeToString(h.Sum(nil)), nil
}

func stableFile(path string, before, after os.FileInfo) bool {
	if before == nil || after == nil || !after.Mode().IsRegular() || !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return false
	}
	current, e := os.Lstat(path)
	return e == nil && current.Mode().IsRegular() && os.SameFile(after, current) && current.Size() == after.Size() && current.ModTime().Equal(after.ModTime())
}

func evidenceFor(reasons []string) (string, bool) {
	for _, r := range reasons {
		if strings.HasPrefix(r, "Correspondência SHA-256: ") {
			return "ioc_match", true
		}
	}
	for _, r := range reasons {
		if r == "Assinatura de teste EICAR detectada (não é malware real)" {
			return "test_eicar", true
		}
	}
	return "heuristic", false
}

func isUnderPath(root, path string) bool {
	rel, e := filepath.Rel(root, path)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

// Resolve both paths and refuse ambiguous paths. No filename or directory is a malware allowlist.
func checkProtected(path string, roots []string) error {
	absolute, e := filepath.Abs(path)
	if e != nil {
		return e
	}
	resolved, e := filepath.EvalSymlinks(absolute)
	if e != nil {
		return e
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		root, e = filepath.Abs(root)
		if e != nil {
			return e
		}
		if isUnderPath(root, absolute) || isUnderPath(root, resolved) {
			return errors.New("isolamento manual bloqueado: diretório protegido do sistema")
		}
		real, err := filepath.EvalSymlinks(root)
		if err == nil && isUnderPath(real, resolved) {
			return errors.New("isolamento manual bloqueado: diretório protegido do sistema")
		}
	}
	return nil
}

func quarantineHash(path string, expected string) error {
	if len(expected) != 64 {
		return errors.New("SHA-256 obrigatório")
	}
	if _, e := hex.DecodeString(expected); e != nil {
		return e
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	before, e := f.Stat()
	if e != nil {
		return e
	}
	if !before.Mode().IsRegular() {
		return errors.New("arquivo não regular")
	}
	h := sha256.New()
	n, e := io.Copy(h, f)
	if e != nil {
		return e
	}
	after, e := f.Stat()
	if e != nil {
		return e
	}
	if n != before.Size() || !stableFile(path, before, after) || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expected) {
		return errors.New("arquivo alterado ou SHA-256 divergente; refaça a análise")
	}
	return nil
}

// Derive the expected authorization from a fresh scan finding, not a UI-provided score.
func (q *Quarantine) AddVerified(hit Finding) (QuarantineItem, error) {
	_, ok := evidenceFor(hit.Reasons)
	if !ok || !hit.QuarantineEligible || strings.Contains(hit.Path, " :: ") {
		return QuarantineItem{}, errors.New("indício heurístico: revisão necessária; quarentena indisponível neste teste")
	}
	return q.addWithHash(hit.Path, hit.SHA256)
}

func (r *Report) Summarize() {
	r.EngineVersion = ScanEngineVersion
	r.CoverageNote = "SHA-256 integral dos arquivos lidos; heurística limitada ao prefixo de até 32 MiB; ZIP limitado por entradas e volume; conteúdo não acessível, formatos não suportados e memória não são inspecionados por este motor."
	if !r.Started.IsZero() && !r.Finished.IsZero() {
		r.DurationMS = r.Finished.Sub(r.Started).Milliseconds()
	}
	if r.ErrorCount < len(r.Errors) { r.ErrorCount = len(r.Errors) }
    r.OmittedErrorDetails = r.ErrorCount - len(r.Errors)
    r.Partial = r.Partial || r.InProgress || r.Cancelled || r.Skipped > 0 || r.ErrorCount > 0 || r.ScanError != "" ||
        r.SignatureState == "partial" || r.SignatureState == "unavailable" || r.SignatureState == "running" || r.SignatureState == "pending" ||
        (r.Inventory314.State != "" && r.Inventory314.Incomplete()) || r.WindowsProblem314 != ""
    r.UpdateCoverage()
	seen := map[string]struct{}{}
	r.HeuristicAlerts = 0
	r.IOCMatches = 0
	r.EICARTests = 0
	for _, f := range r.Findings {
		if f.SHA256 != "" {
			seen[f.SHA256] = struct{}{}
		}
		switch f.Evidence {
		case "ioc_match":
			r.IOCMatches++
		case "test_eicar":
			r.EICARTests++
		default:
			r.HeuristicAlerts++
		}
	}
    r.UniqueFindingHashes = len(seen)
    r.DuplicateAlertPaths=0
    hashed:=0
    for _,f:=range r.Findings{if f.SHA256!=""{hashed++}}
    r.DuplicateAlertPaths=hashed-len(seen)
    r.FilesPerSecond=0;r.MBPerSecond=0
    // Native scanner duration takes precedence over integrated wall time.
    // Below one millisecond the recorded resolution cannot support a rate.
    dt:=0.0
    if r.ScannerDurationMS!=nil {
        dt=float64(*r.ScannerDurationMS)/1000
    } else if r.SignatureState==""&&!r.InProgress&&!r.Started.IsZero()&&!r.Finished.IsZero() {
        dt=r.Finished.Sub(r.Started).Seconds()
    }
    if dt>=0.001 {
        r.FilesPerSecond=float64(r.Files)/dt;r.MBPerSecond=float64(r.Bytes)/1e6/dt
    }
}

// Separate successful execution from demonstrably complete accounting. Optional
// Sysmon evidence never changes file coverage; unknown errors remain unknown.
func (r *Report) UpdateCoverage() {
    if r.SignatureState == "" && r.Inventory314.State == "" && r.BehaviorProblem == "" && r.BehaviorLocal == nil { return }
    incomplete := r.InProgress || r.Cancelled || r.Skipped > 0 || r.ErrorCount > 0 || len(r.Errors) > 0 || r.ScanError != "" ||
        (r.Inventory314.State != "" && r.Inventory314.Incomplete()) ||
        r.SignatureState != "finished" || len(r.SignatureReports) == 0 ||
        (r.Partial && r.WindowsProblem314 == "")
    accounting := true
    for _, q := range r.SignatureReports {
        if q.Partial || !q.NativeSummaryPresent || !q.Evidence.SummaryUsable { incomplete = true }
        if !q.Evidence.CoverageComplete || !q.Evidence.ErrorCountKnown { accounting = false }
    }
    r.FileScanExecution = "complete"
    if incomplete { r.FileScanExecution = "partial" }
    r.FileCoverageAccounting = "unconfirmed"
    r.FileCoverage = "partial"
    if !incomplete && accounting {
        r.FileCoverageAccounting = "confirmed"
        r.FileCoverage = "complete"
    }
    r.BehaviorCoverage = "unavailable"
    if r.BehaviorLocal != nil && r.BehaviorProblem == "" { r.BehaviorCoverage = "available" }
}

// Fast path for the already bounded desktop worker pool. The caller accounts for errors.
func (s *Scanner) ExamineRegular(ctx context.Context,path string,size int64)([]Finding,error){
    if err:=ctx.Err();err!=nil{return nil,err}
    return s.examine(ctx,path,size)
}

// ImportedSymbols returns "symbol:dll". Match exact case-insensitive symbol names.
func indexImportSymbols(imports []string)map[string]bool{
    seen:=make(map[string]bool,len(imports))
    for _,imp:=range imports{symbol,_,_:=strings.Cut(imp,":");seen[strings.ToLower(symbol)]=true}
    return seen
}
