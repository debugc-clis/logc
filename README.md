# logc

> One command to find, search, follow, and watch local logs.

`logc` is a read-only Linux command-line tool for operators who still want to inspect logs themselves, but do not want to repeatedly assemble `find`, `grep`, `zgrep`, `journalctl`, and `tail -F` pipelines.

<img src="./assets/logc-demo.jpg" alt="logc searching and following several log sources in one terminal" width="560">

```bash
logc api 'timeout|reset' --since 30m -f
```

| Before | After |
| --- | --- |
| `find + grep + zgrep + tail -F + journalctl` | `logc` |

[View the landing page](https://logc.com/) · [Browse the source](https://github.com/debugc-clis/logc) · [Report an issue](https://github.com/debugc-clis/logc/issues)

> [!IMPORTANT]
> Homebrew packaging is **still being worked on**. `brew install logc` is not available yet; use the source installation below.

## Why logc

During an incident, the first problem is often not understanding the error—it is finding the right log source quickly.

`logc` focuses on local log aggregation and operator-driven debugging:

- discovers recent application logs across common Linux paths;
- follows several files as one live stream, including newly created and rotated files;
- searches current, rotated, and gzip-compressed logs;
- resolves services by name, PID, or listening port;
- groups sources by application, module, system, network, database, or custom configuration;
- highlights `FATAL`, `ERROR`, `WARN`, `INFO`, and `DEBUG` in terminals;
- exposes systemd and Docker logs without replacing their native tools;
- provides a live error-rate and repeated-error view with `logc watch`.

It intentionally stays local and transparent. It does not upload logs, run AI analysis, or replace a centralized observability platform.

## Install

### Build from source — available now

Requires Go 1.22 or newer.

Install directly with Go:

```bash
go install github.com/debugc-clis/logc@latest
```

On Linux or macOS, add Go's installation directory to `PATH` in the current
shell, using the same Go environment that you used for `go install`:

```sh
logc_bin=$(go env GOBIN)
if [ -z "$logc_bin" ]; then
    logc_gopath=$(go env GOPATH)
    logc_bin="${logc_gopath%%:*}/bin"
fi
export PATH="$logc_bin:$PATH"
command -v logc
logc version
```

This uses a configured `GOBIN`, or the first `GOPATH` entry's `bin` directory
when `GOBIN` is empty (including Go's default `GOPATH`). Check the path printed
by `command -v logc` before trusting the version output: it should point to the
binary you just installed, not an older copy. This changes only the current
shell; it does not edit your shell startup files or reinstall logc.

Or build from a checkout:

```bash
git clone https://github.com/debugc-clis/logc.git
cd logc
make build
sudo install -m 0755 ./bin/logc /usr/local/bin/logc
logc version
```

For a user-local installation:

```bash
mkdir -p ~/.local/bin
install -m 0755 ./bin/logc ~/.local/bin/logc
export PATH="$HOME/.local/bin:$PATH"
```

Alternatively, use the checked-out source installer from any directory. Replace
`/path/to/logc` with the checkout location:

```bash
PREFIX="$HOME/.local" sh /path/to/logc/scripts/install.sh
export PATH="$HOME/.local/bin:$PATH"
logc version
```

The installer requires Go, builds that checkout in a temporary directory and
installs to `$PREFIX/bin/logc` (`/usr/local/bin/logc` by default). It does not
leave a build binary in the checkout or overwrite a caller-directory file named
`logc`. A failed build leaves the installation destination untouched. Set
`VERSION` to override the binary's version label; its default `dev` enables
automatic build-identity detection when metadata is available. This is
a source-build installer, not a downloadable release or a Homebrew installation.

On caught INT/TERM, it terminates and reaps its tracked direct child and removes
its temporary build directory. During the build phase, cancellation leaves an
existing installed binary unchanged and does not create a missing installation
prefix. Sending a signal to the installer alone does not guarantee that all
build work stops: native Go compiler descendants can briefly continue after
the direct Go process exits. This is not just a limitation of custom wrappers.
There is no process-tree termination or cleanup guarantee after SIGKILL.
Installation is not transactional: once copying starts, interruption or an
installation error can affect the destination.

### Check the installed build

```bash
logc version
```

The existing `version`, `--version` and `-version` commands report one line with
the version label and operating system/architecture. The label is selected from:

1. A nonempty, non-default version label injected at build time, such as
   `VERSION=incident-build` with the source installer or Makefile.
2. A valid embedded main-module version, including a Go pseudo-version from
   `go install ...@latest`.
3. An embedded checkout revision as `dev-<first 12 hex characters>`, with
   `-dirty` when the build metadata says the checkout was modified.
4. `dev` when usable identity metadata is unavailable.

For example, illustrative checkout output is:

```text
logc dev-0123456789ab (linux/amd64)
```

`VERSION=dev` is the automatic-detection placeholder, not a forced override.
Custom non-default labels retain priority. Some builds omit revision metadata,
including builds with `-buildvcs=false` and some Go/worktree combinations; logc
does not guess a revision. This reports embedded build identity, not a binary
checksum or proof of a published release. Version commands do not read your
configuration or logs and do not invoke Git or the network at runtime.
Malformed module-version metadata is ignored in favor of the next available
identity; custom build-time labels retain their existing literal behavior.

### Homebrew — working on it

```bash
# Not available yet
brew install logc
```

The Homebrew formula and tap are on the roadmap. Do not use this command as the current installation method.

## Quick Start

```bash
# Discover recent logs, print their latest lines, then keep following
logc

# Follow sources matching a service, path, PID, or port
logc api
logc /opt/log/payment
logc 1234
logc :8080

# Search recent API logs
logc api ERROR --since 30m

# Search first, then continue following matching sources
logc api 'timeout|reset' --since 30m -f

# Watch live error rate and repeated messages
logc watch ERROR
```

Plain `logc` is a follow command: it prints the latest 10 lines from up to 20 recently modified files, then refreshes as those files receive new content. It also rescans periodically so newly created matching log files can join the stream.

Stop any follow or watch command with `Ctrl+C`.

### Optional Bash completion

In **Bash 3.2 or newer**, enable completion for the current shell:

```bash
source <(logc completion bash)
```

Tab completes static commands, subcommands and relevant flags, with normal
shell filename completion for targets, including paths with spaces. For future
interactive Bash sessions, add that line to the Bash startup file you use;
logc does not edit shell configuration automatically.

Generating the script does not load logc configuration or discover logs.
Tab handling uses shell built-ins rather than running logc, Docker or source
discovery; normal filename completion still inspects the local directory.
Dynamic source groups, modules, containers, processes and ports are not
enumerated. Zsh/fish completion is not implemented yet.

`completion` is now a reserved first-word command. To address a target with
that name, use `logc ./completion` or `logc -- completion` instead.

## Recent Improvements

- **Watch stops when its dashboard cannot be written:** detected render failures exit 1, close watched files or stop/reap the local journal reader, and are not hidden by simultaneous cancellation. Normal Ctrl+C behavior remains unchanged.
- **File followers stop on output failure:** default/targeted file follow, the live phase of search-follow and traditional system-file fallback now exit 1 on a detected stdout write error and close retained files, rather than continuing invisibly. Healthy cancellation still exits normally.
- **Docker streams stop on output failure:** detected text, JSON or dedup-summary write errors stop and reap the local `docker logs` reader, then exit 1 instead of silently consuming logs. The container keeps running; already-blocked writes cannot be interrupted.
- **Native system exports fail visibly:** `logc system` and filtered systemd-unit searches now stop their local reader on detected stdout errors or short writes, including header and dedup-summary failures. The service stays running; unfiltered systemd-unit passthrough is outside this guarantee.
- **Search exports fail visibly:** detected stdout write failures abort file/gzip searches with exit code 1 instead of reporting success. The failed search does not proceed into follow; partial output must not be treated as a complete export.
- **Configuration section mistakes fail early:** unknown nonempty headers such as `[grop.api]` now report the configuration path and line instead of silently treating following settings as global. Use `[group.api]` for a source, not `[api]`.
- **Empty time windows fail early:** an explicit `--since ''` returns exit code 2 instead of silently behaving as if the option were omitted. This also catches empty shell variables in file, watch and system commands; Docker keeps its native argument handling.
- **Explicit searches validate every source:** with a nonempty `-m` / `--match` expression, unresolved positional selectors fail before searching or following instead of silently searching only the valid subset.
- **Optional Bash completion:** `logc completion bash` prints a Bash 3.2-compatible script for command and flag completion, without starting log discovery or external services.
- **Safer large context requests:** file searches grow before-context storage only as rows are read, rather than reserving the entire requested `-C` window up front. Snapshot context bounds also avoid integer overflow that could hide matching rows.
- **Search failures are visible to scripts:** file searches return exit code 1 if any selected file cannot be fully read, while preserving readable results from every attempted source. An incomplete initial search does not silently start live follow.
- **Bounded search output:** dense file and gzip searches emit results in bounded batches instead of retaining every selected line until the file ends. Context order and duplicate counts are preserved across batches.
- **Correct Docker source labels:** JSON output keeps the container name as its source and module even when Docker options follow the container, such as `logc docker api --tail 100 --follow=false --json`.
- **Predictable recent windows:** relative `--since` values must be positive and fit a Go duration. Invalid day/week windows now fail with an explicit error instead of silently hiding logs or selecting unexpected history.
- **Stable classification for overlapping groups:** when several configured groups match a file, the first matching group in case-sensitive alphabetical name order supplies its category and module. Classification no longer depends on map iteration order.
- **Source filters get their own discovery slots:** default discovery applies `--category` and `--module` before selecting files. Busy unrelated services no longer consume the file limit for a filtered stream, recent search, or watch view.
- **Search-follow keeps discovering files:** directory, quoted glob, and configured-group targets retain their discovery scope after the initial search. Newly created matching active files can join on the next rescan; explicit single-file targets stay limited to that file.
- **More reliable log rotation:** plain `logc` and `logc watch` drain unread data from the old file before switching to its replacement, including backlogs larger than 4 MiB. This applies to sources followed with an open file descriptor.
- **Complete counts on normal journal completion:** systemd watch processes already-read, buffered events before rendering its final view when the journal command completes normally.
- **External-stream error handling:** oversized lines in Docker, system, and systemd watch streams now stop the log-reading subprocess and return an error instead of hanging. This stops the local reader, not the container or service.
- **Distribution-aware system logs:** when journald is unavailable on Linux, `logc system` can follow traditional system-log files selected for the detected distribution. Override these with `system_log` in `~/.logc.conf`.
- **Scriptable source inspection:** `logc ls --json` and `logc where TARGET --json` expose source metadata and logrotate status for other tools.

Try these workflows:

```bash
# Aggregate live application logs, following file replacement and truncation
logc

# Watch repeated API errors while logs rotate
logc watch ERROR api --since 30m

# Follow Docker errors with logc filtering and duplicate suppression
logc docker --tail 100 -m ERROR --dedup api

# Export discovered sources and resolved file paths
logc ls --json
logc where api --json
```

## Choose a Command

| Goal | Command |
| --- | --- |
| See what is happening on the machine now | `logc` |
| Focus the default live stream on database logs | `logc --category database` |
| Follow one application or module | `logc api` |
| Search recent matching logs | `logc api ERROR --since 30m` |
| Search and continue following | `logc api 'timeout|reset' --since 30m -f` |
| Inspect a process by PID | `logc 1234` |
| Inspect the process listening on a port | `logc :8080` |
| Watch repeated failures and error rate | `logc watch ERROR` |
| Stream systemd journal entries | `logc system api -f` |
| Follow a Docker container | `logc docker --tail 100 -f api` |
| List discovered log sources | `logc ls` |
| Explain why a target matched | `logc where api` |

## Command Guide

### 1. Aggregate and follow local logs

```bash
logc
```

The default command:

1. scans configured roots such as `/var/log`, `/opt/var/log`, and `/opt/log`;
2. skips known system-log paths that are better handled by `logc system`;
3. selects recently modified application logs;
4. prints a small tail from each source;
5. keeps following updates like a multi-file `tail -F`;
6. detects truncation, replacement, and common logrotate activity;
7. periodically discovers newly created matching files.

Target a service, path, process, or port to narrow the stream:

```bash
logc payment
logc /srv/payment/log
logc 1234
logc :8080
```

If you know the type of service but not its log paths, filter default discovery:

```bash
logc --category database
logc ERROR --category database --since 30m
logc watch ERROR --category database
```

Category and module filters are applied before the default file-selection limit, including recent historical searches and follow/watch rescans. For example, with `max_files=2`, two eligible database logs can be selected even when many unrelated application logs are newer. Existing recency, exclusion, and file-count limits still apply. Use `--module NAME` for a configured source module; category and module filters can be combined.

### 2. Search recent logs

The second positional argument is a Go regular expression:

```bash
logc api ERROR
logc api 'timeout|connection reset'
logc nginx ' 5[0-9][0-9] '
```

For an unambiguous search across several sources, provide the expression with
`-m` (or `--match`):

```bash
logc /srv/api/app.log /srv/worker/worker.log -m ERROR --since 30m
```

With a nonempty explicit expression, all positional arguments are source
selectors. If one cannot be resolved, logc exits 1 before printing search rows
or starting follow; it does not silently search only the valid subset. For
example, adding an invalid selector such as `:99999` fails even if the first
file is valid. Underlying empty-group and unmatched-glob resolution rules are
unchanged, but a token they leave unconsumed now fails the whole explicit search.
This is source-selector validation, not a guarantee that every source has logs.
The implicit `logc api ERROR` form still works as before.

Searches include active logs, numbered rotations such as `app.log.1`, and
date-suffixed rotations such as `app.log-20261210` or `app.log-20261210.gz`.
For an active-file target, these matching archives are also found beside that
file. Gzip archives are read without extracting or modifying them. By default,
candidates are limited to recently modified files; the date in the filename
does not replace the modification-time or log-event-time filters. Use
`--current` to skip automatic history discovery/expansion; an explicitly named
archive is still read. Ordinary follow mode does not automatically add these
archives as live sources. A directory or quoted glob can contain only archives:
an active file is no longer required to search that source with an expression
or a `--since` window.

```bash
logc api ERROR --since 30m
logc api ERROR --since 2026-08-08T13:00:00Z
logc api ERROR --all
```

For a single configured group, a time window without an expression means
**show all time-eligible lines from that group**, not search for its name:

```bash
logc payment --since 30m
```

This includes INFO as well as ERROR rows whose text does not contain `payment`,
even when only matching archives remain. The group's patterns must actually
match those files. `--current` keeps the query active-only; if this configured
group's paths are missing or fully excluded, resolution fails instead of
silently searching the default roots. A command such as
`logc payment ERROR --since 30m` still filters normally.
Standalone search-looking tokens such as `ERROR`, `WARN` or a regex keep their
default-search precedence, even if a configured group has the same name.
Unconfigured bare words retain their normal default-search fallback.

`--all` removes the recent-file cutoff for a **search**, so supply an expression:

```bash
logc payment ERROR --all
logc payment -m '.*' --all
```

The second command selects all eligible lines, still honoring exclusions and
configured `ignore_line` filters. For a single exact configured group with a
non-search-looking name, `logc payment --all` (also with `-f`) exits **2** before
resolving files: `--all requires a search expression`. This is consistent whether
the group has active files, only archives, or no matching paths; its name is not
silently used as a regex or searched in the default roots. Ordinary
`logc payment` follow and the time-only `--since` form are unchanged.

For example, after rotation has temporarily left only archived files:

```bash
logc /srv/payment/log ERROR --since 30m
logc '/srv/payment/log/*.log*' -m ERROR --all
logc /srv/payment/log ERROR --since 30m -f
```

After a successful historical search, `-f` can wait for active files when the
target retains directory or discovery-capable glob/group scope. New matching
active files join on a rescan; existing search-follow behavior attaches them
at their current end, then prints subsequent matching appends. Archives never
become live sources. A lone explicit archive or a history-only glob such as
`*.gz` has no active discovery scope and still exits when nothing active can
be followed. Ctrl+C stops waiting. This does not enable no-query archive follow
or bypass `--current`, search read failures, or invalid selectors.

Relative `--since` windows must be positive and representable (at least 1 ns and
less than roughly 292 years). Fractional days and weeks work: `0.5d` means
12 hours and `1.5w` means 10.5 days. Zero, negative, nonfinite and overflowing
windows are rejected with exit code 2; use `--since 1d`, not `--since -1d`.
An explicitly empty value (`--since ''`, including an empty shell variable) is
also rejected before searching or following. Check that `WINDOW` is set before
running `logc api ERROR --since "$WINDOW"`; omitting `--since` still uses the
normal defaults. An empty occurrence cannot be hidden by a later valid value.
`today`, local dates (`2026-08-08`), quoted local date-times
(`"2026-08-08 13:00:00"`) and RFC3339 timestamps remain supported. These rules
apply to file search, watch and system logs; `logc docker --since` is forwarded
to Docker and follows Docker's own syntax.

Useful output controls:

```bash
logc api ERROR -C 2
logc api ERROR --dedup
logc api ERROR --category app --module api
logc api ERROR --json
```

Large searches can emit several blocks for the same file, including with JSON:

```bash
logc api ERROR --all --json
```

Each block holds at most 256 output rows or 1 MiB of undecorated line text
(including context separators and duplicate-count suffixes). One accepted line
larger than 1 MiB occupies its own block. JSON escaping and metadata add overhead;
these are output-buffer limits, not a limit on total matches or context memory.
Concatenate each block's `lines` array in output order to retain the selected
sequence. Duplicate runs still collapse across batch boundaries.

Small searches retain the `N matches` suffix. For a multi-block file, earlier
blocks say `search continues` and the last says `N matches total`, counting
direct matches before context and deduplication. If reading fails, already
selected results remain visible; the final nonempty block says
`N matches before read error` and stderr reports the cause. Such counts cover
only the readable prefix. File searches return **0** when all selected files
are searched without a read or result-write failure (including zero matches), and **1** when
any selected file cannot be fully read. Other selected files are still attempted,
and their matches are retained while output remains healthy. Invalid CLI arguments remain exit code **2**.
The status contract is the same for terminal and JSON output; diagnostics stay
on stderr. Unlike grep, a successful search with no matches is not a failure.
When piping output through another command in Bash or zsh, use
`set -o pipefail` if the pipeline must retain logc's nonzero status.

**Output failures are different from source read failures.** If stdout rejects
a file/gzip search result, logc stops the search immediately, skips later files
and exits **1** with an output diagnostic. It does not print a successful total
or start follow after that failed search. Already written output can be partial;
the last JSON block may be truncated. Fix the output destination rather than
using `--current`, which only skips historical sources. Normal OS `SIGPIPE`
behavior for a closed downstream pipe is unchanged and may terminate the
process instead of returning 1; keep `pipefail` enabled when checking a pipeline.

For example, export a recent file search and check its exit status before
treating the destination as complete:

```bash
logc /srv/api/app.log -m ERROR --since 30m --json > incident.jsonl
```

This protection also covers file-backed followers: their initial tails, newly
discovered-file blocks, live batches and cancellation-time flushes. A detected
write error stops polling/rescanning, closes retained files and exits **1**,
including when the write fails during cancellation. A healthy cancellation
keeps the existing final-flush behavior and exits normally. For example:

```bash
logc /srv/api/log --json > live.jsonl
```

Coverage includes the live phase after a successful file search with `-f` and
`logc system`'s traditional-file fallback. Watch, native system streams and Docker
streaming have the separate protections described in their sections. This is not
a guarantee for every command's output. It cannot interrupt a write that is
already blocked, make exports atomic, or guarantee durable storage.

### 3. Search, then follow

Add `-f` to search historical candidates first and then follow active files:

```bash
logc api 'timeout|reset' --since 30m -f
```

This is useful when you need immediate context before waiting for the next occurrence.

If any file has a read failure during the initial search, logc finishes attempting the other
selected files, reports the incomplete search and exits 1 **without starting
live follow**. An output write failure instead stops immediately, also without
starting follow. If only rotated/compressed history is damaged, explicitly skip
that history and retry against the active directory or source:

```bash
logc /srv/api/log ERROR --current -f
```

`--current` skips history; it does not repair files or bypass errors in active
logs. The historical bootstrap of the traditional system-file fallback also
stops before following if its search fails. These finite-search read-error rules
do not change how plain follow, watch, Docker and native journal streams handle
source-read failures.

To keep watching a log directory across deployments that create new filenames:

```bash
logc /srv/api/log ERROR --since 30m -f
logc '/srv/api/log/*.log' ERROR --since 30m -f
```

Directory, glob, and configured-group targets keep their original selectors during follow. New matching active files join on a rescan (`scan_interval=5s` by default), and subsequent matching lines appear in the stream. Rotated and gzip logs are searched for initial context but are not added as live sources. After a successful archive-only search, discovery-capable scopes wait for an active file instead of exiting. An explicit target such as `/srv/api/log/app.log` follows only that file and its replacement, not other filenames in the directory.

### 4. Watch live alerts

```bash
logc watch ERROR
logc watch 'timeout|connection reset' api
logc watch ERROR '/opt/log/*.log,/etc/service.log'
```

The watch view reports:

- current error rate;
- total and repeated-event counts;
- first and last occurrence times;
- grouped normalized messages;
- source category, module, and logrotate status.

Path arguments may be files, directories, glob patterns, or comma-separated selectors. The dashboard refreshes every second and calculates its live rate over a one-minute window.

```bash
logc watch ERROR --since 30m
logc watch ERROR api --full
logc watch ERROR --category app --module api
```

`logc watch` is a terminal dashboard and intentionally does not support `--json` or `--all`.

If stdout rejects a dashboard write, watch exits **1** with an output diagnostic
instead of continuing without a visible view. This covers the initial view,
periodic updates and the final view during cancellation. A detected write error
wins over cancellation; healthy Ctrl+C still renders the final view normally.
File watch closes retained log files. For systemd-unit watch, logc stops and
reaps only its local journal reader, not the monitored service. The failed view
is not retried and can be partial. Normal SIGPIPE handling is unchanged; an
already-blocked write cannot be interrupted by this check. Ordinary Docker and
journal log-stream output handling is outside this dashboard guarantee.

### 5. Stream system logs

```bash
logc system
logc system api
logc system api --since 30m -f
logc system api -n 200
```

On systemd machines, `logc system` uses `journalctl`. Distribution-specific file paths remain configurable for systems that use traditional log files.

Export matching host events while retaining duplicate suppression:

```bash
logc system ERROR --since 30m --dedup --json > system-errors.jsonl
```

This command keeps following; use Ctrl+C to stop it. Native system streams and
filtered systemd-unit searches detect stdout errors and short writes in text
headers, log lines, JSON and deduplication summaries. A detected output failure
reports its source on stderr and exits **1**, even if cancellation or reader
exit occurs at the same time. No later output or final summary is attempted.
logc closes its owned pipes and stops/reaps only its local journal/kernel/system
reader, not the monitored service. Healthy cancellation and normal OS SIGPIPE
behavior are unchanged. Use `set -o pipefail` to check a pipeline's exit status.

The unfiltered systemd-unit passthrough path is not covered by this guarantee.
Already-blocked stdout/stderr writes cannot be interrupted; an export may be
partial, and successful writes do not guarantee durable storage.

### 6. Follow Docker containers

```bash
logc docker api
logc docker --tail 100 -f api
logc docker --since 30m --timestamps api
logc docker --details api
```

`logc docker [docker logs options] CONTAINER` preserves Docker's logging behavior while keeping the command under the same `logc` workflow. The container name or ID is passed directly to `docker logs`.

Docker logs can also use logc's filtering, context, deduplication, colors, and JSON output:

```bash
logc docker --since 30m -m ERROR -C 2 api
logc docker --tail 100 -m ERROR --dedup --json api
```

Docker options can also follow the container name or ID:

```bash
logc docker api --tail 100 --follow=false --json
```

This prints the last 100 available lines without following. Each JSON block
identifies `path` as `docker:api`, `category` as `container`, and `module` as
`api`, rather than mistaking an option value for the container. Docker arguments
are forwarded in their original order; Docker still validates its native options.

Follow mode is enabled by default. A container name or ID is required; `logc docker --` reports a usage error rather than starting a stream.

For example, export matching container events while keeping filtering and
duplicate suppression:

```bash
logc docker --tail 100 -m ERROR --dedup --json api > docker-errors.jsonl
```

A detected stdout write error or short write stops this Docker stream with
exit code **1** and a source-specific diagnostic on stderr. Text, JSON and
deduplication summaries are covered, including a final summary during cancellation.
The failed output is not retried and no later events are written; logc closes
its pipes and stops/reaps only the owned local `docker logs` reader, not the
container. An observed output failure takes precedence over cancellation or
reader exit. Healthy EOF and Ctrl+C behavior are unchanged. Normal OS SIGPIPE
handling still applies to closed pipelines; use `set -o pipefail` when checking
pipeline status. Already-blocked writes cannot be interrupted, output can be
partial, and successful writes do not guarantee durable storage. Ordinary
system/journal streams are outside this Docker-specific guarantee.

### 7. Inspect discovered sources

```bash
logc ls
logc ls --json
logc where api
logc where :8080 --json
```

- `logc ls` lists discoverable sources with category, module, recency, and logrotate metadata.
- `logc where TARGET` explains matched paths and source resolution without following them.

Automatic sources are **directory views**, not exclusive file-ownership groups.
A mixed directory stays listed whenever it has an ungrouped active log, even
if its newest file belongs to a configured group. Its `FILES` and `LATEST`
cover all discovered active files directly in that directory, including grouped
files. The newest ungrouped file supplies the automatic row's category/module;
individual files keep their own classification. A fully group-covered
directory needs no extra automatic row.

For example, with `/srv` configured as a discovery root and group `api`
(category `web`, module `api`) covering `/srv/payment/api.log`, an ungrouped
`worker.log` in that directory produces both views:

```text
ID           CATEGORY MODULE  TYPE  FILES LOCATION
app/payment  app      payment auto  2     /srv/payment
api          web      api     group 1     /srv/payment/api.log
```

Do not sum `FILES` across rows as a unique-file total: these views overlap.
Selecting `app/payment` retains directory scope, including its grouped files
and newly discovered matching files; it is not an ungrouped-files-only target.
Use the named group or a file path when you want a narrower scope.

## Common Options

| Option | Purpose |
| --- | --- |
| `-f`, `--follow` | Continue following after the initial output |
| `-n N`, `--lines N` | Set initial lines per file |
| `--since VALUE` | Limit search by duration or timestamp |
| `--all` | Disable the recent-file search cutoff; requires a search expression |
| `-C N`, `--context N` | Show context lines around matches |
| `--dedup` | Collapse repeated search results |
| `--category NAME` | Filter by source category |
| `--module NAME` | Filter by module |
| `-i`, `--ignore-case` | Match without case sensitivity |
| `--current` | Skip rotated and gzip history |
| `--json` | Emit machine-readable output where supported |
| `--no-color` | Disable terminal colors |
| `--full` | Do not truncate long rows in `logc watch` |
| `-m REGEX`, `--match REGEX` | Provide the match expression explicitly |
| `--exclude PATTERN` | Add a path exclusion for this run |

Run `logc --help` for the overview, or request command-specific usage:

```bash
logc ls --help
logc where --help
logc watch -h
logc system --help
```

For `ls` (also `list`), `where`, `watch` and `system`, put `--help` or `-h`
immediately after the command as its **only argument**. These forms exit 0 and
write usage to stderr without loading configuration, scanning logs or starting
external readers, even if the configuration is invalid. They leave stdout
empty. Help-looking option values, trailing arguments and tokens after `--`
keep their existing parsing rules; they are not this early-help form. Nested
config-action help is not part of this interface.

## Configuration

The user configuration file is `~/.logc.conf`; set `LOGC_CONFIG` to use another path.

Create a starter configuration:

```bash
logc config init
```

Print the effective merged configuration:

```bash
logc config show
```

| Command | Purpose |
| --- | --- |
| `logc config` or `logc config path` | Print the config path without reading the file. |
| `logc config show` | Print the effective defaults plus user settings; a missing file uses defaults. |
| `logc config init` | Create a starter file; refuse to overwrite an existing file. |
| `logc config init --force` | Replace the file with starter settings (discards custom settings). |
| `logc config --help` | Print config usage without reading the file; `-h` and `help` also work. |

`init-config` and `show-config` remain aliases for `config init` and `config show`.
Only `init` accepts an option: a single `--force`. Other actions and config help
accept no trailing arguments. For example, `logc config show --force` and
`logc show-config extra` exit **2**, print usage to stderr, and emit no stdout,
before reading or writing the config. Nested `logc config show --help` is also
a usage error; use `logc config --help` instead. A valid `config show` invocation
with a malformed file still exits **1** and reports the configuration error.

### Minimal example

```ini
default_log_dir=/var/log
default_log_dir=/opt/var/log
default_log_dir=/opt/log

system_log=/var/log/syslog
system_log=/var/log/messages

lines=10
max_files=20
recent=24h
flush_interval=500ms
scan_interval=5s
max_batch_lines=10
max_buffer_lines=2000
color=true

ignore_line=.*GET /health.*
ignore_line=.*GET /metrics.*

[group.api]
path=/srv/api/log/*.log
path=/opt/log/api/*.log
category=app
module=api
```

Custom source sections use `[group.NAME]`; unknown nonempty sections such as
`[api]`, `[global]`, `[default]` or a misspelled `[grop.api]` are rejected at
the header with the configuration path and line number. Previously those
headers silently switched to global settings; correct them before upgrading.
Use `[group.api]` for a source. For global settings, remove `[global]` / `[default]`
and put the keys before the groups, or use the existing empty header `[]` to
leave a group. `[]` (also `[   ]`) does not delete groups or restore defaults.
Flat `group.NAME=PATH` entries and global keys inside valid group sections
remain supported. This change does not add bare-name group aliases.

### Overlapping source groups

When a file matches multiple configured groups, logc checks group names in ascending, case-sensitive alphabetical order. The first matching group supplies the file's category and module. Configuration order and pattern specificity do not change that precedence. This applies to the effective merged configuration, including built-in groups; inspect it with `logc config show`.

```ini
[group.api]
path=/srv/api/log/*.log
category=app
module=api

[group.platform]
path=/srv/*/log/*.log
category=system
module=platform
```

In this example, `/srv/api/log/app.log` matches both groups and consistently receives `category=app` and `module=api`, because `api` sorts before `platform`. Uppercase names sort before lowercase names. Inspect the classification of an existing file with:

```bash
logc where /srv/api/log/app.log --json
```

This rule governs file metadata and category/module filters. An explicit group selector such as `logc platform` still resolves that group's own paths, and `logc ls` still lists each configured group's settings.

### Main settings

| Setting | Default | Meaning |
| --- | --- | --- |
| `default_log_dir` | common Linux log roots | Directories scanned for logs |
| `system_log` | distribution defaults | Traditional system logs used when journald is unavailable |
| `lines` | `10` | Initial lines shown per file |
| `max_files` | `20` | Maximum files selected |
| `recent` | `24h` | Recent-file discovery window |
| `flush_interval` | `500ms` | Maximum wait before buffered lines are printed |
| `scan_interval` | `5s` | Follow-mode discovery interval |
| `max_batch_lines` | `10` | Live file-follow rows emitted per source per flush; search batches use the separate fixed limits described above |
| `max_buffer_lines` | `2000` | Maximum pending lines retained per source |
| `color` | `true` | Enable terminal colors when stdout is a TTY |
| `ignore_line` | none | Regular expressions omitted from output |
| `exclude` | distribution defaults | Discovery exclusions |
| `group.NAME` | none | Custom source selectors |

Built-in discovery includes common application, web-server, and database locations, including MySQL and MariaDB log paths. User configuration is merged after defaults, so search roots, exclusions, line filters, and source groups can be extended or overridden.

### Distribution-aware system paths

`logc` recognizes commonly used debugging logs across Debian, Ubuntu, CentOS, RHEL, Fedora, Amazon Linux, Alpine, Arch, and related distributions. It keeps general messages, kernel, authentication, security, and firewall logs out of normal application discovery, then uses the correct traditional files as a `logc system` fallback when journald is unavailable. User-session, cron, and installer noise are not included in the default system source set.

Use `logc system` for system logs. Override the detected file set with `system_log=!` followed by one or more `system_log=/custom/path` entries when the machine uses a custom layout.

### Logrotate awareness

When a discovered file is covered by a readable logrotate configuration, `logc` marks it as rotated-managed in list, location, normal, watch, and JSON output. The follower also detects file replacement and truncation so rotation does not permanently detach the stream.

Because logrotate configuration may include unreadable files or shell-expanded rules, detection is best effort and never required for reading a log.

## Operational Behavior

- **Read-only:** `logc` does not modify log files or services.
- **Permissions:** it only reads paths available to the current user.
- **Bounded discovery:** the default recent window and file limit prevent accidental full-disk scans.
- **Safe roots:** recursive discovery refuses filesystem-root scans.
- **Long-running follow:** active files are polled and discovery is refreshed without retaining full log history in memory.
- **Search buffers:** selected search results are emitted in bounded batches; scanner buffers, requested before-context, duplicate state and output encoding use additional memory.
- **Context memory:** file searches retain before-context lazily and only for regex searches. A large `-C` on a small file does not reserve space for unseen rows, but context memory still grows with actual retained lines and their sizes; this is not a new global memory limit or a context cap. Large snapshot windows keep all available eligible context without overflowing their bounds.
- **Rotation handling:** truncation and inode replacement reopen the active source; rotated and gzip files remain searchable.
- **Copytruncate limits:** when polling observes a file shrink, follow/watch reset partial-line state so old fragments are not joined to new entries. If a file is truncated and grows back to the previous read offset or beyond between polls, that truncation may not be detected; unread data removed by truncation cannot be recovered.
- **Rotation backlog:** normal follow and `watch` drain the old file in bounded reads before switching to its replacement, including backlogs larger than 4 MiB.
- **Open-file control:** follow mode limits active descriptors and falls back to polling where needed.
- **Terminal safety:** untrusted control characters are sanitized before terminal rendering.
- **Backpressure:** a slow output consumer can delay refreshes because stdout and stderr writes remain synchronous.
- **External streams:** Docker, system, and systemd watch streams reject individual lines larger than 2 MiB, stop the producer, and report an error instead of waiting indefinitely.
- **Stopping a stream:** `Ctrl+C` or `SIGTERM` ends logc's stream and waits for its immediate local log-reading subprocess to be reaped. Containers and system services keep running. Output writes remain synchronous, so cancellation does not interrupt an indefinitely blocked stdout/stderr write.
- **JSON mode:** paths and message text are preserved for downstream tools.

## Troubleshooting Recipes

### Investigate recent API timeouts

```bash
logc where api
logc api 'timeout|reset' --since 30m -C 2
logc api 'timeout|reset' --since 30m -f
```

### Identify a repeating error storm

```bash
logc watch ERROR api --since 30m
```

### Correlate application and platform failures

```bash
logc api ERROR --since 30m
logc system api --since 30m
logc docker --since 30m api
```

## Roadmap

### Implemented

- [x] Discover, classify, and follow recent local logs.
- [x] Search active, rotated, and gzip-compressed files.
- [x] Resolve targets by name, path, PID, and listening port.
- [x] Filter by time, category, module, context, and deduplication.
- [x] Stream systemd journal and Docker container logs.
- [x] Watch error rate, repeated events, and occurrence times.
- [x] Detect common logrotate coverage and follow rotated files.
- [x] Emit colored terminal output and structured JSON.
- [x] Load defaults plus user-defined source groups from `~/.logc.conf`.
- [x] Generate optional Bash command/flag completion with native filename fallback.

### Planned

- [ ] Publish and maintain Homebrew distribution so `brew install logc` becomes available.
- [ ] Publish and validate tagged binary releases for supported platforms.
- [ ] Expand distribution-specific discovery fixtures and integration tests.
- [ ] Improve source ranking for very large hosts.
- [ ] Extend completion to other shells and add manual pages.

## Contributing

Contributions are welcome.

1. Fork [debugc-clis/logc](https://github.com/debugc-clis/logc).
2. Create a focused branch.
3. Add tests for behavior changes.
4. Run `go test ./...`.
5. Open a pull request describing the operational problem and the chosen behavior.

Please keep `logc` local-first, read-only, scriptable, and predictable.

The project follows a recurring PM, Staff Go engineering, and independent review workflow. Each cycle prioritizes concrete SRE scenarios, implements and tests focused changes, and updates this README and relevant landing-page examples before publishing. See the [iteration playbook](docs/ITERATION_PLAYBOOK.md) and [iteration log and backlog](docs/ITERATION_LOG.md) for the process, verified work, and next priorities. Planned items are not advertised as shipped features.

## AI and Liability Notice

Parts of this project and its documentation may be generated or assisted by AI. AI-assisted changes should be reviewed and tested by maintainers and contributors before release.

This software is provided without warranty. To the maximum extent permitted by law, the author and contributors are not liable for data loss, service interruption, lost profits, operational impact, or other direct or indirect damages resulting from installation, configuration, or use. Users remain responsible for validating the tool in their own environments.
