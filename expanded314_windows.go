package main
import("sync";"time";"github.com/zeuvoryx/zeuvoryx/signatureav")
type liveSignal314 struct{Sequence uint64;Finding signatureav.Finding;At time.Time}
var signal314 struct{sync.Mutex;seq uint64;last time.Time;recent []liveSignal314}
func publishSignature314(f signatureav.Finding){
 signal314.Lock()
 for _,old:=range signal314.recent{if old.Finding==f&&time.Since(old.At)<time.Minute{signal314.Unlock();return}}
 signal314.seq++;signal314.recent=append(signal314.recent,liveSignal314{signal314.seq,f,time.Now()})
 if len(signal314.recent)>100{signal314.recent=append([]liveSignal314(nil),signal314.recent[len(signal314.recent)-100:]...)}
 beep:=time.Since(signal314.last)>=2*time.Second;if beep{signal314.last=time.Now()}
 signal314.Unlock();if beep{z310Beep()}
}
func recentSignature314()[]liveSignal314{signal314.Lock();defer signal314.Unlock();return append([]liveSignal314(nil),signal314.recent...)}
// Called only at the start of the serialized scan, before the signature worker launches.
func resetSignature314(){signal314.Lock();defer signal314.Unlock();signal314.recent=nil}

func signatureRecentFindings314()[]signatureav.Finding{
 signal314.Lock();defer signal314.Unlock()
 result:=make([]signatureav.Finding,0,len(signal314.recent));for _,v:=range signal314.recent{result=append(result,v.Finding)};return result
}
