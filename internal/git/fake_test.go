package git

import (
	"context"
	"errors"
	"testing"
)

func TestFakeExecutor_RecordsCalls(t *testing.T) {
	f := &FakeExecutor{}

	if _, err := f.Run(context.Background(), "status", "--short"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := f.RunInDir(context.Background(), "/repo", "rev-parse", "HEAD"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(f.Calls) != 2 {
		t.Fatalf("expected 2 calls, got %d", len(f.Calls))
	}
	if f.Calls[0].Dir != "" || f.Calls[0].Args[0] != "status" {
		t.Errorf("unexpected first call: %+v", f.Calls[0])
	}
	if f.Calls[1].Dir != "/repo" || f.Calls[1].Args[1] != "HEAD" {
		t.Errorf("unexpected second call: %+v", f.Calls[1])
	}

	last, ok := f.LastCall()
	if !ok || last.Args[0] != "rev-parse" {
		t.Errorf("unexpected last call: %+v (ok=%v)", last, ok)
	}
}

func TestFakeExecutor_Responses(t *testing.T) {
	sentinel := errors.New("boom")
	f := &FakeExecutor{
		Responses: map[string]FakeResponse{
			"rev-parse --git-dir": {Output: ".git"},
			"status":              {Err: sentinel},
		},
		Default: FakeResponse{Output: "default"},
	}

	out, err := f.Run(context.Background(), "rev-parse", "--git-dir")
	if err != nil || out != ".git" {
		t.Errorf("expected .git/nil, got %q/%v", out, err)
	}

	if _, err := f.Run(context.Background(), "status"); !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}

	out, err = f.Run(context.Background(), "unmatched", "command")
	if err != nil || out != "default" {
		t.Errorf("expected default fallback, got %q/%v", out, err)
	}
}

func TestFakeExecutor_RunFuncOverrides(t *testing.T) {
	var gotDir string
	f := &FakeExecutor{
		Responses: map[string]FakeResponse{"status": {Output: "should-not-be-used"}},
		RunFunc: func(_ context.Context, dir string, args ...string) (string, error) {
			gotDir = dir
			return "from-func", nil
		},
	}

	out, err := f.RunInDir(context.Background(), "/work", "status")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "from-func" {
		t.Errorf("expected RunFunc output, got %q", out)
	}
	if gotDir != "/work" {
		t.Errorf("expected dir to be passed through, got %q", gotDir)
	}
}

func TestFakeExecutor_LastCallEmpty(t *testing.T) {
	f := &FakeExecutor{}
	if _, ok := f.LastCall(); ok {
		t.Error("expected LastCall to report no calls")
	}
}
