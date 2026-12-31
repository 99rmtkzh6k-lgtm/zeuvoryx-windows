//go:build windows

package main
import("archive/zip";"net/http/httptest";"strings";"context";"crypto/sha256";"encoding/hex";"os";"path/filepath";"testing";"syscall";"time";"encoding/json";"github.com/zeuvoryx/zeuvoryx/audit";"github.com/zeuvoryx/zeuvoryx/engine")
func Test306ControlledRoots(t *testing.T){
 root:=t.TempDir();q:=filepath.Join(root,"quarantine");if e:=os.Mkdir(q,0700);e!=nil{t.Fatal(e)}
 payload:=make([]byte,2<<20);for i:=range payload{payload[i]=byte(i%251)}
 sum:=sha256.Sum256(payload)
 for _,name:=range []string{"large.bin","other.bin","quarantine/excluded.bin"}{if e:=os.WriteFile(filepath.Join(root,name),payload,0600);e!=nil{t.Fatal(e)}}
 f,e:=os.Create(filepath.Join(root,"fixture.zip"));if e!=nil{t.Fatal(e)};z:=zip.NewWriter(f);entry,e:=z.Create("ordinary.txt");if e!=nil{t.Fatal(e)};if _,e=entry.Write([]byte("harmless fixture"));e!=nil{t.Fatal(e)};if e=z.Close();e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 sc:=engine.New();sc.IOC[hex.EncodeToString(sum[:])]="synthetic fixture";st:=&State{scanner:sc,quarantine:&engine.Quarantine{Dir:q}}
 r:=st.scanRoots(context.Background(),[]string{root},"",nil)
 if r.Cancelled||r.Files!=3||len(r.Findings)!=2||r.Skipped!=0{t.Fatalf("unexpected root coverage: files=%d hits=%d skipped=%d cancelled=%v",r.Files,len(r.Findings),r.Skipped,r.Cancelled)}
 for _,hit:=range r.Findings{if hit.SHA256!=hex.EncodeToString(sum[:]){t.Fatal("hash changed")}}
}

func TestP0WindowsLockedFileContinuesAndPersists(t *testing.T){
 root:=t.TempDir()
 locked:=filepath.Join(root,"locked.tmp")
 if err:=os.WriteFile(locked,[]byte("benign locked fixture"),0600);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(filepath.Join(root,"readable.txt"),[]byte("benign readable fixture"),0600);err!=nil{t.Fatal(err)}
 name,err:=syscall.UTF16PtrFromString(locked);if err!=nil{t.Fatal(err)}
 h,err:=syscall.CreateFile(name,syscall.GENERIC_READ,0,nil,syscall.OPEN_EXISTING,syscall.FILE_ATTRIBUTE_NORMAL,0);if err!=nil{t.Fatal(err)}
 defer syscall.CloseHandle(h)
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 sc:=engine.New()
 for i:=0;i<2;i++{
  r,e:=sc.Scan(ctx,root,nil);r.Summarize()
  if e!=nil||r.Cancelled||!r.Partial||r.Files!=1||r.Skipped!=1||r.ErrorCount!=1||len(r.SkippedDetails)!=1||r.SkippedDetails[0].Path!=locked||r.SkippedDetails[0].CodigoWindows!=32{t.Fatalf("scan %d: files=%d skipped=%d errors=%d details=%+v err=%v",i,r.Files,r.Skipped,r.ErrorCount,r.SkippedDetails,e)}
  store,e:=audit.Open(t.TempDir());if e!=nil{t.Fatal(e)}
  id,e:=audit.NewID();if e!=nil{t.Fatal(e)}
  if e=store.Finish(id,"custom",r,audit.Event{Files:r.Files,Skipped:r.Skipped,ErrorCount:r.ErrorCount,Partial:r.Partial});e!=nil{t.Fatal(e)}
  raw,e:=store.ReadReport(id);if e!=nil{t.Fatal(e)}
  var out engine.Report;if e=json.Unmarshal(raw,&out);e!=nil{t.Fatal(e)}
  if len(out.SkippedDetails)!=1||out.SkippedDetails[0].CodigoWindows!=32{t.Fatal(string(raw))}
  data,_:=json.Marshal(out.SkippedDetails);t.Logf("Windows actual exclusive handle persisted skipped_details=%s",data)
 }
 q:=filepath.Join(t.TempDir(),"quarantine")
 st:=&State{scanner:sc,quarantine:&engine.Quarantine{Dir:q}}
 r:=st.scanRoots(ctx,[]string{root},"",nil);r.Summarize()
 if r.Cancelled||r.Files!=1||r.Skipped!=1||r.ErrorCount!=1||len(r.SkippedDetails)!=1||r.SkippedDetails[0].CodigoWindows!=32{t.Fatalf("root scan coverage: %+v",r)}
}

