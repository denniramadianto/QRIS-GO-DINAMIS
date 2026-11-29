package qris

import "sort"

// MCCNames memetakan Merchant Category Code (ISO 18245, 4 digit) ke nama
// kategori dalam Bahasa Indonesia. Hanya kode yang umum dan terverifikasi
// dari daftar standar ISO 18245 yang dimasukkan; kode di luar daftar
// dilaporkan sebagai "Kode tidak dikenal" oleh MCCName, bukan ditebak.
var MCCNames = map[string]string{
	// Pertanian, konstruksi, dan jasa pertukangan
	"0742": "Dokter Hewan",
	"0763": "Koperasi Pertanian",
	"0780": "Lansekap / Hortikultura",
	"1520": "Kontraktor Umum",
	"1711": "Pemanas / Plumbing / AC",
	"1731": "Kontraktor Listrik",
	"1740": "Tukang Batu / Plester",
	"1750": "Tukang Kayu",
	"1761": "Kontraktor Atap",
	"1771": "Kontraktor Beton",
	"1799": "Kontraktor Khusus Lainnya",
	"2741": "Penerbitan / Percetakan",
	"2791": "Penataan Huruf / Cetak",
	"2842": "Jasa Kebersihan",
	// Transportasi, travel, dan pengiriman
	"4011": "Kereta Api Barang",
	"4111": "Transportasi Lokal / Komuter",
	"4112": "Penumpang Kereta Api",
	"4119": "Ambulans",
	"4121": "Taksi / Limosin",
	"4131": "Bus Penumpang",
	"4214": "Pengiriman Barang / Ekspedisi",
	"4215": "Kurir",
	"4225": "Gudang / Penyimpanan",
	"4411": "Kapal Pesiar",
	"4457": "Penyewaan Perahu",
	"4468": "Marina / Pelabuhan Perahu",
	"4511": "Maskapai Penerbangan",
	"4722": "Agen Perjalanan",
	"4723": "Paket Wisata",
	"4784": "Tol / Jembatan",
	"4789": "Jasa Transportasi Lainnya",
	"4812": "Penjualan Peralatan Telekomunikasi",
	"4814": "Layanan Telepon",
	"4816": "Jaringan Komputer / Layanan Informasi",
	"4829": "Transfer Uang",
	"4899": "TV Kabel / Layanan Telekomunikasi Lainnya",
	"4900": "Utilitas (Listrik / Gas / Air)",
	// Grosir dan distributor
	"5013": "Suku Cadang Kendaraan",
	"5021": "Perabot Kantor",
	"5039": "Bahan Bangunan",
	"5044": "Peralatan Fotografi",
	"5045": "Komputer / Periferal",
	"5046": "Peralatan Komersial",
	"5047": "Peralatan Medis / Gigi",
	"5051": "Pabrik Logam",
	"5065": "Peralatan Listrik",
	"5072": "Perangkat Keras",
	"5074": "Peralatan Plumbing / Pemanas",
	"5085": "Perlengkapan Industri",
	"5094": "Perhiasan / Jam",
	"5099": "Barang Tahan Lama Lainnya",
	"5111": "Alat Tulis / Perlengkapan Kantor",
	"5122": "Obat-obatan / Farmasi",
	"5131": "Kain / Pakaian",
	"5137": "Seragam",
	"5139": "Sepatu (Grosir)",
	"5141": "Bahan Makanan Umum",
	"5169": "Bahan Kimia",
	"5172": "Minyak / Bahan Bakar",
	"5192": "Buku / Majalah",
	"5193": "Tanaman / Bibit",
	"5198": "Cat",
	"5199": "Barang Habis Pakai Lainnya",
	// Retail umum
	"5200": "Toko Perbaikan Rumah",
	"5211": "Toko Kayu / Bahan Bangunan",
	"5231": "Toko Kaca / Cat",
	"5251": "Toko Perangkat Keras",
	"5261": "Toko Kebun / Bibit",
	"5300": "Toko Grosir / Wholesale",
	"5309": "Toko Bebas Bea (Duty Free)",
	"5310": "Toko Diskon",
	"5311": "Department Store",
	"5331": "Toko Serba Ada (Variety)",
	"5399": "Toko Serba Ada Lainnya",
	"5411": "Supermarket / Toko Kelontong",
	"5422": "Toko Daging",
	"5441": "Toko Permen / Kacang",
	"5451": "Toko Susu / Roti",
	"5462": "Toko Roti",
	"5499": "Toko Makanan Lainnya",
	// Kendaraan
	"5511": "Dealer Mobil",
	"5521": "Dealer Mobil Bekas",
	"5531": "Toko Suku Cadang / Perlengkapan Mobil",
	"5532": "Toko Ban Mobil",
	"5533": "Toko Suku Cadang / Aksesori Mobil",
	"5541": "SPBU / Bahan Bakar",
	"5542": "SPBU Otomatis",
	"5551": "Toko Perahu",
	"5561": "Dealer RV / Trailer",
	"5571": "Toko Sepeda Motor",
	"5599": "Dealer Kendaraan Lainnya",
	// Pakaian dan aksesori
	"5611": "Toko Pakaian Pria",
	"5621": "Toko Pakaian Wanita",
	"5631": "Toko Aksesori Wanita",
	"5641": "Toko Pakaian Anak",
	"5651": "Toko Pakaian Keluarga",
	"5655": "Toko Pakaian Olahraga",
	"5661": "Toko Sepatu",
	"5691": "Toko Pakaian Pria & Wanita",
	"5697": "Penjahit / Alterasi",
	"5699": "Toko Pakaian Lainnya",
	// Rumah tangga dan elektronik
	"5712": "Perabot Rumah Tangga",
	"5713": "Lantai / Karpet",
	"5714": "Tirai / Gorden",
	"5719": "Toko Perabot Khusus",
	"5722": "Peralatan Rumah Tangga",
	"5732": "Toko Elektronik",
	"5733": "Toko Musik",
	"5734": "Toko Komputer",
	"5735": "Toko Rekaman / CD",
	// Makanan dan minuman
	"5811": "Katering",
	"5812": "Restoran",
	"5813": "Bar / Minuman",
	"5814": "Restoran Cepat Saji",
	"5815": "Media Digital (Buku / Film / Musik)",
	"5816": "Permainan Digital",
	"5817": "Aplikasi Digital",
	"5818": "Layanan Digital Lainnya",
	// Kesehatan dan toko khusus
	"5912": "Apotek",
	"5921": "Toko Minuman Beralkohol",
	"5931": "Toko Barang Bekas",
	"5932": "Toko Antik",
	"5933": "Pegadaian",
	"5940": "Toko Sepeda",
	"5941": "Toko Perlengkapan Olahraga",
	"5942": "Toko Buku",
	"5943": "Toko Alat Tulis",
	"5944": "Toko Perhiasan",
	"5945": "Toko Mainan / Hobi",
	"5946": "Toko Kamera / Foto",
	"5947": "Toko Kartu / Hadiah",
	"5948": "Toko Tas / Koper",
	"5949": "Toko Kain / Kerajinan",
	"5950": "Toko Kaca / Porselen",
	"5960": "Pemasaran Langsung",
	"5961": "Toko Katalog / Mail Order",
	"5963": "Penjualan Door-to-Door",
	"5968": "Pemasaran Langsung Berlangganan",
	"5969": "Pemasaran Langsung Lainnya",
	"5970": "Toko Seni / Kerajinan",
	"5971": "Galeri Seni",
	"5972": "Toko Koin / Perangko",
	"5973": "Toko Keagamaan",
	"5975": "Toko Alat Bantu Dengar",
	"5976": "Toko Ortopedi",
	"5977": "Toko Kosmetik",
	"5983": "Distributor Bahan Bakar",
	"5992": "Toko Bunga",
	"5993": "Toko Tembakau",
	"5994": "Toko Koran",
	"5995": "Toko Hewan Peliharaan",
	"5996": "Toko Kolam / Spa",
	"5999": "Retail Lainnya",
	// Keuangan, asuransi, properti
	"6010": "Lembaga Keuangan (Tunai Manual)",
	"6011": "Lembaga Keuangan (ATM)",
	"6012": "Lembaga Keuangan",
	"6051": "Lembaga Non-Keuangan (Valas / Money Order)",
	"6211": "Pialang / Sekuritas",
	"6300": "Asuransi",
	"6399": "Asuransi Lainnya",
	"6513": "Agen Properti / Real Estate",
	// Hotel, laundry, dan jasa personal
	"7011": "Hotel / Motel",
	"7012": "Timeshare",
	"7032": "Perkemahan Olahraga / Rekreasi",
	"7033": "Taman Trailer / Perkemahan",
	"7210": "Laundry / Dry Cleaning",
	"7211": "Laundry Koin",
	"7216": "Dry Cleaning",
	"7217": "Pembersih Karpet",
	"7221": "Studio Foto",
	"7230": "Salon Rambut / Kecantikan",
	"7251": "Perbaikan Sepatu / Tukang Kunci",
	"7261": "Pemakaman / Kremasi",
	"7276": "Jasa Persiapan Pajak",
	"7277": "Penasihat Keuangan / Konseling",
	"7278": "Jasa Belanja / Pembelian",
	"7296": "Penyewaan Pakaian",
	"7297": "Terapi Pijat",
	"7298": "Spa Kesehatan / Kecantikan",
	"7299": "Jasa Personal Lainnya",
	// Jasa bisnis dan profesional
	"7311": "Jasa Iklan",
	"7321": "Laporan Kredit Konsumen",
	"7333": "Fotografi Komersial",
	"7338": "Fotokopi / Cetak Cepat",
	"7342": "Pengendalian Hama",
	"7349": "Jasa Kebersihan Gedung",
	"7361": "Agen Tenaga Kerja",
	"7372": "Pemrograman Komputer / Pengolahan Data",
	"7375": "Layanan Informasi / Pencarian",
	"7379": "Perbaikan Komputer",
	"7392": "Konsultasi Manajemen",
	"7393": "Agen Detektif / Keamanan",
	"7394": "Penyewaan Peralatan",
	"7395": "Lab Foto",
	"7399": "Jasa Bisnis Lainnya",
	// Bengkel dan perbaikan
	"7512": "Penyewaan Mobil",
	"7513": "Penyewaan Truk",
	"7519": "Penyewaan Motor Home",
	"7523": "Parkir",
	"7531": "Bengkel Mobil (Bodi)",
	"7534": "Perbaikan Ban",
	"7535": "Cat Mobil",
	"7538": "Bengkel Mobil Umum",
	"7539": "Bengkel Mobil Lainnya",
	"7542": "Cuci Mobil",
	"7549": "Derek / Jasa Mobil Lainnya",
	"7622": "Perbaikan Elektronik",
	"7623": "Perbaikan AC / Kulkas",
	"7629": "Perbaikan Peralatan Listrik",
	"7631": "Perbaikan Jam / Perhiasan",
	"7641": "Perbaikan Perabot",
	"7692": "Las / Perbaikan",
	"7699": "Perbaikan Lainnya",
	// Hiburan dan rekreasi
	"7801": "Kasino Berlisensi",
	"7829": "Produksi Film",
	"7832": "Bioskop",
	"7841": "Penyewaan Video",
	"7911": "Studio Tari / Sekolah Tari",
	"7922": "Tiket Teater / Agen",
	"7929": "Band / Hiburan",
	"7932": "Biliar",
	"7933": "Bowling",
	"7941": "Olahraga Profesional",
	"7991": "Atraksi Wisata",
	"7992": "Lapangan Golf",
	"7993": "Perlengkapan Video Game",
	"7994": "Arcade Video Game",
	"7995": "Taruhan / Lotre",
	"7996": "Taman Hiburan / Karnaval",
	"7997": "Klub Rekreasi / Olahraga",
	"7998": "Akuarium / Kebun Binatang",
	"7999": "Rekreasi Lainnya",
	// Kesehatan
	"8011": "Dokter",
	"8021": "Dokter Gigi",
	"8031": "Dokter Osteopati",
	"8041": "Chiropractor",
	"8042": "Optometris",
	"8043": "Optik / Kacamata",
	"8049": "Podiatris (Dokter Kaki)",
	"8050": "Perawat / Perawatan Pribadi",
	"8062": "Rumah Sakit",
	"8071": "Lab Medis / Gigi",
	"8099": "Layanan Medis Lainnya",
	// Pendidikan, hukum, organisasi
	"8111": "Pengacara / Hukum",
	"8211": "Sekolah Dasar / Menengah",
	"8220": "Perguruan Tinggi / Universitas",
	"8241": "Sekolah Korespondensi",
	"8244": "Sekolah Bisnis / Sekretaris",
	"8249": "Sekolah Perdagangan / Kejuruan",
	"8299": "Sekolah / Pendidikan Lainnya",
	"8351": "Penitipan Anak",
	"8398": "Organisasi Amal / Sosial",
	"8661": "Organisasi Keagamaan",
	"8675": "Asosiasi Otomotif",
	"8699": "Organisasi Keanggotaan Lainnya",
	"8734": "Lab Pengujian",
	"8911": "Arsitek / Survei / Teknik",
	"8931": "Akuntansi / Audit / Pembukuan",
	"8999": "Jasa Profesional Lainnya",
	// Pemerintah
	"9211": "Biaya Pengadilan",
	"9222": "Denda",
	"9311": "Pajak Pemerintah",
	"9399": "Layanan Pemerintah Lainnya",
	"9402": "Layanan Pos Pemerintah",
}

// MCCName returns the category name for a code, or "Kode tidak dikenal".
func MCCName(code string) string {
	if n, ok := MCCNames[code]; ok {
		return n
	}
	return "Kode tidak dikenal"
}

// MCCEntry is one code + name pair, for the /api/mcc list.
type MCCEntry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// MCCList returns all known MCC codes sorted by code.
func MCCList() []MCCEntry {
	out := make([]MCCEntry, 0, len(MCCNames))
	for code, name := range MCCNames {
		out = append(out, MCCEntry{Code: code, Name: name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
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

// Tag62Names explains Additional Data sub-tags (Bahasa Indonesia).
var Tag62Names = map[string]string{
	"01": "No. Tagihan (Bill Number)",
	"02": "No. HP (Mobile Number)",
	"03": "Label Toko (Store Label)",
	"04": "No. Member (Loyalty Number)",
	"05": "Label Referensi (Reference Label)",
	"06": "Label Pelanggan (Customer Label)",
	"07": "Label Terminal (Terminal Label)",
	"08": "Tujuan Transaksi (Purpose)",
	"09": "Permintaan Data Tambahan",
}
