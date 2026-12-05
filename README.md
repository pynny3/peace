# Peace

Peace is an experimental programming-language project. The repository explores
a small `.peace` language, a Common Lisp-hosted interpreter, and the idea of
generating Go code for cryptographic operations.

The project is at an early prototype stage. A small Go interpreter supports
the initial syntax in `hello.peace` and the limited cryptographic expressions
described below. The Lisp experiments and Go code generation are not integrated
into the active interpreter.

## Example

The intended starter syntax is shown in [`hello.peace`](./hello.peace):

```peace
set x = 10 : type integer
print x
print (+ x 5)
print (- x 3)
print (* x 2)
print (/ x 4)
```

Run the example with Go:

```sh
go run . hello.peace
```

The interpreter also starts an interactive REPL when run without a file:

```sh
go run .
```

## Project Status

| Component | Status |
| --- | --- |
| Language design | Draft; see [`SPEC.md`](./SPEC.md) |
| Go interpreter | Supports integer/string values, variables, re-assignment, arithmetic, printing, and runtime type checks |
| Lisp interpreter | Experimental sketch in `p.lisp`; not a complete implementation |
| Go lexer and parser | Tokenize and parse the core arithmetic syntax into an AST; the interpreter uses the same expression model |
| Go code generation | Planned; no working integrated compiler |
| Cryptography | AES-256-GCM `encrypt`/`decrypt` expressions; requires an external 32-byte key |
| Editor integration | No Peace-specific syntax highlighting or language extension |

The Go interpreter can run the initial `.peace` syntax shown above. The Lisp
files require a Common Lisp implementation and remain experimental.

## Repository Guide

- [`SPEC.md`](./SPEC.md) - Current core language specification for the Go
  implementation.
- [`hello.peace`](./hello.peace) - Example of the supported surface syntax.
- `archive/lisp/` - Archived Lisp experiments and design sketches; not part of
  the active language implementation.
- `lexer/` and `parser/` - Go packages for tokenizing and parsing the core
  syntax used by the interpreter.
- `evaluator/` - Go package for evaluating the expression AST.
- `peace.go` - The active Go interpreter for the initial Peace language core.
- `crypt/` - Reusable AES-256-GCM encryption, decryption, and key generation.
- `tests/` - Current Go regression tests for the implemented core behavior.

## Encryption

The interpreter accepts string literals and the expressions `encrypt(string)`
and `decrypt(string)`. Supply a randomly generated 32-byte key outside the
Peace source; for the command-line interpreter, set
`PEACE_ENCRYPTION_KEY` to its standard-base64 encoding. The `peace/crypt`
package provides `GenerateKey`, `Encrypt`, and `Decrypt`; the interpreter can
be configured directly with `NewInterpreterWithKey`.

Ciphertexts use AES-256-GCM with a fresh random nonce and authentication. A
wrong key, altered ciphertext, invalid type, or missing key returns an error.
Keep keys and plaintext out of source files and version control. Environment
variables may be exposed by process or deployment tooling; use a suitable
secret-management system, especially in production. Decrypted values exist in
process memory and can be revealed if printed. This is runtime interpretation,
not compile-time encryption; the project does not currently have a
Peace-to-Go compiler.

## Development Direction

A useful next milestone is to connect the existing Go lexer and parser to a
testable evaluator for the syntax in `hello.peace`:

1. Evaluate the AST produced by the parser and test the behavior.
2. Keep the parser AST and interpreter semantics aligned.
3. Only then add a Go backend that consumes the same AST.

The cryptographic built-ins are a limited runtime feature and are not part of
the lexer/parser pipeline yet. Do not treat successful local tests as a
substitute for a security review or an operational key-management plan.

## Contributing

See [`.github/CONTRIBUTING.md`](./.github/CONTRIBUTING.md) for setup and
contribution guidance. Before opening a pull request, run `go vet ./...` and
`go test ./...`; these checks also run in GitHub Actions.

## License

This project is licensed under the [MIT License](./LICENSE).
