// Package compare runs one loaded Sprout program on both execution engines.
package compare

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/sprout-lang/sprout/internal/code"
	"github.com/sprout-lang/sprout/internal/compiler"
	"github.com/sprout-lang/sprout/internal/diag"
	"github.com/sprout-lang/sprout/internal/interp"
	"github.com/sprout-lang/sprout/internal/module"
	"github.com/sprout-lang/sprout/internal/runtime"
	"github.com/sprout-lang/sprout/internal/source"
	"github.com/sprout-lang/sprout/internal/vm"
)

// Options configures a comparison.
type Options struct {
	// Stdin is copied before either engine runs, so both engines receive the
	// same input. A nil reader supplies empty input.
	Stdin io.Reader
	// Policy selects the scheduler used for a fresh comparison trace.
	Policy runtime.SchedulerPolicy
	// Replay supplies the same recorded scheduler decisions to both engines.
	Replay *runtime.SchedulerTrace
}

// Result contains the observable result of one engine run.
type Result struct {
	ExitCode    int
	Stdout      string
	Stderr      string
	Diagnostics string
}

// Comparison contains both engine results and the trace used by the VM.
type Comparison struct {
	Interpreter Result
	VM          Result
	// Trace is the interpreter trace when the comparison created one, or the
	// supplied replay trace when the caller provided one.
	Trace *runtime.SchedulerTrace
}

// Difference identifies the first observable mismatch.
type Difference struct {
	Step        int
	Stream      string
	Line        int
	Interpreter string
	VM          string
}

// Run executes a loaded graph on the interpreter and the bytecode VM.
//
// Without Replay, the interpreter records its scheduler actions and the VM
// replays them. This makes scheduler-sensitive comparisons repeatable without
// asking the VM to depend on wall-clock timing.
func Run(g *module.Graph, opts Options) (Comparison, error) {
	if g == nil || g.Entry == nil || g.Entry.Source == nil || g.Entry.Prog == nil {
		return Comparison{}, fmt.Errorf("compare: graph has no entry program")
	}
	if opts.Policy == "" {
		opts.Policy = runtime.SchedulerFair
	}
	if _, err := runtime.ParseSchedulerPolicy(string(opts.Policy)); err != nil {
		return Comparison{}, err
	}

	input, err := readInput(opts.Stdin)
	if err != nil {
		return Comparison{}, fmt.Errorf("compare: read stdin: %w", err)
	}

	compiled, compileErr := compiler.CompileModules(g)
	if compileErr != nil {
		interpResult := runInterpreter(g, input, nil, nil)
		return Comparison{
			Interpreter: interpResult,
			VM: Result{
				ExitCode:    1,
				Diagnostics: "compile error: " + compileErr.Error() + "\n",
			},
		}, nil
	}

	var (
		interpScheduler runtime.Scheduler
		vmScheduler     runtime.Scheduler
		trace           *runtime.SchedulerTrace
	)
	if opts.Replay != nil {
		interpReplay, err := runtime.NewReplayScheduler(*opts.Replay)
		if err != nil {
			return Comparison{}, err
		}
		vmReplay, err := runtime.NewReplayScheduler(*opts.Replay)
		if err != nil {
			return Comparison{}, err
		}
		interpScheduler = interpReplay
		vmScheduler = vmReplay
		copied := *opts.Replay
		copied.Actions = append([]runtime.SchedulerAction(nil), opts.Replay.Actions...)
		trace = &copied
	} else {
		base, err := runtime.NewScheduler(opts.Policy)
		if err != nil {
			return Comparison{}, err
		}
		recorder := runtime.NewRecordingScheduler(base, opts.Policy)
		interpScheduler = recorder
		interpResult := runInterpreter(g, input, interpScheduler, nil)
		recorded := recorder.Trace()
		trace = &recorded
		vmReplay, err := runtime.NewReplayScheduler(recorded)
		if err != nil {
			return Comparison{}, err
		}
		vmScheduler = vmReplay
		vmResult := runVM(g, input, compiled, vmScheduler, vmReplay.VerifyComplete)
		return Comparison{Interpreter: interpResult, VM: vmResult, Trace: trace}, nil
	}

	interpResult := runInterpreter(g, input, interpScheduler, replayFinish(interpScheduler))
	vmResult := runVM(g, input, compiled, vmScheduler, replayFinish(vmScheduler))
	return Comparison{Interpreter: interpResult, VM: vmResult, Trace: trace}, nil
}

