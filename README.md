# QRIS-GO-DINAMIS

Ubah QRIS **statis** jadi **dinamis** — lokal, tanpa server, tanpa akun.
Satu binary Go, jalan di Termux (Android), Windows, Linux, dan Mac.

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8) ![Lisensi](https://img.shields.io/badge/lisensi-MIT-green)

## Apa ini?

Kamu punya QRIS statis (pembeli isi nominal sendiri). Alat ini:

1. **Baca** QRIS dari kamera (web), upload gambar, atau tempel teks payload.
2. **Tampilkan** semua datanya: merchant, kota, kode pos, MCC, mata uang, issuer/NMID, tag 62, CRC.
3. **Ubah** merchant, kota, kode pos, nominal, fee/tip, dan tag 62.
4. **Compile ulang** jadi QRIS dinamis (nominal tetap) — plus logo, cetak A5/A6, dan tabel tersimpan.

## Apa yang BUKAN

- **Bukan payment gateway.** Alat ini tidak menerima pembayaran.
- **Tidak mengecek status pembayaran.** Tidak ada API acquirer; tidak bisa tahu apakah seseorang sudah bayar.
- **Tidak menerbitkan QRIS baru.** QRIS hanya bisa didapat dari bank / acquirer resmi (DANA, GoPay, bank, dll). Alat ini hanya menulis ulang *string payload* QRIS yang sudah kamu punya.
- **Hanya untuk QRIS milik sendiri.** Jangan pakai QRIS orang lain tanpa izin — itu penipuan.

## Instalasi

### 1. Instal Go

Butuh Go 1.23 atau lebih baru.

- **Termux (Android):** `pkg install golang`
- **Windows / Mac:** unduh dari <https://go.dev/dl/>
- **Linux (Debian/Ubuntu):** `sudo apt install golang-go` (atau unduh dari go.dev)

Cek: `go version` — harus tampil `go1.23` atau lebih baru.

### 2. Build

```bash
git clone https://github.com/denniramadianto/qris-go-dinamis.git
cd qris-go-dinamis
go mod tidy
go build -o qris-go-dinamis ./cmd/qris-go-dinamis
```

Binary `qris-go-dinamis` ada di folder repo. Tidak perlu instal apa pun lagi — 1 file, langsung jalan.

### Cross-compile (untuk mesin lain)

```bash
# Windows 64-bit (dari Linux/Mac)
GOOS=windows GOARCH=amd64 go build -o qris-go-dinamis.exe ./cmd/qris-go-dinamis

# Linux ARM64 (mis. Termux di HP lain / Raspberry Pi)
GOOS=linux GOARCH=arm64 go build -o qris-go-dinamis ./cmd/qris-go-dinamis

# Mac Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o qris-go-dinamis ./cmd/qris-go-dinamis
```

## Cara pakai — CLI menu interaktif (cara utama)

Jalankan tanpa argumen apa pun:

```bash
./qris-go-dinamis
```

Muncul menu seperti ini:

```
╔════════════════════════════════════════════════╗
║ QRIS-GO-DINAMIS  •  CLI v1.0  •  Go            ║
║ Static → Dynamic  •  web: localhost:8080       ║
║ Termux / Windows / Linux / Mac                 ║
╚════════════════════════════════════════════════╝
  > 1. Baca QRIS Baru
    2. Buat QRIS Dinamis
    3. QRIS Tersimpan
    4. Cetak / Standee
    5. Export / Import
    6. Web Lokal
    7. Keluar
    tempel payload / file gambar
↑↓ pilih • Enter buka
1-7 loncat • q keluar
```

Pilih dengan **panah ↑ ↓ lalu Enter**, atau **ketik angka 1–7 + Enter**.
Setelah tiap aksi selesai, kamu kembali ke menu utama.

> **Layar HP sempit?** Menu menyesuaikan lebar terminal — label dibuat
> pendek, deskripsi hanya 1 baris di bawah item yang dipilih, dan header
> mengecil mengikuti layar. QR teks butuh lebar 69 kolom; kalau layar
> terlalu sempit, QR tidak dipaksa tampil (akan rusak) — file PNG-nya
> tetap disimpan di `hasil/` dan path-nya ditampilkan, jadi buka file
> itu atau pakai web untuk scan.

### Menu 1 — Baca QRIS Baru

- Tempel **payload teks** QRIS, lalu Enter.
- Atau ketik **path file gambar** (mis. `qris.png`) — QR di gambar dibaca otomatis.
- Kamera **tidak ada** di terminal — kamera hanya ada di web (menu 6).
- Kalau QRIS valid, tampil data lengkap + CRC Valid, lalu ditanya:

```
[?] Simpan QRIS ini? [Y/n] Y
[?] Nama simpan: TOKO CONTOH
[✓] Tersimpan sebagai "TOKO CONTOH"
```

Nama default = nama merchant. Kalau nama sudah dipakai, ditanya mau timpa atau ganti nama.

### Menu 2 — Buat QRIS Dinamis (ubah data)

Harus sudah ada QRIS yang dibaca (menu 1 atau menu 3). Setiap field ditanya
satu-satu, nilai lama tampil di `[kurung]` — **Enter = pakai nilai lama**,
ketik baru = ganti:

```
[?] Merchant [TOKO CONTOH]: WARUNG BUDI
[?] Kota [JAKARTA]: BANDUNG
[?] Kode Pos [10110]:            ← Enter saja, tetap 10110
[?] Negara [ID]:
[?] MCC [5812]:
  MCC 5812 — Restoran
[?] Mode [1] Dinamis [2] Statis [1]: 1
[?] Nominal (Rp): 25000
[?] Fee [0] Tanpa [1] Prompt [2] Tetap [3] % [0]: 0
[?] Tag 62 - Terminal Label (A01): B02
```

Field yang bisa diubah: merchant (maks 25 karakter), kota (maks 15),
kode pos (maks 10 digit angka), negara (2 huruf), MCC (4 digit —
setelah diisi langsung tampil namanya, mis. `MCC 5812 — Restoran`),
mode Static/Dynamic, nominal (Rp1–Rp10.000.000), fee/tip
(tanpa / prompt / tetap / persen), tag 62 (Terminal/Bill/Store/dll —
ketik `-` untuk mengosongkan).

Daftar MCC lengkap (264 kode, ISO 18245, nama Bahasa Indonesia) ada di
web: di bawah field MCC tampil nama live saat ketik (mis. ketik `5812` →
`5812 — Restoran`), plus tombol **Lihat daftar MCC lengkap** dengan kotak
cari — klik satu item langsung mengisi field. Kode yang tidak ada di
daftar tampil "Kode tidak dikenal" tapi tetap bisa dipakai.

**Yang dikunci (tidak bisa diubah):** GUI, PAN, Merchant ID, NMID di tag
26–51. Itu identitas penerima uang — kalau diubah, uang masuk ke orang lain.

Hasilnya: QR tampil di terminal sebagai blok, plus merchant + nominal tebal
+ payload lengkap. File PNG + SVG tersimpan otomatis di `hasil/`
(tanpa logo di terminal). Di layar HP yang sempit (< 73 kolom) QR teks
tidak ditampilkan — yang tampil pesan + path file PNG-nya.

Setelah hasil tampil, kamu ditanya dulu sebelum kembali ke menu:

```
[?] Simpan hasil ini? [S]impan / [H]apus permanen [S]:
```

- **Enter / S = simpan** — file PNG + SVG di `hasil/` tetap ada.
- **H = hapus permanen** — kedua file hasil ini dihapus dari `hasil/`
  (tanpa trash, tanpa konfirmasi kedua). QRIS yang sedang dimuat di sesi
  tetap ada — masih bisa dicetak ulang (menu 4) atau diubah lagi (menu 2)
  sampai program ditutup.

### Menu 3 — QRIS Tersimpan

Daftar QRIS yang pernah disimpan (1 baris pendek per item, muat di
layar HP), bisa dicari (nama/merchant/kota), lalu pilih nomor untuk:

- **[1] Pakai** — muat QRIS itu, lalu bisa diubah lewat menu 2.
- **[2] Hapus** — selalu konfirmasi dulu: `Yakin hapus "TOKO CONTOH"?`
- **[3] Edit nama** — ganti nama simpan (nama duplikat ditolak).

### Menu 4 — Cetak / Standee

Pilih ukuran **A5 / A6 / Stiker**, lalu dibuat:

- `hasil/cetak-YYYYMMDD-HHMMSS.html` — buka di browser → Print / Save as PDF.
- `hasil/qris-<merchant>-<nominal>-cetak.png` — QR besar untuk cetakan.

Nominal di cetakan harus sama dengan nominal QR dinamis. Kalau harga
berubah, buat ulang cetakannya. **Uji scan setelah print.**

### Menu 5 — Export / Import

- **Export:** backup semua QRIS tersimpan ke `hasil/backup-qris-YYYYMMDD-HHMMSS.json` (1 file, bisa dibawa pindah HP).
- **Import:** baca file backup JSON, validasi dulu, lewati payload duplikat,
  lalu laporkan `Diimpor X, dilewati Y`.

### Menu 6 — Web Lokal

Server web jalan di `http://localhost:8080`. Tekan **Ctrl+C** untuk
kembali ke menu.

## Cara pakai — perintah manual (otomasi / bot)

Perintah manual tetap ada, tapi ini untuk skrip/bot — sehari-hari pakai menu.

```bash
# Bantuan
./qris-go-dinamis --help

# Parse: tempel payload, atau baca dari gambar
./qris-go-dinamis parse 00020101021126...
./qris-go-dinamis parse --image qris.png
echo 00020101021126... | ./qris-go-dinamis parse

# Convert: statis -> dinamis Rp25.000
echo 00020101021126... | ./qris-go-dinamis convert --amount 25000

# Convert + edit merchant/kota + fee tetap Rp1.000 + simpan PNG + logo
./qris-go-dinamis convert --amount 50000 --merchant "WARUNG BUDI" --city BANDUNG \
  --fee fixed:1000 --out hasil/qris.png --logo logo.png < payload.txt

# Convert + fee persen + ubah tag 62
./qris-go-dinamis convert --amount 50000 --fee percent:5 --tag62-07 B02

# Kembali ke statis (hapus nominal + fee)
./qris-go-dinamis convert --mode static

# QRIS tersimpan
./qris-go-dinamis saved
./qris-go-dinamis saved toko
./qris-go-dinamis saved load "TOKO CONTOH"
./qris-go-dinamis saved delete "TOKO CONTOH"   # minta konfirmasi bila interaktif

# Web lokal
./qris-go-dinamis web --port 8080
```

Flag `convert` lengkap:

| Flag | Arti |
|---|---|
| `--amount 25000` | Nominal Rp, wajib untuk Dynamic (1–10.000.000) |
| `--mode dynamic\|static` | Mode hasil (default: dynamic) |
| `--fee none\|prompt\|fixed:1000\|percent:5` | Fee/tip |
| `--merchant "WARUNG BUDI"` | Nama merchant (maks 25) |
| `--city BANDUNG` | Kota (maks 15) |
| `--postal 40115` | Kode pos (maks 10 digit) |
| `--country ID` | Kode negara (2 huruf) |
| `--mcc 5812` | Kode kategori merchant (4 digit) |
| `--tag62-07 B02` | Ubah sub-tag 62 (01–09); `-` untuk hapus |
| `--payload <string>` | Payload input (selain argumen/pipe) |
| `--out hasil/qris.png` | Simpan PNG ke path ini |
| `--logo logo.png` | Logo di tengah QR (hanya file PNG) |

## Cara pakai — web lokal (localhost:8080)

```bash
./qris-go-dinamis web --port 8080
# lalu buka http://localhost:8080 di browser HP / laptop
```

Web responsif **mobile-first**: di laptop 2 kolom, di HP 1 kolom,
tanpa scroll horizontal, tombol min 42px.

### Langkah 01 — Baca QRIS

- **Kamera:** tombol *Mulai Kamera* → *Ambil & Baca QR*. Browser yang
  mendukung BarcodeDetector membaca QR langsung di HP; bila tidak, satu
  frame dikirim ke server lokal (`/api/decode`) — tetap di perangkat ini.
- **Upload Gambar:** drag foto QRIS atau klik pilih file (PNG/JPEG).
- **Teks Payload:** tempel payload + *Load QRIS*. Jumlah karakter dihitung,
  pesan sukses/gagal + alasan validator tampil jelas.

Setelah load sukses, kamu otomatis dipindah ke **02 Lihat**, dan di sana
muncul prompt **"Simpan QRIS ini?"** + field nama.

Navigasi web memakai **menu hamburger ☰** di kiri atas (header nempel):
klik hamburger → sidepanel geser dari kiri berisi 01 Baca QRIS, 02 Lihat
Data, 02b Ubah Data, 03 Hasil QRIS, 04 QRIS Tersimpan (dengan jumlah),
05 Cetak / Standee. Hanya **satu kartu tampil** dalam satu waktu — klik
menu untuk pindah kartu. Tutup panel lewat tombol ✕, ketuk area gelap,
atau Esc. Alur otomatis tetap jalan: habis Load → 02 Lihat, habis
Generate → 03 Hasil, klik Pakai di Tersimpan → 02 Lihat, Reset → 02b Ubah.

### Langkah 02 — Lihat & Ubah

- **02 Lihat:** tabel lengkap — merchant, kota/kode pos, mata uang,
  MCC + nama kategori, issuer, NMID, nominal, fee, CRC Valid/Invalid,
  tag 62 lengkap (Bill/Store/Terminal/dll), raw TLV.
- **02b Ubah:** form terisi otomatis. PAN/NMID tampil tapi **disabled**
  (terkunci). Batas sama seperti terminal: merchant 25, kota 15,
  kode pos 10 digit, nominal maks Rp10.000.000.
- **MCC:** di bawah field tampil nama live (`5812 — Restoran`); tombol
  **Lihat daftar MCC lengkap** membuka panel daftar yang bisa dicari —
  klik item langsung mengisi field.
- **Tag 62 (opsional):** default **tidak dicentang** — field Tag 62
  tersembunyi dan Tag 62 asli dipertahankan apa adanya saat Generate.
  Centang **Ubah Tag 62 (opsional)** untuk menampilkan 9 field lengkap
  (01 Bill, 02 Mobile, 03 Store, 04 Loyalty, 05 Reference, 06 Customer,
  07 Terminal, 08 Purpose, 09 Additional Data), masing-masing terisi
  nilai asli + teks bantuan. Field yang dikosongkan = sub-tag itu dihapus.
  Uncentang lagi = perubahan Tag 62 dibuang.

### Langkah 03 — Hasil

QR besar (PNG dari server), merchant + nominal besar, fee/total,
payload box + **Copy**, **Download PNG**, **Download SVG**,
**Bagikan WhatsApp**, **Cetak A5/A6**.

- **Logo:** centang "Tambah logo di tengah QR" — logo PNG di tengah
  ~22% lebar QR dengan padding putih, error-correction naik ke Q
  supaya tetap bisa di-scan. Logo hanya berlaku untuk file gambar,
  bukan tampilan terminal.
- **Bagikan WhatsApp:** hanya mengirim **teks** lewat `wa.me` — wa.me
  tidak bisa melampirkan gambar. Untuk kirim gambar QR, download PNG
  lalu lampirkan manual, atau pakai Share Sheet di HP.

### Langkah 04 — Tersimpan

Kolom cari live (nama/merchant/kota), filter mode Static/Dynamic,
kartu per QRIS + **Pakai / Edit nama / Hapus** (hapus pakai konfirmasi),
**Export JSON / Import JSON** (validasi dulu, lewati duplikat payload,
laporan `Diimpor X, dilewati Y`).

### Langkah 05 — Cetak / Standee

Template A5/A6/Stiker: QR besar + merchant + nominal + logo.
Tombol **Print / Save as PDF** memakai print browser.

### API JSON (untuk web & bot)

| Endpoint | Arti |
|---|---|
| `POST /api/parse` | `{payload}` → data lengkap |
| `GET /api/mcc` | Daftar MCC lengkap `[{code, name}]` terurut kode |
| `POST /api/convert` | `{payload, amount, mode, fee, ...}` → payload baru |
| `POST /api/decode` | multipart `image` → payload dari gambar |
| `GET /api/saved?q=&mode=` | Daftar tersimpan (+ cari/filter) |
| `POST /api/saved` | Simpan `{name, payload, source}` |
| `PATCH /api/saved` | Edit nama `{old, new}` |
| `DELETE /api/saved?name=` | Hapus |
| `GET /api/qr?payload=...&size=512` | QR PNG |
| `GET /api/qr-svg?payload=...` | QR SVG |
| `GET /api/saved/export` | Backup JSON |
| `POST /api/saved/import` | Import JSON |

### PWA (Add to Home Screen)

Web menyertakan manifest + service worker minimal supaya bisa
**Add to Home Screen** di HP. Perlu dicatat jujur: **PWA bukan
pengganti server** — server Go tetap harus jalan di `localhost:8080`,
karena parse/convert/decode/simpan dikerjakan server.

## Penyimpanan — data/saved-qris.json

QRIS yang disimpan ada di **`data/saved-qris.json`** di folder tempat
binary dijalankan (bukan di repo). Isinya: **payload ASLI** (bukan hasil
convert) + metadata (merchant, kota, kode pos, MCC, issuer, NMID,
kriteria, mode, tanggal simpan, sumber kamera/upload/teks, last used).

> ⚠️ **File ini SENSITIF.** Isinya ada PAN dan NMID — identitas penerima
> uang. Folder `data/` dan `hasil/` sudah masuk `.gitignore` dan
> **tidak boleh di-commit ke GitHub**. Backup = copy file itu.
> Jangan bagikan file backup sembarangan.

## Contoh — payload SINTETIS (bukan QRIS asli)

Semua contoh di repo ini memakai payload **sintetis TOKO CONTOH**
(dari panduan publik, tidak bisa dipakai bayar):

Statis (205 karakter, CRC `9BEC`):

```
00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC
```

Dinamis Rp25.000 tanpa fee (214 karakter, CRC `22C6`):

```
00020101021226660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605405250005802ID5911TOKO CONTOH6007JAKARTA61051011062070703A01630422C6
```

Uji sendiri:

```bash
echo 00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC | ./qris-go-dinamis convert --amount 25000
```

Hasilnya harus payload dinamis di atas, persis 214 karakter.

## Batasan & FAQ

**Apakah QRIS hasil convert langsung bisa dipakai terima bayar?**
Bisa — *kalau* payload asalnya QRIS milikmu yang valid. Alat ini hanya
menulis ulang string; uang tetap masuk ke rekening/NMID di payload itu.
Cek dulu dengan nominal kecil sebelum dipakai di kasir.

**Kenapa PAN/NMID tidak bisa diubah?**
Karena itu identitas penerima uang. Mengubahnya = uang masuk ke orang lain.

**Kenapa nominal maks Rp10.000.000?**
Itu batas yang dipakai referensi idlocalhost.com/qris. Batas asli
tergantung acquirer/bank — alat ini tidak tahu batas acquirer kamu.

**Apakah data saya dikirim ke mana-mana?**
Tidak. Web jalan di `localhost`, CLI jalan lokal, tidak ada telemetri,
tidak ada akun.

**Apakah bisa cek apakah pembeli sudah bayar?**
Tidak. Itu butuh API resmi acquirer/bank. Lihat `RISET.md` bagian batasan.

**Kenapa kamera tidak ada di terminal?**
Terminal tidak punya akses kamera. Kamera hanya di web (browser HP).

## Menjalankan test

```bash
go vet ./...
go test ./...
```

Test memakai **hanya** payload sintetis TOKO CONTOH di atas
(CRC 9BEC/22C6, parse, convert Rp25.000 persis, round-trip,
validator gagal untuk CRC salah, batas merchant/kota/kode pos).

## Lisensi

MIT — lihat `LICENSE`. Riset latar belakang ada di `RISET.md`.
