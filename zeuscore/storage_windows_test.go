//go:build windows

package zeuscore

import (
 "context"
 "os"
 "path/filepath"
 "testing"
)

func TestWindowsStorageState(t *testing.T){
 path:=filepath.Join(t.TempDir(),"knowledge.db")
 if err:=os.WriteFile(path,make([]byte,4096),0600);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(path+"-wal",make([]byte,1024),0600);err!=nil{t.Fatal(err)}
 s,err:=WindowsStorageState(context.Background(),path,50*MiB)
 if err!=nil{t.Fatal(err)}
 if !s.Known||s.FreeBytes==0||s.KnowledgeBytes!=5120||s.PreferredBytes!=50*MiB{t.Fatalf("unexpected storage: %+v",s)}
 t.Logf("physical fixture bytes=%d available volume bytes=%d",s.KnowledgeBytes,s.FreeBytes)
}
