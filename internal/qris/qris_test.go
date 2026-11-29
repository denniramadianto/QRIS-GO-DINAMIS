package qris

import (
	"strings"
	"testing"
)

const staticPayload = "00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC"
const dynamicPayload = "00020101021226660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605405250005802ID5911TOKO CONTOH6007JAKARTA61051011062070703A01630422C6"

func TestCRC(t *testing.T) {
	if got := CRC16("00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A016304"); got != "9BEC" {
		t.Fatalf("CRC statis = %s, mau 9BEC", got)
	}
	if got := CRC16(dynamicPayload[:len(dynamicPayload)-4]); got != "22C6" {
		t.Fatalf("CRC dinamis = %s, mau 22C6", got)
	}
	if len(staticPayload) != 205 || len(dynamicPayload) != 214 {
		t.Fatalf("panjang payload: statis %d (mau 205), dinamis %d (mau 214)", len(staticPayload), len(dynamicPayload))
	}
}

func TestParseStatic(t *testing.T) {
	p, err := Parse(staticPayload)
	if err != nil {
		t.Fatal(err)
	}
	if p.Merchant != "TOKO CONTOH" || p.City != "JAKARTA" || p.Postal != "10110" {
		t.Fatalf("merchant/kota/pos = %q/%q/%q", p.Merchant, p.City, p.Postal)
	}
	if p.MCC != "5812" || p.MCCName != "Restoran" {
		t.Fatalf("MCC = %q %q", p.MCC, p.MCCName)
	}
	if p.Currency != "360" || p.Mode != "Static" || p.ModeCode != "11" {
		t.Fatalf("currency/mode = %q %q %q", p.Currency, p.Mode, p.ModeCode)
	}
	if p.Issuer != "ID.CO.EXAMPLE.WWW" || p.PAN != "936000140000012345" || p.MerchantID != "000123456789" {
		t.Fatalf("issuer/PAN/ID = %q %q %q", p.Issuer, p.PAN, p.MerchantID)
	}
	if p.NMID != "ID1020012345678" || p.Criteria != "UMI" {
		t.Fatalf("NMID/kriteria = %q %q", p.NMID, p.Criteria)
	}
	if p.Tag62["07"] != "A01" || !p.CRCValid || p.CRC != "9BEC" {
		t.Fatalf("tag62/CRC = %v %v %q", p.Tag62, p.CRCValid, p.CRC)
	}
}

func TestConvertToDynamicExact(t *testing.T) {
	got, err := ToDynamic(staticPayload, "25000")
	if err != nil {
		t.Fatal(err)
	}
	if got != dynamicPayload {
		t.Fatalf("payload dinamis tidak persis.\ndapat: %s\nmau : %s", got, dynamicPayload)
	}
	// Round-trip: parse back and verify.
	p, err := Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if p.Mode != "Dynamic" || p.Amount != "25000" || p.CRC != "22C6" {
		t.Fatalf("round-trip: mode=%q amount=%q crc=%q", p.Mode, p.Amount, p.CRC)
	}
}

