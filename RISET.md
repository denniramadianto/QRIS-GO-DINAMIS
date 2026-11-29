# RISET — QRIS-GO-DINAMIS

Dokumentasi riset di balik repo ini: referensi yang dibedah, temuan live
test, perbandingan fitur, dan keputusan desain. Ditulis 29 November 2026.

> **Catatan kejujuran:** bagian "Terverifikasi" berarti benar-benar
> diamati/dijalankan saat riset. Bagian "Belum terverifikasi" berarti
> dugaan, klaim pihak ketiga, atau belum sempat diuji — jangan
> perlakukan sebagai fakta.

## 1. Referensi yang dibedah

### 1.1 verssache/qris-dinamis — https://github.com/verssache/qris-dinamis

Dibedah 29 Nov 2026: dibaca via browser + clone dan baca source langsung.

- **Status saat dibedah:** publik, lisensi MIT, 571 stars, 126 forks,
  dibuat 2020-11-05, commit `397127b7` (yang teramati 29 Nov 2026).
- **Stack:** TypeScript, React 19, Vite, Tailwind. `package.json`
  `qris-dinamis` v2.0.0; dependensi `jsqr`, `qrcode`, `react`,
  `react-dom`; Node >= 18. Script `dev` (localhost:5173), `build`,
  `preview`, `cli` (`tsx src/cli.ts`).
- **Core** (`src/core/`, ~355 baris: parser/converter/validator/crc16/types):
  TLV = Tag(2)-Length(2)-Value, tag 26–51 dan 62 di-parse rekursif.
  - Convert: tag `01` `11` statis → `12` dinamis; sisip tag `54` amount
    sebelum tag `58`; fee opsional `55`=`02`+`56` fixed atau
    `55`=`03`+`57` persen; tag `54/55/56/57/63` di-drop lalu disisip ulang;
    CRC16-CCITT (poly `0x1021`, init `0xFFFF`) dihitung ulang jadi tag `63`.
  - Validator: diawali `000201`, panjang minimum, CRC cocok, tag wajib
    `00,01,52,53,58,59,60,63`, tag `01` harus `11`/`12`, minimal satu
    Merchant Account Info tag 26–51.
  - Parser: merchant/kota/kode pos, MCC, mata uang, amount, tip indicator
    (`55` `01`=prompt, `02`=fixed, `03`=persen), issuer/GUI, merchant ID,
    kriteria, additional data (tag 62), CRC, raw TLV.
- **Web** (`src/web/App.tsx` + komponen): input paste teks, drag-drop
  gambar, upload gambar (decode pakai jsQR via canvas), paste screenshot
  Ctrl+V, **scan kamera live** via `getUserMedia` (facingMode environment)
  → validasi live → QRISInfo + ConvertForm → hasil.
  QRISInfo: merchant, kota, kode pos, issuer (GUI tag 26 pertama),
  badge Static kuning / Dynamic hijau, peta MCC hanya ~13 kode
  (mis. 5812 Restaurant), mata uang 360=IDR / 840=USD, amount bila dinamis.
  ConvertForm: amount Rp wajib min 1; fee None/Fixed/Percent; bila sudah
  dinamis, form diganti notice hijau "sudah dinamis Rp …".
  QRISResult: QR canvas 280px, EC M, margin 2, merchant + Rp besar,
  baris fee, payload mentah di kotak scroll, Copy String, Download QR PNG
  (`qris-dynamic-<merchant>.png`). Header: toggle dark/light ikut sistem,
  link GitHub, badge v2.0.
- **CLI** (`src/cli.ts`, 74 baris): banner → tanya string QRIS → validasi
  (tidak valid = cetak error, exit 1) → cetak merchant/kota/metode/mata uang
  → bila sudah dinamis, berhenti dan tampilkan amount → tanya nominal →
  tanya fee y/n lalu f/p → cetak **payload string saja**.
  **Tidak ada** gambar QR di terminal, tidak ada file tersimpan, tidak ada flag/argumen.
- **Tidak ada di verssache:** edit nama merchant/kota/kode pos, riwayat/
  tersimpan, batch, edit tag 62, backend/server. README menyebut legacy
  `qris.php`, tapi file itu **tidak ada** di clone yang diamati 29 Nov 2026.

### 1.2 idlocalhost.com/qris — https://idlocalhost.com/qris

Dibedah 29 Nov 2026: dibaca via browser + dijelajahi live di browser
cloud (2 sesi, payload sintetis, tanpa pembayaran/download/copy).

