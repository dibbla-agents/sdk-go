package types

// Canonical event names used across the system.
// Keeping these centralized simplifies multi-language ports.
const (
	// Generic events
	EventError              = "error"
	EventStatusMessage      = "status_message"
	EventClientRegistration = "client_registration"

	// Ping/Pong - Keep-alive mechanism between SDK client and workflow server
	//
	// PING (sent by SDK client every 30 seconds by default):
	//   - event: "ping"
	//   - server: "<client_server_name>"  (e.g., "codex-go-worker")
	//   - text: "ping"
	//   - correlation_id: "" (empty)
	//   - All other fields empty (function, version, node, workflow, run, meta, payload)
	//
	// PONG (expected response from workflow server):
	//   - event: "pong"
	//   - server: "<workflow_server_name>"
	//   - text: "pong"
	//   - correlation_id: "" (empty, or echo the ping's if provided)
	//
	// The SDK client does not currently require or process pong responses,
	// but the workflow server should send them for protocol completeness
	// and potential future use (e.g., latency measurement, connection validation).
	EventPing = "ping"
	EventPong = "pong"

	// Function invocation
	EventFunctionRequest  = "function_request"
	EventFunctionResponse = "function_response"

	// Flow invocation
	EventFlowNodeRequest = "flow_node_request"

	// Cache events
	EventCacheGetRequest  = "cache_get_request"
	EventCacheGetResponse = "cache_get_response"
	EventCacheSet         = "cache_set"
	EventCacheSetResponse = "cache_set_response"

	// Store events
	EventStoreGetRequest  = "store_get_request"
	EventStoreGetResponse = "store_get_response"
	EventStoreSetRequest  = "store_set_request"
	EventStoreSetResponse = "store_set_response"

	// Server discovery/listing
	EventRequestListFunctions  = "request_list_functions"
	EventResponseListFunctions = "response_list_functions"
	EventRequestServerName     = "request_server_name"
	EventResponseServerName    = "response_server_name"
	EventRequestServerInfo     = "request_server_info"

	// Capability providers (DIB-131) — worker → server registration and
	// server → worker provider invocation
	EventResponseListCapabilityProviders = "response_list_capability_providers"
	EventCapabilityProviderRequest       = "capability_provider_request"
	EventCapabilityProviderResponse      = "capability_provider_response"
	// EventCapabilityCatalog is the one-way catalog pre-sync (DIB-152): the
	// engine pushes the full tool_search stub set at run start so providers
	// that pre-index (e.g. embeddings) can do so. No reply is expected.
	EventCapabilityCatalog = "capability_catalog"
	// EventCapabilityProviderCancel is the engine's one-way abandon notice
	// (DIB-443): the call identified by CorrelationID timed out or its run
	// was terminated, so no one will read a response. The SDK cancels the
	// in-flight handler's context; handlers that ignore their context simply
	// run to completion as before.
	EventCapabilityProviderCancel = "capability_provider_cancel"
	// EventCancelRun is the engine's broadcast that a run was stopped or
	// aborted (DIB-2065): every in-flight function call of that run has its
	// context cancelled, and calls of it not yet started are dropped.
	EventCancelRun = "cancel_run"

	// OAuth events - Request access tokens for external services (Google, Microsoft, GitHub)
	EventOAuthTokenRequest   = "oauth_token_request"
	EventOAuthTokenResponse  = "oauth_token_response"
	EventOAuthStatusRequest  = "oauth_status_request"
	EventOAuthStatusResponse = "oauth_status_response"
	EventOAuthError          = "oauth_error"
)

// Job events - for long-running job execution via gRPC
const (
	EventJobRegistration = "job_registration"
	EventJobTrigger      = "job_trigger"
	EventJobStarted      = "job_started"
	EventJobCompleted    = "job_completed"
	EventJobFailed       = "job_failed"
	EventTaskStarted     = "task_started"
	EventTaskCompleted   = "task_completed"
	EventTaskFailed      = "task_failed"
	EventTaskSkipped     = "task_skipped"
	EventLogMessage      = "log_message"
	EventProgressUpdate  = "progress_update"

	// EventJobCancel is the server asking a running job to stop (DIB-1381):
	// someone pressed Stop. The SDK cancels the job's JobContext.
	EventJobCancel = "job_cancel"
	// EventJobCancelled is the worker's answer: the job stopped after a
	// cancel. It is the run's terminal event, instead of completed/failed.
	EventJobCancelled = "job_cancelled"
)
