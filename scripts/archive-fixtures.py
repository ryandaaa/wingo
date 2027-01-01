"""Create small, actual TAR/TAR.GZ and 7z test archives; no runtime dependency."""
from pathlib import Path
import ctypes as C, ctypes.util, io, tarfile, gzip, json
out=Path(__file__).resolve().parent.parent/"internal/model/testdata"
out.mkdir(exist_ok=True)
stamp=1798729200
files={
    "Design/Palette.json": json.dumps({"background":"#292a2d","surface":"#202124","accent":"#d4c3ff"},indent=2).encode(),
    "Design/Spacing.txt": ("Spacing scale: 4, 8, 12, 16, 24, 32\nOptical alignment over raw bounding boxes.\n"*45).encode(),
    "Assets/Icons.svg": ('<svg xmlns="http://www.w3.org/2000/svg" width="160" height="160">'+''.join(f'<circle cx="{8+(i%9)*16}" cy="{8+(i//9)*16}" r="5" fill="#d4c3ff"/>' for i in range(81))+'</svg>').encode(),
    "Assets/Wallpaper.svg": ('<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360">'+''.join(f'<rect x="{i*10}" y="0" width="10" height="360" fill="#{(i*101003)%0xffffff:06x}"/>' for i in range(64))+'</svg>').encode(),
    "Docs/Changelog.md": ("# Design sample\nChecked layout and keyboard behavior.\n"*90).encode(),
    "README.md": ("# Bloom sample archive\nSynthetic fixture for local archive testing. No private files.\n").encode(),
    "manifest.json": json.dumps({"files":6,"purpose":"synthetic archive fixture"},indent=2).encode()
}
tarbuf=io.BytesIO()
with tarfile.open(fileobj=tarbuf,mode="w",format=tarfile.USTAR_FORMAT) as a:
    for name,data in files.items():
        t=tarfile.TarInfo(name);t.size=len(data);t.mtime=stamp;t.mode=0o600
        a.addfile(t,io.BytesIO(data))
(out/"Bloom assets.tar").write_bytes(tarbuf.getvalue())
(out/"Bloom assets.tar.gz").write_bytes(gzip.compress(tarbuf.getvalue(),mtime=0))
# Linux fixture generator only: the WinGo binary reads with Go sevenzip.
lib=C.CDLL(ctypes.util.find_library("archive"))
def func(name,ret,*args):
    f=getattr(lib,name);f.restype=ret;f.argtypes=args;return f
ptr=C.c_void_p
new=func("archive_write_new",ptr)
set_format=func("archive_write_set_format_7zip",C.c_int,ptr)
openf=func("archive_write_open_filename",C.c_int,ptr,C.c_char_p)
entry_new=func("archive_entry_new",ptr)
entry_path=func("archive_entry_set_pathname",None,ptr,C.c_char_p)
entry_size=func("archive_entry_set_size",None,ptr,C.c_longlong)
entry_type=func("archive_entry_set_filetype",None,ptr,C.c_uint)
entry_perm=func("archive_entry_set_perm",None,ptr,C.c_int)
entry_time=func("archive_entry_set_mtime",None,ptr,C.c_long,C.c_long)
write_header=func("archive_write_header",C.c_int,ptr,ptr)
write_data=func("archive_write_data",C.c_ssize_t,ptr,ptr,C.c_size_t)
entry_free=func("archive_entry_free",None,ptr)
close=func("archive_write_close",C.c_int,ptr)
free=func("archive_write_free",C.c_int,ptr)
a=new();assert set_format(a)==0;assert openf(a,str(out/"Bloom assets.7z").encode())==0
for name,data in files.items():
    e=entry_new();entry_path(e,name.encode());entry_size(e,len(data));entry_type(e,0o100000);entry_perm(e,0o600);entry_time(e,stamp,0)
    assert write_header(a,e)==0
    b=C.create_string_buffer(data);assert write_data(a,b,len(data))==len(data)
    entry_free(e)
assert close(a)==0;assert free(a)==0
print("Generated",[(p.name,p.stat().st_size) for p in out.glob("Bloom assets.*")])
