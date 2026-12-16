//go:build freebsd

package source

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	procpkg "github.com/pranshuparmar/witr/internal/proc"
	"github.com/pranshuparmar/witr/pkg/model"
)

var (
	shellCache     map[string]bool
	shellCacheOnce sync.Once
)

// loadShellsFromEtc reads /etc/shells and returns a map of valid shells
func loadShellsFromEtc() map[string]bool {
	shells := make(map[string]bool)

	// Fallback list in case /etc/shells is not readable
	fallback := []string{"sh", "bash", "zsh", "csh", "tcsh", "ksh", "fish", "dash"}
	for _, s := range fallback {
		shells[s] = true
	}

	data, err := os.ReadFile("/etc/shells")
	if err != nil {
		return shells
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		shellName := filepath.Base(line)
		shells[shellName] = true
	}

	return shells
}

func getShells() map[string]bool {
	shellCacheOnce.Do(func() {
		shellCache = loadShellsFromEtc()
	})
	return shellCache
}

func detectBsdRc(ancestry []model.Process) *model.Source {
	// Priority 1: Check for explicit service detection via /var/run/*.pid
	for _, p := range ancestry {
		if p.Service != "" {
			src := &model.Source{
				Type: model.SourceBsdRc,
				Name: p.Service,
				Logs: bsdRcLogs,
				Details: map[string]string{
					"service": p.Service,
				},
			}

			if path := resolveRcScript(p.Service); path != "" {
				src.UnitFile = path
				src.Description = readRcDescription(path)
				src.Stop = "service " + shellWord(filepath.Base(path)) + " stop"
			}
			src.Restart = rcRestart(ancestry)

			return src
		}
	}

	// Priority 2: a direct child of init with no shell above it, whose name
	// is an rc.d script's. Anything else adopted by init (a nohup'd job, a
	// daemon whose starter exited) is left to detectInit: without a script
	// there's no service to name.
	if len(ancestry) >= 2 {
		target := ancestry[len(ancestry)-1]
		shells := getShells()

		hasShell := false
		for i := 0; i < len(ancestry)-1; i++ {
			if shells[filepath.Base(ancestry[i].Command)] {
				hasShell = true
				break
			}
		}

		if target.PPID == 1 && !hasShell {
			if path := resolveRcScript(target.Command); path != "" {
				return &model.Source{
					Type:        model.SourceBsdRc,
					Name:        filepath.Base(path),
					Logs:        bsdRcLogs,
					UnitFile:    path,
					Description: readRcDescription(path),
					Restart:     rcRestart(ancestry),
					Stop:        "service " + shellWord(filepath.Base(path)) + " stop",
				}
			}
		}
	}

	return nil
}

// rcRestart says whether the target (the last of ancestry) is started again
// after a kill. rc.d starts a service once; a script that runs it under
// daemon(8) with -r or -R restarts it, and daemon watches only its own child.
func rcRestart(ancestry []model.Process) string {
	for i := len(ancestry) - 2; i >= 0; i-- {
		p := ancestry[i]
		if filepath.Base(p.Command) != "daemon" || !daemonRestarts(p.Cmdline) {
			continue
		}
		if i == len(ancestry)-2 {
			return fmt.Sprintf("yes (daemon, pid %d, runs it with -r)", p.PID)
		}
		return fmt.Sprintf("not by daemon (pid %d), which restarts only its own child (pid %d)", p.PID, ancestry[i+1].PID)
	}
	return "no (rc.d starts it once)"
}

// daemonRestarts reports whether a daemon(8) command line asks it to restart
// its child: -r, -R <delay>, --restart or --restart-delay, alone or (-r) in a
// group of daemon's flags without arguments (-fr). Its options end at the
// first word that isn't one, where the child's command starts.
func daemonRestarts(cmdline string) bool {
	fields := procpkg.SplitCommandLine(cmdline)
	for i := 1; i < len(fields); i++ {
		f := fields[i]
		switch {
		case f == "--" || !strings.HasPrefix(f, "-") || f == "-":
			return false
		case strings.HasPrefix(f, "--"):
			name, _, hasValue := strings.Cut(f[2:], "=")
			if name == "restart" || name == "restart-delay" {
				return true
			}
			if !hasValue && daemonLongArgs[name] {
				i++
			}
		default:
			// A group of letters, up to one that takes an argument: the rest
			// of the word, or else the next one.
			for j, c := range f[1:] {
				if c == 'r' || c == 'R' {
					return true
				}
				if strings.ContainsRune(daemonShortArgs, c) {
					if j == len(f)-2 {
						i++
					}
					break
				}
			}
		}
	}
	return false
}

// daemonShortArgs and daemonLongArgs are daemon(8)'s options that take an
// argument.
const daemonShortArgs = "lmoPpsTtu"

var daemonLongArgs = map[string]bool{
	"syslog-facility": true, "output-mask": true, "output-file": true, "supervisor-pidfile": true,
	"child-pidfile": true, "syslog-priority": true, "syslog-tag": true, "title": true, "user": true,
}

func readRcDescription(path string) string {
	if path == "" {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	// Simple heuristic: look for "# description:" or similar
	buf := make([]byte, 2048)
	n, err := f.Read(buf)
	if err != nil && n == 0 {
		return ""
	}
	content := string(buf[:n])
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "# description:") {
			return strings.TrimSpace(line[14:]) // len("# description:") is 14
		}
		if strings.HasPrefix(lower, "# desc:") {
			return strings.TrimSpace(line[7:])
		}
	}
	return ""
}

// rcDirs are where the base system and ports keep rc.d scripts.
var rcDirs = []string{"/etc/rc.d", "/usr/local/etc/rc.d"}

// resolveRcScript returns the rc.d script for serviceName, or "". Script
// names are shell variable names (${name}_enable), so a program named with
// "-" runs from a script named with "_" (local-unbound from local_unbound,
// php-fpm from php_fpm).
func resolveRcScript(serviceName string) string {
	if serviceName == "" || strings.ContainsAny(serviceName, "/\x00") {
		return ""
	}
	names := []string{serviceName}
	if u := strings.ReplaceAll(serviceName, "-", "_"); u != serviceName {
		names = append(names, u)
	}
	for _, n := range names {
		for _, dir := range rcDirs {
			path := dir + "/" + n
			if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
				return path
			}
		}
	}
	return ""
}
