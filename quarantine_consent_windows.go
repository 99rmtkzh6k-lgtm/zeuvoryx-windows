//go:build windows

package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unsafe"
)

// The renderer may request a preview, consume its token, cancel, or poll.
// It cannot supply a consent answer. Only the real owned MessageBoxW below
// can authorize the destructive step. Native RPC provenance is a separate
// R03 gate; this is not evidence of the caller's document or frame.
const qConsentTTL = 60 * time.Second
const qConsentAuditLimit int64 = 1 << 20
const qConsentAction = "delete_quarantine_permanently"

type qConsentIdentity struct {
	root string
	id string
	ancestors []syscall.ByHandleFileInformation
	bin, meta syscall.ByHandleFileInformation
	metaHash, binHash [32]byte
}

type qConsentFiles struct {
	ancestors []syscall.Handle
	bin, meta *os.File
	identity qConsentIdentity
}

func (f *qConsentFiles) close() {
	if f.bin != nil { _ = f.bin.Close() }
	if f.meta != nil { _ = f.meta.Close() }
	pa2CloseAll(f.ancestors)
}

func qConsentID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id { return false }
	_, err := hex.DecodeString(id)
	return err == nil
}

func qConsentPath(path string) bool {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || len([]rune(path)) > 400 { return false }
	for _, c := range path {
		if unicode.IsControl(c) || unicode.In(c, unicode.Cf) { return false }
	}
	return true
}

func qConsentOrdinary(v syscall.ByHandleFileInformation) bool {
	return v.NumberOfLinks == 1 && v.FileAttributes&(syscall.FILE_ATTRIBUTE_DIRECTORY|pa2ReparseAttribute|1|2|4|0x4000) == 0 && pa2Size(v) >= 0
}

func qConsentSameFile(a,b syscall.ByHandleFileInformation) bool {
	return pa2SameID(a,b) && a.CreationTime == b.CreationTime && a.LastWriteTime == b.LastWriteTime &&
		a.FileAttributes == b.FileAttributes && a.NumberOfLinks == b.NumberOfLinks && pa2Size(a) == pa2Size(b)
}

func qConsentSame(a,b qConsentIdentity) bool {
	if a.root != b.root || a.id != b.id || len(a.ancestors) != len(b.ancestors) ||
		!qConsentSameFile(a.bin,b.bin) || !qConsentSameFile(a.meta,b.meta) || a.metaHash != b.metaHash || a.binHash != b.binHash { return false }
	for i,v := range a.ancestors {
		w := b.ancestors[i]
		if !pa2SameID(v,w) || v.CreationTime != w.CreationTime || v.FileAttributes != w.FileAttributes { return false }
	}
	return true
}

