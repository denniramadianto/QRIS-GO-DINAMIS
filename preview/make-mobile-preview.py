# -*- coding: utf-8 -*-
"""Preview MOBILE (portrait 420px) QRIS-GO-DINAMIS — 1 kolom, tombol penuh, data TOKO CONTOH sintetis."""
import os, textwrap
from PIL import Image, ImageDraw, ImageFont
OUT = os.path.expanduser("~/workspace/qris-go-dinamis/preview")
W = 420; H = 3600
BG=(241,245,249); WHITE=(255,255,255); INK=(15,23,42); MUT=(100,116,139); LINE=(226,232,240)
TEAL=(15,118,110); TEAL_L=(204,251,241); BLUE=(37,99,235); GREEN=(5,150,105); GREEN_L=(220,252,231)
AMBER_L=(254,249,195); DARK=(15,23,42); RED=(220,38,38)
F="/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"; FB="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"; FM="/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
def font(s,b=False): return ImageFont.truetype(FB if b else F,s)
def mono(s): return ImageFont.truetype(FM,s)
img=Image.new("RGB",(W,H),BG); d=ImageDraw.Draw(img)
def rrect(x0,y0,x1,y1,fill,outline=None,r=12):
    d.rounded_rectangle([x0,y0,x1,y1],radius=r,fill=fill,outline=outline,width=1 if outline else 0)
def txt(x,yy,s,size=13,color=INK,b=False,f=None):
    d.text((x,yy),s,font=f or font(size,b),fill=color)
def wrap(s,n): return textwrap.wrap(s,n) or [""]
y=12
# header
rrect(12,y,408,y+72,WHITE,LINE); txt(26,y+10,"QRIS-GO-DINAMIS",20,TEAL,True); txt(26,y+38,"Lokal • Go • localhost:8080",11,MUT); y+=84
# steps chips
for i,(n,l) in enumerate([("01","Baca"),("02","Lihat"),("03","Hasil"),("04","Simpan"),("05","Cetak")]):
    on=i<3
    rrect(12+i*80,y,12+i*80+72,y+44,TEAL if on else WHITE,None if on else LINE,9)
    txt(12+i*80+8,y+6,n,11,WHITE if on else TEAL,True); txt(12+i*80+8,y+22,l,11,WHITE if on else INK,True)
y+=56
def card(y0,title,sub,h):
    rrect(12,y0,408,y0+h,WHITE,LINE); txt(26,y0+12,title,15,INK,True); txt(26,y0+34,sub,11,MUT); return y0+56
def btn(x,yy,w,s,fill,fg=WHITE):
    rrect(x,yy,x+w,yy+42,fill,None,9); tw=d.textlength(s,font=font(13,True)); d.text((x+(w-tw)/2,yy+12),s,font=font(13,True),fill=fg)
# 01
y0=y; y=card(y,"01 — Baca QRIS","Kamera / Upload / Teks — 1 kolom di HP",680)
for i,lab in enumerate(["📷 Kamera","🖼️ Upload Gambar","⌨️ Teks Payload"]):
    on=i==0; rrect(26,y,394,y+40,TEAL_L if on else (248,250,252),TEAL if on else LINE,9); txt(36,y+11,lab,13,TEAL if on else INK,True); y+=48
rrect(26,y,394,y+64,(248,250,252),LINE,9); txt(36,y+8,"Drag foto ke sini / klik pilih foto",12,INK,True); txt(36,y+28,"🔒 Diproses di browser",11,MUT); y+=74
rrect(26,y,394,y+118,(248,250,252),LINE,8)
for i,line in enumerate(wrap("00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC",44)):
    txt(34,y+6+i*15,line,10,INK,f=mono(10))
y+=128; txt(26,y,"205 karakter • contoh sintetis",11,MUT); y+=20
btn(26,y,368,"Load QRIS",BLUE); y+=52; btn(26,y,368,"Scan Kamera",TEAL); y+=52
rrect(26,y,394,y+36,GREEN_L,None,8); txt(36,y+9,"✓ QRIS berhasil dibaca.",12,(22,101,52),True); y+=46
rrect(26,y,394,y+104,AMBER_L,(250,204,21),9); txt(36,y+8,"💾 Simpan QRIS ini?",12,INK,True)
rrect(36,y+32,384,y+60,WHITE,LINE,7); txt(44,y+39,"TOKO CONTOH - DANA",12,INK); btn(36,y+66,348,"Ya, simpan",GREEN)
y=y0+680+12
# 02 info stacked
y0=y; y=card(y,"02 — Data Hasil Scan","Label di atas, nilai di bawah — tanpa tabel lebar",440)
for lab,val in [("Merchant","TOKO CONTOH • Dynamic"),("Kota / Kode Pos","JAKARTA  /  10110"),("Mata Uang","IDR (360) • Negara ID"),("Kategori (MCC)","5812 — Restaurant"),("Issuer / NMID","ID.CO.QRIS.WWW • ID1020012345678 • UMI"),("Nominal","Rp25.000 • awal Static (11)"),("Fee / Tip","Tanpa biaya (Rp 0)"),("CRC","✓ Valid — 9BEC"),("Tag 62","07 Terminal Label: A01")]:
    txt(26,y,lab,11,MUT,True); txt(26,y+16,val,13,INK); d.line([(26,y+36),(394,y+36)],fill=LINE,width=1); y+=42
