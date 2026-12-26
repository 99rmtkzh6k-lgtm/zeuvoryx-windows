package zeuscore

import (
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestRuntimeBindingAuthenticatedRoundTrip(t *testing.T){
 token,err:=NewRuntimeToken();if err!=nil{t.Fatal(err)}
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"||r.URL.Path!="/v1/chat/completions"||r.Header.Get("Authorization")!="Bearer "+token{w.WriteHeader(403);return}
 w.Header().Set("Content-Type","application/json")
 _,_=w.Write([]byte(`{"model":"fixture","choices":[{"message":{"content":"fixture answer"}}]}`))
 }))
 defer server.Close()
 e:=RuntimeEndpoint{Port:uint16(server.Listener.Addr().(*net.TCPAddr).Port),Token:token}
 s:=RuntimeSelection{Model:"fixture",EnginePath:"fixture-engine",ModelPath:"fixture-model"}
 // Fixture-only checker, never a production identity attestation.
 infer,err:=BindVerifiedRuntime(s,e,func(context.Context,RuntimeSelection,RuntimeEndpoint)error{return nil})
 if err!=nil{t.Fatal(err)}
 answer,err:=infer(context.Background(),"fixture","test")
 if err!=nil||answer!="fixture answer"{t.Fatal(answer,err)}
}