// Pin each ancestor and open both ordinary files by handle without sharing.
// The in-memory identity is independently reconciled again after the modal.
func qConsentOpen(root,id string, remove bool) (*qConsentFiles,error) {
	if !qConsentID(id) || !qConsentPath(root) { return nil,errors.New("invalid_quarantine_target") }
	hs,ri,err := pa2Pin(root)
	if err != nil { return nil,errors.New("quarantine_root_unavailable") }
	f := &qConsentFiles{ancestors:hs,identity:qConsentIdentity{root:root,id:id}}
	ok := false
	defer func(){ if !ok { f.close() } }()
	for _, h := range hs {
		var v syscall.ByHandleFileInformation
		if syscall.GetFileInformationByHandle(h,&v) != nil { return nil,errors.New("ancestor_identity_unavailable") }
		f.identity.ancestors = append(f.identity.ancestors,v)
	}
	access := uint32(syscall.GENERIC_READ|pa2ReadAttributes)
	if remove { access |= pa2Delete }
	open := func(ext string) (*os.File,syscall.ByHandleFileInformation,error) {
		path := filepath.Join(root,id+ext)
		h,v,e := pa2Open(path,access,0)
		if e != nil { return nil,v,errors.New("target_handle_unavailable") }
		if !qConsentOrdinary(v) || v.VolumeSerialNumber != ri.VolumeSerialNumber {
			_ = syscall.CloseHandle(h)
			return nil,v,errors.New("unsafe_target_attributes")
		}
		return os.NewFile(uintptr(h),path),v,nil
	}
	f.bin,f.identity.bin,err = open(".bin")
	if err != nil { return nil,err }
	f.meta,f.identity.meta,err = open(".json")
	if err != nil { return nil,err }
	if pa2SameID(f.identity.bin,f.identity.meta) { return nil,errors.New("aliased_targets") }
	if pa2Size(f.identity.meta) > 64*1024 { return nil,errors.New("oversized_metadata") }
	data,err := io.ReadAll(io.LimitReader(f.meta,64*1024+1))
	if err != nil || int64(len(data)) != pa2Size(f.identity.meta) { return nil,errors.New("metadata_read_failed") }
	var m struct { ID string; Size *int64; SHA256 string }
	if json.Unmarshal(data,&m) != nil || m.ID != id || m.Size == nil || *m.Size != pa2Size(f.identity.bin) {
		return nil,errors.New("metadata_identity_mismatch")
	}
	f.identity.metaHash = sha256.Sum256(data)
	hash:=sha256.New()
	n,err:=io.Copy(hash,f.bin)
	if err!=nil || n!=pa2Size(f.identity.bin) { return nil,errors.New("bin_digest_failed") }
	copy(f.identity.binHash[:],hash.Sum(nil))
	if m.SHA256!="" && !strings.EqualFold(m.SHA256,hex.EncodeToString(f.identity.binHash[:])) { return nil,errors.New("bin_metadata_digest_mismatch") }
	ok = true
	return f,nil
}

func qConsentRandom() (string,error) {
	var b [32]byte
	if _,err := rand.Read(b[:]); err != nil { return "",err }
	return hex.EncodeToString(b[:]),nil
}

func qConsentDigest(token string) [32]byte { return sha256.Sum256([]byte(token)) }

type qConsentAttempt struct {
	request string
	target qConsentIdentity
	tokenHash [32]byte
	expires time.Time
	phase string // preview, modal; consumed token cannot become preview again
	timer *time.Timer
}

type qConsentResult struct {
	State string
	BinRemoved bool
	MetaRemoved bool
	ReceiptOK bool
	Reason string
}

type qConsent struct {
	mu sync.Mutex
	session string
	audit *os.File
	auditDirs []syscall.Handle
	auditBytes int64
	auditFailed bool
	closed bool
	modalActive bool
	current *qConsentAttempt
	lastHash [32]byte
	lastID string
	hasResult bool
	result qConsentResult
}

func newQConsent() *qConsent { return &qConsent{} }

// Separate local, bounded, exclusive receipt journal: no raw token, original
// path, contents, or RPC data. Never rotate or delete PA2's refusal journal.
func (q *qConsent) openAuditLocked() error {
	if q.closed || q.auditFailed { return errors.New("consent_audit_unavailable") }
	if q.audit != nil { return nil }
	root,err := pa2LocalRoot()
	if err != nil { return err }
	for _,part := range []string{"ZEUVORYX","ConsentAudit"} {
		hs,_,e := pa2Pin(root)
		if e != nil { return e }
		next := filepath.Join(root,part)
		e = os.Mkdir(next,0700)
		pa2CloseAll(hs)
		if e != nil && !os.IsExist(e) { return e }
		root = next
	}
	hs,_,err := pa2Pin(root)
	if err != nil { return err }
	session,err := qConsentRandom()
	if err != nil { pa2CloseAll(hs); return err }
	path := filepath.Join(root,"quarantine-consent-"+session+".jsonl")
	ptr,err := syscall.UTF16PtrFromString(path)
	if err != nil { pa2CloseAll(hs); return err }
	h,err := syscall.CreateFile(ptr,syscall.GENERIC_WRITE,0,nil,syscall.CREATE_NEW,pa2OpenReparse,0)
	if err != nil { pa2CloseAll(hs); return err }
	var v syscall.ByHandleFileInformation
	var buf [32768]uint16
	n,_,_ := pa2FinalPath.Call(uintptr(h),uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),0)
	if syscall.GetFileInformationByHandle(h,&v) != nil || !qConsentOrdinary(v) ||
		n == 0 || n >= uintptr(len(buf)) || !strings.EqualFold(syscall.UTF16ToString(buf[:n]),"\\\\?\\"+path) {
		_ = syscall.CloseHandle(h)
		pa2CloseAll(hs)
		return errors.New("consent_audit_identity_failed")
	}
	q.session,q.audit,q.auditDirs = session,os.NewFile(uintptr(h),path),hs
	return nil
}