y=y0+440+12
# 02b form single col
y0=y; y=card(y,"02b — Ubah Data","Semua field 1 kolom, tombol jempol-friendly",580)
for lab,val in [("Merchant Name — maks 25","TOKO CONTOH"),("City Name — maks 15","JAKARTA"),("Postal Code — angka, maks 10","10110"),("MCC","5812 — Restaurant"),("Mode","Dynamic (12)"),("Nominal — maks Rp10jt","25000"),("Biaya Layanan","Tanpa biaya"),("Tag 62 — Terminal","A01")]:
    txt(26,y,lab,11,MUT,True); rrect(26,y+18,394,y+48,WHITE,LINE,8); txt(36,y+26,val,13,INK); y+=58
btn(26,y,368,"Generate QRIS",BLUE); y+=52
y=y0+580+12
# 03 result centered
y0=y; y=card(y,"03 — Hasil QRIS Dinamis","QR selebar layar, nominal besar",620)
qr=Image.open(os.path.join(OUT,"qr-dynamic-25000.png")).resize((240,240)); img.paste(qr,(90,y+4))
d.ellipse([188,y+102,228,y+142],fill=TEAL,outline=WHITE,width=3); txt(202,y+112,"Q",15,WHITE,True)
y+=252; txt(26,y,"TOKO CONTOH",14,INK,True); txt(26,y+20,"JAKARTA • 10110",11,MUT); txt(26,y+42,"Rp25.000",26,TEAL,True); txt(26,y+76,"Biaya: Rp 0 • Total: Rp25.000",12,INK); y+=100
btn(26,y,368,"Copy",BLUE); y+=52; btn(26,y,368,"Download PNG",GREEN); y+=52; btn(26,y,368,"Download SVG",DARK); y+=52; btn(26,y,368,"↗ Bagikan WhatsApp",TEAL); y+=52
y=y0+620+12
# 04 saved as cards
y0=y; y=card(y,"04 — QRIS Tersimpan","Bukan tabel lebar — 1 kartu per QRIS",420)
rrect(26,y,394,y+36,WHITE,LINE,8); txt(36,y+9,"🔍 Cari nama / merchant…",12,MUT); y+=46
for name,mer in [("TOKO CONTOH - DANA","TOKO CONTOH • JAKARTA • Static"),("WARUNG BUDI","Warung Budi • Bandung • Static"),("TOKO KELONTONG","Toko Kelontong • Jakarta • Static")]:
    rrect(26,y,394,y+76,WHITE,LINE,9); txt(36,y+8,name,13,INK,True); txt(36,y+28,mer,11,MUT); txt(36,y+48,"Pakai",12,BLUE,True); txt(110,y+48,"✏️ Edit",12,BLUE,True); txt(200,y+48,"Hapus",12,RED,True); y+=86
btn(26,y,178,"⬇ Export JSON",DARK); btn(216,y,178,"⬆ Import JSON",DARK); y+=52
y=y0+420+12
# 05 print
y0=y; y=card(y,"05 — Cetak / Standee","Contoh A6, pas di layar HP",350)
rrect(26,y,394,y+200,WHITE,(15,23,42),10); txt(36,y+8,"TOKO CONTOH",13,INK,True); txt(36,y+28,"JAKARTA",11,MUT)
qr2=Image.open(os.path.join(OUT,"qr-dynamic-25000.png")).resize((120,120)); img.paste(qr2,(150,y+52)); txt(36,y+178,"Rp25.000",20,INK,True)
y+=212; txt(26,y,"Ukuran: ◉ A5  ○ A6  ○ Stiker",12,INK); y+=22; btn(26,y,368,"⬇ Export PDF",DARK); y+=52
y=y0+350+12
txt(12,y,"Mobile-friendly: 1 kolom, tombol penuh,",11,MUT)
txt(12,y+16,"tanpa scroll horizontal.",11,MUT)
img.save(os.path.join(OUT,"mobile-preview.png"))
print("saved",img.size)
with open(os.path.join(OUT,"mobile-preview.txt"),"w",encoding="utf-8") as f:
    f.write("QRIS-GO-DINAMIS — Preview MOBILE portrait 420px, 1 kolom.\n01 Baca: tab vertikal, tombol penuh. 02 Lihat: label di atas nilai. 02b Ubah: form 1 kolom. 03 Hasil: QR 240px tengah, nominal besar, tombol penuh. 04 Tersimpan: kartu per QRIS + cari + Export/Import JSON. 05 Cetak: contoh A6 + Export PDF.\n")
print("txt saved")
