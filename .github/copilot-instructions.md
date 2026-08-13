# Copilot Instructions for semvertool

## Project Overview

**semvertool** is a CLI tool for comparing, validating, and incrementing semantic versioning (semver) compliant version numbers. It's written in Go and provides commands for:

- **Comparison**: `eq`, `ne`, `lt`, `le`, `gt`, `ge` operations between version pairs
- **Validation**: Check if one or more versions comply with semver spec
- **Incrementing**: Bump major, minor, or patch versions
- **Sorting**: Sort multiple versions in ascending order

See README.md for detailed command documentation and exit status codes.

## Build & Test

### Building

```bash
go build -o semvertool ./cmd/main.go
# or just
go build
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/semver

# Run a specific test
go test -run TestCompare ./internal/semver
```

### Linting

```bash
# Format code
go fmt ./...

# Apply automated Go fixes and modernizations
# (checks for language upgrades, deprecated patterns, and simple rewrites)
go fix ./...

# Lint with golangci-lint (if installed)
golangci-lint run
```

## Architecture

### Directory Structure (to be implemented)

- `cmd/main.go` - Entry point, CLI argument parsing
- `internal/semver/` - Core semver comparison, parsing, and validation logic
  - `parser.go` - Parse version strings into structured versions
  - `compare.go` - Version comparison functions
  - `increment.go` - Version bumping logic
- `internal/cli/` - CLI output formatting and flags handling
- `pkg/version/` - Public version API (if needed for external use)

### Key Concepts

1. **Version Representation**: Parse "v1.2.3" into major, minor, patch components for comparison
2. **String Prefix Handling**: `--strip-prefix` and `--add-prefix` flags allow flexible "v" prefix handling
3. **Stdin Support**: The `sort` command accepts versions from stdin (one per line)
4. **Exit Codes**: Specific codes indicate success, failure, invalid input, or invalid semver:
   - 0 = success/true
   - 1 = comparison false / validation failed
   - 2 = bad arguments
   - 3 = invalid semver

## Go Conventions

- Follow [Effective Go](https://golang.org/doc/effective_go) style guide
- Use `error` type for error handling; avoid panics in library code
- Place CLI-specific code in `cmd/`, reusable logic in `internal/`
- Write table-driven tests for comparison functions
- Use `testing` package; keep tests in `*_test.go` files alongside implementation
- Prefer explicit error handling over silent failures

## Command Parsing Pattern

- Use the Cobra framework (github.com/spf13/cobra) for subcommands, flag parsing, help generation, and shell completion.
- Install & scaffold (recommended):

```bash
# install the cobra CLI tool
go install github.com/spf13/cobra-cli@latest

# initialize the project (set module path)
cobra-cli init --pkg-name github.com/adsr303/semvertool

# add subcommands
cobra-cli add compare
cobra-cli add valid
cobra-cli add inc
cobra-cli add sort
```

- Code layout: keep `cmd/root.go` for the root command and one `cmd/<name>.go` per subcommand. Implement command logic in `RunE` and return errors (let main map errors to exit codes).
- Flags: Use PersistentFlags for global flags (e.g., `--quiet`, `--strip-prefix`) and command Flags for command-specific options.
- Testing: Export subcommand handlers where practical so unit tests can invoke handlers without executing the CLI binary.
- Keep main.go minimal: call `cmd.Execute()` and translate returned errors into the appropriate exit codes described in the README.

## Common Patterns

### Input Validation
- Check argument count early, exit with code 2 if incorrect
- Validate semver format, exit with code 3 if invalid
- Report validation errors to stderr unless `--quiet` is set

### Version Comparison
- Comparison operators should handle pre-release versions per semver spec
- Return results via exit code (0 = true, 1 = false) for comparison commands

### Output Formatting
- Version output: Include `v` prefix handling via flags
- Preserve formatting for ease of piping in scripts
- Error messages to stderr, results to stdout

## Testing Strategy

Table-driven test pattern for semver comparisons:

```go
tests := []struct {
    v1, v2   string
    expected bool
}{
    {"1.0.0", "1.0.0", true},
    {"1.0.1", "1.0.0", false},
    // ...
}
for _, tt := range tests {
    // test logic
}
```
