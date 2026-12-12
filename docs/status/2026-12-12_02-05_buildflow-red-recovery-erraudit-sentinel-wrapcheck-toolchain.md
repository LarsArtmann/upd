# Status Report: BuildFlow red, root-caused, build repaired, gates half-closed

> **Scope line.** Written 2026-12-12 02:05 CET, four hours into the session that
> started from a failed `buildflow --fix --build-mode=full` run (2026-12-11 17:58,
> 57/73 steps, 137 findings). Describes `git rev-parse --short HEAD` = `7e20c05`
> (equal to `origin/master` and to the remote `master`), plus 4 uncommitted files
> listed in (b). **Verified here** (fresh command output, see the evidence log in
> the appendix): build + vet, `go test -race`, erraudit detect and fix dry-run,
> `nix build` of the flake check, govulncheck under go1.27.4 and go1.27.5,
> `buildflow -s cue-vet` and `-s actionlint`, the finding lists of art-dupl (16),
> branching-flow (34) and file-size-check (5), the failing CI job log
> (run 48857002173), and the source of the defect in BuildFlow and erraudit.
> **NOT verified here:** a full `buildflow` re-run after the fix (never executed),
> golangci-lint through BuildFlow (the direct run printed `0 issues.` but died
> with `Timeout exceeded` after 6m13s, so it is inconclusive), cue-vet and
> actionlint after the later `GOTOOLCHAIN` edit, `nix-checker` after
> `vendorHash.nix`, CI on the uncommitted workflow changes, `docs-gates`
> (commands never run), `diff.go` index findings (not read), and why CI failed on
> `bbb0769`.

## TL;DR

| Area                                                          | State                                                                                                                                                           |
| ------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Build break (`ErrPartialFailure.WithContextf undefined`)      | Fixed, tested, committed and pushed by the auto-commit daemon (`ad57a3b`, `2a611b4`)                                                                            |
| Root cause                                                    | Source-verified: BuildFlow's embedded erraudit repairer applies auto-fixes that skip `//nolint` suppression, and erraudit's load-bearing check is package-local |
| CI on `master`                                                | RED: `vulncheck` fails on `7e20c05` (go1.27.4 stdlib CVEs); fix written, uncommitted                                                                            |
| wrapcheck (35 findings)                                       | Config fixed (`7e20c05`); lint re-verification inconclusive (timeout)                                                                                           |
| cue-vet (2 errors)                                            | Fixed, verified before the later `GOTOOLCHAIN` edit; not re-verified after                                                                                      |
| govulncheck (4 stdlib CVEs)                                   | `GOTOOLCHAIN: go1.27.5` pin written in both workflows; local proof green; CI proof pending                                                                      |
| nix-checker (2 findings)                                      | `vendorHash.nix` extracted (fleet convention); nix build green; tool re-check pending                                                                           |
| file-size-check (5 files), art-dupl (16), branching-flow (34) | Unchanged; split and dedup plans designed, not executed                                                                                                         |
| docs-gates (3 errors), doc age (3), lychee (2)                | Untouched                                                                                                                                                       |
| AGENTS.md, CHANGELOG                                          | Not updated                                                                                                                                                     |

## a) FULLY DONE

1. **Build break repaired at the root cause** (`errors.go` in `ad57a3b`,
   `cmd/upd/main.go` in `2a611b4`). New `NewPartialFailureError(failedCount int) error`
   builds the parameterized partial-failure error inside package `upd`
   (`.WithContextAny("error_count", ...)`); `ErrPartialFailure` is concrete-typed
   again; the four pure sentinels keep the `error` interface type erraudit gave
   them, with their now stale `//nolint:erraudit` directives removed.
   Evidence: `go build ./... && go vet ./...` printed `BUILD_VET_OK`;
   `go test -race -count=1 ./...` printed `ok` for both packages.
