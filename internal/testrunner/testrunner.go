// Package testrunner runs .spr test files in a project tests directory.
package testrunner

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sprout-lang/sprout/internal/checker"
	"github.com/sprout-lang/sprout/internal/diag"
	"github.com/sprout-lang/sprout/internal/interp"
	"github.com/sprout-lang/sprout/internal/module"
	"github.com/sprout-lang/sprout/internal/runtime"
	"github.com/sprout-lang/sprout/internal/source"
)

// Options configure how tests run.
type Options struct {
	ProjectDir string
	LibDirs    []string
	Color      bool
	Policy     runtime.SchedulerPolicy
	Stdout     io.Writer
	Stderr     io.Writer
}

// Result summarizes one test file run.
type Result struct {
	Path   string
	Passed bool
}

// Run executes every .spr file in the project tests directory.
//
// Files run in sorted name order. A file passes when it finishes without
// compile or runtime errors. The function returns results and a failure count.
func Run(opts Options) ([]Result, int, error) {
	testsDir := filepath.Join(opts.ProjectDir, "tests")
	entries, err := os.ReadDir(testsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0, fmt.Errorf("no tests directory at %s", testsDir)
		}
		return nil, 0, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".spr") {
			paths = append(paths, filepath.Join(testsDir, e.Name()))
		}
	}
	if len(paths) == 0 {
		return nil, 0, fmt.Errorf("no .spr test files in %s", testsDir)
	}
	sort.Strings(paths)

	stdout := opts.Stdout
	if stdout == nil {
		stdout = io.Discard
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	rep := &diag.Reporter{Color: opts.Color}

	var results []Result
	failures := 0
	for _, path := range paths {
		passed := runOne(path, opts.LibDirs, opts.Policy, stdout, stderr, rep)
		results = append(results, Result{Path: path, Passed: passed})
		if !passed {
			failures++
		}
	}
	return results, failures, nil
}

func runOne(path string, libDirs []string, policy runtime.SchedulerPolicy, stdout, stderr io.Writer, rep *diag.Reporter) bool {
	g, diags := module.Load(path, module.LoadOptions{LibDirs: libDirs})
	if hasErrors(diags) {
		rep.Write(stderr, diags)
		return false
	}
	if diags := checker.CheckGraph(g); hasErrors(diags) {
		rep.Write(stderr, diags)
		return false
	}
	iv := interp.NewWithIO(os.Stdin, stdout, stderr)
	scheduler, finish, err := runtime.OpenSchedulerSession(policy, "", "")
	if err != nil {
		fmt.Fprintf(stderr, "sprout: test: %v\n", err)
		return false
	}
	iv.SetScheduler(scheduler)
	iv.SetModuleResolver(g.Resolve)
	_, rerr := iv.Exec(g.Entry.Source, g.Entry.Prog)
	if rerr != nil {
		printRunError(stderr, rep, rerr.Message, rerr.File, rerr.Pos, rerr.Frames)
		return false
	}
	if err := finish(); err != nil {
		fmt.Fprintf(stderr, "sprout: test: %v\n", err)
		return false
	}
	return true
}

func hasErrors(diags []diag.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == diag.SeverityError {
			return true
		}
	}
	return false
}

func printRunError(w io.Writer, rep *diag.Reporter, message string, file *source.File, pos source.Pos, frames []diag.Frame) {
	rep.Write(w, []diag.Diagnostic{{
		Severity: diag.SeverityError,
		Message:  message,
		File:     file,
		Pos:      pos,
	}})
	for _, f := range frames {
		fmt.Fprintf(w, "   at %s (%s:%d:%d)\n", f.Name, f.FileName, f.Pos.Line, f.Pos.Column)
	}
}
