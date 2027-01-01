"""Generate side-by-side audit boards for the supplied Bloom screenshots.

Usage: python scripts/visual-audit.py /path/to/WinGo/screens
Requires a prebuilt dist/render, Pillow, and the reference bundle. This is an
offline Go renderer review, not a Windows screenshot or pixel-perfect claim.
Fixture file names, actual device state, and the local profile deliberately
differ from the reference rather than pretending they are live data.
"""
from pathlib import Path
import argparse
import subprocess
from PIL import Image, ImageDraw, ImageFont

GROUPS = {
    "desktop": [
        ("01-Desktop", "desktop", False), ("01-Start", "start", False),
        ("01-Apps", "allapps", False), ("01-Search", "search-hit", False),
        ("01-Tray", "tray", False), ("00-Studio", "studio", False),
    ],
    "quick": [
        ("02-Quick", "quick", False), ("02-Dark", "quick-dark", True),
        ("02-Audio", "audio-demo", False), ("02-Wi-Fi", "wifi-demo", False),
        ("02-Bluetooth", "bluetooth-demo", False), ("02-Battery-saver", "battery", False),
        ("02-Accessibility", "accessibility", False), ("02-VPN", "vpn", False),
        ("02-Edit", "edit", False), ("02-Notifications", "inbox-demo", False),
    ],
    "explorer": [
        ("03-Columns", "explorer", False), ("03-Dark", "explorer", True),
        ("03-Details", "details", False), ("03-Grid", "grid", False),
        ("03-Home", "home", False), ("03-List", "list", False),
        ("03-Tabs", "tabs", False),
    ],
    "empty": [
        ("04-Bin", "bin", False), ("04-EmptyFolder", "empty", False),
        ("04-FileSearch", "file-search", False), ("04-Inbox", "inbox", False),
        ("04-StartSearch", "search", False),
    ],
}

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("screens", type=Path)
    ap.add_argument("--out", type=Path, default=Path("dist/audit"))
    args = ap.parse_args()
    args.out.mkdir(parents=True, exist_ok=True)
    font = ImageFont.load_default()
    for group, scenes in GROUPS.items():
        # One pair each row for direct visual comparison at equal sizes.
        w,h = 620,349
        board=Image.new("RGB",(2*w+35,len(scenes)*(h+34)+30),"#dce5d9")
        draw=ImageDraw.Draw(board)
        draw.text((10,8),"Reference (left) | Native Go offscreen (right) — fixture data may differ",fill="#112e26",font=font)
        for i,(reference,scene,dark) in enumerate(scenes):
            source=args.screens/(reference+".png")
            if not source.exists():
                raise FileNotFoundError(source)
            ref=Image.open(source).convert("RGB")
            dest=args.out/(reference+"-actual.png")
            subprocess.run(["dist/render","-screen",scene,"-dark="+str(dark).lower(),"-width",str(ref.width),"-height",str(ref.height),"-out",str(dest)],check=True)
            actual=Image.open(dest).convert("RGB")
            y=30+i*(h+34)
            draw.text((10,y),reference,fill="#112e26",font=font)
            for x,p in [(10,ref),(25+w,actual)]:
                board.paste(p.resize((w,h),Image.Resampling.LANCZOS),(x,y+24))
        board.save(args.out/(group+"-comparison.jpg"),quality=91)
if __name__=="__main__":
    main()
