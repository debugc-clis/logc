package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDateextCLI(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "logc")
	buildContext, cancelBuild := context.WithTimeout(context.Background(), time.Minute)
	defer cancelBuild()
	if output, err := exec.CommandContext(buildContext, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	directory := filepath.Join(root, "logs")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(directory, "api.log")
	writeSearchFollowLog(t, active, "INFO active only\n")
	writeSearchFollowLog(t, active+".1", "ERROR numbered content\n")
	writeSearchFollowLog(t, active+"-20261210", "ERROR dateext plain content\n")
	writeSearchFollowLog(t, active+"-20261209.gz", "ERROR dateext gzip content\n")
	config := filepath.Join(root, "config")
	if err := os.WriteFile(config, []byte("default_log_dir=!\ndefault_log_dir="+directory+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{active, directory, filepath.Join(directory, "*.log*"), ""} {
		for _, mode := range []string{"recent", "all", "current"} {
			t.Run(filepath.Base(target)+"/"+mode, func(t *testing.T) {
				args := []string{}
				if target != "" {
					args = append(args, target)
				}
				args = append(args, "ERROR")
				if mode == "all" {
					args = append(args, "--all")
				} else if mode == "current" {
					args = append(args, "--current")
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				command := exec.CommandContext(ctx, binary, args...)
				command.Env = append(os.Environ(), "LOGC_CONFIG="+config, "NO_COLOR=1")
				var output, diagnostics bytes.Buffer
				command.Stdout, command.Stderr = &output, &diagnostics
				if err := command.Run(); err != nil {
					t.Fatalf("args=%v err=%v stderr=%s", args, err, &diagnostics)
				}
				for _, content := range []string{"ERROR numbered content", "ERROR dateext plain content", "ERROR dateext gzip content"} {
					wantCount := 1
					if mode == "current" {
						wantCount = 0
					}
					if got := strings.Count(output.String(), content); got != wantCount {
						t.Errorf("args=%v content=%q count=%d want=%d stdout=%s stderr=%s", args, content, got, wantCount, &output, &diagnostics)
					}
				}
			})
		}
	}
}

func TestDateextDiscoverySearch(t *testing.T) {
	for _, base := range []string{"api.log", "API.LOG"} {
		for _, scope := range []string{"sibling", "directory", "glob", "group", "default"} {
			t.Run(base+"/"+scope, func(t *testing.T) {
				root := t.TempDir()
				active := filepath.Join(root, base)
				now := time.Now().Truncate(time.Second)
				cutoff := now.Add(-time.Hour)
				bodies := map[string]string{
					active:                                   "INFO active only\n",
					active + ".1":                            "ERROR numbered content\n",
					active + "-20261210":                     "ERROR dateext plain content\n",
					active + "-20261209.gz":                  "ERROR dateext gzip content\n",
					active + "-20200101":                     "ERROR stale plain content\n",
					active + "-20200102.gz":                  "ERROR stale gzip content\n",
					active + "-excluded.gz":                  "ERROR excluded content\n",
					filepath.Join(root, "api.data-20261210"): "ERROR unrelated content\n",
				}
				original := map[string][]byte{}
				modified := map[string]time.Time{}
				for path, body := range bodies {
					writeSearchFollowLog(t, path, body)
					modified[path] = now
					if strings.Contains(path, "202001") {
						modified[path] = cutoff.Add(-time.Minute)
					}
					if err := os.Chtimes(path, modified[path], modified[path]); err != nil {
						t.Fatal(err)
					}
					if err := os.Chmod(path, 0o400); err != nil {
						t.Fatal(err)
					}
					var err error
					original[path], err = os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
				}
				cfg := defaultConfig()
				cfg.DefaultLogDirs = []string{root}
				cfg.Excludes = []string{active + "-excluded*"}
				cfg.IgnoreLines = nil
				cfg.Recent = time.Hour
				cfg.Groups = map[string][]string{"dateext-service": {filepath.Join(root, "*.LOG*"), filepath.Join(root, "*.log*")}}
				selector := root
				switch scope {
				case "sibling":
					selector = active
				case "glob":
					selector = filepath.Join(root, base+"*")
				case "group":
					selector = "dateext-service"
				}
				positionals := []string{selector, "ERROR"}
				if scope == "default" {
					positionals = []string{"ERROR"}
				}
				for _, all := range []bool{false, true} {
					window := cutoff
					if all {
						window = time.Time{}
					}
					resolved, pattern, err := interpretPositionals(cfg, positionals, "", true, window)
					if err != nil {
						t.Fatal(err)
					}
					wantPaths := []string{active, active + ".1", active + "-20261210", active + "-20261209.gz"}
					if all || scope != "default" {
						wantPaths = append(wantPaths, active+"-20200101", active+"-20200102.gz")
					}
					if !reflect.DeepEqual(uniqueSorted(resolved.Paths), uniqueSorted(wantPaths)) {
						t.Errorf("all=%t paths=%v want=%v", all, resolved.Paths, wantPaths)
					}
					query, err := buildQuery(pattern, false, window, 0, 0, false, nil)
					if err != nil {
						t.Fatal(err)
					}
					query.All = all
					var output, diagnostics bytes.Buffer
					matches, err := searchPaths(resolved.Paths, query, &printer{stdout: &output, stderr: &diagnostics})
					wantMatches := 3
					if all {
						wantMatches = 5
					}
					if err != nil || matches != wantMatches || diagnostics.Len() != 0 {
						t.Errorf("all=%t matches=%d want=%d err=%v diagnostics=%s", all, matches, wantMatches, err, &diagnostics)
					}
					for path, body := range bodies {
						want := path != active && path != active+"-excluded.gz" && !strings.Contains(path, ".data-") && (all || !strings.Contains(path, "202001"))
						if got := strings.Contains(output.String(), strings.TrimSpace(body)); got != want {
							t.Errorf("all=%t content=%q present=%t want=%t output=%s", all, body, got, want, &output)
						}
					}
					follower := newSearchFollower(cfg, resolved, nonHistorical(resolved.Paths), cfg.Excludes, &printer{stdout: &output, stderr: &diagnostics}, query)
					if err := follower.rescan(); err != nil {
						follower.closeStates()
						t.Fatal(err)
					}
					assertSearchFollowSources(t, follower, []string{active})
					follower.closeStates()
				}
				current, _, err := interpretPositionals(cfg, positionals, "", false, cutoff)
				if err != nil || !reflect.DeepEqual(current.Paths, []string{active}) {
					t.Errorf("current paths=%v err=%v", current.Paths, err)
				}
				defaults, err := discoverDefault(cfg)
				if err != nil || !reflect.DeepEqual(defaults, []string{active}) {
					t.Errorf("default follow paths=%v err=%v", defaults, err)
				}
				for path, before := range original {
					after, err := os.ReadFile(path)
					if err != nil || !bytes.Equal(before, after) {
						t.Errorf("log content changed: %s err=%v", path, err)
					}
					info, err := os.Stat(path)
					if err != nil {
						t.Fatal(err)
					}
					if !info.ModTime().Equal(modified[path]) || info.Mode().Perm() != 0o400 {
						t.Errorf("log metadata changed: %s", path)
					}
				}
			})
		}
	}
}