- **Terverifikasi dari live test:**
  - Judul "QRIS Dynamic Generator", H1 "Buat QRIS Dinamis", header logo
    "Q" / "QRIS Dynamic" / "QRIS Generator", badge "Full dibuat dengan AI",
    tanpa nav, tanpa login/paywall, hanya teks footer.
  - Peringatan kuning anti-penyalahgunaan: dilarang pakai nama
    organisasi/brand/donasi/masjid/gereja tanpa izin.
  - Langkah 01 "QRIS Original": drag foto ke kotak dashed atau klik pilih
    foto, label "Diproses langsung di browser"; ATAU field manual
    "QRIS Payload" dengan penghitung karakter dan placeholder
    `00020101021226...`; tombol "Load QRIS". Ini **upload foto, bukan
    kamera live** — tidak ada tombol kamera/scan yang ditemukan.
  - Langkah 02 tersembunyi sampai Load sukses. Setelah load payload
    sintetis (205 karakter), pesan sukses: "QRIS berhasil dibaca.
    Silakan atur data merchant dan nominal." Field terisi otomatis:
    Merchant Name `11 / 25` = "TOKO CONTOH", maks 25; City Name
    `7 / 15` = "JAKARTA", maks 15; Postal Code `5 / 10` = "10110",
    opsional, angka saja, maks 10; Nominal Pembayaran opsional,
    maks Rp10.000.000, placeholder "Kosongkan jika nominal tidak
    ditentukan", kosong = tanpa nominal tetap, terisi = jadi dinamis;
    Biaya Layanan opsional, dropdown "Tanpa biaya" (default) /
    "Nominal tetap" / "Persentase" + field "Nilai biaya" (nonaktif bila
    "Tanpa biaya"). Tidak ada field tip terpisah, **tidak ada**
    field Bill Number / Terminal Label / additional-data di Langkah 02.
  - Tombol "Generate QRIS"; sukses "QRIS berhasil dibuat."
  - Langkah 03 "Preview": gambar QR + ringkasan Merchant / Kota /
    Kode Pos / Nominal ("Tidak ditentukan" pada uji nominal kosong) /
    Biaya "Rp 0" / Total "Sesuai nominal pembayaran"; kotak
    "ORIGINAL PAYLOAD"; tombol hasil persis "Copy" (abu-abu) dan
    "Download" (hijau).
  - **Tidak ditemukan:** kamera live, riwayat, merchant tersimpan,
    cari/filter, akun/menu, link eksternal.
- **Tidak terverifikasi penuh (jangan jadikan patokan):** bagian
  "Cara Kerja / 3 Langkah Mudah" dan FAQ sempat muncul di pemuatan
  pertama 09:43 WIB, lalu **tidak muncul lagi** di dua reload
  09:44–09:45 WIB. Isi FAQ yang sempat terekam: memakai data merchant
  asli, nominal Rp1 sampai batas provider, merchant/kota/kode pos bisa
  diubah, semua proses di browser tanpa data dikirim/disimpan ke server.
  Karena tidak stabil tampil, klaim ini dicatat sebagai **belum
  terverifikasi permanen**.

### 1.3 Perbedaan kunci kedua referensi

| Aspek | verssache | idlocalhost |
|---|---|---|
| Edit merchant/kota/kode pos | **Tidak bisa** | **Bisa** |
| Kamera live | **Bisa** (`getUserMedia`) | Tidak (upload foto saja) |
| Paste teks / Ctrl+V | Bisa | Bisa (paste teks) |
| Tampil issuer / MCC / validasi lengkap | Bisa | Sebagian (ringkasan) |
| Fee/tip | None / Fixed / Percent | Tanpa biaya / Tetap / Persen |
| Hasil | QR + Copy + Download PNG | QR + Copy + Download |
| CLI | Ada (74 baris, perintah manual) | Tidak ada |
| Tersimpan / riwayat | Tidak ada | Tidak ada |
| Backend / server | Tidak ada (frontend saja) | Tidak ada (klaim proses di browser) |

## 2. Live test — payload sintetis

Sumber payload: contoh publik dari panduan DevindTools (ditemukan via
pencarian web 29 Nov 2026), dinyatakan **sintetis / tidak bisa dipakai
checkout**. Dipakai hanya sebagai data uji.

### 2.1 Statis → dinamis (terverifikasi dengan Python + Go)

Statis, 205 karakter, CRC `9BEC` (dihitung ulang, cocok):

```
00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC
```

Parse TLV statis (terverifikasi): `00`=01, `01`=11, `26` GUI
`ID.CO.EXAMPLE.WWW` + PAN `936000140000012345` + Merchant ID
`000123456789` + kriteria `UMI`, `51` GUI `ID.CO.QRIS.WWW` + NMID
`ID1020012345678` + `UMI`, `52`=5812, `53`=360, `58`=ID,
`59`=TOKO CONTOH, `60`=JAKARTA, `61`=10110, `62`=`0703A01`
(sub-tag 07 Terminal Label = A01), `63`=9BEC.

