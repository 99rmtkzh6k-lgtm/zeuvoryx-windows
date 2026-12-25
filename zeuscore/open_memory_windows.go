//go:build windows

package zeuscore

import (
 "context"
 "database/sql"
 "os"
 "path/filepath"
 "sync"

 _ "modernc.org/sqlite"
)

type LocalMemory struct {
 mu sync.Mutex
 db *sql.DB
 store GuardedStore
}

func OpenLocalMemory(ctx context.Context,preferred uint64)(*LocalMemory,error){
 root:=os.Getenv("LOCALAPPDATA")
 if root==""||!filepath.IsAbs(root){return nil,ErrKnowledgeUnavailable}
 dir:=filepath.Join(root,"ZEUVORYX","Assistant","Knowledge")
 if err:=os.MkdirAll(dir,0700);err!=nil{return nil,err}
 path:=filepath.Join(dir,"knowledge-v1.db")
 db,err:=sql.Open("sqlite",path);if err!=nil{return nil,err}
 db.SetMaxOpenConns(1)
 s:=SQLStore{DB:db}
 if err=s.Init(ctx);err!=nil{db.Close();return nil,err}
 return &LocalMemory{db:db,store:GuardedStore{Store:s,State:func(ctx context.Context)(StorageState,error){return WindowsStorageState(ctx,path,preferred)}}},nil
}

func(m *LocalMemory) Lookup(ctx context.Context,q,l string)(Knowledge,bool,error){
 m.mu.Lock();defer m.mu.Unlock()
 return m.store.Lookup(ctx,q,l)
}
func(m *LocalMemory) Save(ctx context.Context,k Knowledge)error{
 m.mu.Lock();defer m.mu.Unlock()
 return m.store.Save(ctx,k)
}
func(m *LocalMemory) Close()error{
 m.mu.Lock();defer m.mu.Unlock()
 return m.db.Close()
}

// Compact performs optional maintenance only when the caller confirms scanner inactivity.
func(m *LocalMemory) Compact(ctx context.Context,scanActive bool)error{
 m.mu.Lock();defer m.mu.Unlock()
 if scanActive{return ErrBusy}
 state,err:=m.store.State(ctx);if err!=nil{return err}
 if !state.Known||state.FreeBytes<256*MiB||state.KnowledgeBytes>(state.FreeBytes-256*MiB)/3{return ErrStoragePressure}
 return (SQLStore{DB:m.db}).Compact(ctx)
}
