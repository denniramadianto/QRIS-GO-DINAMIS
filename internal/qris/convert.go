package qris

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Limits enforced by the QRIS spec / the reference tools.
const (
	MaxMerchantLen = 25
	MaxCityLen     = 15
	MaxPostalLen   = 10
	MaxAmount      = 10000000
)

var digitsOnly = regexp.MustCompile(`^[0-9]+$`)

// ConvertOptions describes every change applied to a payload.
// Empty string means "keep the original value" for text fields;
// SetX flags distinguish an explicit empty from "keep".
type ConvertOptions struct {
	// Mode: "dynamic" or "static". "" keeps the original mode.
	Mode string
	// Amount in rupiah as a plain integer string. "" keeps original
	// (required when Mode == "dynamic" and the original has none).
	Amount string
	// Fee: "none", "prompt", "fixed", "percent". "" keeps original.
	Fee string
	// FeeValue: fixed amount (rupiah) or percentage (e.g. "5").
	FeeValue string
	// Text edits. SetMerchant etc. mark an explicit change (even to "").
	Merchant    string
	SetMerchant bool
	City        string
	SetCity     bool
	Postal      string
	SetPostal   bool
	Country     string
	SetCountry  bool
	MCC         string
	SetMCC      bool
	// Tag62 edits: sub-tag -> new value. "-" deletes the sub-tag.
	// A nil map keeps tag 62 unchanged.
	Tag62 map[string]string
}

// ValidateEdit checks length / format limits for editable fields.
func ValidateEdit(o ConvertOptions) error {
	if o.SetMerchant && utf8.RuneCountInString(o.Merchant) > MaxMerchantLen {
		return fmt.Errorf("nama merchant maks %d karakter, dapat %d", MaxMerchantLen, utf8.RuneCountInString(o.Merchant))
	}
	if o.SetCity && utf8.RuneCountInString(o.City) > MaxCityLen {
		return fmt.Errorf("nama kota maks %d karakter, dapat %d", MaxCityLen, utf8.RuneCountInString(o.City))
	}
	if o.SetPostal {
		if len(o.Postal) > MaxPostalLen {
			return fmt.Errorf("kode pos maks %d digit, dapat %d", MaxPostalLen, len(o.Postal))
		}
		if o.Postal != "" && !digitsOnly.MatchString(o.Postal) {
			return fmt.Errorf("kode pos hanya boleh angka")
		}
	}
	if o.SetMCC && (len(o.MCC) != 4 || !digitsOnly.MatchString(o.MCC)) {
		return fmt.Errorf("MCC harus 4 digit angka, dapat %q", o.MCC)
	}
	if o.SetCountry && len(o.Country) != 2 {
		return fmt.Errorf("kode negara harus 2 huruf (mis. ID), dapat %q", o.Country)
	}
	return nil
}

func validateAmount(amount string) error {
	if amount == "" {
		return fmt.Errorf("nominal wajib diisi untuk QRIS Dynamic")
	}
	if !digitsOnly.MatchString(amount) {
		return fmt.Errorf("nominal harus angka, dapat %q", amount)
	}
	n, err := strconv.Atoi(amount)
	if err != nil || n < 1 || n > MaxAmount {
		return fmt.Errorf("nominal harus Rp1 sampai Rp%d", MaxAmount)
	}
	// No leading zeros (except "0" itself, which is rejected above).
	if len(amount) > 1 && amount[0] == '0' {
		return fmt.Errorf("nominal tidak boleh diawali 0")
	}
	return nil
}

