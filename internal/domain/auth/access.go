package auth

type GroupCategoryAccess uint64
type Access uint64

const (
	ACCESS_ACCOUNT_PROFILE GroupCategoryAccess = 1
	ACCESS_COMPANY_PROFILE GroupCategoryAccess = 2 << iota
	ACCESS_BILLING
	ACCESS_PREFRENCES
	ACCESS_USERS
	ACCESS_ACCOUNT_MAPPING
	ACCESS_BUSINESS_FLOW
	ACCESS_COMMON_MASTER_DATA
	ACCESS_INTEGRATION
	ACCESS_CONSOLIDATION

	USER_ACCESS             = ACCESS_ACCOUNT_PROFILE | ACCESS_PREFRENCES
	ADMIN_ACCESS            = USER_ACCESS | ACCESS_COMPANY_PROFILE | ACCESS_USERS | ACCESS_ACCOUNT_MAPPING | ACCESS_BUSINESS_FLOW | ACCESS_COMMON_MASTER_DATA | ACCESS_CONSOLIDATION
	SUPER_USER_ACCESS       = ADMIN_ACCESS | ACCESS_BILLING | ACCESS_INTEGRATION
	ADMIN_ADDITIONAL_ACCESS = ACCESS_BILLING
)

const (
	ACCESS_AKUNTANSI Access = 1
	ACCESS_KEUANGAN  Access = 2 << iota
	ACCESS_PENJUALAN
	ACCESS_PEMBELIAN
	ACCESS_INSIGHT
	ACCESS_KOPERASI
	ACCESS_ASSET
	ACCESS_BUDGET
	ACCESS_POS
	ACCESS_PAPERLESS
	ACCESS_PROJECT
	ACCESS_INVENTORY

	trial = ACCESS_AKUNTANSI | ACCESS_KEUANGAN | ACCESS_PENJUALAN | ACCESS_PEMBELIAN | ACCESS_INSIGHT | ACCESS_ASSET | ACCESS_BUDGET | ACCESS_POS | ACCESS_PROJECT | ACCESS_INVENTORY | ACCESS_PAPERLESS
)

