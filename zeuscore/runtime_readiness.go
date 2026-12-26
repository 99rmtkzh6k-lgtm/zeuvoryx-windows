package zeuscore

import (
 "context"
 "time"
)

// WaitRuntimeReady bounds startup polling. Readiness is not attestation.
func WaitRuntimeReady(ctx context.Context,e RuntimeEndpoint,limit time.Duration)error{
 if !e.valid()||limit<=0||limit>30*time.Second{return ErrRuntimeEndpoint}
 ctx,cancel:=context.WithTimeout(ctx,limit);defer cancel()
 ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
 for{
 if err:=ctx.Err();err!=nil{return err}
 if err:=e.Probe(ctx);err==nil{return nil}
 select{case <-ctx.Done():return ctx.Err();case <-ticker.C:}
 }
}