func readInput(r io.Reader) ([]byte, error) {
	if r == nil {
		return nil, nil
	}
	return io.ReadAll(r)
}

func replayFinish(s runtime.Scheduler) func() error {
	replay, ok := s.(*runtime.ReplayScheduler)
	if !ok {
		return nil
	}
	return replay.VerifyComplete
}

func runInterpreter(g *module.Graph, input []byte, scheduler runtime.Scheduler, finish func() error) (result Result) {
	var stdout, stderr, diagnostics strings.Builder
	iv := interp.NewWithIO(bytes.NewReader(input), &stdout, &stderr)
	iv.SetModuleResolver(g.Resolve)
	iv.SetScheduler(scheduler)
	_, rerr := iv.Exec(g.Entry.Source, g.Entry.Prog)
	if rerr != nil {
		renderRunError(&diagnostics, rerr.Message, rerr.File, rerr.Pos, rerr.Frames)
		result.ExitCode = 1
	}
	appendFinishError(&diagnostics, &result, finish)
	result.Stdout = stdout.String()
	result.Stderr = stderr.String()
	result.Diagnostics = diagnostics.String()
	return result
}

func runVM(g *module.Graph, input []byte, compiled *code.Program, scheduler runtime.Scheduler, finish func() error) (result Result) {
	var stdout, stderr, diagnostics strings.Builder
	machine := vm.NewWithIO(bytes.NewReader(input), &stdout, &stderr)
	machine.SetScheduler(scheduler)
	_, rerr := machine.Run(g.Entry.Source, compiled)
	if rerr != nil {
		renderRunError(&diagnostics, rerr.Message, rerr.File, rerr.Pos, rerr.Frames)
		result.ExitCode = 1
	}
	appendFinishError(&diagnostics, &result, finish)
	result.Stdout = stdout.String()
	result.Stderr = stderr.String()
	result.Diagnostics = diagnostics.String()
	return result
}

func appendFinishError(diagnostics *strings.Builder, result *Result, finish func() error) {
	if finish == nil {
		return
	}
	if err := finish(); err != nil {
		fmt.Fprintf(diagnostics, "scheduler: %v\n", err)
		result.ExitCode = 1
	}
}

func renderRunError(w io.Writer, message string, file *source.File, pos source.Pos, frames []diag.Frame) {
	reporter := &diag.Reporter{Color: false}
	reporter.Write(w, []diag.Diagnostic{{
		Severity: diag.SeverityError,
		Message:  message,
		File:     file,
		Pos:      pos,
	}})
	for _, frame := range frames {
		fmt.Fprintf(w, "   at %s (%s:%d:%d)\n", frame.Name, frame.FileName, frame.Pos.Line, frame.Pos.Column)
	}
}

// FirstDifference returns the first mismatch in status, output, or diagnostics.
func (c Comparison) FirstDifference() *Difference {
	if c.Interpreter.ExitCode != c.VM.ExitCode {
		return &Difference{
			Step:        1,
			Stream:      "exit status",
			Interpreter: fmt.Sprintf("%d", c.Interpreter.ExitCode),
			VM:          fmt.Sprintf("%d", c.VM.ExitCode),
		}
	}
	checks := []struct {
		step  int
		name  string
		left  string
		right string
	}{
		{step: 2, name: "stdout", left: c.Interpreter.Stdout, right: c.VM.Stdout},
		{step: 3, name: "stderr", left: c.Interpreter.Stderr, right: c.VM.Stderr},
		{step: 4, name: "diagnostics", left: c.Interpreter.Diagnostics, right: c.VM.Diagnostics},
	}
	for _, check := range checks {
		if check.left == check.right {
			continue
		}
		line, left, right := firstLineDifference(check.left, check.right)
		return &Difference{
			Step:        check.step,
			Stream:      check.name,
			Line:        line,
			Interpreter: left,
			VM:          right,
		}
	}
	return nil
}

func firstLineDifference(left, right string) (int, string, string) {
	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")
	limit := len(leftLines)
	if len(rightLines) > limit {
		limit = len(rightLines)
	}
	for i := 0; i < limit; i++ {
		var l, r string
		if i < len(leftLines) {
			l = leftLines[i]
		}
		if i < len(rightLines) {
			r = rightLines[i]
		}
		if l != r {
			return i + 1, l, r
		}
	}
	return 1, left, right
}
