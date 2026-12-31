package engine

import (
 "github.com/zeuvoryx/zeuvoryx/scanplan"
 "github.com/zeuvoryx/zeuvoryx/scopeprogress"
 "github.com/zeuvoryx/zeuvoryx/changeguard"
 "github.com/zeuvoryx/zeuvoryx/signatureav"
    "github.com/zeuvoryx/zeuvoryx/adaptive"
 "github.com/zeuvoryx/zeuvoryx/scanretry"
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Verdicts are advisory: suspicious files are never removed automatically.
type Finding struct {
    AdaptiveScore *float64 `json:"adaptive_score,omitempty"`
    AdaptiveModel string `json:"adaptive_model,omitempty"`

    Evidence string `json:"evidence"`
    Trust string `json:"trust,omitempty"`
    QuarantineEligible bool `json:"quarantine_eligible"`
	Path    string   `json:"path"`
	SHA256  string   `json:"sha256,omitempty"`
	Risk    int      `json:"risk"`
	Level   string   `json:"level"`
	Reasons []string `json:"reasons"`
 EvidenceKind string `json:"evidence_kind"`
 AdvisoryOnly bool `json:"advisory_only"`
	Size    int64    `json:"size"`
}
type Report struct {
 // Native scanner elapsed wall time; nil means not measured.
 ScannerDurationMS *int64 `json:"scanner_duration_ms,omitempty"`
 SkippedDetails []scanretry.SkippedError `json:"skipped_details,omitempty"`
 ErrorCategories map[string]int `json:"error_categories,omitempty"`
 BuildCommit string `json:"build_commit,omitempty"`
 ErrorCount int `json:"error_count"`
 OmittedErrorDetails int `json:"omitted_error_details"`
 Inventory314 scopeprogress.Inventory `json:"inventory_314"`
 ChangeMonitor315 changeguard.Status `json:"change_monitor_315"`
 BehaviorLocal map[string]any `json:"behavior_local,omitempty"`
 BehaviorProblem string `json:"behavior_problem,omitempty"`
 WindowsLocal314 map[string]any `json:"windows_local_314,omitempty"`
 WindowsProblem314 string `json:"windows_problem_314,omitempty"`
 SignatureRoots []string `json:"signature_roots,omitempty"`
 SignatureState string `json:"signature_state,omitempty"`
 SignatureProblem string `json:"signature_problem,omitempty"`
 SignatureReports []signatureav.Report `json:"signature_reports,omitempty"`
 SignatureRecent314 []signatureav.Finding `json:"signature_recent_314,omitempty"`
 SignatureRecentLimit314 int `json:"signature_recent_limit_314,omitempty"`
 SignatureStartedMS315 int64 `json:"signature_started_unix_ms,omitempty"`
 SignatureFinishedMS315 int64 `json:"signature_finished_unix_ms,omitempty"`
 SignatureDurationMS315 int64 `json:"signature_duration_ms"`
 SignatureActivity *signatureav.Activity `json:"signature_activity,omitempty"`
    InProgress bool `json:"in_progress"`
    SnapshotAt time.Time `json:"snapshot_at"`
    ScanID string `json:"scan_id"`
    ScanMode string `json:"scan_mode"`
    ScanError string `json:"scan_error,omitempty"`
    AuditError string `json:"audit_error,omitempty"`
    FilesPerSecond float64 `json:"files_per_second"`
    MBPerSecond float64 `json:"mb_per_second"`
    DuplicateAlertPaths int `json:"duplicate_alert_paths"`
    EngineVersion string `json:"engine_version"`
    DurationMS int64 `json:"duration_ms"`
    Partial bool `json:"partial"`
    FileScanExecution string `json:"file_scan_execution,omitempty"`
    FileCoverage string `json:"file_coverage,omitempty"`
    FileCoverageAccounting string `json:"file_coverage_accounting,omitempty"`
    BehaviorCoverage string `json:"behavior_coverage,omitempty"`
    CoverageNote string `json:"coverage_note"`
    UniqueFindingHashes int `json:"unique_finding_hashes"`
    HeuristicAlerts int `json:"heuristic_alerts"`
    IOCMatches int `json:"ioc_matches"`
    EICARTests int `json:"eicar_tests"`
	Started   time.Time `json:"started"`
	Finished  time.Time `json:"finished"`
	Root      string    `json:"root"`
	Files     int       `json:"files"`
	Bytes     int64     `json:"bytes"`
	Skipped   int       `json:"skipped"`
	Findings  []Finding `json:"findings"`
	Errors    []string  `json:"errors,omitempty"`
	Cancelled bool      `json:"cancelled"`
}
// Normalize only the native list of recorded alerts. Auxiliary engine evidence stays untouched.
func (r *Report) EnsureFindings() {
 if r.Findings == nil { r.Findings = []Finding{} }
}
type Scanner struct {
	IOC               map[string]string
	MaxFileBytes      int64
	MaxArchiveEntry   int64
	MaxArchiveEntries int
	MaxArchiveTotal   int64
}

func New() *Scanner {
	return &Scanner{IOC: map[string]string{}, MaxFileBytes: 32 << 20, MaxArchiveEntry: 8 << 20, MaxArchiveEntries: 100, MaxArchiveTotal: 64 << 20}
}
// LoadIOC validates the whole candidate before merging it into the active base.
// As before, callers must serialize base mutations with scans.
func (s *Scanner) LoadIOC(path string) error {
 sourcePath:=path
 f,e:=os.Open(sourcePath);if e!=nil{return e};defer f.Close()
 const maxBaseBytes=64<<20
 const maxIndicators=1000000
 st,e:=f.Stat();if e!=nil{return e};if !st.Mode().IsRegular()||st.Size()>maxBaseBytes{return errors.New("base de assinaturas inválida ou acima do limite de importação")}
 limited:=&io.LimitedReader{R:f,N:maxBaseBytes+1}
 reader:=bufio.NewScanner(limited);reader.Buffer(make([]byte,4096),4096)
 pending:=make(map[string]string)
 n:=0
 for reader.Scan(){
  n++
  line:=strings.TrimSpace(reader.Text())
  if line==""||strings.HasPrefix(line,"#"){continue}
  parts:=strings.Fields(line)
  if len(parts)==0||len(parts[0])!=64{return fmt.Errorf("linha IOC %d inválida",n)}
  if _,e:=hex.DecodeString(parts[0]);e!=nil{return fmt.Errorf("linha IOC %d: %w",n,e)}
  label:="Assinatura SHA-256 conhecida";if len(parts)>1{label=strings.Join(parts[1:]," ")}
  pending[strings.ToLower(parts[0])]=label
  if len(pending)>maxIndicators{return errors.New("limite de indicadores da importação excedido")}
 }
 if e:=reader.Err();e!=nil{return e};if limited.N<=0{return errors.New("base excede limite de leitura")}
 after,e:=f.Stat();if e!=nil{return e};current,e:=os.Stat(path);if e!=nil{return e}
 if !os.SameFile(st,after)||!os.SameFile(st,current)||st.Size()!=after.Size()||st.Size()!=current.Size()||!st.ModTime().Equal(after.ModTime())||!st.ModTime().Equal(current.ModTime()){return errors.New("base mudou durante a importação")}
 if s.IOC==nil{s.IOC=make(map[string]string)}
 for key,label:=range pending{s.IOC[key]=label}
 return nil
}

var doubleExt = regexp.MustCompile(`(?i)\.(pdf|docx?|xlsx?|jpe?g|png|txt|mp4)\.(exe|scr|com|bat|cmd|ps1|vbs|js)$`)
var riskyExtensions = map[string]bool{".ps1": true, ".vbs": true, ".vbe": true, ".js": true, ".jse": true, ".hta": true, ".wsf": true, ".scr": true, ".bat": true, ".cmd": true}
var rules = []struct {
	phrase string
	weight int
	label  string
}{
	{"-encodedcommand", 35, "PowerShell com comando codificado"},
	{"frombase64string(", 25, "Decodificação Base64 em script"},
	{"invoke-expression", 25, "Execução dinâmica de comando"},
	{"iex(", 20, "Execução dinâmica abreviada"},
	{"downloadstring(", 25, "Download e execução em script"},
	{"wscript.shell", 15, "Automação de shell"},
	{"-windowstyle hidden", 20, "Tentativa de ocultar janela"},
	{"add-mppreference -exclusionpath", 45, "Tentativa de criar exclusão de antivírus"},
	{"set-mppreference -disablerealtimemonitoring", 60, "Tentativa de desabilitar proteção"},
	{"vssadmin delete shadows", 50, "Tentativa de apagar cópias de sombra"},
	{"wbadmin delete catalog", 50, "Tentativa de apagar catálogo de backup"},
	{"bcdedit /set", 15, "Alteração de configuração de boot"},
	{"rundll32.exe javascript:", 45, "Execução suspeita via rundll32"},
}

func entropy(b []byte) float64 {
	if len(b) == 0 {
		return 0
	}
	var counts [256]int
	for _, v := range b {
		counts[v]++
	}
	var out float64
	for _, c := range counts {
		if c > 0 {
			p := float64(c) / float64(len(b))
			out -= p * math.Log2(p)
		}
	}
	return out
}
func tier(score int) string {
	if score >= 80 {
		return "critical"
	}
	if score >= 55 {
		return "high"
	}
	if score >= 30 {
		return "medium"
	}
	return "low"
}
func analyze(path string, data []byte, fullHash string, ioc map[string]string) *Finding {
	score := 0
 evidenceKind := "heuristic_advisory"
	var reasons []string
	name := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(name))
	if doubleExt.MatchString(name) {
		score += 50
		reasons = append(reasons, "Extensão dupla simulando documento")
	}
	if riskyExtensions[ext] {
		score += 10
		reasons = append(reasons, "Tipo de script executável merece cautela")
	}
	lower := ""
	sample := normalizeScriptSample(data)
	if textSample(sample) { lower = strings.ToLower(string(sample)) }
	for _, rule := range rules {
		if strings.Contains(lower, rule.phrase) {
			score += rule.weight
			reasons = append(reasons, rule.label)
		}
	}
	if len(data) >= 4096 && riskyExtensions[ext] && entropy(data) > 7.8 {
		score += 15
		reasons = append(reasons, "Entropia elevada em script")
	}
	if len(data) <= 128 && bytes.Equal(bytes.TrimSpace(data), []byte("X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*")) {
		score = 100
 evidenceKind = "test_artifact"
		reasons = append(reasons, "Assinatura de teste EICAR detectada (não é malware real)")
	}
	if label, ok := ioc[strings.ToLower(fullHash)]; ok {
		score = 100
 if evidenceKind != "test_artifact" { evidenceKind = "known_hash_match" }
		reasons = append(reasons, "Correspondência SHA-256: "+label)
	}
	if score > 100 {
		score = 100
	}
	if pe := analyzePE(path, data); pe != nil {
		score += pe.Risk
		reasons = append(reasons, pe.Reasons...)
	}
	if score > 100 {
		score = 100
	}
	features := adaptive.FromReasons(reasons)
    prediction, adaptiveErr := adaptive.Observe(features)
    if score < 30 && score >= 15 && adaptiveErr == nil && adaptive.ReviewAlert(features,prediction) { score = 30; reasons = append(reasons,"IA: indicadores estáticos correlacionados; revisão necessária") }
    if score < 30 {
		return nil
	}
	kind,eligible:=evidenceFor(reasons)
    hit := &Finding{Path: path, SHA256: fullHash, Risk: score, Level: tier(score), Reasons: reasons, Size: int64(len(data)), Evidence:kind,QuarantineEligible:eligible&&!strings.Contains(path," :: "), EvidenceKind:evidenceKind, AdvisoryOnly:true}
    if kind == "heuristic" && adaptiveErr == nil {
        value := prediction * 100
        hit.AdaptiveScore = &value
        hit.AdaptiveModel = adaptive.Version
    }
    return hit
}
func (s *Scanner) examine(ctx context.Context, path string, size int64) ([]Finding, error) {
 return retryScanRead(ctx,func()([]Finding,error){
  return safeScanRead(func()([]Finding,error){return s.examineUnchecked(ctx,path,size)})
 })
}

