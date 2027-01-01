# Sprout

[![CI](https://github.com/DanielCuevas1208/sprout-lang/actions/workflows/ci.yml/badge.svg)](https://github.com/DanielCuevas1208/sprout-lang/actions/workflows/ci.yml)

Sprout is a small programming language with friendly diagnostics and two execution engines.

Use the comparison command when you change parser, checker, compiler, or VM code.

## Quick start

Prerequisite: Go 1.22 or newer.

Run a deterministic scheduler example on both engines.

```text
go run ./cmd/sprout compare examples/scheduler_replay.spr
```

Expected result:

```text
engines agree: output, diagnostics, and exit status match
```

Build the command line tool.

```text
go build ./cmd/sprout
```

Run the same greeting on the interpreter and the bytecode VM.

```text
./sprout run examples/hello.spr
./sprout vm examples/hello.spr
```

Both commands print `hello, world`.

Replay a saved scheduler trace during comparison.

```text
./sprout compare -scheduler-trace record:trace.json examples/scheduler_replay.spr
./sprout compare -scheduler-trace replay:trace.json examples/scheduler_replay.spr
```

Use `sprout.exe` instead of `./sprout` on Windows.

## Learn the language

Start with the [language tour](docs/tour.md).

Use the [reference](REFERENCE.md) for syntax, commands, runtime behavior, and [architecture](REFERENCE.md#architecture).

Read the [roadmap](ROADMAP.md) for release scope, acceptance criteria, and verification commands.

## Development

Format the code.

```text
gofmt -l .
```

Run static checks.

```text
go vet ./...
```

Run all tests.

```text
go test ./...
```

The [CI workflow](https://github.com/DanielCuevas1208/sprout-lang/actions/workflows/ci.yml) runs formatting, module, vet, build, tests, and Linux race checks.

## Limitations

- Structs have no class inheritance. Methods bind by name.
- Interfaces check method names and arity only.
- Interface types cannot be exported from a module.
- Type annotations are optional and checked lightly.
- Map keys must be strings.
- Integer division truncates toward zero.
- There is no tail-call optimization.
- The standard library is small by design.
- The VM materializes a loop iterable before the loop starts.
- `break` and `continue` inside a closure are not supported.
- Module resolution is file based. There is no package registry.
- A bundle reprints module bodies. It does not compress them.
- A match arm is a block. It cannot be a bare expression.
- Cancellation is cooperative and has no automatic timeout.
- Positive await timeouts use wall-clock time.
- `yield()` does not guarantee that another task runs immediately.
- The `direct` policy does not force a task handoff.
- `sleep()` uses wall-clock time, so wake order is not a timing contract.
- Spawn rejects captured lists, maps, and struct instances.
- `sprout test` runs on the interpreter only. It does not run the VM yet.
- Channel messages reject mutable values. They do not copy or transfer them.
- A program must await tasks that it needs before it exits.
- A pattern binds at most one variable.
- Match patterns cover literals, names, and results only.

## License

Sprout is MIT licensed. See [LICENSE](LICENSE).
