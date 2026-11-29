package cli

import (
	"io"
	"os"
	"testing"

	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
)

// Payload sintetis TOKO CONTOH (sama seperti di internal/qris/qris_test.go).
// Bukan QRIS asli — hanya untuk pengujian.
const testStaticPayload = "00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC"

func TestParseKeepOrDelete(t *testing.T) {
	cases := []struct {
		in   string
		keep bool
		ok   bool
	}{
		{"", true, true}, // Enter saja = simpan (default aman)
		{"S", true, true},
		{"s", true, true},
		{"Simpan", true, true},
		{"SIMPAN", true, true},
		{"  s  ", true, true},
		{"y", true, true},
		{"ya", true, true},
		{"H", false, true},
		{"h", false, true},
		{"Hapus", false, true},
		{"HAPUS", false, true},
		{"  H  ", false, true},
		{"x", false, false}, // tidak dikenal -> tanya ulang
		{"2", false, false},
		{"hapus semua", false, false},
		{"tidak", false, false},
	}
	for _, tc := range cases {
		keep, ok := parseKeepOrDelete(tc.in)
		if keep != tc.keep || ok != tc.ok {
			t.Errorf("parseKeepOrDelete(%q) = (%v, %v), want (%v, %v)", tc.in, keep, ok, tc.keep, tc.ok)
		}
	}
}

func TestDeleteQRFiles(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	p, err := qris.Parse(testStaticPayload)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	c := &CLI{Out: io.Discard}
	png, svg, err := writeQRFiles(p, "")
	if err != nil {
		t.Fatalf("writeQRFiles: %v", err)
	}
	c.lastSaved = p.Payload + "|"
	if _, err := os.Stat(png); err != nil {
		t.Fatalf("png tidak ada setelah tulis: %v", err)
	}
	if _, err := os.Stat(svg); err != nil {
		t.Fatalf("svg tidak ada setelah tulis: %v", err)
	}

	deleted := c.deleteQRFiles(p)
	if len(deleted) != 2 {
		t.Fatalf("deleted = %v, want 2 file", deleted)
	}
	if _, err := os.Stat(png); !os.IsNotExist(err) {
		t.Errorf("png masih ada setelah hapus permanen")
	}
	if _, err := os.Stat(svg); !os.IsNotExist(err) {
		t.Errorf("svg masih ada setelah hapus permanen")
	}
	// Penanda dedup harus direset supaya convert yang sama bisa
	// disimpan lagi — buktinya SaveOutputs menulis ulang file.
	if c.lastSaved != "" {
		t.Errorf("lastSaved = %q, want kosong setelah hapus", c.lastSaved)
	}
	// Hapus kedua kali: tidak ada file, tidak error, hasil kosong.
	if again := c.deleteQRFiles(p); len(again) != 0 {
		t.Errorf("hapus kedua = %v, want kosong", again)
	}
	c.SaveOutputs(p, "")
	if _, err := os.Stat(png); err != nil {
		t.Errorf("png tidak tertulis ulang setelah hapus + SaveOutputs: %v", err)
	}
}

func TestDeleteQRFilesKeepsOtherFiles(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	p, err := qris.Parse(testStaticPayload)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	c := &CLI{Out: io.Discard}
	if _, _, err := writeQRFiles(p, ""); err != nil {
		t.Fatalf("writeQRFiles: %v", err)
	}
	// File lain di hasil/ (cetakan, backup) tidak boleh ikut terhapus.
	other := "hasil/cetak-20260101-000000.html"
	if err := os.WriteFile(other, []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("tulis file lain: %v", err)
	}
	c.deleteQRFiles(p)
	if _, err := os.Stat(other); err != nil {
		t.Errorf("file lain ikut terhapus: %v", err)
	}
}