func (q *qConsent) recordLocked(request,id,event,reason string) error {
	if q.auditFailed || q.closed { return errors.New("consent_audit_unavailable") }
	if err := q.openAuditLocked(); err != nil { q.auditFailed=true; return errors.New("consent_audit_unavailable") }
	if !qConsentID(id) { id = "" }
	fields:=map[string]string{"session":q.session,"request":request,"action":qConsentAction,
		"target_id":id,"event":event,"reason":reason,"utc":time.Now().UTC().Format(time.RFC3339Nano)}
	if a:=q.current; a!=nil && a.target.id==id {
		t:=a.target
		rootDigest:=sha256.Sum256([]byte(t.root))
		fields["related_request"]=a.request
		fields["root_sha256"]=hex.EncodeToString(rootDigest[:])
		fields["bin_sha256"]=hex.EncodeToString(t.binHash[:])
		fields["meta_sha256"]=hex.EncodeToString(t.metaHash[:])
		fields["bin_identity"]=fmt.Sprintf("%08x:%08x%08x:%d",t.bin.VolumeSerialNumber,t.bin.FileIndexHigh,t.bin.FileIndexLow,pa2Size(t.bin))
		fields["meta_identity"]=fmt.Sprintf("%08x:%08x%08x:%d",t.meta.VolumeSerialNumber,t.meta.FileIndexHigh,t.meta.FileIndexLow,pa2Size(t.meta))
	}
	data,err := json.Marshal(fields)
	if err != nil { q.auditFailed=true; return err }
	data = append(data,'\n')
	if q.auditBytes+int64(len(data)) > qConsentAuditLimit {
		q.auditFailed=true
		return errors.New("consent_audit_limit")
	}
	n,err := q.audit.Write(data)
	q.auditBytes += int64(n)
	if err == nil && n != len(data) { err=io.ErrShortWrite }
	if err == nil { err=q.audit.Sync() }
	if err != nil { q.auditFailed=true; return errors.New("consent_audit_write_failed") }
	return nil
}

func (q *qConsent) refusalLocked(request,id,reason string) error {
	if e := q.recordLocked(request,id,"refused",reason); e != nil { return e }
	return errors.New(reason)
}

func (q *qConsent) finishLocked(a *qConsentAttempt, r qConsentResult) {
	if q.current != a { return }
	if a.timer != nil { a.timer.Stop() }
	r.ReceiptOK = q.recordLocked(a.request,a.target.id,r.State,r.Reason) == nil
	if !r.ReceiptOK { r.Reason = "consent_audit_result_failed"; if r.BinRemoved || r.MetaRemoved { r.State="partial_or_unconfirmed" } else { r.State="refused" } }
	q.current=nil
	q.lastHash,q.lastID,q.hasResult,q.result=a.tokenHash,a.target.id,true,r
}

func (q *qConsent) expireLocked(a *qConsentAttempt) {
	q.finishLocked(a,qConsentResult{State:"expired",Reason:"deadline_elapsed"})
}

