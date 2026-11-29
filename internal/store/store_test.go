package store

import (
	"path/filepath"
	"testing"

	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
)

const staticPayload = "00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC"

func TestStoreAddGetDelete(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "saved-qris.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := qris.Parse(staticPayload)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Add(p, "TOKO CONTOH", "teks", false); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(p, "TOKO CONTOH", "teks", false); err == nil {
		t.Fatalf("nama duplikat seharusnya ditolak tanpa overwrite")
	}
	if !s.HasPayload(staticPayload) {
		t.Fatalf("HasPayload seharusnya true")
	}
	if got := s.Search("toko", "", ""); len(got) != 1 {
		t.Fatalf("Search toko = %d, mau 1", len(got))
	}
	if got := s.Search("", "", "Static"); len(got) != 1 {
		t.Fatalf("filter mode Static = %d, mau 1", len(got))
	}
	if err := s.Rename("TOKO CONTOH", "WARUNG BUDI"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Get("WARUNG BUDI"); !ok {
		t.Fatalf("rename gagal")
	}
	// Reload from disk.
	s2, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s2.Get("WARUNG BUDI"); !ok {
		t.Fatalf("data tidak tersimpan ke disk")
	}
	if err := s2.Delete("WARUNG BUDI"); err != nil {
		t.Fatal(err)
	}
	if len(s2.All()) != 0 {
		t.Fatalf("delete gagal, sisa %d", len(s2.All()))
	}
	// Import: duplicate payload skipped.
	data, _ := s.Export()
	_ = data
	s3, _ := Load(path)
	res, err := s3.Import([]byte(`[{"name":"TOKO CONTOH","payload":"`+staticPayload+`","merchant":"TOKO CONTOH","source":"teks"}]`), false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Imported != 1 || res.Skipped != 0 {
		t.Fatalf("import = %+v, mau imported 1 skipped 0", res)
	}
	res, err = s3.Import([]byte(`[{"name":"TOKO CONTOH 2","payload":"`+staticPayload+`","merchant":"TOKO CONTOH","source":"teks"}]`), false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Imported != 0 || res.Skipped != 1 {
		t.Fatalf("import duplikat = %+v, mau imported 0 skipped 1", res)
	}
}
