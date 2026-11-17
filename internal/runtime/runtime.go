package runtime

// Value is a signed 64-bit IMPlex integer.
type Value int64

// Runtime holds scopes and the input/output state for one program run.
type Runtime struct {
	environments []Environment
	input        []Value
	inputIndex   int
	output       []Value
}

// NewRuntime creates a runtime with one empty global scope and an owned copy
// of the supplied input values.
func NewRuntime(input []Value) *Runtime {
	inputCopy := append([]Value(nil), input...)
	return &Runtime{
		environments: []Environment{make(Environment)},
		input:        inputCopy,
		output:       make([]Value, 0),
	}
}

// ReadInput consumes and returns the next input value.
func (r *Runtime) ReadInput() (Value, error) {
	if r.inputIndex >= len(r.input) {
		return 0, ErrInputExhausted
	}
	value := r.input[r.inputIndex]
	r.inputIndex++
	return value, nil
}

// AppendOutput appends a value to the runtime's output sequence.
func (r *Runtime) AppendOutput(value Value) {
	r.output = append(r.output, value)
}

// OutputValues returns a copy of the output accumulated so far.
func (r *Runtime) OutputValues() []Value {
	values := make([]Value, len(r.output))
	copy(values, r.output)
	return values
}

// ScopeDepth returns the number of active environments, including global.
func (r *Runtime) ScopeDepth() int {
	return len(r.environments)
}
