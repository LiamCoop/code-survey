# code-survey

`code-survey` is a local-first static code analyzer / code intelligence platform.

The goal is to run analysis against a codebase and derive useful information about its internal structure, dependencies, symbols, definitions, references, and architectural boundaries.

## Product Goals

The initial focus is:

- symbol indexing
- finding references
- finding definitions
- code navigation
- lexical code search
- semantic code search
- dependency analysis
- graph-based exploration of code structure

Longer term, `code-survey` should produce a useful graph representation of a codebase that can be explored by humans and queried by tools/agents.

## Local-first Design

A major goal of this project is to keep analysis local to the user’s machine.

Many teams are sensitive about source code, IP, credentials, and internal architecture. `code-survey` should avoid requiring users to upload their codebase to an external service.

## Architectural Boundary Awareness

Traditional code intelligence tools work well within a language/runtime boundary, but they often fall short across application boundaries.

For example:

- HTTP endpoints
- gRPC services
- message queues
- database boundaries
- generated clients
- OpenAPI / protobuf contracts
- RPC-style SDKs

In many systems, relationships are encoded through shared types, request/response schemas, generated clients, route conventions, or protocol definitions rather than direct in-process symbol references.

`code-survey` should eventually understand and tag these relationships so that the graph can represent more than direct imports and symbol references.

## Tagging and Metadata

The project should support a semantic tagging layer over generated code intelligence data.

Examples:

- `boundary:http`
- `boundary:grpc`
- `boundary:database`
- `boundary:queue`
- `layer:controller`
- `layer:service`
- `layer:repository`
- `concern:auth`
- `concern:observability`

Tags may come from:

- static heuristics
- configuration files
- inline annotations
- generated metadata
- manual user input

## Non-goals for the MVP

The MVP does not need to fully understand every language or framework.

Prefer a small, useful, local-first implementation over a broad but shallow platform.

Avoid building a full hosted Sourcegraph-style ecosystem initially. The first useful version should be able to index a local repo and provide meaningful code navigation, search, and graph exploration.

## Initial Language Target

The initial implementation will be written in Go, and Go should also be the first language target for analysis.

This allows the project to dogfood itself: `code-survey` can analyze its own repository as the first real-world test case.

For the Go analyzer, prefer using the Go toolchain and `golang.org/x/tools` packages instead of custom parsing where possible.

Initial Go analysis should focus on:

- packages
- files
- imports
- exported symbols
- symbol definitions
- symbol references
- function/method declarations
- interface definitions
- call relationships where practical

The project should use its own codebase as a reference implementation and fixture for validating the analyzer.

## Issue Tracking / Ticketing

This project uses `beads` for issue tracking.

Any time work is broken down into tickets, use `beads` to manage those tickets.

## Agent Guidance

When working in this repo:

- prefer small, incremental changes
- create or update `beads` tickets for planned work
- keep the project local-first by default
- avoid introducing hosted/cloud dependencies unless explicitly requested
- document assumptions about language support and indexing limitations
- prefer extensible adapters over hard-coding one language or framework too deeply
