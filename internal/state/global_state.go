package state

import (
	"context"
	"time"

	"github.com/dibbla-agents/sdk-go/internal/basefunction"
	"github.com/dibbla-agents/sdk-go/internal/communication"
	"github.com/dibbla-agents/sdk-go/internal/dispatcher"
	"github.com/dibbla-agents/sdk-go/internal/grpccache"
	"github.com/dibbla-agents/sdk-go/internal/grpcstore"
	"github.com/dibbla-agents/sdk-go/internal/maps"
	"github.com/dibbla-agents/sdk-go/internal/oauth"
	"github.com/dibbla-agents/sdk-go/internal/rpc"
	"github.com/dibbla-agents/sdk-go/internal/types"
)

type GlobalState struct {
	GrpcCache  *grpccache.Client
	GrpcStore  *grpcstore.Client
	OAuth      *oauth.Client
	ServerName string
	// ServerDescription is sent with the function list (DIB-3292).
	ServerDescription string
	Functions         *maps.SafeFunctionMap[string, basefunction.FunctionInterface]
	ResponseHandlers  *maps.SafeFunctionMap[string, chan *[]byte]
	RpcClient         *rpc.RpcClient
	ExecutionState    *maps.SafeFunctionMap[string, any]
	WorkflowComm      communication.WorkflowCommunicator
	Dispatcher        *dispatcher.Dispatcher
	// CapabilityProviders holds the provider definitions announced to the
	// workflow server alongside functions. Populated once during
	// Server.Start() before handlers activate; read-only afterwards.
	CapabilityProviders []types.CapabilityProviderDefinition
	// CapabilityProviderHandlers maps "<capability>/<name>" to the invoke
	// closure that decodes a capability_provider_request, runs the typed
	// seat handler (e.g. ToolSearchProvider.Select), and encodes the
	// response payload (DIB-152). Populated alongside CapabilityProviders;
	// read-only after handlers activate. Absent key = no handler declared
	// (the request gets an explicit "not supported" error).
	CapabilityProviderHandlers map[string]CapabilityProviderHandler
	// CapabilityCancelFuncs maps an in-flight capability call's correlation
	// ID to the cancel func for the context its handler runs under (DIB-443).
	// Stored by the request dispatch, removed when the handler returns;
	// invoked when the engine's capability_provider_cancel arrives.
	CapabilityCancelFuncs *maps.SafeFunctionMap[string, context.CancelFunc]
	// CancelledCapabilityCalls tombstones correlation IDs whose cancel arrived
	// BEFORE the request dispatch stored a cancel func — possible because
	// cancels dispatch direct while requests queue through the worker pool, so
	// a request parked past the engine's per-call budget is overtaken by its
	// own abandon notice. The dispatch checks (and consumes) the tombstone
	// before running the handler, so an already-abandoned call is never
	// executed. Entries are consumed by the dispatch; a request dropped
	// entirely (queue full) leaks one small entry, which is acceptable.
	CancelledCapabilityCalls *maps.SafeFunctionMap[string, struct{}]
	// RunCancelFuncs maps an in-flight function call, keyed
	// "<run>/<correlation>/<seq>", to the cancel func for the context its
	// handler runs under (DIB-2065). Stored by the function_request dispatch,
	// removed when the handler returns; the engine's cancel_run cancels every
	// entry with the "<run>/" prefix.
	RunCancelFuncs *maps.SafeFunctionMap[string, context.CancelFunc]
	// CancelledRuns tombstones runs whose cancel_run arrived, with the time
	// it arrived. cancel_run dispatches direct while function requests queue
	// through the worker pool, so a request can surface after its run was
	// stopped; the dispatch drops it instead of running it. Entries expire
	// (see handlers.cancelledRunTTL) and are swept on the next cancel_run.
	CancelledRuns *maps.SafeFunctionMap[string, time.Time]
}

// CapabilityProviderHandler decodes a capability_provider_request payload,
// runs the provider's seat logic, and returns the response payload to send
// back. A non-nil error is turned into an error event by the dispatcher.
// ctx is cancelled when the engine abandons the call (DIB-443: the per-call
// timeout fired, or the run was terminated) — handlers should stop work and
// abort writes when it fires.
type CapabilityProviderHandler func(ctx context.Context, reqPayload *[]byte) (*[]byte, error)