// Convert applies edits + mode/amount/fee changes and returns the new payload.
func Convert(payload string, o ConvertOptions) (string, error) {
	if err := ValidateEdit(o); err != nil {
		return "", err
	}
	p, err := Parse(payload)
	if err != nil {
		return "", err
	}
	mode := p.ModeCode
	if o.Mode != "" {
		switch strings.ToLower(o.Mode) {
		case "dynamic", "12":
			mode = "12"
		case "static", "11":
			mode = "11"
		default:
			return "", fmt.Errorf("mode harus dynamic atau static, dapat %q", o.Mode)
		}
	}
	amount := p.Amount
	if o.Amount != "" {
		amount = o.Amount
	}
	if mode == "12" {
		if err := validateAmount(amount); err != nil {
			return "", err
		}
	}
	fee, feeVal := p.Tip, ""
	if p.Tip == "02" {
		feeVal = p.FeeFixed
	} else if p.Tip == "03" {
		feeVal = p.FeePct
	}
	if o.Fee != "" {
		switch strings.ToLower(o.Fee) {
		case "none":
			fee, feeVal = "", ""
		case "prompt":
			fee, feeVal = "01", ""
		case "fixed":
			if o.FeeValue == "" || !digitsOnly.MatchString(o.FeeValue) {
				return "", fmt.Errorf("fee fixed butuh nominal angka (mis. --fee fixed:1000)")
			}
			fee, feeVal = "02", o.FeeValue
		case "percent", "percentage":
			if o.FeeValue == "" || !digitsOnly.MatchString(o.FeeValue) {
				return "", fmt.Errorf("fee persen butuh angka (mis. --fee percent:5)")
			}
			n, _ := strconv.Atoi(o.FeeValue)
			if n < 1 || n > 99 {
				return "", fmt.Errorf("fee persen harus 1-99, dapat %d", n)
			}
			fee, feeVal = "03", o.FeeValue
		default:
			return "", fmt.Errorf("fee harus none/prompt/fixed/percent, dapat %q", o.Fee)
		}
	}
	if mode == "11" {
		amount, fee, feeVal = "", "", ""
	}

	// Rebuild the tag list in original order, dropping managed tags.
	var out []Tag
	// Tag 62 replacement, computed first.
	var tag62Value string
	var hasTag62 bool
	if o.Tag62 != nil {
		merged := map[string]string{}
		for k, v := range p.Tag62 {
			merged[k] = v
		}
		for k, v := range o.Tag62 {
			if v == "-" {
				delete(merged, k)
			} else {
				merged[k] = v
			}
		}
		if len(merged) > 0 {
			keys := make([]string, 0, len(merged))
			for k := range merged {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			var subs []Tag
			for _, k := range keys {
				subs = append(subs, Tag{ID: k, Value: merged[k]})
			}
			tag62Value = BuildNested(subs)
			hasTag62 = true
		}
	} else if t62 := Find(p.Tags, "62"); t62 != nil {
		tag62Value = t62.Value
		hasTag62 = true
	}

	// Insert 54/55/56/57 just before tag 58 (country), or before 59, or at end.
	inserted := false
	insertManaged := func() {
		if inserted {
			return
		}
		inserted = true
		if mode == "12" {
			out = append(out, Tag{ID: "54", Value: amount})
		}
		switch fee {
		case "01":
			out = append(out, Tag{ID: "55", Value: "01"})
		case "02":
			out = append(out, Tag{ID: "55", Value: "02"}, Tag{ID: "56", Value: feeVal})
		case "03":
			out = append(out, Tag{ID: "55", Value: "03"}, Tag{ID: "57", Value: feeVal})
		}
	}
	for _, t := range p.Tags {
		switch t.ID {
		case "54", "55", "56", "57", "63":
			continue // managed: dropped and re-inserted
		case "58":
			insertManaged()
		}
		nt := t
		switch t.ID {
		case "01":
			nt.Value = mode
		case "52":
			if o.SetMCC {
				nt.Value = o.MCC
			}
		case "58":
			if o.SetCountry {
				nt.Value = strings.ToUpper(o.Country)
			}
		case "59":
			if o.SetMerchant {
				nt.Value = o.Merchant
			}
		case "60":
			if o.SetCity {
				nt.Value = o.City
			}
		case "61":
			if o.SetPostal {
				nt.Value = o.Postal
			}
		case "62":
			if o.Tag62 != nil {
				if !hasTag62 {
					continue // deleted entirely
				}
				nt.Value = tag62Value
			}
		}
		out = append(out, nt)
	}
	if !inserted {
		insertManaged()
	}
	// Tag 62 was dropped via Tag62==nil handling above? If the original had
	// no 62 but edits created one, append it before the CRC.
	if o.Tag62 != nil && hasTag62 && Find(out, "62") == nil {
		out = append(out, Tag{ID: "62", Value: tag62Value})
	}
	return AppendCRC(BuildTLV(out)), nil
}

// ToDynamic is a convenience wrapper: static -> dynamic with amount, no fee.
func ToDynamic(payload, amount string) (string, error) {
	return Convert(payload, ConvertOptions{Mode: "dynamic", Amount: amount, Fee: "none"})
}

// ToStatic is a convenience wrapper: dynamic -> static.
func ToStatic(payload string) (string, error) {
	return Convert(payload, ConvertOptions{Mode: "static"})
}
