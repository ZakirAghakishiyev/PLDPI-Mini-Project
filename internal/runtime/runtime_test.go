package runtime_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

func TestInputIsOwnedAndConsumedInOrder(t *testing.T) {
	input := []runtime.Value{4, 8, 15}
	state := runtime.NewRuntime(input)
	input[0] = 100

	for _, want := range []runtime.Value{4, 8, 15} {
		got, err := state.ReadInput()
		if err != nil {
			t.Fatalf("ReadInput() error = %v", err)
		}
		if got != want {
			t.Fatalf("ReadInput() = %d, want %d", got, want)
		}
	}
	if _, err := state.ReadInput(); !errors.Is(err, runtime.ErrInputExhausted) {
		t.Fatalf("exhausted ReadInput() error = %v, want ErrInputExhausted", err)
	}
}

func TestOutputOrderAndScopePersistence(t *testing.T) {
	state := runtime.NewRuntime(nil)
	if output := state.OutputValues(); output == nil || len(output) != 0 {
		t.Fatalf("initial OutputValues() = %#v, want an empty slice", output)
	}
	if err := state.Declare("outer", 5); err != nil {
		t.Fatal(err)
	}
	state.AppendOutput(1)

	state.PushScope()
	if err := state.Assign("outer", 6); err != nil {
		t.Fatal(err)
	}
	state.AppendOutput(2)
	if err := state.PopScope(); err != nil {
		t.Fatal(err)
	}

	if got := state.OutputValues(); !reflect.DeepEqual(got, []runtime.Value{1, 2}) {
		t.Fatalf("OutputValues() = %v, want [1 2]", got)
	}
	value, err := state.Lookup("outer")
	if err != nil || value != 6 {
		t.Fatalf("outer after scope pop = %d, %v; want 6, nil", value, err)
	}

	output := state.OutputValues()
	output[0] = 100
	if got := state.OutputValues(); !reflect.DeepEqual(got, []runtime.Value{1, 2}) {
		t.Fatalf("mutating returned output changed runtime output: %v", got)
	}
}
