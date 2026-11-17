package runtime

import "fmt"

// Environment maps variable names to values in one lexical scope.
type Environment map[string]Value

// PushScope appends a new empty environment as the current scope.
func (r *Runtime) PushScope() {
	r.environments = append(r.environments, make(Environment))
}

// PopScope removes the current scope without allowing the global scope to be
// removed.
func (r *Runtime) PopScope() error {
	if len(r.environments) <= 1 {
		return fmt.Errorf("%w: cannot pop the global environment", ErrInvalidScope)
	}
	r.environments = r.environments[:len(r.environments)-1]
	return nil
}

// Lookup finds the nearest visible binding for name.
func (r *Runtime) Lookup(name string) (Value, error) {
	for index := len(r.environments) - 1; index >= 0; index-- {
		if value, ok := r.environments[index][name]; ok {
			return value, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUndeclaredVariable, name)
}

// Declare inserts name into the current scope, rejecting a local duplicate.
func (r *Runtime) Declare(name string, value Value) error {
	current := r.environments[len(r.environments)-1]
	if _, exists := current[name]; exists {
		return fmt.Errorf("%w: %q", ErrDuplicateDeclaration, name)
	}
	current[name] = value
	return nil
}

// Assign updates the nearest existing binding for name.
func (r *Runtime) Assign(name string, value Value) error {
	for index := len(r.environments) - 1; index >= 0; index-- {
		if _, exists := r.environments[index][name]; exists {
			r.environments[index][name] = value
			return nil
		}
	}
	return fmt.Errorf("%w: %q", ErrUndeclaredVariable, name)
}
