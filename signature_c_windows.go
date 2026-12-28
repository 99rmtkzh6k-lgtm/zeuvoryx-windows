//go:build windows

package main

import (
 "crypto/sha256"
 _ "embed"
 "encoding/base64"
 "encoding/hex"
 "errors"
 "strings"
 "sync"
 "time"
)

// The approved source is embedded byte-for-byte, never recompressed.
//go:embed lab/signature-c/brasao.webp
var signatureArtwork []byte

//go:embed lab/signature-c/signature.js
var signatureScript string

//go:embed lab/signature-c/signature.css
var signatureCSS string

const signatureSHA = "aa51d43e6b1cffd4e1b192cc4aa8bc62c9a5c902b4fd1ff0dbc47839d35799e0"
const signatureSize = 493800
const signatureChunkSize = 96 * 1024 // multiple of 3: concatenated base64 is exact

var signatureCheck sync.Once
var signatureValid bool

func signatureValidBytes(data []byte) bool {
 sum:=sha256.Sum256(data)
 return len(data)==signatureSize&&hex.EncodeToString(sum[:])==signatureSHA
}
func signatureInfo() (map[string]int, error) {
 signatureCheck.Do(func() {signatureValid=signatureValidBytes(signatureArtwork)})
 if !signatureValid { return nil, errors.New("Arte de assinatura não autenticada") }
 return map[string]int{"bytes": signatureSize, "chunkSize": signatureChunkSize}, nil
}
func signatureChunk(index int) (string,error) {
 if _,err:=signatureInfo();err!=nil{return "",err}
 if index<0 || index >= (signatureSize+signatureChunkSize-1)/signatureChunkSize {return "",errors.New("Invalid signature chunk")}
 start:=index*signatureChunkSize
 end:=start+signatureChunkSize
 if end>signatureSize {end=signatureSize}
 return base64.StdEncoding.EncodeToString(signatureArtwork[start:end]),nil
}
func signatureLocalYear(now time.Time) int {return now.In(time.Local).Year()}

func registerSignature(bind func(string,any)bool, clock func()time.Time)bool {
 if clock==nil {clock=time.Now}
 return bind("zvxSignatureInfo",signatureInfo)&&
  bind("zvxSignatureChunk",signatureChunk)&&
  bind("zvxSignatureYear",func()int{return signatureLocalYear(clock())})
}

func signatureAttach(html string) string {
 // No data URI in NavigateToString: bounded native RPC uses the existing img-src data: policy.
 if strings.Count(html,"</head>")!=1||strings.Count(html,"</body>")!=1{return html}
 html=strings.Replace(html,"</head>","<style>"+signatureCSS+"</style></head>",1)
 return strings.Replace(html,"</body>","<script>"+signatureScript+"</script></body>",1)
}
