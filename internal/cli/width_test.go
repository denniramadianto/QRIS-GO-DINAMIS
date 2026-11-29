package cli

import (
	"strings"
	"testing"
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
