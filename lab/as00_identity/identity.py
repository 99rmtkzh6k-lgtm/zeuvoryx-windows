"""Restore exact historical Windows icon resources, then add unsigned LAB VERSIONINFO.
Never loads or executes the historical executable. Only a new build is edited.
"""
import argparse
import ctypes
import hashlib
import json
from pathlib import Path
import re
import struct

VERSION = "3.0.27"
COMPANY = "Leonardo A Botelho"
ORIGINAL_EXE = "4313a6ac582235f87fb182e2d44816cedc72313df5f906e41c0a2a2ea326b456"
ORIGINAL_ICO = "a7ece42e864f771f31e06bd90225bf6a16ccd4a6c088d9f254841eb9b4fff9ab"
ORIGINAL_ZIP = "a2523c846814810c77a711fd7b2c2d5b00235592a81e872754eb6d3f4665a404"
ROOT = Path(__file__).resolve().parents[2]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def unpack(fmt, data, offset=0):
    if offset < 0 or offset + struct.calcsize(fmt) > len(data):
        raise ValueError("truncated structure")
    return struct.unpack_from(fmt, data, offset)


class PE:
    def __init__(self, data):
        self.data = data
        if data[:2] != b"MZ":
            raise ValueError("not MZ")
        pe, = unpack("<I", data, 60)
        if data[pe:pe+4] != b"PE\0\0":
            raise ValueError("not PE")
        machine, nsec = unpack("<HH", data, pe+4)
        optlen, = unpack("<H", data, pe+20)
        opt = pe+24
        if machine != 0x8664 or unpack("<H", data, opt)[0] != 0x20b or nsec > 96 or optlen < 152:
            raise ValueError("expected AMD64 PE32+")
        count, = unpack("<I", data, opt+108)
        if count < 5:
            raise ValueError("missing required PE directories")
        self.rva, self.size = unpack("<II", data, opt+112+2*8)
        self.security = unpack("<II", data, opt+112+4*8)
        self.sections = []
        for i in range(nsec):
            off = opt+optlen+i*40
            name = data[off:off+8].rstrip(b"\0")
            vs,va,rs,ro = unpack("<IIII", data, off+8)
            if ro+rs > len(data):
                raise ValueError("section outside file")
            self.sections.append((name,vs,va,rs,ro))

    def offset(self, addr, size):
        for _,vs,va,rs,ro in self.sections:
            if va <= addr and addr+size <= va+rs:
                return ro+addr-va
        raise ValueError("resource outside raw section")

    def text(self):
        rows = [self.data[ro:ro+min(vs,rs)] for name,vs,va,rs,ro in self.sections if name == b".text"]
        if len(rows) != 1 or not rows[0]:
            raise ValueError("missing unique code section")
        return sha(rows[0])

    def resources(self):
        if not self.rva and not self.size:
            return {}
        if self.size < 16:
            raise ValueError("invalid resource directory")
        base = self.offset(self.rva,self.size)
        data = self.data[base:base+self.size]
        result = {}
        def visit(at, keys):
            named, ids = unpack("<HH",data,at+12)
            if named or ids > 4096:
                raise ValueError("unexpected named or excessive resource entries")
            for i in range(ids):
                key, ptr = unpack("<II",data,at+16+i*8)
                if key > 65535:
                    raise ValueError("invalid numeric resource ID")
                path = keys+(key,)
                if len(path)<3 and ptr & 0x80000000:
                    visit(ptr & 0x7fffffff,path)
                elif len(path)==3 and not ptr & 0x80000000:
                    addr,length,_,_ = unpack("<IIII",data,ptr)
                    if path in result or not length:
                        raise ValueError("duplicate or empty resource")
                    start = self.offset(addr,length)
                    result[path] = self.data[start:start+length]
                else:
                    raise ValueError("invalid resource depth")
        visit(0,())
        return result


def icon_frames(resources):
    groups = {k:v for k,v in resources.items() if k[0]==14}
    images = {k:v for k,v in resources.items() if k[0]==3}
    if len(groups)!=1 or len(images)!=7:
        raise ValueError("expected original 1 group and 7 icon resources")
    gkey,group = next(iter(groups.items()))
    if unpack("<HHH",group)!=(0,1,7) or len(group)!=104:
        raise ValueError("invalid original group")
    used=set()
    frames=[]
    directory=bytearray(group[:6])
    payload=bytearray()
    offset=6+16*7
    for i in range(7):
        entry=group[6+i*14:6+i*14+14]
        length,=unpack("<I",entry,8)
        image_id,=unpack("<H",entry,12)
        key=(3,image_id,gkey[2])
        if key in used or key not in images or len(images[key])!=length:
            raise ValueError("group and image resource inventory mismatch")
        data=images[key]
        used.add(key)
        frames.append({"width":entry[0] or 256,"height":entry[1] or 256,"id":image_id,
                       "language":gkey[2],"bytes":length,"sha256":sha(data)})
        directory.extend(entry[:12]+struct.pack("<I",offset))
        payload.extend(data)
        offset+=length
    if used!=images.keys() or sorted(x["width"] for x in frames)!=[16,24,32,48,64,128,256] or any(x["width"]!=x["height"] for x in frames):
        raise ValueError("unexpected frame inventory")
    return {**groups,**images},frames,bytes(directory+payload)

def loose_ico_comparison(ico, frames):
    if unpack("<HHH",ico)!=(0,1,7):
        raise ValueError("unexpected historical loose icon")
    matches=[]
    for i,frame in enumerate(frames):
        entry=ico[6+i*16:6+i*16+16]
        length,offset=unpack("<II",entry,8)
        if offset<118 or offset+length>len(ico):
            raise ValueError("invalid loose ICO bounds")
        if (entry[0] or 256)!=frame["width"] or (entry[1] or 256)!=frame["height"]:
            raise ValueError("loose ICO dimensions differ")
        matches.append(sha(ico[offset:offset+length])==frame["sha256"])
    return matches


