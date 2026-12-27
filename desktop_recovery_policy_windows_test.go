//go:build windows && amd64
package main
import("testing";"time")
func TestPA23FailurePolicyAllKinds(t *testing.T){
 now:=time.Now();var p desktopFailurePolicy
 if e,yes:=p.process(0,now);e!=desktopProcessBrowserFailure||!yes{t.Fatal(e,yes)}
 if e,yes:=p.process(1,now);e!=desktopProcessRendererExit||!yes{t.Fatal(e,yes)}
 for _,k:=range []int32{3,4,5,6,7,8,9,10,-1}{if e,yes:=p.process(k,now);e!=0||yes{t.Fatal(k,e,yes)}}
 if _,yes:=p.process(2,now);yes{t.Fatal("first unresponsive triggered")}
 if _,yes:=p.process(2,now.Add(15*time.Second));yes{t.Fatal("premature")}
 p.heartbeat()
 if _,yes:=p.process(2,now.Add(31*time.Second));yes{t.Fatal("heartbeat did not reset")}
 if e,yes:=p.process(2,now.Add(61*time.Second));e!=desktopProcessRendererExit||!yes{t.Fatal(e,yes)}
}
func TestPA23BudgetStableReset(t *testing.T){
 var b desktopRecoveryBudget;now:=time.Now()
 for _,d:=range []time.Duration{time.Second,2*time.Second,4*time.Second}{if got,ok:=b.reserve();!ok||got!=d{t.Fatal(got,ok)}}
 b.heartbeat(now);b.heartbeat(now.Add(5*time.Minute))
 if _,ok:=b.reserve();ok{t.Fatal("gap reset budget")}
 for i:=1;i<=150;i++{b.heartbeat(now.Add(5*time.Minute+time.Duration(i)*2*time.Second))}
 if got,ok:=b.reserve();!ok||got!=time.Second{t.Fatal("stable budget not reset",got,ok)}
 b.fault()
}

func TestPA23ClaimedRendererLaterBrowser(t *testing.T){
 var c desktopProcessEvents
 c.begin(1)
 if !c.observe(1,desktopProcessRendererExit)||!c.claimRecovery(1)||!c.claimedReady(1){t.Fatal("renderer claim")}
 c.observe(1,desktopProcessBrowserFailure)
 if c.claimedReady(1){t.Fatal("recreation while browser exit pending")}
 c.observe(1,desktopProcessBrowserExitedFailed)
 if !c.claimedReady(1)||c.claimRecovery(1){t.Fatal("pair or duplicate claim")}
 c.observe(1,desktopProcessVoluntary)
 if c.claimedReady(1){t.Fatal("close ignored during wait")}
}
