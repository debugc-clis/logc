package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mixedSourceFixture(t *testing.T) (Config, string, string) {
	t.Helper()
	root := t.TempDir()
	directory := filepath.Join(root, "service")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	grouped := filepath.Join(directory, "api.log")
	ungrouped := filepath.Join(directory, "worker.log")
	writeSearchFollowLog(t, grouped, "ERROR grouped\n")
	writeSearchFollowLog(t, ungrouped, "ERROR ungrouped\n")
	cfg := defaultConfig()
	cfg.DefaultLogDirs = []string{root}
	cfg.Excludes = nil
	cfg.IgnoreLines = nil
	cfg.Groups = map[string][]string{"api": {grouped}}
	cfg.GroupCategories = map[string]string{"api": "web"}
	cfg.GroupModules = map[string]string{"api": "frontend"}
	return cfg, grouped, ungrouped
}

func setMixedSourceTime(t *testing.T, path string, modified time.Time) {
	t.Helper()
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
}

func TestMixedSourceDirectoryViewOrdering(t *testing.T) {
	for _, groupedName := range []string{"api.log", "z-api.log"} {
		for _, offset := range []time.Duration{-time.Minute, 0, time.Minute} {
			t.Run(fmt.Sprintf("%s/%s", groupedName, offset), func(t *testing.T) {
				cfg, grouped, ungrouped := mixedSourceFixture(t)
				if groupedName != filepath.Base(grouped) {
					renamed := filepath.Join(filepath.Dir(grouped), groupedName)
					if err := os.Rename(grouped, renamed); err != nil {
						t.Fatal(err)
					}
					grouped = renamed
					cfg.Groups["api"] = []string{grouped}
				}
				modified := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
				setMixedSourceTime(t, ungrouped, modified)
				setMixedSourceTime(t, grouped, modified.Add(offset))
				sources, warnings := listSourcesDetailed(cfg)
				if len(warnings) != 0 || len(sources) != 2 {
					t.Fatalf("sources=%+v warnings=%v", sources, warnings)
				}
				auto, ok := sourceByID(cfg, "app/service")
				if !ok || auto.Kind != "auto" || auto.Category != "app" || auto.Module != "service" || auto.Root != filepath.Dir(ungrouped) {
					t.Fatalf("auto=%+v found=%v", auto, ok)
				}
				requireGroupPaths(t, auto.Paths, []string{grouped, ungrouped})
				if status := logrotateStatus(auto.Paths, &logrotateRegistry{patterns: []string{grouped}}); status != "partial" {
					t.Fatalf("logrotate=%q want partial", status)
				}
				latest := modified
				if offset > 0 {
					latest = modified.Add(offset)
				}
				if !auto.Latest.Equal(latest) {
					t.Fatalf("latest=%s want=%s", auto.Latest, latest)
				}
				group, ok := sourceByID(cfg, "api")
				if !ok || group.Category != "web" || group.Module != "frontend" || !group.Latest.Equal(modified.Add(offset)) {
					t.Fatalf("group=%+v found=%v", group, ok)
				}
				requireGroupPaths(t, group.Paths, []string{grouped})
			})
		}
	}
}

func TestMixedSourceCoverageAndExclusions(t *testing.T) {
	for _, scenario := range []string{"overlap", "all-covered", "all-covered-overlap", "exclude-ungrouped", "exclude-grouped"} {
		t.Run(scenario, func(t *testing.T) {
			cfg, grouped, ungrouped := mixedSourceFixture(t)
			cfg.Groups["second"] = []string{grouped}
			want := []string{grouped, ungrouped}
			switch scenario {
			case "all-covered":
				cfg.Groups["second"] = []string{ungrouped}
			case "all-covered-overlap":
				cfg.Groups["api"] = []string{filepath.Dir(grouped)}
				cfg.Groups["second"] = []string{filepath.Join(filepath.Dir(grouped), "*.log")}
			case "exclude-ungrouped":
				cfg.Excludes = []string{ungrouped}
			case "exclude-grouped":
				cfg.Excludes = []string{grouped}
				want = []string{ungrouped}
			}
			auto, ok := sourceByID(cfg, "app/service")
			visible := scenario == "overlap" || scenario == "exclude-grouped"
			if ok != visible {
				t.Fatalf("auto=%+v found=%v want=%v", auto, ok, visible)
			}
			if visible {
				requireGroupPaths(t, auto.Paths, want)
			}
			for _, name := range []string{"api", "second"} {
				group, found := sourceByID(cfg, name)
				if !found || group.Kind != "group" {
					t.Fatalf("group=%+v found=%v", group, found)
				}
				paths := []string{grouped}
				if scenario == "all-covered" && name == "second" {
					paths = []string{ungrouped}
				} else if scenario == "all-covered-overlap" {
					paths = []string{grouped, ungrouped}
				} else if scenario == "exclude-grouped" {
					paths = nil
				}
				requireGroupPaths(t, group.Paths, paths)
			}
		})
	}
}

