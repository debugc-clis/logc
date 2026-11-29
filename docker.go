package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func dockerLogsArgs(args []string) []string {
	dockerArgs := []string{"logs"}
	if !hasDockerFollow(args) {
		dockerArgs = append(dockerArgs, "--follow")
	}
	return append(dockerArgs, args...)
}

func hasDockerFollow(args []string) bool {
	_, follow := inspectDockerLogsArgs(args)
	return follow
}

func inspectDockerLogsArgs(args []string) (container string, follow bool) {
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			if container == "" && index+1 < len(args) {
				container = args[index+1]
			}
			break
		}
		if strings.HasPrefix(arg, "--") {
			name, _, hasValue := strings.Cut(arg, "=")
			switch name {
			case "--since", "--until", "--tail":
				if !hasValue {
					index++
				}
			case "--follow":
				follow = true
			}
			continue
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			for short := 1; short < len(arg); short++ {
				switch arg[short] {
				case 'f':
					follow = true
				case 't':
				case 'n':
					if short+1 == len(arg) {
						index++
					}
					short = len(arg)
				default:
					short = len(arg)
				}
			}
			continue
		}
		if container == "" {
			container = arg
		}
	}
	return container, follow
}

func dockerCommand(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Fprintln(os.Stderr, "logc: usage: logc docker [docker logs options] [-m REGEX] [-i] [-C N] [--dedup] [--no-color] [--json] CONTAINER")
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "logc: usage: logc docker [docker logs options] CONTAINER")
		return 2
	}
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logc docker:", err)
		return 1
	}
	dockerInput, view, err := parseDockerViewArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "logc docker:", err)
		return 2
	}
	query, err := buildQuery(view.match, view.ignoreCase, time.Time{}, view.context, view.context, view.dedup, cfg.IgnoreLines)
	if err != nil {
		fmt.Fprintln(os.Stderr, "logc docker:", err)
		return 2
	}
	out := newPrinter(cfg.Color && !view.noColor && !view.json)
	container, _ := inspectDockerLogsArgs(dockerInput)
	out.sourceMeta = func(string) (string, string) { return "container", container }
	out.json = view.json

	docker, err := exec.LookPath("docker")
	if err != nil {
		fmt.Fprintln(os.Stderr, "logc docker: docker not found in PATH")
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cmd := exec.CommandContext(ctx, docker, dockerLogsArgs(dockerInput)...)
	cmd.Stdin = os.Stdin
	source := "docker:" + container
	if err := runDockerLogCommand(ctx, cmd, source, query, out); err != nil && (isDockerOutputError(err) || ctx.Err() == nil) {
		fmt.Fprintln(os.Stderr, "logc docker:", err)
		return 1
	}
	return 0
}

type dockerOutputError struct {
	Source string
	Err    error
}

func (err *dockerOutputError) Error() string {
	return fmt.Sprintf("failed to write logs from %s: %v", sanitizeTerminalText(err.Source), err.Err)
}

func (err *dockerOutputError) Unwrap() error { return err.Err }

func isDockerOutputError(err error) bool {
	var outputErr *dockerOutputError
	return errors.As(err, &outputErr)
}

func runDockerLogCommand(ctx context.Context, cmd *exec.Cmd, source string, query Query, out *printer) error {
	reader, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	defer reader.Close()
	defer writer.Close()
	cmd.Stdout, cmd.Stderr = writer, writer
	if err := cmd.Start(); err != nil {
		_ = writer.Close()
		return err
	}
	_ = writer.Close()
	stopWatching := make(chan struct{})
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		select {
		case <-ctx.Done():
			stopLogCommand(cmd, reader)
		case <-stopWatching:
		}
	}()
	defer func() {
		close(stopWatching)
		<-watchDone
	}()
	done := make(chan error, 1)
	go func() {
		runErr := cmd.Wait()
		done <- runErr
	}()

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), maxCarryBytes)
	filter := &follower{query: query}
	state := &fileState{}
	writeLine := func(line string) error {
		if out.json {
			return out.block(source, []string{line}, "")
		}
		writer := &blockWriter{writer: out.output()}
		_, err := fmt.Fprintln(writer, out.decorate(line))
		return err
	}
	var outputErr error
scan:
	for scanner.Scan() {
		for _, selected := range filter.streamFilter(state, []string{strings.TrimSuffix(scanner.Text(), "\r")}) {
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
	scanErr := scanner.Err()
	if outputErr != nil || scanErr != nil {
		stopLogCommand(cmd, reader)
	}
	runErr := <-done
	if outputErr != nil {
		return &dockerOutputError{Source: source, Err: outputErr}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if scanErr != nil {
		return scanErr
	}
	return runErr
}

type dockerViewOptions struct {
	match      string
	ignoreCase bool
	context    int
	dedup      bool
	noColor    bool
	json       bool
}

func parseDockerViewArgs(args []string) ([]string, dockerViewOptions, error) {
	forwarded := make([]string, 0, len(args))
	options := dockerViewOptions{}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		next := func() (string, error) {
			if index+1 >= len(args) {
				return "", fmt.Errorf("%s requires a value", arg)
			}
			index++
			return args[index], nil
		}
		switch arg {
		case "-m", "--match":
			value, err := next()
			if err != nil {
				return nil, options, err
			}
			options.match = severityPattern(value)
		case "-i", "--ignore-case":
			options.ignoreCase = true
		case "-C", "--context":
			value, err := next()
			if err != nil {
				return nil, options, err
			}
			contextLines, err := strconv.Atoi(value)
			if err != nil || contextLines < 0 {
				return nil, options, fmt.Errorf("invalid context %q", value)
			}
			options.context = contextLines
		case "--dedup":
			options.dedup = true
		case "--no-color":
			options.noColor = true
		case "--json":
			options.json = true
		case "--":
			forwarded = append(forwarded, args[index+1:]...)
			index = len(args)
		default:
			forwarded = append(forwarded, arg)
		}
	}
	if len(forwarded) == 0 {
		return nil, options, fmt.Errorf("container name is required")
	}
	return forwarded, options, nil
}
