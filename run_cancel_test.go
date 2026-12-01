package sdk

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/dibbla-agents/sdk-go/internal/basefunction"
	"github.com/dibbla-agents/sdk-go/internal/dispatcher"
	"github.com/dibbla-agents/sdk-go/internal/handlers"
	"github.com/dibbla-agents/sdk-go/internal/maps"
	"github.com/dibbla-agents/sdk-go/internal/state"
	"github.com/dibbla-agents/sdk-go/internal/types"
)

// pipeComm feeds events into the worker's inbound loop and records what the
// worker sends back.
type pipeComm struct {
	recordingComm
	in chan *types.EventMessage
}

func (c *pipeComm) ReceiveEvents() <-chan *types.EventMessage { return c.in }

func (c *pipeComm) sent(event string) []*types.EventMessage {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*types.EventMessage
	for _, e := range c.events {
		if e.Event == event {
			out = append(out, e)
		}
	}
	return out
}

type slowIn struct {
	Name string `json:"name"`
}
type slowOut struct {
	Done string `json:"done"`
}

// startWorker runs the real inbound loop and dispatcher over fns.
func startWorker(t *testing.T, fns ...basefunction.FunctionInterface) *pipeComm {
	t.Helper()
	comm := &pipeComm{in: make(chan *types.EventMessage, 16)}
	gs := &state.GlobalState{
		ServerName:               "w",
		WorkflowComm:             comm,
		Functions:                maps.NewSafeFunctionMap[string, basefunction.FunctionInterface](),
		Dispatcher:               dispatcher.NewDispatcher(16),
		CapabilityCancelFuncs:    maps.NewSafeFunctionMap[string, context.CancelFunc](),
		CancelledCapabilityCalls: maps.NewSafeFunctionMap[string, struct{}](),
		RunCancelFuncs:           maps.NewSafeFunctionMap[string, context.CancelFunc](),
		CancelledRuns:            maps.NewSafeFunctionMap[string, time.Time](),
	}
	for _, fn := range fns {
		gs.Functions.Store(types.FunctionKey("w", fn.GetName(), fn.GetVersion()), fn)
	}
	gs.Dispatcher.Start(4)
	go handlers.HandleIncomingWorkflow(gs)
	t.Cleanup(func() { close(comm.in) })
	return comm
}

func functionRequest(fn, run, corr string) *types.EventMessage {
	payload := []byte(`{"name":"x"}`)
	return &types.EventMessage{
		Event: types.EventFunctionRequest, Server: "w", Function: fn, Version: "1.0.0",
		Workflow: "wf", Run: run, Node: "n", CorrelationID: corr, Payload: &payload,
	}
}

func cancelRun(run string) *types.EventMessage {
	return &types.EventMessage{Event: types.EventCancelRun, Workflow: "wf", Run: run}
}

func waitFor(t *testing.T, ch <-chan string, what string) string {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		return ""
	}
}

// A context-aware function blocked on its context returns when cancel_run for
// its run arrives, and the worker sends nothing back for it. A function of
// another run keeps running and still answers.
func TestCancelRunStopsOnlyThatRunsFunctions(t *testing.T) {
	started := make(chan string, 4)
	stopped := make(chan string, 4)
	release := make(chan struct{})
	fn := NewSimpleFunction[slowIn, slowOut]("slow", "1.0.0", "").
		WithContextHandler(func(ctx context.Context, in slowIn) (slowOut, error) {
			started <- "started"
			select {
			case <-ctx.Done():
				stopped <- "stopped"
				return slowOut{}, ctx.Err()
			case <-release:
				return slowOut{Done: "yes"}, nil
			}
		}).Build(nil)
	comm := startWorker(t, fn)

	comm.in <- functionRequest("slow", "run-a", "c1")
	waitFor(t, started, "run-a call to start")
	comm.in <- functionRequest("slow", "run-b", "c2")
	waitFor(t, started, "run-b call to start")

	comm.in <- cancelRun("run-a")
	waitFor(t, stopped, "run-a call to see its context cancelled")

	select {
	case <-stopped:
		t.Fatal("cancel_run for run-a cancelled run-b's call")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)

	deadline := time.Now().Add(2 * time.Second)
	for len(comm.sent(types.EventFunctionResponse)) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	resp := comm.sent(types.EventFunctionResponse)
	if len(resp) != 1 || resp[0].Run != "run-b" {
		t.Fatalf("want exactly run-b's response, got %+v", resp)
	}
	if errs := comm.sent(types.EventError); len(errs) != 0 {
		t.Fatalf("a cancelled call must send nothing, got error %q", errs[0].Text)
	}
}

// A function request that surfaces after its run was stopped — it sat in the
// worker-pool queue while cancel_run dispatched direct — is not executed.
func TestCancelRunDropsLaterRequestsOfTheRun(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	fn := NewSimpleFunction[slowIn, slowOut]("count", "1.0.0", "").
		WithHandler(func(in slowIn) (slowOut, error) {
			mu.Lock()
			calls++
			mu.Unlock()
			return slowOut{Done: "yes"}, nil
		}).Build(nil)
	comm := startWorker(t, fn)

	comm.in <- cancelRun("run-a")
	comm.in <- functionRequest("count", "run-a", "c1")
	comm.in <- functionRequest("count", "run-b", "c2")

	deadline := time.Now().Add(2 * time.Second)
	for len(comm.sent(types.EventFunctionResponse)) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Fatalf("want only run-b's call to run, got %d calls", calls)
	}
	if resp := comm.sent(types.EventFunctionResponse); len(resp) != 1 || resp[0].Run != "run-b" {
		t.Fatalf("want exactly run-b's response, got %+v", resp)
	}
}

// A handler without a context cannot be stopped, but once its run is stopped
// its result is dropped rather than sent.
func TestCancelRunDropsResultOfHandlerWithoutContext(t *testing.T) {
	started := make(chan string, 1)
	release := make(chan struct{})
	finished := make(chan string, 1)
	fn := NewSimpleFunction[slowIn, slowOut]("plain", "1.0.0", "").
		WithHandler(func(in slowIn) (slowOut, error) {
			started <- "started"
			<-release
			finished <- "finished"
			return slowOut{Done: "yes"}, nil
		}).Build(nil)
	comm := startWorker(t, fn)

	comm.in <- functionRequest("plain", "run-a", "c1")
	waitFor(t, started, "call to start")
	comm.in <- cancelRun("run-a")
	time.Sleep(20 * time.Millisecond)
	close(release)
	waitFor(t, finished, "handler to finish")
	time.Sleep(50 * time.Millisecond)

	if resp := comm.sent(types.EventFunctionResponse); len(resp) != 0 {
		t.Fatalf("result of a stopped run was sent: %+v", resp)
	}
}
