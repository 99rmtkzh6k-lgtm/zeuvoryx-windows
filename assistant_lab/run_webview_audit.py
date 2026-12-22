"""Windows CI only. Start only the WebView2 host under a restricted child token."""
import ctypes as c
from ctypes import wintypes as w
import os
from pathlib import Path
import subprocess
import msvcrt

def launch(executable, env, stdout=None):
    if os.name != "nt" or os.getenv("GITHUB_ACTIONS") != "true":
        raise RuntimeError("Windows Actions only")
    script = Path(executable).resolve(strict=True)
    if script.name not in ("probe.exe", "ZEUVORYX.exe", "ClassicsRoom.exe"):
        raise ValueError("Unexpected audit script")
    kernel = c.WinDLL("kernel32", use_last_error=True)
    adv = c.WinDLL("advapi32", use_last_error=True)
    P, D, H = c.c_void_p, w.DWORD, w.HANDLE
    class Label(c.Structure):
        _fields_ = [("sid", P), ("attributes", D)]
    class Process(c.Structure):
        _fields_ = [("process", H), ("thread", H), ("pid", D), ("tid", D)]
    class Startup(c.Structure):
        _fields_ = [("cb", D), ("reserved", P), ("desktop", P), ("title", P),
                    *[("field"+str(i), D) for i in range(8)],
                    ("show", w.WORD), ("size", w.WORD), ("data", P),
                    ("stdin", H), ("stdout", H), ("stderr", H)]
    def call(fn, types, *args):
        fn.argtypes = types
        fn.restype = w.BOOL
        if not fn(*args):
            raise c.WinError(c.get_last_error())
    source, child = H(), H()
    proc, startup = Process(), Startup()
    startup.cb = c.sizeof(startup)
    kernel.CloseHandle.argtypes = [H]
    # Fixed Windows SIDs, stored in local buffers for the lifetime of the calls.
    def sid(authority, *parts):
        return c.create_string_buffer(bytes([1,len(parts)])+authority.to_bytes(6,"big")+
                                      b"".join(n.to_bytes(4,"little") for n in parts))
    admins, medium = sid(5,32,544), sid(16,8192)
    deny, label = Label(c.addressof(admins),0), Label(c.addressof(medium),32)
    def integrity(token):
        buf, size = c.create_string_buffer(256), D()
        call(adv.GetTokenInformation,[H,D,P,D,P],token,25,buf,len(buf),c.byref(size))
        ptr = Label.from_buffer(buf).sid
        return D.from_address(ptr+8).value
    try:
        call(adv.OpenProcessToken,[H,D,P],H(-1),0x008b,c.byref(source))
        level = integrity(source)
        print("AUDIT_PARENT_IL",level,flush=True)
        if level == 8192:
            return subprocess.Popen([str(script)],cwd=script.parent,env=env,stdout=stdout,stderr=subprocess.STDOUT if stdout else None)
        if level < 8192:
            raise RuntimeError("Refusing to raise host integrity")
        # Disable maximum privileges and make local Administrators deny-only.
        call(adv.CreateRestrictedToken,[H,D,D,P,D,P,D,P,P],source,1,1,
             c.byref(deny),0,None,0,None,c.byref(child))
        # The runner's default object ACL can be Administrators-only. Use
        # the runner user and SYSTEM for new objects in this child only.
        user, needed = c.create_string_buffer(512), D()
        call(adv.GetTokenInformation,[H,D,P,D,P],child,1,user,len(user),c.byref(needed))
        owner = P(Label.from_buffer(user).sid)
        system = sid(5,18)
        acl = c.create_string_buffer(512)
        call(adv.InitializeAcl,[P,D,D],acl,len(acl),2)
        for trustee in (owner,c.addressof(system)):
            call(adv.AddAccessAllowedAce,[P,D,D,P],acl,2,0x10000000,trustee)
        default_acl = P(c.addressof(acl))
        for kind, value in ((4,owner),(6,default_acl)):
            call(adv.SetTokenInformation,[H,D,P,D],child,kind,c.byref(value),c.sizeof(P))
        call(adv.SetTokenInformation,[H,D,P,D],child,25,c.byref(label),
             c.sizeof(label)+len(medium)-1)
        if integrity(child) != 8192:
            raise RuntimeError("Expected medium integrity")
        cmd = c.create_unicode_buffer(subprocess.list2cmdline([str(script)]))
        block = c.create_unicode_buffer("".join(f"{k}={v}\0" for k,v in
                                               sorted(env.items(),key=lambda x:x[0].upper())))
        with open(os.devnull,"rb") as inp:
            if stdout is not None:
                startup.field7 = 0x100  # STARTF_USESTDHANDLES
                startup.stdin = msvcrt.get_osfhandle(inp.fileno())
                startup.stderr = startup.stdout = msvcrt.get_osfhandle(stdout.fileno())
                os.set_handle_inheritable(startup.stdin,True)
                os.set_handle_inheritable(startup.stdout,True)
            try:
                call(adv.CreateProcessAsUserW,[H,w.LPCWSTR,w.LPWSTR,P,P,w.BOOL,D,P,w.LPCWSTR,P,P],
                     child,str(script),cmd,None,None,stdout is not None,0x400,block,
                     str(script.parent),c.byref(startup),c.byref(proc))
            finally:
                if stdout is not None:
                    os.set_handle_inheritable(startup.stdout,False)
        print("WEBVIEW_HOST_MEDIUM",script.name,proc.pid,flush=True)
        return Host(proc.pid,proc.process)
    finally:
        for handle in (proc.thread,child,source):
            if handle:
                kernel.CloseHandle(handle)

class Host:
    def __init__(self,pid,handle):
        self.pid,self.handle,self.returncode = pid,w.HANDLE(handle),None
        self.kernel = c.WinDLL("kernel32",use_last_error=True)

    def wait(self,timeout):
        if self.returncode is None:
            result = self.kernel.WaitForSingleObject(self.handle,int(timeout*1000))
            if result == 258:
                raise subprocess.TimeoutExpired(str(self.pid),timeout)
            code = w.DWORD()
            if result or not self.kernel.GetExitCodeProcess(self.handle,c.byref(code)):
                raise c.WinError(c.get_last_error())
            self.returncode = code.value
            self.kernel.CloseHandle(self.handle)
        return self.returncode

    def poll(self):
        try:
            return self.wait(0)
        except subprocess.TimeoutExpired:
            return None

    def terminate(self):
        if self.poll() is None and not self.kernel.TerminateProcess(self.handle,1):
            if self.poll() is None:
                raise c.WinError(c.get_last_error())
