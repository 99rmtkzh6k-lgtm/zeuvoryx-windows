package zeuscore

import (
 "context"
 "errors"
)

var ErrStoragePressure=errors.New("knowledge storage growth temporarily unavailable")

// GuardedStore preserves read access regardless of disk pressure.
// State must measure actual disk capacity and database footprint.
type GuardedStore struct {
 Store KnowledgeStore
 State func(context.Context)(StorageState,error)
}

func(g GuardedStore) Lookup(ctx context.Context,q,l string)(Knowledge,bool,error){
 if g.Store==nil{return Knowledge{},false,ErrKnowledgeUnavailable}
 return g.Store.Lookup(ctx,q,l)
}

func(g GuardedStore) Save(ctx context.Context,k Knowledge)error{
 if g.Store==nil||g.State==nil{return ErrStoragePressure}
 state,err:=g.State(ctx);if err!=nil{return err}
 d:=KnowledgeStoragePolicy(state)
 if !d.AllowGrowth{return ErrStoragePressure}
 // Reserve a conservative allowance for row, index and transaction overhead.
 estimate:=uint64(len(k.Question)+len(k.Answer)+len(k.Source)+len(k.Language))*4+65536
 if state.FreeBytes<256*MiB+estimate||d.TargetBytes-state.KnowledgeBytes<estimate{return ErrStoragePressure}
 return g.Store.Save(ctx,k)
}
