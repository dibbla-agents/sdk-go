package sdk

import (
	"context"
	"fmt"
	"time"

	"github.com/dibbla-agents/sdk-go/internal/basefunction"
	"github.com/dibbla-agents/sdk-go/internal/state"
	"github.com/dibbla-agents/sdk-go/internal/types"
)

// FunctionBuilder defines the interface for building functions
type FunctionBuilder interface {
	Build(gs *state.GlobalState) basefunction.FunctionInterface
}

// Function provides a fluent interface for building functions with type safety
type Function[In any, Out any] struct {
	name        string
	version     string
	description string
	handler     func(In, *types.EventMessage, *state.GlobalState) (Out, error)
	tags        []string
	ttl         time.Duration
	annotations basefunction.Annotations
}

// NewFunction creates a new function builder with the specified name, version, and description
func NewFunction[In any, Out any](name, version, description string) *Function[In, Out] {
	return &Function[In, Out]{
		name:        name,
		version:     version,
		description: description,
		tags:        []string{},
		ttl:         0,
	}
}

// WithHandler sets the function handler
// The handler receives the typed input, event message, and global state
func (f *Function[In, Out]) WithHandler(handler func(In, *types.EventMessage, *state.GlobalState) (Out, error)) *Function[In, Out] {
	f.handler = handler
	return f
}

// WithTags adds tags to the function for categorization and filtering
func (f *Function[In, Out]) WithTags(tags ...string) *Function[In, Out] {
	f.tags = append(f.tags, tags...)
	return f
}

// WithCacheTTL sets the per-function cache TTL. A value of 0 disables caching.
func (f *Function[In, Out]) WithCacheTTL(ttl time.Duration) *Function[In, Out] {
	f.ttl = ttl
	return f
}

// Build creates the actual function implementation that satisfies basefunction.FunctionInterface
func (f *Function[In, Out]) Build(gs *state.GlobalState) basefunction.FunctionInterface {
	bf := basefunction.NewFunction(
		f.name,
		f.version,
		f.description,
		func(_ context.Context, inputs In, eventState *types.EventMessage) (Out, error) {
			// Call the user's handler with the global state for advanced use cases
			return f.handler(inputs, eventState, gs)
		},
		f.tags,
	)

	// Apply TTL if set (including 0 to explicitly disable caching)
	switch fn := any(bf).(type) {
	case interface{ SetCacheTTL(time.Duration) }:
		fn.SetCacheTTL(f.ttl)
	}
	bf.SetAnnotations(f.annotations)

	return bf
}

// SimpleFunction provides an even simpler interface for functions that don't need event state or global state
type SimpleFunction[In any, Out any] struct {
	name           string
	version        string
	description    string
	handler        func(In) (Out, error)
	contextHandler func(context.Context, In) (Out, error)
	tags           []string
	annotations    basefunction.Annotations
}

// NewSimpleFunction creates a function builder for simple input->output transformations
func NewSimpleFunction[In any, Out any](name, version, description string) *SimpleFunction[In, Out] {
	return &SimpleFunction[In, Out]{
		name:        name,
		version:     version,
		description: description,
		tags:        []string{},
	}
}

// WithHandler sets the simple function handler.
func (f *SimpleFunction[In, Out]) WithHandler(handler func(In) (Out, error)) *SimpleFunction[In, Out] {
	f.handler = handler
	f.contextHandler = nil
	return f
}

// WithContextHandler sets a handler that also receives a context carrying the
// verified caller, readable with CallerFromContext. Use it whenever the
// function authorizes per user, or needs to hand a context to the I/O it
// performs.
//
// It replaces any handler set by WithHandler — a function has one handler, and
// silently preferring one of two would make which code runs depend on call
// order.
//
// The context is cancelled when the workflow run this call belongs to is
// stopped (the engine's cancel_run). Pass it to the I/O the handler performs
// and return when it is done: Go cannot stop a goroutine from outside, so a
// handler that ignores ctx runs to completion — its result is then dropped.
// Handlers set with WithHandler get no context and always run to completion.
func (f *SimpleFunction[In, Out]) WithContextHandler(handler func(context.Context, In) (Out, error)) *SimpleFunction[In, Out] {
	f.contextHandler = handler
	f.handler = nil
	return f
}

