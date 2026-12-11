package auditlog

import "time"

type AuditLog struct {
	ID          int64       `db:"ID"`
	ObjectName  ObjectName  `db:"ObjectName"`
	RecordID    string      `db:"RecordID"`
	Action      Action      `db:"Action"`
	ChangedBy   string      `db:"ChangedBy"`
	ProfileName string      `db:"ProfileName"`
	Data        interface{} `db:"Data"`
	ChangeStamp time.Time   `db:"ChangeStamp"`
	TenantCode  string      `db:"-"`
}