func (s *Scanner) examineUnchecked(ctx context.Context, path string, size int64) ([]Finding, error) {
	f, e := scanretry.Open(ctx, path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	before,e:=f.Stat()
    if e!=nil{return nil,e};if !before.Mode().IsRegular()||before.Size()!=size{return nil,errors.New("arquivo mudou antes da leitura")}
    b,hash,e:=readScanContent(ctx,f,size,s.MaxFileBytes);if e!=nil{return nil,e}
    after,e:=f.Stat();if e!=nil{return nil,e};if !stableFile(path,before,after){return nil,errors.New("arquivo mudou durante a leitura")}
	var found []Finding
	if hit := analyze(path, b, hash, s.IOC); hit != nil {
		hit.Size = size
		maybeSignature(path,b,hit)
		found = append(found, *hit)
	}
	if zipCandidate323(path, b) {
		archive, e := zip.NewReader(f,size)
		if e == nil {
			maxEntries := s.MaxArchiveEntries
			if maxEntries <= 0 {
				maxEntries = 100
			}
			entryMax := s.MaxArchiveEntry
			if entryMax <= 0 {
				entryMax = 8 << 20
			}
			var totalUncompressed uint64
			totalLimit := s.MaxArchiveTotal
			if totalLimit <= 0 {
				totalLimit = 64 << 20
			}
			for idx, z := range archive.File {
				if idx >= maxEntries {
					break
				}
				if z.FileInfo().IsDir() || z.UncompressedSize64 > uint64(entryMax) || z.UncompressedSize64 > uint64(totalLimit)-totalUncompressed {
					continue
				}
				r, e := z.Open()
				if e != nil {
					continue
				}
				remaining:=uint64(totalLimit)-totalUncompressed
                allowed:=entryMax;if uint64(allowed)>remaining{allowed=int64(remaining)}
                data,e:=io.ReadAll(io.LimitReader(guardedReader{ctx,r},allowed+1))
				r.Close()
				if int64(len(data))>allowed{break}
                totalUncompressed+=uint64(len(data))
                if e != nil || uint64(len(data))!=z.UncompressedSize64 {
					continue
				}
				sum := sha256.Sum256(data)
				if hit := analyze(path+" :: "+z.Name, data, hex.EncodeToString(sum[:]), s.IOC); hit != nil {
					found = append(found, *hit)
				}
			}
		}
	}
	if ctx.Err()!=nil{return nil,ctx.Err()}
    after,e=f.Stat();if e!=nil{return nil,e};if !stableFile(path,before,after){return nil,errors.New("arquivo mudou durante a análise")}
    return found, nil
}
func (s *Scanner) Scan(ctx context.Context, root string, progress func(int, int64)) (report Report, err error) {
	report.EnsureFindings()
	abs, e := filepath.Abs(root)
	if e != nil {
		return report, e
	}
	info, e := os.Lstat(abs)
	if e != nil {
		return report, e
	}
	report = Report{Started: time.Now(), Root: abs, Findings: []Finding{}}
	publishLiveReport(ctx, report)
	defer func(){report.OmittedErrorDetails=report.ErrorCount-len(report.Errors);report.Summarize(); publishLiveReport(ctx, report)}()
	if ctx.Err() != nil {
		report.Cancelled = true
		report.Finished = time.Now()
		return report, nil
	}
	if info.Mode().IsRegular() {
		hits, e := s.examine(ctx, abs, info.Size())
		if ctx.Err() != nil { report.Cancelled = true; report.Finished = time.Now(); return report, nil }; if e!=nil{report.Skipped=1;report.ErrorCount++;CountScanError(&report,e);RecordSkipped(&report,abs,e);report.Errors=append(report.Errors,abs+": "+e.Error());report.Finished=time.Now();return report,e}
        report.Files = 1
		report.Bytes = info.Size()
		report.Findings = append(report.Findings, hits...)
		if progress != nil { progress(report.Files, report.Bytes) }
		report.Finished = time.Now()
		return report, e
	}
	if !info.IsDir() {
		return report, errors.New("caminho não é arquivo ou pasta")
	}
	// Bounded worker pool; errors and accounting are synchronized.
	paths := make(chan string, 64)
	var wg sync.WaitGroup
	var mu sync.Mutex
	workers := scanplan.CurrentWorkers(runtime.NumCPU())
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range paths {
				if ctx.Err() != nil {
					return
				}
				st, e := os.Lstat(path)
				if ctx.Err() != nil { return }
				if e != nil || !st.Mode().IsRegular() {
					mu.Lock()
					report.Skipped++
                    if e!=nil {report.ErrorCount++;CountScanError(&report,e);RecordSkipped(&report,path,e);if len(report.Errors)<30 {report.Errors=append(report.Errors,path+": "+e.Error())}}
					publishLiveReport(ctx, report)
				mu.Unlock()
					continue
				}
				hits, e := s.examine(ctx, path, st.Size())
				if ctx.Err() != nil { return }
				mu.Lock()
				if e != nil {
					report.Skipped++
					report.ErrorCount++;CountScanError(&report,e);RecordSkipped(&report,path,e)
                    if len(report.Errors) < 30 {
						report.Errors = append(report.Errors, path+": "+e.Error())
					}
				} else {
					report.Files++
					report.Bytes += st.Size()
					report.Findings = append(report.Findings, hits...)
				}
				if progress != nil {progress(report.Files,report.Bytes)}
                publishLiveReport(ctx, report)
				mu.Unlock()
			}
		}()
	}
	walkErr := filepath.WalkDir(abs, func(path string, d os.DirEntry, e error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e != nil {
			mu.Lock()
			report.Skipped++
			report.ErrorCount++;CountScanError(&report,e);RecordSkipped(&report,path,e)
                    if len(report.Errors) < 30 {
				report.Errors = append(report.Errors, path+": "+e.Error())
			}
			publishLiveReport(ctx, report)
				mu.Unlock()
			return nil
		}
		if d.IsDir() { return nil }
		if !d.Type().IsRegular() {
			// Match scanRoots: nonregular items are skipped, not operational errors.
			mu.Lock(); report.Skipped++; publishLiveReport(ctx,report); mu.Unlock()
			return nil
		}
		select {
		case paths <- path:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	close(paths)
	wg.Wait()
	report.Finished = time.Now()
	report.Cancelled = ctx.Err() != nil
	sort.Slice(report.Findings, func(i, j int) bool { return report.Findings[i].Risk > report.Findings[j].Risk })
	if walkErr != nil && !(report.Cancelled && errors.Is(walkErr, ctx.Err())) {
		return report, walkErr
	}
	return report, nil
}

// Check content as well as filename, without extracting to disk or expanding budgets.
func zipCandidate323(path string, prefix []byte) bool {
 return strings.EqualFold(filepath.Ext(path),".zip") || bytes.HasPrefix(prefix,[]byte{'P','K',3,4}) || bytes.HasPrefix(prefix,[]byte{'P','K',5,6}) || bytes.HasPrefix(prefix,[]byte{'P','K',7,8})
}

// Text rules must not treat arbitrary machine code as a script.
func textSample(data []byte) bool {
    if len(data) >= 2 && data[0] == 'M' && data[1] == 'Z' { return false }
    n := len(data); if n > 8192 { n = 8192 }; if n == 0 { return true }
    controls := 0
    for _, b := range data[:n] { if b == 0 { return false }; if b < 32 && b != 9 && b != 10 && b != 13 && b != 12 { controls++ } }
    return controls*20 <= n
}
