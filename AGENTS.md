# AGENTS.md

Instructions for AI agents and contributors working in this repository.

## Language

- Code, comments, commit messages, issues and documentation are in English.
- Communication with the maintainer is in the language of the conversation.

## Repository layout

- `src/kit` is the base Go module: CAS, KV, models, shared building blocks.
  It must not depend on any other module in this repository.
- `src/api` is the product backend API (not OCI) and OCI Distribution server.
- `src/client` is the Go client for the product API.
- `src/ctl` is the controller and installer.
- Every `src/<module>` is its own Go module and is listed in the root `go.work`.
- Every module exposes its public surface through `public.go`.
  Do not add exported identifiers outside `public.go` that consumers need.
- `docs/` contains Markdown documentation and ADRs. `docs/schemes/` contains draw.io
  sources. Mermaid is not used.

## Go style

- Go 1.25. Use `go.work` at the root for local development.
- Receiver name is always `r`.
- Prefer `net/http` semantics and `chi` for routing.
- Immutability: do not mutate shared state in place.
- Handle every error explicitly. No silent error swallowing.
- Validate all external input at system boundaries.
- No comments unless they explain why (hidden constraint, workaround,
  non-obvious invariant).
- Keep files focused: roughly 200-400 lines typical, 800 maximum.

## Testing

- Table-driven tests, Arrange-Act-Assert, descriptive test names that state the
  behavior under test.
- Coverage target is at least 80% per module.
- Storage implementations share a common suite: `src/sdk/kv/kvtest` and
  `src/sdk/cas/castest`. Add every new storage implementation to the suite.
- Registry handlers are tested with `httptest` against real BoltDB and
  filesystem storage in a temporary directory.
- The conformance suite runs against the built registry binary in CI.

## Conformance

- Target is OCI Distribution Specification 1.1 with all four categories:
  Pull, Push, Content Discovery, Content Management.
- The conformance configuration is `oci-conformance.yaml` in the repository
  root. Do not change it without updating the conformance task.
- Do not disable or skip conformance tests to make a run pass. Fix the
  implementation or document the spec gap.

## Git and GitHub

- Commit message format: `<type>: <description>` with optional body.
  Types: feat, fix, refactor, docs, test, chore, perf, ci.
- Do not add `Co-Authored-By` or similar attribution lines.
- Do not commit secrets. Use environment variables or `.env` files excluded by
  `.gitignore`.
- Work is tracked in GitHub issues and the `distribution` project. Each issue
  belongs to a milestone and carries at least one `area/*` and one `kind/*`
  label.

## Commands

```shell
make build        # build all modules
task test         # run tests in all modules
task lint         # golangci-lint in all modules
task conformance  # run OCI conformance suite against local registry
task tidy         # go mod tidy in all modules
```