func TestF001T01KnownEmptyAndUnavailable(t *testing.T) {
 root:=t.TempDir()
 if err:=os.WriteFile(filepath.Join(root,"plain.txt"),[]byte("benign fixture"),0600);err!=nil{t.Fatal(err)}
 r,e:=engine.New().Scan(context.Background(),root,nil)
 if e!=nil||r.Files!=1||r.ErrorCount!=0||r.Findings==nil||len(r.Findings)!=0{t.Fatalf("native=%+v err=%v",r,e)}
 raw,e:=json.Marshal(r);if e!=nil||!strings.Contains(string(raw),`"findings":[]`){t.Fatalf("json=%s err=%v",raw,e)}
 r,e=engine.New().Scan(context.Background(),filepath.Join(root,"missing"),nil)
 if e==nil||r.Findings==nil{t.Fatalf("missing path should return an error, not a clean verdict: %+v %v",r,e)}
}
func TestF001T02OverlapDimensions(t *testing.T) { TestP0WindowsLockedFileContinuesAndPersists(t) }
func TestF001T03ConsistentNonregularPolicy(t *testing.T) {
 root:=t.TempDir()
 real:=filepath.Join(root,"real.txt")
 if err:=os.WriteFile(real,[]byte("fixture"),0600);err!=nil{t.Fatal(err)}
 if err:=os.Symlink(real,filepath.Join(root,"link.txt"));err!=nil{t.Fatalf("fixture requires Symlink privilege: %v",err)}
 a,e:=engine.New().Scan(context.Background(),root,nil);if e!=nil{t.Fatal(e)}
 st:=&State{scanner:engine.New(),quarantine:&engine.Quarantine{Dir:filepath.Join(t.TempDir(),"q")}}
 b:=st.scanRoots(context.Background(),[]string{root},"",nil)
 if a.Files!=1||b.Files!=1||a.Skipped!=1||b.Skipped!=1||a.ErrorCount!=0||b.ErrorCount!=0{t.Fatalf("custom=%+v roots=%+v",a,b)}
}
func TestF001T04SnapshotEmptyAndFull(t *testing.T) {
 s:=&State{running:true,report:engine.Report{ScanID:"fixture",Started:time.Now()}}
 s.publishLive(engine.Report{ScanID:"fixture",Files:1,Bytes:2,Skipped:1,ErrorCount:1,Errors:[]string{"denied"}})
 view,n:=s.reportSnapshotLocked(true);full,ok:=s.snapshotForExport()
 if !ok||n!=0||view.Findings==nil||full.Findings==nil||!full.Partial||full.ErrorCount!=1||full.Skipped!=1{t.Fatalf("view=%+v full=%+v",view,full)}
 s.publishLive(engine.Report{ScanID:"fixture",Files:1,Bytes:2})
 if s.report.ErrorCount!=1||s.report.Skipped!=1{t.Fatal("regressive sample accepted")}
}
func TestF001T05HTTPExportCanonical(t *testing.T){
 s:=&State{token:"fixture"}
 w:=httptest.NewRecorder();s.serve(w,httptest.NewRequest("GET","/api/export?token=fixture",nil))
 if w.Code!=409{t.Fatalf("unstarted export status %d",w.Code)}
 s.running=true;s.report=engine.Report{ScanID:"fixture",Started:time.Now()}
 for i:=0;i<501;i++{s.report.Findings=append(s.report.Findings,engine.Finding{Path:"fixture"})}
 w=httptest.NewRecorder();s.serve(w,httptest.NewRequest("GET","/api/export?token=fixture",nil))
 var r engine.Report
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&r)!=nil||len(r.Findings)!=501||!r.InProgress{t.Fatalf("export status=%d findings=%d",w.Code,len(r.Findings))}
 w=httptest.NewRecorder();s.serve(w,httptest.NewRequest("GET","/api/status?token=fixture",nil))
 var st struct{Report engine.Report;FindingTotal int `json:"finding_total"`}
 if json.Unmarshal(w.Body.Bytes(),&st)!=nil||st.FindingTotal!=501||len(st.Report.Findings)!=500{t.Fatal("status lost full count")}
}
