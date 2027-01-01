#!/usr/bin/env python3
"""Create a verified private WinGo Windows preview package.

This builds no installer, changes no registry/startup settings, and executes
no Windows binary. The user chooses the safe overlay or explicit experimental
temporary-shell launcher on Windows.
"""
import argparse
import hashlib
from pathlib import Path
import re
import struct
import zipfile

parser=argparse.ArgumentParser()
parser.add_argument("--out",type=Path,required=True)
parser.add_argument("--checkpoint",required=True)
parser.add_argument("--brutal",action="store_true",help="include the separately confirmed temporary Explorer stop mode")
parser.add_argument("--portable-7zip",type=Path,required=True,help="verified directory from scripts/bundle-7zip.py")
args=parser.parse_args()
root=Path(__file__).resolve().parents[1]
exe=root/"dist/WinGo.exe"
binary=exe.read_bytes()
sha=hashlib.sha256(binary).hexdigest()
assert binary[:2]==b"MZ","not an EXE"
off=struct.unpack_from("<I",binary,0x3c)[0]
assert binary[off:off+4]==b"PE\0\0","not PE"
assert struct.unpack_from("<H",binary,off+4)[0]==0x8664,"not x64"
assert struct.unpack_from("<H",binary,off+24)[0]==0x20b,"not PE32+"
record=(root/"dist/SHA256SUMS.txt").read_text().split()[0]
assert record==sha,"hash mismatch with completed QA"
tests=(root/"dist/tests.txt").read_text()
for key in ["cmd/wingo","internal/model","internal/native","internal/ui"]:
    assert re.search(r"^ok\s+\S+"+key+r"\s",tests,re.M),f"missing passing QA evidence: {key}"
assert not (root/"dist/vet.txt").read_text().strip(),"vet output not clean"
count=sum(line.startswith("Test") for line in (root/"dist/test-list.txt").read_text().splitlines())
assert count>0
launchers={
 "Start WinGo Overlay.cmd":"-overlay",
 "Start WinGo All Displays.cmd":"-overlay-all",
 "Start Preview.cmd":"-sandbox",
 "Dock Preview.cmd":"-dock",
 "Files Read-only.cmd":"-files",
 "Files Sandbox.cmd":"-files -sandbox",
 "Studio.cmd":"-studio",
 "Notes.cmd":"-notes",
 "Calculator.cmd":"-calc",
 "Photos.cmd":"-photos",
 "Check WinGo display.cmd":"-check-display-topology",
 "Task Manager.cmd":"-tasks",
 "Capture.cmd":"-capture",
 "Disk Usage.cmd":"-disk",
}
if args.brutal:
    launchers["Mode Brutal (Experimental).cmd"]="-brutal"
    launchers["Mode Brutal (WinRust Style).cmd"]="-brutal-guarded"
    launchers["Mode Brutal (WinRust Style, experimental three fingers).cmd"]="-brutal-guarded -gestures"
    launchers["Start WinGo Staging.cmd"]="-staging-guarded"
    launchers["Start WinGo Staging (experimental three fingers).cmd"]="-staging-guarded -gestures"
    launchers["Start WinGo Staging (experimental tray).cmd"]="-staging-tray-guarded"
    launchers["Start WinGo Staging (experimental tray and three fingers).cmd"]="-staging-tray-guarded -gestures"
    launchers["Apply Staging Update.cmd"]="-staging-apply"
    launchers["Restart Staging Shell.cmd"]="-staging-restart"
