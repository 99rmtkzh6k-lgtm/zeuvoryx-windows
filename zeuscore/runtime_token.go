package zeuscore

import (
 "crypto/rand"
 "encoding/hex"
)

// NewRuntimeToken creates an independent 256-bit session capability.
// The caller must keep it out of logs and untrusted process arguments.
func NewRuntimeToken()(string,error){
 var b [32]byte
 if _,err:=rand.Read(b[:]);err!=nil{return "",err}
 return hex.EncodeToString(b[:]),nil
}
