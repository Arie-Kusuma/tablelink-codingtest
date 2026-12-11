package shared

// also update on service beru
const (
	TENANT_TYPE_DAGANG                 = "1"
	TENANT_TYPE_JASA                   = "2"
	TENANT_TYPE_KULINER                = "3"
	TENANT_TYPE_DISTRIBUTOR            = "4"
	TENANT_TYPE_KOPERASI_SIMPAN_PINJAM = "5"
	TENANT_TYPE_MANUFAKTUR             = "6"
	TENANT_TYPE_MULTI_USAHA            = "7"
	TENANT_TYPE_LAINNYA                = "8"
	//TENANT_TYPE_SEKTOR_RIIL            = "9"
	TENANT_TYPE_KOPERASI_MULTI_USAHA = "9"
	TENANT_TYPE_KOPERASI_PENGADAAN   = "10"
	TENANT_TYPE_KOPERASI_KLINIK      = "11"
	TENANT_TYPE_KOPERASI_APOTEK      = "12"
	TENANT_TYPE_KOPERASI_PERGUDANGAN = "13"
	TENANT_TYPE_KOPERASI_KANTOR      = "14"
	TENANT_TYPE_KOPERASI_LOGISTIK    = "15"

	TENANT_TYPE_YAYASAN_PENDIDIKAN_KAMPUS  = "16"
	TENANT_TYPE_YAYASAN_PENDIDIKAN_SEKOLAH = "17"
	TENANT_TYPE_KOPERASI_DESA_MERAH_PUTIH  = "18"
)

func IsKoperasiTenantType(tenantType string) bool {
	switch tenantType {
	case TENANT_TYPE_KOPERASI_SIMPAN_PINJAM,
		TENANT_TYPE_KOPERASI_MULTI_USAHA,
		TENANT_TYPE_KOPERASI_PENGADAAN,
		TENANT_TYPE_KOPERASI_KLINIK,
		TENANT_TYPE_KOPERASI_APOTEK,
		TENANT_TYPE_KOPERASI_PERGUDANGAN,
		TENANT_TYPE_KOPERASI_KANTOR,
		TENANT_TYPE_KOPERASI_LOGISTIK,
		TENANT_TYPE_KOPERASI_DESA_MERAH_PUTIH:
		return true
	default:
		return false
	}
}

func IsYayasanPendidikanTenantType(tenantType string) bool {
	switch tenantType {
	case TENANT_TYPE_YAYASAN_PENDIDIKAN_KAMPUS,
		TENANT_TYPE_YAYASAN_PENDIDIKAN_SEKOLAH:
		return true
	default:
		return false
	}
}

const (
	DAGANG                     = "Dagang"
	JASA                       = "Jasa"
	KULINER                    = "Kuliner"
	DISTRIBUTOR                = "Distributor"
	KOPERASI_SIMPAN_PINJAM     = "Koperasi Simpan Pinjam"
	MANUFAKTUR                 = "Manufaktur"
	MULTI_USAHA                = "Multi Usaha"
	LAINNYA                    = "Lainnya"
	SEKTOR_RIIL                = "Sektor riil"
	KOPERASI_PENGADAAN         = "Koperasi Pengadaan"
	KOPERASI_KLINIK            = "Koperasi Klinik"
	KOPERASI_APOTEK            = "Koperasi Apotek"
	KOPERASI_PERGUDANGAN       = "Koperasi Pergudangan"
	KOPERASI_KANTOR            = "Koperasi Kantor"
	KOPERASI_LOGISTIK          = "Koperasi Logistik"
	KOPERASI_MULTI_USAHA       = "Koperasi Multi Usaha"
	YAYASAN_PENDIDIKAN_KAMPUS  = "Yayasan Pendidikan (Kampus)"
	YAYASAN_PENDIDIKAN_SEKOLAH = "Yayasan Pendidikan (Sekolah)"
	KOPERASI_DESA_MERAH_PUTIH  = "Koperasi Desa/Kelurahan Merah Putih"
)

func GetTenantTypeDesc() func(string) string {
	tenantTypeMap := map[string]string{
		TENANT_TYPE_DAGANG:                     DAGANG,
		TENANT_TYPE_JASA:                       JASA,
		TENANT_TYPE_KULINER:                    KULINER,
		TENANT_TYPE_DISTRIBUTOR:                DISTRIBUTOR,
		TENANT_TYPE_KOPERASI_SIMPAN_PINJAM:     KOPERASI_SIMPAN_PINJAM,
		TENANT_TYPE_MANUFAKTUR:                 MANUFAKTUR,
		TENANT_TYPE_MULTI_USAHA:                MULTI_USAHA,
		TENANT_TYPE_LAINNYA:                    LAINNYA,
		TENANT_TYPE_KOPERASI_MULTI_USAHA:       KOPERASI_MULTI_USAHA,
		TENANT_TYPE_KOPERASI_PENGADAAN:         KOPERASI_PENGADAAN,
		TENANT_TYPE_KOPERASI_KLINIK:            KOPERASI_KLINIK,
		TENANT_TYPE_KOPERASI_APOTEK:            KOPERASI_APOTEK,
		TENANT_TYPE_KOPERASI_PERGUDANGAN:       KOPERASI_PERGUDANGAN,
		TENANT_TYPE_KOPERASI_KANTOR:            KOPERASI_KANTOR,
		TENANT_TYPE_KOPERASI_LOGISTIK:          KOPERASI_LOGISTIK,
		TENANT_TYPE_YAYASAN_PENDIDIKAN_KAMPUS:  YAYASAN_PENDIDIKAN_KAMPUS,
		TENANT_TYPE_YAYASAN_PENDIDIKAN_SEKOLAH: YAYASAN_PENDIDIKAN_SEKOLAH,
		TENANT_TYPE_KOPERASI_DESA_MERAH_PUTIH:  KOPERASI_DESA_MERAH_PUTIH,
	}

	return func(key string) string {
		return tenantTypeMap[key]
	}
}
