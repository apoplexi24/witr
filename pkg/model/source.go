package model

type SourceType string

const (
	SourceContainer      SourceType = "container"
	SourceSystemd        SourceType = "systemd"
	SourceLaunchd        SourceType = "launchd"
	SourceBsdRc          SourceType = "bsdrc"
	SourceSupervisor     SourceType = "supervisor"
	SourceCron           SourceType = "cron"
	SourceSSH            SourceType = "ssh"
	SourceShell          SourceType = "shell"
	SourceWindowsService SourceType = "windows_service"
	SourceInit           SourceType = "init"
	SourceUnknown        SourceType = "unknown"
)

type Source struct {
	Type        SourceType
	Name        string
	Description string
	UnitFile    string
	Logs        string // where to read its logs, e.g. a journalctl command
	// Restart says whether the source starts the process again after it is
	// killed, and the setting that decides it; "" when the source has no say.
	Restart string `json:",omitempty"`
	// Stop is the command that stops what keeps the process running (its
	// service, job, container or managed app), so it stays stopped.
	Stop    string `json:",omitempty"`
	Details map[string]string
}
