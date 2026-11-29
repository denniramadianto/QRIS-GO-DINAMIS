# -*- coding: utf-8 -*-
"""Preview UI Web QRIS-GO-DINAMIS — render PIL, latar terang, data contoh sintetis TOKO CONTOH."""
import os, textwrap
from PIL import Image, ImageDraw, ImageFont

OUT = os.path.expanduser("~/workspace/qris-go-dinamis/preview")
os.makedirs(OUT, exist_ok=True)
W = 1000
H = 3100
BG = (241,245,249); WHITE=(255,255,255); INK=(15,23,42); MUT=(100,116,139); LINE=(226,232,240)
TEAL=(15,118,110); TEAL_L=(204,251,241); BLUE=(37,99,235); GREEN=(5,150,105); GREEN_L=(220,252,231)
AMBER_L=(254,249,195); AMBER=(202,138,4); RED=(220,38,38); DARK=(15,23,42)
F  = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FB = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
FM = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
def font(s,b=False): return ImageFont.truetype(FB if b else F, s)
def mono(s,b=False): return ImageFont.truetype(FM, s)

img = Image.new("RGB",(W,H),BG)
d = ImageDraw.Draw(img)
y = 0
def rrect(x0,y0,x1,y1,fill,outline=None,r=14):
    d.rounded_rectangle([x0,y0,x1,y1],radius=r,fill=fill,outline=outline,width=1 if outline else 0)
def txt(x,yy,s,size=14,color=INK,b=False,f=None):
    d.text((x,yy),s,font=f or font(size,b),fill=color)
    return yy+size+6
def wrap(s,chars):
    return textwrap.wrap(s,chars) or [""]

# Header
rrect(18,18,982,110,WHITE,LINE)
txt(38,30,"QRIS-GO-DINAMIS",26,TEAL,True)
txt(38,64,"Ubah QRIS statis jadi dinamis — lokal, tanpa server, tanpa akun",13,MUT)
rrect(700,38,830,70,GREEN_L,None,20); txt(716,46,"● Lokal 100%",12,(22,101,52),True)
rrect(840,38,962,70,(239,246,255),None,20); txt(856,46,"Go  •  v1.0",12,(29,78,216),True)
y=126
# Steps
steps=[("01","Baca QRIS",True),("02","Lihat & Ubah",True),("03","Hasil QRIS",True),("04","Tersimpan",False),("05","Cetak",False)]
x=18
for num,lab,on in steps:
    rrect(x,y,x+186,y+52,TEAL if on else WHITE,None if on else LINE,10)
    txt(x+12,y+8,num,13,WHITE if on else TEAL,True); txt(x+12,y+28,lab,12,WHITE if on else INK,True)
    x+=192
y+=68

def card(y0,title,sub,h):
    rrect(18,y0,982,y0+h,WHITE,LINE)
    txt(38,y0+14,title,16,INK,True)
    txt(38,y0+40,sub,12,MUT)
    return y0+66

def btn(x,yy,w,s,fill,fg=WHITE):
    rrect(x,yy,x+w,yy+38,fill,None,9)
    tw=d.textlength(s,font=font(13,True)); d.text((x+(w-tw)/2,yy+10),s,font=font(13,True),fill=fg)
    return yy+38

# --- Card 01 ---
y0=y; y=card(y,"01 — Baca QRIS","Masukkan QRIS original. Diproses di browser, tidak di-upload.",600)
# tabs
for i,lab in enumerate(["📷 Kamera","🖼️ Upload Gambar","⌨️ Teks Payload"]):
    on=i==0
    rrect(38+i*306,y,38+i*306+292,y+38,TEAL_L if on else (248,250,252),TEAL if on else LINE,9)
    txt(38+i*306+90,y+10,lab,13,TEAL if on else INK,True)
y+=52
rrect(38,y,962,y+72,(248,250,252),LINE,10)
txt(38,y+10,"Drag foto QRIS ke sini  •  atau klik untuk memilih foto",13,INK,True)
txt(38,y+34,"🔒 Diproses langsung di browser",12,MUT)
y+=86
rrect(38,y,962,y+118,(248,250,252),LINE,8)
for i,line in enumerate(wrap("00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC",92)):
    txt(48,y+8+i*18,line,12,INK,f=mono(12))
