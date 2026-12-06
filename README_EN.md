# GO-NETCORE Project Scaffold nctool

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/tools/cmd/nctool.svg)](https://pkg.go.dev/github.com/go-netcore/tools/cmd/nctool)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/tools/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/tools.svg?style=flat-square)](https://github.com/go-netcore/tools/tags)

<div align="left">

[中文](README.md) | English

</div>

`nctool` is the GO-NETCORE project scaffold for generating runnable API or MVC/View applications. The module path is `github.com/go-netcore/tools`, and the command entry point is `cmd/nctool`.

## Requirements

- Go 1.21 or later.
- The current directory must be writable, and the target project directory must not already exist.
- Generated applications default to the production environment; use `GNC_ENVIRONMENT=development` for local development.

## Installation

After release, install the command from its module package path:

```bash
go install github.com/go-netcore/tools/cmd/nctool@latest
```

For development from a source checkout:

```bash
go install ./cmd/nctool
```

Ensure `$(go env GOPATH)/bin` or `GOBIN` is on `PATH`, then run:

```bash
nctool help
```

## Quick Start

Generate a basic API application:

```bash
nctool init -n myapp
cd myapp
go mod tidy
go run .
```

Generate an MVC/View application with pages and static assets:

```bash
nctool init -n myapp -view
```

Show command and option help:

```bash
nctool help
nctool init -h
```

## Commands

| Command | Description |
| --- | --- |
| `nctool init -n <name>` | Create an API application in the current directory |
| `nctool init -n <name> -view` | Create an application with page views and static assets |
| `nctool help` | List available commands |
| `nctool init -h` | Show help for `init` options |

`-n` is required. Project names cannot be empty, absolute paths, or contain path separators, `..`, whitespace, NUL, or Windows reserved names.

## Generated Content

- The base application includes `main.go`, `go.mod`, `app.json`, `internal/startup.go`, a user controller, and data models.
- `-view` additionally generates HomeController, `views/home/index.html`, CSS, JavaScript, and favicons.
- Generation writes into a same-directory staging path and publishes atomically only after every template succeeds; failures do not leave partial projects.
- A project-specific JWT key is generated at initialization. Production deployments should override it with `GNC_JWT_SIGNING_KEY`.
- Demo credentials come from `GNC_DEMO_USERNAME` and `GNC_DEMO_PASSWORD`; demo login is disabled when they are unset.

## Development and Verification

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
go install ./cmd/nctool
```

The module root has no `package main`; the correct install target is `github.com/go-netcore/tools/cmd/nctool`.

## License

This project is licensed under the [Apache License 2.0](LICENSE).