def pad(data):
    return data + b"\0"*((-len(data))%4)


def block(key, value=b"", kind=0, children=()):
    value_length=len(value)//2 if kind else len(value)
    body=pad(b"\0"*6+(key+"\0").encode("utf-16le"))+value
    for child in children:
        body=pad(body)+child
    return struct.pack("<HHH",len(body),value_length,kind)+body[6:]


def version_blob(version):
    nums=tuple(int(x) for x in version.split("."))+(0,)
    if len(nums)!=4 or any(n<0 or n>65535 for n in nums):
        raise ValueError("invalid Windows version")
    ms=(nums[0]<<16)|nums[1]
    ls=(nums[2]<<16)|nums[3]
    fixed=struct.pack("<13I",0xFEEF04BD,0x10000,ms,ls,ms,ls,0x3f,2,0x40004,1,0,0,0)
    dotted=version+".0"
    vals={"CompanyName":COMPANY,"FileDescription":"ZEUVORYX SHIELD LAB",
          "FileVersion":dotted,"InternalName":"ZEUVORYX","OriginalFilename":"ZEUVORYX-3.0.27-LAB.exe",
          "ProductName":"ZEUVORYX SHIELD LAB","ProductVersion":dotted}
    strings=[block(k,(v+"\0").encode("utf-16le"),1) for k,v in vals.items()]
    table=block("040904B0",kind=1,children=strings)
    string_info=block("StringFileInfo",kind=1,children=[table])
    var=block("VarFileInfo",kind=1,children=[block("Translation",struct.pack("<HH",0x409,1200))])
    return block("VS_VERSION_INFO",fixed,children=[string_info,var])


def source(root):
    exe=(root/"ZEUVORYX.exe").read_bytes()
    ico=(root/"ZEUVORYX.ico").read_bytes()
    if sha(exe)!=ORIGINAL_EXE or sha(ico)!=ORIGINAL_ICO:
        raise ValueError("historical source digest mismatch")
    icons,frames,recovered=icon_frames(PE(exe).resources())
    matches=loose_ico_comparison(ico,frames)
    return icons,frames,recovered,matches


def update_windows(path, entries):
    from ctypes import wintypes as w
    k=ctypes.WinDLL("kernel32",use_last_error=True)
    begin=k.BeginUpdateResourceW
    begin.argtypes=[w.LPCWSTR,w.BOOL]; begin.restype=w.HANDLE
    update=k.UpdateResourceW
    update.argtypes=[w.HANDLE,ctypes.c_void_p,ctypes.c_void_p,w.WORD,ctypes.c_void_p,w.DWORD]; update.restype=w.BOOL
    end=k.EndUpdateResourceW
    end.argtypes=[w.HANDLE,w.BOOL]; end.restype=w.BOOL
    handle=begin(str(path.resolve()),False)
    if not handle:
        raise ctypes.WinError(ctypes.get_last_error())
    try:
        for (typ,name,lang),data in sorted(entries.items()):
            buf=ctypes.create_string_buffer(data)
            if not update(handle,typ,name,lang,buf,len(data)):
                raise ctypes.WinError(ctypes.get_last_error())
    except BaseException:
        end(handle,True)
        raise
    if not end(handle,False):
        raise ctypes.WinError(ctypes.get_last_error())


def process(old, candidate, evidence):
    if candidate.resolve()==(old/"ZEUVORYX.exe").resolve():
        raise ValueError("refuse historical binary modification")
    current=re.search(r'(?m)^const Current = "([^"]+)"', (ROOT/"updater/check.go").read_text())[1]
    if current!=VERSION:
        raise ValueError("updater version and PE contract differ")
    icons,frames,recovered,matches=source(old)
    if recovered!=(Path(__file__).with_name('ZEUVORYX-original-exe.ico')).read_bytes():
        raise ValueError('committed recovered ICO differs from historical embedded resources')
    before=PE(candidate.read_bytes())
    if before.security!=(0,0) or before.resources():
        raise ValueError("expected unsigned clean candidate without preexisting resources")
    version=version_blob(current)
    entries={**icons,(16,1,1033):version}
    update_windows(candidate,entries)
    after=PE(candidate.read_bytes())
    if after.resources()!=entries or before.text()!=after.text() or after.security!=(0,0):
        raise ValueError("resource parity or executable code integrity failed")
    receipt={"scope":"unsigned LAB PE identity resources only","version":current,
             "source_artifact":17589037832,"source_run":51155914554,
             "source_exe_sha256":ORIGINAL_EXE,"source_ico_sha256":ORIGINAL_ICO,
             "source_archive_sha256":ORIGINAL_ZIP,"frames":frames,
             "loose_ico_matches":matches,"recovered_ico_sha256":sha(recovered),
             "group_sha256":sha(next(v for k,v in icons.items() if k[0]==14)),
             "version_resource_sha256":sha(version),"candidate_sha256":sha(after.data),
             "text_section_sha256":after.text(),"icon_parity":"exact resource bytes, IDs and language",
             "official_signature":False,"release_authorized":False}
    evidence.with_name("ZEUVORYX-original-exe.ico").write_bytes(recovered)
    evidence.write_text(json.dumps(receipt,indent=2)+"\n",encoding="utf-8")
    print(json.dumps(receipt))


if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("historical",type=Path)
    parser.add_argument("candidate",type=Path)
    parser.add_argument("evidence",type=Path)
    args=parser.parse_args()
    process(args.historical,args.candidate,args.evidence)
