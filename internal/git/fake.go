package git

import (
	"context"
	"strings"
)

// FakeCall records a single invocation received by a FakeExecutor.
type FakeCall struct {
	Dir  string
	Args []string
}

// FakeResponse is a canned result returned by a FakeExecutor.
type FakeResponse struct {
	Output string
	Err    error
}

// FakeExecutor is an in-memory GitExecutor for use in tests. It records every
// invocation and returns pre-programmed responses, so higher-level packages can
// be tested without touching a real repository.
//
// Responses are matched by the space-joined arguments (e.g. "rev-parse --git-dir").
// When no entry matches, Default is returned. RunFunc, if set, takes precedence
// over both and receives the full call.
type FakeExecutor struct {
	// Responses maps joined arguments to the response returned for them.
	Responses map[string]FakeResponse
	// Default is returned when no Responses entry matches.
	Default FakeResponse
	// RunFunc, when set, handles every call and overrides Responses/Default.
	RunFunc func(ctx context.Context, dir string, args ...string) (string, error)
	// Calls records every invocation in the order received.
	Calls []FakeCall
}

// Compile-time assertion that FakeExecutor satisfies GitExecutor.
var _ GitExecutor = (*FakeExecutor)(nil)

// Run implements GitExecutor.
func (f *FakeExecutor) Run(ctx context.Context, args ...string) (string, error) {
	return f.RunInDir(ctx, "", args...)
}

// RunInDir implements GitExecutor.
func (f *FakeExecutor) RunInDir(ctx context.Context, dir string, args ...string) (string, error) {
	f.Calls = append(f.Calls, FakeCall{Dir: dir, Args: args})

	if f.RunFunc != nil {
		return f.RunFunc(ctx, dir, args...)
	}

	if resp, ok := f.Responses[strings.Join(args, " ")]; ok {
		return resp.Output, resp.Err
	}
	return f.Default.Output, f.Default.Err
}

// LastCall returns the most recent invocation and whether one was recorded.
func (f *FakeExecutor) LastCall() (FakeCall, bool) {
	if len(f.Calls) == 0 {
		return FakeCall{}, false
	}
	return f.Calls[len(f.Calls)-1], true
}
