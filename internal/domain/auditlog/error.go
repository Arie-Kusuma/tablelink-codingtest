package auditlog

import "errors"

var (
	ErrCreateData = errors.New("failed to create audit log")
	ErrGetData    = errors.New("failed to get audit log")
)
