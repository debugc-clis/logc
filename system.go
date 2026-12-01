package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"
)

func runSystemLogs(ctx context.Context, lines int, kernelOnly bool) error {
	cmd, err := systemLogsCommand(ctx, lines, kernelOnly, Query{})
	if err != nil {
		return err
	}
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	return cmd.Run()
}

func systemLogsCommand(ctx context.Context, lines int, kernelOnly bool, query Query) (*exec.Cmd, error) {
	if query.All && runtime.GOOS != "linux" {
		return nil, fmt.Errorf("--all system-log search requires journald on Linux")
	}
	if query.All && kernelOnly {
		return nil, fmt.Errorf("--all is not supported with kernel-only logs")
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		if kernelOnly {
			if path, err := exec.LookPath("dmesg"); err == nil {
				cmd = exec.CommandContext(ctx, path, "--follow", "--human")
			} else {
				return nil, fmt.Errorf("dmesg not found")
			}
		} else if path, ok := journaldCommand(); ok {
			args := []string{"--follow", "--output", "short-iso", "--no-pager"}
			if !query.All {
				if query.Since.IsZero() {
					args = append(args, "--lines", fmt.Sprint(lines))
				} else {
					args = append(args, "--since", query.Since.Format("2006-01-02 15:04:05"))
				}
			}
			cmd = exec.CommandContext(ctx, path, args...)
		} else if query.All {
			return nil, fmt.Errorf("journalctl is required for --all system-log search")
		} else if path, err := exec.LookPath("dmesg"); err == nil {
			cmd = exec.CommandContext(ctx, path, "--follow", "--human")
		} else {
			return nil, fmt.Errorf("neither journalctl nor dmesg found")
		}
	case "darwin":
		if kernelOnly {
			cmd = exec.CommandContext(ctx, "/usr/bin/log", "stream", "--style", "compact", "--predicate", "process == \"kernel\"")
		} else {
			cmd = exec.CommandContext(ctx, "/usr/bin/log", "stream", "--style", "compact")
		}
	default:
		return nil, fmt.Errorf("system log streaming is not supported on %s", runtime.GOOS)
	}
	return cmd, nil
}

func runSystemLogsFiltered(ctx context.Context, cfg Config, lines int, kernelOnly bool, query Query, out *printer) error {
	if runtime.GOOS == "linux" && !kernelOnly {
		if _, ok := journaldCommand(); !ok {
			if paths := resolveSystemLogFiles(cfg, false); len(paths) > 0 {
				return runSystemFileLogs(ctx, cfg, paths, lines, query, out)
			}
		}
	}
	cmd, err := systemLogsCommand(ctx, lines, kernelOnly, query)
	if err != nil {
		return err
	}
	return runFilteredCommand(ctx, cmd, "system", query, out)
}

func journaldCommand() (string, bool) {
	path, err := exec.LookPath("journalctl")
	if err != nil {
		return "", false
	}
	for _, socket := range []string{"/run/systemd/journal/socket", "/run/systemd/journal/stdout"} {
		if _, err := os.Stat(socket); err == nil {
			return path, true
		}
	}
	return "", false
}

func resolveSystemLogFiles(cfg Config, includeHistory bool) []string {
	paths, err := resolvePatternsWithHistory(cfg.SystemLogPaths, nil, includeHistory)
	if err != nil {
		return nil
	}
	if includeHistory {
		paths = expandRotatedSiblings(paths, nil)
	}
	return uniqueSorted(paths)
}

func runSystemFileLogs(ctx context.Context, cfg Config, activePaths []string, lines int, query Query, out *printer) error {
	searchMode := query.Regex != nil || !query.Since.IsZero() || query.All
	if searchMode {
		paths := activePaths
		if query.All || !query.Since.IsZero() {
			paths = resolveSystemLogFiles(cfg, true)
		}
		sortRecentFirst(paths)
		if query.All || !query.Since.IsZero() {
			matches, err := searchPaths(paths, query, out)
			if query.Regex != nil && !isSearchOutputError(err) {
				out.infof("%d matching lines", matches)
			}
			if err != nil {
				return err
			}
		} else {
			if err := showSnapshot(paths, lines, query, out); err != nil {
				return err
			}
		}
	} else {
		sort.Strings(activePaths)
		if err := showSnapshot(activePaths, lines, query, out); err != nil {
			return err
		}
	}

	followQuery := query
	followQuery.Since = time.Time{}
	followerConfig := cfg
	followerConfig.Lines = lines
	f := newFollower(followerConfig, cfg.SystemLogPaths, nil, out, followQuery, true)
	return f.run(ctx)
}

