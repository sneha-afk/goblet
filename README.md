# goblet
package for go utils

## prerequisites

- **Go version**: as with the official [release policy](https://go.dev/doc/devel/release#policy), support three major versions at a time.
    - Lowest tested was 1.24 in May 2026

## download

```bash
go get github.com/sneha-afk/goblet@latest
```

Or to get a specific version:
```bash
go get github.com/sneha-afk/goblet@v0.1.0
```

## development

Uses [go-task](https://taskfile.dev/) at the root of the repo
```bash
# To download only for this project
go get -tool github.com/go-task/task/v3/cmd/task@latest
# Get list of available tasks
task --list
```

## ai disclosure

The following list implementation ideas or concepts that were AI-assisted. Most, if not all, code
was manually written and validated.

- "Builder" concept for options in the `retry` package: mutating a configuration object via options-as-functions

