package formatter

type Status string

var (
	Success                  Status = "00"
	CacheError               Status = "ERR01"
	DatabaseError            Status = "ERR02"
	InvalidRequest           Status = "ERR03"
	DataNotFound             Status = "ERR04"
	InternalServerError      Status = "ERR05"
	DataConflict             Status = "ERR06"
	Unauthorized             Status = "ERR07"
	LimitUserInGroupExceeded Status = "ERR08"
	UserInactive             Status = "ERR09"
	ExternalServiceError     Status = "ERR10"
	UnprocessableEntity      Status = "ERR11"
	TenantExpired            Status = "ERR12"
	TooManyRequest           Status = "ERR13"
	CosentRequired           Status = "ERR14"
	InvalidAccess            Status = "ERR15"
	SetPasswordRequired      Status = "ERR16"
	QuotaExceeded            Status = "ERR17"
)

func (s Status) String() string {
	return string(s)
}
