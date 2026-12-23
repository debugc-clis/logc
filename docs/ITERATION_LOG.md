# Iteration log

Record evidence from each scheduled run here. A local test pass, a pushed commit,
remote CI success and a confirmed website deployment are separate outcomes.

## 2026-10-25 — Start the recurring improvement program

### PM scope and result

Established a PM, Staff Go engineering and independent QA workflow, scheduled
every two days at 09:00 America/Los_Angeles through the desktop app. A PM agent
reviewed current CLI journeys and returned the evidence-based backlog below.
These backlog findings are static-review hypotheses until reproduced by the
implementation cycle; they are not shipped fixes.

The first engineering task repaired the checkout installation journey. The
Makefile writes `bin/logc`, but README installation commands referred to `./logc`.
Both system and user-local installation examples now reference `./bin/logc`.
AGENTS.md and ITERATION_PLAYBOOK.md capture the operating rules for future runs.

### Verification evidence

- Staff Go engineer: `go test -race ./...`, `go vet ./...`, temporary-path build
  and `make build` passed on Go 1.22.2, darwin/arm64.
- The built binary and a copy installed into an isolated user-local directory
  both printed `logc dev (darwin/arm64)` and matched byte for byte.
- `git diff --check` passed. Production log files and services were not modified.
- Existing CI covers Ubuntu/macOS with Go 1.22 and stable; local validation does
  not establish the outcome of that remote matrix.
- Coordinator fetched origin/main and confirmed the pre-setup revision was
  `e19d309`. Its existing GitHub Actions run completed successfully:
  https://github.com/debugc-clis/logc/actions/runs/37269259861.
- A separate PM/reviewer approved the setup documents and installation correction
  after inspecting the README diff, Makefile and CI definitions.
- Landing-page commands already use Go installation and require no functional
  change for this checkout-path correction. No new live deployment is claimed.

### Next backlog

1. **Filter before discovery limits.** Reproduce category/module starvation with
   `max_files=2`, newer nonmatching logs and two eligible matching sources. Apply
   eligibility before fair selection across initial discovery, follow/watch
   rescans and bounded recent search. Preserve unfiltered behavior and budgets.
2. **Preserve search-follow selectors.** For directory, glob and configured-group
   searches with `-f`, preserve discovery scope so new matching active files join
   after a rescan. Keep rotated history out of live following, and do not broaden
   explicit single-file targets into sibling directories.
3. **Deterministic overlapping groups.** Reproduce classification changes caused
   by map iteration, then establish/document deterministic group precedence and
   verify metadata and category/module filters agree across commands.
4. **Streaming regression coverage.** Add same-inode copytruncate tests for
   follow/watch with partial-line carry, plus explicit producer-cancellation and
   process-reaping tests for Docker/system/journal streams.

### Publication

This entry describes setup and local verification. Use the setup run's commit
and remote-check report for publication status; do not infer CI or deployment
success from these local results. Later cycles should append their own commit,
push, CI and site evidence rather than rewriting historical claims.

## 2026-10-27 — Keep search-follow attached across deployments

### PM selection

Selected the previous backlog's search-follow selector fix: an SRE running
`logc /srv/api/log ERROR --since 30m -f` should discover a new active filename
created by a deployment, then show matching lines appended after discovery.
The PM agent chose this bounded incident-response improvement ahead of the
larger filter-before-limit change. Category/module discovery starvation remains
the next priority.

The starting checkout was clean and matched origin/main at `1a7f84a`. Existing
CI for that revision passed. GitHub had no open PRs; open issue #2 requested
Homebrew installation, which remains planned and is not advertised as available.
Work was performed in an isolated temporary clone to preserve the owner's
read-only checkout and avoid overlapping edits.

### Changes and acceptance evidence

- Staff Go engineer preserved directory, glob and configured-group selectors at
  the actual search-to-follow handoff. Historical concrete paths remain outside
  live following; an explicit single-file target stays narrow.
- The engineer first reproduced the failure: directory, glob and group cases
  reported one live source instead of two after a new file and rescan.
- The regression now passes nine scopes: directory, a directory containing
  `.log.` in its name, glob, group, single-file, active-path fallback, fuzzy
  resolution, process-path snapshot and default discovery. It checks initial
  archive search, source boundaries, filtering and exactly-once live appends.
- The targeted race regression passed 20 repetitions. Independent QA reviewed
  the final helper and reran all nine selector cases without blocking findings.
- Coordinator CLI smoke tests used the built binary, isolated configuration,
  real files and JSON stdout. Directory/glob/group each emitted a new-file error
  once; single-file emitted none from its sibling. All four preserved initial
  active/rotated/gzip search, suppressed nonmatching and live historical lines,
  and exited successfully on SIGTERM.
- Existing initial-content semantics are unchanged: a newly attached file's
  pre-discovery content is skipped. Only subsequent matching appends are
  promised. Follow still requires an active file when it starts.
- README and the landing-page search-follow example document the behavior and
  its limits, including a practical directory command.
- Browser validation also reproduced an existing mobile hero overflow caused
  by intrinsic grid sizing around the long Go install command. Zero-minimum
  grid tracks and a shrinkable hero column corrected page width from 463 px to
  390 px at a 390 px viewport. Desktop width remained 1280 px at a 1280 px
  viewport. Local browser screenshots checked light/dark themes and the updated
  command card; internal anchors resolved correctly.

### Validation and publication boundary

`go test -race ./...`, `go vet ./...`, a temporary-path build, changed-file
formatting checks and `git diff --check` passed locally on macOS. Independent
QA's related rotation/discovery/stream regressions also passed under race
testing. These results do not substitute for the remote Linux/macOS CI matrix.

Implementation commit `29f6f18` was pushed to origin/main. Its complete
Linux/macOS, Go 1.22/stable CI matrix passed:
https://github.com/debugc-clis/logc/actions/runs/40479154760.
The owner's original clean main checkout was fast-forwarded to that revision.

Live website confirmation is blocked by TLS configuration: `https://logc.com/`
resolved to `66.96.149.22` and presented a certificate with subject
`CN=*.bizland.com`; hostname verification failed with curl error 60. No TLS check
was bypassed, and no DNS, certificate or hosting configuration was changed.
The owner needs to verify the intended public domain and its existing hosting
binding/certificate. Page source changes are pushed; a successful live website
deployment is not confirmed. This evidence-only follow-up records remote
results separately from the implementation's local verification.

### Remaining priorities

1. Reproduce and fix category/module filtering after discovery limits.
2. Establish deterministic precedence for overlapping configured groups.
3. Add copytruncate/partial-carry and explicit subprocess-cancellation coverage.
4. Continue Homebrew packaging work from issue #2 when install validation can be
   completed; keep the current under-construction notice until then.

## 2026-10-29 — Reserve discovery capacity for matching sources

### PM selection and reproduction

Selected category/module starvation during default discovery. During a database
incident, newer unrelated application logs could consume every discovery slot
before `--category database` or `--module billing` was applied. Operators could
see an empty filtered stream even though eligible, recent logs existed.

The starting checkout was clean at `89f4100`, matched origin/main and had passing
CI. No open PRs were listed; Homebrew issue #2 remains open. Changes were made in
an isolated temporary clone because the owner's checkout was read-only to the
sandbox. PM and engineering responsibilities were delegated separately, with an
independent QA agent reviewing the implementation.

Coordinator reproduced the problem using the pre-change binary, `max_files=2`,
twelve newer application directories and two older-but-recent database sources.
All twelve CLI cases failed to show the eligible sources: category-only,
module-only and combined filters, each exercised through ordinary follow,
recent search, watch, and watch with `--since`.

### Changes

- Apply source eligibility before existing fair selection in default active
  discovery and bounded recent historical search. The active `max_files` limit
  and recent-search `5 * max_files` budget are unchanged.
- Propagate filters through the actual CLI resolution and watch history
  bootstrap. Follow/watch rescans use the same eligible candidate set.
- Evaluate quiet retained sources against filters before they consume remaining
  capacity. Keep existing recency/exclusion rules, fresh-source precedence and
  missing-path grace; do not reattach ineligible quiet sources.
- Count eligible candidates when issuing recent-search truncation warnings.
  Preserve filter list semantics and unlimited `--all` behavior.
- Update README and the landing page with `logc --category database` and explain
  why unrelated services no longer consume filtered discovery slots. Homebrew
  stays marked under construction.

### Validation evidence

- The same twelve coordinator CLI scenarios passed with the updated binary.
  Search/watch bootstrap included eligible rotated history; unrelated app lines
  stayed absent. Follow/watch discovered a new eligible file on rescan, watch
  source counts stayed within two, and streaming processes exited on SIGTERM.
- Go regressions cover category/module combinations, list/case semantics,
  default resolution and option propagation, eligible historical budgets and
  warnings, follow/watch discovery and exactly-once appends, watch bootstrap,
  quiet-file retention and unchanged unfiltered behavior.
- The final full local `go test -race ./...`, vet, a temporary-path build,
  formatting verification and `git diff --check` passed on macOS. The engineer's
  filtered regressions passed ten race repetitions, and independent QA approved
  the final tree after a fresh targeted race run covering filtering, historical
  discovery, follow/watch and the previous search-follow fix. Remote Linux/macOS
  CI is checked separately after pushing.
- Local browser checks passed at desktop 1280 px and mobile 390 px in light and
  dark modes. The expanded command description remained readable, page widths
  matched the viewports and internal navigation anchors resolved correctly.
- The existing `https://logc.com/` TLS hostname mismatch was rechecked and is
  unchanged (curl error 60). No TLS bypass, DNS or hosting changes were made;
  live deployment is not confirmed by these source updates.

### Publication and next work

Implementation commit `ba802aa` was pushed normally to origin/main. All four
Linux/macOS, Go 1.22/stable CI jobs passed, including race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/40847301305.
The owner's original clean main checkout was fast-forwarded to the published
revision. This documentation-only follow-up records the remote evidence.

Remaining product priorities are deterministic overlapping-group precedence,
copytruncate/partial-carry and explicit subprocess-cancellation regressions,
and validated Homebrew packaging. The previously reported live-domain TLS
issue remains an external blocker; website source changes are pushed, but a
successful live deployment is not confirmed.

## 2026-10-31 — Make overlapping source classification predictable

### PM selection and reproduction

Selected the next backlog item: overlapping groups could classify the same
file differently between metadata lookups because group matching iterated a
Go map. This could make `where --json`, emitted metadata and category/module
filtering disagree during an incident.

The starting checkout was clean at `50252b5`, matched origin/main and had
passing CI. No open PRs were listed; Homebrew issue #2 remains open. Coordinator
used an isolated temporary clone, PM confirmed the bounded scope, a Staff Go
engineer implemented the change, and a separate QA agent reviewed it.

Coordinator reproduced the defect with 128 real `where --json` invocations.
With two conflicting overlapping groups, one configuration order produced
55 `database/payments` results and 9 `app/other` results; reversed declaration
order produced 6 `database/payments` and 58 `app/other` results.

### Implemented behavior

- Match effective group names in ascending, case-sensitive lexical order and
  use the first matching group for category/module metadata. Built-in groups
  participate in the same ordering. Pattern matching itself is unchanged.
- Preserve explicit group selection: selecting a later group still resolves
  its own paths. Each `ls` configured-group row still describes its own settings.
- Preserve missing category/module defaults, ungrouped classification and
  case-insensitive category/module filters. Do not introduce specificity,
  declaration-order priority, caching, dependencies or new flags.
- Add a README overlap example and explain precedence in the landing-page
  configuration guide. Homebrew remains marked under construction.

### Validation evidence

- The updated binary returned `database/payments` for all 128 `where --json`
  samples across both configuration orders. All 32 real filtered searches
  selected the expected source and emitted consistent JSON metadata.
- Real explicit-group following retained both the overlapping and exclusive
  file, with each file's correct metadata, then exited successfully on SIGTERM.
  Source-list JSON retained each group's configured module and file count.
- Regression tests cover repeated forward/reverse map insertion, uppercase
  lexical precedence, directory/exact/glob overlaps, an earlier nonmatch,
  `where` JSON, source filters/default discovery, explicit selectors and
  nonoverlapping/built-in/ungrouped compatibility.
- Final `go test -race ./...`, `go vet ./...`, temporary-path build, formatting
  and `git diff --check` passed locally. Independent QA approved the patch after
  a fresh targeted race run with three repetitions.
- Static HTML parsing, unique IDs, internal anchors and new documentation text
  passed checks. Browser surfaces were unavailable (`iab` unavailable and an
  empty browser inventory), so desktop/mobile and light/dark rendering were
  not visually revalidated in this cycle. Only explanatory page text changed.
- `https://logc.com/` still fails TLS hostname verification with curl error 60.
  No TLS bypass or DNS/hosting changes were made; live deployment is unverified.

### Publication and next work

Implementation commit `30de72c` was pushed normally to origin/main and the
owner's original clean main checkout was fast-forwarded to that revision.
Its complete Linux/macOS, Go 1.22/stable CI matrix passed:
https://github.com/debugc-clis/logc/actions/runs/41187404462.
This documentation-only follow-up records the remote result.

Next priorities are copytruncate/partial-carry and explicit subprocess-
cancellation coverage, then validated Homebrew packaging. The existing domain
TLS issue remains an external deployment blocker; page source is published,
but neither a new live deployment nor visual page validation is claimed.

## 2026-11-02 — Finish journal cancellation before returning

### PM scope and reproduction

Selected streaming lifecycle resilience: observable same-inode copytruncate
with a buffered partial line, plus cancellation of local external log readers.
PM defined separate semantics for follow and watch and excluded guarantees
about unseen truncation/regrowth, blocked output writers or process trees.

The starting checkout was clean at `44ab91c`, matched origin/main and had
passing CI. No open PRs were listed; Homebrew issue #2 remains open. Work used
an isolated temporary clone with separate PM, Staff Go engineering and QA agents.

New cancellation tests reproduced a journal-watch defect on original HEAD:
the entry point could return before its immediate producer was reaped. A silent
journal scanner also returned `signal: killed` instead of the context error.
Copytruncate and Docker cancellation already passed the coordinator's baseline
CLI checks; copytruncate coverage is a regression addition, not a new runtime fix.

### Implemented changes

- On journal-watch cancellation, close the local reader, stop the immediate
  producer, and wait for the scanner worker to finish before returning.
- Keep command `Wait` ownership in the scanner and normalize cancellation to
  the context error, including completion/cancellation races. Normal completion
  continues processing already-buffered journal events before its final render.
- Add 16 copytruncate combinations: follow/watch, open descriptor/path polling,
  observed empty truncation/shorter rewritten content, and ordinary/long carry.
  Follow emits eligible old carry separately once; watch discards it. New
  complete lines are observed once and carry truncation state is cleared.
- Add live-producer readiness handshakes and cancellation/reaping coverage for
  system, Docker, journal watch, a separately owned journal command context,
  silent scanner reads, and scanner sends with no channel consumer.
- README explains copytruncate's observation limits and local-process cleanup;
  the landing page clarifies that stopping a view leaves containers/services
  running. No new flags, dependencies or file-following logic were introduced.

### Verification

