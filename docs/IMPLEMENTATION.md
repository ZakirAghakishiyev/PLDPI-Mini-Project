# IMPlex implementation guide

This guide describes the implementation currently in the repository. It does
not claim a formal proof of correctness. The source of truth for executable
behavior is the code and tests.

## Architecture and execution pipeline

```text
IMPlex source
    |
    v
  Lexer -----> tokens -----> Parser -----> AST
                                          |
                               Evaluator + Runtime
                                          |
                                   output values
                                          |
                                         CLI
```

The CLI in [`cmd/implex/main.go`](../cmd/implex/main.go) reads a source file,
parses optional input values, invokes the lexer and parser, constructs a
runtime, and runs the evaluator. The evaluator reads and updates runtime
state. The CLI writes the runtime's accumulated output after successful
execution.

| Package | Responsibility |
| --- | --- |
| [`internal/lexer`](../internal/lexer) | Converts source text into positioned tokens and reports lexical errors. |
| [`internal/parser`](../internal/parser) | Converts tokens into the syntax tree and reports positioned syntax errors. |
| [`internal/ast`](../internal/ast/ast.go) | Defines the source-spanned program, expression, and statement nodes. |
| [`internal/interpreter`](../internal/interpreter) | Evaluates expressions and executes statements against a runtime. |
| [`internal/runtime`](../internal/runtime) | Stores lexical environments, remaining input, and accumulated output. |

## Abstract syntax tree

[`internal/ast/ast.go`](../internal/ast/ast.go) defines the common `Node`
interface with `GetSpan()`, plus separate `ArithmeticExpr`, `BooleanExpr`,
and `Stmt` interfaces. Their unexported marker methods restrict implementations
to the AST package. Nodes carry `Span` values; positions contain a byte offset
and one-based line and column when known.

Arithmetic expressions include `IntLiteral`, `VariableExpr`,
`BinaryArithExpr`, and `UnaryArithExpr`. Boolean expressions include
`BoolLiteral`, `ComparisonExpr`, `BinaryLogicalExpr`, and `UnaryLogicalExpr`.
Typed operator constants distinguish arithmetic, comparison, and logical
operations.

Statements include `SkipStmt`, `VarDeclStmt`, `AssignStmt`, `ReadStmt`,
`PrintStmt`, `SequenceStmt`, `BlockStmt`, `IfStmt`, and `WhileStmt`.
`Program.Statements` and `BlockStmt.Statements` preserve source order.
`IfStmt` and `WhileStmt` retain their block bodies explicitly. The parser
normalizes a missing `else` to a block containing `SkipStmt`. Although the AST
also defines `SequenceStmt`, the parser represents program and block
sequences with ordered slices rather than constructing that node.

## Lexer

[`internal/lexer/lexer.go`](../internal/lexer/lexer.go) scans the source from
left to right. `NextToken` returns one token at a time; `Tokenize` returns all
tokens, including EOF, or the first lexical error. Tokens preserve their
lexeme and starting position.

The lexer skips spaces, tabs, carriage returns, and newlines. Identifiers use
ASCII letters or underscore initially, followed by ASCII letters, digits, or
underscore. Exact keyword matches become keyword tokens; longer names such as
`whileCount` remain identifiers. Decimal digit runs become integer tokens
without converting their value in the lexer.

Two-character operators (`==`, `!=`, `<=`, `>=`, `&&`, and `||`) are recognized
before their one-character counterparts. A lone `&`, lone `|`, or other
unsupported character returns a `LexError` with the lexeme and source
position. The language currently has no comment syntax.

## Parser and precedence

[`internal/parser/parser.go`](../internal/parser/parser.go) uses
statement-specific parsing routines. Arithmetic expressions use a
precedence-climbing routine; Boolean expressions use recursive-descent
routines for OR, AND, NOT, and primary/comparison expressions. The parser
checks integer literals against the signed 64-bit range, with a special case
for the minimum value `-9223372036854775808`. It rejects chained comparisons.

Arithmetic precedence, highest first:

1. Exponentiation `^` (right-associative).
2. Unary negation `-` (prefix; lower precedence than exponentiation).
3. Multiplication and integer division `*`, `/` (left-associative).
4. Addition and subtraction `+`, `-` (left-associative).

Boolean precedence, highest first:

1. Comparisons `==`, `!=`, `<`, `<=`, `>`, `>=`.
2. Logical NOT `!`.
3. Logical AND `&&`.
4. Logical OR `||`.

Arithmetic operators at the same precedence and each logical binary operator
associate left-to-right, except exponentiation, which associates right-to-left.
Comparisons are non-associative: `a < b < c` is
rejected. In this parser, comparison binds more tightly than logical NOT, so
`!a < b` means `!(a < b)`. Parentheses can group arithmetic or Boolean
expressions; the parser distinguishes their use from the syntax inside the
parentheses.

Syntax failures are returned as `*ParseError` values with a source position,
an explanation, and the token that was found.

## Runtime configuration

[`internal/runtime/runtime.go`](../internal/runtime/runtime.go) represents the
runtime with private fields on `Runtime`: an environment stack, an input slice
and index, and an output slice. Each `Environment` is a map from names to
signed 64-bit `Value`s. Conceptually, a run has the configuration:

