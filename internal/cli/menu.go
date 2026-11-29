package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/denniramadianto/qris-go-dinamis/internal/qrcodegen"
	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
	"github.com/denniramadianto/qris-go-dinamis/internal/web"
)

var menuItems = []string{
	"Baca QRIS Baru      — tempel payload / file gambar",
	"Buat QRIS Dinamis   — nominal + fee, jadi QR baru",
	"QRIS Tersimpan      — pakai lagi / cari / hapus",
	"Cetak / Standee     — A5 / A6 / stiker, export PDF",
	"Export / Import     — backup 1 file JSON",
	"Jalankan Web Lokal  — buka localhost:8080 di HP",
	"Keluar",
}

// RunMenu is the interactive menu (the main way to use the CLI).
func (c *CLI) RunMenu() int {
	fmt.Print("╔═══════════════════════════════════════════════════════════╗\n")
	fmt.Print("║ QRIS-GO-DINAMIS  •  CLI v1.0  •  Go                      ║\n")
	fmt.Print("║ Static → Dynamic  •  web: localhost:8080                ║\n")
	fmt.Print("║ Termux / Windows / Linux / Mac                          ║\n")
	fmt.Print("╚═══════════════════════════════════════════════════════════╝\n")
	for {
		choice, err := c.selectMenu()
		if err != nil {
			fmt.Println("\nSampai jumpa.")
			return 0
		}
		switch choice {
		case 0:
			c.menuReadQRIS()
		case 1:
			c.menuMakeDynamic()
		case 2:
			c.menuSaved()
		case 3:
			c.menuPrint()
		case 4:
			c.menuExportImport()
		case 5:
			fmt.Println("\nWeb jalan di http://localhost:8080 — tekan Ctrl+C untuk kembali ke menu.")
			_ = web.Serve(8080)
			fmt.Println("Kembali ke menu.")
		case 6:
			fmt.Println("Sampai jumpa.")
			return 0
		}
		fmt.Println()
	}
}

// selectMenu shows the menu and returns the chosen index (0-based).
// Arrow keys + Enter when on a TTY, otherwise a typed number.
func (c *CLI) selectMenu() (int, error) {
	fmt.Println("  Pilih dengan panah ↑ ↓ lalu Enter, atau ketik angka + Enter")
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		for i, item := range menuItems {
			fmt.Printf("  %d. %s\n", i+1, item)
		}
		fmt.Print("  > ")
		line, err := c.readLine()
		if err != nil || line == "" {
			return 6, fmt.Errorf("keluar")
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil || n < 1 || n > len(menuItems) {
			fmt.Println("  Pilihan tidak valid, ketik 1-7.")
			return c.selectMenu()
		}
		return n - 1, nil
	}
	// TTY: raw mode arrow navigation.
	sel := 0
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return 0, err
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)
	draw := func() {
		fmt.Print("\033[H\033[2J")
		fmt.Println("  QRIS-GO-DINAMIS — pilih menu:")
		for i, item := range menuItems {
			if i == sel {
				fmt.Printf("  > %d. %s\n", i+1, item)
			} else {
				fmt.Printf("    %d. %s\n", i+1, item)
			}
		}
		fmt.Println("  ↑↓ pilih   Enter buka   1-7 loncat   q keluar")
	}
	draw()
	buf := make([]byte, 3)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return 6, fmt.Errorf("keluar")
		}
		b := buf[0]
		if b == 'q' || b == 'Q' {
			term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Println()
			return 6, nil
		}
		if b == '\r' || b == '\n' {
			term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Println()
			return sel, nil
		}
		if b >= '1' && b <= '7' {
			sel = int(b - '1')
			draw()
			continue
		}
		if b == 0x1b && n >= 3 && buf[1] == '[' {
			switch buf[2] {
			case 'A': // up
				sel = (sel + len(menuItems) - 1) % len(menuItems)
			case 'B': // down
				sel = (sel + 1) % len(menuItems)
			}
			draw()
		}
	}
}

func (c *CLI) menuReadQRIS() {
	fmt.Println("\n── 1. Baca QRIS Baru ──")
	fmt.Println("  Tempel payload teks, atau ketik path file gambar (mis. qris.png).")
	fmt.Println("  (Kamera hanya ada di web, bukan di terminal.)")
	input := c.ask("Payload / path gambar", "")
	if input == "" {
		fmt.Println("  Batal.")
		return
	}
	var payload, src string
	if strings.HasSuffix(strings.ToLower(input), ".png") || strings.HasSuffix(strings.ToLower(input), ".jpg") || strings.HasSuffix(strings.ToLower(input), ".jpeg") {
		text, err := qrcodegen.DecodeImage(input)
		if err != nil {
			fmt.Println("  Gagal baca gambar:", err)
			return
		}
		payload, src = text, "upload"
	} else {
		payload, src = input, "teks"
	}
	p, err := qris.Parse(payload)
	if err != nil {
		fmt.Println("  QRIS tidak valid:", err)
		return
	}
	c.Last, c.LastSrc = p, src
	c.PrintParsed(p)
	c.PromptSave(p, src)
}

