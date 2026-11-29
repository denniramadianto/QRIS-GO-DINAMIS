package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleMCC(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/mcc", nil)
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status /api/mcc = %d, mau 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var res struct {
		OK    bool `json:"ok"`
		Items []struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if !res.OK || len(res.Items) < 150 {
		t.Fatalf("ok=%v, jumlah MCC=%d (mau >=150)", res.OK, len(res.Items))
	}
	found := false
	for _, it := range res.Items {
		if it.Code == "5812" {
			found = true
			if it.Name != "Restoran" {
				t.Fatalf("5812 di /api/mcc = %q, mau \"Restoran\"", it.Name)
			}
		}
	}
	if !found {
		t.Fatalf("5812 tidak ada di /api/mcc")
	}
	// Method selain GET ditolak.
	req = httptest.NewRequest(http.MethodPost, "/api/mcc", nil)
	rec = httptest.NewRecorder()
	Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/mcc = %d, mau 405", rec.Code)
	}
}

func TestHandleConvertTag62AllNine(t *testing.T) {
	const staticPayload = "00020101021126660017ID.CO.EXAMPLE.WWW011893600014000001234502120001234567890303UMI51440014ID.CO.QRIS.WWW0215ID10200123456780303UMI5204581253033605802ID5911TOKO CONTOH6007JAKARTA61051011062070703A0163049BEC"
	body := `{"payload": "` + staticPayload + `", "mode": "dynamic", "amount": "25000", ` +
		`"tag62": {"01": "INV-001", "02": "081200000001", "09": "NAMA"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/convert", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status /api/convert tag62 = %d (body: %s)", rec.Code, rec.Body.String())
	}
	var res struct {
		Tag62    map[string]string `json:"tag62"`
		CRCValid bool              `json:"crc_valid"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if !res.CRCValid || res.Tag62["01"] != "INV-001" || res.Tag62["02"] != "081200000001" || res.Tag62["09"] != "NAMA" || res.Tag62["07"] != "A01" {
		t.Fatalf("tag62 hasil convert via API: %v crc_valid=%v", res.Tag62, res.CRCValid)
	}
}