func TestMixedSourceNewestUngroupedMetadata(t *testing.T) {
	cfg, grouped, ungrouped := mixedSourceFixture(t)
	newest := filepath.Join(filepath.Dir(grouped), "nginx.log")
	writeSearchFollowLog(t, newest, "ERROR web\n")
	modified := time.Now()
	setMixedSourceTime(t, ungrouped, modified.Add(-time.Minute))
	setMixedSourceTime(t, newest, modified)
	for _, offset := range []time.Duration{-2 * time.Minute, 0, time.Minute} {
		setMixedSourceTime(t, grouped, modified.Add(offset))
		auto, ok := sourceByID(cfg, "web/service")
		if !ok || auto.Category != "web" || auto.Module != "service" {
			t.Fatalf("auto=%+v found=%v", auto, ok)
		}
		requireGroupPaths(t, auto.Paths, []string{grouped, ungrouped, newest})
	}
}

func TestMixedSourceIDCollision(t *testing.T) {
	cfg, grouped, ungrouped := mixedSourceFixture(t)
	cfg.Groups["app/service"] = []string{grouped}
	autoID := "app/service-" + sourceIDHash(filepath.Dir(grouped))
	auto, ok := sourceByID(cfg, autoID)
	if !ok || auto.Kind != "auto" {
		t.Fatalf("auto=%+v found=%v", auto, ok)
	}
	requireGroupPaths(t, auto.Paths, []string{grouped, ungrouped})
	groupID := "app/service-" + sourceIDHash(grouped)
	group, ok := sourceByID(cfg, groupID)
	if !ok || group.Kind != "group" {
		t.Fatalf("group=%+v found=%v", group, ok)
	}
	resolved, err := resolveTarget(cfg, autoID, false)
	if err != nil {
		t.Fatal(err)
	}
	requireGroupPaths(t, resolved.Paths, auto.Paths)
}

