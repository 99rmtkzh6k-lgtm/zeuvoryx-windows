package scopeprogress

import (
 "context"
 "testing"
 "time"
)

func TestLabAuxiliaryCancel(t *testing.T) {
 ctx,cancel:=context.WithCancel(context.Background())
 cancel()
 ch:=make(chan int,1)
 start:=time.Now()
 if _,ok:=AwaitResultContext(ctx,ch,5*time.Second);ok||time.Since(start)>time.Second {t.Fatal("cancel missed")}
 ch<-42
 if v,ok:=AwaitResultContext(ctx,ch,time.Second);!ok||v!=42 {t.Fatal("ready evidence lost")}
 close(ch)
 if _,ok:=AwaitResultContext(ctx,ch,time.Second);ok {t.Fatal("closed channel reported success")}
}
