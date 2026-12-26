package zeuscore

import (
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestRuntimeEndpointProbe(t *testing.T){
 token,err:=NewRuntimeToken();if err!=nil{t.Fatal(err)}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.URL.Path!="/v1/models"||r.Header.Get("Authorization")!="Bearer "+token{w.WriteHeader(401);return}
 w.WriteHeader(200)
 }))
 defer server.Close()
 port:=uint16(server.Listener.Addr().(*net.TCPAddr).Port)
 e:=RuntimeEndpoint{Port:port,Token:token}
 if err:=e.Probe(context.Background());err!=nil{t.Fatal(err)}
 if _,err:=e.Inference();err!=nil{t.Fatal(err)}
 e.Token="invalid"
 if err:=e.Probe(context.Background());err==nil{t.Fatal("invalid capability accepted")}
 if _,err:=e.Inference();err==nil{t.Fatal("invalid inference capability accepted")}
}