readme=f"""WinGo Bloom — Preview 6 (Windows 10/11 x64)
1 Januari 2027 | {args.checkpoint}

Mulai aman
1. Tutup versi WinGo lama. Ekstrak seluruh ZIP ke folder baru.
2. Buka Start WinGo Overlay.cmd (normal user, jangan Run as administrator).
   Desktop dan dock WinGo berjalan di atas Windows yang tetap aktif.
3. Klik Return to Windows di tray WinGo / klik kanan dock untuk keluar.
   File Explorer Windows asli tidak dimatikan pada mode ini.
   Jika punya monitor tambahan, Start WinGo All Displays.cmd opsional (maks. 4 monitor).
   Jika salah satu display yang dipilih tidak tersedia lagi, semua overlay keluar. Shortcut global dan
   ikon tray pemulihan hanya di monitor utama. Belum diuji langsung pada beberapa monitor.
4. Studio.cmd untuk tema dan aksen; Files Read-only.cmd membaca file lokal,
   Files Sandbox.cmd cocok untuk menguji create/rename/copy tanpa file asli.
   Fitur Notes, Calculator, Photos dan Task Manager punya launcher sendiri.
   7-Zip Portable.cmd membuka 7-Zip asli, tidak memasang file association.
   Simpan preferensi di folder portable; tutup 7-Zip normal agar launcher dapat memulihkan pengaturan host.

{count} tes portable dan build EXE x64 sudah lulus di komputer pengembangan.
Ini preview tidak ditandatangani dan belum diuji langsung di Windows milikmu.
Jangan menganggap fitur sistem telah lolos tes fisik. Jika Windows memblokir
aplikasi, jangan menonaktifkan keamanan Windows; cek dahulu checksum dan
sumber file, lalu pilih sendiri apakah ingin melanjutkan.
Check Preview.ps1 hanya memeriksa EXE/hash; Check Overlay.ps1 opsional
menguji pemulihan mode aman tanpa mematikan Explorer. Check UI.ps1 opsional
menjalankan interaksi otomatis pada jendela sampel, Default Explorer tetap aktif.
Tutup WinGo dahulu; jangan klik jendela sampel selama tes. Jalankan di PowerShell
biasa (tidak perlu admin); tambah -Render untuk juga menyimpan render fixture.
Laporan lokal JSON dibuat di folder sementara yang ditampilkan, tidak di-upload.

Yang paling berguna untuk dicoba sendiri
- Start / dock: cari aplikasi, buka, minimize, pulihkan, lalu Return to Windows.
- Quick settings: geser volume sambil ditahan dan brightness; pastikan nilai
  mengikuti hardware yang didukung. Coba aksen Studio.
- Files Sandbox: New folder langsung siap rename, breadcrumb, drag, tab dan
  sidebar Details, serta pencarian tanpa hasil. Coba file asli read-only;
  gunakan Edit folder... hanya untuk folder percobaan terpisah.
- Notes, Calculator, Photos, Task Manager: buka, ubah ukuran, uji pilihan
  tema dan tombol utama. Screenshot bug plus langkah ulang sudah cukup.
- Coba Mode Brutal terakhir saja setelah mode aman berjalan baik.

"""
if args.brutal:
    readme+="""Mode Brutal (eksperimental, TERPISAH dari mode aman)
- Simpan pekerjaan, selesaikan/batalkan file transfer Explorer, tutup folder Explorer;
  idealnya coba pada VM atau sesi kosong.
- Buka Mode Brutal (Experimental).cmd lalu setujui peringatan native.
  WinGo menyiapkan desktop, dock, shortcut darurat dan penjaga recovery terlebih dahulu.
- Jika semua siap, hanya proses Explorer desktop/taskbar yang terverifikasi
  dihentikan sementara. Aplikasi lain tidak sengaja dihentikan. Windows bisa
  menghidupkan Explorer otomatis; bila itu terjadi, WinGo kembali aman
  (tidak mematikan Explorer berulang kali).
- Win+R -> explorer.exe -> Enter untuk kembali. Alternatif Ctrl+Alt+R,
  tombol Restore / Return to Windows, atau Ctrl+Alt+Shift+F12.
- Jika WinGo crash, penjaga independen mencoba menghidupkan Explorer.
  Jika keduanya gagal, tekan Ctrl+Shift+Esc -> Run new task -> explorer.exe.
  Restore Explorer.cmd juga dapat dijalankan dari folder ini.
- Bila Win+R tidak bisa didaftarkan maupun ditangani secara native, WinGo akan membatalkan mode dan
  menghidupkan Explorer lagi. Jika tersedia: Win membuka Start, Win+E Files,
  Win+I Studio, Win+D menampilkan desktop. Fallback hanya menangani tombol shell tersebut.
  Tidak ada perubahan Winlogon, registry, layanan,
  startup, atau penggantian shell permanen pada Mode Brutal standar.
- Mode Brutal (WinRust Style) terpisah: meminta UAC untuk lease sementara
  AutoRestartShell dan menyimpan backup recovery. Jalankan Check WinGo settings.cmd
  sebelum dan sesudah. Jika recovery belum selesai, jalankan Restore WinGo settings.cmd
  sebelum menghapus folder. Mode experimental three fingers juga memakai lease
  gesture tiga jari sementara dan diagnostik terpisah; gunakan hanya jika sudah
  diverifikasi, jangan pilih secara default. BELUM diuji fisik pada build ini.

"""
readme+="""Scope
Fokus shell inti, Task Manager, Notes/Calculator/Photos. Audio/video memakai Nada dan Tonton; kontrol media sistem tetap ada.
Fitur yang sudah dibuat tetap tersedia; pengembangan lanjutan screen recording,
archive, disk cleaner, admin utilities, widget/mod, debloat ditunda.
Tidak ada login, upload, atau installer yang memodifikasi sistem.

This software is based in part on the work of the FreeType Team.

SHA256 WinGo.exe: """+sha+"\n"
verify="""$ErrorActionPreference = 'Stop'
$exe=Join-Path $PSScriptRoot 'WinGo.exe'
$expected=((Get-Content (Join-Path $PSScriptRoot 'SHA256SUMS.txt') -TotalCount 1) -split '\\s+')[0]
$actual=(Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash.ToLowerInvariant()
if($expected -ne $actual){throw 'EXE checksum mismatch. Re-extract the original ZIP.'}
$b=[IO.File]::ReadAllBytes($exe)
$p=[BitConverter]::ToInt32($b,0x3c)
if($b[0] -ne 77 -or $b[1] -ne 90 -or [BitConverter]::ToUInt32($b,$p) -ne 0x4550 -or [BitConverter]::ToUInt16($b,$p+4) -ne 0x8664){throw 'Not a Windows x64 executable.'}
Write-Host 'PASS: Windows x64 executable and SHA256 match. No program launched.'
"""
def ascii_crlf(value):
    return value.replace("\n","\r\n").encode("utf-8")
