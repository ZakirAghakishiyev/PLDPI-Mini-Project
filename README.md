# IMPlex

IMPlex is a small imperative programming language and Go interpreter inspired
by IMP. It adds natural-number input, integer output, variable declarations,
and lexically scoped blocks with shadowing. It is an educational project, not a
general-purpose or production-ready language.

The implementation is divided into a lexer, parser, abstract syntax tree
(AST), runtime, and interpreter. For the detailed design, see
[the implementation guide](docs/IMPLEMENTATION.md) and
[the language reference](docs/LANGUAGE.md).

## Features

- Signed 64-bit integer literals and variables.
- `let` declarations, assignment, and lexical block scoping.
- Variable shadowing; assignment updates the nearest visible declaration.
- Ordered input with `read` and integer output with `print`.
- `skip`, explicit blocks, `if`/`else`, and `while`.
- Arithmetic: unary negation, exponentiation, integer division, multiplication,
  addition, and subtraction.
- Comparisons: `==`, `!=`, `<`, `<=`, `>`, `>=`.
- Boolean literals and operators: `true`, `false`, `!`, `&&`, `||`.
- Source-positioned lexical and syntax errors, plus runtime error reporting.
- Checked arithmetic: overflow is reported rather than silently wrapping.

## Requirements and setup

Go 1.27.4 or newer is required (`go.mod` specifies Go 1.27.4). The project
uses only the Go standard library and has no external module dependencies.

Clone the repository and enter its directory:

```sh
git clone <repository-url>
cd <repository-directory>
```

The repository URL is not configured in this checkout; replace the placeholder
with the URL supplied for your copy of the project.

## Run the interpreter

Run a source file with `go run`:

```sh
go run ./cmd/implex -file examples/addition.imp -input 5,7
```

The supported flags are:

- `-file <path>`: required IMPlex source file.
- `-input <n,n,...>`: optional comma-separated, non-negative signed 64-bit
  decimal values. Whitespace around each value is allowed, as in
  `-input "5, 7, 10"`. Omit the flag for a program that needs no input.
- `-help`: display usage.

Input values are consumed in order when `read` statements execute. A missing
or malformed value is an error. Each `print` adds one integer to the program's
output; after successful execution, the CLI displays each value on its own
line. Lexical, syntax, file, and runtime errors are written to standard error
and return a non-zero status. On execution failure, the CLI does not print
partially accumulated program output.

You can also build and run a Windows executable:

```powershell
go build -o implex.exe ./cmd/implex
.\implex.exe -file examples/addition.imp -input 5,7
```

## Language preview

Simple statements end in a semicolon. Blocks and control-flow statements use
braces:

```imp
let x = 10;
x = x + 5;

if x > 10 {
    print x;
} else {
    skip;
}

while x > 10 {
    x = x - 1;
}
```

`read` assigns the next supplied input value to an already declared variable:

```imp
let left = 0;
let right = 0;
read left;
read right;
print left + right;
```

Division (`/`) truncates toward zero; exponentiation (`^`) requires a
non-negative integer exponent. Both operations report division-by-zero,
negative-exponent, and signed 64-bit overflow errors as applicable. The `half`
example computes the floor of half a non-negative input by repeated
subtraction.

## Example programs

The examples below are the files currently present in `examples/`. Commands
shown use representative inputs; output is verified against the interpreter.

| File | Purpose | Command | Output |
| --- | --- | --- | --- |
| [`addition.imp`](examples/addition.imp) | Add two input values | `go run ./cmd/implex -file examples/addition.imp -input 5,7` | `12` |
| [`half.imp`](examples/half.imp) | Floor of half an input | `go run ./cmd/implex -file examples/half.imp -input 9` | `4` |
| [`factorial.imp`](examples/factorial.imp) | Factorial of a non-negative input | `go run ./cmd/implex -file examples/factorial.imp -input 5` | `120` |
| [`fibonacci.imp`](examples/fibonacci.imp) | The nth Fibonacci number, with F0 = 0 and F1 = 1 | `go run ./cmd/implex -file examples/fibonacci.imp -input 10` | `55` |
| [`scoping.imp`](examples/scoping.imp) | Lexical scoping and variable shadowing | `go run ./cmd/implex -file examples/scoping.imp` | `70`, then `100` |

The task description sometimes refers to a file named `scope-shadowing.imp`;
the actual file in this repository is `scoping.imp`.

## Errors and limitations

- Referencing or assigning an undeclared variable is a runtime error.
- Declaring a name twice in the same scope is an error; an inner scope may
  declare a name that shadows an outer one.
- `read` requires a declared target and an available input value.
- The CLI accepts only non-negative decimal input values within the signed
  64-bit range. Empty or whitespace-only `-input` means no values; empty
  elements in a nonempty comma-separated list, signs, and non-digits are invalid.
- Integer literals outside the signed 64-bit range are rejected while parsing.
- Arithmetic operations are checked for signed 64-bit overflow. Division by
  zero and negative exponents are runtime errors.
- Invalid characters and unsupported single `&` or `|` tokens are lexical
  errors. Invalid syntax is a parse error.
- Modulo, comments, strings, functions, and other data types are not part of
  the implemented language.

See [the language reference](docs/LANGUAGE.md) for the concrete syntax,
precedence, and further limitations.

## Tests and static analysis

Run the complete test suite:

```sh
go test ./...
```

Run Go's static analysis checks:

```sh
go vet ./...
```