func TestMixedSourceSelectionAndDiscovery(t *testing.T) {
	cfg, grouped, ungrouped := mixedSourceFixture(t)
	setMixedSourceTime(t, grouped, time.Now().Add(time.Minute))
	for _, history := range []bool{false, true} {
		resolved, err := resolveTarget(cfg, "app/service", history)
		if err != nil || resolved.DefaultDiscovery || resolved.Name != "app/service" {
			t.Fatalf("resolved=%+v err=%v", resolved, err)
		}
		requireGroupPaths(t, resolved.Paths, []string{grouped, ungrouped})
		requireGroupPaths(t, resolved.Patterns, []string{filepath.Dir(grouped)})
	}
	resolved, pattern, err := interpretPositionals(cfg, []string{"app/service", "ERROR"}, "", true, timeZero)
	if err != nil || pattern != "ERROR" {
		t.Fatalf("resolved=%+v pattern=%q err=%v", resolved, pattern, err)
	}
	query, err := buildQuery(pattern, false, timeZero, 0, 0, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	out := &printer{stdout: &output, stderr: &bytes.Buffer{}}
	if matches, err := searchPaths(resolved.Paths, query, out); err != nil || matches != 2 {
		t.Fatalf("matches=%d err=%v output=%s", matches, err, &output)
	}
	requireGroupPaths(t, filterSourcePaths(cfg, resolved.Paths, []string{"web"}, nil), []string{grouped})
	requireGroupPaths(t, filterSourcePaths(cfg, resolved.Paths, nil, []string{"service"}), []string{ungrouped})
	followers := []*follower{
		newFollower(cfg, resolved.Patterns, cfg.Excludes, out, query, false),
		newSearchFollower(cfg, resolved, resolved.Paths, cfg.Excludes, out, query),
	}
	watcher := newAlertWatcher(cfg, resolved.Patterns, cfg.Excludes, resolved.Paths, query)
	defer func() {
		for _, state := range watcher.states {
			state.close()
		}
	}()
	watcher.rescan(false)
	if len(watcher.states) != 2 || watcher.states[grouped] == nil || watcher.states[ungrouped] == nil {
		t.Fatalf("watch states=%v", watcher.states)
	}
	for _, follower := range followers {
		defer follower.closeStates()
		follower.rescan()
		assertSearchFollowSources(t, follower, []string{grouped, ungrouped})
	}
	fresh := filepath.Join(filepath.Dir(grouped), "new.log")
	writeSearchFollowLog(t, fresh, "ERROR new\n")
	cfg.Groups["new-group"] = []string{fresh}
	for _, follower := range followers {
		follower.rescan()
		assertSearchFollowSources(t, follower, []string{grouped, ungrouped, fresh})
	}
	watcher.rescan(false)
	if len(watcher.states) != 3 || watcher.states[fresh] == nil {
		t.Fatalf("watch states=%v", watcher.states)
	}
}

func TestMixedSourceCLI(t *testing.T) {
	cfg, grouped, ungrouped := mixedSourceFixture(t)
	root := t.TempDir()
	binary := filepath.Join(root, "logc")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	config := filepath.Join(root, "config")
	writeSearchFollowLog(t, config, fmt.Sprintf("default_log_dir=!\ndefault_log_dir=%s\n[group.api]\npath=%s\ncategory=web\nmodule=frontend\n", cfg.DefaultLogDirs[0], grouped))
	run := func(args ...string) []byte {
		t.Helper()
		command := exec.CommandContext(ctx, binary, args...)
		command.Env = append(os.Environ(), "LOGC_CONFIG="+config, "NO_COLOR=1")
		var diagnostics bytes.Buffer
		command.Stderr = &diagnostics
		output, err := command.Output()
		if err != nil {
			t.Fatalf("args=%v err=%v stderr=%s", args, err, &diagnostics)
		}
		return output
	}
	modified := time.Now().Truncate(time.Second)
	setMixedSourceTime(t, ungrouped, modified)
	for _, offset := range []time.Duration{-time.Minute, 0, time.Minute} {
		setMixedSourceTime(t, grouped, modified.Add(offset))
		for _, filters := range [][]string{nil, {"--category", "app"}, {"--module", "service"}, {"--category", "APP", "--module", "SERVICE"}} {
			args := append([]string{"ls", "--json"}, filters...)
			var rows []struct {
				ID, Category, Module, Type, Location string
				Files                                int
				Latest                               time.Time
			}
			if err := json.Unmarshal(run(args...), &rows); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, row := range rows {
				if row.ID == "app/service" {
					found = true
					latest := modified
					if offset > 0 {
						latest = modified.Add(offset)
					}
					if row.Files != 2 || row.Category != "app" || row.Module != "service" || row.Type != "auto" || row.Location != filepath.Dir(grouped) || !row.Latest.Equal(latest) {
						t.Fatalf("row=%+v", row)
					}
				}
			}
			if !found || (len(filters) > 0 && len(rows) != 1) {
				t.Fatalf("filters=%v rows=%+v", filters, rows)
			}
			table := string(run(append([]string{"ls"}, filters...)...))
			found = false
			for _, line := range strings.Split(table, "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 8 && fields[0] == "app/service" {
					found = true
					if fields[1] != "app" || fields[2] != "service" || fields[3] != "auto" || fields[4] != "2" || !strings.HasSuffix(line, filepath.Dir(grouped)) {
						t.Fatalf("table=%s", table)
					}
				}
			}
			if !found {
				t.Fatalf("table=%s", table)
			}
		}
		var where struct {
			Paths []struct{ Path, Category, Module string }
		}
		if err := json.Unmarshal(run("where", "--json", "app/service"), &where); err != nil {
			t.Fatal(err)
		}
		if len(where.Paths) != 2 {
			t.Fatalf("where=%+v", where)
		}
		for _, path := range where.Paths {
			category, module := sourceMetadata(cfg, path.Path)
			if path.Category != category || path.Module != module {
				t.Fatalf("where path=%+v", path)
			}
		}
		search := string(run("app/service", "ERROR", "--no-color"))
		if !strings.Contains(search, "ERROR grouped") || !strings.Contains(search, "ERROR ungrouped") {
			t.Fatalf("search=%s", search)
		}
	}
}
