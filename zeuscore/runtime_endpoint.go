package zeuscore

import (
 "context"
 "encoding/hex"
 "errors"
 "fmt"
 "net/http"
 "time"
)

var ErrRuntimeEndpoint=errors.New("runtime endpoint unavailable")

// RuntimeEndpoint describes a loopback session, not proof of server identity.
type RuntimeEndpoint struct{ Port uint16; Token string }
func(e RuntimeEndpoint) valid()bool{
 b,err:=hex.DecodeString(e.Token)
 return e.Port!=0&&err==nil&&len(b)==32
}
func(e RuntimeEndpoint) Inference()(Infer,error){
 if !e.valid(){return nil,ErrRuntimeEndpoint}
 return LocalInference(e.Port,e.Token),nil
}
// Probe checks authenticated readiness without following redirects or proxies.
// The caller must independently establish ownership of the listening process.
func(e RuntimeEndpoint) Probe(ctx context.Context)error{
 if !e.valid(){return ErrRuntimeEndpoint}
 client:=&http.Client{Timeout:2*time.Second,Transport:&http.Transport{Proxy:nil,DisableKeepAlives:true},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,fmt.Sprintf("http://127.0.0.1:%d/v1/models",e.Port),nil)
 if err!=nil{return err}
 req.Header.Set("Authorization","Bearer "+e.Token)
 res,err:=client.Do(req);if err!=nil{return err}
 defer res.Body.Close()
 if res.StatusCode!=http.StatusOK{return ErrRuntimeEndpoint}
 return nil
}