const (
	ACCESS_MENU_AKUNTANSI = "Akuntansi"
	ACCESS_MENU_KEUANGAN  = "Keuangan"
	ACCESS_MENU_PENJUALAN = "Penjualan"
	ACCESS_MENU_PEMBELIAN = "Pembelian"
	ACCESS_MENU_INSIGHT   = "Insight"
	ACCESS_MENU_KOPERASI  = "Koperasi"
	ACCESS_MENU_ASSET     = "Asset"
	ACCESS_MENU_BUDGET    = "Anggaran"
	ACCESS_MENU_POS       = "Poin Of Sales (Kasir)"
	ACCESS_MENU_PAPERLESS = "Paperless"
	ACCESS_MENU_PROJECT   = "Project"
	ACCESS_MENU_INVENTORY = "Inventory"

	MENU_ACCESS_ACCOUNT_PROFILE    = "Profil Akun"
	MENU_ACCESS_COMPANY_PROFILE    = "Profil Perusahaan"
	MENU_ACCESS_BILLING            = "Tagihan"
	MENU_ACCESS_PREFRENCES         = "Preferensi"
	MENU_ACCESS_USERS              = "Anggota"
	MENU_ACCESS_ACCOUNT_MAPPING    = "Pemetaan Akun"
	MENU_ACCESS_BUSINESS_FLOW      = "Alur Bisnis"
	MENU_ACCESS_COMMON_MASTER_DATA = "Umum"
	MENU_ACCESS_INTEGRATION        = "Integrasi"
	MENU_ACCESS_CONSOLIDATION      = "Konsolidasi"

	SUPER_USER = "Super User"
	ADMIN      = "Admin"
	USER       = "User"

	MENU_BUKU_KAS                           = "Buku Kas"
	MENU_LAPORAN_ARUS_KAS                   = "Laporan Arus Kas"
	MENU_MATA_UANG                          = "Mata Uang"
	MENU_BANK                               = "Bank"
	MENU_AKUN_KAS_BANK                      = "Akun Kas & Bank"
	MENU_MUTASI_KAS_BANK                    = "Mutasi Kas Bank"
	MENU_BUKU_BESAR                         = "Buku Besar"
	MENU_NERACA_KEUANGAN                    = "Neraca Keuangan"
	MENU_LAPORAN_LABA_RUGI                  = "Laporan Laba Rugi"
	MENU_KATEGORI_PELANGGAN                 = "Kategori Pelanggan"
	MENU_DATA_PELANGGAN                     = "Data Pelanggan"
	MENU_TIM_PENJUALAN                      = "Tim Penjualan"
	MENU_HARGA_PRODUK                       = "Harga Produk"
	MENU_PEMESANAN                          = "Pemesanan"
	MENU_PEMESANAN_RUTIN                    = "Pemesanan Rutin"
	MENU_FAKTUR_PENJUALAN                   = "Faktur Penjualan"
	MENU_FAKTUR_RETUR_PENJUALAN             = "Faktur Retur Penjualan"
	MENU_PENERIMAAN_PENJUALAN               = "Penerimaan Penjualan"
	MENU_LAPORAN_UMUR_FAKTUR                = "Laporan Umur Faktur"
	MENU_LAPORAN_PEMBUKUAN_FAKTUR_PENJUALAN = "Laporan Pembukuan Faktur Penjualan"
	MENU_MONITORING_PENJUALAN               = "Monitoring Penjualan"
	MENU_PERFORMA_TIM_PENJUALAN             = "Performa Tim Penjualan"
	MENU_PERFORMA_REALISASI_PENJUALAN       = "Performa Realisasi Penjualan"
	MENU_KATEGORI_VENDOR                    = "Kategori Vendor"
	MENU_DATA_VENDOR                        = "Data Vendor"
	MENU_PENGADAAN                          = "Pengadaan"
	MENU_PENGADAAN_RUTIN                    = "Pengadaan Rutin"
	MENU_FAKTUR_PEMBELIAN                   = "Faktur Pembelian"
	MENU_FAKTUR_RETUR_PEMBELIAN             = "Faktur Retur Pembelian"
	MENU_PEMBAYARAN_PEMBELIAN               = "Pembayaran Pembelian"
	MENU_LAPORAN_UMUM_FAKTUR                = "Laporan umum Faktur"
	MENU_LAPORAN_PEMBUKUAN_FAKTUR_PEMBELIAN = "Laporan Pembukuan Faktur Pembelian"
	MENU_MONITORING_PEMBELIAN               = "Monitoring Pembelian"
	MENU_RIWAYAT_PEMESANAN_VENDOR           = "Riwayat Pemesanan Vendor"
)

func (g GroupCategoryAccess) HasAccess(access GroupCategoryAccess) bool {
	return (g & access) == access
}

func (g GroupCategoryAccess) ListAvailableAccess() map[GroupCategoryAccess]string {
	accessMap := map[GroupCategoryAccess]string{
		ACCESS_ACCOUNT_PROFILE:    MENU_ACCESS_ACCOUNT_PROFILE,
		ACCESS_COMPANY_PROFILE:    MENU_ACCESS_COMPANY_PROFILE,
		ACCESS_BILLING:            MENU_ACCESS_BILLING,
		ACCESS_PREFRENCES:         MENU_ACCESS_PREFRENCES,
		ACCESS_USERS:              MENU_ACCESS_USERS,
		ACCESS_ACCOUNT_MAPPING:    MENU_ACCESS_ACCOUNT_MAPPING,
		ACCESS_BUSINESS_FLOW:      MENU_ACCESS_BUSINESS_FLOW,
		ACCESS_COMMON_MASTER_DATA: MENU_ACCESS_COMMON_MASTER_DATA,
		ACCESS_INTEGRATION:        MENU_ACCESS_INTEGRATION,
		ACCESS_CONSOLIDATION:      MENU_ACCESS_CONSOLIDATION,
	}
	access := make(map[GroupCategoryAccess]string)
	for accessType, accessStr := range accessMap {
		if g.HasAccess(accessType) {
			access[accessType] = accessStr
		}
	}
	return access
}

