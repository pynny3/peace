# Peace Language Specification

**Status:** Core specification for the current Go implementation  
**Version:** 0.2  
**Last updated:** 2026-11-30

This document defines the language core that is currently represented by the Go
implementation in [peace.go](peace.go), [lexer/lexer.go](lexer/lexer.go),
[parser/parser.go](parser/parser.go), and
[evaluator/evaluator.go](evaluator/evaluator.go).

The older Lisp sketches and experiments have been archived under
[archive/lisp](archive/lisp) and are not the source of truth for the language
definition.

## 1. Goals

Peace is a small experimental language whose initial target is a minimal
integer language for:

- variable assignment
- integer arithmetic
- printing values
- basic runtime type validation

The implemented core intentionally excludes general functions, control flow,
scopes, and concurrency. The line-oriented interpreter additionally supports
the limited string and cryptographic expressions described in section 5.8.

## 2. Source Model

A Peace program is a sequence of newline-delimited statements.

- Blank lines are ignored.
- A line whose first non-whitespace character is `;` is ignored as a comment.
- Each statement is evaluated in source order.
- A program shares one global environment across statements.

The canonical example is:

```peace
set x = 10 : type integer
print x
print (+ x 5)
```

## 3. Lexical Conventions

The current Go lexer recognizes the following tokens:

- identifiers
- integer literals
- keywords: `set`, `print`, `type`, `if`, `else`, `let`
- operators: `+`, `-`, `*`, `/`, `=`, `(`, `)`, `{`, `}`, `[`, `]`, `,`, `.`, `:`
- comments beginning with `;` and continuing to the end of the line
- whitespace

Rules:

- Identifiers begin with an ASCII letter or `_`.
- Subsequent identifier characters may include ASCII letters, digits, or `_`.
- Integer literals are decimal digits only.
- Keywords are recognized when the identifier text matches a reserved keyword.
- Unknown characters produce an illegal token error.

## 4. Grammar

The implemented core grammar is:

```ebnf
program          = { statement } ;
statement        = set-statement | print-statement ;
set-statement    = "set", identifier, "=", expression,
                   [ ":", "type", "integer" ] ;
print-statement  = "print", expression ;
expression       = integer | identifier | addition-expression ;
addition-expression = "(", "+", expression, expression, ")" ;
identifier       = letter-or-underscore, { letter-or-underscore | digit } ;
integer          = [ "-" ], digit, { digit } ;
```

This is the grammar implemented by the current Go parser.

## 5. Runtime Semantics

### 5.1 Variables

- A variable is introduced by `set name = expression`.
- Variable names are case-sensitive.
- A variable must be previously bound before it is read.
- Reading an unbound variable is an error.

### 5.2 Assignment

The statement:

```peace
set x = 10
```

evaluates the right-hand expression and stores the result in the environment under
`x`.

### 5.3 Type Annotation

The annotation:

```peace
: type integer
```

is optional. If present, the assigned value must be an integer. If the runtime
value is not an integer, assignment fails with an error and the environment is
left unchanged.

The lexer/parser AST implementation recognizes only `integer`; the line-oriented
interpreter also accepts `string` annotations for string values.

### 5.4 Printing

The statement:

```peace
print expr
```

evaluates `expr` and writes its value to standard output followed by a newline.

### 5.5 Expressions

The currently implemented expression forms are:

- integer literal
- string literal in the line-oriented interpreter
- variable reference
- binary arithmetic: `(+ left right)`, `(- left right)`, `(* left right)`, `(/ left right)`
- `encrypt(string)` and `decrypt(string)` in the line-oriented interpreter

Examples:

```peace
10
x
(+ x 5)
(- x 3)
(* x 2)
(/ x 4)
"plain text"
encrypt("plain text")
```

### 5.6 Reassignment

A variable may be assigned more than once in the same environment. Reassignment
updates the existing binding rather than creating a second scope.

Example:

```peace
set x = 10
set x = 20
print x
```

This evaluates to `20`.

### 5.7 Evaluation Order

Evaluation occurs from left to right within each binary expression, and
statements execute in source order.

### 5.8 Cryptographic Expressions

The line-oriented interpreter supports `encrypt(value)` and
`decrypt(value)`. Each function requires a string argument and returns a
string; other argument types fail before the cryptographic operation is
performed. Both functions require a 32-byte AES-256 key supplied outside the
Peace source. `NewInterpreterWithKey` accepts key bytes directly, and the CLI
reads standard-base64 key material from `PEACE_ENCRYPTION_KEY`. The underlying
cryptographic API is in the importable `peace/crypt` package.

Encryption uses AES-256-GCM with a fresh nonce from the system random source.
The versioned `peace:v1:` ciphertext includes the nonce and authenticated
ciphertext. Decryption rejects unsupported formats, malformed data, wrong keys,
and tampering. `GenerateKey` produces a random 32-byte key. Do not use
human-readable passwords as keys or commit keys or plaintext to source control.
Environment variables may be exposed by process or deployment tooling;
production deployments should use an appropriate secret-management mechanism.
Decrypted values are available in process memory.

These are runtime interpreter operations. Peace does not currently generate
Go source or offer compile-time encryption.

## 6. Errors

The implementation must fail fast on the following conditions:

- malformed syntax
- unknown statement
- missing variable
- unsupported expression form
- invalid type annotation
- illegal token

The error message format is not yet standardized beyond the current Go runtime,
but the error must be reported to the caller and must not silently continue with
an invalid program.

## 7. Non-Goals for the Current Core

The following features are intentionally out of scope for the current language
core and are not part of the implemented semantics:

- local scopes
- function definitions
- strings in the lexer/parser AST
- booleans
- comparison operators
- loops
- imports
- modules
- general cryptographic primitives beyond the interpreter's AES-GCM expressions
- editor integration
- automatic code generation to Go

These features may be specified in later versions after the core language is
stable.

## 8. Implementation Status

| Area | Status |
| --- | --- |
| Lexical analysis | Implemented in Go |
| Parsing | Implemented for the current core grammar |
| Evaluation | Implemented for integer/string values, variables, arithmetic, and encryption expressions |
| Type annotation | Implemented for `: type integer` and line-interpreter `: type string` |
| Program execution | Implemented through the Go interpreter |
| Lisp experiments | Experimental only |
| Cryptography | AES-256-GCM expressions in the line-oriented interpreter |
| Editor integration | Not implemented |

This specification reflects the language as currently implemented by the Go
source files and should be treated as the authoritative definition for the
initial language core.
