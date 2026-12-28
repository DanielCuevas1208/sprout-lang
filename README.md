# Sprout

Run the same program through a interpreter and a bytecode VM. Sprout implements both in Go, with a shared language that includes modules, pattern matching, and channels.

[Detailed reference](REFERENCE.md) · [Language at a glance](REFERENCE.md#language-at-a-glance) · [Architecture](REFERENCE.md#architecture)

[Development plan and acceptance checks](DIRECTION.md)

## Quick start

You need Go 1.22 or newer.

```text
go build ./cmd/sprout
```

Run an example program on the interpreter.

```text
./sprout run examples/fizzbuzz.spr
```

Run the same program on the bytecode virtual machine.

```text
./sprout vm examples/fizzbuzz.spr
```

Start an interactive session.

```text
./sprout repl
```

On Windows the binary is `sprout.exe`.

## Try it

Save this file as `hello.spr`.

```sprout
let name = "world"
print("hello, " + name)
```

Run it.

```text
sprout run hello.spr
```

You see this output.

```text
hello, world
```

Run the tour in `docs/tour.md` for a full walkthrough.

## Development

Format the code.

```text
gofmt -l .
```

Check the code.

```text
go vet ./...
```

Run all tests.

```text
go test ./...
```

Run a single package.

```text
go test ./internal/vm/
```

## Limitations

- Structs have no class inheritance. Methods are bound by name.
- Interface methods check names and arity only.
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

Sprout is MIT licensed. See `LICENSE`.
