package zeuscore

import (
 "context"
 "net"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestRuntimeInferenceRejectsInvalidResponses(t *testing.T){
 token,err:=NewRuntimeToken();if err!=nil{t.Fatal(err)}
 for name,body:=range map[string]string{
 "wrong-model":`{"model":"wrong","choices":[{"message":{"content":"answer"}}]}`,
 "empty":`{"model":"fixture","choices":[{"message":{"content":""}}]}`,
 "malformed":"{",
 "oversize":strings.Repeat("x",131073),
 "multiple":`{"model":"fixture","choices":[{},{}]}`,
 }{
 t.Run(name,func(t *testing.T){
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){_,_=w.Write([]byte(body))}))
 defer server.Close()
 infer:=LocalInference(uint16(server.Listener.Addr().(*net.TCPAddr).Port),token)
 if _,err:=infer(context.Background(),"fixture","test");err==nil{t.Fatal("invalid response accepted")}
 })
 }
}