y+=132
txt(38,y,"205 karakter  •  Payload contoh sintetis TOKO CONTOH (bukan QRIS asli)",12,MUT); y+=24
btn(38,y,292,"Load QRIS",BLUE); btn(344,y,292,"Scan Kamera",WHITE,INK); btn(650,y,292,"Upload Gambar",WHITE,INK); y+=52
rrect(38,y,962,y+38,GREEN_L,None,8); txt(52,y+10,"✓  QRIS berhasil dibaca. Silakan atur data merchant dan nominal.",13,(22,101,52),True); y+=52
rrect(38,y,962,y+118,AMBER_L,(250,204,21),10)
txt(52,y+10,"💾  Simpan QRIS ini?  — supaya bisa dipanggil lagi tanpa scan ulang.",13,INK,True)
rrect(52,y+40,948,y+72,WHITE,LINE,8); txt(62,y+48,"TOKO CONTOH - DANA",13,INK)
btn(52,y+80,430,"Ya, simpan dengan nama ini",GREEN); btn(496,y+80,430,"Tidak, lanjut saja",WHITE,INK)
y=y0+600+16

# --- Card 02 info ---
y0=y; y=card(y,"02 — Data Hasil Scan (lengkap)","Semua field terbaca dari payload, termasuk tag 62.",400)
rows=[
 ("Merchant","TOKO CONTOH   •   Dynamic"),
 ("Kota / Kode Pos","JAKARTA  /  10110"),
 ("Mata Uang","IDR (360)  •  Negara ID"),
 ("Kategori (MCC)","5812 — Restaurant / Eating Places"),
 ("Issuer","26  ID.CO.EXAMPLE.WWW  •  51  ID.CO.QRIS.WWW"),
 ("NMID","ID1020012345678  —  UMI"),
 ("Nominal","Rp25.000  •  Mode awal: Static (11)"),
 ("Fee / Tip","Tanpa biaya (Rp 0)"),
 ("CRC","✓ Valid — 9BEC"),
 ("Tag 62","07 Terminal Label: A01  •  01 Bill: —  •  03 Store: —"),
 ("Raw TLV","00 01  •  01 11  •  26 …  •  51 …  •  52 5812  •  53 360"),
]
for lab,val in rows:
    txt(38,y,lab,13,MUT,True); txt(230,y,val,13,INK)
    d.line([(38,y+24),(962,y+24)],fill=LINE,width=1); y+=30
y=y0+400+16

# --- Card 02b edit ---
y0=y; y=card(y,"02b — Ubah Data","Form terisi otomatis. Dikunci: PAN / Merchant ID / NMID.",430)
fields=[("Merchant Name — maks 25","TOKO CONTOH","11 / 25"),("City Name — maks 15","JAKARTA","7 / 15"),
 ("Postal Code — angka, maks 10","10110","Opsional"),("MCC","5812 — Restaurant","dropdown"),
 ("Mode","Dynamic — nominal tetap (12)",""),("Nominal — maks Rp10.000.000","25000","Rp25.000"),
 ("Biaya Layanan","Tanpa biaya",""),("Tag 62 — Terminal Label","A01","Bill / Store di bawahnya")]
