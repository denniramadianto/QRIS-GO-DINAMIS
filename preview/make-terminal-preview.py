# -*- coding: utf-8 -*-
"""Preview TERMINAL (CLI) QRIS-GO-DINAMIS.
Data contoh SINTETIS (bukan QRIS asli). Payload dinamis dihitung ulang
dengan CRC16-CCITT (poly 0x1021, init 0xFFFF) dan terverifikasi 22C6.
QR dibuat dari matriks QR nyata (qrcode.js vendored, EC M, 61 modul).
Menghasilkan: terminal-preview.txt + terminal-preview.png
"""
import json, os
from PIL import Image, ImageDraw, ImageFont

OUT = os.path.expanduser("~/workspace/qris-go-dinamis/preview")
os.makedirs(OUT, exist_ok=True)

STATIC = ("00020101021126660017ID.CO.EXAMPLE.WWW0118936000140000012345"
          "02120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID1020012345678"
          "0303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA610510110"
          "62070703A0163049BEC")
DYNAMIC = ("00020101021226660017ID.CO.EXAMPLE.WWW0118936000140000012345"
           "02120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID1020012345678"
           "0303UMI5204581253033605405250005802ID5911TOKO CONTOH6007JAKARTA"
           "61051011062070703A01630422C6")

def crc16(s):
    crc = 0xFFFF
    for ch in s:
        crc ^= ord(ch) << 8
        for _ in range(8):
            crc = ((crc << 1) ^ 0x1021) & 0xFFFF if crc & 0x8000 else (crc << 1) & 0xFFFF
    return f"{crc:04X}"

assert crc16(STATIC[:-4]) == STATIC[-4:] == "9BEC", "CRC statis salah"
assert crc16(DYNAMIC[:-4]) == DYNAMIC[-4:] == "22C6", "CRC dinamis salah"
assert len(STATIC) == 205 and len(DYNAMIC) == 214

# --- QR half-block dari matriks nyata ---
with open("/tmp/qr-matrix.json", encoding="utf-8") as f:
    q = json.load(f)
assert q["payload"] == DYNAMIC, "matriks QR bukan dari payload dinamis"
rows = q["rows"]; n = q["modules"]
assert n == 61 and len(rows) == 61 and all(len(r) == 61 for r in rows)
# verifikasi ulang: decode balik tidak mungkin tanpa decoder, tapi cek
# matriks punya finder pattern sudut kiri atas yang benar
assert rows[0][:7] == "1111111" and rows[1][:7] == "1000001" and rows[6][:7] == "1111111"

def half_block(r1, r2):
    out = []
    for a, b in zip(r1, r2):
        if a == "1" and b == "1": out.append("\u2588")
        elif a == "1": out.append("\u2580")
        elif b == "1": out.append("\u2584")
        else: out.append(" ")
    return "".join(out)

QR_LINES = []
for i in range(0, n, 2):
    top = rows[i]
    bot = rows[i + 1] if i + 1 < n else "0" * n
    QR_LINES.append("    " + half_block(top, bot) + "    ")  # quiet zone 4 spasi
# QR_LINES: lebar 4+61+4 = 69 karakter

def wrap(s, w=69):
    return [s[i:i + w] for i in range(0, len(s), w)]

def hline(s):
    return "║ " + s.ljust(65) + " ║"

SCREEN = []
SCREEN += [
    "╔" + "═" * 67 + "╗",
    hline("QRIS-GO-DINAMIS  •  CLI v1.0  •  Go"),
    hline("Static → Dynamic  •  web: localhost:8080"),
    hline("Termux / Windows / Linux / Mac"),
    "╚" + "═" * 67 + "╝",
    "",
    "$ qris-go-dinamis --help",
    "  parse     Baca & tampilkan data QRIS",
    "  convert   Ubah statis → dinamis (+ nominal / fee)",
    "  saved     Lihat QRIS tersimpan",
    "  web       Jalankan web lokal di localhost:8080",
    "",
    "$ qris-go-dinamis parse",
    "[?] Tempel payload QRIS (atau --image qris.png):",
    "    00020101021126660017ID.CO.EXAMPLE.WWW011893600014...",
    "    * kamera hanya di web, bukan di terminal",
    "",
    "[✓] QRIS berhasil dibaca  •  CRC Valid (9BEC)",
    "    Merchant   : TOKO CONTOH",
    "    Kota       : JAKARTA",
    "    Kode Pos   : 10110",
    "    MCC        : 5812  Restaurant / Eating Places",
    "    Mata Uang  : IDR (360)",
    "    Mode       : Static (11)",
    "    Issuer     : ID.CO.EXAMPLE.WWW",
    "    NMID       : ID1020012345678  •  Kriteria: UMI",
    "    Tag 62     : 07 Terminal Label = A01",
    "               (tag 62 lengkap tampil di web: bill, store,",
    "                terminal, purpose, dll — bila ada di payload)",
    "",
    "[?] Simpan QRIS ini? [Y/n] Y",
    "[?] Nama simpan: TOKO CONTOH",
    "[✓] Tersimpan sebagai \"TOKO CONTOH\"",
    "",
    "$ qris-go-dinamis convert --amount 25000",
    "[?] Nominal (Rp): 25000",
    "[?] Mode: [1] Dinamis  [2] Statis  → 1",
    "[?] Fee/tip: [0] Tanpa  [1] Prompt  [2] Tetap  [3] %  → 0",
    "",
    "── Hasil: QRIS Dinamis ──",
]
SCREEN += QR_LINES
SCREEN += [
    "    TOKO CONTOH",
    "    Rp25.000",
    "    Mode: Dynamic (12)  •  Fee: Rp0  •  CRC: 22C6 ✓",
    "    Payload dinamis (214 karakter):",
]
for wline in wrap(DYNAMIC, 65):
    SCREEN.append("    " + wline)
