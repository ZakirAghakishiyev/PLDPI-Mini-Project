package runtime_test

import (
	"errors"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

func TestScopeStackAndGlobalProtection(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if depth := state.ScopeDepth(); depth != 1 {
		t.Fatalf("initial scope depth = %d, want 1", depth)
	}
	state.PushScope()
	if depth := state.ScopeDepth(); depth != 2 {
		t.Fatalf("scope depth after push = %d, want 2", depth)
	}
	if _, err := state.Lookup("notDeclared"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("new scope unexpectedly contains a binding: %v", err)
	}
	if err := state.PopScope(); err != nil {
		t.Fatalf("PopScope() error = %v", err)
	}
	if depth := state.ScopeDepth(); depth != 1 {
		t.Fatalf("scope depth after pop = %d, want 1", depth)
	}
	if err := state.PopScope(); !errors.Is(err, runtime.ErrInvalidScope) {
		t.Fatalf("PopScope() error = %v, want ErrInvalidScope", err)
	}
}

func TestLookupResolvesNearestVisibleBinding(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if err := state.Declare("x", 10); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "x", 10)

	state.PushScope()
	assertLookup(t, state, "x", 10)
	if err := state.Declare("x", 20); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "x", 20)
	state.PushScope()
	assertLookup(t, state, "x", 20)
	if err := state.PopScope(); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "x", 20)

	if _, err := state.Lookup("missing"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("Lookup(missing) error = %v, want ErrUndeclaredVariable", err)
	}
}

func TestDeclarationRejectsOnlyLocalDuplicates(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if err := state.Declare("x", 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Declare("x", 2); !errors.Is(err, runtime.ErrDuplicateDeclaration) {
		t.Fatalf("duplicate declaration error = %v, want ErrDuplicateDeclaration", err)
	}

	state.PushScope()
	if err := state.Declare("x", 3); err != nil {
		t.Fatalf("shadow declaration error = %v", err)
	}
	assertLookup(t, state, "x", 3)
	if err := state.PopScope(); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "x", 1)
}

func TestAssignmentUpdatesNearestExistingBinding(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if err := state.Declare("outer", 10); err != nil {
		t.Fatal(err)
	}
	state.PushScope()
	if err := state.Assign("outer", 11); err != nil {
		t.Fatal(err)
	}
	if err := state.Declare("shadowed", 20); err != nil {
		t.Fatal(err)
	}
	state.PushScope()
	if err := state.Declare("shadowed", 30); err != nil {
		t.Fatal(err)
	}
	if err := state.Assign("shadowed", 31); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "shadowed", 31)

	if err := state.Assign("missing", 1); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("assignment to missing variable error = %v, want ErrUndeclaredVariable", err)
	}
	if _, err := state.Lookup("missing"); !errors.Is(err, runtime.ErrUndeclaredVariable) {
		t.Fatalf("assignment created a missing variable: %v", err)
	}
	if err := state.PopScope(); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "shadowed", 20)
	if err := state.PopScope(); err != nil {
		t.Fatal(err)
	}
	assertLookup(t, state, "outer", 11)
}

func assertLookup(t *testing.T, state *runtime.Runtime, name string, want runtime.Value) {
	t.Helper()
	got, err := state.Lookup(name)
	if err != nil {
		t.Fatalf("Lookup(%q) error = %v", name, err)
	}
	if got != want {
		t.Fatalf("Lookup(%q) = %d, want %d", name, got, want)
	}
}
