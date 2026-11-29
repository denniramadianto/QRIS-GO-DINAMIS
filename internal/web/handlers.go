package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/denniramadianto/qris-go-dinamis/internal/qrcodegen"
	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
	"github.com/denniramadianto/qris-go-dinamis/internal/store"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"ok": "false", "error": msg})
}

func decodeBody(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

type parsedJSON struct {
	OK         bool              `json:"ok"`
	Payload    string            `json:"payload"`
	Merchant   string            `json:"merchant"`
	City       string            `json:"city"`
	Postal     string            `json:"postal"`
	Country    string            `json:"country"`
	MCC        string            `json:"mcc"`
	MCCName    string            `json:"mcc_name"`
	Currency   string            `json:"currency"`
	CurrencyN  string            `json:"currency_name"`
	Amount     string            `json:"amount"`
	Mode       string            `json:"mode"`
	ModeCode   string            `json:"mode_code"`
	Issuer     string            `json:"issuer"`
	PAN        string            `json:"pan"`
	MerchantID string            `json:"merchant_id"`
	NMID       string            `json:"nmid"`
	Criteria   string            `json:"criteria"`
	Tip        string            `json:"tip"`
	TipDesc    string            `json:"tip_desc"`
	FeeFixed   string            `json:"fee_fixed"`
	FeePct     string            `json:"fee_percent"`
	Tag62      map[string]string `json:"tag62"`
	Language   string            `json:"language"`
	CRC        string            `json:"crc"`
	CRCValid   bool              `json:"crc_valid"`
	RawTLV     string            `json:"raw_tlv"`
}

func toJSON(p *qris.Parsed) parsedJSON {
	return parsedJSON{
		OK: true, Payload: p.Payload, Merchant: p.Merchant, City: p.City,
		Postal: p.Postal, Country: p.Country, MCC: p.MCC, MCCName: p.MCCName,
		Currency: p.Currency, CurrencyN: p.CurrencyN, Amount: p.Amount,
		Mode: p.Mode, ModeCode: p.ModeCode, Issuer: p.Issuer, PAN: p.PAN,
		MerchantID: p.MerchantID, NMID: p.NMID, Criteria: p.Criteria,
		Tip: p.Tip, TipDesc: p.TipDesc, FeeFixed: p.FeeFixed, FeePct: p.FeePct,
		Tag62: p.Tag62, Language: p.Language, CRC: p.CRC, CRCValid: p.CRCValid,
		RawTLV: p.RawTLV(),
	}
}

func handleMCC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "pakai GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "items": qris.MCCList()})
}