// WithTags adds tags to the function
func (f *SimpleFunction[In, Out]) WithTags(tags ...string) *SimpleFunction[In, Out] {
	f.tags = append(f.tags, tags...)
	return f
}

// Build creates the actual function implementation
func (f *SimpleFunction[In, Out]) Build(gs *state.GlobalState) basefunction.FunctionInterface {
	bf := basefunction.NewFunction(
		f.name,
		f.version,
		f.description,
		func(ctx context.Context, inputs In, eventState *types.EventMessage) (Out, error) {
			switch {
			case f.contextHandler != nil:
				// The caller travels in the event's meta, outside the payload,
				// so a caller cannot forge it by shaping its inputs.
				return f.contextHandler(contextForEvent(ctx, eventState), inputs)
			case f.handler != nil:
				// Simple handler ignores event state and global state
				return f.handler(inputs)
			default:
				// Registering a function with no handler is a wiring mistake.
				// Answering with it beats a nil dereference that surfaces as a
				// worker panic with no function name attached.
				var zero Out
				return zero, fmt.Errorf("function %q (version %s) was registered without a handler", f.name, f.version)
			}
		},
		f.tags,
	)
	bf.SetAnnotations(f.annotations)
	return bf
}

// --- annotations (DIB-3290) ---------------------------------------------------
//
// A function can say what a call does. Connector MCP marks each tool with it,
// and a client that uses the marking can run a read without asking. Each setter declares one fact; what
// is not declared is not sent, and the platform assumes the cautious value:
// not read-only, destructive, not idempotent, reaching outside the
// organization. A function that declares nothing is treated exactly as
// before these setters existed.

func boolRef(v bool) *bool { return &v }

// WithReadOnly declares whether the function only reads. A read-only function
// is neither destructive nor has any effect to repeat.
func (f *Function[In, Out]) WithReadOnly(v bool) *Function[In, Out] {
	f.annotations.ReadOnly = boolRef(v)
	return f
}

// WithDestructive declares whether the function may delete or overwrite
// existing data. Declare false for a function that only adds. Ignored when
// the function is read-only.
func (f *Function[In, Out]) WithDestructive(v bool) *Function[In, Out] {
	f.annotations.Destructive = boolRef(v)
	return f
}

// WithIdempotent declares whether calling the function again with the same
// inputs has no further effect.
func (f *Function[In, Out]) WithIdempotent(v bool) *Function[In, Out] {
	f.annotations.Idempotent = boolRef(v)
	return f
}

// WithOrgOnly declares whether the function reaches only the organization's
// own data, and nothing outside it (no third-party service, no internet).
func (f *Function[In, Out]) WithOrgOnly(v bool) *Function[In, Out] {
	f.annotations.OrgOnly = boolRef(v)
	return f
}

// WithReadOnly: see Function.WithReadOnly.
func (f *SimpleFunction[In, Out]) WithReadOnly(v bool) *SimpleFunction[In, Out] {
	f.annotations.ReadOnly = boolRef(v)
	return f
}

// WithDestructive: see Function.WithDestructive.
func (f *SimpleFunction[In, Out]) WithDestructive(v bool) *SimpleFunction[In, Out] {
	f.annotations.Destructive = boolRef(v)
	return f
}

// WithIdempotent: see Function.WithIdempotent.
func (f *SimpleFunction[In, Out]) WithIdempotent(v bool) *SimpleFunction[In, Out] {
	f.annotations.Idempotent = boolRef(v)
	return f
}

// WithOrgOnly: see Function.WithOrgOnly.
func (f *SimpleFunction[In, Out]) WithOrgOnly(v bool) *SimpleFunction[In, Out] {
	f.annotations.OrgOnly = boolRef(v)
	return f
}

// WithConfirm declares that the person must say yes before each call runs
// (DIB-3294). Use it for a call that is not destructive but should still not
// happen unasked, such as sending a message or spending money. In Connector
// MCP the assistant then shows a decision card (Run or Cancel) before the
// call. A destructive function, and one that declares nothing, gets the card
// without it.
func (f *Function[In, Out]) WithConfirm(v bool) *Function[In, Out] {
	f.annotations.Confirm = boolRef(v)
	return f
}

// WithConfirm: see Function.WithConfirm.
func (f *SimpleFunction[In, Out]) WithConfirm(v bool) *SimpleFunction[In, Out] {
	f.annotations.Confirm = boolRef(v)
	return f
}
