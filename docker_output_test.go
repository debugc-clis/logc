package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type dockerFailWriter struct {
	calls     int
	failAt    int
	short     bool
	cause     error
	onFailure func()
	output    bytes.Buffer
}

type dockerCancelWriter struct {
	cancel context.CancelFunc
}

func (writer dockerCancelWriter) Write(data []byte) (int, error) {
	writer.cancel()
	return len(data), nil
}

func (writer *dockerFailWriter) Write(data []byte) (int, error) {
	writer.calls++
	if writer.calls >= writer.failAt {
		if writer.onFailure != nil {
			writer.onFailure()
		}
		if writer.short {
			return len(data) - 1, nil
		}
		return 0, writer.cause
	}
	return writer.output.Write(data)
}

func TestDockerOutputProducer(t *testing.T) {
	mode := os.Getenv("LOGC_DOCKER_OUTPUT_PRODUCER")
	if mode == "" {
		return
	}
	if mode == "descendant" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}
	if mode == "inherited" {
		child := exec.Command(os.Args[0], "-test.run=^TestDockerOutputProducer$")
		child.Env = append(os.Environ(), "LOGC_DOCKER_OUTPUT_PRODUCER=descendant")
		child.Stdin = os.NewFile(3, "gate")
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		fmt.Fprintln(os.Stdout, "ERROR inherited pipe")
		_ = child.Wait()
		os.Exit(0)
	}
	fmt.Fprint(os.Stdout, "ERROR first\nERROR first\nERROR next\nERROR next\n")
	switch mode {
	case "silent":
		time.Sleep(30 * time.Second)
	case "flood":
		for {
			fmt.Fprintln(os.Stdout, "ERROR flood")
		}
	case "exit":
		os.Exit(7)
	}
	os.Exit(0)
}

func TestDockerOutputFailures(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		for _, short := range []bool{false, true} {
			for _, mode := range []string{"finite", "silent", "flood", "exit"} {
				for _, phase := range []string{"line", "stream-summary", "after-summary", "final-summary", "final-summary-cancel", "cancel"} {
					if strings.HasPrefix(phase, "final-summary") && (mode == "silent" || mode == "flood") {
						continue
					}
					t.Run(fmt.Sprintf("json=%v/short=%v/%s/%s", jsonMode, short, mode, phase), func(t *testing.T) {
						t.Parallel()
						ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
						defer cancel()
						command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDockerOutputProducer$")
						command.Env = append(os.Environ(), "LOGC_DOCKER_OUTPUT_PRODUCER="+mode)
						cause := errors.New("docker sink failed")
						writer := &dockerFailWriter{failAt: 1, short: short, cause: cause}
						switch phase {
						case "stream-summary":
							writer.failAt = 2
						case "after-summary":
							writer.failAt = 3
						case "final-summary", "final-summary-cancel":
							writer.failAt = 4
							if phase == "final-summary-cancel" {
								writer.onFailure = cancel
							}
						case "cancel":
							writer.onFailure = cancel
						}
						query := Query{Dedup: true}
						err := runDockerLogCommand(ctx, command, "docker:api", query, &printer{stdout: writer, json: jsonMode})
						if short {
							cause = io.ErrShortWrite
						}
						var outputErr *dockerOutputError
						if !isDockerOutputError(err) || !errors.As(err, &outputErr) || outputErr.Source != "docker:api" || !errors.Is(err, cause) || !strings.Contains(fmt.Sprint(err), "docker:api") {
							t.Errorf("error=%v, want source-aware %v", err, cause)
						}
						if writer.calls != writer.failAt {
							t.Errorf("writes=%d, want %d", writer.calls, writer.failAt)
						}
						if phase != "cancel" && phase != "final-summary-cancel" && ctx.Err() != nil {
							t.Error("waited for deadline instead of stopping owned reader")
						}
						if command.ProcessState == nil {
							t.Error("reader not reaped")
						}
						if err := command.Process.Signal(syscall.Signal(0)); !errors.Is(err, os.ErrProcessDone) {
							t.Errorf("reader still live: %v", err)
						}
					})
				}
			}
		}
	}
}

