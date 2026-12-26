package zeuscore

import (
 "context"
 "crypto/sha256"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

type supervisorFixture struct{
 endpoint RuntimeEndpoint
 closed *atomic.Int32
}
func(p *supervisorFixture)Endpoint()RuntimeEndpoint{return p.endpoint}
func(p *supervisorFixture)CheckIdentity(context.Context,RuntimeSelection,RuntimeEndpoint)error{return nil}
func(p *supervisorFixture)Close()error{p.closed.Add(1);return nil}

func supervisorManifest(t *testing.T)(RuntimeManifest,Resources,string){
 t.Helper()
 dir:=t.TempDir()
 makeComponent:=func(name,license string)RuntimeComponent{
 data:=[]byte(name)
 path:=filepath.Join(dir,name)
 if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
 return RuntimeComponent{Path:path,SHA256:fmt.Sprintf("%x",sha256.Sum256(data)),License:license}
 }
 r:=Resources{Known:true,Total:8*GiB,Available:4*GiB}
 model:=Select(r).Model
 return RuntimeManifest{Engine:makeComponent("engine","MIT"),Models:map[string]RuntimeComponent{model:makeComponent("model","Apache-2.0")}},r,model
}
func TestRuntimeSupervisorRoundTrip(t *testing.T){
 m,r,model:=supervisorManifest(t)
 var closed atomic.Int32
 var token string
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,req *http.Request){
 if req.Header.Get("Authorization")!="Bearer "+token{w.WriteHeader(403);return}
 if req.URL.Path=="/v1/models"{w.WriteHeader(200);return}
 fmt.Fprintf(w,`{"model":%q,"choices":[{"message":{"content":"fixture answer"}}]}`,model)
 }))
 defer server.Close()
 s:=NewRuntimeSupervisor(m,func(_ context.Context,_ RuntimeSelection,key string)(RuntimeProcess,error){
 token=key
 return &supervisorFixture{RuntimeEndpoint{uint16(server.Listener.Addr().(*net.TCPAddr).Port),key},&closed},nil
 })
 s.Update(r)
 answer,err:=s.Infer(context.Background(),model,"question")
 if err!=nil||answer!="fixture answer"||closed.Load()!=1{t.Fatal(answer,err,closed.Load())}
 s.Stop()
 if err:=s.Wait(context.Background());err!=nil{t.Fatal(err)}
 if _,err:=s.Infer(context.Background(),model,"question");err==nil{t.Fatal("closed supervisor admitted request")}
}
