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

// User
const (
	CodeHandlerPathIDInvalid = "HANDLER_V1_PATH_ID_INVALID"
	MsgHandlerPathIDInvalid  = "Invalid resource id."

	CodeUserGetV1ServiceNotFound       = "USER_GET_V1_SERVICE_NOT_FOUND"
	MsgUserGetV1ServiceNotFound        = "User not found."
	CodeUserGetV1ServiceLoadFailed     = "USER_GET_V1_SERVICE_LOAD_FAILED"
	MsgUserGetV1ServiceLoadFailed      = "Failed to load user."
	CodeUserGetV1ServiceHoldingsFailed = "USER_GET_V1_SERVICE_HOLDINGS_FAILED"
	MsgUserGetV1ServiceHoldingsFailed  = "Failed to load user holdings."

	CodeUserListV1ServiceProfileInvalid = "USER_LIST_V1_SERVICE_PROFILE_INVALID"
	MsgUserListV1ServiceProfileInvalid  = "Invalid profile filter."
	CodeUserListV1ServiceLoadFailed     = "USER_LIST_V1_SERVICE_LOAD_FAILED"
	MsgUserListV1ServiceLoadFailed      = "Failed to list users."
	CodeUserListV1ServiceHoldingsFailed = "USER_LIST_V1_SERVICE_HOLDINGS_FAILED"
	MsgUserListV1ServiceHoldingsFailed  = "Failed to count holdings."

	CodeUserPostV1ServiceNameEmpty    = "USER_POST_V1_SERVICE_NAME_EMPTY"
	MsgUserPostV1ServiceNameEmpty     = "Display name is required."
	CodeUserPostV1ServiceProfileInvalid = "USER_POST_V1_SERVICE_PROFILE_INVALID"
	MsgUserPostV1ServiceProfileInvalid  = "Invalid profile."
	CodeUserPostV1ServiceCreateFailed = "USER_POST_V1_SERVICE_CREATE_FAILED"
	MsgUserPostV1ServiceCreateFailed  = "Failed to create user."
	CodeUserPostV1HandlerBodyInvalid  = "USER_POST_V1_HANDLER_BODY_INVALID"
	MsgUserPostV1HandlerBodyInvalid   = "Invalid request body."

	CodeUserPatchV1ServiceNotFound        = "USER_PATCH_V1_SERVICE_NOT_FOUND"
	MsgUserPatchV1ServiceNotFound         = "User not found."
	CodeUserPatchV1ServiceNameEmpty       = "USER_PATCH_V1_SERVICE_NAME_EMPTY"
	MsgUserPatchV1ServiceNameEmpty        = "Display name cannot be empty."
	CodeUserPatchV1ServiceProfileInvalid  = "USER_PATCH_V1_SERVICE_PROFILE_INVALID"
	MsgUserPatchV1ServiceProfileInvalid   = "Invalid profile."
	CodeUserPatchV1ServiceUpdateFailed    = "USER_PATCH_V1_SERVICE_UPDATE_FAILED"
	MsgUserPatchV1ServiceUpdateFailed     = "Failed to update user."
	CodeUserPatchV1ServiceLoadFailed      = "USER_PATCH_V1_SERVICE_LOAD_FAILED"
	MsgUserPatchV1ServiceLoadFailed       = "Failed to load user."
	CodeUserPatchV1HandlerBodyInvalid     = "USER_PATCH_V1_HANDLER_BODY_INVALID"
	MsgUserPatchV1HandlerBodyInvalid      = "Invalid request body."
)

// Similarity
const (
	CodeSimilarityGetV1ServiceUserNotFound = "SIMILARITY_GET_V1_SERVICE_USER_NOT_FOUND"
	MsgSimilarityGetV1ServiceUserNotFound  = "User not found."
	CodeSimilarityGetV1ServiceLoadFailed   = "SIMILARITY_GET_V1_SERVICE_LOAD_FAILED"
	MsgSimilarityGetV1ServiceLoadFailed    = "Failed to compute similarity."
)

// Graph
const (
	CodeGraphGetV1ServiceLoadFailed    = "GRAPH_GET_V1_SERVICE_LOAD_FAILED"
	MsgGraphGetV1ServiceLoadFailed     = "Failed to build graph."
	CodeGraphGetV1HandlerUserIDInvalid = "GRAPH_GET_V1_HANDLER_USER_ID_INVALID"
	MsgGraphGetV1HandlerUserIDInvalid  = "Invalid selectedUserId."
)

// Recommendation
const (
	CodeRecommendationGetV1ServiceUserNotFound = "RECOMMENDATION_GET_V1_SERVICE_USER_NOT_FOUND"
	MsgRecommendationGetV1ServiceUserNotFound  = "User not found."
	CodeRecommendationGetV1ServiceLoadFailed   = "RECOMMENDATION_GET_V1_SERVICE_LOAD_FAILED"
	MsgRecommendationGetV1ServiceLoadFailed    = "Failed to compute recommendations."
)

