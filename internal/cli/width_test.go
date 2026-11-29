package cli

import (
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestTrunc(t *testing.T) {
	if got := trunc("abcdef", 10); got != "abcdef" {
		t.Fatalf("pendek jangan dipotong: %q", got)
	}
	if got := trunc("abcdef", 4); got != "abc…" {
		t.Fatalf("potong + elipsis: %q", got)
	}
	// Rune, bukan byte: "•" dihitung 1 kolom.
	if got := trunc("a•b•c", 3); got != "a•…" {
		t.Fatalf("rune: %q", got)
	}
	if got := trunc("abc", 0); got != "" {
		t.Fatalf("max 0: %q", got)
	}
}

func TestWrapText(t *testing.T) {
	lines := wrapText("Tempel payload teks, atau ketik path file gambar (mis. qris.png).", 50)
	for _, ln := range lines {
		if runeLen(ln) > 50 {
			t.Fatalf("baris %q melebihi 50", ln)
		}
	}
	if len(lines) < 2 {
		t.Fatalf("seharusnya terbungkus jadi >= 2 baris: %v", lines)
	}
	// Kata super panjang dipotong paksa, bukan dibiarkan melewati lebar.
	long := strings.Repeat("x", 120)
	for _, ln := range wrapText(long, 50) {
		if runeLen(ln) > 50 {
			t.Fatalf("kata panjang %q melebihi 50", ln)
		}
	}
}

func TestHeaderLines(t *testing.T) {
	for _, w := range []int{30, 40, 50, 59, 80, 120} {
		for _, ln := range headerLines(w) {
			if runeLen(ln) > w {
				t.Fatalf("lebar %d: baris %q (%d) melebihi", w, ln, runeLen(ln))
			}
		}
	}
	// Lebar < 40: tanpa kotak.
	for _, ln := range headerLines(30) {
		if strings.Contains(ln, "╔") || strings.Contains(ln, "║") {
			t.Fatalf("lebar 30 seharusnya tanpa kotak: %q", ln)
		}
	}
}

func TestQRTextFits(t *testing.T) {
	if qrTextFits(72) {
		t.Fatal("72 kolom seharusnya belum cukup untuk QR teks")
	}
	if !qrTextFits(73) {
		t.Fatal("73 kolom seharusnya cukup untuk QR teks")
	}
}

func TestMenuTextNarrow50(t *testing.T) {
	for sel := 0; sel < len(menuLabels); sel++ {
		for _, ln := range menuText(sel, 50) {
			if runeLen(ln) > 50 {
				t.Fatalf("sel %d: baris %q melebihi 50 kolom", sel, ln)
			}
		}
	}
	// Label + deskripsi pendek: label terpanjang < 40 rune.
	for _, l := range menuLabels {
		if runeLen(l) > 25 {
			t.Fatalf("label menu terlalu panjang: %q", l)
		}
	}
	for _, d := range menuDescs {
		if runeLen(d) > 40 {
			t.Fatalf("deskripsi menu > 40 karakter: %q", d)
		}
	}
	// Isi menu baru persis seperti yang disetujui user.
	want := []string{"Baca QRIS Baru", "Buat QRIS Dinamis", "QRIS Tersimpan", "Cetak / Standee", "Export / Import", "Web Lokal", "Keluar"}
	for i, w := range want {
		if menuLabels[i] != w {
			t.Fatalf("label %d = %q, mau %q", i, menuLabels[i], w)
		}
	}
	if menuDescs[0] != "tempel payload / file gambar" {
		t.Fatalf("deskripsi 1 = %q", menuDescs[0])
	}
}

func TestSavedLineNarrow50(t *testing.T) {
	ln := savedLineW(0, "TOKO CONTOH - DANA YANG NAMANYA PANJANG SEKALI", "JAKARTA", "Static", 50)
	if runeLen(ln) > 50 {
		t.Fatalf("baris tersimpan %q melebihi 50 kolom", ln)
	}
	if !strings.Contains(ln, "TOKO CONTOH") {
		t.Fatalf("nama harus tetap terlihat: %q", ln)
	}
}

// --- Regresi bug raw-mode (laporan user 29 Nov 11:15 WIB) -------------
// Menu jadi tangga diagonal karena "\n" biasa di mode raw tidak kembali
// ke kolom 0. Test di bawah memakai emulator terminal mini, BUKAN ukur
// panjang byte — ukur byte itulah yang membuat tes sebelumnya buta.

// renderGrid mensimulasikan terminal VT sederhana: "\r" → kolom 0,
// "\n" → turun 1 baris TANPA kembali ke kolom (perilaku mode raw),
// "\033[H" → home, "\033[2J" → bersihkan layar, rune printable → tulis
// di posisi kursor lalu maju 1 kolom (wrap ke baris berikut bila mentok).
func renderGrid(s string, rows, cols int) []string {
	grid := make([][]rune, rows)
	for i := range grid {
		grid[i] = []rune(strings.Repeat(" ", cols))
	}
	r, c := 0, 0
	// wrapPending = kursor sudah di ujung kanan dan baris berikutnya
	// baru dimulai begitu ada karakter printable berikutnya. Tanpa ini,
	// baris yang persis selebar terminal + "\r\n" akan maju DUA baris
	// (satu karena wrap, satu karena "\n") — tidak sesuai terminal asli.
	wrapPending := false
	scroll := func() {
		copy(grid, grid[1:])
		grid[rows-1] = []rune(strings.Repeat(" ", cols))
		r = rows - 1
	}
	put := func(ch rune) {
		if wrapPending {
			wrapPending = false
			c = 0
			r++
		}
		if c >= cols { // pengaman: jangan pernah tulis di luar grid
			c = 0
			r++
		}
		if r >= rows {
			scroll()
		}
		grid[r][c] = ch
		c++
		if c >= cols {
			wrapPending = true
		}
	}
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		if ch == '\x1b' && i+1 < len(runes) && runes[i+1] == '[' {
			j := i + 2
			for j < len(runes) && !unicode.IsLetter(runes[j]) {
				j++
			}
			if j >= len(runes) {
				break
			}
			params, final := string(runes[i+2:j]), runes[j]
			switch final {
			case 'H':
				wrapPending = false
				r, c = 0, 0
				if params != "" {
					parts := strings.Split(params, ";")
					if v, err := strconv.Atoi(parts[0]); err == nil && v > 0 {
						r = v - 1
					}
					if len(parts) > 1 {
						if v, err := strconv.Atoi(parts[1]); err == nil && v > 0 {
							c = v - 1
						}
					}
				}
			case 'J':
				if params == "2" || params == "3" {
					for k := range grid {
						grid[k] = []rune(strings.Repeat(" ", cols))
					}
					r, c = 0, 0
					wrapPending = false
				}
			case 'K':
				wrapPending = false
				for k := c; k < cols; k++ {
					grid[r][k] = ' '
				}
			}
			i = j
			continue
		}
		switch ch {
		case '\r':
			c = 0
			wrapPending = false
		case '\n':
			// Bila wrap tertunda, kursor terminal asli tetap di kolom
			// terakhir (bukan 0) saat turun baris.
			if wrapPending {
				wrapPending = false
				c = cols - 1
			}
			r++
			if r >= rows {
				scroll()
			}
		default:
			if ch >= 0x20 {
				put(ch)
			}
		}
	}
	out := make([]string, rows)
	for i, row := range grid {
		out[i] = strings.TrimRight(string(row), " ")
	}
	return out
}

