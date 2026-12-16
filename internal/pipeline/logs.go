package pipeline

import (
	"fmt"
	"strings"

	"github.com/pranshuparmar/witr/pkg/model"
)

// containerLogs is the runtime's command for the container's logs. Without the
// runtime's details (the TUI's ancestry pane skips them), it names the
// container by the ID read from the process.
func containerLogs(c *model.ContainerMatch, p model.Process) string {
	if c != nil {
		return model.ContainerLogsCommand(c.Runtime, c.Name, c.ID)
	}
	return model.ContainerLogsCommand(p.ContainerRuntime, "", p.ContainerID)
}

// containerStop is the runtime's command that stops the container, named as
// containerLogs names it.
func containerStop(c *model.ContainerMatch, p model.Process) string {
	if c != nil {
		return model.ContainerStopCommand(c.Runtime, c.Name, c.ID)
	}
	return model.ContainerStopCommand(p.ContainerRuntime, "", p.ContainerID)
}

// containerRestart says whether the runtime starts the target (the last in
// ancestry) again after a kill. The runtime watches only the container's main
// process, the first of the chain in the container; "" without the runtime's
// details, which hold the restart policy.
func containerRestart(c *model.ContainerMatch, ancestry []model.Process) string {
	if c == nil || len(ancestry) == 0 {
		return ""
	}
	answer := model.ContainerRestart(c.Runtime, c.RestartPolicy)
	target := ancestry[len(ancestry)-1]
	for _, p := range ancestry {
		if p.ContainerID != target.ContainerID {
			continue
		}
		if p.PID != target.PID && strings.HasPrefix(answer, "yes") {
			return fmt.Sprintf("not by the runtime, which restarts the container only when its main process (pid %d) exits", p.PID)
		}
		break
	}
	return answer
}