func (q *qConsent) preview(root,id string, ready bool) (map[string]any,error) {
	q.mu.Lock(); defer q.mu.Unlock()
	request,err := qConsentRandom()
	if err != nil { return nil,err }
	if err=q.recordLocked(request,id,"requested","preview"); err != nil { return nil,err }
	if q.current != nil && !time.Now().Before(q.current.expires) { q.expireLocked(q.current) }
	if !ready || q.closed || q.current != nil || q.modalActive { return nil,q.refusalLocked(request,id,"operation_busy_or_closing") }
	f,err := qConsentOpen(root,id,false)
	if err != nil { return nil,q.refusalLocked(request,id,err.Error()) }
	target := f.identity
	f.close()
	token,err := qConsentRandom()
	if err != nil { return nil,q.refusalLocked(request,id,"token_unavailable") }
	a := &qConsentAttempt{request:request,target:target,tokenHash:qConsentDigest(token),expires:time.Now().Add(qConsentTTL),phase:"preview"}
	q.current=a
	if err=q.recordLocked(request,id,"preview_ready","single_use_token_issued"); err != nil {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"audit_failed"})
		return nil,err
	}
	q.hasResult=false
	a.timer=time.AfterFunc(time.Until(a.expires),func(){
		q.mu.Lock(); defer q.mu.Unlock()
		if q.current == a && !time.Now().Before(a.expires) { q.expireLocked(a) }
	})
	return map[string]any{"id":id,"token":token,"request":request,"expires":a.expires.UTC().Format(time.RFC3339Nano)},nil
}

func (a *qConsentAttempt) matches(id,token string) bool {
	if a == nil || a.target.id != id || len(token)!=64 { return false }
	d := qConsentDigest(token)
	return subtle.ConstantTimeCompare(d[:],a.tokenHash[:]) == 1
}

// The only transition to modal is atomic under the session lock. A second
// consume cannot enqueue a second dialog; no API accepts "confirmed=true".
func (q *qConsent) consume(id,token string) (*qConsentAttempt,error) {
	q.mu.Lock(); defer q.mu.Unlock()
	request,err := qConsentRandom()
	if err != nil { return nil,err }
	if err=q.recordLocked(request,id,"requested","consume"); err != nil { return nil,err }
	a := q.current
	if a != nil && !time.Now().Before(a.expires) { q.expireLocked(a); a=nil }
	if q.closed || q.modalActive || a == nil || a.phase != "preview" || !a.matches(id,token) {
		return nil,q.refusalLocked(request,id,"invalid_expired_or_consumed_token")
	}
	if err=q.recordLocked(a.request,id,"token_consumed","native_dialog_required"); err != nil {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"audit_failed"})
		return nil,err
	}
	a.phase="modal"
	q.modalActive=true
	return a,nil
}

func (q *qConsent) cancel(id,token string) (bool,error) {
	q.mu.Lock(); defer q.mu.Unlock()
	request,err := qConsentRandom()
	if err != nil { return false,err }
	a:=q.current
	if err=q.recordLocked(request,id,"requested","cancel"); err != nil {
		if a!=nil && a.matches(id,token) { q.finishLocked(a,qConsentResult{State:"refused",Reason:"cancelled_audit_failed"}) }
		return false,err
	}
	if a==nil || !a.matches(id,token) { return false,q.refusalLocked(request,id,"invalid_cancel_token") }
	if !time.Now().Before(a.expires) { q.expireLocked(a) } else {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"cancelled"})
	}
	if !q.result.ReceiptOK { return false,errors.New("consent_audit_unavailable") }
	return true,nil
}

func (q *qConsent) status(id,token string) (map[string]any,error) {
	q.mu.Lock(); defer q.mu.Unlock()
	if a:=q.current; a!=nil && a.matches(id,token) {
		if time.Now().Before(a.expires) { return map[string]any{"pending":true},nil }
		q.expireLocked(a)
	}
	d:=qConsentDigest(token)
	if !q.hasResult || q.lastID!=id || len(token)!=64 || subtle.ConstantTimeCompare(d[:],q.lastHash[:])!=1 {
		return nil,errors.New("invalid_status_token")
	}
	r:=q.result
	return map[string]any{"pending":false,"state":r.State,"binRemoved":r.BinRemoved,
		"metaRemoved":r.MetaRemoved,"receiptOK":r.ReceiptOK,"reason":r.Reason},nil
}

