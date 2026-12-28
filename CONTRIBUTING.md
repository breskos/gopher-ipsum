# Contributing

Thanks for your interest in gopher-ipsum! Bug reports, ideas and pull requests
are welcome.

## Reporting bugs

Please open an [issue](https://github.com/breskos/gopher-ipsum/issues) and
include:

- the formula you evaluated,
- the result you got and the result you expected,
- your Go version (`go version`) and the gopher-ipsum version.

## Pull requests

1. Fork the repository and create a branch from `main`.
2. Make your change. Keep the library free of dependencies outside the Go
   standard library.
3. Add tests. Bug fixes need a test that fails without the fix.
4. Run the checks locally:

   ```sh
   make check   # gofmt, go vet, golangci-lint, go test -race
   ```

5. Add an entry to the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md).
6. Open the pull request and describe what it changes and why.

## Coding guidelines

- Format with `gofmt`; the code must pass `golangci-lint run` with the
  repository's configuration.
- Every exported identifier has a doc comment.
- Errors returned by the library are `*ipsum.Error` values wrapping one of the
  sentinel errors; the library never panics on user input and never calls
  `os.Exit`.
- Keep the public API small. Please open an issue before adding new exported
  functions or types.

## License

By contributing you agree that your contributions are licensed under the
[Apache License 2.0](LICENSE).
