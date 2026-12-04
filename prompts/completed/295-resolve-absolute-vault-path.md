---
status: completed
summary: GetVault now resolves a path-like --vault argument against registered vault Paths with shared ~ expansion, symlink resolution and ambiguity/not-found errors, plus regression tests and a changelog entry
execution_id: vault-cli-absolute-vault-path-exec-295-resolve-absolute-vault-path
dark-factory-version: v0.199.12
created: "2026-12-04T14:21:52Z"
queued: "2026-12-04T14:21:52Z"
started: "2026-12-04T15:04:19Z"
completed: "2026-12-04T15:08:12Z"
---

# Resolve an absolute `--vault` path against the registered vault paths

<summary>
- An absolute `--vault` path resolves to the registered vault whose configured path it names
- The short vault name keeps resolving exactly as it does today, in any case
- A path that matches no registered vault still fails with a clear "vault not found" error
- The error names the argument as the user typed it, not a lower-cased copy
- A symlinked vault path resolves, so a vault's real directory and a symlink to it are interchangeable
- A home-relative path resolves the same way
- A path that matches more than one registered vault fails rather than picking one silently
- Regression tests cover the matching path, the symlink, the home-relative form, the case-variant, the ambiguity and the unknown path
- A changelog entry records the fix for the releaser
</summary>

<objective>
Make `--vault` accept the vault's filesystem path, not only its registry name, so every command resolved through `GetVault` stops failing with `vault not found` when it is given the vault root — while a genuinely unknown path still errors clearly. The supervisor's goal and topic closure steps pass the vault root on every tick, so today the closure verb is a silent no-op fleet-wide.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read `pkg/config/config.go`:
- `GetVault` (around line 394) is the single resolution point. It lower-cases the argument at ~line 404 and looks it up in `Config.Vaults`, a map keyed by vault **name** built at ~line 342-348 — so an absolute path is never a key and can never match, at any casing.
- `expandVaultPaths` (around line 355) is how a leading `~` is expanded on a `Vault.Path`. Its logic must be shared, not duplicated.
- `Vault.Path` is still `~`-unexpanded when `GetVault` looks up, because `expandVaultPaths` runs only on the way out.

Read `pkg/config/config_test.go` § `Describe("GetVault")` — the Ginkgo/Gomega cases and the temp-dir + `config.NewLoader(configPath)` fixture pattern to follow.

Read `docs/development-patterns.md` for architecture and naming.

Read the coding-plugin guides available in the container at `/home/node/.claude/plugins/marketplaces/coding/docs/`: `go-error-wrapping.md` and `go-testing.md`.
</context>

<requirements>
1. In `pkg/config/config.go`, change `GetVault` so that a path-like argument is resolved against the registered vaults' `Path` instead of the name-keyed map.
   - Path-like means the argument contains a path separator (`/` or `\`), is `.` / `..`, or is exactly `~`. A plain name (`personal`, `PERSONAL`) keeps today's lower-cased map lookup unchanged.
   - Keep the `vaultName == ""` default-vault substitution exactly as it is.
2. Factor the leading-`~` expansion out of `expandVaultPaths` into one small helper `expandHome(ctx context.Context, p string) (string, error)` — `os.UserHomeDir` can fail, so it returns an error — and call it from `expandVaultPaths`, the new path matcher, and the `SessionProjectDir` expansion that currently duplicates the same logic (`config.go` ~line 367). Do not duplicate the string logic.
3. Add one unexported helper (e.g. `findVaultByPath`) that, given the loaded `Config` and the path argument, returns the matching `*Vault`:
   - Expand a leading `~` on the argument and on each registered `Vault.Path` with the shared helper.
   - `filepath.Abs` the argument, then `filepath.Clean` both sides.
   - Resolve symlinks with `filepath.EvalSymlinks` when it succeeds; when it fails (the path does not exist) fall back to the cleaned form, so a genuinely unknown path still reaches the error instead of aborting. Resolve BOTH sides the same way; when one side resolves and the other does not (e.g. a case-variant argument against an existing path, or macOS `/var` → `/private/var`), compare the resolved side against the cleaned side rather than failing.
   - Compare with `strings.EqualFold`. The registry already normalises names case-insensitively (see `Load`), so path matching follows the same rule; on a case-sensitive filesystem this can only over-match two vaults that differ solely by case, which the multi-match branch below turns into a clear error.
   - Exactly one match → return that vault. No match → `errors.Errorf(ctx, "vault not found: %s", <the argument as given>)` — do NOT print the lower-cased argument. More than one match → an error that names the ambiguity and the argument; never pick one silently.
4. Return the matched vault through `expandVaultPaths` exactly as the name branch does, so both branches yield the same `~`-expanded, template-resolved `Vault`.
5. Preserve the existing behaviour that an unknown plain name and an unknown path both fail with an error containing `vault not found` (an existing test asserts this).
6. Add regression tests in `pkg/config/config_test.go` under `Describe("GetVault")`, following the existing temp-dir fixture. Cover at least:
   - an absolute path equal to the configured `Vault.Path` resolves to that vault;
   - a path with a trailing separator and a `..` segment resolves after cleaning;
   - a symlink to the configured path resolves (create it with `os.Symlink` inside the temp dir; `Skip` the case only when `os.Symlink` returns an error);
   - a `~/...` argument resolves when the configured path is the same `~/...` form — set `HOME` to the temp dir for the case (`GinkgoT().Setenv("HOME", tempDir)` or `os.Setenv` + `DeferCleanup`) so the test never depends on the real home directory;
   - a path differing only in case resolves — build the configured path from `filepath.EvalSymlinks(tempDir)` so both sides share the resolved form;
   - two registered vaults whose configured paths resolve to the same directory (different names) make that path return an error containing the argument as given, and neither vault;
   - an unknown absolute path errors with `vault not found`, and the message contains the argument as given (not lower-cased).
7. Add a `## Unreleased` section at the very top of `CHANGELOG.md` (above `## v0.203.1`) with one `- fix:` bullet describing the path resolution, in the same long-form style as the existing entries.
8. Before finishing, re-run `<verification>` and confirm it passes; walk each requirement above against the diff.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass unchanged.
- Do not change the registered vault paths or their spelling.
- Do not touch `scripts/task-claim.py` — it lives in another repo and is fixed there.
- Out of scope: `findVaultKey` in `pkg/config/baseline.go` (`config set-baseline`, `set-a2a-default-cluster`) stays name-only. Those are registry-key rewrites, a different contract; only `GetVault` gains path resolution.
- Do not rename `## Unreleased` → `## vX.Y.Z` and do not bump `.claude-plugin/*` versions; `github-releaser-agent` owns the release commit.
</constraints>

<verification>
ROOTDIR=/workspace make precommit
</verification>
