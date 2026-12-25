package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func awaitDefender(t *testing.T, d *defenderController) defenderState {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		s := d.status()
		if !s.Running {
			return s
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timeout")
	return defenderState{}
}
func TestDefenderOperationAllowlist(t *testing.T) {
	d := defenderController{ctx: context.Background(), run: func(context.Context, string) (map[string]any, error) {
		t.Error("unexpected execution")
		return nil, nil
	}}
	for _, name := range []string{"", "quick; anything", "remove-all", "disable"} {
		if d.start(name) == nil {
			t.Fatal(name)
		}
	}
}
func TestDefenderDispatchAndConcurrency(t *testing.T) {
	release := make(chan struct{})
	d := defenderController{ctx: context.Background(), run: func(_ context.Context, s string) (map[string]any, error) {
		if !strings.Contains(s, "Start-MpScan -ScanType QuickScan") {
			t.Error(s)
		}
		<-release
		return map[string]any{"message": "done"}, nil
	}}
	if e := d.start("quick"); e != nil {
		t.Fatal(e)
	}
	if e := d.start("full"); e == nil {
		t.Fatal("concurrent operation accepted")
	}
	close(release)
	r := awaitDefender(t, &d)
	if r.Error != "" || r.Result["message"] != "done" {
		t.Fatal(r)
	}
}
func TestDefenderScanEvidenceContract(t *testing.T) {
 for _, name := range []string{"quick", "full"} {
  script := defenderOperations[name].script
  for _, expected := range []string{"requestState='accepted'", "scanState='unconfirmed'", "Get-WinEvent", "Id=1000,1001,1002", "scanId", "observed_completed", "observed_cancelled", "ambiguous", "threatCount=$null", "vínculo exclusivo"} {
   if !strings.Contains(script, expected) { t.Fatalf("%s: missing %s", name, expected) }
  }
  if strings.Contains(script, "Comando de varredura rápida concluído") || strings.Contains(script, "Comando de varredura completa concluído") { t.Fatal("unverified completion") }
 }
}
func TestDefenderErrorsAreNotSuccess(t *testing.T) {
	d := defenderController{ctx: context.Background(), run: func(context.Context, string) (map[string]any, error) { return nil, errors.New("access denied") }}
	if e := d.start("update"); e != nil {
		t.Fatal(e)
	}
	r := awaitDefender(t, &d)
	if r.Error != "access denied" || r.Result != nil {
		t.Fatal(r)
	}
}
func TestDefenderClosedContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d := defenderController{ctx: ctx, run: func(context.Context, string) (map[string]any, error) {
		t.Error("executed after close")
		return nil, nil
	}}
	if d.start("history") == nil {
		t.Fatal("closed controller accepted request")
	}
}