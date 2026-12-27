//go:build windows && amd64

package main

import "time"

const desktopUnresponsiveWait=30*time.Second
const desktopBrowserPairTimeout=20*time.Second
const desktopStableRecovery=5*time.Minute
const desktopHeartbeatGap=10*time.Second

// State is owned by the STA; timestamps are taken from the monotonic clock.
type desktopFailurePolicy struct{
 unresponsiveSince time.Time
 unresponsiveCount int
 pairSince time.Time
 fatal bool
}
func(p *desktopFailurePolicy)heartbeat(){
 p.unresponsiveSince=time.Time{};p.unresponsiveCount=0
}
func(p *desktopFailurePolicy)process(kind int32,now time.Time)(desktopProcessEvent,bool){
 switch kind{
 case 0:
  if p.pairSince.IsZero(){p.pairSince=now}
  return desktopProcessBrowserFailure,true
 case 1:
  return desktopProcessRendererExit,true
 case 2:
  if p.unresponsiveSince.IsZero(){p.unresponsiveSince=now}
  p.unresponsiveCount++
  if p.unresponsiveCount>=2 && now.Sub(p.unresponsiveSince)>=desktopUnresponsiveWait{return desktopProcessRendererExit,true}
  return 0,false
 case 3,4,5,6,7,8,9:
  // Frame-only or auxiliary/runtime-managed failures: log, keep main UI.
  return 0,false
 default:
  // Unknown new kind or failed get_ProcessFailedKind: no authority to restart.
  return 0,false
 }
}
func(p *desktopFailurePolicy)browser(kind int32,now time.Time)(desktopProcessEvent,bool){
 switch kind{case 0:return desktopProcessBrowserExitedNormal,false
 case 1:if p.pairSince.IsZero(){p.pairSince=now};return desktopProcessBrowserExitedFailed,true
 default:return 0,false}
}
func(p *desktopFailurePolicy)pairTimedOut(now time.Time)bool{
 return !p.pairSince.IsZero()&&now.Sub(p.pairSince)>=desktopBrowserPairTimeout
}
func(b *desktopRecoveryBudget)fault(){b.mu.Lock();defer b.mu.Unlock();b.stableSince=time.Time{};b.lastHeartbeat=time.Time{}}
func(b *desktopRecoveryBudget)heartbeat(now time.Time){
 b.mu.Lock();defer b.mu.Unlock()
 if b.stableSince.IsZero()||b.lastHeartbeat.IsZero()||now.Sub(b.lastHeartbeat)>desktopHeartbeatGap{b.stableSince=now}
 b.lastHeartbeat=now
 if b.attempts>0&&now.Sub(b.stableSince)>=desktopStableRecovery{b.attempts=0;b.stableSince=now}
}
