"""Windows CI only. Run the WebView2 audit under a restricted child token."""
import ctypes as c
from ctypes import wintypes as w
import os
from pathlib import Path
import subprocess
import sys

def run():
    if os.name != "nt" or os.getenv("GITHUB_ACTIONS") != "true":
        raise RuntimeError("Windows Actions only")
    script = Path(sys.argv[1]).resolve(strict=True)
    if script.name not in ("probe.py", "test_webview2_candidate.py"):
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
            return subprocess.call([sys.executable,str(script)])
        if level < 8192:
            raise RuntimeError("Refusing to raise host integrity")
        # Disable maximum privileges and make local Administrators deny-only.
        call(adv.CreateRestrictedToken,[H,D,D,P,D,P,D,P,P],source,1,1,
             c.byref(deny),0,None,0,None,c.byref(child))
        call(adv.SetTokenInformation,[H,D,P,D],child,25,c.byref(label),
             c.sizeof(label)+len(medium)-1)
        if integrity(child) != 8192:
            raise RuntimeError("Expected medium integrity")
        cmd = c.create_unicode_buffer(subprocess.list2cmdline([sys.executable,"-u",str(script)]))
        call(adv.CreateProcessAsUserW,[H,w.LPCWSTR,w.LPWSTR,P,P,w.BOOL,D,P,P,P,P],
             child,sys.executable,cmd,None,None,True,0,None,None,c.byref(startup),c.byref(proc))
        print("AUDIT_CHILD_MEDIUM",proc.pid,flush=True)
        kernel.WaitForSingleObject.argtypes = [H,D]
        if kernel.WaitForSingleObject(proc.process,0xffffffff) != 0:
            raise c.WinError(c.get_last_error())
        code = D()
        call(kernel.GetExitCodeProcess,[H,P],proc.process,c.byref(code))
        return code.value
    finally:
        for handle in (proc.thread,proc.process,child,source):
            if handle:
                kernel.CloseHandle(handle)

if __name__ == "__main__":
    sys.exit(run())