func (c *CLI) menuMakeDynamic() {
	fmt.Println("\n── 2. Buat QRIS Dinamis ──")
	if c.Last == nil {
		fmt.Println("  Belum ada QRIS yang dibaca. Pilih menu 1 dulu, atau tempel payload di sini.")
		input := c.ask("Payload QRIS", "")
		if input == "" {
			return
		}
		p, err := qris.Parse(input)
		if err != nil {
			fmt.Println("  QRIS tidak valid:", err)
			return
		}
		c.Last = p
	}
	p := c.Last
	fmt.Printf("  QRIS saat ini: %s — %s (%s)\n", p.Merchant, p.City, p.Mode)
	opts := qris.ConvertOptions{}
	// Text edits, Enter = keep.
	if v := c.ask("Merchant", p.Merchant); v != p.Merchant {
		opts.Merchant, opts.SetMerchant = v, true
	}
	if v := c.ask("Kota", p.City); v != p.City {
		opts.City, opts.SetCity = v, true
	}
	if v := c.ask("Kode Pos", p.Postal); v != p.Postal {
		opts.Postal, opts.SetPostal = v, true
	}
	if v := c.ask("Negara", p.Country); v != p.Country {
		opts.Country, opts.SetCountry = v, true
	}
	if v := c.ask("MCC", p.MCC); v != p.MCC {
		opts.MCC, opts.SetMCC = v, true
	}
	mode := c.ask("Mode [1] Dinamis [2] Statis", map[bool]string{true: "1", false: "2"}[p.ModeCode == "12"])
	if mode == "1" {
		opts.Mode = "dynamic"
	} else if mode == "2" {
		opts.Mode = "static"
	}
	if opts.Mode == "dynamic" || (opts.Mode == "" && p.ModeCode == "12") {
		opts.Mode = "dynamic"
		amount := c.ask("Nominal (Rp)", p.Amount)
		if amount == "" {
			amount = c.ask("Nominal (Rp) — wajib", "")
		}
		opts.Amount = amount
		fee := c.ask("Fee [0] Tanpa [1] Prompt [2] Tetap [3] %", "0")
		switch fee {
		case "1":
			opts.Fee = "prompt"
		case "2":
			opts.Fee = "fixed"
			opts.FeeValue = c.ask("Fee tetap (Rp)", "")
		case "3":
			opts.Fee = "percent"
			opts.FeeValue = c.ask("Fee persen (%)", "")
		default:
			opts.Fee = "none"
		}
	} else {
		opts.Mode = "static"
	}
	// Tag 62 edits.
	tag62 := map[string]string{}
	changed62 := false
	for _, sub := range []string{"01", "03", "07"} {
		cur := p.Tag62[sub]
		v := c.ask(fmt.Sprintf("Tag 62 - %s (%s) [- = kosongkan]", sub, qris.Tag62Names[sub]), cur)
		if v != cur {
			tag62[sub] = v
			changed62 = true
		}
	}
	if changed62 {
		opts.Tag62 = tag62
	}
	result, err := qris.Convert(p.Payload, opts)
	if err != nil {
		fmt.Println("  Gagal convert:", err)
		return
	}
	np, err := qris.Parse(result)
	if err != nil {
		fmt.Println("  Hasil tidak valid:", err)
		return
	}
	c.Last = np
	c.PrintQRResult(np)
	c.SaveOutputs(np, "")
}

func (c *CLI) menuSaved() {
	fmt.Println("\n── 3. QRIS Tersimpan ──")
	query := c.ask("Cari (nama/merchant/kota, kosong = semua)", "")
	items := c.Store.Search(query, "", "")
	if len(items) == 0 {
		fmt.Println("  Belum ada QRIS tersimpan.")
		return
	}
	for i, it := range items {
		fmt.Printf("  %d. %-22s %-16s %-12s %s\n", i+1, it.Name, it.Merchant, it.City, it.Mode)
	}
	fmt.Println("  [1] Pakai  [2] Hapus  [3] Edit nama  [0] Kembali")
	act := c.ask("Aksi", "0")
	switch act {
	case "1", "2", "3":
		numStr := c.ask("Pilih No.", "")
		n, err := strconv.Atoi(numStr)
		if err != nil || n < 1 || n > len(items) {
			fmt.Println("  Nomor tidak valid.")
			return
		}
		it := items[n-1]
		switch act {
		case "1":
			p, err := qris.Parse(it.Payload)
			if err != nil {
				fmt.Println("  Payload tersimpan rusak:", err)
				return
			}
			_ = c.Store.Touch(it.Name)
			c.Last = p
			fmt.Printf("  [✓] %q dimuat — sekarang bisa pilih menu 2 untuk diubah.\n", it.Name)
			c.PrintParsed(p)
		case "2":
			if c.askYesNo(fmt.Sprintf("Yakin hapus %q?", it.Name), false) {
				if err := c.Store.Delete(it.Name); err != nil {
					fmt.Println(" ", err)
					return
				}
				fmt.Printf("  [✓] %q dihapus.\n", it.Name)
			} else {
				fmt.Println("  Batal.")
			}
		case "3":
			newName := c.ask("Nama baru", it.Name)
			if newName != it.Name {
				if err := c.Store.Rename(it.Name, newName); err != nil {
					fmt.Println(" ", err)
					return
				}
				fmt.Printf("  [✓] Nama diubah jadi %q.\n", newName)
			}
		}
	}
}

