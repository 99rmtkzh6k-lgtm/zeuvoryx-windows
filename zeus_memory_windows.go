//go:build windows

package main

import (
 "context"
 "sync"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// Open only on an admitted asynchronous lookup, never on the STA.
// The owner must close the bridge before closing this store.
type zeusLazyMemory struct {
 mu sync.Mutex
 memory *zeuscore.LocalMemory
 closed bool
}

func (m *zeusLazyMemory) Lookup(ctx context.Context,q,l string)(zeuscore.Knowledge,bool,error){
 m.mu.Lock()
 defer m.mu.Unlock()
 if err:=ctx.Err();err!=nil{return zeuscore.Knowledge{},false,err}
 if m.closed{return zeuscore.Knowledge{},false,zeuscore.ErrKnowledgeUnavailable}
 if m.memory==nil {
  db,err:=zeuscore.OpenLocalMemory(ctx,0)
  if err!=nil{return zeuscore.Knowledge{},false,err}
  m.memory=db
 }
 if err:=ctx.Err();err!=nil{return zeuscore.Knowledge{},false,err}
 return m.memory.Lookup(ctx,q,l)
}

// This adapter is deliberately read-only until verified research is integrated.
func (m *zeusLazyMemory) Save(context.Context,zeuscore.Knowledge)error{
 return zeuscore.ErrKnowledgeUnavailable
}

func (m *zeusLazyMemory) Close()error{
 m.mu.Lock()
 defer m.mu.Unlock()
 m.closed=true
 if m.memory==nil{return nil}
 db:=m.memory
 m.memory=nil
 return db.Close()
}
