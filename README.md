# semvertool

Compare, validate and increment [semver](https://semver.org/)-compliant version numbers.

## Commands

### Comparison

These commands all follow the pattern `semvertool <op> <v1> <v2>`, where `op` is one of:

- `eq`: `v1` and `v2` are equal
- `ne`: `v1` and `v2` are different (not equal)
- `lt`: `v1` precedes `v2` (less than)
- `le`: `v1` precedes or is equal to `v2` (less or equal)
- `gt`: `v1` succeeds `v2` (greater than)
- `ge`: `v1` succeeds or is equal to `v2` (greater or equal)

Exit status:

- 0: the comparison is true
- 1: the comparison is false
- 2: incorrect arguments provided (e.g., too few or too many)
- 3: any of the provided versions is not a valid semver

### Validation

This command can be called with one or more version numbers: `semvertool valid <v1> [<v2>...]`.

Exit status:

- 0: all provided versions are valid
- 1: at least one version is not a valid semver
- 2: incorrect arguments provided (e.g., none)

### Incrementing

Invocation: `semvertool inc [--patch | --minor | --major] <version>`

Options:

- `--patch`: increment the patch version. This is the default operation.
- `--minor`: increment the minor version and reset the patch version to 0
- `--major`: increment the major version and reset the minor and patch versions to 0

These three options are mutually exclusive.

Exit status:

- 0: operation succeeded
- 2: incorrect arguments provided (e.g., no version or mutually exclusive options provided)
- 3: the provided version is not a valid semver

### Sorting

This command can be called in the following ways:

- `semvertool sort <v1> [<v2>...]`
- `<print-versions-one-per-line> | semvertool sort`

Exit status:

- 0: operation succeeded
- 3: any of the provided versions is not a valid semver

## Common options

All commands:

- `-h`, `--help`: show help for command or list of commands if none provided
- `-q`, `--quiet`: do not output error messages to stderr

Commands that output version numbers:

- `--strip-prefix`: remove the initial `v` from version(s) if present
- `--add-prefix`: insert `v` at the beginning of version(s) if absent

These two options are mutually exclusive.

## Examples

- Compare equal: `semvertool eq 1.2.3 1.2.3` (exit 0)
- Compare less-than: `semvertool lt 1.2.3 1.2.4` (exit 0)
- Validate multiple: `semvertool valid 1.0.0 v2.3.4` (exit 0)
- Increment patch: `semvertool inc --patch 1.2.3` prints `1.2.4`
- Increment minor with prefix: `semvertool --add-prefix inc --minor 1.2.3` prints `v1.3.0`
- Sort from stdin: `printf "2.0.0\n1.0.0\n" | semvertool sort`

## Build & test

- Build: `go build -o semvertool ./cmd`
- Test: `go test ./...`
- Format: `gofmt -w .`

## Exit codes summary
- 0: success / comparison true
- 1: comparison false or validation failed
- 2: incorrect arguments or flag misuse
- 3: invalid semver input

## Contributing

Contributions welcome. Run tests and linters locally before opening a PR.