files={"WinGo.exe":binary,"README.txt":ascii_crlf(readme),"SHA256SUMS.txt":ascii_crlf(sha+"  WinGo.exe\n"),"Check Preview.ps1":ascii_crlf(verify),"Check Overlay.ps1":(root/"scripts/Check-Overlay.ps1").read_bytes(),"Check UI.ps1":(root/"scripts/Check-UI.ps1").read_bytes()}
for name,flags in launchers.items():
    files[name]=ascii_crlf(f'@echo off\nstart "" "%~dp0WinGo.exe" {flags}\n')
portable=args.portable_7zip
# Only a verified, clean portable distribution should be bundled (never
# an existing user's Data folder).
assert not (portable/"Data").exists(), "Refusing to bundle user data"
assert hashlib.sha256((portable/"7-ZipPortable.exe").read_bytes()).hexdigest()=="ddfaae27a68e2892958fcedc2a4dbabf84a6c7158578b80c0445718692b3d0ee"
assert hashlib.sha256((portable/"App/7-Zip64/7zFM.exe").read_bytes()).hexdigest()=="a12710799d5cb9b3076b86dd0f92d4a503b7062bc3efac62b7f4cb8a74e05931"
for item in sorted(portable.rglob("*")):
    if item.is_file():
        assert not item.is_symlink()
        files["7-ZipPortable/"+item.relative_to(portable).as_posix()]=item.read_bytes()
files["7-Zip Portable.cmd"]=ascii_crlf('@echo off\nstart "" "%~dp07-ZipPortable\\7-ZipPortable.exe"\n')
if args.brutal:
    files["Check-Screen-Share.html"]=(root/"scripts/Check-Screen-Share.html").read_bytes()
    files["Check-Caption.ps1"]=(root/"scripts/Check-Caption.ps1").read_bytes()
    files["Check-Caption.cmd"]=ascii_crlf('@echo off\npowershell.exe -NoLogo -NoProfile -File "%~dp0Check-Caption.ps1"\npause\n')
    files["Restore Explorer.cmd"]=ascii_crlf('@echo off\nstart "" "%SystemRoot%\\explorer.exe"\n')
    files["Check WinGo settings.cmd"]=ascii_crlf('@echo off\nstart "" /wait "%~dp0WinGo.exe" -check-shell-settings\n')
    files["Restore WinGo settings.cmd"]=ascii_crlf('@echo off\nstart "" /wait "%~dp0WinGo.exe" -restore-shell-settings\n')
    for name in ["Check WinGo gestures.cmd","Restore WinGo gestures.cmd"]:
        files[name]=(root/"scripts"/name).read_bytes()
for name in ["Check-WinGo-Touchpad.exe","Measure-WinGo.exe"]:
    if (root/"dist"/name).is_file():
        files[name]=(root/"dist"/name).read_bytes()
if "Measure-WinGo.exe" in files:
    files["Measure WinGo.cmd"]=(root/"scripts/Measure WinGo.cmd").read_bytes()
for lic in sorted((root/"licenses").glob("*.txt")):
    files["licenses/"+lic.name]=lic.read_bytes()
# Preserve the original first-line executable hash used by Check Preview.ps1.
files["SHA256SUMS.txt"]=ascii_crlf(sha+"  WinGo.exe\n"+"".join(hashlib.sha256(data).hexdigest()+"  "+name+"\n" for name,data in sorted(files.items()) if name not in ("SHA256SUMS.txt","WinGo.exe")))
args.out.parent.mkdir(parents=True,exist_ok=True)
temp=args.out.with_suffix(".tmp.zip")
prefix="WinGo-Bloom-Preview-6/"
with zipfile.ZipFile(temp,"w",compression=zipfile.ZIP_DEFLATED,compresslevel=6) as z:
    for name,data in sorted(files.items()):
        info=zipfile.ZipInfo(prefix+name,date_time=(2027,1,1,0,0,0))
        info.compress_type=zipfile.ZIP_DEFLATED
        info.external_attr=(0o644<<16)
        z.writestr(info,data)
with zipfile.ZipFile(temp) as z:
    assert z.testzip() is None
    assert hashlib.sha256(z.read(prefix+"WinGo.exe")).hexdigest()==sha
    assert set(z.namelist())=={prefix+x for x in files}
temp.replace(args.out)
print(f"{args.out.name}: {args.out.stat().st_size} bytes, {count} tests, {len(files)} files")
print("EXE sha256",sha)
print("ZIP sha256",hashlib.sha256(args.out.read_bytes()).hexdigest())