func findGridRow(rows []string, needle string) (int, string) {
	for i, ln := range rows {
		if strings.Contains(ln, needle) {
			return i, ln
		}
	}
	return -1, ""
}

func TestRawPrintCRLF(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	rawPrint("a\nb\n")
	rawPrintln("c")
	rawPrint("sudah\r\nbenar\n") // "\r\n" yang sudah ada jangan digandakan
	w.Close()
	os.Stdout = old
	buf, _ := io.ReadAll(r)
	if got := string(buf); got != "a\r\nb\r\nc\r\nsudah\r\nbenar\r\n" {
		t.Fatalf("rawPrint = %q", got)
	}
}

func TestDrawMenuNoStaircase(t *testing.T) {
	for _, sel := range []int{0, 2, 6} {
		out := drawMenuString(sel, 50)
		// 1) Tidak ada LF telanjang: semua "\n" didahului "\r".
		for i := 0; i < len(out); i++ {
			if out[i] == '\n' && (i == 0 || out[i-1] != '\r') {
				t.Fatalf("sel %d: LF telanjang di byte %d — di mode raw ini jadi tangga diagonal", sel, i)
			}
		}
		rows := renderGrid(out, 40, 50)
		// 2) Header kotak tampil lengkap di 5 baris atas.
		if !strings.HasPrefix(rows[0], "╔") || !strings.HasSuffix(rows[0], "╗") {
			t.Fatalf("sel %d: baris atas header bukan kotak: %q", sel, rows[0])
		}
		if !strings.HasPrefix(rows[4], "╚") || !strings.HasSuffix(rows[4], "╝") {
			t.Fatalf("sel %d: baris bawah header bukan kotak: %q", sel, rows[4])
		}
		// 3) Tiap item menu mulai di kolom yang dimaksud: terpilih di
		// kolom 2 ("  > "), sisanya di kolom 4 ("    ").
		for i, label := range menuLabels {
			want := "    " + strconv.Itoa(i+1) + ". " + label
			if i == sel {
				want = "  > " + strconv.Itoa(i+1) + ". " + label
			}
			_, row := findGridRow(rows, label)
			if row != want {
				t.Fatalf("sel %d: baris item %d = %q, mau %q (staircase?)", sel, i+1, row, want)
			}
		}
		// 4) Deskripsi item terpilih utuh dalam SATU baris.
		if d := menuDescs[sel]; d != "" {
			_, row := findGridRow(rows, d)
			if strings.TrimSpace(row) != d {
				t.Fatalf("sel %d: deskripsi tidak utuh satu baris: %q (mau %q)", sel, row, d)
			}
		}
		// 5) Footer utuh.
		for _, f := range []string{"↑↓ pilih • Enter buka", "1-7 loncat • q keluar"} {
			if _, row := findGridRow(rows, f); row != f {
				t.Fatalf("sel %d: footer %q hilang/terpotong: %q", sel, f, row)
			}
		}
		// 6) Tidak ada baris hasil render yang melebihi 50 kolom.
		for _, ln := range rows {
			if runeLen(ln) > 50 {
				t.Fatalf("sel %d: baris render %q melebihi 50", sel, ln)
			}
		}
	}
}

func TestRenderGridCatchesStaircase(t *testing.T) {
	// Bukti test di atas sensitif: output gaya LAMA (baris digabung
	// "\n" biasa, seperti sebelum perbaikan) HARUS terdeteksi staircase
	// oleh renderGrid — kalau tidak, test regresi di atas buta.
	buggy := "\033[H\033[2J" + strings.Join(menuScreen(0, 50), "\n") + "\n"
	rows := renderGrid(buggy, 40, 50)
	misaligned := 0
	for i, label := range menuLabels {
		want := "    " + strconv.Itoa(i+1) + ". " + label
		if i == 0 {
			want = "  > 1. " + label
		}
		_, row := findGridRow(rows, label)
		if row != want {
			misaligned++
		}
	}
	if misaligned == 0 {
		t.Fatal("renderGrid tidak mendeteksi staircase pada output '\\n' lama — test regresi buta")
	}
}
