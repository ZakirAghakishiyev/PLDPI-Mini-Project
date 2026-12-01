# IMPlex language reference

This document describes the concrete syntax accepted by the current lexer and
parser, and the behavior implemented by the runtime and interpreter. Concrete
syntax is the source text written in `.imp` files; the AST is the internal
representation produced by parsing it. See
[the implementation guide](IMPLEMENTATION.md) for the architecture and
runtime details.

## Overview

IMPlex is a small imperative language with integer values, input and output,
variable declarations, assignments, scoped blocks, conditionals, and loops.
Its implementation uses signed 64-bit integers. Input supplied to the CLI is
restricted to non-negative values.

## Lexical forms

Keywords are lowercase and case-sensitive:

```text
let read print skip if else while true false
```

An identifier starts with an ASCII letter or `_`; subsequent characters may
also include decimal digits. Examples: `x`, `total`, `balance_1`, `_private`.
An identifier such as `whileCount` is not a keyword.

Integer tokens are sequences of decimal digits. A leading minus is a separate
unary operator, not part of the token. The parser accepts values within the
signed 64-bit range, including `-9223372036854775808`.

Whitespace includes spaces, tabs, carriage returns, and newlines. The language
does not define comments. Unsupported characters are lexical errors; a single
`&` or `|` is invalid because the logical operators are `&&` and `||`.

## Statements

Simple statements end with `;`. A program is an ordered sequence of
statements; braces delimit a block.

```imp
skip;

let total = 10;
total = total + 5;

read total;
print total;

{
    let local = 1;
    print local;
}
```

- `let name = arithmetic-expression;` declares and initializes a variable in
  the current scope.
- `name = arithmetic-expression;` assigns to an already declared variable.
- `read name;` consumes the next input value and assigns it to a declared
  variable.
- `print arithmetic-expression;` appends an integer to the program output.
- `skip;` has no effect.
- `{ statement* }` executes its statements in order in a new lexical scope.

Control flow takes a Boolean condition and a block:

```imp
let total = 12;
if total > 10 {
    print total;
} else {
    print 0;
}

while total > 0 {
    total = total - 1;
}
```

The `else` branch may be omitted. The parser represents an omitted branch as
the equivalent of a block containing `skip`. `if` branches and `while` bodies
must be blocks; braces are not optional.

## Expressions

### Arithmetic

Arithmetic expressions contain integer literals, variable references,
parenthesized arithmetic expressions, unary negation, and binary operations:

```imp
let total = 42;
print 42;
print total;
print -(2 + 3) * 4;
```

Supported arithmetic operators are unary `-`, exponentiation `^`, integer
division `/`, multiplication `*`, addition `+`, and subtraction `-`.
Division truncates toward zero. Exponentiation requires a non-negative
Int64 exponent and uses integer arithmetic; `x ^ 0` is `1`, including
`0 ^ 0`. Division by zero, negative exponents, and results outside the signed
64-bit range produce runtime errors.

### Boolean

Boolean expressions include `true`, `false`, comparisons between arithmetic
expressions, logical negation, conjunction, and disjunction:

```imp
let total = 10;
if (total + 1) >= 10 && !(total == 0) {
    print total;
}
```

Supported comparisons are `==`, `!=`, `<`, `<=`, `>`, and `>=`. Supported
logical operators are `!`, `&&`, and `||`. Chained comparisons such as
`1 < 2 < 3` are rejected; combine comparisons with Boolean operators instead.

## Compact grammar

The following grammar sketches the syntax parsed by
[`internal/parser/parser.go`](../internal/parser/parser.go). Expression and
statement order within a program or block is preserved.

```ebnf
program          = { statement } ;
statement        = "skip" ";"
                 | "let" identifier "=" arithmetic ";"
                 | identifier "=" arithmetic ";"
                 | "read" identifier ";"
                 | "print" arithmetic ";"
                 | block
                 | "if" boolean block [ "else" block ]
                 | "while" boolean block ;
block            = "{" { statement } "}" ;

arithmetic       = product { ("+" | "-") product } ;
product          = unary { ("*" | "/") unary } ;
unary            = "-" unary | power ;
power            = arithmetic-primary [ "^" unary ] ;
arithmetic-primary
                 = integer | identifier | "(" arithmetic ")" ;

boolean          = disjunction ;
disjunction      = conjunction { "||" conjunction } ;
conjunction      = negation { "&&" negation } ;
negation         = "!" negation | boolean-primary ;
boolean-primary  = "true" | "false" | comparison | "(" boolean ")" ;
comparison       = arithmetic comparison-operator arithmetic ;
comparison-operator
                 = "==" | "!=" | "<" | "<=" | ">" | ">=" ;
```

