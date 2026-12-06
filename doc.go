// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package tools contains the GO-NETCORE project scaffolding module.
//
// The executable entry point is github.com/go-netcore/tools/cmd/nctool. The
// command creates a runnable API application by default or an MVC/View
// application with -view. Generated projects contain their own Go module,
// application configuration, startup code, sample controllers, and tests-ready
// project layout.
//
// This module is a command-line project generator. It does not provide a web
// server, routing runtime, dependency-injection container, or application
// framework; generated projects depend on the corresponding GO-NETCORE modules
// directly.
//
// # Requirements
//
// Go 1.21 or later and github.com/go-netcore/clix v0.9.5, core v1.0.2, and
// ginject v1.0.1 or compatible versions are required.
//
// # Installation and quick start
//
// After release, install the command from its package path:
//
//	go install github.com/go-netcore/tools/cmd/nctool@latest
//
// From a source checkout, run:
//
//	go install ./cmd/nctool
//
// Generate and run an API project:
//
//	nctool init -n myapp
//	cd myapp
//	go mod tidy
//	go run .
//
// Use nctool help and nctool init -h for command and option help.
//
// # Core objects
//
// The main package in cmd/nctool wires clix, ginject, and the internal command
// handlers. internal.InitHandler validates the project name, renders embedded
// templates into a same-directory staging path, and publishes the completed
// project atomically. internal.ProgressHandler renders synchronized progress
// updates while generation is running.
//
// # Lifecycle and concurrency
//
// One process invocation runs one command and exits. Generation writes only to
// the target directory and removes staging output on failure. Command handlers
// and progress state must not be reused across concurrent invocations; the
// provided command service serializes its registered command table but callers
// remain responsible for handler-level isolation.
package tools
