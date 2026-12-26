package zeuscore

import (
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestRuntimeProbeRejectsRedirectAndUnauthorized(t *testing.T){
 token,err:=NewRuntimeToken();if err!=nil{t.Fatal(err)}
 for _,status:=range []int{301,302,307,401,403,500}{
 t.Run(http.StatusText(status),func(t *testing.T){
 target:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){t.Error("redirect followed");w.WriteHeader(200)}))
 defer target.Close()
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Location",target.URL);w.WriteHeader(status)}))
 defer server.Close()
 e:=RuntimeEndpoint{Port:uint16(server.Listener.Addr().(*net.TCPAddr).Port),Token:token}
 if err:=e.Probe(context.Background());err==nil{t.Fatal("non-success accepted")}
 })
 }
}