for i,(lab,val,small) in enumerate(fields):
    cx=38+(i%2)*462; cy=y+(i//2)*78
    txt(cx,cy,lab,12,MUT,True)
    rrect(cx,cy+20,cx+448,cy+50,WHITE,LINE,8); txt(cx+10,cy+28,val,13,INK)
    if small: txt(cx,cy+54,small,11,MUT)
y+=4*78+8
btn(38,y,430,"Generate QRIS",BLUE); btn(482,y,430,"Reset ke Asli",WHITE,INK)
y=y0+430+16

# --- Card 03 result ---
y0=y; y=card(y,"03 — Hasil QRIS Dinamis","QR dari payload dinamis contoh (CRC 22C6, terverifikasi).",380)
qr=Image.open(os.path.join(OUT,"qr-dynamic-25000.png")).resize((220,220))
img.paste(qr,(48,y+6))
# logo dot
d.ellipse([138,y+96,178,y+136],fill=TEAL,outline=WHITE,width=3)
txt(152,y+106,"Q",16,WHITE,True)
txt(48,y+232,"Logo di tengah (opsional)",11,MUT)
txt(300,y+6,"TOKO CONTOH",15,INK,True); txt(300,y+30,"JAKARTA  •  10110",12,MUT)
txt(300,y+58,"Rp25.000",28,TEAL,True)
txt(300,y+98,"Biaya: Rp 0  •  Total: Rp25.000",13,INK)
btn(300,y+126,200,"Copy",BLUE); btn(514,y+126,200,"Download PNG",GREEN); btn(728,y+126,200,"Download SVG",DARK)
btn(300,y+178,300,"↗ Bagikan WhatsApp",WHITE,INK); btn(614,y+178,300,"🖨️  Cetak A5 / A6",DARK)
y+=238
rrect(38,y,962,y+64,DARK,None,8)
for i,line in enumerate(wrap("00020101021226660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605405250005802ID5911TOKO CONTOH6007JAKARTA61051011062070703A01630422C6",96)):
    txt(48,y+8+i*16,line,11,(165,243,252),f=mono(11))
y=y0+380+16

# --- Card 04 saved ---
y0=y; y=card(y,"04 — QRIS Tersimpan","Cari, pakai lagi, edit nama, hapus, atau backup 1 file JSON.",290)
rrect(38,y,962,y+38,WHITE,LINE,8); txt(52,y+10,"🔍  Cari nama / merchant / kota…   (contoh: toko)",13,MUT); y+=50
txt(38,y,"Nama Simpan",12,MUT,True); txt(300,y,"Merchant",12,MUT,True); txt(480,y,"Kota",12,MUT,True); txt(600,y,"Mode",12,MUT,True); txt(720,y,"Aksi",12,MUT,True); y+=26
for name,mer,kota in [("TOKO CONTOH - DANA","TOKO CONTOH","JAKARTA"),("WARUNG BUDI","Warung Budi","Kota Bandung"),("TOKO KELONTONG","Toko Kelontong","JAKARTA")]:
    txt(38,y,name,13,INK,True); txt(300,y,mer,13,INK); txt(480,y,kota,13,INK); txt(600,y,"Static",13,INK)
    txt(720,y,"Pakai",13,BLUE,True); txt(790,y,"✏️ Edit",13,BLUE,True); txt(880,y,"Hapus",13,RED,True)
    d.line([(38,y+24),(962,y+24)],fill=LINE,width=1); y+=30
y+=8
btn(38,y,292,"⬇  Export JSON",WHITE,INK); btn(344,y,292,"⬆  Import JSON",WHITE,INK); btn(650,y,292,"Hapus yang dipilih?",WHITE,RED)
y=y0+430+16

# --- Card 05 print ---
y0=y; y=card(y,"05 — Cetak / Standee (contoh A6)","Template cetak: QR besar, merchant, nominal, logo. Export PDF, tinggal print.",300)
rrect(38,y,420,y+240,WHITE,(15,23,42),10)
txt(38,y+10,"TOKO CONTOH",14,INK,True)
# center text approx
txt(150,y+34,"JAKARTA",11,MUT)
qr2=Image.open(os.path.join(OUT,"qr-dynamic-25000.png")).resize((130,130))
img.paste(qr2,(133,y+58))
txt(150,y+196,"Rp25.000",20,INK,True)
txt(38,y+222,"",11,MUT)
txt(480,y+6,"Pilih ukuran:",13,INK,True); txt(480,y+30,"◉ A5    ○ A6    ○ Stiker 100×100",13,INK)
txt(480,y+62,"Isi cetak:",13,INK,True); txt(480,y+86,"☑ Logo    ☑ Nominal    ☑ Nama merchant",13,INK)
btn(480,y+126,300,"⬇  Export PDF",DARK); btn(480,y+176,300,"🖨️  Print",WHITE,INK)
y=y0+300+16
txt(18,y,"QRIS-GO-DINAMIS  •  Go, 1 binary, localhost:8080 (Termux / Windows / Linux / Mac)  •  Semua proses lokal.",12,MUT)
img.save(os.path.join(OUT,"web-preview.png"))
print("saved",img.size,os.path.join(OUT,"web-preview.png"))

# txt companion
with open(os.path.join(OUT,"web-preview.txt"),"w",encoding="utf-8") as f:
    f.write("QRIS-GO-DINAMIS — Preview UI Web (data contoh sintetis TOKO CONTOH)\n")
    f.write("01 Baca: Kamera / Upload / Teks, Load QRIS, prompt Simpan + nama.\n")
    f.write("02 Lihat: Merchant TOKO CONTOH, JAKARTA 10110, IDR 360, MCC 5812, NMID ID1020012345678, CRC Valid 9BEC, Tag 62 Terminal A01.\n")
    f.write("02b Ubah: Merchant maks 25, Kota maks 15, Kode Pos maks 10 angka, Mode Dynamic/Static, Nominal maks Rp10jt, Fee Tanpa/Tetap/Persen/Tip, Tag 62.\n")
    f.write("03 Hasil: QR dinamis Rp25.000, CRC 22C6, Copy, Download PNG/SVG, Bagikan WhatsApp, Cetak A5/A6.\n")
    f.write("04 Tersimpan: Cari, Pakai, Edit nama, Hapus (konfirmasi), Export/Import JSON.\n")
    f.write("05 Cetak: template A5/A6/Stiker, Export PDF / Print.\n")
print("txt saved")
