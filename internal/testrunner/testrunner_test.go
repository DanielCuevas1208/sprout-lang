package testrunner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sprout-lang/sprout/internal/runtime"
)

func TestRunPassesAssertTests(t *testing.T) {
	dir := t.TempDir()
	testsDir := filepath.Join(dir, "tests")
	if err := os.MkdirAll(testsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(testsDir, "one.spr"), "assert(1 + 1 == 2)\n")
	writeFile(t, filepath.Join(testsDir, "two.spr"), "assert(true, \"ok\")\n")

	results, failures, err := Run(Options{ProjectDir: dir, Policy: runtime.SchedulerFair})
	if err != nil {
		t.Fatal(err)
	}
	if failures != 0 {
		t.Fatalf("failures = %d, want 0", failures)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	for _, r := range results {
		if !r.Passed {
			t.Errorf("%s did not pass", r.Path)
		}
	}
}

func TestRunFailsOnAssert(t *testing.T) {
	dir := t.TempDir()
	testsDir := filepath.Join(dir, "tests")
	if err := os.MkdirAll(testsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(testsDir, "bad.spr"), "assert(false, \"nope\")\n")

	var errb strings.Builder
	results, failures, err := Run(Options{
		ProjectDir: dir,
		Policy:     runtime.SchedulerFair,
		Stderr:     &errb,
	})
	if err != nil {
		t.Fatal(err)
	}
	if failures != 1 {
		t.Fatalf("failures = %d, want 1", failures)
	}
	if len(results) != 1 || results[0].Passed {
		t.Fatalf("results: %+v", results)
	}
	if !strings.Contains(errb.String(), "assertion failed: nope") {
		t.Errorf("stderr: %q", errb.String())
	}
}

func TestRunRejectsMissingDirectory(t *testing.T) {
	_, _, err := Run(Options{ProjectDir: t.TempDir(), Policy: runtime.SchedulerFair})
	if err == nil || !strings.Contains(err.Error(), "no tests directory") {
		t.Fatalf("err = %v", err)
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
