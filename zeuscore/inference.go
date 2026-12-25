package zeuscore

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "time"
)

// LocalInference connects to a separately provisioned, verified llama-server.
// It does not download, launch, or attest the server or its loaded model.
func LocalInference(port uint16, token string) Infer {
 client := &http.Client{
  Timeout: 30*time.Second,
  Transport: &http.Transport{Proxy:nil, DisableKeepAlives:true},
  CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
 }
 return func(ctx context.Context, model, question string) (string,error) {
  if port == 0 || token == "" { return "", ErrUnavailable }
  payload := map[string]any{
   "model":model, "stream":false, "max_tokens":256, "temperature":0.2,
   "messages":[]map[string]string{
    {"role":"system","content":"You are Zeus, a local assistant. Answer in the user's language. Do not invent computer status or claim to execute actions. State uncertainty."},
    {"role":"user","content":question},
   },
  }
  body, err := json.Marshal(payload)
  if err != nil { return "",err }
  req,err := http.NewRequestWithContext(ctx,http.MethodPost,fmt.Sprintf("http://127.0.0.1:%d/v1/chat/completions",port),bytes.NewReader(body))
  if err != nil { return "",err }
  req.Header.Set("Content-Type","application/json")
  req.Header.Set("Authorization","Bearer "+token)
  res,err := client.Do(req)
  if err != nil { return "",err }
  defer res.Body.Close()
  if res.StatusCode != http.StatusOK { return "",errors.New("local inference rejected") }
  data,err := io.ReadAll(io.LimitReader(res.Body, 131073))
  if err != nil || len(data)>131072 { return "",ErrUnavailable }
  var result struct {
   Model string
   Choices []struct { Message struct { Content string } }
  }
  if json.Unmarshal(data,&result)!=nil || result.Model!=model || len(result.Choices)!=1 { return "",ErrUnavailable }
  answer:=result.Choices[0].Message.Content
  if len(answer)==0 || len(answer)>32768 { return "",ErrUnavailable }
  return answer,nil
 }
}
