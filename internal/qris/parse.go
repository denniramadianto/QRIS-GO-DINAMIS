package qris

import (
	"fmt"
	"strings"
)

// Parsed is the full, human-readable view of a QRIS payload.
type Parsed struct {
	Payload    string
	Tags       []Tag
	Merchant   string
	City       string
	Postal     string
	Country    string
	MCC        string
	MCCName    string
	Currency   string
	CurrencyN  string
	Amount     string // tag 54, "" when static / no amount
	Mode       string // "Static" or "Dynamic"
	ModeCode   string // "11" or "12"
	Issuer     string // GUI of first merchant-account tag
	PAN        string
	MerchantID string
	NMID       string
	Criteria   string
	Tip        string // tag 55 value, "" when none
	TipDesc    string
	FeeFixed   string // tag 56
	FeePct     string // tag 57
	Tag62      map[string]string
	Tag62Raw   string
	Language   string // tag 64
	CRC        string
	CRCValid   bool
}

// Validate checks the structural rules and returns a descriptive error.
func Validate(payload string) error {
	if !strings.HasPrefix(payload, "000201") {
		return fmt.Errorf("payload harus diawali 000201 (Payload Format Indicator), dapat %q", safePrefix(payload, 6))
	}
	if len(payload) < 20 {
		return fmt.Errorf("payload terlalu pendek (%d karakter, minimal 20)", len(payload))
	}
	tags, err := ParseTLV(payload)
	if err != nil {
		return fmt.Errorf("TLV tidak valid: %w", err)
	}
	for _, req := range []string{"00", "01", "52", "53", "58", "59", "60", "63"} {
		if Find(tags, req) == nil {
			return fmt.Errorf("tag wajib %s tidak ditemukan", req)
		}
	}
	mode := Find(tags, "01").Value
	if mode != "11" && mode != "12" {
		return fmt.Errorf("tag 01 harus 11 (Static) atau 12 (Dynamic), dapat %q", mode)
	}
	found := false
	for _, t := range tags {
		if IsNested(t.ID) && t.ID != "62" {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("minimal satu Merchant Account Information (tag 26-51) wajib ada")
	}
	crcTag := Find(tags, "63")
	if crcTag == nil || len(crcTag.Value) != 4 {
		return fmt.Errorf("tag 63 (CRC) tidak valid")
	}
	// CRC is computed over everything up to and including "6304".
	idx := strings.LastIndex(payload, "6304")
	if idx < 0 {
		return fmt.Errorf("tag 63 tidak ditemukan di akhir payload")
	}
	want := CRC16(payload[:idx+4])
	if want != strings.ToUpper(crcTag.Value) {
		return fmt.Errorf("CRC tidak cocok: tertulis %s, seharusnya %s", strings.ToUpper(crcTag.Value), want)
	}
	return nil
}

func safePrefix(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

// Parse validates and parses a QRIS payload.
func Parse(payload string) (*Parsed, error) {
	payload = strings.TrimSpace(payload)
	if err := Validate(payload); err != nil {
		return nil, err
	}
	tags, err := ParseTLV(payload)
	if err != nil {
		return nil, err
	}
	p := &Parsed{Payload: payload, Tags: tags, Tag62: map[string]string{}}
	val := func(id string) string {
		if t := Find(tags, id); t != nil {
			return t.Value
		}
		return ""
	}
	p.Merchant = val("59")
	p.City = val("60")
	p.Postal = val("61")
	p.Country = val("58")
	p.MCC = val("52")
	p.MCCName = MCCName(p.MCC)
	p.Currency = val("53")
	p.CurrencyN = CurrencyName(p.Currency)
	p.Amount = val("54")
	p.ModeCode = val("01")
	if p.ModeCode == "12" {
		p.Mode = "Dynamic"
	} else {
		p.Mode = "Static"
	}
	p.Tip = val("55")
	switch p.Tip {
	case "01":
		p.TipDesc = "Prompt (pembeli diminta isi tip)"
	case "02":
		p.TipDesc = "Fixed (nominal tetap)"
	case "03":
		p.TipDesc = "Percentage (persentase)"
	}
	p.FeeFixed = val("56")
	p.FeePct = val("57")
	p.Language = val("64")
	p.CRC = strings.ToUpper(val("63"))
	p.CRCValid = true
	// First merchant-account tag wins for issuer/PAN/ID/NMID/criteria.
	for _, t := range tags {
		if !IsNested(t.ID) || t.ID == "62" {
			continue
		}
		p.Issuer = FindChild(&t, "00")
		p.PAN = FindChild(&t, "01")
		p.MerchantID = FindChild(&t, "02")
		// Tag 51 stores NMID in sub-tag 02, tag 26 stores Merchant ID there.
		if t.ID == "51" {
			p.NMID = FindChild(&t, "02")
			p.MerchantID = ""
		}
		p.Criteria = FindChild(&t, "03")
		break
	}
	// NMID may also live in a later tag 51 even if 26 came first.
	if p.NMID == "" {
		for _, t := range tags {
			if t.ID == "51" {
				p.NMID = FindChild(&t, "02")
				if p.Criteria == "" {
					p.Criteria = FindChild(&t, "03")
				}
				break
			}
		}
	}
	if t62 := Find(tags, "62"); t62 != nil {
		p.Tag62Raw = t62.Value
		for _, c := range t62.Children {
			p.Tag62[c.ID] = c.Value
		}
	}
	return p, nil
}

// RawTLV renders the top-level tags as "ID=Value" lines for display.
func (p *Parsed) RawTLV() string {
	var lines []string
	for _, t := range p.Tags {
		lines = append(lines, fmt.Sprintf("%s = %s", t.ID, t.Value))
	}
	return strings.Join(lines, "\n")
}
