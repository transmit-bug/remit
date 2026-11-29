# Engineering conventions

The one-page contract every PR is reviewed against. Closing decisions live in
the issue tracker; this file says how code is written, gated and merged.

## Layout and dependencies

- `cmd/remit` — process entry. `internal/ui` — views. `internal/core` — domain
  logic. See [ADR 0001](../adr/0001-module-layout.md).
- Dependencies point one way: `cmd` → `ui` → `plugin` and `pages` → `ext` →
  `core`. `internal/core` never imports `mygo/ui`; if it needs to, the code
  belongs in `internal/ui`.
- Split a package when a boundary is needed. Do not create packages in
  anticipation of one. The design language and the kit are such a boundary
  (`internal/ui/design`, `internal/ui/kit`); a screen package is split when a
  page is rewritten and the boundary pays, in the `State` / `Deps` / `View`
  shape under `internal/ui/screens/` (ADR 0013).
- A screen package is `State` / `Deps` / `View`: the session's state, one
  function per thing the user can do, and the frame. It imports `design`, `kit`
  and `internal/core`'s model; it never writes the store, never imports
  `internal/ui`, and never imports a sibling screen. The app assembles it and
  owns every write. A screen that needs a read the host does not hand it may
  read the store (today `screens/recall/presets.go` does); record the exception
  rather than adding a second write path.

## Docs and numbers

- A doc records the decision and the shape; it does not pin the implementation. A number in
  a doc — a width, a height, a breakpoint, a sample window — is a reference or a default
  unless it is a named semantic token in `internal/ui/design`. Code and its tests are
  authoritative; a PR may change a number without waiting for the doc first.
- State layout as a relation, not as a sample: a cap (`MaxWidth`), a minimum, a `Grow`/`Shrink`,
  a `Split` share, a scroll. When a sample is useful, say it is a sample.
- An accepted ADR fixes the decision, not every number in it; defaults in an ADR are cited as
  defaults.

## Tests

- `internal/core` is covered by table-driven tests: inputs and outputs, no
  window, no clock, no filesystem outside `t.TempDir()`.
- UI behaviour is driven through `ui.NewTester` against the real view, at the
  default **and** the minimum window size. Assert text and boxes; use
  `tt.Image()` only where the risk is painting.
- Tests assert external behaviour. A test that reaches into a private field or
  a widget's internals is a design signal, not a test.
- Time is injected, never read inside logic: no `time.Now()` in `internal/core`
  code paths that tests exercise.
- Every change must pass `CGO_ENABLED=0 go test ./...`; the shipped build does
  not need cgo.

## CI gates

`.github/workflows/ci.yml` runs on a pull request that touches code and on
every push to `master`. A docs-only pull request (`docs/**`, `**.md`,
`.agents/**`) runs nothing; a docs-only push to `master` still runs the suite.
A superseded run on the same branch is cancelled rather than paid for.

A PR is mergeable only when every job it triggers is green:

1. `test` on Linux: `go vet ./...`, `CGO_ENABLED=0 go test ./...`, the catalog
   check (`go tool mygo i18n check .`, `go tool mygo generate` leaving
   `locales/` unchanged), `remit ext test` for `examples/plugins/*`, and
   `go tool mygo vet .`.
2. `privacy`: no outbound URL outside the allowlist.
3. `build`: cross-compiled binaries for `darwin/arm64`, `linux/amd64`,
   `windows/amd64` — platform breakage must surface before merge, not at
   release.

`master` additionally runs the default (cgo) suite (`test-default`), the
100k-card performance budget (`perf`), and uploads the cross-built binaries.
Tags belong to `release.yml`, so no gate waits for a tag.

## Branch and PR flow

- Short branches off `master`, one concern each, merge by PR (squash).
- Branch names: `feat/…`, `fix/…`, `docs/…`, `chore/…`.
- Commit messages follow Conventional Commits: `type(scope): summary`, where
  type is one of `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`,
  `ci`, `chore`. The body explains *why*, not *what*.
- A PR body states the issue it closes, what was verified, and what remains
  unverified (native dialogs, GPU output, hardware).
- One issue per working session: claim it before the first commit, comment the
  resolution, close it.

## Licensing and dependencies

- The project is AGPL-3.0. Every dependency must be AGPL-3.0 compatible
  (MIT/BSD/Apache-2.0 are fine; GPL-2-only, proprietary or unclear licenses are
  not). Check the license before adding a dependency and note it in the PR.
- Do not copy code from a repository with an incompatible license. MyGo's
  `examples/notes` (MIT) is the preferred reference; MixMusic (GPL) is not.
- Prefer a mature, maintained library over a hand-rolled one; hand-roll only
  the product's own differentiators.

## No second implementation

A behaviour has one implementation, in one language. When a plugin replaces a
built-in path, the built-in path is deleted once golden fixtures pass against
the plugin — not kept "just in case". Two implementations drift, and the older
one wins by accident (ADR 0012).

## MyGo discipline

- Before writing UI, reconcile the need against the MyGo component inventory
  (`mygo-components` skill) at the version in `go.mod`. A hand-rolled status
  dot, tab row, dialog or menu is a bug.
- A surviving gap becomes exactly one wrapper, with a note recording what was
  checked, why it is not the same need, and the MyGo version.
- State lives in the app's structs, never in the view; persistent identity is a
  stable key or `Bind`. Work from goroutines returns through `Window.Update`.
- Never write code against a MyGo version `go.mod` does not have. Upgrade with
  `go get` plus `go tool mygo migrate-ui .`, not by guessing APIs.