2. **The repair cannot recur.** `erraudit fix ./... --no-suppress` (dry run, the
   same selection BuildFlow's repairer uses) now prints
   `No auto-fixable violations found (20 diagnostic(s) detected)`, because the
   in-package `.WithContextAny` selection makes `ErrPartialFailure` load-bearing.
   `erraudit lint ./...` without `--no-suppress` prints nothing.
3. **Nix build is green again.** `nix build .#checks.x86_64-linux.build --no-link -L`
   exited 0 (9m34s under load average about 200). This also proves the
   `vendorHash.nix` import evaluates.
4. **wrapcheck findings addressed in config** (`.golangci.yml` in `7e20c05`).
   Added `github.com/larsartmann/go-error-family` to
   `wrapcheck.ignore-package-globs` (the pattern BuildFlow's own `.golangci.yml`
   uses) and corrected the dead regex `.*errorfamily\.` to `.*go-error-family\.`.
   Signatures render the import path, never the alias, so the old regex could not
   match anything.
5. **cue-vet policy findings fixed and verified.** `ci.yml` got
   `permissions: contents: read`; `release.yml` got
   `concurrency: { group: release-${{ github.ref }}, cancel-in-progress: false }`,
   matching the fleet shape in the cue-policy schemas and sibling repos.
   Evidence: `buildflow -s cue-vet --format finding` total 0 and
   `buildflow -s actionlint --format finding` total 0, both at 22:35, before the
   `GOTOOLCHAIN` env block was added later.
6. **govulncheck root cause proven, locally fixed.** CI log of run 48857002173:
   setup-go resolved the `go 1.27` directive to `go1.27.4`
   (`Found in cache @ /opt/hostedtoolcache/go/1.27.4/x64`). Local proof:
   `govulncheck ./...` under the host go1.27.4 exits 3;
   `GOTOOLCHAIN=go1.27.5 govulncheck ./...` exits 0 with
   `No vulnerabilities found.`

## b) PARTIALLY DONE

1. **govulncheck fix in CI (uncommitted).** `env: GOTOOLCHAIN: go1.27.5` at
   workflow level in `ci.yml` and `release.yml`. Works locally (see a.6).
   Open: not verified with cue-vet/actionlint after the edit, not verified by a
   CI run, not committed. Blocker: none, the daemon commits within minutes once
   the files sit still. Effort: S.
2. **vendorHash extraction (uncommitted).** New `vendorHash.nix` holding the bare
   hash string and `vendorHash = import ./vendorHash.nix;` in `flake.nix`.
   Works: nix build exit 0. Open: `buildflow -s nix-checker` not re-run, so the
   "hash breaks when dependencies change" half of the finding may remain.
   Effort: S.
3. **wrapcheck verification.** The direct `golangci-lint run ./...` (v2.15.0)
   printed `0 issues.` and then `level=error msg="Timeout exceeded"` after 6m13s
   against the 5m run timeout, with the machine at load average 223. Open: one
   clean `buildflow -s golangci-lint` run. Effort: S (wall clock dominated by host
   load).
4. **flake.lock.** BuildFlow's own `nix-flake-update` moved nixpkgs from 2026-12-01
   to 2026-12-09 (`bed45c0`). The locked nixpkgs, `nixos-unstable`,
   `nixpkgs-unstable` and `master` all still ship `go_1_27 = 1.27.4`, so the Nix
   build toolchain cannot be bumped yet. Open: re-lock once nixpkgs carries 1.27.5.
   Effort: S when available.

## c) NOT STARTED

1. **file-size-check, 5 files over 350 lines.** `config.go` 467, `render.go` 395,
   `config_test.go` 647, `engine_test.go` 446, `cmd/upd/main_e2e_test.go` 362.
   Plan (designed, no code written):
   - `render.go`: move the JSON output block (lines 306 to 395) into
     `render_json.go` (its test file `render_json_test.go` already exists).
   - `config.go`: split into `config.go` (constants, `Config`, defaults,
     `Validate`, `EnvWarnings`), `command.go` (`NewCommand`, `bindFlags`,
     `ParseFlags`), `env.go` (`Env*` constants, `applyEnvFlags`,
     `applyDeprecatedEnvJSON`), `color.go` (`ShouldDisableColor`) and
     `flag_suggest.go` (`suggestFlagOnError` through `levenshteinDistance`).
   - Tests mirror the split: `command_test.go`, `env_test.go`, `color_test.go`,
     `flag_suggest_test.go`.
   - `engine_test.go`: FetchAll tests into `engine_fetch_test.go`, the registry
     classification tests plus `newStatusServer` into `npm_test.go`,
     `TestConfigValidate_ClampsZeroValues` into `config_test.go`.
     Why not started: the user interrupted for this report. Priority: high, these
     are the only `error` severity findings left that are purely in upd's control.
2. **art-dupl, 16 findings, all in `cmd/upd/main_e2e_test.go`.** Every finding is
   the same duplicated fixture block (mock registry, temp `package.json`,
   `runE`, buffers). Plan: `runE2EFixture` / `mustRunE2E` / `assertE2EFile`
   helpers; this is also TODO_LIST #11.
3. **branching-flow, 34 findings.** Not triaged beyond reading the list: 23
   `INDEX_OUT_OF_RANGE` (19 in `diff.go`, 3 in `config.go:459`, 1 more), 10
   `PHANTOM-*`, `Config` 16 fields, one mixin hint. `config.go:459` is a false
   positive by reading (`prev` has `len(toRunes)+1` entries); `diff.go` unread.
4. **docs-gates (annotate, audit-all, cadence red), doc-files-age-check (3
   warnings), lychee (2 warnings, `engelschall.com` refuses connections).**
5. **AGENTS.md, CHANGELOG.md, TODO_LIST.md** not updated. CHANGELOG has no
   `Unreleased` section; its newest entry is `[1.5.0] - 2026-10-06`.
6. **Upstream closure** for the two tool defects (BuildFlow repairer, erraudit
   package-local check): diagnosed, neither fixed nor filed.
7. **Full `buildflow --fix --build-mode=full` re-run** after the fix.

## d) TOTALLY FUCKED UP

1. **CI on `master` is red at HEAD.** Run 48857002173 on `7e20c05`: `build`,
   `nix`, `lint` succeed, `vulncheck` fails (GO-2026-7052, GO-2026-7051,
   GO-2026-7049, GO-2026-7038, all fixed in go1.27.5). Severity: blocks any
   release (the go-release rule forbids tagging on a red head). The fix exists
   only in the working tree. CI was also red on `bbb0769`; cause not checked.
2. **The BuildFlow bug is still live in the tool binary (`b4156bb`).**
   `tools/providers/erraudit_sdk.go:256-298` applies `hefix` fixes without
   `hefix.FilterSuppressed`, which the CLI `erraudit fix` applies
   (`cmd/erraudit/cmd/fix.go:79-81`) and which BuildFlow's own detector applies
   (`filterNolintSuppressed`). Combined with the package-local load-bearing
   check (`pkg/lint/legacyerrors/legacyerrors.go:206-370`), any fleet repo whose
   exported sentinel is used as a `.WithContext*` template from another package
   gets its build broken by the next `buildflow --fix`. upd is immune now; the
   fleet is not. Workaround for consumers: never call `.WithContext*` on an
   exported sentinel from another package, wrap it in a package-level constructor.
3. **Two non-compiling commits are on `master` history.** The daemon commits per
   file, so `2a611b4` (main.go calls a constructor that does not exist yet) and
   `bed45c0` do not build; `ad57a3b` repairs them. CI only ran on the head, so
   nothing failed visibly, but a `git bisect` through this range hits two dead
   commits.
4. **The host cannot verify quickly.** Load average was 223 at 22:46 (about 110
   concurrent users, other sessions). golangci-lint hit its 5m timeout, the nix
   build took 9m34s, three single-step BuildFlow runs took 12m31s. Every
   "re-verify" in (f) costs minutes to tens of minutes until the host calms down.
5. **An uncommitted gotcha vanished from `/home/lars/forks/upd`.** At session
   start that checkout was at `bed9b50` with an uncommitted `AGENTS.md` entry
   ("Stale nix eval-cache on dirty trees serves content-blind drvs", dated
   2026-12-11) plus a `flake.lock` change. At report time it is clean at
   `7e20c05`, the text is in neither checkout's `AGENTS.md`, and there is no
   stash. It was never committed, so it is lost unless restored. The verbatim
   text is preserved in the appendix. I did not reproduce the problem here: my
   nix build after the fix was green on a dirty tree.
6. **docs-gates is red three ways and the last status report before this one is
   from 2026-10-06** (66 days). TODO_LIST #11 (clone re-elimination) is still
   open and art-dupl now counts 16 clones in one file.
7. **Stale editor diagnostics.** gopls still reports the pre-fix compile error at
   `cmd/upd/main.go:149` and four wrapcheck warnings in `config.go`, while
   `go build` and `go vet` are green. Cause not investigated; restarting the LSP
   should clear it.
8. **Latent test fixture bug (found, not fixed).** `TestEngineGreatestMode`
   calls `setupEngineTest(t, "react", "18.0.0", ...)`, so the packument's
   `latest` dist-tag is the string `"react"`. The test passes only because
   greatest mode ignores `dist-tags`.

## e) WHAT WE SHOULD IMPROVE

**What did I forget (intended, known, still not done):**

- AGENTS.md was not updated at the moment of discovery. The erraudit rule now
  lives only in the `errors.go` doc comment; the BuildFlow repairer defect lives
  only in this report.
- No regression test for `NewPartialFailureError` itself (the e2e tests cover it
  indirectly through `errors.Is` and exit code 1).
- The comment in `aggregateFailures` still says the count is attached "via
  `ErrPartialFailure`"; the call now goes through `NewPartialFailureError`.
- No CHANGELOG entry.
- No full BuildFlow re-run since the fix, which is the one end-to-end proof that
  matters.

**What could I have done better:**

- I stacked the `GOTOOLCHAIN` edit on top of an already verified cue-vet state and
  moved on instead of re-verifying immediately.
- I accepted a direct golangci-lint run as evidence although it ended in a
  timeout error; the canonical check is `buildflow -s golangci-lint`.
- I invested in research (wrapcheck internals, toolchain policy, erraudit source)
  before re-running the full pipeline. The research produced correct decisions,
  but the true post-fix state is still unknown.
- Under this host load I ran verifications as many small jobs; batching them into
  fewer background commands would have cost less wall clock.
- I ran the first nix build before `git add -N vendorHash.nix`; a flake ignores
  untracked files, so the build failed on the missing import.
- `gh run view` without `-R LarsArtmann/upd` resolved to the `upstream` remote
  (`rse/upd`) and returned 404; this repo needs the explicit `-R`.
- This tool shell has no `PIPESTATUS`; two verification lines printed empty exit
  codes until I switched to redirecting output to a file and echoing `$?`.

**Process and design improvements:**

1. **BuildFlow `errauditSDKRepairer` must honor `//nolint`** (call
   `hefix.FilterSuppressed` before applying), and ideally roll back a repair
   when the following verify step fails. Impact: this exact break will hit every
   fleet repo with the template idiom.
2. **erraudit load-bearing detection should be module-wide**, or the fix runner
   should type-check importers after applying. Impact: removes the remaining
   false-positive class even for unsuppressed declarations.
3. **Record the constructor rule as fleet doctrine** (AGENTS.md here, GOTCHAS in
   BuildFlow): parameterized variants of an exported sentinel are built by a
   package-level constructor, never by calling `.WithContext*` through the
   import.
4. **Make the `GOTOOLCHAIN` pin maintainable.** It now lives in two workflows. A
   later Go patch release will turn `vulncheck` red again on purpose; either
   accept that as the bump trigger and document it, or add a one-script pin guard
   like `crm-stage-birthdays/scripts/check-toolchain-pin.sh`.
5. **Decide whether local BuildFlow should pin the same toolchain** through
   `.buildflow.yml` `env: GOTOOLCHAIN`. Pro: local gates match CI. Con: a third
   place to maintain, and tool skew risk. Undecided.
6. **Do not use a `toolchain` directive in go.mod for this.** BuildFlow's
   `go-mod-normalize` runs `CanonicalizeGoMod` with `StripToolchain: true`
   (`tools/gomod/module_2.go:180`), so the pin would be stripped on the next
   `--fix` run.
7. **Split by concern instead of growing files past 350 lines.** The `config.go`
   split above also gives `flag_suggest.go` a natural home for the Levenshtein
   code, which is what triggers the `INDEX_OUT_OF_RANGE` warnings.
8. **Keep test fixtures DRY with named helpers.** The e2e duplication is 16
   findings in one file and would have been zero with a three-line helper from
   the start.
9. **Daemon commit granularity.** Per-file auto-commits produced two dead commits
   on `master`. Related edits should land as one batch, or the daemon should
   commit dependent files together.
10. **Verification hygiene on this host:** redirect a pipeline stage to a file and
    echo `$?` (no `PIPESTATUS` here), pass `-R` to `gh` in repos with an
    `upstream` remote, and `git add -N` new files before any nix build.

## f) Up to 50 things to get done next

| #  | Task                                                                                                                                                                     | Impact   | Effort             | Category      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------- | ------------------ | ------------- |
| 1  | Re-verify `buildflow -s cue-vet` and `-s actionlint` after the `GOTOOLCHAIN` env edit                                                                                    | Critical | S                  | Quality       |
| 2  | Run one clean `buildflow -s golangci-lint`; confirm 0 findings and no timeout                                                                                            | High     | S                  | Quality       |
| 3  | Let the daemon commit the workflow pins, then confirm a green CI run on the new head (`vulncheck` with go1.27.5)                                                         | Critical | S                  | Bug           |
| 4  | Run `buildflow --fix --build-mode=full` end to end and confirm no step fails and the tree is unchanged by repairs                                                        | Critical | M                  | Quality       |
| 5  | Update AGENTS.md: erraudit constructor rule, wrapcheck decision, `GOTOOLCHAIN` pin maintenance, `vendorHash.nix`, rewritten ERRAUDIT paragraph, `go-atomic-write` v0.7.0 | Critical | S                  | Documentation |
| 6  | File or fix the BuildFlow repairer defect (`FilterSuppressed` missing in `errauditSDKRepairer`)                                                                          | High     | S (file) / M (fix) | Bug           |
| 7  | File the erraudit gap: load-bearing check is package-local                                                                                                               | Medium   | S                  | Bug           |
| 8  | Add `## [Unreleased]` to CHANGELOG.md: build fix, wrapcheck config, workflow policy, toolchain pin                                                                       | Medium   | S                  | Documentation |
| 9  | Split `render.go`: JSON output into `render_json.go`                                                                                                                     | Medium   | S                  | Quality       |
| 10 | Split `config.go` into `command.go`, `env.go`, `color.go`, `flag_suggest.go`                                                                                             | Medium   | M                  | Quality       |
| 11 | Split `config_test.go` to mirror the source split                                                                                                                        | Medium   | M                  | Quality       |
| 12 | Split `engine_test.go`: `engine_fetch_test.go`, registry tests into `npm_test.go`, config test into `config_test.go`                                                     | Medium   | M                  | Quality       |
| 13 | Deduplicate `cmd/upd/main_e2e_test.go` with `runE2EFixture` / `mustRunE2E` / `assertE2EFile`; closes TODO_LIST #11                                                       | Medium   | M                  | Quality       |
| 14 | Add a unit test for `NewPartialFailureError` (`errors.Is` against `ErrPartialFailure`, `error_count` context, exit code 1)                                               | Medium   | S                  | Quality       |
| 15 | Fix the stale comment in `aggregateFailures`                                                                                                                             | Low      | S                  | Cleanup       |
| 16 | Fix the `TestEngineGreatestMode` fixture (`latest` is `"react"`)                                                                                                         | Low      | S                  | Bug           |
| 17 | Triage the 34 branching-flow findings: read `diff.go`, record the deliberate non-fixs in AGENTS.md, rewrite the Levenshtein loop with preallocated rows                  | Low      | S                  | Quality       |
| 18 | Re-run `buildflow -s nix-checker` after `vendorHash.nix`                                                                                                                 | Low      | S                  | Quality       |
| 19 | Run `docs-gates annotate`, `docs-gates freshness --audit-all`, `docs-gates cadence` and fix the three errors                                                             | Medium   | M                  | Documentation |
| 20 | Harvest this section into TODO_LIST.md and ROADMAP.md (docs-health HARVEST)                                                                                              | Medium   | S                  | Documentation |
| 21 | Add `exclude_path = ['docs/research/archived']` to `lychee.toml` (BuildFlow preflight hint)                                                                              | Low      | S                  | Quality       |
| 22 | Check README.md, FEATURES.md and TODO_LIST.md for staleness (doc-files-age-check, 22 days)                                                                               | Low      | S                  | Documentation |
| 23 | Watch nixpkgs for go 1.27.5, then re-lock `flake.lock` so the Nix-built binary stops embedding the go1.27.4 stdlib                                                       | High     | S                  | Security      |
| 24 | Bump the host Go (SystemNix) once nixpkgs ships 1.27.5, so local BuildFlow govulncheck is clean                                                                          | Medium   | S                  | Security      |
| 25 | Check why CI failed on `bbb0769`                                                                                                                                         | Low      | S                  | Bug           |
| 26 | Decide on a `GOTOOLCHAIN` pin guard script, or document the bump trigger in AGENTS.md                                                                                    | Low      | S                  | Documentation |
| 27 | Decide whether `.buildflow.yml` should pin `GOTOOLCHAIN` locally                                                                                                         | Low      | S                  | Quality       |
| 28 | Restart the Go LSP so the editor stops showing the pre-fix compile error                                                                                                 | Low      | S                  | Cleanup       |
| 29 | Run `erraudit nolint-audit` to confirm no stale `//nolint:erraudit` remains                                                                                              | Low      | S                  | Quality       |
| 30 | Run `buildflow -s dprint-format --fix` and `-s golangci-lint-auto-configure` to confirm the edited files are format-clean                                                | Low      | S                  | Quality       |
| 31 | After CI is green and the splits land: cut a patch release with the fix and the toolchain pin (go-release skill)                                                         | High     | M                  | Release       |
| 32 | Resolve the second checkout `/home/lars/forks/upd` (identical clone of the same origin): keep, remove, or repurpose                                                      | Low      | S                  | Cleanup       |
| 33 | Restore or consciously drop the vanished "stale nix eval-cache on dirty trees" gotcha (text in the appendix)                                                             | Low      | S                  | Documentation |
| 34 | Add an e2e assertion that `--verbose` output exposes the `error_count` context of the partial-failure error                                                              | Low      | S                  | Quality       |
| 35 | Re-check the existing TODO_LIST #4 to #10 items against the split file names once the split lands (their notes cite line numbers)                                        | Low      | S                  | Documentation |

## g) Questions I can not answer myself

1. **Upstream closure for the BuildFlow repairer bug:** should I edit
   `/home/lars/projects/BuildFlow` directly (a small `FilterSuppressed` call plus
   a test, then you rebuild and reinstall the binary), or only file a GitHub
   issue there? I can not tell whether another session is working in that tree
   right now (the running binary is `b4156bb` while the repo head is `d936acc`),
   and I have not touched that repo.
2. **Toolchain pin policy for upd:** keep the workflow-level
   `GOTOOLCHAIN: go1.27.5` in both `ci.yml` and `release.yml` permanently and bump
   it on every Go patch, or drop it once setup-go and nixpkgs ship 1.27.5 (the
   cqrs-htmx "revert when the fleet rev ships it" style)? And should local
   BuildFlow pin the same version through `.buildflow.yml`? This is fleet policy,
   and only you know which maintenance model you want.
3. **The vanished gotcha and the second checkout:** the uncommitted
   `AGENTS.md` entry in `/home/lars/forks/upd` ("stale nix eval-cache on dirty
   trees", 2026-12-11) is gone and was never committed. Was that yours or another
   session's, should it be restored into this repo's AGENTS.md, and is
   `/home/lars/forks/upd` still wanted now that it is an identical clone of the
   same origin?

## Appendix A: Evidence log

| When (CET)           | Check                       | Command                                                            | Result                                                         |
| -------------------- | --------------------------- | ------------------------------------------------------------------ | -------------------------------------------------------------- |
| 12-11 20:0x          | Build and vet               | `GOEXPERIMENT=jsonv2 go build ./... && go vet ./...`               | `BUILD_VET_OK`                                                 |
| 12-11 20:0x          | erraudit detect             | `erraudit lint ./...`                                              | no output                                                      |
| 12-11 20:0x          | erraudit unsuppressed       | `erraudit lint ./... --no-suppress`                                | 10 findings, all "load-bearing"                                |
| 12-11 20:0x          | erraudit fix preview        | `erraudit fix ./... --no-suppress`                                 | `No auto-fixable violations found (20 diagnostic(s) detected)` |
| 12-11 20:14          | Commits                     | `git log`                                                          | `2a611b4`, `bed45c0`, `ad57a3b`, `7e20c05` (daemon, pushed)    |
| 12-11 22:3x          | Race tests                  | `go test -race -count=1 ./...`                                     | `ok` for `upd` and `cmd/upd`                                   |
| 12-11 22:35          | cue-vet                     | `buildflow -s cue-vet --format finding`                            | total 0 (before the `GOTOOLCHAIN` edit)                        |
| 12-11 22:35          | actionlint                  | `buildflow -s actionlint --format finding`                         | total 0 (before the `GOTOOLCHAIN` edit)                        |
| 12-11 22:40          | CI state                    | `gh api repos/LarsArtmann/upd/actions/runs`                        | run 48857002173 on `7e20c05` failure: `vulncheck` only         |
| 12-11 22:4x          | govulncheck, host toolchain | `govulncheck ./...`                                                | exit 3 (go1.27.4)                                              |
| 12-11 22:4x          | govulncheck, pinned         | `GOTOOLCHAIN=go1.27.5 govulncheck ./...`                           | exit 0, `No vulnerabilities found.`                            |
| 12-11 22:44 to 22:58 | Nix build                   | `nix build .#checks.x86_64-linux.build --no-link -L`               | `nix_exit=0`                                                   |
| 12-11 22:44 to 22:57 | Finding lists               | `buildflow -s art-dupl`, `-s branching-flow`, `-s file-size-check` | 16, 34, 5 findings                                             |
| 12-11 ~22:33         | golangci-lint direct        | `golangci-lint run ./...` (v2.15.0)                                | `0 issues.` then `Timeout exceeded` (inconclusive)             |
| 12-12 02:05          | Git state                   | `git status --short`, `git rev-parse`                              | HEAD `7e20c05` = `origin/master` = remote; 4 files uncommitted |

## Appendix B: Root cause chain (source-verified)

1. The user's `buildflow --fix` run executed `erraudit:repair`, which calls
   `hefix.NewRunner(legacyerrors.Analyzer)` and applies every suggested fix
   (`BuildFlow/tools/providers/erraudit_sdk.go:256-298`). It never calls
   `hefix.FilterSuppressed`.
2. erraudit's `sentinel_concrete_type` rule decides "safe to retype to `error`"
   from `buildSelectorUses(pass)`, which walks `pass.Files` only
   (`erraudit/pkg/lint/legacyerrors/legacyerrors.go:206-370`). The only
   `.WithContextf` call on `ErrPartialFailure` lived in `cmd/upd`, a different
   package, so the sentinel looked unused as a template.
3. The fix rewrote five declarations to `X error = ...`. Four were harmless pure
   sentinels. `ErrPartialFailure` broke `cmd/upd/main.go:149`
   (`WithContextf undefined (type error has no field or method WithContextf)`).
4. That compile error failed `test-race`, `nix-build`, `nix-build-verify`,
   `nix-hash-fix` and `nix-flake-check`; two steps were skipped as blocked, and
   `erraudit:verify` failed because the package no longer type-checked.
5. The `//nolint:erraudit` directive on the declaration did not protect it: the
   analyzer skips suppressed diagnostics only when suppression is enabled, and
   the repair path bypasses that filter.

## Appendix C: Preserved gotcha text (vanished from `/home/lars/forks/upd`)

Verbatim from the uncommitted `AGENTS.md` diff seen at session start:

> **Stale nix eval-cache on dirty trees serves content-blind drvs** (proven live
> 2026-12-11): while the worktree is dirty, plain `nix build` can keep resolving
> a drv evaluated from an OLDER dirty snapshot. A source fix lands,
> `go build ./...` is green, yet nix still fails with the OLD compile error from
> a stale store source (`nix derivation show <drv>` plus grepping its `src` pins
> the diagnosis). `--refresh` and `nix flake prefetch --refresh` do NOT clear it;
> `nix --option eval-cache false build ...` evaluates fresh and builds green.
> The fix that sticks is making the tree clean (commit; the auto-commit daemon
> does this naturally, rev changes lead to a new fingerprint). Symptom signature:
> buildflow `nix-build` fails with a compile error that no longer exists in the
> worktree, and `nix log <drv>` shows the stale error verbatim.

Reformatted into prose for line length; the technical claims are unchanged.
Not reproduced in this session (the post-fix `nix build` on a dirty tree was
green), so treat it as unverified here.