func TestConvertFeesAndStatic(t *testing.T) {
	got, err := Convert(staticPayload, ConvertOptions{Mode: "dynamic", Amount: "10000", Fee: "fixed", FeeValue: "1000"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if p.Tip != "02" || p.FeeFixed != "1000" {
		t.Fatalf("fee fixed: tip=%q fixed=%q", p.Tip, p.FeeFixed)
	}
	if !strings.Contains(got, "550202") || !strings.Contains(got, "56041000") {
		t.Fatalf("tag fee tidak ditemukan di payload: %s", got)
	}
	back, err := ToStatic(got)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := Parse(back)
	if err != nil {
		t.Fatal(err)
	}
	if p2.Mode != "Static" || p2.Amount != "" || p2.Tip != "" {
		t.Fatalf("to-static: mode=%q amount=%q tip=%q", p2.Mode, p2.Amount, p2.Tip)
	}
	// Prompt + percent.
	got, err = Convert(staticPayload, ConvertOptions{Mode: "dynamic", Amount: "5000", Fee: "prompt"})
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := Parse(got); p.Tip != "01" {
		t.Fatalf("fee prompt: tip=%q", p.Tip)
	}
	got, err = Convert(staticPayload, ConvertOptions{Mode: "dynamic", Amount: "5000", Fee: "percent", FeeValue: "5"})
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := Parse(got); p.Tip != "03" || p.FeePct != "5" {
		t.Fatalf("fee persen: tip=%q pct=%q", p.Tip, p.FeePct)
	}
}

func TestConvertEdits(t *testing.T) {
	got, err := Convert(staticPayload, ConvertOptions{
		Mode: "dynamic", Amount: "25000", Fee: "none",
		Merchant: "WARUNG BUDI", SetMerchant: true,
		City: "BANDUNG", SetCity: true,
		Postal: "40115", SetPostal: true,
		Tag62: map[string]string{"07": "B02", "01": "INV-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if p.Merchant != "WARUNG BUDI" || p.City != "BANDUNG" || p.Postal != "40115" {
		t.Fatalf("edit: %q %q %q", p.Merchant, p.City, p.Postal)
	}
	if p.Tag62["07"] != "B02" || p.Tag62["01"] != "INV-1" {
		t.Fatalf("tag62 edit: %v", p.Tag62)
	}
	// Locked fields must survive edits unchanged.
	if p.PAN != "936000140000012345" || p.NMID != "ID1020012345678" {
		t.Fatalf("field terkunci berubah: PAN=%q NMID=%q", p.PAN, p.NMID)
	}
	// Delete a tag-62 subfield with "-".
	got, err = Convert(staticPayload, ConvertOptions{Tag62: map[string]string{"07": "-"}})
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := Parse(got); p.Tag62["07"] != "" {
		t.Fatalf("tag62 07 seharusnya terhapus, dapat %q", p.Tag62["07"])
	}
}

func TestMCCNames(t *testing.T) {
	cases := map[string]string{
		"5812": "Restoran",
		"5814": "Restoran Cepat Saji",
		"5411": "Supermarket / Toko Kelontong",
		"5912": "Apotek",
		"5541": "SPBU / Bahan Bakar",
		"5734": "Toko Komputer",
		"5942": "Toko Buku",
		"5999": "Retail Lainnya",
		"6012": "Lembaga Keuangan",
		"7299": "Jasa Personal Lainnya",
		"7011": "Hotel / Motel",
		"7538": "Bengkel Mobil Umum",
		"8011": "Dokter",
		"8211": "Sekolah Dasar / Menengah",
		"0742": "Dokter Hewan",
	}
	for code, want := range cases {
		if got := MCCName(code); got != want {
			t.Errorf("MCC %s = %q, mau %q", code, got, want)
		}
	}
	if got := MCCName("9999"); got != "Kode tidak dikenal" {
		t.Errorf("MCC tidak dikenal = %q, mau \"Kode tidak dikenal\"", got)
	}
	if got := MCCName(""); got != "Kode tidak dikenal" {
		t.Errorf("MCC kosong = %q, mau \"Kode tidak dikenal\"", got)
	}
}

func TestMCCList(t *testing.T) {
	list := MCCList()
	if len(list) < 150 {
		t.Fatalf("daftar MCC hanya %d kode, mau minimal 150", len(list))
	}
	seen := map[string]bool{}
	prev := ""
	for _, e := range list {
		if len(e.Code) != 4 {
			t.Errorf("kode MCC bukan 4 digit: %q", e.Code)
		}
		for _, r := range e.Code {
			if r < '0' || r > '9' {
				t.Errorf("kode MCC bukan angka: %q", e.Code)
			}
		}
		if e.Name == "" {
			t.Errorf("nama MCC kosong untuk kode %q", e.Code)
		}
		if seen[e.Code] {
			t.Errorf("kode MCC duplikat: %q", e.Code)
		}
		seen[e.Code] = true
		if prev != "" && e.Code < prev {
			t.Errorf("daftar MCC tidak terurut: %q setelah %q", e.Code, prev)
		}
		prev = e.Code
	}
}

// TestConvertTag62AllNine: 9 sub-tag Tag 62 round-trip, lalu hapus satu.
func TestConvertTag62AllNine(t *testing.T) {
	all := map[string]string{
		"01": "INV-001", "02": "081200000001", "03": "CABANG 1",
		"04": "MEM-77", "05": "ORD-123", "06": "BUDI",
		"07": "B02", "08": "BELANJA", "09": "NAMA",
	}
	got, err := Convert(staticPayload, ConvertOptions{Tag62: all})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range all {
		if p.Tag62[k] != v {
			t.Fatalf("tag62 %s = %q, mau %q (semua: %v)", k, p.Tag62[k], v, p.Tag62)
		}
	}
	if !p.CRCValid {
		t.Fatalf("CRC hasil convert tag62 9 sub-tag tidak valid: %s", got)
	}
	// Hapus 09 dengan "-", sisanya tetap.
	got, err = Convert(got, ConvertOptions{Tag62: map[string]string{"09": "-"}})
	if err != nil {
		t.Fatal(err)
	}
	p, err = Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if p.Tag62["09"] != "" || p.Tag62["01"] != "INV-001" || p.Tag62["07"] != "B02" {
		t.Fatalf("hapus 09 gagal / sub-tag lain ikut berubah: %v", p.Tag62)
	}
}

func TestValidatorRejects(t *testing.T) {
	cases := []struct{ name, payload string }{
		{"awalan salah", "01020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC"},
		{"terlalu pendek", "0002010102"},
		{"CRC salah", staticPayload[:len(staticPayload)-4] + "0000"},
		{"mode salah", strings.Replace(staticPayload, "010211", "010213", 1)},
	}
	for _, c := range cases {
		if err := Validate(c.payload); err == nil {
			t.Errorf("%s: seharusnya ditolak, malah lolos", c.name)
		}
		if _, err := Parse(c.payload); err == nil {
			t.Errorf("%s: Parse seharusnya error", c.name)
		}
	}
	// Tag wajib hilang.
	noMerchant := strings.Replace(staticPayload, "5911TOKO CONTOH", "", 1)
	if err := Validate(noMerchant); err == nil {
		t.Errorf("tanpa tag 59 seharusnya ditolak")
	}
}

func TestEditLimits(t *testing.T) {
	long := strings.Repeat("A", 26)
	if _, err := Convert(staticPayload, ConvertOptions{Merchant: long, SetMerchant: true}); err == nil {
		t.Errorf("merchant 26 karakter seharusnya ditolak")
	}
	if _, err := Convert(staticPayload, ConvertOptions{City: strings.Repeat("B", 16), SetCity: true}); err == nil {
		t.Errorf("kota 16 karakter seharusnya ditolak")
	}
	if _, err := Convert(staticPayload, ConvertOptions{Postal: "1011A", SetPostal: true}); err == nil {
		t.Errorf("kode pos huruf seharusnya ditolak")
	}
	if _, err := Convert(staticPayload, ConvertOptions{Postal: "12345678901", SetPostal: true}); err == nil {
		t.Errorf("kode pos 11 digit seharusnya ditolak")
	}
	if _, err := ToDynamic(staticPayload, "0"); err == nil {
		t.Errorf("nominal 0 seharusnya ditolak")
	}
	if _, err := ToDynamic(staticPayload, "10000001"); err == nil {
		t.Errorf("nominal >10jt seharusnya ditolak")
	}
	if _, err := ToDynamic(staticPayload, "abc"); err == nil {
		t.Errorf("nominal bukan angka seharusnya ditolak")
	}
}
