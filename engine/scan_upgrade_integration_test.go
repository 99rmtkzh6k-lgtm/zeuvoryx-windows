package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgradeIntegratedIOCAndRestore(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sample.bin")
	data := []byte("harmless test marker")
	if e := os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(data)
	s := New()
	s.MaxFileBytes = 2
	s.IOC[hex.EncodeToString(sum[:])] = "synthetic local indicator"
	r, e := s.Scan(context.Background(), p, nil)
	if e != nil || r.Files != 1 || len(r.Findings) != 1 || r.IOCMatches != 1 || !r.Findings[0].QuarantineEligible {
		t.Fatalf("%+v %v", r, e)
	}
	q := &Quarantine{Dir: filepath.Join(dir, "isolation")}
	hit := r.Findings[0]
	if e := os.WriteFile(p, []byte("changed content"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := q.AddVerified(hit); e == nil {
		t.Fatal("changed file allowed")
	}
	if e := os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	item, e := q.AddVerified(hit)
	if e != nil {
		t.Fatal(e)
	}
	if item.SHA256 != hit.SHA256 {
		t.Fatal("metadata hash missing")
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("original not isolated")
	}
	if e := q.Restore(item.ID); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != string(data) {
		t.Fatal("restoration failed", e)
	}
}
func TestUpgradeIntegratedAdvisory(t *testing.T) {
	f := analyze("example.ps1", []byte("Invoke-Expression example"), "", nil)
	if f == nil || f.Evidence != "heuristic" || f.QuarantineEligible {
		t.Fatalf("%+v", f)
	}
}
func TestUpgradeProgressMonotonic(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 100; i++ {
		p := filepath.Join(dir, hex.EncodeToString([]byte{byte(i)}))
		if e := os.WriteFile(p, []byte("x"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	last := 0
	bad := false
	r, e := New().Scan(context.Background(), dir, func(n int, b int64) {
		if n < last || int64(n) != b {
			bad = true
		}
		last = n
	})
	if e != nil || bad || r.Files != 100 || last != 100 {
		t.Fatalf("%+v %v %d", r, e, last)
	}
}

func TestCompetitiveFastPath(t *testing.T){
    dir:=t.TempDir();p:=filepath.Join(dir,"example.txt");data:=[]byte("harmless content")
    if err:=os.WriteFile(p,data,0600);err!=nil{t.Fatal(err)}
    sc:=New();sum:=sha256.Sum256(data);sc.IOC[hex.EncodeToString(sum[:])]="test"
    hits,err:=sc.ExamineRegular(context.Background(),p,int64(len(data)))
    if err!=nil||len(hits)!=1||hits[0].SHA256!=hex.EncodeToString(sum[:]){t.Fatal(hits,err)}
    ctx,cancel:=context.WithCancel(context.Background());cancel()
    if _,err=sc.ExamineRegular(ctx,p,int64(len(data)));err==nil{t.Fatal("cancel not observed")}
}