- Final coordinator `go test -race ./...`, vet, temporary-path build, formatting
  and `git diff --check` passed locally on macOS. Engineering repeated new race
  regressions 20 times; independent QA repeated them ten times and also passed
  the full race suite and overflow/normal-buffered-exit regressions.
- Coordinator tested real CLI follow/watch through same-inode truncation with
  a partial-line barrier, and Docker cancellation on SIGINT and SIGTERM using
  an isolated mock Docker producer. Baseline and updated behavior preserve
  complete new events, reject cross-truncation joins, exit successfully and
  leave no immediate mock Docker log-reader process after CLI exit. No real
  containers, journal service or production logs were used.
- Browser checks passed for the updated watch description at actual desktop
  1280 px and emulated mobile 390 px in light/dark modes, with page widths equal
  to their viewports and all internal anchors resolving. Screenshots were
  inspected in tool output; saving them to the temporary artifact directory
  was blocked by the browser tool's workspace policy and is not claimed.
- The live `https://logc.com/` TLS hostname error remains unchanged (curl 60).
  No bypass or DNS/hosting changes were made; live deployment is unverified.

### Publication and remaining work

Implementation commit `8d15612` was pushed normally to origin/main and synced
into the owner's original clean main checkout. The complete Linux/macOS,
Go 1.22/stable CI matrix passed, including race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/41419023847.
This documentation-only follow-up records the remote outcome.

