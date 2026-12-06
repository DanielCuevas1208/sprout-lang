package test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sprout-lang/sprout/internal/runtime"
)

const selectTraceReplayProgram = `let first = channel(1)
let second = channel(1)
send(first, "alpha")
let pick = unwrap(select([first, second]))
print(pick["index"], pick["value"])
close(first)
close(second)`

func TestEnginesAgreeOnSelectTraceReplay(t *testing.T) {
	interpBase, err := runtime.NewScheduler(runtime.SchedulerFair)
	if err != nil {
		t.Fatalf("interp base scheduler: %v", err)
	}
	interpRecorder := runtime.NewRecordingScheduler(interpBase, runtime.SchedulerFair)
	interpOut, interpErr := runWithSchedulerInterp(selectTraceReplayProgram, interpRecorder)
	if interpErr != nil {
		t.Fatalf("record interpreter: %v", interpErr)
	}
	want := "0 alpha\n"
	if interpOut != want {
		t.Fatalf("record interpreter output = %q, want %q", interpOut, want)
	}

	vmBase, err := runtime.NewScheduler(runtime.SchedulerFair)
	if err != nil {
		t.Fatalf("vm base scheduler: %v", err)
	}
	vmRecorder := runtime.NewRecordingScheduler(vmBase, runtime.SchedulerFair)
	vmOut, vmErr := runWithSchedulerVM(selectTraceReplayProgram, vmRecorder)
	if vmErr != nil {
		t.Fatalf("record vm: %v", vmErr)
	}
	if vmOut != interpOut {
		t.Fatalf("recorded outputs differ: interp=%q vm=%q", interpOut, vmOut)
	}
	if !reflect.DeepEqual(interpRecorder.Trace().Actions, vmRecorder.Trace().Actions) {
		t.Fatalf("recorded traces differ:\ninterp: %#v\nvm: %#v", interpRecorder.Trace().Actions, vmRecorder.Trace().Actions)
	}

	trace := interpRecorder.Trace()
	if len(trace.Actions) != 1 || trace.Actions[0].Kind != runtime.SchedulerActionSelect {
		t.Fatalf("trace actions = %#v, want one select", trace.Actions)
	}

	interpReplay, err := runtime.NewReplayScheduler(trace)
	if err != nil {
		t.Fatalf("interp replay scheduler: %v", err)
	}
	replayOut, replayErr := runWithSchedulerInterp(selectTraceReplayProgram, interpReplay)
	if replayErr != nil {
		t.Fatalf("replay interpreter: %v", replayErr)
	}
	if err := interpReplay.VerifyComplete(); err != nil {
		t.Fatalf("interp replay verify: %v", err)
	}

	vmReplay, err := runtime.NewReplayScheduler(trace)
	if err != nil {
		t.Fatalf("vm replay scheduler: %v", err)
	}
	vmReplayOut, vmReplayErr := runWithSchedulerVM(selectTraceReplayProgram, vmReplay)
	if vmReplayErr != nil {
		t.Fatalf("replay vm: %v", vmReplayErr)
	}
	if err := vmReplay.VerifyComplete(); err != nil {
		t.Fatalf("vm replay verify: %v", err)
	}

	if replayOut != want || vmReplayOut != want {
		t.Fatalf("replayed outputs = %q and %q, want %q", replayOut, vmReplayOut, want)
	}
}

func TestSelectTraceRejectsIncompatibleReplay(t *testing.T) {
	trace := runtime.SchedulerTrace{
		Version: runtime.SchedulerTraceCurrentVersion,
		Policy:  runtime.SchedulerFair,
		Actions: []runtime.SchedulerAction{{Kind: runtime.SchedulerActionSelect, Index: 1}},
	}
	replay, err := runtime.NewReplayScheduler(trace)
	if err != nil {
		t.Fatalf("NewReplayScheduler: %v", err)
	}
	singleChannel := `let only = channel(1)
send(only, "one")
print(unwrap(select([only])))
close(only)`
	_, replayErr := runWithSchedulerInterp(singleChannel, replay)
	if replayErr == nil || !strings.Contains(replayErr.Error(), "invalid for 1 channel") {
		t.Fatalf("incompatible replay error = %v", replayErr)
	}
}
