package apperrors

const CodeInternal = "INTERNAL_V1_UNEXPECTED"

// Asset
const (
	CodeAssetGetV1ServiceTickerEmpty   = "ASSET_GET_V1_SERVICE_TICKER_EMPTY"
	MsgAssetGetV1ServiceTickerEmpty    = "Asset ticker is required."
	CodeAssetGetV1ServiceNotFound      = "ASSET_GET_V1_SERVICE_NOT_FOUND"
	MsgAssetGetV1ServiceNotFound       = "Asset not found."
	CodeAssetGetV1ServiceLoadFailed    = "ASSET_GET_V1_SERVICE_LOAD_FAILED"
	MsgAssetGetV1ServiceLoadFailed     = "Failed to load asset."

	CodeAssetListV1ServiceTypeInvalid  = "ASSET_LIST_V1_SERVICE_TYPE_INVALID"
	MsgAssetListV1ServiceTypeInvalid   = "Invalid asset type filter."
	CodeAssetListV1ServiceLoadFailed   = "ASSET_LIST_V1_SERVICE_LOAD_FAILED"
	MsgAssetListV1ServiceLoadFailed    = "Failed to list assets."

	CodeAssetPostV1ServiceTickerEmpty    = "ASSET_POST_V1_SERVICE_TICKER_EMPTY"
	MsgAssetPostV1ServiceTickerEmpty     = "Asset ticker is required."
	CodeAssetPostV1ServiceNameEmpty      = "ASSET_POST_V1_SERVICE_NAME_EMPTY"
	MsgAssetPostV1ServiceNameEmpty       = "Asset name is required."
	CodeAssetPostV1ServiceTypeInvalid    = "ASSET_POST_V1_SERVICE_TYPE_INVALID"
	MsgAssetPostV1ServiceTypeInvalid     = "Invalid asset type."
	CodeAssetPostV1ServiceRiskInvalid    = "ASSET_POST_V1_SERVICE_RISK_INVALID"
	MsgAssetPostV1ServiceRiskInvalid     = "Invalid risk level."
	CodeAssetPostV1ServiceTickerConflict = "ASSET_POST_V1_SERVICE_TICKER_CONFLICT"
	MsgAssetPostV1ServiceTickerConflict  = "Asset ticker already exists."
	CodeAssetPostV1ServiceCreateFailed   = "ASSET_POST_V1_SERVICE_CREATE_FAILED"
	MsgAssetPostV1ServiceCreateFailed    = "Failed to create asset."

	CodeAssetPostV1HandlerBodyInvalid = "ASSET_POST_V1_HANDLER_BODY_INVALID"
	MsgAssetPostV1HandlerBodyInvalid  = "Invalid request body."
)

// Ready
const (
	CodeReadyGetHandlerSqlGetterFailed    = "READY_GET_V1_HANDLER_SQL_GETTER_FAILED"
	MsgReadyGetHandlerSqlGetterFailed     = "Database handle unavailable."
	CodeReadyGetHandlerDatabasePingFailed = "READY_GET_V1_HANDLER_DATABASE_PING_FAILED"
	MsgReadyGetHandlerDatabasePingFailed  = "Database is not reachable."
	CodeReadyGetHandlerRedisPingFailed    = "READY_GET_V1_HANDLER_REDIS_PING_FAILED"
	MsgReadyGetHandlerRedisPingFailed     = "Redis is not reachable."
)