Remaining work includes validated Homebrew distribution (issue #2), optional
shell completions/manual pages and maintenance of the CI action runtimes.
Existing blocking-output and unobserved copytruncate limitations remain
documented. Website source updates are published; live deployment remains
unconfirmed because of the existing domain TLS mismatch.

## 2026-11-04 — Reject misleading relative search windows

### PM selection and reproduction

Prioritized predictable incident time windows over optional shell completion.
An SRE typing `--since -1d` could silently get a future cutoff and no evidence,
while `--since +Infd` or a huge day count could select unexpected history.
The original binary accepted all eight coordinator probes (zero, negative,
nonfinite and overflowing day/week values) with exit 0; ordinary zero/negative
Go durations already failed validation. No customer-frequency claim is made.

The original checkout was clean at `c6b7a79`, matched remote main, and had
passing CI. Issue #2 (Homebrew) remains open and no open PRs were listed.
An exclusive temporary lock and isolated clone avoided overlapping writes.
Separate PM, Staff Go engineering and independent QA agents were delegated.

### Changes and acceptance

- Guard day/week floating-point conversions before converting to a duration:
  require at least one nanosecond and strictly less than 2^63 nanoseconds.
  Zero, negatives, NaN, infinities, overflow and sub-nanosecond windows now
  produce the existing `invalid --since` error instead of a misleading cutoff.
- Preserve positive fractional days/weeks, Go durations, `today`, local dates,
  quoted local date-times and RFC3339 timestamps. Future absolute dates remain
  valid. Docker's native `--since` forwarding is deliberately unchanged.
- Add table-driven parser regressions including adjacent floating-point range
  boundaries, underflow, accepted fractions and all supported absolute formats.
- README and landing options explain positive windows and Docker's exception;
  correct the README's timezone-less RFC3339 example by adding `Z`.
  No new dependencies, flags or streaming implementation changes were made.

### Verification and publication

- Coordinator targeted race tests repeated ten times, full `go test -race
  ./...`, vet, temporary-output build, gofmt and `git diff --check` passed
  locally on macOS with Go 1.22.2.
- Independent QA passed the full race suite, vet/build/format checks, 252
  invalid-window CLI cases (including explicit follow, JSON and kernel system
  views), 15 valid-input CLI cases and six stub-backed Docker passthrough cases.
  No blocking review findings remained. Native Linux journald and real Docker
  integrations were not exercised locally; remote CI is tracked separately.
- Forty-three isolated actual-CLI cases passed: 36 malformed windows rejected
  with exit 2 and empty stdout across file search, watch and system commands;
  four positive windows selected the expected events and three absolute
  formats retained their behavior. No production services or logs were used.
- Browser screenshots verified the changed option at desktop 1280 px and
  mobile 390 px in light/dark modes. Document width matched viewport width;
  internal anchors resolved and GitHub links target debugc-clis/logc.
- `https://logc.com/` still fails TLS hostname validation (curl error 60).
  No TLS bypass, deployment project or production configuration was changed.
  Website source publication does not establish a successful live deployment.

Implementation commit `0569c45` was pushed normally to remote main. Two SSH
attempts stalled and were stopped; a fallback using the existing authenticated
HTTPS connection eventually succeeded after more than a minute, resolving the
temporary publication blocker. No force push or remote configuration change
was used. The original clean main checkout was fast-forwarded to the published
implementation. Remote CI has passed both Linux jobs (Go 1.22 and stable);
the two macOS jobs remain queued, so the full matrix is not yet claimed passed:
https://github.com/debugc-clis/logc/actions/runs/41860392275.

Next priorities remain validated Homebrew packaging (issue #2), optional shell
completion/manual pages, and CI action runtime maintenance.

## 2026-11-06 — Recover the cross-platform CI gate

### PM scenario and root cause

Selected a broken verification gate before adding shell completion or another
product feature. Both previous runs ultimately failed after the last report:
https://github.com/debugc-clis/logc/actions/runs/41860392275 and
https://github.com/debugc-clis/logc/actions/runs/41861027959.
Their Linux jobs passed; macOS jobs were cancelled before executing any step.
The latest jobs had empty runner names and annotations stating that no hosted
runner was acquired after multiple attempts, with macOS arm64 capacity warnings.
This is infrastructure evidence, not a reproduced Go test regression.

The original checkout was clean at `8793729` and matched origin/main. No open
PRs were listed; Homebrew issue #2 remains open. Work used an exclusive lock,
an isolated temporary clone and separate PM, Staff engineering and independent
QA roles. Acceptance requires keeping all four OS/toolchain combinations and
all race/vet/build checks; queued or cancelled jobs must not count as success.

### Changes and verification

- Replace the capacity-constrained `macos-latest` arm64 label with the explicit
  standard `macos-15-intel` runner. Preserve Linux/macOS times Go 1.22/stable,
  `fail-fast: false`, and every race-test, vet and build command. No skipped
  jobs, paid runners or `continue-on-error` were introduced. This replaces
  hosted ARM execution with Intel execution; it does not add architecture
  coverage. Local validation still runs on macOS arm64.
- Move checkout and setup-go to their verified v6 Node 24 actions, removing
  reliance on the deprecated Node 20 action runtime. Explicit Go versions and
  `cache: false` are unchanged. No Go dependencies or CLI behavior changed.
- Engineering validated YAML syntax and structure with Ruby, including all
  four matrix combinations and unchanged trigger/check semantics. Coordinator
  full local race tests, targeted parser regressions, vet, a unique temporary
  build, gofmt verification and `git diff --check` passed.
- Official sources verified before changing the workflow:
  [standard runner labels](https://docs.github.com/en/actions/reference/runners/github-hosted-runners),
  [checkout v6 metadata](https://raw.githubusercontent.com/actions/checkout/v6/action.yml),
  [setup-go v6 metadata](https://raw.githubusercontent.com/actions/setup-go/v6/action.yml).
  Both actions declare Node 24. Their hosted-runner execution still requires
  remote verification; local YAML parsing is not a substitute.
- README and landing page were intentionally unchanged because no command or
  user-facing behavior changed. Homebrew remains under construction. Existing
  `https://logc.com/` still fails certificate hostname validation (curl 60);
  no deployment or production configuration changes were made.

Independent QA approved the minimal workflow diff and separately passed YAML
contract checks, full race tests (9.987 seconds), vet, an isolated build and
diff checks on macOS arm64/Go 1.22.2. Coordinator isolated CLI JSON search and
invalid-window rejection smoke tests also passed. No blocking findings remain.
Publication and remote results are recorded below when available.

Implementation commit `be8d7bf` was normally pushed to origin/main and the
original clean main checkout was fast-forwarded to it. HTTPS publication was
rejected because the existing OAuth identity lacks the workflow scope; the
already-configured SSH identity successfully published without requesting new
credentials or widening permissions. The complete replacement CI matrix passed:
https://github.com/debugc-clis/logc/actions/runs/42250299181.
All four jobs acquired hosted runners and ran race tests, vet and builds.
The macOS Go 1.22 job logs explicitly report `go1.22.12 darwin/amd64` and
`GOARCH=amd64`; both macOS jobs succeeded. CI recovery is therefore confirmed
for the new Intel matrix, not inferred from configuration or a successful push.
This documentation-only follow-up records the verified outcome.

Next priorities: validated Homebrew packaging, optional shell
completion/manual pages, and revisiting hosted ARM coverage when capacity is
available. Do not weaken the CI gate to make the status green.

## 2026-11-08 — Keep Docker JSON attached to the right container

### PM scenario and reproduction

Selected source attribution correctness before optional shell completion.
An SRE piping Docker JSON into a service-correlating script could silently
receive an option value as the container identity. On the original binary,
`logc docker api --tail 100 --follow=false --json` emitted
`path=docker:--follow=false` and `module=--follow=false`; using `--since 30m`
after the container emitted `docker:30m`. A temporary Docker stub reproduced
both cases without a daemon. This is an observed defect, not a demand estimate.

The original checkout was clean at `85dbf35`, matched remote main and had
passing complete CI. Homebrew issue #2 remains open; no open PRs were listed.
Work used an isolated clone and exclusive lock, with separate PM, Staff Go
engineering and independent QA agents and disjoint write scopes.

### Changes and acceptance

- Identify the container separately from Docker's value and boolean options,
  whether options precede or follow it. Use the resulting identity for JSON
  `path`, `category=container` and `module`, including container IDs.
- Handle documented long option values and equals forms, `-n` attached/separate
  values, and short boolean bundles without reordering the forwarded arguments.
  Shared inspection also recognizes explicit bundled/short follow flags and
  avoids interpreting an option value as a follow flag. Default following and
  explicit `--follow=false` remain supported; native Docker still owns errors.
- Preserve existing logc view-option stripping and `--` separator behavior.
  No new local Docker option validation, dependencies or stream lifecycle
  changes were introduced. Official option reference:
  https://docs.docker.com/reference/cli/docker/container/logs/.
- Add retained table regressions and helper-process tests using a temporary
  Docker executable, independently asserting exact argument forwarding and
  JSON source, category, module and event content. No real containers are used.
- README explains the corrected JSON identity with a non-following example;
  the landing Docker example now places native options after the container.
  Homebrew remains explicitly under construction.

### Verification and publication

Coordinator reproduced the original JSON defect and repeated targeted race
tests three times. Browser screenshots verified the changed Docker description
at desktop 1280 px and mobile 390 px in light and dark modes; page width matched
viewport width, internal anchors resolved, and GitHub links point to
debugc-clis/logc. Temporary browser settings and the test tab were cleaned up.

Final coordinator full race tests (16.188 seconds), vet, a unique temporary
build, formatting and diff checks passed. The README JSON pipeline and landing
command also passed isolated CLI smoke tests. Independent QA passed 82 CLI
checks against its final build, including exact argv, container IDs, separator
semantics, filters, case-insensitive matching, TTY colors and five simulated
native errors. QA separately passed targeted tests, full race tests (16.311
seconds), vet/build/format checks, and found no blockers. Command helper tests
have a ten-second deadline. All CLI integrations used stubs, not real Docker.

Remote publication results are recorded below when available.
Existing `https://logc.com/` still fails HTTPS hostname
verification (curl 60); no TLS bypass or deployment configuration changes were
made, and live site deployment is not claimed.

Implementation commit `c2a1fc6` was pushed normally to origin/main and the
original clean main checkout was fast-forwarded to it. Its complete four-job
Linux/macOS Intel, Go 1.22/stable matrix passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/42466059943.
This documentation-only follow-up records that confirmed remote outcome.
Website source is published in the same implementation commit; the existing
domain TLS mismatch still prevents confirming the live deployment.

Next priorities: validated Homebrew distribution (issue #2), bounded-memory
search-output review for very large histories, and optional shell completion.

## 2026-11-11 — Bound selected search results without dropping matches

### PM scenario and evidence

Selected dense incident-history searches before optional shell completion.
`searchPaths` collected every selected line through `scanLogPath` before
rendering a file. Existing scanner iteration already supported bounded delivery,
so the chosen scope is selected-result buffering, not a new search engine.
PM approved explicit compatibility, context/dedup and partial-read semantics.

The original checkout was clean at `70cf403`, matched origin/main and had a
passing complete CI matrix. Homebrew issue #2 remains open; no open PRs were
listed. Separate PM, Staff Go engineering and independent QA roles worked in
an isolated clone guarded by an exclusive lock; write scopes did not overlap.

The coordinator reproduced the resource issue using an isolated 65,536-line,
65,994,752-byte regular log and stdout redirected to `/dev/null`. The original
binary reported 65,536 matches and peak RSS 121,880,576 bytes; the updated binary
reported the same count with peak RSS 11,599,872 bytes. These are one local
macOS fixture's measurements, not an OOM reproduction, general performance
guarantee or bound on total process memory.

### Implemented contract

- Search output uses the existing streaming selector and batches at most 256
  emitted rows or 1 MiB of undecorated text, including duplicate-count suffixes.
  One scanner-accepted line larger than the byte limit occupies its own batch.
  JSON escaping/metadata, scanner state and requested before-context add memory.
- Preserve selected order, context overlap, separators, ignore/time filters
  and raw direct-match totals. Deduplication carries one pending run across
  flushes and keeps the existing `line  × N` format; it does not retain history.
- Small successful output remains one block with `N matches`. Larger files
  emit `search continues` blocks followed by a nonempty `N matches total`
  block. JSON fields remain unchanged, but one path can have multiple blocks.
- On read error, retain and label the selected readable prefix, including
  pending dedup state, with `N matches before read error`; keep stderr details,
  include prefix matches in totals and continue other files. This iteration
  deliberately does not change the existing search-error exit-code policy.
- No log writes, temporary log spooling, new flags or dependencies were added.
  Production scanner/context and follow/watch implementations are unchanged.
  README and landing page document batching and incomplete-read warnings;
  Homebrew remains explicitly under construction.

### Verification and publication

Retained regressions cover plain/gzip input, row/byte limits and exact EOF
boundaries, an oversized accepted row, context/filter order, duplicate runs,
raw counts, small text output, no matches and readable prefixes after errors.
A checking writer validates dense output without accumulating it. A first-
batch writer truncates its own temporary fixture to prove emission occurs
before the original EOF, not just after a full-file collection.

Coordinator targeted race tests, full race tests, vet, unique temporary build,
gofmt verification and diff checks passed locally. Independent QA and final
remote results are recorded below when available. Independent QA passed
baseline/candidate CLI comparisons for boundaries, bytes/UTF-8/escaping,
context/filter/time behavior, cross-batch dedup and partial read errors. Dense
JSON output flattened to the same 65,536 lines and SHA-256, split into 256
bounded blocks. Its separate RSS recheck measured text 115,195,904 to
11,894,784 bytes and JSON 279,592,960 to 11,993,088 bytes for that fixture.
QA also passed full race/vet/build/format checks and isolated search-follow
append, rotation, truncation, discovery and SIGTERM checks. No blockers remain;
these are local macOS results, not Linux CI or universal memory guarantees.
Browser screenshots verified
the updated search description at desktop 1280 px and mobile 390 px in both
light/dark modes, with matching document/viewport widths and valid internal
anchors. GitHub links target debugc-clis/logc; temporary emulation was reset.

The existing `https://logc.com/` certificate hostname mismatch remains (curl
60). No TLS bypass or production deployment changes were made; source
publication is not proof of a successful live deployment.

Next priorities: define explicit failed/partial-search exit semantics, validate
Homebrew distribution (issue #2), and optional shell completion. Keep context
memory and synchronous-output limitations separate from selected-output bounds.

Implementation commit `a6dc91f` was normally pushed to origin/main and the
original clean main checkout was fast-forwarded to it. The complete four-job
Linux/macOS Intel, Go 1.22/stable CI matrix passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/42993274116.
This documentation-only follow-up records the remote result and clarifies that
`max_batch_lines` controls live file-follow flushing, not the new fixed search
batch limits. Website source is published; the existing TLS issue still means
live deployment is not confirmed.

## 2026-11-13 — Return failure for incomplete file searches

### PM scope and reproduction

Selected explicit search-status propagation before new features: a matching
result must not imply that every selected file was successfully searched.
On the original CLI, a temporary gzip file with a corrupted checksum emitted
one readable JSON event, a `before read error` suffix and a checksum diagnostic,
but still exited 0. Historical search-follow could then enter a live stream,
masking its incomplete startup phase. No production logs/services were used.

The original checkout was clean at `8e3d53d`, matched origin/main and had
passing full CI. No open PRs were listed; Homebrew issue #2 remains open.
Separate PM, Staff Go engineering and independent QA agents worked in an
isolated clone with disjoint write scopes and an exclusive iteration lock.
PM approved completing the whole initial search before failing, rather than
abandoning healthy sources at the first error.

### Implemented status contract

- `searchPaths` explicitly returns both matches and an error. It still attempts
  all selected paths, preserves readable prefixes and totals, and emits one
  detailed diagnostic per failed path. Only a failure count is accumulated;
  the final summary does not retain an unbounded list of error values.
- Completed finite file searches return 0, including zero matches. Any selected
  file read failure returns 1, even if other files have matches; existing CLI
  argument/regex/time validation keeps exit 2. JSON fields, bounded batches,
  context/dedup and candidate-selection rules remain unchanged.
- If an initial `-f` search has a read failure, finish collecting the other
  files' evidence, report that live follow was not started and exit 1. The
  diagnostic explains an explicit `--current` retry for a directory/active
  source with broken archives; that skips history, not active-file errors or
  repairs. Traditional system-file historical bootstrap also returns its
  search error before creating a follower, without an inapplicable retry hint.
- Plain follow, watch, Docker and native journal streams are unchanged. No
  new flags, dependencies or production log writes were introduced.
- README and landing examples explain 0/1/2, incomplete-history follow startup
  and deliberate active-only recovery. README notes that Bash/zsh pipelines
  need `pipefail` to retain the producer's nonzero status. Homebrew remains
  explicitly under construction.

### Verification and publication

New retained regressions exercise actual CLI status and output for corrupt
gzip headers/checksums, oversized lines with/without readable prefixes,
mixed-file ordering, no matches, time-only searches, invalid arguments and
failed follow startup. Existing batching/follow tests now assert explicit
returned errors. Unit coverage also checks missing files, multiple failures,
empty candidate lists and system-file bootstrap without a real system service.

Independent QA passed 117 final CLI assertions, including a five-file fixture
with three failures and seven retained matches, a 700-line partial gzip across
batches/dedup, active-only recovery and normal follow append/SIGTERM exit 0.
It separately passed uncached targeted race tests (5.972 seconds), full race
tests (20.903 seconds), vet, isolated build, formatting and diff checks on macOS.
No blocking findings remained; these are not remote Linux CI results.

Coordinator final targeted race tests (6.294 seconds), full race tests (21.164
seconds), vet, unique temporary build, gofmt verification and diff checks passed
on macOS arm64/Go 1.22.2. Test fixture builds have 60-second deadlines and CLI
checks have five-second deadlines. Additional independent QA passed 16 actual
Bash/zsh pipelines through cat/jq, with and without pipefail: failures remain
status 1 with pipefail but are masked by a successful consumer without it.
Healthy input remains 0. This confirms the documented shell limitation.

Remote publication results are recorded below when available.
Browser DOM/screenshots verified the changed search and
search-follow descriptions at 1280 px desktop and 390 px mobile in light/dark
modes, with no page overflow, valid internal anchors and current GitHub links.
Emulation was reset and the isolated test tab was closed.

The existing `https://logc.com/` certificate hostname mismatch remains (curl
60). No TLS bypass or production deployment changes were made, and live site
deployment is not claimed. Next priorities remain validated Homebrew
distribution (issue #2), bounded requested-context review and shell completion.

Implementation commit `a20562f` was normally pushed to origin/main and the
original clean main checkout was fast-forwarded to it. Its complete four-job
Linux/macOS Intel, Go 1.22/stable CI matrix passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/43398388049.
This documentation-only follow-up records the confirmed remote outcome.
README and landing-page source are published; the existing certificate issue
still prevents confirming a live website deployment.

## 2026-11-15 — Safely handle large context requests on small logs

### PM selection and reproductions

Selected two concrete context correctness defects rather than introducing an
arbitrary context-memory cap. On the original binary, a two-line temporary
file searched with `-C 9223372036854775807` panicked with `makeslice: cap out of
range`: the scanner reserved the full requested before-window before seeing
any rows. The coordinator also reproduced snapshot selection returning no
rows for a middle match with MaxInt after-context, because index addition
overflowed. Neither reproduction required large allocations or real services.

The original checkout was clean at `af81b6d`, matched origin/main and had a
passing full CI matrix. Homebrew issue #2 remains open and no open PRs were
listed. Separate PM, Staff Go engineering and independent QA roles worked in
an isolated clone under an exclusive lock with disjoint write scopes.

### Implemented changes and limits

- File-search before-context grows only as actual rows are observed; regex-free
  time queries do not retain unused context. A large valid request on a small
  file no longer preallocates for unseen rows or panics from that allocation.
- Snapshot selection compares requested after-context with remaining rows
  before adding indices, keeping middle/last matches and available context
  instead of losing them to integer overflow.
- Preserve requested context, filters, ordering, separators, match counts,
  deduplication and the existing 0/1/2 search status contract. No context is
  silently truncated and no new limit, flag or dependency is introduced.
- This is not a global memory bound: actual retained context still scales
  with the request and observed line sizes. Follow and external-stream context
  storage are not changed. README and the landing option note state this
  limitation; Homebrew remains explicitly under construction.

### Verification and publication

Retained tests cover MaxInt context for plain/gzip searches, time-only queries,
middle/last snapshot matches, normal overlap and ignore/time filtering. Actual
CLI tests use tiny logs, a 60-second build deadline and five-second run deadlines.
The coordinator confirmed the original panic now returns the exact two selected
rows, one direct match and exit 0. Targeted race tests (1.605 seconds), full
race tests (21.013 seconds), vet, unique-path build, formatting and diff checks
passed locally on macOS arm64/Go 1.22.2.

Independent QA passed 273 final CLI executions plus four 704-row cross-batch
cases and 1,200 randomized snapshot-oracle cases under race. It checked empty
and tiny files, plain/gzip, matching/no-match/time-only queries, filters, dedup,
JSON counts and invalid context values still exiting 2. Its uncached full race
suite (21.313 seconds), vet/build/format and diff checks also passed, with no
blocking findings. These are local results, not yet remote Linux CI evidence.

Browser DOM/screenshots verified the updated context option at desktop 1280 px
and mobile 390 px in light/dark modes. Page widths matched their viewports;
internal anchors and GitHub links were correct. Temporary emulation was reset
and the test page was closed. The existing `https://logc.com/` certificate
hostname mismatch persists (curl 60); no TLS bypass or production configuration
changes were made. Publication and remote CI results are recorded below.

Next priorities: validated Homebrew distribution (issue #2), an explicit
context-budget policy if operational evidence warrants one, and shell
completion. Do not describe lazy context growth as bounded total memory.

Implementation commit `2695b5c` was normally pushed to origin/main and the
original clean main checkout was fast-forwarded to it. The complete four-job
Linux/macOS Intel, Go 1.22/stable CI matrix passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/43697941563.
This documentation-only follow-up records the confirmed remote result.
Website source is published; the existing TLS mismatch still prevents
confirming a live deployment.

## 2026-11-17 — Optional static Bash completion

### PM scenario and selection

An operator moving between file search, watch and Docker should not need to
memorize every command's flags during an incident. The PM selected the existing
shell-completion backlog, limited to Bash 3.2+ and static suggestions rather
than dynamic log/source discovery. This is a new optional convenience, not a
repair to search semantics: the baseline interpreted `completion bash` as a
normal search and produced no script.

The original checkout was clean at `4d7ccab`, matched origin/main and had a
passing CI matrix. Homebrew issue #2 remains open and no open PRs were listed.
Separate PM, Staff Go engineering and independent QA agents worked with disjoint
write scopes in an isolated clone under an exclusive iteration lock.

### Shipped behavior and limits

- `logc completion bash` prints a deterministic script before loading config.
  Enable it explicitly with `source <(logc completion bash)` in Bash; no startup
  file is edited. Missing/unsupported shells or extra arguments return 2;
  completion help returns 0 and output write failures return 1.
- Tab offers static commands, subcommands and command-specific flags, with
  native filename fallback. Only the literal first argument selects a command
  mode; option values and a completed `--` suppress inappropriate suggestions.
  Docker split equals/colon value fragments are covered by synthetic regressions.
- Tab uses Bash built-ins, not logc, Docker, journalctl or discovery commands.
  Native filename fallback still reads the local directory. No dynamic group,
  module, container, process or port enumeration, other shells or dependencies
  were added. Existing log readers and follow/rotation logic are unchanged.
- `completion` is newly reserved as a first-word command. README documents
  `logc ./completion` and `logc -- completion` target escapes; CLI regressions
  verify escaped searches. README and landing-page command guide now describe
  activation and limitations. Homebrew remains explicitly under construction.

### Verification and publication

Coordinator completion race tests (2.154 seconds), full race suite (21.987
seconds), vet, unique-path build, formatting and diff checks passed locally on
macOS arm64/Go 1.22.2. A generated-script smoke passed Bash syntax checking,
activation and watch flag selection with an unavailable config path. Tests also
cover invalid configuration, output failures, caller IFS preservation, flag
scope, value suppression, `--`, and reserved-target escapes.

Independent QA exercised real Bash 3.2.57 PTY Tab completion for paths with
spaces and shell-special characters, native fallback after `--`, config
subcommands, and watch/Docker isolation. A malicious-looking filename remained
escaped and inert; external-command traps were untouched. Generation with an
unread FIFO config did not block. Source was silent and preserved unrelated
completion registrations and tested shell settings. QA found a synthetic
split-colon value issue; engineering added a failing reproduction and fixed
value continuation before publication. Host PTY did not itself split these
values; remote Linux coverage is a separate CI result. Final independent QA
retested split-value continuation, 168 value positions under `set -u`, real PTY
paths, command scope and documentation, then passed its full race/vet/build
checks with no remaining blocking findings.

Browser screenshots verified the new card in the normal desktop light/dark
layout. DOM checks found no horizontal overflow at an effective 390 px mobile
viewport in either theme, and no broken internal anchors; project links point
to debugc-clis/logc. Mobile viewport screenshots returned a blank capture despite
the card's visible DOM bounds, so mobile visual verification is incomplete.
Temporary viewport/theme changes were restored and the test tab was closed.
`https://logc.com/` still fails certificate hostname verification (curl 60).
No TLS bypass or production configuration changes were made. Commit, push and
remote CI results are recorded below after publication.

Next priorities: verified Homebrew distribution (issue #2), tagged binary
release validation, and manual pages/other-shell completion based on demand.
Keep dynamic source completion out of the default Tab path unless its cost and
privacy behavior are explicitly designed and tested.

Implementation commit `181cc84` was normally pushed to origin/main and the
original clean main checkout was fast-forwarded to it. The complete four-job
Ubuntu/macOS Intel, Go 1.22/stable CI matrix passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/44053598109.
This includes the generated Bash regression suite on Linux; it is not a claim
of Linux interactive PTY testing. This documentation-only follow-up records the
confirmed result. Website source is published, but the TLS mismatch prevents
confirming a live deployment.

## 2026-11-19 — Do not silently omit explicit search sources

### PM scenario and reproduced gap

During a cross-service incident, an operator supplies several targets and one
explicit `-m ERROR` expression. The original CLI accepted an existing temporary
file followed by invalid `:99999`, printed that file's rows, and returned 0.
`interpretPositionals` discarded the consumed-target count, so a failed later
selector could be mistaken for a complete search across all requested sources.
The coordinator and PM independently reproduced this using isolated fixtures.

The clean main checkout and origin/main were at `43f9e23`; both the previous
feature and documentation CI runs passed. Issue #2 (Homebrew) remains open;
no open PRs were listed. A separate PM ranked this correctness issue ahead of
configuration-section typo handling and explicitly empty time-window arguments.
Staff Go engineering and independent QA used disjoint write scopes in an
isolated clone with an exclusive iteration lock.

### Implemented behavior and boundaries

- With a nonempty `-m` / `--match` expression, require the positional source
  resolver to consume every token. A rejected later selector now returns 1
  before printing search rows or starting live follow, including JSON mode.
  The diagnostic identifies the selector rather than reporting success for a
  silently reduced source set.
- Preserve implicit positional expressions, multiple valid sources, no-target
  default discovery, source filters and active/history selection. This is not
  stricter file-existence validation: underlying empty-group, unmatched-glob and
  missing-literal-path resolution rules are unchanged, but an unconsumed empty
  target in a combination now fails instead of being ignored. Empty match values
  retain their previous interpretation. Watch already checks consumed targets;
  its behavior is unchanged.
- No new flags, dependencies, log writes, streaming buffers or rotation changes.
  README and the landing search example explain the explicit-source contract
  and demonstrate a two-file recent search. Homebrew stays under construction.

### Verification and publication

Coordinator targeted race tests passed (2.320 seconds), then the full race suite
(23.360 seconds), vet, unique-path build, Go formatting and diff checks passed
on macOS arm64/Go 1.22.2. The actual original reproduction now exits 1 with
empty stdout and a diagnostic naming `:99999`; a valid two-file JSON smoke
returns both rows and exit 0. Regression cases cover rejected first/middle/last
selectors, both match spellings, terminal/JSON, all/current/follow modes,
valid/default/implicit searches and preserved empty-source semantics.

Desktop screenshots verified the updated search card in light/dark modes.
At an effective 390 px mobile viewport the DOM had no horizontal overflow in
either theme; internal anchor checks passed and project links use the correct
repository. Mobile screenshot capture again returned blank despite valid DOM
bounds, so full mobile visual verification is not claimed. Viewport/theme were
restored and the owned test tab closed. The existing `https://logc.com/`
certificate hostname mismatch persists (curl 60); no TLS bypass or production
infrastructure changes were made. Independent review and publication results
are recorded below after completion.

Independent QA passed 72 isolated CLI failure cases and reviewed 22 compatibility
comparisons: 20 retained baseline behavior, and two previously ignored trailing
empty sources now correctly fail. It passed final targeted race tests, vet,
build, formatting and diff checks with no blocking code findings. Its request
to clarify the empty-source documentation was incorporated. Journald source
combinations were statically reviewed, not exercised against a real service.
After all engineering edits stopped, coordinator repeated uncached targeted
race tests (2.002 seconds), full race tests (22.919 seconds), vet, build,
formatting and diff checks successfully, and fetched unchanged origin/main.

Next priorities: review unknown configuration sections and explicitly empty
`--since` values with compatibility tests; validate Homebrew distribution and
tagged binary releases. Output-write failure propagation is another separate
review candidate, not part of this source-resolution fix.

Implementation commit `d2a883b` was normally pushed to origin/main and the clean
original main checkout was fast-forwarded to it. The complete four-job Ubuntu
and macOS Intel, Go 1.22/stable CI matrix passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/44493702452.
This documentation-only follow-up records that confirmed result. Repository
website source is pushed; live deployment is still unconfirmed because of the
existing certificate hostname mismatch.

## 2026-11-21 — Reject explicitly empty time windows

### PM scenario and selection

An incident script supplies `--since "$WINDOW"`, but WINDOW is empty. The
baseline accepted the empty argument as an omitted option: an isolated file
search printed rows and returned 0. Without an expression, that same loss of
intent can select default follow mode. The PM chose this bounded correctness
fix ahead of unknown config sections, distribution work and output-write status.

Main was clean at `3fe54ea` and matched origin/main; both previous CI runs were
green. Homebrew issue #2 remains open and no open PRs were listed. Separate PM,
Staff Go engineering and independent QA roles used an isolated clone and an
exclusive iteration lock; coordinator owned the documentation changes.

### Behavior and boundaries

- The shared CLI parser rejects an explicit empty `--since` at that occurrence,
  before assigning its value. Ordinary, watch and system commands exit 2 with
  `invalid --since ""`, without emitting log rows or starting follow/producers.
  A later valid occurrence cannot hide an earlier empty one.
- Omitted options, valid/repeated-valid windows and missing-value errors retain
  their contracts. `parseSince("")` still represents an absent window internally.
  Docker's separate native argument forwarding is unchanged. No new equals
  syntax, whitespace normalization, flags, dependencies or log-reader changes.
- README explains empty shell variables and omission; the landing-page option
  description distinguishes rejection from normal defaults. Homebrew is still
  explicitly under construction.

### Verification and publication

Engineering reproduced the parser failure before implementing the three-line
guard. Behavioral tests cover root default/finite/follow/JSON, selectors,
watch/discovery and system/JSON; empty, empty-then-valid, valid-then-empty and
missing values; valid controls, the internal absent sentinel and Docker argument
forwarding. Temporary fixtures and external-command traps avoid real services.
Final coordinator and independent review results are recorded below.

Coordinator uncached targeted race tests (1.608 seconds), full race tests
(22.873 seconds), vet, unique-path build, formatting and diff checks passed
locally on Go 1.22.2/macOS arm64. The baseline CLI reproduction now returns 2
with empty stdout and the exact diagnostic; a valid one-hour JSON control
still returns the isolated matching row. Independent QA passed 40 negative CLI
cases and 10 fake-Docker comparisons, including repetition orders and native
equals forwarding, then passed its uncached full race/vet/build checks. It
found no blocking issues and confirmed documentation accuracy. Real live
watch/system producers were not exercised; no streaming code changed.

Static HTML parsing verified internal anchor targets, repository links, the
Homebrew notice and new wording. The browser connection was unavailable, so
desktop/mobile and light/dark visual verification could not run this cycle;
only prose changed, with no layout/style edits. The owned local server stopped.
`https://logc.com/` still fails certificate hostname verification (curl 60).
No TLS bypass or production infrastructure changes were attempted. Source
publication, CI and confirmed live deployment remain separate outcomes.

Next priorities: compatibility-reviewed unknown configuration sections,
validated Homebrew/tagged binary installation, and output-write failure status.

Implementation `6c96092` was normally pushed to origin/main; the original clean
main checkout was fast-forwarded to it. All four Ubuntu/macOS Intel and Go
1.22/stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/44888155972.
This documentation-only follow-up records the confirmed remote result. The
website source is published, but live deployment remains unconfirmed due to
the existing certificate mismatch.

## 2026-11-23 — Reject unknown nonempty configuration sections

### PM scenario and compatibility decision

An operator mistypes `[group.api]` as `[grop.api]`. The baseline silently left
group context and applied following global keys: a temporary config with that
header and `lines=3` returned 0 from `config show`, displaying global `lines=3`.
Coordinator reproduced this without production logs or services. The PM chose
header validation ahead of output-write status and distribution publication.

The checkout was clean at `78bd7c1`, matched origin/main, and both prior CI runs
passed. Homebrew issue #2 remains open and no open PRs were listed. Separate PM,
Staff Go engineering and independent QA roles used disjoint write scopes in an
isolated clone under an exclusive iteration lock.

### Selected behavior and limits

- Reject unknown nonempty headers at the header itself with config path, line
  and section name. Documented source sections remain `[group.NAME]`; no bare
  group names or `[global]` / `[default]` aliases are introduced. Those formerly
  silent fallbacks now fail deliberately, so README includes migration steps.
- Preserve the existing empty `[]` / `[   ]` header as a leave-group operation,
  not a default reset or group deletion. Global keys can instead be placed
  before groups. Flat `group.NAME=PATH`, existing group names, repeated paths,
  metadata and global-key fallback inside valid groups remain supported.
  `[group.]` retains its existing empty-name error. Key-placement validation and
  malformed-header grammar are not broadened in this patch.
- Commands retain their existing config-error exit statuses; no partial config
  is printed or used after rejection. No dependency, log access, streaming,
  rotation or production infrastructure changes. README and the landing config
  description explain rejection and migration; Homebrew stays under construction.

### Evidence and publication

Implementation and independent QA results are recorded below after final checks.
Engineering first confirmed the new unknown-header regressions failed on the
baseline, then added a two-line guard. Tests cover header location/name,
empty-name errors, mixed flat/group forms, metadata/repeated paths, current
group-name grammar, blank resets, global-key fallback, missing-config defaults,
generated config and actual command statuses with isolated PATH/log fixtures.
Coordinator uncached targeted race tests (1.396 seconds), full race tests
(23.720 seconds), vet, unique-path build, formatting and diff checks passed on
Go 1.22.2/macOS arm64. The original config-show reproduction now exits 1 with
empty stdout and the exact path/line/section diagnostic. A valid group plus
`[]` still retains that group's path and applies `lines=3` globally.
Independent QA passed 66 rejected CLI cases with producer traps untouched and
no sentinel log output. Eight accepted configs retained byte-identical baseline
effective output and stable effective-config roundtrips. It verified config
path recovery still works, generated/missing configs and both blank reset forms,
then passed uncached full race tests (23.538 seconds), vet, build, formatting
and diff checks. README/page migration text matched behavior; no blocking
findings remained. These are local macOS results, not yet Linux CI evidence.
Browser connection remained unavailable, so desktop/mobile and light/dark visual
checks could not run. Static HTML parsing passed internal-anchor, GitHub-link,
Homebrew-notice and config-wording assertions. Only prose changed in the page;
no style/layout edits. The owned temporary server was stopped. The existing
`https://logc.com/` certificate hostname mismatch persists; no validation bypass
or production changes were attempted. Source publication, remote CI and live
deployment are tracked separately.

Next priorities: reproduce/audit output-write failure status; validate Homebrew
and tagged binary installation. Do not expand section validation into a new
configuration format without compatibility evidence.

Implementation `222b31c` was normally pushed to origin/main and the original
clean main checkout fast-forwarded. All four Ubuntu/macOS Intel and Go
1.22/stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/45144163865.
This documentation-only follow-up records the confirmed remote result. The
landing-page source is pushed; certificate failure still prevents confirming
the live deployment.

## 2026-11-25 — Fail visibly when file-search output cannot be written

### PM scenario and reproduction

An SRE exports file/gzip search results, but the destination rejects writes.
The baseline discarded block-write errors and returned success. Coordinator
reproduced this portably by giving stdout a read-only descriptor for a temporary
ordinary file: both terminal and JSON searches with a real match exited 0 and
printed a successful match count to stderr. No production services were used.
The PM selected bounded file-search failure propagation rather than a rewrite
of every command's output lifecycle.

The original main checkout was clean at `cb759e8`, matched origin/main, and both
previous CI runs passed. Homebrew issue #2 remains open; no open PRs were listed.
Separate PM, Staff Go engineering and independent QA roles used disjoint scopes
in an isolated clone under an exclusive iteration lock.

### Implemented behavior and limits

- A detected stdout error while emitting a file-search block must stop current
  scan delivery and later sources, preserve the write-error cause, and return
  1 without claiming a complete count. Input-read failures keep their existing
  partial-prefix/continue-other-files contract while output remains healthy.
- Failed historical search must not enter follow or recommend `--current` as
  a repair for the output destination. Shared system historical-file searches
  inherit this guard; live follow, watch, journald, Docker and other commands'
  output status are separate follow-up work. OS SIGPIPE handling is unchanged.
- Already emitted data can be partial, including a truncated last JSON block.
  No promise of atomic export, durable storage, zero scanner/gzip prefetch or
  universal write-failure detection. No dependencies or log writes are added.
  README/page explain the distinction and README includes a recent JSON export
  example. Homebrew remains explicitly under construction.

### Verification and publication

Implementation, independent review and final validation results are recorded
below after completion. Static HTML checks passed internal anchors, project
links, Homebrew notice and the scoped output-failure wording. Browser launch
was blocked by an existing occupied DevTools profile; no user browser was
terminated or profile changed. Desktop/mobile and light/dark visual checks
are therefore not claimed. Only page prose changed, with no styles/layout edits;
the owned local server was stopped. `https://logc.com/` still fails certificate
hostname verification (curl 60); no TLS bypass or production changes were made.
Repository source publication, CI and live deployment remain separate outcomes.

Engineering retained tests for initial/header/line/JSON errors, short writes,
middle/final/dedup batch failures, callback abort, FIFO-proven reader closure
and later-source avoidance, read/write error priority, historical system-file
bootstrap and eight real CLI read-only-stdout cases. Healthy and closed-pipe
subprocesses check default SIGPIPE behavior. A coordinator test refinement adds
a five-second bootstrap context deadline to prevent a regression hanging tests.

Independent QA reproduced the baseline and passed the eight final CLI cases,
extra writer/context/separator checks, plain/gzip descriptor cleanup and both
system historical windows. It verified read-error continuation, zero matches,
underlying error preservation, no writes after failure and no misleading retry
hint or complete count. Its uncached full race suite passed in 25.427 seconds;
normal vet, build, formatting and diff checks also passed. Extra temporary
overlay tests ran under race separately; their Go 1.22 virtual-file vet issue
was bypassed only for that overlay, not for repository vet. Documentation and
the redirect example matched tested behavior; no blocking findings remained.
After review and the bounded-test refinement, coordinator uncached targeted
race tests (1.698 seconds), full race tests (26.061 seconds), vet, unique-path
build, formatting and diff checks all passed on macOS arm64/Go 1.22.2. The
eight portable read-only-stdout smoke cases also returned 1 with output causes,
no successful totals and no archive retry hints. Origin/main was fetched and
remained unchanged before publication.

Next priorities: extend output-failure lifecycle handling to live readers in a
separate validated scope, then installation/distribution verification. Do not
describe finite-search protection as an all-command output guarantee.

Implementation `3fdccb9` was normally pushed to origin/main and the original
clean main checkout fast-forwarded. All four Ubuntu/macOS Intel and Go
1.22/stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/45646036148.
This documentation-only follow-up records the confirmed result, including
Linux FIFO/pipe regressions. Landing-page source is pushed; the existing TLS
mismatch still prevents confirming live deployment.

## 2026-11-27 — Stop file followers after detected output failure

### PM scenario and reproduction

A file follower loses its output destination but continues polling and holding
files. Coordinator reproduced the baseline with a read-only stdout descriptor
and isolated temporary logs: text and JSON followers both stayed alive after
0.7 seconds, then returned 0 on SIGTERM without an output diagnostic. The PM
selected file-backed follower lifecycle handling, following the previous finite
search fix, rather than expanding into all external readers and dashboards.

Main was clean at `6a03344`, matched origin/main, and both prior CI runs passed.
Homebrew issue #2 remains open and no open PRs were listed. Separate PM, Staff
Go engineering and independent QA roles used disjoint scopes in an isolated
clone under an exclusive iteration lock.

### Implemented behavior and boundaries

- Propagate initial/new-file/live/final-flush output errors through the file
  follower, stop subsequent output and polling/rescans, close retained source
  descriptors and exit 1. Preserve the underlying cause and source identity.
  Existing input/discovery failures remain report-and-continue behavior.
- Normal cancellation still performs the existing final flush and succeeds
  when that write succeeds. Detected write failure wins over cancellation,
  including shutdown dedup-summary output, without a second retry/flush.
- Cover default/targeted followers, search-follow's live file phase and
  traditional system-file fallback snapshots/follow. Watch, Docker, journald
  and other command output lifecycles remain separate work. Preserve OS SIGPIPE;
  do not promise interruption of a blocked write, atomic exports or durability.
- README and landing-page follow descriptions explain this scope and README
  adds a file-backed JSON follow example. No new flags, dependencies, log writes
  or production infrastructure changes; Homebrew stays under construction.

### Evidence and publication

Engineering, independent review and final validation results are recorded
below after completion. Static HTML checks passed internal anchors, repository
links, Homebrew notice and cancellation/follow wording. Browser launch was
blocked by an existing occupied DevTools profile; no user browser was stopped
or profile changed. Desktop/mobile and light/dark visual checks are not claimed.
Only page prose changed; the owned local server stopped. The existing
`https://logc.com/` certificate hostname mismatch persists (curl 60), so source
publication is not confirmation of a live deployment. No TLS bypass occurred.

Engineering retained text/JSON and short-write tests for initial/new/live/final
dedup blocks, cancellation/error precedence, system-file snapshot/history/live,
descriptor bounds/cleanup, healthy cancellation and SIGPIPE. Coordinator review
replaced sleep-based CLI assumptions with bounded readiness handshakes; live
search-follow tests now require the live diagnostic rather than accidentally
passing from a historical write failure. Two existing discovery-test callbacks
were adapted to the new error-returning rescan and assert healthy completion.

Independent QA validated the actual integrated repository without an overlay
or excluded tests, plus separate temporary race probes. It confirmed no later
source output/opening after failure, cause preservation and cleanup of 256
retained descriptors among 270 states. Its full race suite passed in 26.186
seconds, with vet/build/format/diff checks also passing and no blocking findings.
Coordinator final uncached targeted tests passed in 5.436 seconds, then full
race tests in 26.192 seconds, vet, unique-path build, formatting and diff checks
passed on macOS arm64/Go 1.22.2. Four isolated CLI smokes covered initial and
search-follow live output failure in text/JSON. These local results are distinct
from remote Linux CI; origin/main was fetched unchanged before publication.

Next priorities: independently scope output failure handling for watch or
external readers, and validate installation/distribution. Preserve separate
guarantees for files and service/container subprocesses until each is tested.

Implementation `7e06198` was normally pushed to origin/main and the original
clean main checkout fast-forwarded. All four Ubuntu/macOS Intel and Go
1.22/stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/45971373762.
This documentation-only follow-up records the confirmed remote result. The
landing-page source is pushed; the existing TLS mismatch still prevents
confirming a live deployment.

## 2026-11-27 — Follow-up: stop watch after dashboard write failure

### User request, PM scope and reproduction

The owner requested continued implementation and push. The clean checkout was
at `1124c12`, matched origin/main, and both preceding CI runs passed. Coordinator
reproduced file watch ignoring read-only stdout: it remained alive after 1.2
seconds and exited 0 only after SIGTERM, with no output diagnostic. The PM chose
watch dashboard rendering and its shared journal-alert loop, not ordinary
Docker/journal streaming. Staff engineering and independent QA used disjoint
scopes in an isolated clone under an exclusive lock.

### Implemented contract and limits

- Return a typed dashboard-write error preserving its cause/short-write status.
  Initial, periodic and final-view failures stop monitoring without a retry or
  another final redraw. An observed write error wins over cancellation or
  helper completion; healthy cancellation keeps the existing final view.
- File watch closes retained logs and stops tickers. Journal-alert watch cancels
  scanner delivery, closes the pipe, stops only the owned local reader helper
  and reaps it with one Wait owner, including silent/backpressured helpers.
  Monitored services are not stopped.
- Do not alter flags, log contents, ordinary Docker/journal stream output or
  OS SIGPIPE handling. Already-blocked writes cannot be interrupted; the last
  view can be partial. README and the landing watch card state the scope and
  Homebrew remains explicitly under construction.

### Validation and publication

Implementation and final review/check evidence is recorded below after
completion. Static HTML checks passed anchors, project links, Homebrew notice
and watch-scope wording. Browser launch remained blocked by the occupied
DevTools profile; no user browser was terminated. Desktop/mobile/light/dark
visual verification is not claimed. Only prose changed; the temporary server
stopped. `https://logc.com/` still fails certificate hostname verification
(curl 60), and no TLS bypass or infrastructure changes were attempted.
Source push, CI and live deployment remain separate outcomes.

Engineering retained initial/periodic/final/short-write tests, cancellation and
helper-EOF precedence, descriptor cleanup, silent/flooding/exited child readers,
single-owner reaping and a directly saturated scanner-channel cancellation test.
Healthy CLI cancellation uses a dashboard-readiness handshake rather than a
startup sleep. Watch rotation, truncation, discovery and large-line regressions
are included. No source services were contacted or modified.

Coordinator final uncached targeted race tests passed in 12.446 seconds, then
the full race suite in 34.764 seconds; normal vet, unique-path build, formatting
and diff checks passed on macOS arm64/Go 1.22.2. The actual read-only-stdout
reproduction now exits 1 promptly with a dashboard-output diagnostic instead of
requiring SIGTERM. Independent review and publication results follow below.

Independent QA passed actual repository tests and separate lifecycle probes,
confirming silent/helper/channel cleanup, healthy EOF/cancellation, SIGPIPE and
input-error compatibility. It identified a periodic-test false positive: final
render after a context deadline could masquerade as a periodic failure. The
coordinator added a retained assertion that periodic failure occurs before
cancellation. QA reran both cases successfully, then disabled periodic rendering
in an external mutation overlay and confirmed both now fail. The implementation
was unchanged; this strengthened the regression test rather than hiding a bug.
Final coordinator uncached targeted race tests passed in 9.556 seconds, full
race tests in 34.401 seconds, followed by vet, unique-path build, formatting
and diff checks. These are local macOS/Go 1.22.2 results, not yet Linux CI.

Next priorities: scope ordinary container/system reader output failures, then
installation/distribution verification. Do not describe dashboard protection
as complete external-stream output lifecycle coverage.

Implementation `a93b3bc` was normally pushed to origin/main and the original
clean main checkout fast-forwarded. All four Ubuntu/macOS Intel and Go
1.22/stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/46016142594.
This documentation-only follow-up records the confirmed result. Landing-page
source is pushed; the existing certificate mismatch still prevents confirming
the live deployment.

## 2026-11-29 — Stop Docker readers after output failure

### PM selection and isolation

The previous main commit `4f03654` matched origin/main; its four CI jobs passed.
GitHub had no open PRs and only the existing Homebrew issue #2. PM selected the
remaining Docker stdout-error gap over the broader native system-reader work:
an SRE exporting container errors must not silently keep consuming logs when
the destination rejects writes. Homebrew and verified binary distribution
remain backlog items, not newly advertised capabilities.

The original checkout contains the owner's uncommitted landing-page design
system changes. This iteration used a detached worktree from origin/main under
an exclusive iteration lock. Those tracked diffs and untracked UI files were
checked against their initial bytes and left unchanged; they are not part of
this publication. The dirty original checkout must not be blindly pulled or
reset to incorporate this iteration.

Coordinator reproduced the actual CLI with an isolated fake Docker executable
printing one event and then becoming a silent reader. With read-only stdout,
the original command stayed alive beyond 1.2 seconds, returned 0 only after
SIGTERM and printed no diagnostic. No Docker daemon or production logs were
used. PM, bounded Staff Go implementation and independent QA were delegated
separately; engineering owned only `docker.go` and `docker_output_test.go`.

### Implemented behavior and boundaries

- Detect errors and short writes for Docker text, JSON, streaming dedup
  summaries and EOF/cancellation-time summaries. Preserve source and underlying
  error identity in a typed error; report a diagnostic and exit 1.
- Stop writing immediately after the first observed failure; do not retry or
  append a final summary. Close the pipe, stop only the owned immediate local
  `docker logs` reader and reap it through the existing single Wait owner.
  Containers are not stopped.
- An observed output failure takes precedence over cancellation or reader exit.
  Healthy EOF/cancellation, filters, source metadata, Docker arguments, terminal
  sanitization and normal OS SIGPIPE behavior remain unchanged.
- No claim to interrupt an already-blocked write, atomically export logs,
  guarantee durable storage, or fix ordinary native system/journal output.
  README and the Docker landing-page example describe the exact scope and show
  `logc docker --tail 100 -m ERROR --dedup --json api > docker-errors.jsonl`.

### Verification and publication

Engineering reproduced ignored output errors in a retained behavioral test and
passed local targeted/full race tests, vet, formatting and build. Coordinator
added explicit final-summary/cancellation priority coverage and typed/source
assertions. Tests cover error/short-write phases, finite/silent/flooding/nonzero
readers, no writes after failure, reaping, healthy EOF and cancellation, actual
CLI read-only stdout and unchanged SIGPIPE; existing oversized-line and stream
cancellation regressions remain in the suite.

Coordinator's isolated CLI replay now exits 1 promptly for both text and JSON
(0.069s and 0.013s observed locally), with a `docker:api` output diagnostic.
The documented JSON-export command passed metadata/EOF-dedup checks; healthy
SIGTERM still exits 0. Static landing checks passed fragment links, project
address, export syntax and the unchanged Homebrew-unavailable notice.

Landing edits are prose/example-only and do not publish the owner's pending UI
redesign. A desktop light screenshot of the actual changed Docker card was
visually checked. Mobile DOM reflow/theme checks passed at CSS width 391px
without horizontal overflow, but screenshot capture was unreliable and the
subsequent browser session expired. Dark/mobile visual verification is partial,
not a complete visual pass; no user browser was terminated. The known
`https://logc.com/` certificate hostname mismatch (curl 60) still prevents
confirming a live deployment. No TLS bypass or infrastructure change occurred.

Independent QA found a further inherited-pipe cleanup hang: an immediate helper
could exit while a descendant retained its output pipe, keeping os/exec's hidden
copier and Wait blocked after an already-returned write error. Coordinator
replaced the hidden copier with an owned OS pipe, closed the parent write end
after Start, and joined a context watcher that closes the owned read transport
and stops only the immediate reader. Retained gate-controlled descendant tests
cover error/short-write cleanup and healthy cancellation in both formats,
without killing the descendant fixture. This is distinct from blocked-output
write cancellation, which remains outside the guarantee.

Independent QA accepted the revised lifecycle implementation: unchanged external
inherited-pipe/final-summary probes passed ten race repetitions, as did 300
aggregate failure-cleanup iterations without accumulating goroutines. Retained
Docker tests passed three race repetitions and the full race suite in 41.243s,
followed by vet, build and formatting. Coordinator final uncached targeted race
tests passed in 12.839s, full race tests in 41.453s, then vet, a unique temporary
build, formatting and smoke tests. A trailing-blank-line review finding was
removed before the final diff check. These are local macOS arm64/Go 1.22.2
results; commit/push and remote CI results are recorded separately below.

Next priorities: ordinary native system/systemd reader output errors; then
installation/distribution validation. Preserve the pending UI design-system
work separately and reconcile it with published Docker documentation on review.

Implementation `0c16508` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/46326161376.
The existing `Workers Builds: logc` check also completed successfully for that
commit. This confirms the configured build check, not a working public domain:
`https://logc.com/` still fails certificate hostname verification. This
documentation-only follow-up records the confirmed remote result.

The owner's original dirty main checkout was deliberately not fast-forwarded:
its tracked UI diff and three untracked design-system files remain byte-for-byte
unchanged. Reconcile that pending work with origin/main before its eventual
publication; do not overwrite it with a reset or blindly stage it.

## 2026-12-01 — Native system-stream output failures

### PM scope and baseline

Origin/main was `2dd22c3`; the previous implementation and documentation CI
passed all four Ubuntu/macOS Intel / Go 1.22/stable jobs. The existing Workers
build check also passed. No open PRs were found; the sole open issue remains
Homebrew distribution (#2), which is still explicitly unavailable in the docs.
PM selected the proven native system/systemd filtered-stream stdout gap rather
than mixing unverified installation work into the same change.

Coordinator reproduced `runFilteredCommand` returning nil after a finite fake
producer's output was sent to a read-only descriptor. This is a direct native
stream-function reproduction on macOS, not a claim of running Linux journald.
The isolated regression overlay intentionally failed on the original source.
No production system logs or services were read or changed.

An exclusive lock and detached worktree from origin/main isolate this run from
the owner's pending UI redesign. The original README/index diff and untracked
design-system files remain outside this publication. PM, Staff engineering and
independent QA were delegated separately with disjoint write scopes. Engineering
owns only the native stream implementation, two relevant CLI error predicates
and its regression tests; coordinator owns documentation and publication.

### Implemented behavior and limits

Native `logc system` streams and filtered systemd-unit searches must detect
stdout errors/short writes in blank/header/body text, JSON and streaming/final
dedup summaries; stop further output; close owned transports; stop/reap only the
immediate local reader; and report a source-aware error with exit 1. An observed
output failure must win over cancellation or helper completion. Healthy EOF,
filtering, source metadata, cancellation and normal SIGPIPE remain compatible.
Inherited stdout/stderr transports must not hang cleanup or require killing
descendants. Already-blocked stdout/stderr writes, durable/atomic exports and
unfiltered systemd-unit passthrough are outside this guarantee.

README and the system landing card explain the scope and show:
`logc system ERROR --since 30m --dedup --json > system-errors.jsonl`.
This command keeps following until interrupted; it is not a finite export.

### Verification and publication

The existing landing layout was checked in an isolated Chrome context at
1280x900 and 390x844 in both OS-emulated light/dark themes. Screenshots of the
changed native-system card were inspected; the command and limitations wrap
without page-level horizontal overflow. Saved screenshots are local iteration
evidence, not a new published UI redesign. Only the owned preview tab/server
were closed. Screenshot tool file-path access was unavailable, so returned
image bytes were saved through the local terminal instead. The pre-existing
missing favicon request returned 404; no unrelated favicon change was made.

`https://logc.com/` still fails certificate hostname verification (curl 60).
A successful build/push must not be described as a confirmed working public
domain; no certificate bypass or production infrastructure change was attempted.
Engineering, independent QA, final checks and publication results follow below.

Staff implemented explicit owned stdout/stderr pipes with a single process Wait
owner and a joined cancellation watcher. This avoids inherited-output hangs
without killing a process group or the monitored service. Retained tests cover
text/JSON phases, error/short-write precedence, final dedup, silent/flooding and
nonzero readers, inherited transports, startup cleanup, healthy EOF/cancellation,
filter/context/dedup, CRLF and terminal sanitization. Linux-only CLI fixtures
exercise both filtered unit routing and `system --kernel` with fake journalctl,
systemctl and dmesg. They skip locally on macOS; cross-compilation is not treated
as executed Linux validation.

Independent review also verified a stderr-cause regression introduced by the
new transport: a failed diagnostic writer closed stdout, so the resulting
scanner closed-file error masked the original diagnostic-write error.
Coordinator reproduced that failure, preserved the original stderr cause when
the scanner error is only a cleanup-induced close, and retained error/short-write
regressions. Genuine scan errors, typed stdout failures and cancellation retain
their intended priority. Final review and local/remote results follow below.

Independent QA accepted the final native-stream scope. Its race overlay passed
144 output-phase cases and 24 inherited-transport cases, plus cancellation
before final summaries, helper exit before cancellation, stderr separation,
oversized lines, read-only stdout and SIGPIPE. Ten repeated race runs included
300 cleanup cycles with FD/goroutine growth checks. The stderr-cause probe that
failed before the correction now passes, as do the retained regressions.

Coordinator final uncached targeted race tests passed in 7.565s, full race tests
in 41.834s; vet, a unique temporary-output build, CLI version/system-help smoke
tests, Go formatting and diff checks passed. Static checks passed IDs/fragment
targets, native export syntax, source-scope wording, project URL and the
Homebrew-unavailable notice. These are macOS arm64/Go 1.22.2 results. Both Linux
CLI routes await the post-push CI matrix; publication is recorded below after
the normal push and remote checks.

Next priorities after validation: verify source/binary installation and
Homebrew publication prerequisites; reconcile the owner's pending UI work
separately rather than silently including it in a scheduled CLI change.

Implementation `a2cfa05` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/46615448944.
The Linux jobs execute the retained fake-journalctl filtered-unit and fake-dmesg
system-command CLI regressions, including read-only stdout and SIGPIPE cases;
these are isolated fixtures, not access to real system services.
The existing `Workers Builds: logc` check also passed for that commit. Public
domain availability remains unconfirmed because of the previously verified
certificate mismatch. This documentation-only follow-up records those results.

The original main checkout was not fast-forwarded over pending UI work. Its
tracked UI diff and three untracked design-system files were byte-checked and
remain unchanged. The isolated publication contains only this iteration's
implementation, tests and corresponding documentation.

## 2026-12-03 — Safer checkout-based source installation

### PM selection and isolation

Origin/main was `cc977a5`; its four Ubuntu/macOS Intel / Go 1.22/stable CI jobs
and the existing Workers build check passed. No open PRs were found. The sole
issue remains Homebrew distribution (#2); tags and releases were empty, so no
binary/Homebrew availability is newly claimed or published in this run.

PM selected checkout installer safety for the SRE onboarding journey. The
original script runs `go build -o logc .` in its caller's current directory:
running it outside the checkout fails, while running it from another Go module
can build the wrong program and overwrite or leave a local `logc` file.
Coordinator reproduced the real outside-checkout failure with exit 1 and
`go.mod file not found`. Build-failure prevention of installation already
existed through `set -e`; this run preserves and tests that behavior rather
than claiming it as a new feature.

An exclusive lock and detached worktree preserve the owner's pending main-root
UI changes. PM, bounded Staff Go/shell engineering and independent QA were
delegated separately; engineering owns only the installer and its Go behavioral
regressions, while coordinator owns README, landing copy and iteration records.

### Implemented behavior and boundaries

Resolve and build the checkout containing the script, use a unique temporary
build directory, install only after a successful build, and clean owned
temporary output on success/failure and catchable cancellation. Preserve the
default VERSION=dev and PREFIX=/usr/local, caller-relative prefixes, and
explicit version overrides. Do not overwrite caller/checkout artifacts; only
the requested installation destination is eligible for replacement.

The README and landing utility-command card show the user-local source method:
`PREFIX="$HOME/.local" sh /path/to/logc/scripts/install.sh`, followed by adding
`$HOME/.local/bin` to PATH. This requires Go and an existing checkout; it is not
a release downloader or Homebrew installation. No sudo, shell-profile editing,
new dependency, release tag or production infrastructure change is included.
Arbitrary symlink invocation, atomic installation/rollback and cleanup after
uncatchable SIGKILL are not promised.

### Validation and publication

The changed landing card was visually inspected at 1280x900 and 390x844 in both
OS-emulated light and dark themes in an isolated Chrome context. Commands and
supporting text wrap without page-level horizontal overflow. Screenshots were
saved as local iteration evidence; only the owned preview tab/server were
closed. The owner's uncommitted redesign was not published. The pre-existing
missing favicon request was not treated as part of this installer change.

`https://logc.com/` still fails certificate hostname verification (curl 60).
Source push, CI/build-check success and confirmed public-domain availability
remain separate outcomes; no certificate bypass was attempted.
Engineering, independent review, real-install smoke and publication evidence
are recorded below after validation.

Staff retained behavioral regressions for source/argument/version forwarding,
caller/checkout sentinel preservation, mode 0755, build/install failures,
temporary cleanup, owned-child cancellation/reaping and POSIX shell syntax.
Coordinator additionally reproduced leading-dash PREFIX being parsed as an
install option and relative TMPDIR breaking Go's workspace after the source
directory change. The script now normalizes both against caller PWD before
using them, exports the normalized TMPDIR, and retains combined regressions.

Real logc source installation passed from an unrelated Go module with spaced
PREFIX/TMPDIR, then with leading-dash PREFIX and relative TMPDIR. Installed
version/help commands passed, caller sentinels remained unchanged, and temporary
build output was removed. No installation into /usr/local was attempted.

Independent QA accepted the bounded PM scope. Its native-install/real-Go minimal
module probes passed six shell/path combinations. Its broader harness passed
20/24 cases; four synthetic non-forwarding wrapper cases leave a descendant
sleep process alive even though the installer reaps its tracked direct child,
removes temporary output and does not install. This is a verified descendant
supervision limitation, not evidence of an actual-Go compiler orphan, and not
part of the promised direct-child contract. QA specifically advised against
rushing recursive PID scans with ownership/reparenting races. README now states
the limitation and the lack of atomic installation/rollback. No broad process
group or unrelated user-process killing was added.

Final local installer race tests passed in 2.251s and the uncached full race
suite in 42.822s, followed by vet, a unique temporary-output build, Go formatting,
POSIX shell syntax and diff checks. Static documentation checks passed links,
installer syntax, scope/default-version wording and the Homebrew notice.
The retained default-prefix test shadows install and checks exact /usr/local/bin
arguments without touching that system directory. Independent final review
accepted the documented direct-child scope and these additional regressions.
These are macOS arm64/Go 1.22.2 results, not yet Linux CI results. Normal push,
remote CI and existing build-check outcomes are recorded separately below.

Next priorities: investigate safe dedicated process-group supervision for build
helpers with Linux/macOS tests; verify Go installation PATH/version provenance,
then the remaining Homebrew and binary-release publication prerequisites.
Reconcile the pending UI design-system work separately before its publication.

Implementation `ca58f7e` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable CI jobs passed the full race suite, vet and
build, including the retained installer regression tests:
https://github.com/debugc-clis/logc/actions/runs/47073348683.
The existing `Workers Builds: logc` check also passed for that commit. This is
build-check evidence, not confirmation that the public domain's certificate
problem is fixed. No tags, releases or Homebrew package were published.

This documentation-only follow-up records those remote results. The original
main checkout was not fast-forwarded over the owner's pending UI work; its
tracked diff and three untracked design-system files remain byte-for-byte
unchanged. Reconcile that work with origin/main separately before publishing it.

## 2026-12-05 — Identify installed builds without runtime lookups

### PM scope and reproduction

Origin/main was `a85fc0a`; its four Ubuntu/macOS Intel / Go 1.22/stable CI jobs
and existing Workers build check passed. No open PRs were found; the only open
issue remains Homebrew distribution (#2), with no published tags/releases.
PM selected version provenance over speculative build-process-group work or
bundling unrelated installation PATH changes.

Coordinator installed the actual public module through Go into an isolated
GOBIN/GOPATH. It resolved `v0.0.0-20261203091413-a85fc0a319cc`, and `go version -m`
confirmed that embedded version, but `logc version` still printed `dev`.
A normal clean Git clone similarly embedded the full revision/clean status
while reporting only `dev`. Go 1.22.2 did not embed VCS metadata in the isolated
linked worktree, even with buildvcs enabled; absence must remain an honest
fallback rather than trigger a runtime Git lookup.

An exclusive lock and detached origin/main worktree isolate the owner's pending
UI changes. PM, Staff engineering and independent QA were delegated separately.
Engineering owns only the version helper/tests and one printf integration line;
coordinator owns README, landing copy, iteration records and publication.

### Implemented behavior and compatibility

Existing version aliases retain their early dispatch, one-line shape and
platform suffix. A nonempty, non-default injected label wins; otherwise use the
embedded main-module version, then a validated checkout revision shortened to
12 hex characters as `dev-REV[-dirty]`, then `dev` when unavailable. The full
40/64-character revision is validated before shortening. Coordinator chose a
compact 12-character display consistent with Go pseudo-version revision length;
this is provenance, not a binary checksum or release-availability guarantee.

Default `VERSION=dev` is an automatic-detection placeholder, not a forced
override. Non-default custom labels remain unchanged. Runtime lookup uses only
the standard-library embedded build info; no new dependency, option, config/log
read, Git subprocess or network operation is introduced. Installer/Makefile,
release workflows, log behavior and process supervision are not changed.

### Verification and publication

Coordinator candidate smoke tests passed in a temporary normal Git clone:
clean revision, explicit dev fallback, custom label precedence, dirty revision
and `-buildvcs=false`. An isolated file-proxy module installation of candidate
source reported its exact synthetic fixture pseudo-version instead of dev.
That fixture was not published and is not a claimed release. Actual public
module installation above is separate baseline evidence.

The changed landing utility card was visually checked at 1280x900 and 390x844
in OS-emulated light and dark themes. Screenshots show wrapped examples without
page-level horizontal overflow; only the owned preview tab/server were closed.
The prior missing favicon request remains outside scope. Homebrew still reads
under construction, and checkout revision output is explicitly illustrative.

The known `https://logc.com/` certificate hostname mismatch persists (curl 60).
Source push, successful checks and working public-domain access remain separate
outcomes; no TLS bypass, hosting replacement or production configuration change
was attempted. Final independent QA, regression and publication results follow.

Independent QA found a defensive validation gap in the initial candidate:
nonempty malformed main-module versions could bypass revision fallback and
emit control bytes. This was not an ordinary Go-install failure or evidence of
remote compromise. Coordinator added standard-library validation of Go semantic
version syntax, including pseudo-versions, shorthand major/minor versions and
prerelease/build identifiers, with numeric prerelease leading-zero checks.
Invalid module values fall through to VCS/dev; explicit custom linker labels
retain their pre-existing literal behavior. Retained regressions cover malformed
numbers/suffixes, newline/carriage return, terminal escapes, null and Unicode.

Independent retake QA accepted the final candidate: its differential check
against the installed Go toolchain's vendored semantic-version validator covered
38,785 distinct inputs without mismatch. Original malformed-metadata overlays
and locally ad-hoc-signed executable fixtures now pass. This validates the
values exposed by debug.ReadBuildInfo; record-boundary bytes already consumed
by Go's parser are not claimed to be recoverable by logc.

Independent clean/dirty clone, explicit-label/dev/no-VCS and local-proxy module
variants passed all aliases, exact one-line output/exit/stderr checks, absent or
malformed/directory/blocking-FIFO configuration paths, and an empty executable
search path. Independent final race tests passed in 42.480s, then vet, build,
formatting and diff checks. Coordinator final uncached targeted race tests
passed in 1.322s, full race in 42.083s, followed by the same required checks and
repeated actual candidate build/install smoke tests. Static README/landing
syntax, anchors, fallback wording and Homebrew-unavailable checks passed.
These are local macOS arm64/Go 1.22.2 results; normal push, Linux/macOS CI and
existing hosting-build outcomes are recorded separately after publication.

Next priorities: improve installation PATH guidance with verified Go install
locations; investigate real toolchain cancellation behavior before any process
supervision expansion; retain Homebrew/binary publication as unshipped work.
The owner's pending UI design system requires a separate reconciliation review.

Implementation `d00e030` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/47502539801.
The existing `Workers Builds: logc` check also passed. This confirms the checked
source/build pipeline, not resolution of the public-domain certificate issue.

Coordinator then installed the actual public source at commit `d00e030` through
Go into isolated GOBIN/GOPATH. The binary reported
`v0.0.0-20261205090646-d00e030b9628`, matching its embedded main-module version;
unlike the baseline it no longer reported only dev. This is an end-to-end public
source-module check, not a new release tag or Homebrew/binary publication.

This documentation-only follow-up records the confirmed remote results. The
owner's original dirty main checkout was deliberately not fast-forwarded; its
tracked UI diff and three untracked design-system files remain byte-for-byte
unchanged and require separate reconciliation before publication.

## 2026-12-07 — Resolve Go-install PATH onboarding

PM selected the incident-workstation setup gap: a successful Go installation
can still leave `logc` undiscoverable by the shell. Reproduced this with a real
public-module installation at `12c6ab4`: the installed binary reported its
version by absolute path, while `command -v logc` failed. One bounded
documentation deliverable was chosen instead of changing runtime log handling,
adding an installer or automatically editing shell profiles.

A delegated Staff Go engineer added matching, copyable README and landing-page
instructions. They use configured GOBIN or the first Go-reported GOPATH entry's
bin directory, preserve the existing PATH, then resolve the binary before
printing its version. The hero links directly to the setup block. This changes
only the current POSIX-compatible shell session; Homebrew remains unavailable.

Executable regression tests read both actual documentation snippets and cover
six scenarios each: spaced GOBIN, single/list/default GOPATH, stale executable
precedence and literal shell metacharacters. They check exact lookup/version,
query order, retained PATH and untouched configuration. Independent QA used
real Go environment queries and a real temporary logc binary in sh, bash and
dash: 15 checks passed, including profile sentinels and session isolation.
Coordinator additionally performed three genuine pinned public-module installs
with spaced GOBIN, a GOPATH list and default HOME/go; both documented snippets
resolved the intended binary in all three environments.

Desktop 1280x900 and mobile 390x844 browser checks passed in light and dark
mode: no document-width overflow, a 44px hero help target and an unobscured
80px anchor offset. The new terminal block was checked after removing inherited
empty space. Existing unrelated UI redesign files were not included. Local
uncached targeted race tests passed in 1.993s and full race tests in 42.307s;
vet, a unique temporary build, formatting and diff checks also passed on
macOS arm64/Go 1.22.2. Remote outcomes are recorded separately.
Runtime discovery, follow, rotation and parsing code are unchanged.

Next priorities: investigate actual toolchain cancellation before expanding
process supervision; reconcile the owner's pending UI design system separately;
publish and verify Homebrew only when ready. Public-domain certificate health
remains separate from successful hosting builds: HTTPS verification still
fails with curl exit 60; no production infrastructure was changed.

Implementation `17b9db1` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/47868308921.
The existing `Workers Builds: logc` check also completed successfully. This
does not confirm a healthy public custom-domain deployment: the verified HTTPS
request to logc.com still failed because its certificate does not match the
hostname. No certificate bypass or infrastructure changes were used.

This documentation-only follow-up records confirmed remote results; its own
post-push CI is a separate run. The original checkout's tracked UI changes and
three untracked design-system files were compared byte-for-byte and preserved.

## 2026-12-09 — Verify cancellation with the native Go toolchain

Origin/main was `ab979ac`; its four Linux/macOS and Go 1.22/stable jobs and
existing Workers build check were green. No open PRs were found; issue #2
still tracks unavailable Homebrew distribution. An exclusive iteration lock
and detached worktree kept the owner's pending UI changes out of this run.

PM ranked real-toolchain installer cancellation ahead of unverified source
ranking changes and distribution publication. Earlier cancellation tests used
a fake Go process. Coordinator reproduced the actual native-toolchain boundary
with a cold GOCACHE and `GOFLAGS=-p=1`: signal only the installer during real
compilation, observe exit 143 and the direct Go child gone, but an owned native
compiler still running briefly. Independent QA also reproduced a compiler
survivor after INT. Survival is timing-dependent, not a required test outcome.

The bounded deliverable is regression coverage and accurate operator guidance,
not a process-supervision rewrite. A Staff Go engineer added real-Go tests for
INT/TERM crossed with absent/existing installation destinations. Each uses an
offline tiny module, an isolated cold cache, real compiler-readiness polling,
and a dedicated harness-owned process group for teardown. The retained test
then pauses a confirmed owned native compiler and observes its stopped state
before cancellation, preventing natural build completion from masking missing
direct-child termination. This controlled pause is distinct from the separate
unmodified native-toolchain baseline observation above. Assertions require
130/143 exits, direct-child reaping before teardown, removal of installer-owned
`logc.*` directories, no success message and unchanged destination/source/caller
sentinels. Go-owned `go-build*` directories are not falsely treated as installer
cleanup failures. Descendants are observed separately from the direct-child
contract; no arbitrary user-process scanning or killing was added to logc.

README and the landing utility card now explicitly state that signaling only
the installer can leave native compiler descendants temporarily running, and
distinguish build-phase destination safety from nontransactional installation.
No runtime installer, log-reading or CLI behavior changed. Homebrew remains
under construction. Safe cross-platform whole-tree supervision is still open;
do not claim that this iteration fixes descendant cancellation.

Coordinator successfully installed the actual checkout from an unrelated
directory into a spaced temporary prefix, ran version/help and verified caller
sentinels and installer workspace cleanup. Desktop 1280x900 and mobile 390x844
light/dark browser checks passed: the new prose wraps, no page-width overflow,
and fragment targets are valid. The owned preview server stopped; the last
owned browser tab could not be closed by the browser API and was returned to
about:blank with emulation cleared. Existing favicon 404 is unrelated.
HTTPS verification for logc.com still fails with certificate hostname mismatch
(curl 60); no TLS bypass or production infrastructure change was attempted.

Independent QA caught an initial real-toolchain test false positive: without
the child TERM, natural Go completion still met the five-second bound. The
controlled compiler pause fixed that coverage gap. External-copy mutation
checks now fail all four scenarios when direct-child termination is removed,
and fail all four when workspace removal is removed. The unchanged test passed
12 race-enabled scenarios; independent process inspection found no remaining
members across all 20 harness-owned groups. This validates regression detection,
not a new runtime cancellation guarantee.

Final coordinator targeted installer race tests passed in 3.752s and the full
uncached race suite in 44.939s, followed by vet, unique-path build, Go formatting,
POSIX shell syntax and diff checks. These are local macOS arm64/Go 1.22.2
results. Remote publication/CI outcomes are recorded separately below.
Next priorities: design an ownership-safe,
portable build-process cancellation strategy before changing the direct-child
contract; reconcile the pending UI design system separately; retain Homebrew
and release publication as unshipped work.

Implementation `8de3954` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds,
including the real-toolchain cancellation tests:
https://github.com/debugc-clis/logc/actions/runs/48267726687.
The existing `Workers Builds: logc` check also passed. This remains build-check
evidence, not proof that logc.com's custom-domain certificate is healthy.

This documentation-only follow-up records the confirmed remote result; its
own subsequent CI is a separate run. The owner's original tracked UI diff and
three untracked design-system files were verified byte-for-byte unchanged;
the dirty main checkout was deliberately not fast-forwarded.

## 2026-12-11 — Include date-suffixed rotations in log searches

### Selection and reproduction

Origin/main was `235c5ed`; its four Linux/macOS Go 1.22/stable jobs and existing
Workers build check were green. No PRs were open; issue #2 still tracks
unavailable Homebrew distribution. An exclusive iteration lock and detached
worktree preserve the owner's unrelated README/landing design-system work.

PM selected a core incident-search defect rather than extending the previous
installer work: errors stored only in `api.log-YYYYMMDD` and its gzip variant
were silently omitted. Coordinator reproduced this with actual CLI searches
against an active-file target, a directory and the default roots. A fixture
containing numbered, date-suffixed plain and date-suffixed gzip errors returned
only the numbered error before the fix (one match rather than three).

### Change and boundaries

The root cause was inconsistent filename recognition: historical classification
and sibling expansion already recognized `.log-`, but `likelyLog` rejected
those candidates. Staff engineering made a one-line recognition change,
consistent with existing `.log.` handling. This does not parse filename dates,
recognize arbitrary hyphenated files, require logrotate configuration, or alter
time-window/filter/CLI syntax. Date-suffixed archives remain historical and
are not automatically added as live sources by ordinary follow or --current.
No log content is modified or extracted to disk.

README and landing search examples now include date-suffixed plain/gzip
rotations and distinguish filename dates from modification/event-time filters.
The changed card was checked at 1280x900 and 390x844 in both light and dark:
text and output wrap without page-width overflow, and fragment links resolve.
The owned preview server stopped and the preview tab returned to about:blank
with emulation cleared. The pre-existing favicon 404 is out of scope.
Homebrew remains explicitly under construction. HTTPS verification still
fails for logc.com with certificate hostname mismatch (curl 60); no TLS bypass
or production-infrastructure change was attempted.

Independent QA accepted the selected fix: its 39-case CLI matrix had 38 passes
and one existing archive-only resolution limitation. Its five streaming smoke
scenarios passed append, rename/create rotation, truncation, 3 MiB lines,
applicable new-file discovery and clean SIGTERM cancellation. Archives did not
leak into ordinary live streams. Reverting discovery through a Go overlay
caused the expected eight CLI and ten discovery failures. The overlay also
propagated into the CLI test's child build, avoiding a false mutation pass.
Read-only fixture contents and metadata were preserved.

QA also confirmed existing boundaries: explicit archives still read under
--current, while archive-only directories/globs can fail the initial active-only
resolution (numbered baseline archives fail the same way). README and landing
copy now qualify both cases instead of promising an unrelated fix.

Final coordinator targeted race tests passed in 1.722s and the full uncached
race suite in 45.756s, then vet, unique-path build, Go formatting and diff checks
passed on macOS arm64/Go 1.22.2. Remote results are recorded separately below.
Next priorities from PM's isolated CLI probes: fix source listing
that hides ungrouped siblings when the newest file belongs to a configured
group, then reconcile subcommand --help behavior with documented usage.
Installer descendant supervision, Homebrew/releases and the owner's pending
UI reconciliation remain separate work, not newly shipped features.

Implementation `6678e0b` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable CI jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/48751343521.
The existing `Workers Builds: logc` check also passed. This confirms the source
and hosting build, not healthy HTTPS availability of the custom domain.

This documentation-only follow-up records confirmed remote outcomes; its own
post-push CI is a separate run. The original dirty main checkout was not
fast-forwarded. Its tracked UI diff and three untracked design-system files
remain byte-for-byte unchanged and require separate reconciliation.

## 2026-12-13 — Keep mixed log directories discoverable

### PM scenario and compatibility decision

Origin/main was `76a7c8c`; its four Linux/macOS Go 1.22/stable jobs passed.
No PRs were open; issue #2 still tracks unavailable Homebrew distribution.
An exclusive iteration lock and detached worktree preserve the owner's pending
README/landing design-system edits and untracked assets.

PM selected the previously reproduced source-listing defect: a directory
containing grouped `api.log` and ungrouped `worker.log` disappears from `logc ls`
when api is newer. Coordinator reproduced both orders with the actual CLI:
api-newest showed only named groups; worker-newest showed a two-file automatic
directory plus the one-file api group. Visibility depended on the first file
in a recency-sorted directory bucket, not coverage of the whole directory.

The bounded contract deliberately preserves overlapping directory views, not
exclusive ownership buckets. Auto IDs already select directory scope and
followers rescan that scope; partitioning just the list would misrepresent
what users read. Mixed directories now remain visible if any discovered active
candidate is ungrouped. The newest ungrouped candidate supplies the existing
category/module/ID classification; FILES, LATEST and rotation metadata still
describe all direct candidates, including grouped files. Fully group-covered
directories stay suppressed, even when several groups jointly cover them.
Named groups, per-file classification/filtering, directory follow scope and
existing ID disambiguation remain unchanged. Counts across views are not a
unique-file total, and summaries do not promise an exhaustive recursive stream
snapshot. No new dependencies, flags or log writes are introduced.

### Documentation and validation

README and the landing source-inspection card explain the overlap explicitly
and show an illustrative configured-root example with group and directory
counts. Browser checks at 1280x900 and 390x844 passed in light and dark mode:
the edited card wraps without page-width overflow and fragment targets resolve.
The owned preview tab and server were closed. Existing favicon 404 is unrelated.
Homebrew remains under construction. logc.com still fails HTTPS certificate
hostname validation (curl 60); no TLS bypass or infrastructure changes were made.

Staff retained regressions for ordering and lexical ties, all-covered and
overlapping groups, exclusions, latest-ungrouped metadata and ID collisions.
Binary-driven table/JSON/filter/where/search checks use temporary roots and
current-relative timestamps; a fixed-time recent-search test hazard was caught
during coordinator review and removed. A space-containing temporary-directory
run also passed. Follow/search-follow/watch rescans preserve grouped sources
and discover new files without introducing an ungrouped-only restriction.

Independent QA passed 12 scenarios repeated 20 times, complete-directory
rotation-status checks and nine real streaming scenarios across plain follow,
search-follow and watch with no/app/web filters. Append, rename/create rotation,
observable truncation, new grouped/ungrouped files and SIGINT cleanup passed.
Related large-line and descriptor-cleanup regressions also passed. Go overlays
restoring the original selector failed both the independent matrix and the
retained CLI regression, including its child build; the candidate passed.

Final coordinator uncached targeted race tests passed in 1.475s and full race
tests in 45.302s, followed by vet, a unique-path build, Go formatting and diff
checks on macOS arm64/Go 1.22.2. These are local results; remote publication,
CI and hosting-build outcomes are recorded separately below.
Next priorities: reconcile documented subcommand --help
behavior, then define and fix archive-only directory/glob search resolution.
Installer descendant supervision, Homebrew/releases and the owner's pending UI
reconciliation remain separate work rather than shipped features.

Implementation `2386875` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/49090896303.
The existing `Workers Builds: logc` check also passed. This is source/hosting
build evidence, not confirmation that logc.com's certificate mismatch is fixed.

This documentation-only follow-up records confirmed remote results; its own
CI is a separate run. The original dirty main checkout was not fast-forwarded;
its tracked diff and three untracked design-system files remain byte-for-byte
unchanged and were not included in this iteration's commits.

## 2026-12-15 — Make command help usable without configuration

### Selection and baseline

Origin/main was `805fc86`; its four Linux/macOS Go 1.22/stable jobs passed.
No PRs were open; issue #2 still tracks unavailable Homebrew distribution.
An exclusive lock and detached worktree preserve the owner's unrelated tracked
README/landing changes and three untracked design-system files.

PM selected the documented `logc COMMAND --help` gap ahead of archive-only
search resolution. Coordinator's actual binary probes found ls/where help
returning 2; watch/system help returned 1 with malformed configuration instead
of showing syntax. With missing configuration, watch printed the general root
help rather than its own interface. Existing config/docker/completion canonical
help already returned 0 without loading configuration and must stay unchanged.

### Bounded contract

For ls/list, where, watch and system, a remaining argument list containing
exactly one `--help` or `-h` requests static command-specific usage, before
configuration or operational setup. The supported form returns 0, writes to
stderr and leaves stdout empty. This is not a global help-token scanner:
option values, extra trailing arguments, existing parser-level help and `--`
delimiter behavior retain their previous semantics. Bare help arguments,
Docker forwarding, completion generation and nested config actions are not
being redesigned. In particular, nested config-action help is not advertised.
No dependencies, log writes or new operational options are introduced.

README and the landing utility card now show the canonical forms and explicitly
state the sole-argument boundary. Homebrew remains under construction.
Browser launch was blocked by the occupied DevTools profile even with a fresh
isolated context. No user browser was stopped or reconfigured; the temporary
preview server stopped. Desktop/mobile/light/dark visual verification is not
claimed for this prose-only update. Static markup/link/command checks and
independent command/documentation review are recorded with final validation.
logc.com still fails HTTPS hostname verification (curl 60); no TLS bypass or
production-infrastructure change was attempted.

Staff retained 80 configuration/help combinations plus invalid-option, literal
regex/source-name and sole-argument boundary regressions. Watch help lists its
effective options, distinguishes built-in defaults from config overrides and
does not advertise unsupported JSON/all-history modes. Existing usage strings
are reused for ordinary errors; completion files are unchanged.

Independent QA passed 331 harness checks, including 219 baseline tail-argument
comparisons, malicious-helper/empty-PATH checks, existing help/version interfaces
and real temporary log commands. Four additional watch literal cases displayed
the fixture event and exited under SIGINT. Original-main and original-watch Go
overlays caused exactly eight and two expected retained-test failures; the
combined overlay caused all ten. GOFLAGS propagated the overlay into the test's
child build, and no mutation failure was a compile error. Closed stderr retained
native SIGPIPE and closed stdout did not hang; this is not an indefinitely
blocked-write cancellation guarantee. No external readers were invoked.

Final coordinator uncached targeted race tests passed in 1.702s and full race
tests in 50.284s, then vet, a unique-path build, Go formatting and diff checks
passed on macOS arm64/Go 1.22.2. Static HTML checks passed duplicate IDs, fragment
targets, current GitHub links, canonical examples and the Homebrew notice.
Browser visual verification remains blocked as stated above. Remote CI/build
and push outcomes are recorded separately below.
Next priorities: define and fix archive-only directory/glob
search resolution, then review config action/alias tail-argument validation
separately. Installer descendants, Homebrew/releases and the pending UI design
system remain unshipped or separate work rather than implicit promises.

Implementation `d1d28a1` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/49556016806.
The existing `Workers Builds: logc` check also passed. This does not establish
healthy public custom-domain HTTPS or replace the blocked visual verification.

This documentation-only follow-up records confirmed remote outcomes; its own
post-push CI is a separate run. The original dirty main checkout was not
fast-forwarded. Its tracked UI diff and three untracked design-system files
remain byte-for-byte unchanged and were not published by this iteration.

## 2026-12-17 — Search archives before active logs reappear

### PM scenario and reproduction

Origin/main was `475b73f`; its four Linux/macOS Go 1.22/stable jobs were green.
No PRs were open; issue #2 still tracks unshipped Homebrew distribution. An
exclusive lock and detached worktree preserve the owner's unrelated tracked
README/landing edits and three untracked design-system files.

PM selected the rotation/deployment gap where a directory contains only
archives and its replacement active file does not yet exist. Coordinator
reproduced exit 1 / `no log files matched` with actual directory positional-regex
and quoted-glob explicit-match searches. The same fixtures contained numbered
plain and date-suffixed gzip errors. Existing named-group ERROR searches already
worked through the second history pass and are not advertised as newly added.

### Implemented scope and boundaries

Staff added a bounded history-aware retry only after initial active resolution
fails, unless --current is set, and accepts it only for a real search expression
or parsed nonzero --since. The existing final history pass still applies the
chosen recent/all/time window. Plain no-query directory/glob follow, excludes,
root guards, explicit-source validation and supported archive formats retain
their previous rules. Follower/reader/watch code is unchanged.

After a successful historical search, -f waits if its normalized selectors
retain directory or eligible glob discovery scope, including existing groups
and default roots with that scope. Signal handling is installed before the
waiting diagnostic, so immediate cancellation is handled normally. Explicit
archives and historical-only globs still exit without widening to default
discovery. Newly discovered active files attach at their current end; subsequent
matching appends are streamed. Initial-content backfill is not a new guarantee.
Archive appends never join the live stream. Search read/write failures still
prevent follow/waiting rather than silently skipping the failed search.

Readonly fixtures and real CLI regressions cover numbered/dateext plain/gzip,
recent and all-history records, time-only directory/glob queries, bad regexes,
filters, root rejection, read failures and cancellation. Deterministic rescan
tests cover subsequent new-active-file events without relying on startup sleeps.
Named-group time-only/no-query ambiguity remains an explicit existing gap,
not hidden by claiming all search modes passed. Archive-only watch bootstrap,
where/ls inspection and plain no-query archive follow remain outside this fix.

### Verification

Independent QA passed 36 of 37 CLI cases; the one known baseline group time-only
ambiguity is retained. Eight streaming cases from archive-only/existing-active
starts passed append, rotation, truncation, discovery, 200 KB lines and clean
cancellation. Four waiting-handshake cases exited 0 under immediate SIGINT.
An original-main Go overlay propagated through the child build and failed on
the expected old resolution behavior, not on a compile failure.

Coordinator final uncached targeted race tests passed in 1.575s and full race
tests in 49.870s; vet, unique-path build, Go formatting and diff checks passed
on macOS arm64/Go 1.22.2. These local results are distinct from remote CI.
README and landing search/follow sections and examples now state the new scope;
stale active-at-startup requirements were removed. Desktop 1280x900 and mobile
390x844 light/dark browser checks passed with no page-width overflow and valid
fragment targets. Final preview text was rechecked after correcting the stale
terminal note. Only the owned tab/server were closed; favicon 404 is unrelated.
Homebrew remains under construction. logc.com still fails HTTPS hostname
verification (curl 60); no TLS bypass or production-infrastructure changes.

Further baseline comparison after the initial `34c7df3` push caught an unintended
waiting change: a bare configured-group target with -f was being treated as a
query by existing ambiguous parsing, so it newly waited instead of preserving
its old no-active exit. A narrow guard now prevents that new waiting behavior
without rewriting group parsing. Explicit expressions, explicit time windows,
and genuine default searches (including ERROR even if a same-named group exists)
still wait. Two retained CLI regressions cover bare group -f and --all -f.
Independent focused QA passed 16 isolated cases and proved each retained case
fails against the initial commit through a child-build-propagated overlay.
Waiting processes were cleaned up and archive hashes were unchanged. Final
post-correction coordinator targeted/full race tests passed in 1.956s/50.809s,
then vet, a unique-path build, formatting and diff checks passed again.

Next priorities: fix named-group time-only ambiguity with explicit compatibility
tests, then config action/alias tail validation. Watch archive bootstrap,
installer descendant supervision, distribution and the pending UI design
system remain separate work. Publication/remote checks are recorded below.

Implementation `34c7df3` and compatibility correction `4087262` were normally
pushed to origin/main. Both passed all four Ubuntu/macOS Intel and Go
1.22/stable jobs. The final implementation's race/vet/build CI is confirmed at:
https://github.com/debugc-clis/logc/actions/runs/50018440856.
The existing `Workers Builds: logc` check also passed for the final correction.
This is build evidence, not confirmation of healthy custom-domain HTTPS.

This documentation-only follow-up records the confirmed remote result; its own
CI is a separate run. The original dirty checkout was not fast-forwarded. Its
tracked UI diff and three untracked design-system files were compared
byte-for-byte and remain unchanged, outside all iteration commits.

## 2026-12-19 — Honor time-only queries on configured groups

### PM scenario and baseline

Origin/main was `769fd72`; its four Linux/macOS Go 1.22/stable jobs were green.
No PRs were open; issue #2 still tracks unavailable Homebrew distribution.
An exclusive lock and detached worktree preserve the owner's unrelated
README/landing edits and three untracked design-system files.

PM selected the remaining group-time-query gap before config tail-argument
validation. Coordinator reproduced the real CLI defect: an archive-only
`service --since 1h` returned `0 matching lines`, while the same directory and
window printed its INFO and ERROR rows. Neither row contained the group name.
An active-only resolution failure had turned the group token into a default
search expression, which survived the later successful history resolution.

### Bounded implementation

Staff added a direct-resolution branch only for a single known configured
group, a parsed nonzero time window, no explicit expression and a name that is
not already search-looking. It resolves the actual group with history unless
--current is set and leaves the expression empty. Both heuristic fallback and
later positional reinterpretation are bypassed; missing/excluded group paths
fail instead of leaking into default-root search. This does not rewrite the
general positional parser or infer archive siblings for missing active files.

Explicit expressions, unknown bare-word fallback, standalone ERROR/WARN/regex
priority (including same-named groups), ordinary active-group following and
the prior bare-group -f / --all -f no-active exit remain unchanged. The group
--all-only ambiguity is deliberately not fixed here. No follower, reader,
selector, watch or configuration-format changes or dependencies were added.

Retained CLI tests compare semantic event rows rather than rendering clocks,
use wide relative windows rather than one-second timing boundaries, and test
active/archive-only/mixed groups outside default roots. They check INFO and
ERROR inclusion, old event and mtime exclusion, --current, excludes, filters,
failed source resolution, search-looking collisions and explicit matching.
The existing archive-only time-only group regression is now enabled; only the
unrelated all-without-query skip remains. Follow coverage waits for actual
output from newly discovered active files and verifies that subsequent old-
timestamp appends retain the existing live-stream behavior. Fixture rescan/
flush intervals keep this bounded without a fixed startup sleep.

README and the landing search card show `logc payment --since 30m`, explain that
the group name is not an implicit regex and retain search-looking-name priority.
Desktop 1280x900 and mobile 390x844 light/dark browser checks passed with no
document-width overflow and valid fragment targets. Only the owned preview
tab/server were closed; the pre-existing favicon 404 is unrelated. Homebrew
remains under construction. logc.com still fails HTTPS certificate hostname
verification (curl 60); no TLS bypass or infrastructure changes were made.

Independent QA accepted the patch after 17 isolated CLI cases plus live follow
lifecycle checks. Group sources outside the default roots did not leak default
or other-group markers. Current-only, missing/excluded group, damaged gzip,
conflicting windows, aliases/search-looking group names, explicit match and
the retained bare-group behavior passed. Live checks covered archive replay,
waiting, discovery, no initial-content backfill, subsequent old-timestamp events,
rotation, truncation and SIGINT exit 0. Latest follow regressions passed three
consecutive runs. An original-main overlay propagated to child builds and failed
on time-only output, excluded-source fallback and follow assertions; this was
not a compile failure, and the formerly skipped time-only case is now active.

Final coordinator uncached targeted race tests passed in 2.530s and the full
race suite in 47.188s, followed by vet, unique-path build, Go formatting and diff
checks on macOS arm64/Go 1.22.2. Static HTML checks passed IDs, fragment targets,
project links, the new command and the Homebrew notice. These local results and
browser checks are separate from remote CI and confirmed live deployment.
Publication/remote results are recorded below after the normal push.
Next priorities: config action/alias tail-argument validation, then separately
scope archive-only watch bootstrap and the remaining group --all ambiguity.
Distribution, installer descendants and the pending UI design system remain
separate unshipped work rather than new promises.

Implementation `04b891e` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/50515660833.
The existing `Workers Builds: logc` check also passed. This confirms source and
hosting-build checks, not healthy HTTPS on the public custom domain.

This documentation-only follow-up records confirmed remote outcomes; its own
CI is a separate run. The original dirty checkout was not fast-forwarded. Its
tracked UI diff and three untracked design-system files were verified
byte-for-byte unchanged and were not included in the published changes.

## 2026-12-21 — Reject invalid config arguments before config access

The coordinator inspected the dirty checkout, fetched origin/main (`67209ff`),
and checked recent commits, roadmap, issues, PRs and prior results. The previous
documentation commit's four Go CI jobs and Workers build passed. The only open
issue remains Homebrew distribution; no open PRs were returned. Work used a
locked, isolated detached worktree and preserved the owner's pending UI files.

A delegated PM selected predictable config-command validation over the separate
bare-group `--all` ambiguity and archive-only watch bootstrap. During incident
setup, a typo such as `logc config show --force` must not silently succeed or
load a broken config before reporting the syntax error. Baseline reproduction
returned 0 and printed settings for that invocation and `show-config nonsense`;
with malformed config, the same invalid show command instead returned 1.
`config path surprise` and `config --help garbage` also falsely returned 0.

A Staff Go engineer added a dispatch guard and real CLI regression tests.
`config path`, `config show`, config help variants and `show-config` now reject
all trailing tokens with exit 2, empty stdout and usage on stderr, before config
access. Existing init/alias grammar still accepts only a single optional
`--force`; rejected init arguments never write. Exact config/path/help recovery,
merged show output, missing-file defaults, malformed-file show exit 1 and init
overwrite protection remain unchanged. Nested action help remains unsupported.
The patch does not change log discovery, search, follow, watch or global parsing.

Independent QA reviewed the patch and passed 511 isolated real CLI cases with
valid, missing, malformed, directory and FIFO config fixtures. Checks included
unknown actions/flags, delimiter and empty tokens, repeated force, both aliases,
FIFO rejection within two seconds, recovery/help, show parity, and unchanged
config bytes, identity, mode, size and mtime. Both init forms preserved overwrite
refusal and identical forced starter output. A Go overlay reverting main.go,
propagated through GOFLAGS to the test's child build, failed the new
`config path --bogus` regression as expected (baseline exit 0 with path output).

Final coordinator uncached targeted race tests passed in 4.213s and the full
`go test -race -count=1 ./...` suite in 53.589s on macOS arm64 / Go 1.22.2.
Vet, unique-path build, Go formatting and `git diff --check` passed. README and
the landing page document the accepted config grammar, aliases and error
channels/status without claiming nested help. Static checks passed HTML IDs,
fragment targets, current project links, the example and Homebrew notice.
Desktop 1280x900 and mobile 390x844 were visually checked in light and dark;
no document horizontal overflow was found. The owned browser tab/server closed.

Evidence: `/private/tmp/logc-20261221-evidence.TH3PPG` and independent QA
`/private/tmp/logc-qa-dec21.oBb3ER`. Public `https://logc.com/` still fails normal
TLS hostname verification (curl exit 60); no infrastructure changes were made.
Local validation is separate from remote CI and confirmed live deployment.
Publication results follow after the normal push.

Next priorities: define bare-group `--all` semantics separately, then scope
archive-only watch bootstrap with bounded lifecycle regressions. Homebrew and
tagged binaries remain planned, and the owner's UI design-system work remains
unpublished rather than included in this narrowly scoped config fix.

Implementation `8dff2fd` was normally pushed to origin/main. All four Ubuntu
and macOS Intel / Go 1.22 and stable jobs passed race tests, vet and builds:
https://github.com/debugc-clis/logc/actions/runs/50854348935.
The existing `Workers Builds: logc` check also passed. This confirms CI and the
hosting build, not healthy public-domain HTTPS; the hostname mismatch remains.

This documentation-only follow-up records those confirmed remote outcomes;
its own CI is separate. The original checkout's tracked UI diff and three
untracked design-system files remained byte-for-byte unchanged, were not
published, and the original checkout was not fast-forwarded.

## 2026-12-23 — Keep a configured group's --all from becoming its name regex

The coordinator fetched origin/main (`b2d6eea`), inspected recent commits,
roadmap, issues, PRs and the last iteration. All four prior Go CI jobs and the
existing Workers build passed. Homebrew distribution remains the only open
issue, with no open PRs returned. A lock and detached worktree kept the owner's
pending tracked and untracked UI work separate from this iteration.

The PM ranked single-group `--all` ambiguity ahead of archive-only watch
bootstrap. Reproduction showed filesystem-dependent command meaning:
`logc service --all` with active files already rejected the missing expression,
but the same archive-only group searched for the string `service`, omitting
other lines. A missing configured group instead searched the default roots and
returned 0 with unrelated matching content. Independent QA also reproduced that
missing-group `-f` continued following until its bounded test killed it.

The selected contract enforces the existing search-expression requirement, not
a new expression-free history mode. A single exact effective configured group
whose name is not search-looking, with an empty match and `--all`, must exit 2
with empty stdout and the search-expression error before source resolution.
This includes missing, excluded and archive-only sources, current-only mode,
source filters, JSON and follow. Existing option/time validation and the
`--all`/`--since` conflict keep precedence. Nonempty explicit match, standalone
search-looking group names, unknown-word fallback, time-only queries and ordinary
bare-group follow remain unchanged. Multiple positional and directory/glob
semantics are deliberately not broadened in this fix.

README and landing examples explain the error and verified alternatives:
`logc payment ERROR --all` or `logc payment -m '.*' --all` for all eligible
levels, still honoring exclusions and ignore-line rules. Homebrew remains
under construction. Static HTML checks passed IDs, fragment targets, project
links and the new examples. Chrome DevTools could not acquire its busy profile;
an isolated Playwright CLI session instead verified desktop 1280x900 and mobile
390x844 in light and dark, with screenshots and no document horizontal overflow.
Only the owned browser session/server were closed; the user's browser was not
stopped. Normal HTTPS to `https://logc.com/` still fails hostname verification
(curl exit 60); no hosting infrastructure was changed.

A Staff Go engineer implemented the small pre-resolution guard, reusing group
recognition for the existing time-only path. The formerly skipped archive-only
group case now asserts exit 2; adjacent bare-group follow compatibility remains
covered. New real CLI tests cover layouts, modifiers, validation precedence,
explicit match, time queries, default-query priority and multi-source boundaries.
Baseline tests failed before the fix; no dependencies or follow code changed.

Independent QA accepted the patch after 457 checks, including 335 prompt
rejections with empty stdout and the exact diagnostic (slowest local rejection
0.060s). Baseline comparisons covered aliases of flags, built-in mysql, missing
patterns, root-shaped sources, error precedence, default queries, explicit match,
time-only queries, directories/globs and multiple positions. Ordinary active
bare-group follow still exited cleanly on SIGINT. Replacing only main.go via a
GOFLAGS overlay inherited by child builds made the regression fail on archive
misclassification, default-root output and unwanted follow timeouts.

Final coordinator uncached targeted race tests passed in 3.201s and the full
`go test -race -count=1 ./...` suite in 51.489s on macOS arm64 / Go 1.22.2.
Vet, unique-path build, Go formatting and `git diff --check` passed. Isolated
CLI smoke checks confirmed archive-only `--all -f` and missing-group JSON reject
without stdout, while explicit `-m '.*' --all` prints both INFO and ERROR history.
Existing follow/rotation/discovery tests ran in the full suite; lifecycle code
was not changed. These local passes are separate from Linux CI and deployment.

Evidence: `/private/tmp/logc-20261223-evidence.1J5F1w` and independent QA
`/private/tmp/logc-independent-qa.gUOguJ`. Publication results follow the push.
Next priority: archive-only watch bootstrap with an explicit replay/discovery
contract. Multi-position archive-only no-expression ambiguity remains separate:
the existing `service /path/logs --all` can return 0 with `0 matching lines`;
this patch intentionally addresses a single exact group only. Homebrew/tagged
binaries and the owner's pending UI design system remain unshipped work.

Implementation `ae4ad7b` was normally pushed to origin/main. Both Ubuntu / Go
1.22 and stable jobs passed race tests, vet and builds, and the existing
`Workers Builds: logc` check passed. At the bounded post-push check, both
macOS Intel jobs were still queued, not failed or verified:
https://github.com/debugc-clis/logc/actions/runs/51389253982.
Do not describe this iteration's full cross-platform CI as green until those
jobs finish. The next scheduled run should check this run before selecting work.
No runner, workflow or production infrastructure was changed to bypass waiting.

This documentation-only follow-up records the observed publication status;
its own CI is separate. The original dirty checkout was not fast-forwarded,
and its tracked UI diff plus three untracked design-system files remained
byte-for-byte unchanged and were not included in either commit. The successful
Workers build does not establish healthy HTTPS on the custom domain.
