package shared

const (
	// general repository's function
	ERROR_QUERY = "error query"
	CREATE      = "create"
	GET_ALL     = "get all"

	DATE_FORMAT = "200601021504"

	// active indicator
	NO  = "N"
	YES = "Y"

	PUBLISH = "P"

	//Register Type
	SELF_REGISTER   = "1"
	INVITE_REGISTER = "2"
	FORGOT_PASSWORD = "3"
	INVITE_EXISTING = "4"

	// Redis Keys
	REDIS_KEY_SELF_REGISTER    = "SREG"
	REDIS_KEY_INVITE_EXISTING  = "IEXS"
	REDIS_KEY_INVITE_REGISTER  = "IREG"
	REDIS_KEY_FORGOT_PASSWORD  = "FPWD"
	REDIS_TENANT_EXPIRES       = "TENXP"
	REDIS_USER_ACCESS          = "access-%s"
	REDIS_ADMIN_ACCESS         = "admin-access-%s"
	REDIS_USER_ROLE            = "role-%s"
	REDIS_USER_RUNMARKET_TOKEN = "rm-token-%s"
	REDIS_USER_API_SIG         = "USR-API-SIG-%s"

	// api key prefix
	SECRET_KEY_PREFIX = "acsk"

	// api key status
	API_KEY_STATUS_ACTIVE   = "active"
	API_KEY_STATUS_INACTIVE = "inactive"
	API_KEY_STATUS_EXPIRED  = "expired"
	API_KEY_STATUS_REVOKED  = "revoked"

	// tenant qris midtrans
	TENANT_QRIS_MIDTRANS_STATUS_ACTIVE   = "A"
	TENANT_QRIS_MIDTRANS_STATUS_CANCELED = "C"

	TENANT_QRIS_MIDTRANS_PROGRES_STATUS_NOT_REGISTERED = "NR"
	TENANT_QRIS_MIDTRANS_PROGRES_STATUS_PENDING        = "P"
	TENANT_QRIS_MIDTRANS_PROGRES_STATUS_SETUP_REQUIRED = "SR"
	TENANT_QRIS_MIDTRANS_PROGRES_STATUS_ACTIVE         = "A"
)