Dinamis Rp25.000 tanpa fee, 214 karakter, CRC `22C6` (dihitung ulang,
cocok dengan contoh dinamis publik DevindTools untuk nominal 25000):

```
00020101021226660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605405250005802ID5911TOKO CONTOH6007JAKARTA61051011062070703A01630422C6
```

Konstruksi terverifikasi: tag `01` → `12`, tag `54`=`25000` disisip
sebelum tag `58`, CRC16-CCITT (0x1021 / 0xFFFF) dihitung ulang atas
body + `6304`. QR yang dihasilkan dari payload ini: 61 modul,
EC M (encoder `qrcode-generator` di preview; di repo ini
`skip2/go-qrcode`).

### 2.2 Yang diuji di repo ini (terverifikasi, `go test`)

- CRC statis 9BEC dan dinamis 22C6.
- Parse statis: semua field di atas.
- Convert statis → dinamis Rp25.000 menghasilkan payload dinamis
  **persis** (214 karakter), lalu parse balik (round-trip).
- Fee fixed (`55`=`02`+`56`), prompt (`55`=`01`), persen
  (`55`=`03`+`57`), dan kembali ke statis (hapus 54 + fee).
- Edit merchant/kota/kode pos/tag 62; field terkunci PAN/NMID
  tidak berubah.
- Validator menolak: awalan salah, payload terlalu pendek,
  CRC salah, mode bukan 11/12, tag wajib hilang.
- Batas: merchant >25, kota >15, kode pos huruf / >10 digit,
  nominal 0 / >10jt / bukan angka — semua ditolak.
- Store: simpan, duplikat nama ditolak, cari/filter, rename,
  hapus, reload dari disk, import (duplikat payload dilewati).

### 2.3 Belum terverifikasi

- **Alur bayar end-to-end dengan QRIS asli.** Repo ini tidak pernah
  memakai QRIS asli (sesuai permintaan user 29 Nov 10:29 WIB, QRIS asli
  tidak boleh masuk repo). QRIS hasil convert *seharusnya* bisa dibayar
  bila payload asalnya valid — tapi itu belum dibuktikan dengan
  pembayaran nyata di repo ini. Uji dengan nominal kecil dulu.
- **Decode kamera di semua browser HP.** BarcodeDetector hanya ada di
  browser Chromium modern; fallback kirim frame ke server lokal sudah
  dibuat, tapi belum diuji di semua HP.
- **Batas nominal acquirer.** Rp10.000.000 mengikuti referensi
  idlocalhost; batas sebenarnya tergantung bank/acquirer masing-masing
  dan belum diverifikasi ke acquirer mana pun.
- **Cetak PDF Go (gofpdf).** Sengaja V2 — V1 memakai HTML cetak +
  Print/Save-as-PDF browser, yang sudah terverifikasi polanya.
- **Scan QR hasil print di semua printer/kertas.** Perlu uji scan
  setelah print (sudah ditulis sebagai catatan di UI).

## 3. Perbandingan — QRIS-GO-DINAMIS vs referensi

| Fitur | verssache | idlocalhost | **QRIS-GO-DINAMIS** |
|---|---|---|---|
| Baca: kamera | ✅ | ❌ | ✅ web |
| Baca: upload gambar | ✅ | ✅ | ✅ web + CLI `--image` |
| Baca: teks payload | ✅ | ✅ | ✅ web + CLI |
| Tampil data lengkap + tag 62 | ✅ | sebagian | ✅ |
| Edit merchant/kota/kode pos | ❌ | ✅ | ✅ web + terminal |
| Edit tag 62 | ❌ | ❌ | ✅ |
| Fee/tip (prompt/fixed/persen) | ✅ | sebagian | ✅ |
| Mode Static ↔ Dynamic | ✅ | ✅ | ✅ |
| CLI | perintah manual | ❌ | **menu interaktif + perintah manual** |
| QR di terminal | ❌ | — | ✅ blok terminal |
| Logo di QR | ❌ | ❌ | ✅ (file PNG, EC Q) |
| Download PNG / SVG | PNG | Download | ✅ PNG + SVG |
| Share WhatsApp | ❌ | ❌ | ✅ teks (wa.me; gambar tidak bisa dilampirkan — dijelaskan di UI) |
| Cetak A5/A6/stiker + PDF | ❌ | ❌ | ✅ HTML cetak + Print/Save-as-PDF |
| QRIS tersimpan + cari/filter | ❌ | ❌ | ✅ + edit nama + hapus |
| Backup Export/Import JSON | ❌ | ❌ | ✅ |
| PWA (Add to Home Screen) | ❌ | ❌ | ✅ V2 (server tetap wajib jalan) |
| Bahasa / runtime | TS + Node | Web (AI) | **Go, 1 binary** |
| Mobile-friendly | (web React) | (web) | ✅ responsif, HP 1 kolom |

