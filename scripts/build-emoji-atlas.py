from PIL import Image,ImageDraw,ImageFont
from fontTools.ttLib import TTFont
from pathlib import Path
import re,json,math,argparse
parser=argparse.ArgumentParser()
parser.add_argument('--upstream',type=Path,required=True,help='Pinned WinRust checkout root')
parser.add_argument('--font',default='/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf')
parser.add_argument('--symbol-font',default='/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf')
parser.add_argument('--out',type=Path,default=Path('internal/assets'))
args=parser.parse_args()
base=args.upstream/'plugins/topbar/src'
fpath=args.font
f=ImageFont.truetype(fpath,109)
cmap=TTFont(fpath).getBestCmap()
symfont=ImageFont.truetype(args.symbol_font,60)
symbolcmap=TTFont(args.symbol_font).getBestCmap()
def rust(s):
 s=re.sub(r'\\u\{([0-9A-Fa-f]+)\}',lambda m:chr(int(m.group(1),16)),s)
 return s.replace(r'\\"','"').replace(r'\\\\','\\')
pattern=r'Entry \{ ch: "((?:\\.|[^"\\])*)", name: "((?:\\.|[^"\\])*)", kw: "((?:\\.|[^"\\])*)", cat: (\d+) \}'
entries=[];tiles=[];seen=set()
for path,symbol in [(base/'emoji_data.rs',False),(base/'emoji/symbols.rs',True)]:
 for ch,n,k,cat in re.findall(pattern,path.read_text()):
  ch,n,k=map(rust,(ch,n,k))
  if ch in seen: continue
  if not symbol:
   if any(ord(c) not in cmap and ord(c) not in (0x200d,0xfe0f,0xfe0e,0x20e3) and not (0xe0020<=ord(c)<=0xe007f) for c in ch): continue
   if f.getlength(ch)>145: continue # multi-glyph fallback is not a valid composed emoji
   image=Image.new('RGBA',(160,160))
   d=ImageDraw.Draw(image);d.text((12,12),ch,font=f,embedded_color=True)
  else:
   if any(ord(c) not in symbolcmap for c in ch): continue
   image=Image.new('RGBA',(120,120));d=ImageDraw.Draw(image)
   box=d.textbbox((0,0),ch,font=symfont)
   d.text(((120-(box[2]-box[0]))/2-box[0],(120-(box[3]-box[1]))/2-box[1]),ch,font=symfont,fill=(35,38,43,255))
  box=image.getbbox()
  if not box: continue
  image=image.crop(box);image.thumbnail((40,40),Image.Resampling.LANCZOS)
  tile=Image.new('RGBA',(44,44));tile.alpha_composite(image,((44-image.width)//2,(44-image.height)//2))
  entries.append(dict(Text=ch,Name=n,Keywords=k,Category=int(cat),Symbol=symbol))
  tiles.append(tile);seen.add(ch)
cols=32;rows=math.ceil(len(tiles)/cols)
atlas=Image.new('RGBA',(cols*44,rows*44))
for i,tile in enumerate(tiles):atlas.alpha_composite(tile,((i%cols)*44,(i//cols)*44))
out=args.out;out.mkdir(parents=True,exist_ok=True);atlas.save(out/'emoji-atlas.png',optimize=True)
(out/'emoji-catalog.json').write_text(json.dumps(entries,ensure_ascii=False,separators=(',',':')))
from collections import Counter
print(len(tiles),atlas.size,Counter(x['Category'] for x in entries), (out/'emoji-atlas.png').stat().st_size)
