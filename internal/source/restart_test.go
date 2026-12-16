package source

import "testing"

// Restart= decides what a kill does, split by signal for the on-* settings;
// systemd watches only the main process; a timer starts the service anyway.
func TestSystemdRestart(t *testing.T) {
	for _, tc := range []struct {
		setting      string
		mainPID, pid int
		timer, want  string
	}{
		{"always", 10, 10, "", "yes (Restart=always)"},
		{"no", 10, 10, "", "no (Restart=no)"},
		{"on-failure", 10, 10, "", "after kill -9 or a crash, not after a plain kill (Restart=on-failure)"},
		{"on-success", 0, 10, "", "after a plain kill, not after kill -9 (Restart=on-success)"},
		{"always", 10, 11, "", "not by systemd, which restarts web.service only when its main process (pid 10) exits (Restart=always)"},
		{"no", 10, 10, "web.timer", "no (Restart=no); web.timer starts it again on schedule"},
		{"", 10, 10, "", ""},
	} {
		if got := SystemdRestart("web.service", tc.setting, tc.mainPID, tc.pid, tc.timer); got != tc.want {
			t.Errorf("SystemdRestart(%q, main %d, pid %d, %q) = %q, want %q", tc.setting, tc.mainPID, tc.pid, tc.timer, got, tc.want)
		}
	}
}
