# Sprout development plan

Make the two execution engines a learning tool. Give an author the same diagnostic in the editor, command line and playground.

**Design reference** · [VS Code language server guide](https://code.visualstudio.com/api/language-extensions/language-server-extension-guide)

These are proposed milestones. Each stage includes a check that demonstrates the result.

## Complete · Engine comparison

The `sprout compare` command runs one program on both engines and compares output and diagnostics.

**Acceptance check** · The command covers successful output, a runtime error, a seeded scheduler case, and the first differing step.

## Next · Editor diagnostics

Expose parser and checker messages through a minimal language server with hover and definition lookup.

**Acceptance check** · Replay an edit sequence in a headless client. A fixed error must disappear and definition lookup must survive a module rename.

## Later · Browser playground

Run bounded examples in an isolated browser worker with a bytecode pane and a reset control.

**Acceptance check** · Run three bundled programs offline. A runaway loop must stop without freezing the page or retaining the previous run.

[Back to the README](README.md)
