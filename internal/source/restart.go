package source

import "fmt"

// SystemdRestart says whether systemd starts the target (pid) again after a
// kill, from the service's Restart= setting. systemd counts an exit on
// SIGTERM, SIGINT, SIGHUP or SIGPIPE as clean and SIGKILL's as not, so the
// on-* settings split a plain kill from kill -9. It acts only when the
// service's main process exits; a timer starts the service again whatever
// the setting. "" when the setting is unknown. Only Linux reads the setting;
// the playground's fixtures (docs/fixtures/gen) call it too.
// ponytail: SuccessExitStatus= and RestartPreventExitStatus= can move a
// signal from one side to the other; they aren't read.
func SystemdRestart(unit, setting string, mainPID, pid int, timer string) string {
	var answer string
	switch setting {
	case "":
		return ""
	case "no":
		answer = "no"
	case "always":
		answer = "yes"
	case "on-success":
		answer = "after a plain kill, not after kill -9"
	case "on-failure", "on-abnormal", "on-abort":
		answer = "after kill -9 or a crash, not after a plain kill"
	case "on-watchdog":
		answer = "no, only when its watchdog times out"
	default:
		answer = "as its setting says"
	}
	if setting != "no" && mainPID > 0 && mainPID != pid {
		answer = fmt.Sprintf("not by systemd, which restarts %s only when its main process (pid %d) exits", unit, mainPID)
	}
	answer += " (Restart=" + setting + ")"
	if timer != "" {
		answer += "; " + timer + " starts it again on schedule"
	}
	return answer
}
