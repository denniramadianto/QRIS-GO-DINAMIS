# -*- coding: utf-8 -*-
"""Preview TERMINAL MENU interaktif QRIS-GO-DINAMIS — seperti menu eSIM (panah + angka), bukan ketik perintah."""
import os
from PIL import Image, ImageDraw, ImageFont
OUT=os.path.expanduser("~/workspace/qris-go-dinamis/preview")
F="/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"; FB="/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"
SIZE,LH=16,21
f_reg=ImageFont.truetype(F, SIZE); f_bld=ImageFont.truetype(FB, SIZE)
BG=(13,17,23); FG=(230,237,243); DIM=(139,148,158); CYAN=(34,211,238); GREEN=(63,185,80); YELLOW=(210,153,34); TEAL=(45,212,191)
SCREEN=[
 ("╔"+"═"*67+"╗", CYAN, f_bld),
 ("║ "+"QRIS-GO-DINAMIS  •  CLI v1.0  •  Go".ljust(65)+" ║", CYAN, f_bld),
 ("║ "+"Menu Interaktif — tanpa ketik perintah".ljust(65)+" ║", CYAN, f_bld),
 ("╚"+"═"*67+"╝", CYAN, f_bld),
 ("", FG, f_reg),
 ("  Pilih dengan panah ↑ ↓ lalu Enter, atau ketik angka + Enter", DIM, f_reg),
 ("", FG, f_reg),
 ("  ┌───────────────────────────────────────────────────────────┐", DIM, f_reg),
 ("> 1. Baca QRIS Baru      — tempel payload / file gambar", TEAL, f_bld),
 ("  2. Buat QRIS Dinamis   — nominal + fee, jadi QR baru", FG, f_reg),
 ("  3. QRIS Tersimpan      — pakai lagi / cari / hapus", FG, f_reg),
 ("  4. Cetak / Standee     — A5 / A6 / stiker, export PDF", FG, f_reg),
 ("  5. Export / Import     — backup 1 file JSON", FG, f_reg),
 ("  6. Jalankan Web Lokal  — buka localhost:8080 di HP", FG, f_reg),
 ("  7. Keluar", FG, f_reg),
 ("  └───────────────────────────────────────────────────────────┘", DIM, f_reg),
 ("", FG, f_reg),
 ("  ↑↓ pilih   Enter buka   1-7 loncat   q keluar", DIM, f_reg),
 ("", FG, f_reg),
 ("  ── Contoh: pilih 1 ──", YELLOW, f_bld),
 ("", FG, f_reg),
 ("  [?] Tempel payload QRIS (atau pilih file gambar):", YELLOW, f_bld),
 ("      00020101021126660017ID.CO.EXAMPLE.WWW011893600014...", FG, f_reg),
 ("", FG, f_reg),
 ("  [✓] QRIS berhasil dibaca  •  CRC Valid (9BEC)", GREEN, f_bld),
 ("      Merchant : TOKO CONTOH", FG, f_reg),
 ("      Kota     : JAKARTA  •  10110", FG, f_reg),
 ("      MCC      : 5812  Restaurant", FG, f_reg),
 ("      Mode     : Static (11)  →  mau dijadikan Dynamic?", FG, f_reg),
 ("", FG, f_reg),
 ("  [?] Simpan QRIS ini? [Y/n] Y", YELLOW, f_bld),
 ("  [?] Nama simpan: TOKO CONTOH", YELLOW, f_bld),
 ("  [✓] Tersimpan sebagai \"TOKO CONTOH\"", GREEN, f_bld),
 ("", FG, f_reg),
 ("  ── Lalu pilih 2, isi nominal ──", YELLOW, f_bld),
 ("", FG, f_reg),
 ("  [?] Nominal (Rp): 25000", YELLOW, f_bld),
 ("  [?] Fee: [0] Tanpa  [1] Prompt  [2] Tetap  [3] %  → 0", YELLOW, f_bld),
 ("  [✓] QRIS Dinamis jadi — Rp25.000  •  CRC 22C6", GREEN, f_bld),
 ("      File: hasil/qris-toko-contoh-25000.png  (tanpa logo)", FG, f_reg),
 ("", FG, f_reg),
 ("  Catatan: perintah manual tetap ada buat otomasi / bot,", DIM, f_reg),
 ("  mis. qris-go-dinamis convert --amount 25000", DIM, f_reg),
 ("  tapi sehari-hari cukup pakai menu di atas.", DIM, f_reg),
]
tmp=Image.new("RGB",(10,10)); dd=ImageDraw.Draw(tmp)
maxw=max(dd.textlength(t,font=ft) for t,_,ft in SCREEN)
W=int(maxw)+32; H=LH*len(SCREEN)+32
img=Image.new("RGB",(W,H),BG); d=ImageDraw.Draw(img)
y=16
for t,c,ft in SCREEN:
    d.text((16,y),t,font=ft,fill=c); y+=LH
img.save(os.path.join(OUT,"terminal-menu-preview.png"))
txt="\n".join(t for t,_,_ in SCREEN)+"\n"
open(os.path.join(OUT,"terminal-menu-preview.txt"),"w",encoding="utf-8").write(txt)
print("saved",img.size, len(SCREEN), "baris")