## 4. Keputusan desain

1. **Go, 1 binary.** Dipilih user 29 Nov 2026 (sebelumnya sempat
   diusulkan Node tanpa dependensi seperti CLI eSIM, tapi user memilih
   Go). Alasan: cross-compile ke Android/arm64, Windows, Linux, Mac;
   server HTTP bawaan; tidak perlu runtime terinstal di mesin penerima.
   Konsekuensi: toolchain Go harus diinstal untuk build (di VM ini
   `~/go/go/bin/go`, go1.27.4); library decode QR di Go lebih sedikit
   daripada di JS.
2. **Stdlib sebisa mungkin + 3 library populer berlisensi MIT:**
   `skip2/go-qrcode` (generate QR PNG/SVG/terminal),
   `makiuchi-d/gozxing` (decode QR dari gambar PNG/JPEG di server),
   `golang.org/x/term` (raw terminal untuk navigasi panah; fallback
   menu angka bila bukan TTY). Tidak ada framework web.
3. **Web responsif mobile-first.** Syarat dari user 29 Nov 10:20 WIB
   (preview mobile portrait 420px): desktop 2 kolom, HP 1 kolom,
   tanpa scroll horizontal, tombol min 42px, tabel tersimpan jadi kartu
   per item di HP.
4. **Menu terminal sebagai cara utama.** Syarat dari user 29 Nov 10:22
   WIB (preview terminal-menu): jalankan tanpa argumen → 7 menu,
   navigasi panah ↑↓ + Enter atau ketik angka (seperti menu eSIM IOH).
   Perintah manual tetap ada, tapi hanya untuk otomasi/bot.
   Edit di terminal memakai nilai lama di `[kurung]`, Enter = pakai lama.
5. **Field terkunci: GUI/PAN/Merchant ID/NMID.** Itu identitas penerima
   uang. Bisa dilihat, tidak bisa diubah — di web (disabled) maupun
   terminal. Ini keputusan sadar, bukan kekurangan.
6. **Penyimpanan lokal saja.** `data/saved-qris.json` di folder binary
   dijalankan, berisi payload ASLI + metadata. Sensitif (PAN/NMID) →
   masuk `.gitignore`, tidak pernah di-commit, README memperingatkan.
   Backup = copy file itu (1 file JSON).
7. **Cetak V1 = HTML + Print browser.** Go PDF (gofpdf) ditunda ke V2
   supaya core tidak terblokir; pola HTML cetak sudah cukup untuk
   Print/Save-as-PDF dan mudah diperiksa.
8. **Share WhatsApp jujur.** `wa.me` hanya kirim teks, tidak bisa
   lampirkan gambar — ditulis jelas di UI, bukan disembunyikan.
   Di HP, Share Sheet Android bisa melampirkan PNG/SVG + caption.
9. **PWA V2, bukan pengganti server.** Manifest + service worker
   minimal supaya bisa Add to Home Screen; server tetap wajib jalan di
   `localhost:8080` — ditulis di README, footer, dan komentar SW.
10. **Hanya payload sintetis di repo.** Semua test/contoh/dokumen
    memakai TOKO CONTOH (CRC 9BEC/22C6). QRIS asli tidak pernah masuk
    repo, test, README, maupun RISET ini.

## 5. Batasan & risiko

- **Bukan payment gateway.** Tidak ada API acquirer, tidak bisa cek
  status bayar, tidak bisa terbitkan QRIS baru. Butuh itu → daftar
  resmi ke bank/acquirer, di luar cakupan repo ini.
- **QRIS hasil hanya string.** Keamanan pembayaran tetap bergantung
  pada payload asal yang valid dan NMID yang benar. Selalu verifikasi
  merchant/nominal sebelum QR dipakai di kasir.
- **Batas nominal Rp10jt mengikuti referensi**, bukan acquirer.
- **Decode gambar** bergantung kualitas foto (pencahayaan, fokus,
  QR terpotong tidak bisa dibaca).
- **Logo di tengah QR** mengurangi error-correction — EC dinaikkan
  ke Q, tapi logo terlalu besar / QR hasil print kecil tetap bisa
  gagal di-scan. Uji scan selalu.
- **PWA offline terbatas:** UI bisa di-cache, tapi parse/convert/
  decode/simpan tetap butuh server lokal jalan.
