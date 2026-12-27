package main

import "testing"

func TestPA2BrowserEventsEitherOrder(t *testing.T){
 for _,order:=range [][2]desktopProcessEvent{{desktopProcessBrowserFailure,desktopProcessBrowserExitedFailed},{desktopProcessBrowserExitedFailed,desktopProcessBrowserFailure}}{
  var c desktopProcessEvents
  if !c.begin(1){t.Fatal("generation rejected")}
  if c.observe(1,order[0])||c.allowRecovery(1){t.Fatal("recovery scheduled before corroboration")}
  if !c.observe(1,order[1])||!c.allowRecovery(1){t.Fatal("recovery not scheduled")}
  if c.observe(1,order[1])||c.observe(1,order[0]){t.Fatal("duplicate scheduled")}
  if !c.retire(1)||!c.begin(2){t.Fatal("generation transition")}
  if c.observe(1,order[0])||c.observe(1,order[1])||c.allowRecovery(2){t.Fatal("stale callback accepted")}
 }
}
func TestPA2BrowserNormalExitAndCloseRace(t *testing.T){
 var c desktopProcessEvents
 c.begin(1)
 if c.observe(1,desktopProcessBrowserExitedNormal)||c.allowRecovery(1){t.Fatal("normal exit classified as crash")}
 if !c.observe(1,desktopProcessRendererExit){t.Fatal("renderer not classified")}
 if c.observe(1,desktopProcessVoluntary)||c.allowRecovery(1){t.Fatal("close did not override queued recovery")}
 if c.observe(1,desktopProcessBrowserFailure)||c.observe(1,desktopProcessBrowserExitedFailed){t.Fatal("terminal event overwritten")}
}
func TestPA2RendererFollowedByBrowserFailure(t *testing.T){
 var c desktopProcessEvents;c.begin(1)
 if !c.observe(1,desktopProcessRendererExit)||!c.allowRecovery(1){t.Fatal("renderer recovery absent")}
 if c.observe(1,desktopProcessBrowserFailure)||c.allowRecovery(1){t.Fatal("browser transition not held")}
 if !c.observe(1,desktopProcessBrowserExitedFailed)||!c.allowRecovery(1){t.Fatal("recovery not re-admitted")}
 if !c.claimRecovery(1)||c.claimRecovery(1){t.Fatal("recovery claim not one-shot")}
}
