package engine

import (
 "context"
 "errors"
 "io/fs"
 "runtime"
 "syscall"
 "time"
 "github.com/zeuvoryx/zeuvoryx/scanretry"
)

// Contain recoverable Go panics in the current file only. Never treat it as clean.
var errAnalyzerPanic = errors.New("falha interna recuperavel durante a analise de arquivo")

func safeScanRead(read func()([]Finding,error))(hits []Finding,err error){
 defer func(){if recover()!=nil{hits=nil;err=errAnalyzerPanic}}()
 return read()
}
func ScanErrorCategory(err error) string {
 if err==nil {return "none"}
 if errors.Is(err,errAnalyzerPanic){return "analyzer_panic"}
 if errors.Is(err,context.Canceled)||errors.Is(err,context.DeadlineExceeded){return "cancelled"}
 if errors.Is(err,fs.ErrPermission){return "access_denied"}
 if errors.Is(err,fs.ErrNotExist){return "not_found"}
 if runtime.GOOS=="windows" {
  var code syscall.Errno
  if errors.As(err,&code) {
   switch code {
   case 5:return "access_denied"
   case 2,3:return "not_found"
   case 32:return "sharing_violation"
   case 33:return "lock_violation"
   }
  }
 }
 return "other"
}

// Caller owns the report lock. A repeated record for the same path and code is not duplicated.
func RecordSkipped(r *Report,path string,err error){
 skipped:=scanretry.WindowsSkipped(path,err);if skipped==nil{return}
 for _,old:=range r.SkippedDetails{if old.Path==skipped.Path&&old.CodigoWindows==skipped.CodigoWindows{return}}
 r.SkippedDetails=append(r.SkippedDetails,*skipped)
}

// Caller owns the report lock. Counts final errors; retries are not counted as new files.
func CountScanError(r *Report,err error) {
 if err==nil{return}
 if r.ErrorCategories==nil {r.ErrorCategories=make(map[string]int)}
 r.ErrorCategories[ScanErrorCategory(err)]++
}

func retryScanRead(ctx context.Context,read func()([]Finding,error))([]Finding,error) {
 if e:=ctx.Err();e!=nil{return nil,e}
 hits,err:=read()
 // A live Windows desktop can hold temporary files longer than 25 ms.
 // At most two delayed retries, only for native sharing/lock conflicts.
 for _,delay:=range []time.Duration{50*time.Millisecond,150*time.Millisecond}{
  var skipped *scanretry.SkippedError
  if errors.As(err,&skipped){return hits,err}
  category:=ScanErrorCategory(err)
  if category!="sharing_violation"&&category!="lock_violation"{return hits,err}
  timer:=time.NewTimer(delay)
  select{case <-ctx.Done():timer.Stop();return nil,ctx.Err();case <-timer.C:}
  if e:=ctx.Err();e!=nil{return nil,e}
  hits,err=read()
 }
 return hits,err
}
