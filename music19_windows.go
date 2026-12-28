//go:build windows

package main

import (
 "bytes"
 "crypto/sha256"
 _ "embed"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "syscall"
 "unsafe"

 "golang.org/x/sys/windows"
)

//go:embed lab/music19/gods-of-greece-hades-by-ende-dot-app.mp3
var music19Bytes []byte

//go:embed lab/music19/player.js
var music19JS string

const music19SHA = "2094fc0e3fce9da7b9300ab1447f4d1ef4a78115f7b26ee39478815683b47419"
const music19Size = 6330515
const music19ChunkSize = 96 * 1024

type music19Pref struct {
 Volume int `json:"volume"`
 Muted bool `json:"muted"`
}

type music19Store struct {
 mu sync.Mutex
 root string
}

func newMusic19Store() *music19Store {
 return &music19Store{root:os.Getenv("LOCALAPPDATA")}
}

var errMusic19Prefs = errors.New("Preferência de música local indisponível")

func (s *music19Store) path() (string,error) {
 if !filepath.IsAbs(s.root) {return "",errMusic19Prefs}
 dir:=filepath.Join(s.root,"ZEUVORYX")
 path:=filepath.Join(dir,"music19-v1.json")
 for _,p:=range []string{s.root,dir,path} {
  ptr,e:=windows.UTF16PtrFromString(p);if e!=nil{return "",errMusic19Prefs}
  attr,e:=windows.GetFileAttributes(ptr)
  if e!=nil {
   if errors.Is(e,windows.ERROR_FILE_NOT_FOUND)||errors.Is(e,windows.ERROR_PATH_NOT_FOUND){continue}
   return "",errMusic19Prefs
  }
  if attr&windows.FILE_ATTRIBUTE_REPARSE_POINT!=0 || (p==path)==(attr&windows.FILE_ATTRIBUTE_DIRECTORY!=0) {return "",errMusic19Prefs}
 }
 return path,nil
}

func (s *music19Store) load()(music19Pref,error){
 s.mu.Lock();defer s.mu.Unlock()
 p,e:=s.path();if e!=nil{return music19Pref{},e}
 f,e:=os.Open(p);if os.IsNotExist(e){return music19Pref{Volume:8},nil};if e!=nil{return music19Pref{},errMusic19Prefs};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,513));if e!=nil||len(b)>512{return music19Pref{},errMusic19Prefs}
 var raw struct {Volume *int `json:"volume"`; Muted *bool `json:"muted"`}
 d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
 var extra any
 if d.Decode(&raw)!=nil||d.Decode(&extra)!=io.EOF||raw.Volume==nil||raw.Muted==nil||*raw.Volume<0||*raw.Volume>100{return music19Pref{},errMusic19Prefs}
 return music19Pref{Volume:*raw.Volume,Muted:*raw.Muted},nil
}

func (s *music19Store) save(volume int,muted bool)(music19Pref,error){
 s.mu.Lock();defer s.mu.Unlock()
 if volume<0||volume>100{return music19Pref{},errMusic19Prefs}
 p,e:=s.path();if e!=nil{return music19Pref{},e}
 if e=os.MkdirAll(filepath.Dir(p),0700);e!=nil{return music19Pref{},errMusic19Prefs}
 if _,e=s.path();e!=nil{return music19Pref{},e}
 pref:=music19Pref{Volume:volume,Muted:muted}
 f,e:=os.CreateTemp(filepath.Dir(p),"music19-*.tmp");if e!=nil{return music19Pref{},errMusic19Prefs}
 tmp:=f.Name();defer os.Remove(tmp)
 e=json.NewEncoder(f).Encode(pref);if e==nil{e=f.Sync()};closeErr:=f.Close();if e==nil{e=closeErr}
 if e!=nil{return music19Pref{},errMusic19Prefs}
 if _,e=s.path();e!=nil{return music19Pref{},e}
 from,e:=windows.UTF16PtrFromString(tmp);if e!=nil{return music19Pref{},e};to,e:=windows.UTF16PtrFromString(p);if e!=nil{return music19Pref{},e}
 if e=windows.MoveFileEx(from,to,windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH);e!=nil{return music19Pref{},errMusic19Prefs}
 return pref,nil
}

var music19CheckOnce sync.Once
var music19Valid bool

func music19Info()(map[string]int,error){
 music19CheckOnce.Do(func(){sum:=sha256.Sum256(music19Bytes);music19Valid=len(music19Bytes)==music19Size&&hex.EncodeToString(sum[:])==music19SHA})
 if !music19Valid{return nil,errors.New("Trilha não autenticada")}
 return map[string]int{"bytes":music19Size,"chunkSize":music19ChunkSize},nil
}
func music19Chunk(index int)(string,error){
 if _,e:=music19Info();e!=nil{return "",e}
 if index<0||index>=(len(music19Bytes)+music19ChunkSize-1)/music19ChunkSize{return "",errors.New("Invalid music chunk")}
 start:=index*music19ChunkSize;end:=start+music19ChunkSize;if end>len(music19Bytes){end=len(music19Bytes)}
 return base64.StdEncoding.EncodeToString(music19Bytes[start:end]),nil
}

// Only the two approved credit links are accepted; no renderer-supplied URL.
func music19OpenCredit(kind string)(bool,error){
 target:=""
 switch kind {case "source":target="https://ende.app/en/song/13746-gods-of-greece-hades";case "license":target="https://creativecommons.org/licenses/by/4.0/";default:return false,errors.New("Invalid music credit")}
 verb,_:=syscall.UTF16PtrFromString("open");url,_:=syscall.UTF16PtrFromString(target)
 shell:=syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
 r,_,_:=shell.Call(0,uintptr(unsafe.Pointer(verb)),uintptr(unsafe.Pointer(url)),0,0,1)
 if r<=32{return false,errors.New("Não foi possível abrir o link")}
 return true,nil
}

func registerMusic19(bind func(string,any)bool, s *music19Store)bool{
 return bind("zvxMusic19Load",s.load)&&bind("zvxMusic19Save",s.save)&&bind("zvxMusic19Info",music19Info)&&bind("zvxMusic19Chunk",music19Chunk)&&bind("zvxMusic19Credit",music19OpenCredit)
}

func music19Attach(html string)string{
 // Keep NavigateToString small; the MP3 is transferred in bounded native RPCs.
 // Retain any existing media policy and append only the required local sources.
 const csp="media-src "
 if i:=strings.Index(html,csp);i>=0{
  start:=i+len(csp);end:=strings.IndexAny(html[start:],";\"")
  if end>=0 {
   end+=start
   if !strings.Contains(html[start:end],"blob:"){html=html[:end]+" blob:"+html[end:]}
  }
 }else{
  html=strings.Replace(html,"img-src data:;","img-src data:; media-src data: blob:;",1)
 }
 i:=strings.LastIndex(html,"</body>");if i<0{return html};return html[:i]+"<script>"+music19JS+"</script>"+html[i:]
}