func TestDockerOutputInheritedPipe(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		for _, phase := range []string{"error", "short", "cancel"} {
			t.Run(fmt.Sprintf("json=%v/%s", jsonMode, phase), func(t *testing.T) {
				gateReader, gateWriter, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				defer gateReader.Close()
				defer gateWriter.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDockerOutputProducer$")
				command.Env = append(os.Environ(), "LOGC_DOCKER_OUTPUT_PRODUCER=inherited")
				command.ExtraFiles = []*os.File{gateReader}
				cause := errors.New("inherited sink failure")
				writer := io.Writer(&dockerFailWriter{failAt: 1, cause: cause, short: phase == "short"})
				if phase == "cancel" {
					writer = dockerCancelWriter{cancel: cancel}
				}
				result := make(chan error, 1)
				go func() {
					result <- runDockerLogCommand(ctx, command, "docker:api", Query{}, &printer{stdout: writer, json: jsonMode})
				}()
				select {
				case err = <-result:
				case <-time.After(2 * time.Second):
					gateWriter.Close()
					cancel()
					select {
					case <-result:
					case <-time.After(3 * time.Second):
						t.Fatal("reader cleanup did not join")
					}
					t.Fatal("waited for descendant-held output instead of closing the owned transport")
				}
				if phase == "cancel" {
					if !errors.Is(err, context.Canceled) || isDockerOutputError(err) {
						t.Fatalf("healthy cancellation: %v", err)
					}
				} else {
					if phase == "short" {
						cause = io.ErrShortWrite
					}
					if !isDockerOutputError(err) || !errors.Is(err, cause) || ctx.Err() != nil {
						t.Fatalf("output failure: %v, context: %v", err, ctx.Err())
					}
				}
				if command.ProcessState == nil {
					t.Fatal("owned reader was not reaped")
				}
			})
		}
	}
}

func TestDockerOutputHealthyEOF(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		t.Run(fmt.Sprint(jsonMode), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDockerOutputProducer$")
			command.Env = append(os.Environ(), "LOGC_DOCKER_OUTPUT_PRODUCER=finite")
			var output bytes.Buffer
			out := &printer{stdout: &output, json: jsonMode}
			if err := runDockerLogCommand(ctx, command, "docker:api", Query{Dedup: true}, out); err != nil {
				t.Fatal(err)
			}
			if strings.Count(output.String(), "previous line repeated 1 additional times") != 2 ||
				strings.Count(output.String(), "ERROR first") != 1 || strings.Count(output.String(), "ERROR next") != 1 {
				t.Fatalf("unexpected output: %s", output.String())
			}
		})
	}
}

func TestDockerOutputHealthyCancellation(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		t.Run(fmt.Sprint(jsonMode), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDockerOutputProducer$")
			command.Env = append(os.Environ(), "LOGC_DOCKER_OUTPUT_PRODUCER=silent")
			err := runDockerLogCommand(ctx, command, "docker:api", Query{}, &printer{stdout: dockerCancelWriter{cancel: cancel}, json: jsonMode})
			if !errors.Is(err, context.Canceled) || isDockerOutputError(err) {
				t.Fatalf("healthy cancellation = %v", err)
			}
			if command.ProcessState == nil {
				t.Fatal("returned without reaping reader")
			}
		})
	}
}

func TestDockerCommandOutputFailureExit(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		for _, mode := range []string{"finite", "silent", "flood", "sigpipe"} {
			t.Run(fmt.Sprintf("json=%v/%s", jsonMode, mode), func(t *testing.T) {
				t.Parallel()
				directory := t.TempDir()
				script := "#!/bin/sh\nprintf 'ERROR event\\n'\n"
				switch mode {
				case "silent":
					script += "exec /bin/sleep 30\n"
				case "flood":
					script += "while :; do printf 'ERROR flood\\n'; done\n"
				}
				if err := os.WriteFile(filepath.Join(directory, "docker"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(directory, "readonly")
				if err := os.WriteFile(path, nil, 0600); err != nil {
					t.Fatal(err)
				}
				readonly, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer readonly.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				args := []string{"-test.run=^TestDockerCommandHelper$", "--", "api"}
				if jsonMode {
					args = append(args, "--json")
				}
				command := exec.CommandContext(ctx, os.Args[0], args...)
				command.Env = append(os.Environ(), "LOGC_DOCKER_COMMAND_HELPER=1", "PATH="+directory, "LOGC_CONFIG="+filepath.Join(directory, "missing.conf"))
				command.Stdout = readonly
				if mode == "sigpipe" {
					reader, writer, err := os.Pipe()
					if err != nil {
						t.Fatal(err)
					}
					reader.Close()
					defer writer.Close()
					command.Stdout = writer
				}
				var diagnostic bytes.Buffer
				command.Stderr = &diagnostic
				err = command.Run()
				var exitErr *exec.ExitError
				if mode == "sigpipe" {
					if !errors.As(err, &exitErr) || ctx.Err() != nil {
						t.Fatalf("closed pipeline exit=%v context=%v", err, ctx.Err())
					}
					status, ok := exitErr.Sys().(syscall.WaitStatus)
					if !ok || !status.Signaled() || status.Signal() != syscall.SIGPIPE {
						t.Fatalf("SIGPIPE changed: %v", err)
					}
					return
				}
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 || ctx.Err() != nil {
					t.Fatalf("exit=%v context=%v diagnostic=%s", err, ctx.Err(), &diagnostic)
				}
				if !strings.Contains(diagnostic.String(), "failed to write logs from docker:api") {
					t.Fatalf("missing diagnostic: %s", &diagnostic)
				}
			})
		}
	}
}
