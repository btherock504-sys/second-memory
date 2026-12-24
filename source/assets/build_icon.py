"""Generate a multi-resolution ICO and AMD64 COFF Windows resource from supplied artwork.
Requires Pillow. Run from any directory. No generated imagery or external dependencies in app.
"""
from pathlib import Path
from PIL import Image
import struct, io
P=Path(__file__).resolve().parent
im=Image.open(P/'original-brain.webp').convert('RGBA').crop((286,62,1056,738))
# Fit the brain into a transparent square; retain its original aspect ratio.
size=256
im.thumbnail((246,246),Image.Resampling.LANCZOS)
canvas=Image.new('RGBA',(size,size));canvas.alpha_composite(im,((size-im.width)//2,(size-im.height)//2))
canvas.save(P/'logo.png')
canvas.save(P/'SecondMemory.ico',sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])
ico=(P/'SecondMemory.ico').read_bytes(); count=struct.unpack_from('<H',ico,4)[0]
resources={3:{},14:{}}
group=bytearray(struct.pack('<HHH',0,1,count))
for j in range(count):
    w,h,c,r,planes,bits,n,off=struct.unpack_from('<BBBBHHII',ico,6+16*j)
    resources[3][j+1]=ico[off:off+n]
    group.extend(struct.pack('<BBBBHHIH',w,h,c,r,planes,bits,n,j+1))
resources[14][101]=bytes(group)
# PE resource tree: type -> resource id -> language 0x409 -> resource data entry.
blob=bytearray(); reloc=[]
def alloc(n):
    o=len(blob);blob.extend(bytes(n));return o

def directory(entries):
    o=alloc(16+8*len(entries));struct.pack_into('<HH',blob,o+12,0,len(entries));return o

def entry(o,j,key,target,sub):
    struct.pack_into('<II',blob,o+16+8*j,key,target|(0x80000000 if sub else 0))
root=directory(resources)
leaves=[]
for j,(typ,items) in enumerate(resources.items()):
    d=directory(items);entry(root,j,typ,d,True)
    for k,(rid,data) in enumerate(items.items()):
        lang=directory([0x409]);entry(d,k,rid,lang,True)
        leaf=alloc(16);entry(lang,0,0x409,leaf,False);leaves.append((leaf,data))
for leaf,data in leaves:
    alloc((-len(blob))%4);off=alloc(len(data));blob[off:off+len(data)]=data
    struct.pack_into('<IIII',blob,leaf,off,len(data),0,0);reloc.append(leaf)
# One COFF section. ADDR32NB relocations tell Go's PE linker to add resource RVA.
raw=60;rp=raw+len(blob);sp=rp+10*len(reloc)
coff=struct.pack('<HHIIIHH',0x8664,1,0,sp,1,0,0)
section=struct.pack('<8sIIIIIIHHI',b'.rsrc',0,0,len(blob),raw,rp,0,len(reloc),0,0x40000040)
rels=b''.join(struct.pack('<IIH',r,0,3) for r in reloc)
sym=struct.pack('<8sIhHBB',b'.rsrc',0,1,0,3,0)
(P.parent/'brand_windows_amd64.syso').write_bytes(coff+section+blob+rels+sym+struct.pack('<I',4))
