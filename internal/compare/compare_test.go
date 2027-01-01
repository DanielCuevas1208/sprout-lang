package compare

import (
	"strings"
	"testing"

	"github.com/sprout-lang/sprout/internal/checker"
	"github.com/sprout-lang/sprout/internal/diag"
	"github.com/sprout-lang/sprout/internal/module"
	"github.com/sprout-lang/sprout/internal/parser"
	"github.com/sprout-lang/sprout/internal/runtime"
	"github.com/sprout-lang/sprout/internal/source"
)

func graphForSource(t *testing.T, text string) *module.Graph {
	t.Helper()
	file := source.NewFile("test.spr", text)
	program, parseDiags := parser.Parse(file)
	for _, diagnostic := range parseDiags {
		if diagnostic.Severity == diag.SeverityError {
			t.Fatalf("parse diagnostic: %s", diagnostic.Message)
		}
	}
	for _, diagnostic := range checker.Check(file, program) {
		if diagnostic.Severity == diag.SeverityError {
			t.Fatalf("check diagnostic: %s", diagnostic.Message)
		}
	}
	graph := module.NewGraph()
	graph.Entry = &module.File{
		Source:  file,
		Prog:    program,
		Path:    file.Name,
		Exports: map[string]source.Pos{},
	}
	return graph
}

func TestRunAgreesOnSuccessfulOutput(t *testing.T) {
	result, err := Run(graphForSource(t, `let answer = 6 * 7
print(answer)`), Options{Stdin: strings.NewReader("")})
	if err != nil {
		t.Fatal(err)
	}
	if difference := result.FirstDifference(); difference != nil {
		t.Fatalf("unexpected difference: %+v", difference)
	}
	if result.Interpreter.Stdout != "42\n" || result.VM.Stdout != "42\n" {
		t.Fatalf("outputs = %q and %q", result.Interpreter.Stdout, result.VM.Stdout)
	}
	if result.Interpreter.ExitCode != 0 || result.VM.ExitCode != 0 {
		t.Fatalf("exit codes = %d and %d", result.Interpreter.ExitCode, result.VM.ExitCode)
	}
}

func TestRunAgreesOnRuntimeDiagnostic(t *testing.T) {
	result, err := Run(graphForSource(t, `assert(false, "expected")`), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if difference := result.FirstDifference(); difference != nil {
		t.Fatalf("unexpected difference: %+v", difference)
	}
	if result.Interpreter.ExitCode != 1 || result.VM.ExitCode != 1 {
		t.Fatalf("exit codes = %d and %d", result.Interpreter.ExitCode, result.VM.ExitCode)
	}
	if !strings.Contains(result.Interpreter.Diagnostics, "test.spr:1:1") {
		t.Fatalf("diagnostic = %q", result.Interpreter.Diagnostics)
	}
	if result.Interpreter.Diagnostics != result.VM.Diagnostics {
		t.Fatalf("diagnostics differ:\ninterp: %q\nvm: %q", result.Interpreter.Diagnostics, result.VM.Diagnostics)
	}
}

func TestRunReplaysSchedulerTraceAcrossEngines(t *testing.T) {
	program := `let events = channel(1)
let worker = spawn(fn() {
    send(events, "started")
    yield()
    sleep(1)
    send(events, "finished")
    return "done"
})
print(unwrap(recv(events)))
print(unwrap(recv(events)))
print(unwrap(await(worker)))
close(events)`
	graph := graphForSource(t, program)
	result, err := Run(graph, Options{Policy: runtime.SchedulerFair})
	if err != nil {
		t.Fatal(err)
	}
	if difference := result.FirstDifference(); difference != nil {
		t.Fatalf("unexpected difference: %+v", difference)
	}
	if result.Trace == nil || len(result.Trace.Actions) != 2 {
		t.Fatalf("trace = %+v, want yield and sleep actions", result.Trace)
	}
	if result.Trace.Actions[0].Kind != runtime.SchedulerActionYield || result.Trace.Actions[1].Kind != runtime.SchedulerActionSleep {
		t.Fatalf("trace actions = %+v", result.Trace.Actions)
	}

	replayed, err := Run(graph, Options{Replay: result.Trace})
	if err != nil {
		t.Fatal(err)
	}
	if difference := replayed.FirstDifference(); difference != nil {
		t.Fatalf("unexpected replay difference: %+v", difference)
	}
	if replayed.Interpreter.Stdout != "started\nfinished\ndone\n" {
		t.Fatalf("replayed output = %q", replayed.Interpreter.Stdout)
	}
}

func TestFirstDifferenceReportsFirstStep(t *testing.T) {
	result := Comparison{
		Interpreter: Result{Stdout: "one\n"},
		VM:          Result{Stdout: "two\n"},
	}
	difference := result.FirstDifference()
	if difference == nil {
		t.Fatal("expected a difference")
	}
	if difference.Step != 2 || difference.Stream != "stdout" || difference.Line != 1 {
		t.Fatalf("difference = %+v", difference)
	}
	if difference.Interpreter != "one" || difference.VM != "two" {
		t.Fatalf("difference values = %q and %q", difference.Interpreter, difference.VM)
	}
}
