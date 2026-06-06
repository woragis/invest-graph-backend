package apperrors

const CodeInternal = "INTERNAL_V1_UNEXPECTED"

// Ready
const (
	CodeReadyGetHandlerSqlGetterFailed    = "READY_GET_V1_HANDLER_SQL_GETTER_FAILED"
	MsgReadyGetHandlerSqlGetterFailed     = "Database handle unavailable."
	CodeReadyGetHandlerDatabasePingFailed = "READY_GET_V1_HANDLER_DATABASE_PING_FAILED"
	MsgReadyGetHandlerDatabasePingFailed  = "Database is not reachable."
	CodeReadyGetHandlerRedisPingFailed    = "READY_GET_V1_HANDLER_REDIS_PING_FAILED"
	MsgReadyGetHandlerRedisPingFailed     = "Redis is not reachable."
)
