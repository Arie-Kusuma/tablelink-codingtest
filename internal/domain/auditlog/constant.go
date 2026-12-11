package auditlog

type Action string

const (
	ACTION_CREATE Action = "created"
	ACTION_UPDATE Action = "updated"
	ACTION_DELETE Action = "deleted"
)

func (a Action) String() string {
	return string(a)
}

type ObjectName string

const (
	OBJECT_USER        ObjectName = "user"
	OBJECT_TENANT      ObjectName = "tenant"
	OBJECT_USER_TENANT ObjectName = "user_tenant"
	OBJECT_GROUP       ObjectName = "group"
	OBJECT_AUTH_LOGIN  ObjectName = "auth_login"
)

func (o ObjectName) String() string {
	return string(o)
}