func (g GroupCategoryAccess) ListAllRoles() map[GroupCategoryAccess]string {
	accessMap := map[GroupCategoryAccess]string{
		USER_ACCESS:  USER,
		ADMIN_ACCESS: ADMIN,
	}
	return accessMap
}

func (g GroupCategoryAccess) SystemlistAllRoles() map[GroupCategoryAccess]string {
	accessMap := map[GroupCategoryAccess]string{
		USER_ACCESS:       USER,
		ADMIN_ACCESS:      ADMIN,
		SUPER_USER_ACCESS: SUPER_USER,
	}
	return accessMap
}

func (a *GroupCategoryAccess) GetAdminAccess(accessValue GroupCategoryAccess) map[GroupCategoryAccess]string {
	result := make(map[GroupCategoryAccess]string)

	if accessValue&ACCESS_BILLING != 0 {
		result[ACCESS_BILLING] = MENU_ACCESS_BILLING
	}

	if accessValue&ACCESS_CONSOLIDATION != 0 {
		result[ACCESS_CONSOLIDATION] = MENU_ACCESS_CONSOLIDATION
	}

	return result
}

func (a *Access) GetAccessMenus(accessValue Access) map[Access]string {
	result := make(map[Access]string)

	if accessValue&ACCESS_AKUNTANSI != 0 {
		result[ACCESS_AKUNTANSI] = ACCESS_MENU_AKUNTANSI
	}
	if accessValue&ACCESS_KEUANGAN != 0 {
		result[ACCESS_KEUANGAN] = ACCESS_MENU_KEUANGAN
	}
	if accessValue&ACCESS_PENJUALAN != 0 {
		result[ACCESS_PENJUALAN] = ACCESS_MENU_PENJUALAN
	}
	if accessValue&ACCESS_PEMBELIAN != 0 {
		result[ACCESS_PEMBELIAN] = ACCESS_MENU_PEMBELIAN
	}
	if accessValue&ACCESS_INSIGHT != 0 {
		result[ACCESS_INSIGHT] = ACCESS_MENU_INSIGHT
	}
	if accessValue&ACCESS_KOPERASI != 0 {
		result[ACCESS_KOPERASI] = ACCESS_MENU_KOPERASI
	}
	if accessValue&ACCESS_ASSET != 0 {
		result[ACCESS_ASSET] = ACCESS_MENU_ASSET
	}
	if accessValue&ACCESS_POS != 0 {
		result[ACCESS_POS] = ACCESS_MENU_POS
	}
	if accessValue&ACCESS_BUDGET != 0 {
		result[ACCESS_BUDGET] = ACCESS_MENU_BUDGET
	}
	if accessValue&ACCESS_PAPERLESS != 0 {
		result[ACCESS_PAPERLESS] = ACCESS_MENU_PAPERLESS
	}
	if accessValue&ACCESS_PROJECT != 0 {
		result[ACCESS_PROJECT] = ACCESS_MENU_PROJECT
	}
	if accessValue&ACCESS_INVENTORY != 0 {
		result[ACCESS_INVENTORY] = ACCESS_MENU_INVENTORY
	}

	return result
}

func (a *Access) SyncAccess(targetAccess, referenceAccess Access) Access {
	return targetAccess & referenceAccess
}

func (a *Access) HasAdditionalAccess(targetAccess, referenceAccess Access) bool {
	added := referenceAccess &^ targetAccess
	removed := targetAccess &^ referenceAccess
	return added != 0 && removed == 0
}
