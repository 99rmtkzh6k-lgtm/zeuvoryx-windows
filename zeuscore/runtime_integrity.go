package zeuscore

import (
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "errors"
 "io"
 "os"
 "path/filepath"
)

var ErrRuntimeIntegrity = errors.New("runtime integrity verification failed")

// VerifyRuntimeFile verifies an explicitly selected regular file against a
// trusted digest. It does not establish publisher trust or authorize execution.
func VerifyRuntimeFile(ctx context.Context,path,digest string,maxBytes int64) error {
 if err:=ctx.Err();err!=nil{return err}
 expected,err:=hex.DecodeString(digest)
 if err!=nil||len(expected)!=sha256.Size||maxBytes<=0||!filepath.IsAbs(path){return ErrRuntimeIntegrity}
 info,err:=os.Lstat(path)
 if err!=nil||!info.Mode().IsRegular()||info.Size()<=0||info.Size()>maxBytes{return ErrRuntimeIntegrity}
 f,err:=os.Open(path)
 if err!=nil{return ErrRuntimeIntegrity}
 defer f.Close()
 opened,err:=f.Stat()
 if err!=nil||!os.SameFile(info,opened)||opened.Size()!=info.Size(){return ErrRuntimeIntegrity}
 h:=sha256.New()
 buf:=make([]byte,128*1024)
 var total int64
 for {
  if err:=ctx.Err();err!=nil{return err}
  n,e:=f.Read(buf)
  if int64(n)>maxBytes-total{return ErrRuntimeIntegrity}
  total+=int64(n)
  if n>0{_,_=h.Write(buf[:n])}
  if e==io.EOF{break}
  if e!=nil{return ErrRuntimeIntegrity}
 }
 if err:=ctx.Err();err!=nil{return err}
 after,err:=f.Stat()
 if err!=nil||total!=info.Size()||after.Size()!=info.Size()||!after.ModTime().Equal(info.ModTime())||subtle.ConstantTimeCompare(h.Sum(nil),expected)!=1{return ErrRuntimeIntegrity}
 return nil
}