```text
C = <Gamma, I, O>
```

Here `Gamma` is the environment stack, `I` is the not-yet-consumed input, and
`O` is the accumulated output. `NewRuntime` copies the supplied input, creates
one empty global environment, and initializes an empty output sequence.
`OutputValues` returns a copy of the accumulated output.

The runtime searches environments from innermost to outermost for lookup and
assignment. Declaration inserts into the current environment and rejects a
duplicate there, but permits shadowing an outer name. Assignment updates the
nearest existing binding and does not create one. `ReadInput` consumes values
in order and returns `ErrInputExhausted` when none remain; `AppendOutput`
preserves output order.

## Expression evaluation

[`internal/interpreter/expressions.go`](../internal/interpreter/expressions.go)
evaluates integer literals directly and resolves variable references through
the runtime. Binary arithmetic evaluates its left operand and then its right
operand. Addition, subtraction, multiplication, integer division,
exponentiation, and unary negation use signed 64-bit values and report
`ErrIntegerOverflow` rather than wrapping. Integer division truncates toward
zero and reports `ErrDivisionByZero`; exponentiation rejects negative
exponents with `ErrNegativeExponent`.

Comparisons evaluate two arithmetic expressions and return a Boolean value.
Boolean literals and logical NOT are evaluated directly. For both `&&` and
`||`, the evaluator evaluates the left operand and then the right operand
before applying the operator; neither operator short-circuits. Errors from
variable lookup, operand evaluation, or overflow are returned to the caller.

## Statement execution and scopes

[`internal/interpreter/statements.go`](../internal/interpreter/statements.go)
executes program statements and sequences in order, stopping at the first
error.

- `skip` has no effect.
- A `let` initializer is evaluated before the variable is declared in the
  current scope.
- Assignment evaluates its value, then updates an existing binding.
- `read` first checks that its target exists, consumes the next input value,
  and assigns it.
- `print` evaluates an arithmetic expression and appends the value to output.
- An ordinary block pushes a scope, executes its ordered statements, and pops
  the scope when finished.
- `if` evaluates the condition and executes only the selected branch block.
- `while` reevaluates its condition before every iteration and executes its
  body as a block each time.

Block cleanup uses deferred scope removal, so a runtime error inside a block
does not leave that block's environment on the stack. Assignments to an outer
binding, consumed input, and accumulated output are held in the runtime and
remain in effect when a block ends. A new body scope for every loop iteration
means declarations local to one iteration do not leak into the next.

## Correspondence with the Operational Semantics

The repository does not contain a separate formal-semantics specification.
This section describes the implementation in the configuration model
`C = <Gamma, I, O>`; compare it with the assignment's supplied rules when
preparing a formal submission. This is an implementation correspondence, not a
proof of semantic correctness.

- **Initial configuration:** `NewRuntime(input)` creates one empty global
  environment, copies the supplied input sequence, and starts with empty
  output.
- **Lookup:** `Runtime.Lookup` searches `Gamma` from the innermost environment
  outward and reports an undeclared-variable error if no binding exists.
- **Declaration:** `Runtime.Declare` inserts into the current environment and
  rejects only a duplicate in that environment. A name already present in an
  outer environment may be shadowed.
- **Assignment:** `Runtime.Assign` updates the nearest existing binding. It
  does not implicitly declare a name.
- **Blocks:** `evalBlock` pushes a fresh environment before executing the
  body and removes it with deferred cleanup afterward, including on an error.
- **Conditionals:** the evaluator evaluates the condition and executes only
  the selected branch. Each branch is represented and executed as a block.
  An omitted `else` has already been normalized by the parser to a block
  containing `skip`.
- **While loops:** the condition is reevaluated on each pass. Each true pass
  calls `evalBlock`, so each body execution gets a fresh scope.
- **Input and output:** `read` consumes the next value only after confirming
  the target variable exists. `print` appends a value to `O`; the CLI displays
  accumulated output after successful execution.
- **Arithmetic:** values are signed 64-bit integers. Addition, subtraction,
  multiplication, division, exponentiation, and negation are checked. Division
  truncates toward zero and rejects zero divisors; exponentiation requires a
  non-negative exponent. Out-of-range results produce an integer-overflow
  error.
- **Errors:** undeclared variables, same-scope duplicate declarations,
  exhausted input, and arithmetic overflow are represented by runtime
  sentinel errors. Lexical and syntax errors include source positions.

## CLI flow

The CLI parses flags and validates comma-separated, non-negative Int64 input
values. It then reads the source file, tokenizes it, parses a `Program`,
constructs the runtime, and invokes `EvalProgram`. The program's output values
are written to standard output only after evaluation succeeds. Argument and
input-format errors return status 2; file, lexical, syntax, runtime, and output
errors return status 1. Errors are written to standard error.

The CLI implementation is in [`cmd/implex/main.go`](../cmd/implex/main.go);
its argument, output, and error behavior is covered by
[`cmd/implex/main_test.go`](../cmd/implex/main_test.go).
