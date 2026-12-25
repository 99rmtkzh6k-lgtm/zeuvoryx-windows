package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUpgradeFullHash(t *testing.T) {
	for _, size := range []int{0, 1, 1023, 1024, 1025, 300000} {
		b := bytes.Repeat([]byte{42}, size)
		p, h, e := readScanContent(context.Background(), bytes.NewReader(b), int64(size), 1024)
		sum := sha256.Sum256(b)
		want := size
		if want > 1024 {
			want = 1024
		}
		if e != nil || len(p) != want || h != hex.EncodeToString(sum[:]) {
			t.Fatalf("size %d: %d %v", size, len(p), e)
		}
	}
}
func TestUpgradeReadChanged(t *testing.T) {
	for _, size := range []int64{1, 4} {
		if _, _, e := readScanContent(context.Background(), bytes.NewReader([]byte("abc")), size, 2); e == nil {
			t.Fatal("accepted inconsistent size")
		}
	}
}
func TestUpgradeCancel(t *testing.T) {
	ctx, c := context.WithCancel(context.Background())
	c()
	_, _, e := readScanContent(ctx, bytes.NewReader(nil), 0, 1)
	if !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func TestUpgradeEvidence(t *testing.T) {
	for _, x := range []struct {
		r    []string
		kind string
		ok   bool
	}{{[]string{"PE: combinação de APIs de injeção remota (indicador, não prova)"}, "heuristic", false}, {[]string{"Assinatura de teste EICAR detectada (não é malware real)"}, "test_eicar", true}, {[]string{"Correspondência SHA-256: teste"}, "ioc_match", true}} {
		a, b := evidenceFor(x.r)
		if a != x.kind || b != x.ok {
			t.Fatal(a, b)
		}
	}
}
func TestUpgradeProtected(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "Windows")
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(root, "kernel32.dll")
	outside := filepath.Join(d, "clean.txt")
	for _, x := range []string{p, outside} {
		if e := os.WriteFile(x, []byte("x"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if checkProtected(p, []string{root}) == nil {
		t.Fatal("protected path accepted")
	}
	if e := checkProtected(outside, []string{root}); e != nil {
		t.Fatal(e)
	}
	alias := filepath.Join(d, "alias")
	if os.Symlink(root, alias) == nil && checkProtected(filepath.Join(alias, "kernel32.dll"), []string{root}) == nil {
		t.Fatal("symlink bypass")
	}
}
func TestUpgradeHashMismatch(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sample.txt")
	if e := os.WriteFile(p, []byte("abc"), 0600); e != nil {
		t.Fatal(e)
	}
	h := sha256.Sum256([]byte("abc"))
	if e := quarantineHash(p, hex.EncodeToString(h[:])); e != nil {
		t.Fatal(e)
	}
	h[0] ^= 1
	if quarantineHash(p, hex.EncodeToString(h[:])) == nil {
		t.Fatal("wrong hash accepted")
	}
}
func TestUpgradeSummary(t *testing.T) {
	r := Report{Skipped: 1, Findings: []Finding{{SHA256: "a", Evidence: "heuristic"}, {SHA256: "a", Evidence: "heuristic"}, {SHA256: "b", Evidence: "test_eicar"}}}
	r.Summarize()
	if !r.Partial || r.UniqueFindingHashes != 2 || r.HeuristicAlerts != 2 || r.EICARTests != 1 || r.EngineVersion == "" {
		t.Fatalf("%+v", r)
	}
}
func TestUpgradeQuarantineHeuristic(t *testing.T) {
	q := &Quarantine{Dir: t.TempDir()}
	p := filepath.Join(t.TempDir(), "safe.txt")
	if e := os.WriteFile(p, []byte("safe"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := q.AddVerified(Finding{Path: p, Risk: 100, QuarantineEligible: true, Reasons: []string{"heuristic"}}); e == nil {
		t.Fatal("heuristic allowed")
	}
	if _, e := os.Stat(p); e != nil {
		t.Fatal(e)
	}
}
func BenchmarkUpgradeHash(b *testing.B) {
	data := bytes.Repeat([]byte{23}, 1<<20)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _, e := readScanContent(context.Background(), bytes.NewReader(data), int64(len(data)), 64<<10)
		if e != nil {
			b.Fatal(e)
		}
	}
}

func TestCompetitiveSummary(t *testing.T){
    start:=time.Now();r:=Report{Started:start,Finished:start.Add(2*time.Second),Files:10,Bytes:4000000,Findings:[]Finding{{SHA256:"a"},{SHA256:"a"},{SHA256:"b"}}}
    r.Summarize();if r.FilesPerSecond!=5||r.MBPerSecond!=2||r.DuplicateAlertPaths!=1||r.UniqueFindingHashes!=2{t.Fatal(r)}
}
func TestCompetitiveExactImportNames(t *testing.T){
    m:=indexImportSymbols([]string{"WriteProcessMemory:KERNEL32.dll","NotCreateRemoteThread:example.dll","IsDebuggerPresent:KERNEL32.dll"})
    if !m["writeprocessmemory"]||!m["isdebuggerpresent"]||m["createremotethread"]{t.Fatal(m)}
}
