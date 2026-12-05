package parser

import (
	"errors"
	"strings"
	"testing"
)

func TestUnhandledErrorFromPassesOwnErrorsThrough(t *testing.T) {
	own := errors.New("enum initializer missing")
	if got := unhandledErrorFrom("message", nil, own); got != own {
		t.Errorf("own error was wrapped: %v", got)
	}
	// Already reported with a node: wrapping it again would report the
	// failure at an outer node instead, even though it wraps errNoDeclaration.
	unhandled := &UnhandledError{Message: "message", Cause: errNoDeclaration}
	if got := unhandledErrorFrom("message", nil, unhandled); got != unhandled {
		t.Errorf("UnhandledError was wrapped again: %v", got)
	}
}

func TestUnhandledErrorFromWrapsOtherFailures(t *testing.T) {
	for name, recovered := range map[string]any{
		"missing declaration": errNoDeclaration,
		"runtime error":       runtimeError(),
		"non-error value":     "boom",
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := unhandledErrorFrom("Unhandled error while creating Base Type.", nil, recovered).(*UnhandledError)
			if !ok {
				t.Fatalf("not wrapped: %v", recovered)
			}
			if !strings.HasPrefix(got.Error(), "Unhandled error while creating Base Type. <nil>: ") {
				t.Errorf("unexpected message: %q", got.Error())
			}
			if (got.stack != nil) != (name == "runtime error") {
				t.Errorf("stack kept = %v, want it only for a runtime error", got.stack != nil)
			}
		})
	}
	if got := unhandledErrorFrom("message", nil, errNoDeclaration); !errors.Is(got.(error), errNoDeclaration) {
		t.Errorf("UnhandledError does not unwrap to its cause")
	}
}

// runtimeError returns the value a runtime panic recovers with.
func runtimeError() (recovered any) {
	defer func() { recovered = recover() }()
	var items []int
	index := 1
	_ = items[index]
	return nil
}
