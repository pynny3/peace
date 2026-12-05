# Contributing to Peace

Thanks for helping improve Peace. The project is an early prototype, so small,
focused changes with clear tests and documentation are especially helpful.

## Get started

You need Git and Go 1.22 or later. Clone the repository, then run the checks
from its root:

```sh
git clone https://github.com/pynny3/peace.git
cd peace
go vet ./...
go test ./...
go run . hello.peace
```

The test and vet commands are also run automatically for pushes to `main` and
pull requests.

## Make a change

1. For a substantial or user-visible change, open an issue first to discuss the
   approach.
2. Keep the change focused, and add or update tests for behavior you change.
3. Update the [README](../README.md) or [language specification](../SPEC.md)
   when documented behavior or the language specification changes.
4. Run `go vet ./...` and `go test ./...` before opening a pull request.
5. Open a pull request with a concise explanation of what changed, why it is
   useful, and how you verified it.

The pull request template provides a checklist for reviewers and contributors.

## Security and cryptography

Never include encryption keys, credentials, or real sensitive data in source
code, tests, examples, issues, or pull requests. Use generated test-only values.
The cryptographic features are experimental; passing tests does not constitute
a security review or make the implementation suitable for protecting
production data.
