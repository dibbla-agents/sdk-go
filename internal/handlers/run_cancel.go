package handlers

import (
	"context"
	"log"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dibbla-agents/sdk-go/internal/state"
	"github.com/dibbla-agents/sdk-go/internal/types"
)

// cancelledRunTTL is how long a stopped run's tombstone drops function
// requests that were still queued when cancel_run arrived. It only has to
// outlast the worker-pool queue, not the run.
const cancelledRunTTL = 10 * time.Minute

// callSeq makes each in-flight call's key unique, so two calls that share a
// run and correlation ID never overwrite or delete each other's entry.
var callSeq atomic.Uint64

// startRunCall gives a function call a context that cancel_run for its run
// cancels. ok is false when the run was already stopped: the caller must not
// run the function. done releases the call's entry and must be called when
// the handler returns.
func startRunCall(gs *state.GlobalState, message *types.EventMessage) (ctx context.Context, done func(), ok bool) {
	ctx, cancel := context.WithCancel(context.Background())
	if message.Run == "" || gs.RunCancelFuncs == nil {
		return ctx, cancel, true
	}
	key := message.Run + "/" + message.CorrelationID + "/" + strconv.FormatUint(callSeq.Add(1), 10)
	gs.RunCancelFuncs.Store(key, cancel)
	done = func() {
		gs.RunCancelFuncs.Delete(key)
		cancel()
	}
	// Checked after the cancel func is stored: cancel_run tombstones before it
	// scans, so a cancel racing this call either sees the entry or left a
	// tombstone this check sees.
	if runCancelled(gs, message.Run) {
		done()
		return ctx, func() {}, false
	}
	return ctx, done, true
}

// runCancelled reports whether cancel_run arrived for run within the TTL.
func runCancelled(gs *state.GlobalState, run string) bool {
	if gs.CancelledRuns == nil {
		return false
	}
	at, ok := gs.CancelledRuns.Load(run)
	return ok && time.Since(at) < cancelledRunTTL
}

// cancelRun handles cancel_run: tombstone the run, then cancel every
// in-flight call of it. Handlers that pass ctx to their I/O stop; the rest run
// to completion and their result is dropped.
func cancelRun(gs *state.GlobalState, run string) {
	if run == "" || gs.RunCancelFuncs == nil || gs.CancelledRuns == nil {
		return
	}
	now := time.Now()
	gs.CancelledRuns.Store(run, now)
	var expired []string
	gs.CancelledRuns.Range(func(r string, at time.Time) bool {
		if now.Sub(at) >= cancelledRunTTL {
			expired = append(expired, r)
		}
		return true
	})
	for _, r := range expired {
		gs.CancelledRuns.Delete(r)
	}

	prefix := run + "/"
	var keys []string
	gs.RunCancelFuncs.Range(func(key string, cancel context.CancelFunc) bool {
		if strings.HasPrefix(key, prefix) {
			cancel()
			keys = append(keys, key)
		}
		return true
	})
	for _, key := range keys {
		gs.RunCancelFuncs.Delete(key)
	}
	log.Printf("cancel_run: cancelled %d in-flight function(s) for run %s", len(keys), run)
}
