# Dibbla SDK for Go

A Go SDK for building workflow functions with gRPC communication and automatic TLS support.

## Architecture

This project follows Go project layout conventions with clear separation of concerns:

- **Root Package** (`sdk`): Public Go library for building workflow functions - contains the high-level API for users
- **Internal** (`/internal`): Private implementation details - core types, communication, state management, and function infrastructure
- **Worker Example** (`/cmd/worker`): Runnable server executable demonstrating SDK usage

## Quick Start

### Prerequisites

- Go 1.23.1 or later
- Access to a gRPC workflow server

### Installation

```bash
# In your Go project
go get github.com/dibbla-agents/sdk-go@latest
```

### Example Usage

Create a simple worker with custom functions:

```go
package main

import (
    "fmt"
    "log"

    "github.com/dibbla-agents/sdk-go"
)

type GreetingInput struct {
    Name string `json:"name"`
}

type GreetingOutput struct {
    Message string `json:"message"`
}

func main() {
    // Create server with minimal configuration (on the Dibbla platform it
    // connects to the install it is deployed on; elsewhere it defaults to
    // grpc.dibbla.com:443 with TLS enabled)
    server, err := sdk.New(
        sdk.WithServerName("my-custom-worker"),
        sdk.WithServerApiToken("your-api-token"),
    )
    if err != nil {
        log.Fatal("Failed to create server:", err)
    }

    // Register a simple function
    greetingFn := sdk.NewSimpleFunction[GreetingInput, GreetingOutput](
        "greeting", "1.0.0", "Generate a greeting message",
    ).WithHandler(func(input GreetingInput) (GreetingOutput, error) {
        return GreetingOutput{
            Message: fmt.Sprintf("Hello, %s!", input.Name),
        }, nil
    }).WithTags("utility", "greeting")

    server.RegisterFunction(greetingFn)

    // Start server (blocks forever)
    log.Println("Starting worker...")
    if err := server.Start(); err != nil {
        log.Fatal("Server failed:", err)
    }
}
```

## Configuration

### Environment Variables