func (q *qConsent) close() {
	q.mu.Lock(); defer q.mu.Unlock()
	if q.closed { return }
	if a:=q.current; a!=nil {
		if !time.Now().Before(a.expires) { q.expireLocked(a) } else {
			q.finishLocked(a,qConsentResult{State:"refused",Reason:"session_closed"})
		}
	}
	q.closed=true
	if q.audit!=nil { _=q.audit.Close(); q.audit=nil }
	pa2CloseAll(q.auditDirs); q.auditDirs=nil
}

func qConsentOwner(owner uintptr) bool {
	if owner==0 { return false }
	alive,_,_:=desktopUser.NewProc("IsWindow").Call(owner)
	var pid uint32
	thread,_,_:=desktopUser.NewProc("GetWindowThreadProcessId").Call(owner,uintptr(unsafe.Pointer(&pid)))
	focus,_,_:=desktopUser.NewProc("GetForegroundWindow").Call()
	return alive!=0 && thread!=0 && pid==uint32(os.Getpid()) && focus==owner
}

func qConsentText(t qConsentIdentity,lang string) (string,string) {
	bin,meta:=filepath.Join(t.root,t.id+".bin"),filepath.Join(t.root,t.id+".json")
	switch lang {
	case "en-US":
		return "ZEUVORYX — permanent deletion",fmt.Sprintf("Permanently delete ONLY these quarantine files?\n\nID: %s\n%s (%d bytes)\n%s (%d bytes)\n\nThis cannot be undone. No is the default.",t.id,bin,pa2Size(t.bin),meta,pa2Size(t.meta))
	case "es-ES":
		return "ZEUVORYX — eliminación definitiva",fmt.Sprintf("¿Eliminar definitivamente SOLO estos archivos de cuarentena?\n\nID: %s\n%s (%d bytes)\n%s (%d bytes)\n\nNo se puede deshacer. No es la opción predeterminada.",t.id,bin,pa2Size(t.bin),meta,pa2Size(t.meta))
	default:
		return "ZEUVORYX — exclusão definitiva",fmt.Sprintf("Excluir definitivamente SOMENTE estes arquivos da quarentena?\n\nID: %s\n%s (%d bytes)\n%s (%d bytes)\n\nNão será possível restaurar. Não é a opção padrão.",t.id,bin,pa2Size(t.bin),meta,pa2Size(t.meta))
	}
}

// By-handle removal, never os.Remove on a renderer-supplied path. A partial
// effect is reported as such; the two-file operation is not atomic.
func qConsentRemove(f **os.File, path string) bool {
	if *f==nil { return false }
	flag:=byte(1)
	ok,_,_:=pa2SetFileInformation.Call((*f).Fd(),4,uintptr(unsafe.Pointer(&flag)),1)
	if ok==0 { return false }
	e:=(*f).Close(); *f=nil
	if e!=nil { return false }
	_,e=os.Lstat(path)
	return os.IsNotExist(e)
}