// Holding
const (
	CodeHoldingGetV1ServiceUserNotFound = "HOLDING_GET_V1_SERVICE_USER_NOT_FOUND"
	MsgHoldingGetV1ServiceUserNotFound  = "User not found."
	CodeHoldingGetV1ServiceLoadFailed   = "HOLDING_GET_V1_SERVICE_LOAD_FAILED"
	MsgHoldingGetV1ServiceLoadFailed    = "Failed to load holdings."

	CodeHoldingPutV1ServiceUserNotFound  = "HOLDING_PUT_V1_SERVICE_USER_NOT_FOUND"
	MsgHoldingPutV1ServiceUserNotFound   = "User not found."
	CodeHoldingPutV1ServiceAssetNotFound = "HOLDING_PUT_V1_SERVICE_ASSET_NOT_FOUND"
	MsgHoldingPutV1ServiceAssetNotFound  = "Asset not found."
	CodeHoldingPutV1ServiceLoadFailed    = "HOLDING_PUT_V1_SERVICE_LOAD_FAILED"
	MsgHoldingPutV1ServiceLoadFailed     = "Failed to load holdings."
	CodeHoldingPutV1ServiceReplaceFailed = "HOLDING_PUT_V1_SERVICE_REPLACE_FAILED"
	MsgHoldingPutV1ServiceReplaceFailed  = "Failed to replace holdings."
	CodeHoldingPutV1HandlerBodyInvalid   = "HOLDING_PUT_V1_HANDLER_BODY_INVALID"
	MsgHoldingPutV1HandlerBodyInvalid    = "Invalid request body."
)

// Internal
const (
	CodeInternalV1HandlerDisabled    = "INTERNAL_V1_HANDLER_DISABLED"
	MsgInternalV1HandlerDisabled     = "Internal endpoints are disabled."
	CodeInternalV1HandlerTokenInvalid  = "INTERNAL_V1_HANDLER_TOKEN_INVALID"
	MsgInternalV1HandlerTokenInvalid   = "Invalid internal token."
	CodeInternalSeedV1ServiceFailed  = "INTERNAL_SEED_V1_SERVICE_FAILED"
	MsgInternalSeedV1ServiceFailed   = "Failed to seed demo data."
)

// Cluster
const (
	CodeClusterGetV1ServiceLoadFailed    = "CLUSTER_GET_V1_SERVICE_LOAD_FAILED"
	MsgClusterGetV1ServiceLoadFailed     = "Failed to compute clusters."
	CodeClusterGetV1ServiceUserNotFound  = "CLUSTER_GET_V1_SERVICE_USER_NOT_FOUND"
	MsgClusterGetV1ServiceUserNotFound   = "User not found in cluster assignments."
)

// Path
const (
	CodePathPostV1ServiceUserNotFound   = "PATH_POST_V1_SERVICE_USER_NOT_FOUND"
	MsgPathPostV1ServiceUserNotFound    = "User not found."
	CodePathPostV1ServiceAssetNotFound  = "PATH_POST_V1_SERVICE_ASSET_NOT_FOUND"
	MsgPathPostV1ServiceAssetNotFound   = "Target asset not found."
	CodePathPostV1ServiceTickerEmpty    = "PATH_POST_V1_SERVICE_TICKER_EMPTY"
	MsgPathPostV1ServiceTickerEmpty     = "Target ticker is required."
	CodePathPostV1ServiceAlgoInvalid    = "PATH_POST_V1_SERVICE_ALGO_INVALID"
	MsgPathPostV1ServiceAlgoInvalid     = "Invalid path algorithm."
	CodePathPostV1ServiceLoadFailed     = "PATH_POST_V1_SERVICE_LOAD_FAILED"
	MsgPathPostV1ServiceLoadFailed      = "Failed to build path graph."
	CodePathPostV1HandlerBodyInvalid    = "PATH_POST_V1_HANDLER_BODY_INVALID"
	MsgPathPostV1HandlerBodyInvalid     = "Invalid request body."
	CodePathPostV1HandlerAssetIDInvalid = "PATH_POST_V1_HANDLER_ASSET_ID_INVALID"
	MsgPathPostV1HandlerAssetIDInvalid  = "Invalid targetAssetId."
)

// Explanation
const (
	CodeExplanationPostV1ServiceUserNotFound       = "EXPLANATION_POST_V1_SERVICE_USER_NOT_FOUND"
	MsgExplanationPostV1ServiceUserNotFound        = "User not found."
	CodeExplanationPostV1ServiceTickerNotFound     = "EXPLANATION_POST_V1_SERVICE_TICKER_NOT_FOUND"
	MsgExplanationPostV1ServiceTickerNotFound      = "Recommendation not found for ticker."
	CodeExplanationPostV1ServiceLoadFailed         = "EXPLANATION_POST_V1_SERVICE_LOAD_FAILED"
	MsgExplanationPostV1ServiceLoadFailed          = "Failed to enqueue explanation."
	CodeExplanationPostV1ServiceQueueUnavailable   = "EXPLANATION_POST_V1_SERVICE_QUEUE_UNAVAILABLE"
	MsgExplanationPostV1ServiceQueueUnavailable    = "Job queue is unavailable."
	CodeExplanationGetV1ServiceNotFound              = "EXPLANATION_GET_V1_SERVICE_NOT_FOUND"
	MsgExplanationGetV1ServiceNotFound             = "Explanation job not found."
	CodeExplanationGetV1ServiceLoadFailed          = "EXPLANATION_GET_V1_SERVICE_LOAD_FAILED"
	MsgExplanationGetV1ServiceLoadFailed           = "Failed to load explanation job."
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