SCREEN += [
    "    File: hasil/qris-toko-contoh-25000.png  (tanpa logo)",
    "          hasil/qris-toko-contoh-25000.svg  (tanpa logo)",
    "",
    "$ qris-go-dinamis saved",
    "┌────┬────────────────┬───────────────┬──────────┬────────┬───────────┐",
    "│ No │ Nama Simpan    │ Merchant      │ Kota     │ Mode   │ Disimpan  │",
    "├────┼────────────────┼───────────────┼──────────┼────────┼───────────┤",
    "│ 1  │ TOKO CONTOH    │ TOKO CONTOH   │ JAKARTA  │ Static │ 29 Nov 26 │",
    "│ 2  │ WARUNG BUDI    │ Warung Budi   │ Bandung  │ Static │ 28 Nov 26 │",
    "│ 3  │ TOKO KELONTONG │ Toko Kelontong│ Jakarta  │ Static │ 27 Nov 26 │",
    "└────┴────────────────┴───────────────┴──────────┴────────┴───────────┘",
    "  [1] Pakai  [2] Hapus  [0] Kembali",
    "  > 2  →  pilih No. 3",
    "  [?] Hapus \"TOKO KELONTONG\"? [y/N] y",
    "  [✓] \"TOKO KELONTONG\" dihapus.",
    "",
    "  Catatan: di terminal cukup QRIS-nya saja — tanpa logo/kartu.",
    "  Logo hanya untuk file PNG/SVG (web & --logo). Data hanya",
    "  tersimpan lokal di data/saved-qris.json, tidak dikirim",
    "  ke server. Payload di atas SINTETIS (TOKO CONTOH), bukan",
    "  QRIS asli — tidak bisa dipakai bayar.",
]

text = "\n".join(SCREEN)
with open(os.path.join(OUT, "terminal-preview.txt"), "w", encoding="utf-8") as f:
    f.write(text + "\n")
print(text)
print(f"\n[txt tersimpan] {len(SCREEN)} baris, lebar maks {max(len(l) for l in SCREEN)} karakter")
print(f"[CRC] statis {STATIC[-4:]} OK, dinamis {DYNAMIC[-4:]} OK, QR {n}x{n} EC M")

# ---------- render PNG (pola make-preview.py) ----------
FONT = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
FONTB = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"
SIZE, LH = 16, 21
f_reg = ImageFont.truetype(FONT, SIZE)
f_bld = ImageFont.truetype(FONTB, SIZE)

BG = (13, 17, 23)
FG = (230, 237, 243)
DIM = (139, 148, 158)
CYAN = (34, 211, 238)
GREEN = (63, 185, 80)
YELLOW = (210, 153, 34)
RED = (248, 81, 73)
WHITE = (255, 255, 255)
BLACK = (0, 0, 0)

QR_START = SCREEN.index(QR_LINES[0])
QR_END = QR_START + len(QR_LINES)  # eksklusif

def line_style(idx, line):
    if line.startswith(("╔", "╚")) or (line.startswith("║") and line.endswith("║")):
        return CYAN, f_bld
    if line.startswith("[✓]") or line.startswith("  [✓]"):
        return GREEN, f_bld
    if line.startswith("[?]"):
        return YELLOW, f_bld
    if line.startswith("    TOKO CONTOH") or line.startswith("    Rp25.000"):
        return FG, f_bld
    if line.startswith("│ No") or line.startswith("  │ No"):
        return YELLOW, f_bld
    if line.startswith(("┌", "└", "├", "  ┌", "  └", "  ├")):
        return DIM, f_reg
    if line.startswith("$ "):
        return CYAN, f_bld
    if line.startswith("── "):
        return YELLOW, f_bld
    if line.startswith("  Catatan:"):
        return DIM, f_reg
    return FG, f_reg

tmp = Image.new("RGB", (10, 10))
d = ImageDraw.Draw(tmp)
maxw = 0
for ln in SCREEN:
    _, font = line_style(0, ln)
    maxw = max(maxw, d.textlength(ln, font=font))
W = int(maxw) + 48
H = LH * len(SCREEN) + 32
img = Image.new("RGB", (W, H), BG)
d = ImageDraw.Draw(img)
y = 16
for idx, ln in enumerate(SCREEN):
    color, font = line_style(idx, ln)
    if QR_START <= idx < QR_END:
        # QR: kotak putih + glif blok hitam → gambar QR yang bisa di-scan
        w = d.textlength(ln, font=f_reg)
        d.rectangle([16, y, 16 + w, y + LH], fill=WHITE)
        d.text((16, y), ln, font=f_reg, fill=BLACK)
    else:
        d.text((16, y), ln, font=font, fill=color)
    y += LH
img.save(os.path.join(OUT, "terminal-preview.png"))
print(f"[png tersimpan] {W}x{H}")
