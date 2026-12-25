package engine

import (
 "context"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestLAB327SingleFileProgress(t *testing.T) {
 path := filepath.Join(t.TempDir(), "sample.txt")
 data := []byte("ordinary regression fixture")
 if err := os.WriteFile(path, data, 0600); err != nil { t.Fatal(err) }
 calls := 0
 r, err := New().Scan(context.Background(), path, func(files int, bytes int64) {
  calls++
  if files != 1 || bytes != int64(len(data)) { t.Errorf("progress: %d %d", files, bytes) }
 })
 if err != nil || calls != 1 || r.Files != 1 || r.Cancelled || r.ErrorCount != 0 {
  t.Fatalf("report=%+v calls=%d err=%v", r, calls, err)
 }
}

func TestLAB327CustomCancellation(t *testing.T) {
 root := t.TempDir()
 for i := byte('a'); i <= 'z'; i++ {
  if err := os.WriteFile(filepath.Join(root, string(i)+".txt"), []byte("ordinary fixture"), 0600); err != nil { t.Fatal(err) }
 }
 ctx, cancel := context.WithCancel(context.Background())
 defer cancel()
 var cancelledAt time.Time
 r, err := New().Scan(ctx, root, func(files int, bytes int64) {
  if cancelledAt.IsZero() { cancelledAt = time.Now(); cancel() }
 })
 if err != nil || !r.Cancelled || r.ErrorCount != 0 || cancelledAt.IsZero() {
  t.Fatalf("report=%+v err=%v", r, err)
 }
 if elapsed := time.Since(cancelledAt); elapsed > 2*time.Second { t.Fatalf("cancel took %v", elapsed) }
}

func TestLAB327ExpiredDeadline(t *testing.T) {
 ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
 defer cancel()
 r, err := New().Scan(ctx, t.TempDir(), nil)
 if err != nil || !r.Cancelled || r.ErrorCount != 0 || r.Files != 0 { t.Fatalf("report=%+v err=%v", r, err) }
}