| Variable              | Default              | Description                                    |
| --------------------- | -------------------- | ---------------------------------------------- |
| `SERVER_NAME`         | `codex-go-worker`    | Unique identifier for this worker              |
| `SERVER_DESCRIPTION`  | _(empty)_            | What the whole Connector is for, shown in the assistant; see [Describing the Connector](#describing-the-connector) |
| `GRPC_SERVER_ADDRESS` | _(the platform's, else `grpc.dibbla.com:443`)_ | Address of the workflow server (the proxy gRPC endpoint). Not needed on the Dibbla platform — set it only to reach a different server on purpose (local development: `localhost:50051`) |
| `SERVER_API_TOKEN`    | _(empty)_            | Your Dibbla API token (`ak_…`, created in the console) — only needed for local development |
| `DIBBLA_IDENTITY_TOKEN_FILE` | _(platform-set)_ | Path to the workload-identity token; the Dibbla platform injects this automatically |
| `SERVER_ORG_ID`       | _(empty)_            | Optional: pin registration to a specific org (multi-org token owners) |
| `GRPC_USE_TLS`        | _(auto-detect)_      | Enable/disable TLS (`true`, `false`, or empty) |
| `DIBBLA_GRPC_SERVER_ADDRESS` | _(platform-set)_ | The gRPC address of the install the worker is deployed on. Set by the Dibbla platform; you don't set this. Used when `GRPC_SERVER_ADDRESS` is unset |
| `DIBBLA_GRPC_USE_TLS` | _(platform-set)_ | Whether that address uses TLS (`true`/`false`). Set by the Dibbla platform; you don't set this. Applies only to `DIBBLA_GRPC_SERVER_ADDRESS` |

#### Which server the worker connects to

**Deployed on the Dibbla platform: no address needed.** The platform tells
every deployment where its own workflow server is
(`DIBBLA_GRPC_SERVER_ADDRESS`, `DIBBLA_GRPC_USE_TLS`), so a worker deployed on
a self-hosted Dibbla install connects to that install — not to
`grpc.dibbla.com` — with zero configuration. Leave `GRPC_SERVER_ADDRESS`
unset there: it wins over the platform's address, so setting it points the
worker somewhere else.

**Set `GRPC_SERVER_ADDRESS` only to reach a different server on purpose** —
for local development, `localhost:50051`.

The SDK uses the first of these that is set (blank counts as unset):

1. `sdk.WithGrpcServerAddress(...)` in code
2. `GRPC_SERVER_ADDRESS`
3. `DIBBLA_GRPC_SERVER_ADDRESS` (set by the platform)
4. `grpc.dibbla.com:443`

#### Authentication & org scoping

**Deployed on the Dibbla platform: no token needed.** The platform mints a
workload identity for every deployment (a projected, auto-rotating
Kubernetes token) and the SDK picks it up automatically — your worker
authenticates as its tenant + deployment with zero configuration, and there
is no credential to provision, rotate, or leak.

**Local development:** set `SERVER_API_TOKEN` to a personal API token
(`ak_…`) generated in the Dibbla console. An explicit API token always wins
over the workload identity, so you can also use one in-cluster to override.
The connection is authenticated centrally by the proxy against the
auth-service — the same flow as the rest of the platform — and the functions
your tool server registers are scoped to your organization.

If your token's account belongs to multiple organizations, set `SERVER_ORG_ID`
(or `sdk.WithOrgID("org_…")`) to choose which one this tool server registers
under; otherwise the token's default organization is used.

### TLS Configuration

The SDK defaults to `grpc.dibbla.com:443` with TLS enabled. It automatically detects when to use TLS based on the server address:

- **Production addresses** (default: `grpc.dibbla.com:443`): TLS enabled with system certificates
- **Localhost addresses** (`localhost:`, `127.0.0.1:`, `[::1]:`): No TLS (for local development)

The first of these decides:

1. `sdk.WithGrpcTLS(...)` in code
2. `GRPC_USE_TLS`
3. `DIBBLA_GRPC_USE_TLS` (set by the platform) — only while the address is
   the platform's `DIBBLA_GRPC_SERVER_ADDRESS`. It describes that address, so
   it never applies to one you chose with `GRPC_SERVER_ADDRESS` or
   `WithGrpcServerAddress`
4. auto-detection, as above

#### Explicit TLS Control

You can override the auto-detection:

```go
// Minimal configuration - uses grpc.dibbla.com:443 with TLS (recommended)
server, _ := sdk.New(
    sdk.WithServerName("my-worker"),
    sdk.WithServerApiToken("your-token"),
)

// Local development - uses localhost without TLS
server, _ := sdk.New(
    sdk.WithServerName("my-worker"),
    sdk.WithGrpcServerAddress("localhost:50051"),
)

// Force TLS on for localhost (advanced)
server, _ := sdk.New(
    sdk.WithServerName("my-worker"),
    sdk.WithGrpcServerAddress("localhost:9090"),
    sdk.WithGrpcTLS(true),
)
```

#### Environment Variable Override

```bash
# Force TLS on (overrides auto-detection)
export GRPC_USE_TLS=true

# Force TLS off
export GRPC_USE_TLS=false

# Let SDK auto-detect (default)
# Don't set GRPC_USE_TLS or leave it empty
```

### Docker Usage

```bash
# Build Docker image
docker build -t my-worker .

# Run with minimal configuration (uses grpc.dibbla.com:443 by default)
docker run -e SERVER_NAME=my-worker \
           -e SERVER_API_TOKEN=your-token \
           my-worker

# Or with custom server address
docker run -e SERVER_NAME=my-worker \
           -e GRPC_SERVER_ADDRESS=custom.example.com:443 \
           -e SERVER_API_TOKEN=your-token \
           my-worker
```

## Development

### Project Structure

```
sdk-go/
├── sdk.go, config.go, function.go  # Public API (package sdk)
├── go.mod                          # Single module for entire project
├── jobs/                           # Jobs subpackage for long-running tasks
│   ├── types.go                    # JobHandler interface, JobParameter, JobEventMeta
│   ├── context.go                  # JobContext + type-safe arg helpers
│   ├── logger.go                   # Logger for job events via gRPC
│   ├── registry.go                 # Internal job handler registry
│   ├── progress.go                 # Terminal progress bar
│   └── helpers.go                  # Utility functions
├── internal/                       # Private implementation
│   ├── communication/              # gRPC communication with TLS
│   ├── state/                      # Global state management
│   ├── handlers/                   # Event handlers
│   ├── basefunction/               # Function infrastructure
│   └── ...                         # Other internal packages
└── cmd/worker/                     # Example application
    └── main.go                     # Demonstration server
```

### Creating Custom Functions

The SDK provides two types of functions:

#### Simple Functions

For basic input → output transformations:

```go
fn := sdk.NewSimpleFunction[Input, Output](name, version, description)
    .WithHandler(func(input Input) (Output, error) {
        // Your logic here
        return output, nil
    })
    .WithTags("tag1", "tag2")
```

#### Advanced Functions

For functions needing access to workflow context:

```go
import (
    "github.com/dibbla-agents/sdk-go"
    "github.com/dibbla-agents/sdk-go/internal/types"
    "github.com/dibbla-agents/sdk-go/internal/state"
)

fn := sdk.NewFunction[Input, Output](name, version, description)
    .WithHandler(func(input Input, event *types.EventMessage, gs *state.GlobalState) (Output, error) {
        // Access workflow info: event.Workflow, event.Node, etc.
        // Use RPC client: gs.RpcClient
        // Use caching: gs.GrpcCache
        return output, nil
    })
    .WithCacheTTL(5 * time.Minute)
```

### What a Function Does (annotations)

A function can declare what a call does. When the function is served through
Connector MCP, assistants such as Claude Code and Codex use this to decide
whether to ask before running it. A read-only function is marked as one, and
a client that uses the marking can run it without asking; whether a client
asks at all is its own setting (Claude Code, for example, runs marked reads
without asking in plan mode, and asks for every tool in its default mode).

```go
// Reads only, and only the organization's own data.
lookup := sdk.NewSimpleFunction[LookupIn, LookupOut]("lookup", "1.0.0", "Look up a customer").
    WithReadOnly(true).
    WithOrgOnly(true).
    WithHandler(lookupHandler)

// Writes, but the same inputs twice give the same result, and nothing is lost.
upsert := sdk.NewSimpleFunction[UpsertIn, UpsertOut]("upsert", "1.0.0", "Save a customer").
    WithIdempotent(true).
    WithDestructive(false).
    WithOrgOnly(true).
    WithHandler(upsertHandler)

// Deletes.
purge := sdk.NewSimpleFunction[PurgeIn, PurgeOut]("purge", "1.0.0", "Delete a customer").
    WithDestructive(true).
    WithHandler(purgeHandler)
```

| Setter | Declares | When not declared |
|---|---|---|
| `WithReadOnly(true)` | The function changes nothing. Destructive and idempotent are then ignored. | Not read-only |
| `WithDestructive(bool)` | Whether it may delete or overwrite existing data. Declare `false` for a function that only adds or saves. | Destructive |
| `WithIdempotent(bool)` | Whether calling it again with the same inputs has no further effect. | Not idempotent |
| `WithOrgOnly(bool)` | Whether it reaches only your organization's own data, and nothing outside it (no third-party service, no internet). | Reaches outside |
| `WithConfirm(bool)` | Whether the person must say yes before each call, even when it is not destructive (DIB-3294). | Only destructive calls ask |

Only what you declare is sent. A function that declares nothing, including
every function built with an SDK version before these setters, is treated as
destructive, not idempotent and reaching outside the organization, which is
how every tool was marked before. The same declarations exist in
`@dibbla/sdk-ts`. A declaration is a promise about your code: declare a
function read-only only if it really changes nothing.

#### Asking the person first (decision card)

In Connector MCP a call that is destructive, or whose function declares
nothing, is not run straight away: the assistant first shows the person a
decision card with the function's name, a short summary of the arguments and
the choices Run and Cancel, and the function runs only after Run. A
function that is not destructive but should still never run unasked, such as
sending a message or spending money, declares `WithConfirm(true)`:

```go
send := sdk.NewSimpleFunction[SendIn, SendOut]("send_invoice", "1.0.0", "Send an invoice to a customer").
    WithDestructive(false).
    WithConfirm(true).
    WithHandler(sendHandler)
```

A read-only function never gets a card, and neither does one that declares
`WithDestructive(false)` without `WithConfirm(true)`. An assistant without
cards gets the choice as text and must call again with a one-time token,
so the function still only runs after the person said yes.

### Describing the Connector

Give the worker a sentence or two about what the whole Connector is for, and
for whom (DIB-3292):

```go
server, err := sdk.New(
	sdk.WithServerName("acme-crm"),
	sdk.WithServerDescription("Customers and support tickets for the Acme sales team."),
)
```

or `SERVER_DESCRIPTION` in the environment (the option wins). Dibbla shows it
as the Connector's description, for example to an assistant connected to the
Connector's MCP address, next to the name and the app icon. Write it for a
person choosing a Connector, not as instructions to a model: the assistant is
told it is the Connector owner's text. At most 1000 characters are kept.
Without one, Dibbla uses the sentences every function's description opens
with, if they share any.

### Who Is Calling (`Caller`)

A function built with `WithContextHandler` can ask who the platform says is
calling: `sdk.CallerFromContext(ctx)`. The values come from the invocation's
metadata, set by the platform from a validated principal and never from the
function's inputs, so a caller cannot claim an identity it does not hold.

| `Caller.Identity` | Meaning | Check |
|---|---|---|
| `user-authenticated` | A signed-in person called the function directly (platform MCP, API or CLI). | `IsUser()` |
| `workflow-run-user` | The call was made within a workflow run a person triggered. `UserID`/`Email`/`Name` describe that person; `RunID`, `Workflow` and `Trigger` the run. | `IsWorkflowRunForUser()` |
| `api-key` | A machine credential called directly; no person. | — |
| `app` | An app deployed on Dibbla called as itself, directly or within a run it started (temporary, see below). `Name` is the app's alias; no `UserID`/`Email`. | `Identity == "app" && Name == "<alias>"` |
| *(none — `ok` is false)* | No identity asserted, e.g. a run no person triggered. | — |

`IsUser()` is true only for a person calling directly; a workflow run is not
one. Whether to act for the person behind a run is the function's own
decision — reading on their behalf may be fine where writing is not — so check
`IsWorkflowRunForUser()` explicitly rather than treating any populated
`Caller` as a user.

#### Calls from an app (temporary)

> **Temporary.** Apps calling as themselves are switched on per organization
> by Dibbla (`APP_PRINCIPAL_ORGS`) until service accounts replace it. Do not
> build on it unless your organization has been switched on.

An app deployed on Dibbla can call a function, or start a workflow whose
steps call one, with its pod's identity token instead of a person's API key.
The function then sees:

| Field | Value |
|---|---|
| `Identity` | `"app"` (no constant in this version; compare the string) |
| `Name` | the app's alias, e.g. `haja-slack-dev` |
| `OrgID` | the organization |
| `OrgRole` | `viewer` |
| `UserID`, `Email` | empty |
| `RunID`, `Workflow` | set when the call is made within the app's run |
| `Trigger` | `"app"` within the app's run |
| `IsUser()`, `IsWorkflowRunForUser()` | `false` |

**Its own Connector skips the role.** An app is let in to the Connector it
publishes itself (`mcp:` in its `dibbla.yaml`) whatever a function's
`min_role` is and whatever the Connector's access list says — the app runs
that code already. Called directly, the function must still be exposed and
enabled by an admin; within a run the app started, no exposure is needed (as
for every run). So expose a function for `admin` only: viewers cannot reach
it, and its own app still can. Other apps' Connectors stay closed to it.

**Accepting calls from one app only.** Only the platform sets `Identity` and
`Name`, so this check can be trusted:

```go
caller, ok := sdk.CallerFromContext(ctx)
if !ok || caller.Identity != "app" || caller.Name != "haja-slack-dev" {
    return Output{}, fmt.Errorf("only the haja-slack-dev app may call this")
}
```

Check the alias, not just `Identity`: any app in the organization that can
reach the function carries `Identity "app"`.

**Why not `X-On-Behalf-Of`.** The app may send `X-On-Behalf-Of` to say whom
it acts for (a Slack user id, say). The platform does not verify that value —
anyone, a person's API key included, can send the header — so it is an audit
tag shown in the invocation log and on the run, never part of `Caller`. Do
not use it to decide who may call a function; use `Identity` and `Name`.

### Stopping a Workflow Run

When a workflow run is stopped (Stop in the console, the API, or the run
failing), the platform tells every worker. The SDK then:

- cancels the `ctx` of every call of that run that is still running, for
  functions built with `WithContextHandler`;
- skips calls of that run that were queued but had not started;
- sends no result or error for any call of that run, because the run no
  longer reads them.

Go cannot stop a function from outside. The handler stops only if it uses
`ctx`: pass it to anything that takes a `context.Context`, and return
`ctx.Err()` when a wait or loop sees it is done. Anything the handler already
wrote or sent stays done.

```go
fn := sdk.NewSimpleFunction[Input, Output]("fetch", "1.0.0", "").
    WithContextHandler(func(ctx context.Context, in Input) (Output, error) {
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, in.URL, nil)
        if err != nil {
            return Output{}, err
        }
        resp, err := http.DefaultClient.Do(req) // returns when the run is stopped
        if err != nil {
            return Output{}, err
        }
        defer resp.Body.Close()
        // ...
    })
```

Functions set with `WithHandler` (simple or advanced) get no context. They
always run to completion after a stop, and their result is discarded. Workers
on SDK versions before this one ignore the stop.

### Long-Running Jobs

For long-running background tasks that need progress reporting and task tracking, use the Jobs subpackage. Jobs run asynchronously and can report progress, log messages, and track individual tasks.

#### Registering Jobs

Jobs are registered directly on the SDK server. There is no separate `JobHost` — `server.RegisterJob` is the only entry point, and `server.Start()` advertises every registered job in the workflow registration broadcast.

```go
import (
    "log"
    "os"

    "github.com/dibbla-agents/sdk-go"
)

func main() {
    server, err := sdk.New(
        sdk.WithServerName("my-worker"),
        sdk.WithServerApiToken(os.Getenv("SERVER_API_TOKEN")),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Register functions and jobs in any order, before Start().
    server.RegisterFunction(myFunctionBuilder)
    server.RegisterJob(&DataProcessingJob{})

    // Start handles connection, registration, and dispatch. Blocks forever.
    if err := server.Start(); err != nil {
        log.Fatal(err)
    }
}
```

#### Implementing a Job Handler

Jobs implement the `JobHandler` interface:

```go
import "github.com/dibbla-agents/sdk-go/jobs"

type DataProcessingJob struct{}

func (j *DataProcessingJob) GetJobID() string   { return "data_processing" }
func (j *DataProcessingJob) GetJobName() string { return "Data Processing Job" }

func (j *DataProcessingJob) GetParameters() []jobs.JobParameter {
    return []jobs.JobParameter{
        {Name: "source", Type: "string", Required: true, Format: jobs.FormatURL,
            Description: "Where to read records from"},
        {Name: "batch_size", Type: "integer", Required: false, Default: 100,
            Min: jobs.Bound(1), Max: jobs.Bound(10000)},
        {Name: "mode", Type: "string", Options: []interface{}{"full", "incremental"}},
    }
}

func (j *DataProcessingJob) Execute(ctx *jobs.JobContext) error {
    source := ctx.GetStringArg("source", "default")
    batchSize := ctx.GetIntArg("batch_size", 100)

    ctx.Logger.Info(fmt.Sprintf("Starting data processing from %s (batch: %d)", source, batchSize))

    // Task 1: Fetch data
    ctx.Logger.TaskStarted("fetch_data")
    // ... fetch logic
    ctx.Logger.TaskCompleted()

    // Task 2: Process with progress reporting
    ctx.Logger.TaskStarted("process_data")
    total := 150
    for i := 0; i < total; i++ {
        ctx.Logger.Progress(i+1, total, "Processing records")
        // ... processing logic
    }
    ctx.Logger.CompleteProgress()
    ctx.Logger.TaskCompleted()

    ctx.Logger.Info("Data processing completed successfully")
    return nil
}
```

Besides name, type, required and default, a parameter can declare
`Description`, `Options` (the only allowed values), `Format` (`FormatDate`,
`FormatDateTime`, `FormatURL`, `FormatEmail`, `FormatList`, `FormatJSON`) and
`Min`/`Max` for numbers. The console's New pipeline form renders the matching
input and refuses a wrong value before the pipeline is saved; the workflow
server checks the same rules on save. All of them are optional, and an older
workflow server ignores them.

#### The database a job writes to

A job says which of the organization's managed databases it writes to by
implementing `jobs.DatabaseWriter`:

```go
func (j *DataProcessingJob) WritesToDatabase() string { return "community_feedback" }
```

The name is sent with the job's registration. The console's Pipelines list,
detail page and run panel then show **Writes to** — the database and the app
that owns it — for every pipeline that runs the job, so the next developer
sees where the data goes without asking. It describes the job's code; the job
still connects the way it already does. A job without it shows "—", and an
older workflow server ignores it.

#### Job Context

The `JobContext` provides:

- `RunID`, `JobID`, `JobName` - Identifiers for the current job execution
- `Args` - Arguments passed when the job was triggered
- `Logger` - Logger for sending events via gRPC
- Helper methods: `GetStringArg()`, `GetIntArg()`, `GetBoolArg()`, `GetFloat64Arg()`
- The stop signal: `JobContext` is a `context.Context` (`Done()`, `Err()`, plus `Context()` and `IsCancelled()`)

#### Stopping a Run (Cancel)

A run can be stopped from the console (Stop on a running run) or the API
(`POST /api/pipelines/:id/runs/:run_id/cancel`). The workflow server marks the
run `cancelling` and sends the worker a `job_cancel` event; the SDK then
cancels the job's `JobContext`. When `Execute` returns, the SDK reports
`job_cancelled` and the run ends as `cancelled` (not `failed`). The next
scheduled run starts as usual.

A job stops within seconds if it listens to the signal. Pass `ctx` to anything
that takes a `context.Context`, wrap waits in a `select`, and check between
units of work — before the next write:

```go
func (j *SyncJob) Execute(ctx *jobs.JobContext) error {
    rows, err := fetch(ctx)            // ctx is a context.Context
    if err != nil {
        return err
    }
    for i, row := range rows {
        if ctx.IsCancelled() {         // stop before writing the next row
            ctx.Logger.Warn(fmt.Sprintf("Stopped after %d of %d rows", i, len(rows)))
            return ctx.Err()
        }
        if err := db.ExecContext(ctx, insertSQL, row.Values()...); err != nil {
            return err
        }
    }
    return nil
}

// Waits: return early on a stop.
select {
case <-ctx.Done():
    return ctx.Err()
case <-time.After(5 * time.Second):
}
```

`context.Cause(ctx.Context())` is `jobs.ErrRunCancelled` when the stop came
from a person. See `jobs/examples/simple_job.go` for a complete job.

The change is backwards compatible: jobs written before it compile and run
unchanged. A job that never looks at `ctx` runs to the end; because a stop was
asked for, the run is still recorded as `cancelled`. An older SDK ignores
`job_cancel`, so its run finishes as completed or failed.

#### Logger Methods

The job logger sends events via gRPC and outputs to console:

```go
ctx.Logger.Info("message")           // Info log
ctx.Logger.Warn("message")           // Warning log
ctx.Logger.Error("message")          // Error log

ctx.Logger.TaskStarted("task_name")  // Start a task
ctx.Logger.TaskCompleted()           // Complete current task
ctx.Logger.TaskFailed(err)           // Fail current task
ctx.Logger.TaskSkipped("reason")     // Skip current task

ctx.Logger.Progress(50, 100, "msg")  // Progress with total
ctx.Logger.CompleteProgress()        // Finish progress bar
```

### Capability Providers

Capability providers let a worker replace a platform-built-in behavior for agent
nodes that bind it — by capability "seat". A provider is registered alongside
functions and announced automatically on startup and reconnect; a workflow binds
it on an agent node via `capability_providers: {<seat>: "<provider-name>"}` in
slim YAML. Registering providers is fully additive: workers that register none
behave exactly as before.

#### tool_search — custom tool selection

Replaces the built-in candidate selection for the agent's `tool_search` tool.
The platform owns sourcing (you always select from the offered stubs, never add
tools); the provider owns ranking/selection:

```go
server.RegisterCapabilityProvider(sdk.ToolSearchProvider{
    Name:        "my-search",
    Description: "Ranks tools by my own scoring.",
    Version:     "1.0.0",
    Select: func(query string, stubs []sdk.ProviderStub, topN int) ([]string, error) {
        // stubs carry Name + Description; return up to topN names from the
        // offered set, in order. Unknown names are dropped engine-side.
        return rank(query, stubs, topN), nil
    },
    // WantsCatalogSync: true  // ask for a catalog pre-push (e.g. to pre-index)
})
```

A provider registered with a nil `Select` still appears for binding and answers
calls with an explicit "not supported" error. See `cmd/worker/examples/tool_search_provider.go`
for a runnable example, and the doc comments on `ToolSearchProvider` for the full
contract.

#### memory — custom history policy

Replaces the built-in conversation replay for agent nodes with
`history_policy: custom`. The platform keeps blob custody; your transform picks
what gets injected into the model's context, under an enforced token budget:

```go
server.RegisterCapabilityProvider(sdk.MemoryProvider{
    Name:               "my-memory",
    Version:            "1.0.0",
    MaxHistoryFraction: 0.5, // optional share of the context window (clamped)
    Transform: func(ctx context.Context, currentMessage string, turns []sdk.Turn, tokenBudget int, meta sdk.ThreadMeta) ([]sdk.Turn, error) {
        // turns = the thread's stored history (v2 Turn/Part shapes).
        // Return the turns to inject, in order, under tokenBudget.
        // currentMessage is for query-conditioned retrieval only — the engine
        // appends the real user message itself.
        // ctx is cancelled when the engine abandons the call (its ~15 s
        // per-call budget expired, or the run was terminated) — stop work
        // and abort writes once it fires; no one reads your return value.
        return selectRelevant(ctx, currentMessage, turns, tokenBudget), nil
    },
})
```

`meta` (`sdk.ThreadMeta`) tells you whose memory this is. Two trust tiers:

- **Engine-asserted** — `OrgID`, `UserID`, `RunID`, `WorkflowID`, `NodeID`.
  workflow-server overwrites these at relay time with values it resolved
  itself, so they cannot be spoofed by any caller. Partition your store on
  them (e.g. `<org_id>/<user_id>`). `UserID` is a `*string` and is `nil` on
  runs with no authenticated user (api-key runs) — always nil-check.
- **Caller-supplied / informational** — `ThreadID` and `TurnCount` come from
  the caller unauthenticated (never use `ThreadID` as a tenant or user
  boundary); `Model` is declared by the engine build site as calibration info.

All ids are opaque — the platform never puts names, emails, roles, or any
other profile data in `ThreadMeta`. Resolve `UserID` against your own org
directory if you need profile data, under your own data policies. Two don'ts:
don't echo `UserID` into the turns you return (it would enter the model's
context), and remember that persisting `UserID` makes your store hold
personal data (deletion requests must reach it). The fields are `omitempty`:
an older engine leaves them at zero values, so gate on `OrgID != ""` if you
must support both.

Returned turns must carry `user`/`assistant` roles with known part types;
exceeding the token ceiling (or an absolute byte cap) fails the node fail-fast —
there is no fallback policy. Provider calls run under a hard **~15 second
per-call budget**: a call that exceeds it fails the node, and the engine sends a
cancellation (`Transform`'s `ctx` fires) so a timed-out handler can abort any
side effects instead of committing a write the platform has already given up on. Note the data boundary: unlike tool_search, the
memory seat sends full conversation content (text, tool args/results, reasoning)
to the provider's server. Returned turns are injection-only for that run and are
never written back to the stored thread. See `cmd/worker/examples/memory_provider.go`
and the `MemoryProvider` doc comments for the full contract.

### Removal of `JobHost`

The `JobHost` abstraction has been removed. Jobs now register directly on the server via `server.RegisterJob(handler)`, and the server handles gRPC initialization, the trigger dispatcher, and job lifecycle events as part of `server.Start()`.

```go
// Old — no longer compiles
jobHost, _ := server.NewJobHost("my-job-host")
jobHost.RegisterJob(&MyJob{})
jobHost.Start()

// Current
server.RegisterJob(&MyJob{})
server.Start()
```

If you have code calling `server.NewJobHost(...)` or `jobs.NewJobHost(...)`, replace it with `server.RegisterJob(...)` calls and remove the separate `Start()` on the host — the SDK server now drives everything.

### Migrating from FatsharkStudiosAB/codex

If you're migrating from `github.com/FatsharkStudiosAB/codex/workflows/workers/go/sdk`:

### Import Path Changes

```go
// Old import
import sdk "github.com/FatsharkStudiosAB/codex/workflows/workers/go/sdk"

// New import - clean and simple!
import "github.com/dibbla-agents/sdk-go"
```

### API Changes

```go
// Old (from FatsharkStudiosAB/codex)
import sdk "github.com/FatsharkStudiosAB/codex/workflows/workers/go/sdk"
server := sdk.New()

// New (dibbla-agents/sdk-go)
import "github.com/dibbla-agents/sdk-go"
server := sdk.New()  // package name is still "sdk"
```

### Steps to Migrate

1. Update your imports:
   ```bash
   # Update go.mod
   go get github.com/dibbla-agents/sdk-go@latest
   go mod tidy
   ```

2. Update your code:
   - Change imports from old path to `github.com/dibbla-agents/sdk-go`
   - The package name remains `sdk`, so `sdk.New()` stays the same
   - All other APIs remain the same!

3. (Optional) Enable TLS if connecting to production:
   ```bash
   export GRPC_USE_TLS=true
   ```

## Features

### Automatic TLS Support

- Smart auto-detection based on server address
- System certificate validation for production
- Easy override for testing scenarios
- Cloudflare-compatible TLS termination

### Type-Safe Functions

- Generic function builders with full type safety
- Compile-time type checking for inputs and outputs
- Automatic JSON schema generation

### Built-in Caching

- Per-function cache TTL configuration
- Automatic cache key generation
- gRPC-based distributed cache

### Long-Running Jobs

- Direct job registration on the SDK server (`server.RegisterJob`) for background task execution via gRPC
- Progress reporting with terminal progress bar
- Task tracking (started, completed, failed, skipped)
- Structured logging sent as gRPC events
- Full integration with existing SDK infrastructure

### OAuth Access Tokens

The SDK provides built-in support for requesting OAuth access tokens on behalf of the user running the workflow. This allows your functions to call third-party APIs (Google, Microsoft, GitHub) using the user's connected accounts.

#### Supported Providers

- `oauth.ProviderGoogle` - Google APIs (Gmail, Calendar, Drive, etc.)
- `oauth.ProviderMicrosoft` - Microsoft APIs (Outlook, OneDrive, Teams, etc.)
- `oauth.ProviderGitHub` - GitHub API

#### Requesting an Access Token

```go
import (
    "context"
    "time"

    sdk "github.com/dibbla-agents/sdk-go"
    "github.com/dibbla-agents/sdk-go/internal/oauth"
    "github.com/dibbla-agents/sdk-go/internal/state"
    "github.com/dibbla-agents/sdk-go/internal/types"
)

func NewGoogleAPIFunction() sdk.FunctionBuilder {
    return sdk.NewFunction[MyInput, MyOutput](
        "call_google_api",
        "1.0.0",
        "Calls a Google API on behalf of the user",
    ).WithHandler(func(input MyInput, event *types.EventMessage, gs *state.GlobalState) (MyOutput, error) {
        // Get an access token for Google
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        token, err := gs.OAuth.GetAccessToken(ctx, oauth.ProviderGoogle, event.Run)
        if err != nil {
            return MyOutput{}, fmt.Errorf("failed to get Google token: %w", err)
        }

        // Use the token to call Google APIs
        // token.AccessToken - the bearer token
        // token.TokenType   - typically "Bearer"
        // token.ExpiresAt   - Unix timestamp when token expires

        return MyOutput{...}, nil
    })
}
```

#### Checking Connected Providers

You can check which OAuth providers the user has connected before attempting to request tokens:

```go
func NewCheckConnectionsFunction() sdk.FunctionBuilder {
    return sdk.NewFunction[EmptyInput, ProvidersOutput](
        "check_connections",
        "1.0.0",
        "Checks which OAuth providers the user has connected",
    ).WithHandler(func(input EmptyInput, event *types.EventMessage, gs *state.GlobalState) (ProvidersOutput, error) {
        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        providers, err := gs.OAuth.GetConnectedProviders(ctx, event.Run)
        if err != nil {
            return ProvidersOutput{}, err
        }

        // providers is a map[string]*oauth.ProviderStatus
        // Each status contains: Email, LastUsed, Scopes

        return ProvidersOutput{Providers: providers}, nil
    })
}
```

#### OAuth Error Handling

When a user hasn't connected a provider, the OAuth request will return an error. Handle this gracefully:

```go
token, err := gs.OAuth.GetAccessToken(ctx, oauth.ProviderGoogle, event.Run)
if err != nil {
    // Check if it's an OAuth-specific error
    if oauthErr, ok := err.(*oauth.OAuthError); ok {
        switch oauthErr.Code {
        case "not_connected":
            return Output{}, fmt.Errorf("Please connect your Google account first")
        case "token_expired":
            return Output{}, fmt.Errorf("Your Google connection needs to be refreshed")
        default:
            return Output{}, fmt.Errorf("OAuth error: %s", oauthErr.Message)
        }
    }
    return Output{}, err
}
```

### Robust Connection Management

- Automatic reconnection on failure
- Configurable health checks
- Connection state monitoring

## Troubleshooting

### Common Issues

**Import Resolution Errors**: Make sure you're using the correct module path:
```
github.com/dibbla-agents/sdk-go
```

**Connection Failures**: 
- By default, the SDK connects to `grpc.dibbla.com:443` with TLS enabled
- Deployed on the Dibbla platform, it connects to the install it is deployed on (`DIBBLA_GRPC_SERVER_ADDRESS`) — unless the deployment sets `GRPC_SERVER_ADDRESS`, which wins
- For local development, set `GRPC_SERVER_ADDRESS=localhost:50051`
- Verify your server address points to a running workflow server
- Check TLS configuration matches your server setup

**Authentication Errors**: 
- Ensure `SERVER_API_TOKEN` is set if the server requires authentication
- Check token is valid and not expired

**TLS Certificate Errors**:
- Ensure system CA certificates are up to date
- For self-signed certificates, you may need to disable TLS verification (not recommended for production)

### Debug Mode

Enable verbose logging:

```bash
export CODEX_DEBUG=true
./your-worker
```

## License

Part of the Dibbla project.