func (c *CLI) menuPrint() {
	fmt.Println("\n── 4. Cetak / Standee ──")
	if c.Last == nil {
		fmt.Println("  Belum ada QRIS. Pilih menu 1 atau 3 dulu untuk memuat QRIS.")
		return
	}
	size := c.ask("Ukuran [1] A5 [2] A6 [3] Stiker", "2")
	sizeName := map[string]string{"1": "A5", "2": "A6", "3": "Stiker"}[size]
	if sizeName == "" {
		sizeName = "A6"
	}
	if err := os.MkdirAll("hasil", 0o755); err != nil {
		fmt.Println(" ", err)
		return
	}
	// Large PNG for the printout.
	pngBytes, _ := qrcodegen.PNG(c.Last.Payload, 1024, "M")
	pngName := "qris-" + slug(c.Last.Merchant) + "-" + amountSuffix(c.Last) + "-cetak.png"
	_ = os.WriteFile(filepath.Join("hasil", pngName), pngBytes, 0o644)
	htmlPath := filepath.Join("hasil", "cetak-"+nowStamp()+".html")
	html := printHTML(c.Last, sizeName, pngName)
	if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
		fmt.Println(" ", err)
		return
	}
	fmt.Printf("  [✓] Template cetak %s dibuat:\n", sizeName)
	fmt.Printf("      %s  (buka di browser → Print / Save as PDF)\n", htmlPath)
	fmt.Printf("      hasil/%s  (QR besar, tanpa logo)\n", pngName)
	fmt.Println("  Catatan: nominal di cetakan harus sama dengan nominal QR dinamis.")
	fmt.Println("  Kalau harga berubah, buat ulang cetakannya. Uji scan setelah print.")
}

func printHTML(p *qris.Parsed, size, pngName string) string {
	width := "148mm"
	if size == "A5" {
		width = "148mm"
	} else if size == "A6" {
		width = "105mm"
	} else {
		width = "100mm"
	}
	amount := ""
	if p.Amount != "" {
		amount = "Rp" + formatAmount(p.Amount)
	} else {
		amount = "Scan untuk bayar"
	}
	return `<!DOCTYPE html><html lang="id"><head><meta charset="utf-8"><title>Cetak QRIS - ` + p.Merchant + `</title>
<style>body{font-family:system-ui,Arial,sans-serif;text-align:center;margin:0}
.card{width:` + width + `;margin:20px auto;border:2px solid #111;border-radius:12px;padding:24px}
h1{margin:0;font-size:28px} p{margin:4px;color:#555}
img{width:80%;max-width:320px;margin:16px 0}
.amount{font-size:36px;font-weight:800;color:#0f766e}
@media print{body{margin:0}.card{border:2px solid #111}}</style></head><body>
<div class="card"><h1>` + p.Merchant + `</h1><p>` + p.City + ` &bull; ` + p.Postal + `</p>
<img src="` + pngName + `" alt="QRIS"><div class="amount">` + amount + `</div>
<p>Scan dengan GoPay / OVO / DANA / bank apa saja</p><p>QRIS &bull; Bayar pakai QRIS</p></div>
<p style="color:#888;font-size:12px">QRIS-GO-DINAMIS — cetak dari hasil/` + pngName + `</p></body></html>`
}

func (c *CLI) menuExportImport() {
	fmt.Println("\n── 5. Export / Import ──")
	fmt.Println("  [1] Export JSON   [2] Import JSON   [0] Kembali")
	act := c.ask("Pilih", "0")
	switch act {
	case "1":
		data, err := c.Store.Export()
		if err != nil {
			fmt.Println(" ", err)
			return
		}
		path := "hasil/backup-qris-" + nowStamp() + ".json"
		_ = os.MkdirAll("hasil", 0o755)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			fmt.Println(" ", err)
			return
		}
		fmt.Printf("  [✓] Backup tersimpan di %s (jangan bagikan sembarangan — berisi PAN/NMID).\n", path)
	case "2":
		path := c.ask("Path file JSON backup", "")
		if path == "" {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Println("  Gagal baca file:", err)
			return
		}
		overwrite := c.askYesNo("Timpa nama yang sama bila ada?", false)
		res, err := c.Store.Import(data, overwrite)
		if err != nil {
			fmt.Println(" ", err)
			return
		}
		fmt.Printf("  [✓] Diimpor %d, dilewati %d (duplikat / tidak valid).\n", res.Imported, res.Skipped)
	}
}
