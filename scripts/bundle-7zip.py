#!/usr/bin/env python3
"""Prepare the unmodified 7-Zip Portable app, not its installer.
Downloads are optional; verify the exact published installer and embedded
x64 upstream binaries before assembling a distributable folder.
"""
import argparse
import hashlib
from pathlib import Path
import shutil
import subprocess
import tempfile
import urllib.request

PORTABLE_URL = "https://downloads.sourceforge.net/project/portableapps/7-Zip%20Portable/7-ZipPortable_26.06.paf.exe"
PORTABLE_SHA = "633cd61492f3b22d298c2f6bdd24c9e2ac120a0a71bce689b6008f29b7c858f3"
PINNED = {
    "7-ZipPortable.exe": "ddfaae27a68e2892958fcedc2a4dbabf84a6c7158578b80c0445718692b3d0ee",
    "App/7-Zip64/7zFM.exe": "a12710799d5cb9b3076b86dd0f92d4a503b7062bc3efac62b7f4cb8a74e05931",
    "App/7-Zip64/7z.dll": "500db9eb17f3c21b729ba41dd02ecfe1823da05028c7e4ba129084cc74cc364e",
    "App/7-Zip64/7z.exe": "dc0493429fe28136fcb177a0e77c9875cbb3b0bff5f2f8eeba4df302e98cef76",
    "App/7-Zip64/7zG.exe": "5eb5d21003927be4d53401b9b6bbe8a787caabb38eaafaf0d429a136d7031621",
}
def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()
def verify(root):
    for name, digest in PINNED.items():
        if sha(root/name) != digest:
            raise SystemExit("Unexpected 7-Zip Portable file: "+name)
    for name in ["App/7-Zip64/License.txt","Other/Source/LauncherLicense.txt","Other/Source/Readme.txt","App/AppInfo/Launcher/7-ZipPortable.ini","App/DefaultData/settings/7zip_portable.reg"]:
        if not (root/name).is_file():
            raise SystemExit("Missing portable file: "+name)
def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--installer",type=Path)
    parser.add_argument("--extractor",type=Path,required=True,help="Trusted local 7-Zip console executable")
    parser.add_argument("--out",type=Path,required=True)
    args=parser.parse_args()
    if args.out.exists():
        raise SystemExit("Refusing to replace an existing portable app/data directory")
    with tempfile.TemporaryDirectory() as tmp:
        temp=Path(tmp)
        installer=args.installer
        if installer is None:
            installer=temp/"7-ZipPortable_26.06.paf.exe"
            with urllib.request.urlopen(PORTABLE_URL,timeout=90) as response:
                payload=response.read(8*1024*1024)
            installer.write_bytes(payload)
        if sha(installer)!=PORTABLE_SHA:
            raise SystemExit("PortableApps installer SHA-256 mismatch")
        extracted=temp/"extracted"
        subprocess.run([str(args.extractor.resolve()),"x","-y",str(installer.resolve()),"-o"+str(extracted)],check=True)
        verify(extracted)
        args.out.mkdir(parents=True)
        for name in ["App","Other"]:
            shutil.copytree(extracted/name,args.out/name)
        for name in ["7-ZipPortable.exe","help.html"]:
            shutil.copy2(extracted/name,args.out/name)
        # Documented user-config option, only change in otherwise unmodified app.
        (args.out/"7-ZipPortable.ini").write_text("AdditionalParameters=\nDisableSplashScreen=true\nRunLocally=false\n",encoding="ascii")
        (args.out/"SOURCE.txt").write_text(
            "7-Zip 26.06, Igor Pavlov (LGPL and additional notices; see App/7-Zip64/License.txt).\n"
            "Official source: https://github.com/ip7z/7zip/releases/download/26.06/7z2606-src.tar.xz\n"
            "PortableApps.com packaging/launcher (GPL; see Other/Source/LauncherLicense.txt and Readme.txt).\n"
            "Source and documentation: https://portableapps.com/development\n"
            "Unmodified package: "+PORTABLE_URL+"\n"
            "Installer SHA-256: "+PORTABLE_SHA+"\n"
            "Use the portable launcher; it preserves host preferences on normal exit. No installer or file associations are run by WinGo.\n",
            encoding="utf-8")
        verify(args.out)
        print("Verified 7-Zip Portable:",args.out)
if __name__=="__main__":
    main()