func unitCommand(ctx context.Context, unit string, lines int, follow bool, q Query) (*exec.Cmd, error) {
	if runtime.GOOS != "linux" {
		return nil, fmt.Errorf("systemd unit logs are supported on Linux only")
	}
	path, err := exec.LookPath("journalctl")
	if err != nil {
		return nil, fmt.Errorf("journalctl not found")
	}
	args := []string{"-u", unit, "--output", "short-iso", "--no-pager"}
	if !q.All {
		if !q.Since.IsZero() {
			args = append(args, "--since", q.Since.Format("2006-01-02 15:04:05"))
		} else {
			args = append(args, "--lines", fmt.Sprint(lines))
		}
	}
	if follow {
		args = append(args, "--follow")
	}
	return exec.CommandContext(ctx, path, args...), nil
}

func runSystemUnit(ctx context.Context, unit string, lines int, follow bool) error {
	cmd, err := unitCommand(ctx, unit, lines, follow, Query{})
	if err != nil {
		return err
	}
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	return cmd.Run()
}

func runSystemUnitFiltered(ctx context.Context, unit string, lines int, follow bool, q Query, out *printer) error {
	cmd, err := unitCommand(ctx, unit, lines, follow, q)
	if err != nil {
		return err
	}
	return runFilteredCommand(ctx, cmd, "systemd:"+unit, q, out)
}

type systemOutputError struct {
	Source string
	Err    error
}

func (err *systemOutputError) Error() string {
	return fmt.Sprintf("failed to write logs from %s: %v", sanitizeTerminalText(err.Source), err.Err)
}

func (err *systemOutputError) Unwrap() error { return err.Err }

func isSystemOutputError(err error) bool {
	var outputErr *systemOutputError
	return errors.As(err, &outputErr)
}

func runFilteredCommand(ctx context.Context, cmd *exec.Cmd, source string, q Query, out *printer) error {
	pipe, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	defer pipe.Close()
	defer writer.Close()
	stderr, stderrWriter, err := os.Pipe()
	if err != nil {
		return err
	}
	defer stderr.Close()
	defer stderrWriter.Close()
	cmd.Stdout, cmd.Stderr = writer, stderrWriter
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = writer.Close()
	_ = stderrWriter.Close()
	stop := func() {
		stopLogCommand(cmd, pipe)
		_ = stderr.Close()
	}
	stopWatching := make(chan struct{})
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		select {
		case <-ctx.Done():
			stop()
		case <-stopWatching:
		}
	}()
	defer func() {
		close(stopWatching)
		<-watchDone
	}()
	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()
	stderrDone := make(chan error, 1)
	go func() {
		_, err := io.Copy(&blockWriter{writer: out.errors()}, stderr)
		if err != nil {
			stop()
		}
		stderrDone <- err
	}()

	s := bufio.NewScanner(pipe)
	buf := make([]byte, 64*1024)
	s.Buffer(buf, 2*1024*1024)
	filter := &follower{query: q}
	state := &fileState{}
	headerShown := false
	writeLine := func(line string) error {
		if out.json {
			return out.block(source, []string{line}, "")
		}
		writer := &blockWriter{writer: out.output()}
		if !headerShown {
			fmt.Fprintln(writer)
			fmt.Fprintln(writer, out.header(source, "following"))
			headerShown = true
		}
		fmt.Fprintf(writer, "  %s\n", out.decorate(line))
		return writer.err
	}
	var outputErr error
scan:
	for s.Scan() {
		line := strings.TrimSuffix(s.Text(), "\r")
		for _, selected := range filter.streamFilter(state, []string{line}) {
			if outputErr = writeLine(selected); outputErr != nil {
				break scan
			}
		}
	}
	if outputErr == nil {
		if summary, ok := takeStreamDedupSummary(state); ok {
			outputErr = writeLine(summary)
		}
	}
	scanErr := s.Err()
	if outputErr != nil || scanErr != nil {
		stop()
	}
	waitErr := <-waitDone
	stderrErr := <-stderrDone
	if outputErr != nil {
		return &systemOutputError{Source: source, Err: outputErr}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if stderrErr != nil && errors.Is(scanErr, os.ErrClosed) && !errors.Is(stderrErr, os.ErrClosed) {
		return stderrErr
	}
	if scanErr != nil {
		return scanErr
	}
	if stderrErr != nil {
		return stderrErr
	}
	return waitErr
}
