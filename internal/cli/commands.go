package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/denniramadianto/qris-go-dinamis/internal/qrcodegen"
	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
	"github.com/denniramadianto/qris-go-dinamis/internal/web"
)

// Usage prints the help text.
func Usage() {
	fmt.Print(`QRIS-GO-DINAMIS — ubah QRIS statis jadi dinamis, lokal, tanpa server.

PENGGUNAAN:
  qris-go-dinamis                  Menu interaktif (cara utama)
  qris-go-dinamis parse [payload] [--image file.png]
  qris-go-dinamis convert --amount 25000 [opsi...]
  qris-go-dinamis saved [cari...]
  qris-go-dinamis saved load <nama>
  qris-go-dinamis saved delete <nama>
  qris-go-dinamis web [--port 8080]
  qris-go-dinamis --help

CONVERT (opsi):
  --amount 25000            Nominal Rp (wajib untuk Dynamic, 1-10000000)
  --mode dynamic|static     Mode hasil (default: dynamic)
  --fee none|prompt|fixed:1000|percent:5
  --merchant "WARUNG BUDI"  Nama merchant (maks 25)
  --city "BANDUNG"          Kota (maks 15)
  --postal 40115            Kode pos (maks 10 digit)
  --country ID              Kode negara (2 huruf)
  --mcc 5812                Kode kategori merchant (4 digit)
  --tag62-07 B02            Ubah sub-tag 62 (01-09), "-" untuk hapus
  --out hasil/qris.png      Simpan PNG ke path ini
  --logo logo.png           Logo di tengah QR (hanya untuk file PNG)

CONTOH:
  echo <payload> | ./qris-go-dinamis parse
  ./qris-go-dinamis convert --amount 25000
  ./qris-go-dinamis convert --amount 50000 --merchant "WARUNG BUDI" --city BANDUNG --fee fixed:1000 --out hasil/qris.png --logo logo.png
  ./qris-go-dinamis web --port 8080

CATATAN: ini BUKAN payment gateway. Tidak mengecek status pembayaran,
tidak menerbitkan QRIS baru. Hanya untuk QRIS milik sendiri.
`)
}