func handleParse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "pakai POST")
		return
	}
	var req struct {
		Payload string `json:"payload"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}
	p, err := qris.Parse(strings.TrimSpace(req.Payload))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toJSON(p))
}

type convertReq struct {
	Payload     string            `json:"payload"`
	Amount      string            `json:"amount"`
	Mode        string            `json:"mode"`
	Fee         string            `json:"fee"`
	FeeValue    string            `json:"fee_value"`
	Merchant    string            `json:"merchant"`
	SetMerchant bool              `json:"set_merchant"`
	City        string            `json:"city"`
	SetCity     bool              `json:"set_city"`
	Postal      string            `json:"postal"`
	SetPostal   bool              `json:"set_postal"`
	Country     string            `json:"country"`
	SetCountry  bool              `json:"set_country"`
	MCC         string            `json:"mcc"`
	SetMCC      bool              `json:"set_mcc"`
	Tag62       map[string]string `json:"tag62"`
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "pakai POST")
		return
	}
	var req convertReq
	if err := decodeBody(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}
	opts := qris.ConvertOptions{
		Mode: req.Mode, Amount: req.Amount, Fee: req.Fee, FeeValue: req.FeeValue,
		Merchant: req.Merchant, SetMerchant: req.SetMerchant,
		City: req.City, SetCity: req.SetCity,
		Postal: req.Postal, SetPostal: req.SetPostal,
		Country: req.Country, SetCountry: req.SetCountry,
		MCC: req.MCC, SetMCC: req.SetMCC, Tag62: req.Tag62,
	}
	result, err := qris.Convert(strings.TrimSpace(req.Payload), opts)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := qris.Parse(result)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "hasil convert tidak valid: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toJSON(p))
}

func handleDecode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "pakai POST")
		return
	}
	// Accept multipart file OR a raw image body / data URL in JSON.
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			writeErr(w, http.StatusBadRequest, "gagal baca form: "+err.Error())
			return
		}
		f, _, err := r.FormFile("image")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "field file 'image' tidak ditemukan")
			return
		}
		defer f.Close()
		data, _ := io.ReadAll(f)
		decodeBytes(w, data)
		return
	}
	data, _ := io.ReadAll(r.Body)
	decodeBytes(w, data)
}

func decodeBytes(w http.ResponseWriter, data []byte) {
	// Strip a data: URL prefix if the browser sent one.
	if i := bytes.IndexByte(data, ','); i > 0 && bytes.HasPrefix(data, []byte("data:")) {
		data = data[i+1:]
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "gambar tidak bisa dibaca (pakai PNG/JPEG): "+err.Error())
		return
	}
	text, err := qrcodegen.Decode(img)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := qris.Parse(text)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "payload": text, "parse_error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, toJSON(p))
}

func handleSaved(w http.ResponseWriter, r *http.Request) {
	s, err := store.Load(store.DefaultPath())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query().Get("q")
		items := s.Search(q, r.URL.Query().Get("issuer"), r.URL.Query().Get("mode"))
		if items == nil {
			items = []store.Item{}
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "items": items})
	case http.MethodPost:
		var req struct {
			Name      string `json:"name"`
			Payload   string `json:"payload"`
			Source    string `json:"source"`
			Overwrite bool   `json:"overwrite"`
		}
		if err := decodeBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "body JSON tidak valid")
			return
		}
		p, err := qris.Parse(strings.TrimSpace(req.Payload))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "payload tidak valid: "+err.Error())
			return
		}
		if req.Source == "" {
			req.Source = "teks"
		}
		if err := s.Add(p, req.Name, req.Source, req.Overwrite); err != nil {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "message": "tersimpan"})
	case http.MethodDelete:
		name := r.URL.Query().Get("name")
		if name == "" {
			writeErr(w, http.StatusBadRequest, "parameter ?name= wajib")
			return
		}
		if err := s.Delete(name); err != nil {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "message": "dihapus"})
	case http.MethodPatch:
		var req struct {
			Old string `json:"old"`
			New string `json:"new"`
		}
		if err := decodeBody(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "body JSON tidak valid")
			return
		}
		if err := s.Rename(req.Old, req.New); err != nil {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "message": "nama diubah"})
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method tidak didukung")
	}
}

func handleQR(w http.ResponseWriter, r *http.Request) {
	payload := r.URL.Query().Get("payload")
	if payload == "" {
		writeErr(w, http.StatusBadRequest, "parameter ?payload= wajib")
		return
	}
	size := 512
	if v := r.URL.Query().Get("size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 128 && n <= 2048 {
			size = n
		}
	}
	ec := r.URL.Query().Get("ec")
	if ec == "" {
		ec = "M"
	}
	b, err := qrcodegen.PNG(payload, size, ec)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func handleQRSVG(w http.ResponseWriter, r *http.Request) {
	payload := r.URL.Query().Get("payload")
	if payload == "" {
		writeErr(w, http.StatusBadRequest, "parameter ?payload= wajib")
		return
	}
	svg, err := qrcodegen.SVG(payload)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = io.WriteString(w, svg)
}

func handleExport(w http.ResponseWriter, r *http.Request) {
	s, err := store.Load(store.DefaultPath())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	data, err := s.Export()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="backup-qris.json"`)
	_, _ = w.Write(data)
}

func handleImport(w http.ResponseWriter, r *http.Request) {
	overwrite := r.URL.Query().Get("overwrite") == "1" || r.URL.Query().Get("overwrite") == "true"
	var data []byte
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		_ = r.ParseMultipartForm(10 << 20)
		f, _, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "field file tidak ditemukan")
			return
		}
		defer f.Close()
		data, _ = io.ReadAll(f)
	} else {
		data, _ = io.ReadAll(r.Body)
	}
	s, err := store.Load(store.DefaultPath())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	res, err := s.Import(data, overwrite)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"ok":       true,
		"message":  fmt.Sprintf("Diimpor %d, dilewati %d.", res.Imported, res.Skipped),
		"imported": res.Imported, "skipped": res.Skipped,
	})
}
