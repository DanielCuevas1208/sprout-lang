# Sprout Roadmap

This roadmap records release evidence and bounded future work.

## Completed releases

### release-0.2 — complete

Outcome: The project runs programs on a bytecode virtual machine.

Deliverable: The compiler and VM share the parser and checker.

Acceptance: VM programs match interpreter behavior.

Verify: go test ./internal/vm

### release-0.3 — complete

Outcome: Programs can load modules and build projects.

Deliverable: File modules, imports, cycle checks, and bundles.

Acceptance: Module projects run on both engines.

Verify: go test ./internal/module ./internal/build

### release-0.4 — complete

Outcome: Programs can define structs, methods, and interfaces.

Deliverable: Runtime structs and static interface checks.

Acceptance: Struct examples run on both engines.

Verify: go test ./internal/interp ./internal/vm -run Struct

### release-0.5 — complete

Outcome: Programs can return results and match patterns.

Deliverable: Result values and match expressions.

Acceptance: Result examples agree across engines.

Verify: go test ./test -run Match

### release-0.6 — complete

Outcome: Programs can coordinate joinable tasks with channels.

Deliverable: Blocking channels, task handles, and await.

Acceptance: Channel examples finish on both engines.

Verify: go test ./test -run Concurrency

### release-0.7 — complete

Outcome: Programs can stop blocked tasks cooperatively.

Deliverable: Cancellation signals and cancellation-aware blocking calls.

Acceptance: Canceled tasks return deterministic errors.

Verify: go test ./test -run Cancellation

### release-0.8 — complete

Outcome: Programs can wait on several channels.

Deliverable: Deterministic channel selection.

Acceptance: Selection reports the chosen input index.

Verify: go test ./test -run Select

### release-0.9 — complete

Outcome: Programs can yield and sleep inside tasks.

Deliverable: Scheduler controls and cancellation checks.

Acceptance: Both controls reach child tasks.

Verify: go test ./test -run SchedulerControls

### release-0.10 — complete

Outcome: Embedders can choose a scheduler policy.

Deliverable: Fair and direct scheduler policies.

Acceptance: Both engines use one configured policy.

Verify: go test ./test -run Scheduler

### release-0.11 — complete

Outcome: Programs can bound task waits.

Deliverable: Optional await timeouts.

Acceptance: Timeouts do not cancel the waiting task.

Verify: go test ./test -run TimedAwait

### task-isolation — complete

Outcome: Spawned closures have explicit mutable-state rules.

Deliverable: A shared validator rejects captured lists, maps, and struct instances.

Policy: Scalar values, channels, and tasks remain shareable.

Acceptance:

- Accepted scalar and channel captures run on both engines.
- Captured lists, maps, and structs fail before task creation.
- Cancellation still wakes an accepted blocked task.
- Both engines return the same output and error text.

Verify:

- `go test ./internal/runtime -run TestValidateTaskCapture`
- `go test ./test -run TestEnginesAgreeOnTaskIsolation`
- `go run ./cmd/sprout run examples/isolation.spr`
- `go run ./cmd/sprout vm examples/isolation.spr`

## Current release

### scheduler-replay — complete

Outcome: Developers can reproduce one logical scheduler action sequence.

Deliverable: Record and replay `yield` and `sleep` actions without wall-clock timing.

Acceptance:

- A concurrency example replays from a recorded trace.
- Incompatible traces fail with a clear error.
- Interpreter and VM outputs match for replayed scenarios.

Verify:

- `go test ./internal/runtime -run 'SchedulerTrace|RecordingScheduler|ReplayScheduler'`
- `go test ./test -run TestEnginesAgreeOnSchedulerReplay`
- `go test ./test -run TestSchedulerTraceRejectsIncompatibleReplay`
- `go run ./cmd/sprout run -scheduler-trace record:trace.json examples/scheduler_replay.spr`
- `go run ./cmd/sprout run -scheduler-trace replay:trace.json examples/scheduler_replay.spr`