Parentheses can enclose either arithmetic or Boolean expressions; the parser
uses the syntax inside them to distinguish the context. Identifiers and
integer literals follow the lexical rules above. The grammar is a compact
description of accepted constructs, not a separate formal specification.

## Operator precedence and associativity

The parser groups operators in this order, from highest to lowest:

| Level | Operators | Associativity / behavior |
| --- | --- | --- |
| Arithmetic power | `^` | Right-to-left. |
| Arithmetic unary | `-` | Prefix; lower precedence than `^`. |
| Arithmetic multiplicative | `*`, `/` | Left-to-right. |
| Arithmetic additive | `+`, `-` | Same precedence; left-to-right. |
| Comparison | `==`, `!=`, `<`, `<=`, `>`, `>=` | Cannot be chained. |
| Boolean unary | `!` | Prefix; applies to a Boolean primary, including a comparison. |
| Boolean conjunction | `&&` | Left-to-right; higher precedence than `||`. |
| Boolean disjunction | `||` | Left-to-right. |

Unary negation binds less tightly than exponentiation, which binds more tightly
than multiplication and division. Thus `-2 ^ 2` groups as `-(2 ^ 2)`,
`(-2) ^ 2` groups as `(-2) ^ 2`, `2 ^ 3 ^ 2` groups as
`2 ^ (3 ^ 2)`, `2 + 3 * 4` groups as `2 + (3 * 4)`, and `a - b - c`
groups as `(a - b) - c`. Comparisons bind more tightly than `!`, so `!a < b`
means `!(a < b)`. Parentheses can make grouping explicit.

Both operands of `&&` and `||` are evaluated from left to right. These
operators do **not** short-circuit: an error while evaluating the right operand
is reported even if the left operand alone would determine the Boolean result.

## Scoping and variable lookup

Every explicit block creates a scope. The `then` and `else` branches and each
execution of a `while` body also run as blocks.

```imp
let balance = 100;

{
    let balance = 50;
    let bonus = 20;
    print balance + bonus;
}

print balance;
```

This prints `70` and then `100`. Within the block, the inner `balance`
shadows the outer one. Lookup searches from the innermost active scope
outward, so `balance + bonus` uses `50 + 20`. When the block ends, its
declarations disappear and the outer `balance` is visible again. Assignment
updates the nearest existing declaration, so an assignment inside a block can
change an outer variable if it has not been shadowed. Each loop-body execution
gets a fresh scope; declarations in one iteration do not carry into the next.

The repository's example demonstrating this feature is
[`examples/scoping.imp`](../examples/scoping.imp). The task description also
uses the name `scope-shadowing.imp`, but that file does not exist in this
checkout.

## Input and output

The CLI accepts input values using `-input`, as comma-separated non-negative
decimal integers. Values are consumed in order by `read`; a program may omit
the flag if it performs no reads. An empty or whitespace-only `-input` value
is treated as no supplied values. Empty elements inside a nonempty list,
negative values, signs, non-digits, and values above `9223372036854775807` are
rejected.

For example:

```powershell
go run ./cmd/implex -file examples/addition.imp -input 5,7
```

The `addition.imp` program reads two values and prints their sum:

```text
12
```

Each `print` appends an integer to the runtime output sequence. The CLI writes
the sequence to standard output, one value per line, after the program
finishes successfully. If execution fails, accumulated output is not printed
by the CLI.

## Runtime errors and numeric limits

The implementation reports errors for:

- Reading or assigning an undeclared variable.
- Declaring a duplicate name in the same scope.
- Reading when no input remains.
- Invalid source characters or invalid syntax.
- Integer literals or arithmetic results outside the signed 64-bit range.

The runtime uses signed 64-bit integers. Addition, subtraction,
multiplication, division, exponentiation, and negation are checked for
overflow. Division by zero and negative exponents are runtime errors. Input is more
restrictive than runtime arithmetic: the CLI accepts only non-negative
Int64 values, although programs can produce negative values through arithmetic.
Lexer and parser errors include line and column information. Runtime errors
currently report the error category and variable/value context where
available, but do not attach the AST source span.

There is no modulo, comment, string, function, array, or user-defined-type
syntax in the current implementation.