// This method is invoked only by the desktop's STA dispatch. Keep the native
// result and the destructive effect in the same method, not in an RPC/helper
// accepting an affirmative boolean or an injectable dialog.
func (q *qConsent) show(a *qConsentAttempt, owner uintptr, lang string, closing func()bool, gate *sync.Mutex, s *State, native *defenderController) {
	defer func(){q.mu.Lock();q.modalActive=false;q.mu.Unlock()}()
	q.mu.Lock()
	if q.current!=a || q.closed || closing() || !qConsentOwner(owner) {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"owner_or_session_unavailable"});q.mu.Unlock();return
	}
	if !time.Now().Before(a.expires) { q.expireLocked(a);q.mu.Unlock();return }
	title,message:=qConsentText(a.target,lang)
	txt,e1:=syscall.UTF16PtrFromString(message)
	caption,e2:=syscall.UTF16PtrFromString(title)
	if e1!=nil || e2!=nil || q.recordLocked(a.request,a.target.id,"dialog_requested","native_confirmation_required")!=nil {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"dialog_or_audit_unavailable"});q.mu.Unlock();return
	}
	q.mu.Unlock()
	// MB_YESNOCANCEL | MB_ICONWARNING | MB_DEFBUTTON2: only IDYES (6) is affirmative.
	answer,_,_:=desktopUser.NewProc("MessageBoxW").Call(owner,uintptr(unsafe.Pointer(txt)),uintptr(unsafe.Pointer(caption)),0x133)

	q.mu.Lock()
	if q.current!=a {q.mu.Unlock();return}
	if !time.Now().Before(a.expires) {q.expireLocked(a);q.mu.Unlock();return}
	if answer!=6 || closing() || !qConsentOwner(owner) {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"native_consent_not_granted"});q.mu.Unlock();return
	}
	if q.recordLocked(a.request,a.target.id,"consented","native_idyes")!=nil {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"consent_audit_unavailable"});q.mu.Unlock();return
	}
	q.mu.Unlock()
	if !gate.TryLock() {
		q.mu.Lock();q.finishLocked(a,qConsentResult{State:"refused",Reason:"operation_busy"});q.mu.Unlock();return
	}
	defer gate.Unlock()
	s.mu.Lock();defer s.mu.Unlock()
	q.mu.Lock();defer q.mu.Unlock()
	if q.current!=a {return}
	if !time.Now().Before(a.expires) {q.expireLocked(a);return}
	if closing() || q.closed || s.running || native.status().Running || s.quarantine.Dir!=a.target.root || !qConsentOwner(owner) {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"operation_or_owner_changed"});return
	}
	// Journal consent before any operation, revalidate the exact objects, then
	// record each intent before its effect. No eligible scanner result is consent.
	f,err:=qConsentOpen(a.target.root,a.target.id,true)
	if err!=nil {q.finishLocked(a,qConsentResult{State:"refused",Reason:"target_revalidation_failed"});return}
	defer f.close()
	if !qConsentSame(a.target,f.identity) {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"target_identity_changed"});return
	}
	if !time.Now().Before(a.expires) || closing() {q.expireLocked(a);return}
	if q.recordLocked(a.request,a.target.id,"intent","delete_bin")!=nil {
		q.finishLocked(a,qConsentResult{State:"refused",Reason:"audit_before_effect_failed"});return
	}
	if !time.Now().Before(a.expires) || closing() {q.expireLocked(a);return}
	r:=qConsentResult{State:"partial_or_unconfirmed",Reason:"bin_removal_unconfirmed"}
	r.BinRemoved=qConsentRemove(&f.bin,filepath.Join(a.target.root,a.target.id+".bin"))
	if !r.BinRemoved {q.finishLocked(a,r);return}
	if q.recordLocked(a.request,a.target.id,"effect","bin_removed")!=nil {
		r.Reason="audit_after_bin_failed";q.finishLocked(a,r);return
	}
	if !time.Now().Before(a.expires) || closing() {
		r.Reason="expired_or_closed_after_bin";q.finishLocked(a,r);return
	}
	if q.recordLocked(a.request,a.target.id,"intent","delete_meta")!=nil {
		r.Reason="audit_before_meta_failed";q.finishLocked(a,r);return
	}
	if !time.Now().Before(a.expires) || closing() {
		r.Reason="expired_or_closed_after_bin";q.finishLocked(a,r);return
	}
	r.MetaRemoved=qConsentRemove(&f.meta,filepath.Join(a.target.root,a.target.id+".json"))
	if r.MetaRemoved {r.State="deleted";r.Reason="both_absent_after_by_handle_removal"} else {r.Reason="meta_removal_unconfirmed"}
	q.finishLocked(a,r)
}
