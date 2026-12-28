package scopeprogress

import "testing"

func TestReadyAtDeadline(t *testing.T) {
	ch := make(chan int,1)
	for i:=0;i<512;i++ {
		ch<-i
		if v,ok:=AwaitResult(ch,0);!ok || v!=i { t.Fatal("ready result discarded") }
	}
	if _,ok:=AwaitResult(ch,0);ok { t.Fatal("empty") }
	close(ch)
	if _,ok:=AwaitResult(ch,0);ok { t.Fatal("closed") }
}
