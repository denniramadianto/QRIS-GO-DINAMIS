package qris

// MCCNames maps common Merchant Category Codes to a human name.
// Only a small curated set is shown; unknown codes are reported as-is.
var MCCNames = map[string]string{
	"0742": "Veterinary Services",
	"0780": "Landscaping / Horticultural",
	"1520": "General Contractors",
	"1711": "Heating / Plumbing / Air Conditioning",
	"2741": "Publishing / Printing",
	"5411": "Grocery Store / Supermarket",
	"5499": "Food Store (Miscellaneous)",
	"5812": "Restaurant / Eating Places",
	"5814": "Fast Food Restaurant",
	"5912": "Pharmacy / Drug Store",
	"5942": "Book Store",
	"5999": "Retail (Miscellaneous)",
	"6012": "Financial Institution",
	"7299": "Personal Services (Miscellaneous)",
	"7392": "Management Consulting",
}

// MCCName returns the category name for a code, or "Kode tidak dikenal".
func MCCName(code string) string {
	if n, ok := MCCNames[code]; ok {
		return n
	}
	return "Kode tidak dikenal"
}

// CurrencyNames maps ISO 4217 numeric currency codes.
var CurrencyNames = map[string]string{
	"360": "IDR (Rupiah)",
	"840": "USD (US Dollar)",
	"978": "EUR (Euro)",
	"392": "JPY (Yen)",
	"156": "CNY (Yuan)",
	"702": "SGD (Singapore Dollar)",
	"458": "MYR (Ringgit)",
	"764": "THB (Baht)",
	"704": "VND (Dong)",
	"608": "PHP (Peso)",
}

// CurrencyName returns a human currency name, or the code itself.
func CurrencyName(code string) string {
	if n, ok := CurrencyNames[code]; ok {
		return n
	}
	return code
}

// CriteriaNames explains the merchant criteria code in tags 26-51.
var CriteriaNames = map[string]string{
	"UMI": "UMI (Usaha Mikro)",
	"UME": "UME (Usaha Menengah)",
	"UKE": "UKE (Usaha Kecil)",
	"UBE": "UBE (Usaha Besar)",
	"URE": "URE (Usaha Regular)",
}

// Tag62Names explains Additional Data sub-tags.
var Tag62Names = map[string]string{
	"01": "Bill Number",
	"02": "Mobile Number",
	"03": "Store Label",
	"04": "Loyalty Number",
	"05": "Reference Label",
	"06": "Customer Label",
	"07": "Terminal Label",
	"08": "Purpose of Transaction",
	"09": "Additional Consumer Data Request",
}