### channel-value-ownership — complete

Outcome: Channel messages have explicit mutable-value ownership.

Deliverable: Use rejection semantics for mutable channel payloads.

Policy: Scalars, channels, tasks, and results with allowed values remain shareable. Lists, maps, structs, and nested mutable values are rejected before delivery.

Acceptance:

- The policy covers lists, maps, and structs.
- Accepted and rejected messages have deterministic results.
- Interpreter and VM behavior matches.

Evidence:

- `TestValidateChannelValue` covers accepted values and nested mutable values.
- `TestBuiltinSendRejectsMutableValueBeforeBlocking` proves rejection precedes blocking.
- `TestEnginesAgreeOnChannelValueOwnership` covers interpreter and VM parity.
- `examples/channel_ownership.spr` has matching interpreter and VM output.

Verify:

- `go test ./internal/runtime -run 'TestValidateChannelValue|TestBuiltinSendRejectsMutableValueBeforeBlocking'`
- `go test ./test -run TestEnginesAgreeOnChannelValueOwnership`
- `go run ./cmd/sprout run examples/channel_ownership.spr`
- `go run ./cmd/sprout vm examples/channel_ownership.spr`

### select-trace-replay — complete

Outcome: Developers can replay channel selection order in one trace file.

Deliverable: Extend scheduler traces with select index decisions.

Acceptance:

- A fan-in example records select indices and replays them.
- Mismatched select traces fail before the program finishes.
- Interpreter and VM outputs match for replayed selection.

Evidence:

- `TestReplaySchedulerReplaysSelectIndex` and `TestReplaySchedulerDetectsSelectMismatch` cover trace validation.
- `TestEnginesAgreeOnSelectTraceReplay` covers interpreter and VM record and replay parity.
- `TestSelectTraceRecordAndReplay` covers the CLI record and replay path.
- `examples/select_trace_replay.spr` demonstrates fan-in when one channel is ready.

Verify:

- `go test ./internal/runtime -run 'Select|SchedulerTrace'`
- `go test ./test -run 'TestEnginesAgreeOnSelectTraceReplay|TestSelectTrace'`
- `go run ./cmd/sprout run -scheduler-trace record:trace.json examples/select_trace_replay.spr`
- `go run ./cmd/sprout vm -scheduler-trace replay:trace.json examples/select_trace_replay.spr`

### sprout-test-files — complete

Outcome: Projects can run `.spr` files that use `assert` as automated checks.

Deliverable: A `sprout test` command that runs files in a `tests/` directory.

Acceptance:

- A sample project runs passing and failing test files.
- Failures print the same diagnostics as `sprout run`.
- The command exits with a non-zero status on failure.

Evidence:

- `TestSproutTestCommand` covers pass, assert failure, and compile failure output.
- `examples/project/tests/` imports lib modules with `assert`.
- `sprout init` creates `tests/smoke.spr`.

Verify:

- `go test ./internal/testrunner ./test -run 'TestRun|TestSproutTestCommand'`
- `go run ./cmd/sprout test` inside `examples/project`

## Future milestones

### module-cache-hints — planned

Outcome: Repeated project builds skip unchanged modules.

Deliverable: Content hashes in build metadata with cache lookup before compile.

Acceptance:

- A two-module project rebuilds only the changed module.
- Cache hits produce the same bundle bytes as a cold build.
- The build command reports cache hits in verbose mode.

Verify: go test ./internal/build -run TestBuildCacheSkipsUnchangedModule

### sprout-test-vm — planned

Outcome: Project tests can run on the bytecode VM.

Deliverable: A `-vm` flag on `sprout test` that executes each test file on the VM.

Acceptance:

- `sprout test -vm` passes the sample project tests.
- A failing assert reports the same diagnostic text as the interpreter run.
- The command exits with a non-zero status when any test fails.

Verify: go test ./test -run TestSproutTestVMFlag
