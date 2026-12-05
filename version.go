package main

import (
	"regexp"
	"runtime/debug"
	"strings"
)

const moduleVersionNumber = `(0|[1-9][0-9]*)`

var moduleVersionPattern = regexp.MustCompile(`^v` + moduleVersionNumber + `(\.` + moduleVersionNumber + `(\.` + moduleVersionNumber + `(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?)?)?$`)

func buildVersion() string {
	info, _ := debug.ReadBuildInfo()
	return versionLabel(version, info)
}

func versionLabel(label string, info *debug.BuildInfo) string {
	if label != "" && label != "dev" {
		return label
	}
	if info == nil {
		return "dev"
	}
	if validMainModuleVersion(info.Main.Version) {
		return info.Main.Version
	}
	var revision string
	var dirty bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			dirty = setting.Value == "true"
		}
	}
	if len(revision) != 40 && len(revision) != 64 {
		return "dev"
	}
	for _, digit := range revision {
		if !(digit >= '0' && digit <= '9' || digit >= 'a' && digit <= 'f' || digit >= 'A' && digit <= 'F') {
			return "dev"
		}
	}
	label = "dev-" + revision[:12]
	if dirty {
		label += "-dirty"
	}
	return label
}

func validMainModuleVersion(value string) bool {
	if !moduleVersionPattern.MatchString(value) {
		return false
	}
	core, _, _ := strings.Cut(value, "+")
	_, prerelease, hasPrerelease := strings.Cut(core, "-")
	if !hasPrerelease {
		return true
	}
	for _, identifier := range strings.Split(prerelease, ".") {
		if len(identifier) < 2 || identifier[0] != '0' {
			continue
		}
		numeric := true
		for _, digit := range identifier {
			if digit < '0' || digit > '9' {
				numeric = false
				break
			}
		}
		if numeric {
			return false
		}
	}
	return true
}
