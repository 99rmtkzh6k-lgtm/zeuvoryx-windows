package main

import "sync"

// desktopProcessEvents models the two independent event streams documented by
// WebView2. It is deliberately independent of COM and does not own or kill
// processes. A single active generation admits at most one recovery decision.
// Until native subscriptions and teardown are proven, it is not wired to the UI.
type desktopProcessEvents struct {
 mu sync.Mutex
 id uint64
 active bool
 terminal bool
 scheduled bool
 claimed bool
 browserFailure bool
 browserExitedFailed bool
}

type desktopProcessEvent uint8
const (
 desktopProcessRendererExit desktopProcessEvent = iota+1
 desktopProcessBrowserFailure
 desktopProcessBrowserExitedFailed
 desktopProcessBrowserExitedNormal
 desktopProcessVoluntary
 desktopProcessFatal
)

func(c *desktopProcessEvents)begin(id uint64)bool{
 c.mu.Lock();defer c.mu.Unlock()
 if id==0||id<=c.id||c.active{return false}
 c.id=id;c.active=true;c.terminal=false;c.scheduled=false;c.claimed=false;c.browserFailure=false;c.browserExitedFailed=false
 return true
}

// observe returns true on a transition into readiness. claimRecovery is the
// one-shot admission boundary for queued callbacks. A normal
// environment exit is never a crash. Main-browser recovery waits for BOTH
// notifications, in either order, without using a PID as authority.
func(c *desktopProcessEvents)observe(id uint64,event desktopProcessEvent)bool{
 c.mu.Lock();defer c.mu.Unlock()
 if !c.active||id!=c.id||c.terminal||c.claimed{return false}
 wasReady:=c.readyLocked()
 switch event{
 case desktopProcessVoluntary,desktopProcessFatal:
  c.terminal=true
  return false
 case desktopProcessBrowserExitedNormal:
  return false
 case desktopProcessBrowserFailure:
  c.browserFailure=true
 case desktopProcessBrowserExitedFailed:
  c.browserExitedFailed=true
 case desktopProcessRendererExit:
  if !c.browserFailure&&!c.browserExitedFailed{c.scheduled=true}
  return !wasReady&&c.readyLocked()
 default:
  return false
 }
 if c.browserFailure&&c.browserExitedFailed{c.scheduled=true}
 return !wasReady&&c.readyLocked()
}

// Re-check on the STA immediately before acting on a queued recovery:
// a voluntary close may have arrived after the scheduling decision.
func(c *desktopProcessEvents)allowRecovery(id uint64)bool{
 c.mu.Lock();defer c.mu.Unlock()
 return c.active&&id==c.id&&c.readyLocked()
}
func(c *desktopProcessEvents)readyLocked()bool{
 return c.scheduled&&!c.claimed&&!c.terminal&&(!c.browserFailure&&!c.browserExitedFailed||c.browserFailure&&c.browserExitedFailed)
}
func(c *desktopProcessEvents)claimRecovery(id uint64)bool{
 c.mu.Lock();defer c.mu.Unlock()
 if !c.active||id!=c.id||!c.readyLocked(){return false};c.claimed=true;return true
}
func(c *desktopProcessEvents)retire(id uint64)bool{
 c.mu.Lock();defer c.mu.Unlock()
 if !c.active||id!=c.id{return false};c.active=false;return true
}
