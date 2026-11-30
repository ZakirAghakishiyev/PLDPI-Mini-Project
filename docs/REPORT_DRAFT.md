# IMPlex: An Imperative Language and Interpreter

- **Language:** IMPlex
- **Author:** [Add author name]
- **Student ID:** [Add student ID]
- **Module:** [Add module name]
- **Repository URL:** [Add the repository URL; no remote is configured in this checkout.]
- **Submission commit:** [Fill in the final submission commit hash.]

## Informal language description

IMPlex is a small imperative language implemented in Go. A program is an
ordered sequence of statements: declarations, assignments, input, output,
`skip`, blocks, conditionals, and while loops. Arithmetic expressions use
signed 64-bit integers; Boolean expressions use comparisons and logical
operators.

The language supports lexical block scopes and variable shadowing. `read`
consumes non-negative integer input supplied to the interpreter, while `print`
adds an integer to the program's output. The implementation is intended as an
educational interpreter, not a general-purpose language.

## Literature review

**To complete:** Provide the academic paper or other approved source selected
for this assignment, its full citation, and notes from reading it. The source
and its content were not supplied with this task, so this draft does not
summarize or attribute claims to an unread work. Add the reviewed source and
explain how its relevant ideas relate to IMPlex before submission.

## Formal syntax and semantics

The implemented concrete syntax has semicolon-terminated simple statements,
braced blocks, `if`/`else`, and `while`. Arithmetic supports unary negation,
multiplication, addition, and subtraction. Boolean expressions support
integer comparisons, `!`, `&&`, and `||`; chained comparisons are rejected.
The parser applies arithmetic and Boolean precedence and builds a typed AST.

The runtime can be described by a configuration `C = <Gamma, I, O>`: an
environment stack, remaining input, and accumulated output. Evaluation begins
with one empty global environment, the supplied input sequence, and empty
output. Lookup and assignment search from the innermost scope outward;
declaration rejects a duplicate in the current scope. Blocks push a scope and
remove it on exit. A loop reevaluates its condition and executes its body in a
fresh block scope for each iteration. `read` consumes the next input value;
`print` appends to output. Arithmetic is checked against signed 64-bit limits.

## Implementation and operational correspondence

The interpreter pipeline is source text, lexer tokens, parser-produced AST,
then evaluation using the runtime. The runtime keeps environments, input, and
output; the evaluator applies statements and expressions to this state.
Lexical and syntax errors include source positions. Runtime errors include
undeclared variables, same-scope duplicate declarations, exhausted input, and
integer overflow.

These implementation choices correspond to the runtime configuration
description above: declarations and assignments use the environment stack,
blocks delimit environment lifetime, input and output update their respective
sequences, and loops repeatedly evaluate the condition. This is a summary of
the implemented behavior, not a formal proof. The repository does not include
a separate formal-semantics specification; compare this account with the
assignment's supplied rules before final submission.

## Distinctive feature: lexical shadowing

The repository's example is [`examples/scoping.imp`](../examples/scoping.imp).
It declares `balance` as `100`, then declares another `balance` as `50` inside
a block, along with `bonus = 20`. Inside the block, the inner declaration
shadows the outer one, so `print balance + bonus;` outputs `70`.

After the block, its local declarations are no longer in scope. The outer
`balance` remains unchanged, so the final print outputs `100`. The verified
output is therefore `70` followed by `100`. The task description also names
`scope-shadowing.imp`; the actual file in this checkout is `scoping.imp`.

## Reflection on AI use and collaboration

AI assistance was used during interpreter development and to prepare this
documentation. For this documentation task, the source files, tests, and
examples were inspected, and the documented example commands were run. I still
need to review this draft, confirm that I can explain the implementation in my
own words, and add an accurate account of any other tools or collaboration
required by the assignment before submitting it. No collaboration with other
students is asserted here.