// Run dispatches manual sub-commands. args excludes the program name.
// Returns an exit code.
func (c *CLI) Run(args []string) int {
	if len(args) == 0 {
		return c.RunMenu()
	}
	switch args[0] {
	case "--help", "-h", "help":
		Usage()
		return 0
	case "parse":
		return c.cmdParse(args[1:])
	case "convert":
		return c.cmdConvert(args[1:])
	case "saved":
		return c.cmdSaved(args[1:])
	case "web":
		return c.cmdWeb(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Perintah tidak dikenal: %s\nJalankan: qris-go-dinamis --help\n", args[0])
		return 1
	}
}

func (c *CLI) cmdParse(args []string) int {
	payload, src, err := c.ReadPayloadArg(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	p, err := qris.Parse(payload)
	if err != nil {
		fmt.Fprintln(os.Stderr, "QRIS tidak valid:", err)
		return 1
	}
	c.Last, c.LastSrc = p, src
	c.PrintParsed(p)
	c.PromptSave(p, src)
	return 0
}

func (c *CLI) cmdConvert(args []string) int {
	// Input payload: --payload, positional, or piped stdin.
	var payload, outPath, logoPath string
	opts := qris.ConvertOptions{Mode: "dynamic", Fee: "none"}
	tag62 := map[string]string{}
	hasTag62 := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		val := func() string {
			if strings.Contains(a, "=") {
				return strings.SplitN(a, "=", 2)[1]
			}
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		key := strings.SplitN(a, "=", 2)[0]
		switch {
		case key == "--amount":
			opts.Amount = val()
		case key == "--mode":
			opts.Mode = val()
		case key == "--fee":
			fee := val()
			parts := strings.SplitN(fee, ":", 2)
			opts.Fee = parts[0]
			if len(parts) == 2 {
				opts.FeeValue = parts[1]
			}
		case key == "--merchant":
			opts.Merchant, opts.SetMerchant = val(), true
		case key == "--city":
			opts.City, opts.SetCity = val(), true
		case key == "--postal":
			opts.Postal, opts.SetPostal = val(), true
		case key == "--country":
			opts.Country, opts.SetCountry = val(), true
		case key == "--mcc":
			opts.MCC, opts.SetMCC = val(), true
		case strings.HasPrefix(key, "--tag62-"):
			tag62[strings.TrimPrefix(key, "--tag62-")] = val()
			hasTag62 = true
		case key == "--payload":
			payload = val()
		case key == "--out":
			outPath = val()
		case key == "--logo":
			logoPath = val()
		case !strings.HasPrefix(a, "-"):
			payload = a
		default:
			fmt.Fprintf(os.Stderr, "Flag tidak dikenal: %s\n", a)
			return 1
		}
	}
	if hasTag62 {
		opts.Tag62 = tag62
	}
	if payload == "" {
		// No payload given: need one from stdin pipe, else error.
		if p, src, err := c.ReadPayloadArg(nil); err == nil {
			payload = p
			_ = src
		} else {
			fmt.Fprintln(os.Stderr, "Error: convert butuh payload QRIS. Tempel sebagai argumen, --payload, atau pipe via stdin.")
			fmt.Fprintln(os.Stderr, "Contoh: echo <payload> | ./qris-go-dinamis convert --amount 25000")
			return 1
		}
	}
	if opts.Amount == "" && strings.EqualFold(opts.Mode, "dynamic") {
		fmt.Fprintln(os.Stderr, "Error: --amount wajib untuk mode dynamic (mis. --amount 25000).")
		return 1
	}
	result, err := qris.Convert(payload, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal convert:", err)
		return 1
	}
	p, err := qris.Parse(result)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Hasil convert tidak valid:", err)
		return 1
	}
	c.Last = p
	c.PrintQRResult(p)
	if outPath != "" {
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err == nil {
			if b, err := qrcodegen.PNGWithLogo(result, logoPath, 512); err == nil {
				_ = os.WriteFile(outPath, b, 0o644)
				c.printf("    File: %s", outPath)
			}
		}
	} else {
		c.SaveOutputs(p, logoPath)
	}
	return 0
}

func (c *CLI) cmdSaved(args []string) int {
	if len(args) >= 2 && args[0] == "load" {
		name := strings.Join(args[1:], " ")
		it, ok := c.Store.Get(name)
		if !ok {
			fmt.Fprintf(os.Stderr, "Tidak ada QRIS tersimpan bernama %q\n", name)
			return 1
		}
		p, err := qris.Parse(it.Payload)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Payload tersimpan rusak:", err)
			return 1
		}
		_ = c.Store.Touch(name)
		c.Last = p
		c.PrintParsed(p)
		fmt.Println(it.Payload)
		return 0
	}
	if len(args) >= 2 && args[0] == "delete" {
		name := strings.Join(args[1:], " ")
		if !isPipe() {
			fmt.Printf("[?] Yakin hapus %q? [y/N]: ", name)
			line, _ := c.readLine()
			if strings.ToLower(line) != "y" && strings.ToLower(line) != "ya" {
				fmt.Println("Batal.")
				return 0
			}
		}
		if err := c.Store.Delete(name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("[✓] %q dihapus.\n", name)
		return 0
	}
	query := strings.Join(args, " ")
	items := c.Store.Search(query, "", "")
	if len(items) == 0 {
		fmt.Println("Belum ada QRIS tersimpan.")
		return 0
	}
	fmt.Printf("%-4s %-22s %-16s %-12s %-8s %s\n", "No", "Nama Simpan", "Merchant", "Kota", "Mode", "Disimpan")
	for i, it := range items {
		fmt.Printf("%-4d %-22s %-16s %-12s %-8s %s\n", i+1, it.Name, it.Merchant, it.City, it.Mode, it.SavedAt.Format("02 Jan 06"))
	}
	return 0
}

func (c *CLI) cmdWeb(args []string) int {
	port := 8080
	for i, a := range args {
		if a == "--port" && i+1 < len(args) {
			fmt.Sscanf(args[i+1], "%d", &port)
		}
		if strings.HasPrefix(a, "--port=") {
			fmt.Sscanf(strings.TrimPrefix(a, "--port="), "%d", &port)
		}
	}
	fmt.Printf("Web QRIS-GO-DINAMIS jalan di http://localhost:%d\nTekan Ctrl+C untuk berhenti.\n", port)
	if err := web.Serve(port); err != nil {
		fmt.Fprintln(os.Stderr, "Web gagal:", err)
		return 1
	}
	return 0
}
