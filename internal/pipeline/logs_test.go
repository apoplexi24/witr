package pipeline

import (
	"strings"
	"testing"

	"github.com/pranshuparmar/witr/pkg/model"
)

func TestContainerLogs(t *testing.T) {
	longID := "7c41e0b9a2d3f00dfeedbeefcafe0123456789abcdef0123456789abcdef0123"
	tests := []struct {
		name string
		c    *model.ContainerMatch
		p    model.Process
		want string
	}{
		{"docker by name", &model.ContainerMatch{Runtime: "docker", ID: longID, Name: "web-1"}, model.Process{}, "docker logs web-1"},
		{"podman by name", &model.ContainerMatch{Runtime: "podman", Name: "db"}, model.Process{}, "podman logs db"},
		{"nerdctl by name", &model.ContainerMatch{Runtime: "containerd", Name: "app"}, model.Process{}, "nerdctl logs app"},
		{"nerdctl, no details", nil, model.Process{ContainerRuntime: "nerdctl", ContainerID: longID}, "nerdctl logs 7c41e0b9a2d3"},
		{"apple container", &model.ContainerMatch{Runtime: "container", ID: "web", Name: "web"}, model.Process{}, "container logs web"},
		{"kubernetes by id", &model.ContainerMatch{Runtime: "k8s", ID: longID, Name: "api"}, model.Process{}, "crictl logs 7c41e0b9a2d3"},
		{"no details, process id", nil, model.Process{ContainerRuntime: "docker", ContainerID: longID}, "docker logs 7c41e0b9a2d3"},
		{"lxc has no one command", &model.ContainerMatch{Runtime: "lxc", Name: "box"}, model.Process{}, ""},
		{"nothing known", nil, model.Process{}, ""},
	}
	for _, tt := range tests {
		if got := containerLogs(tt.c, tt.p); got != tt.want {
			t.Errorf("%s: containerLogs = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// The runtime restarts only the container's main process: a process it
// started isn't, whatever the policy.
func TestContainerRestart(t *testing.T) {
	c := &model.ContainerMatch{Runtime: "docker", RestartPolicy: "always"}
	shim := model.Process{PID: 10}
	main := model.Process{PID: 11, ContainerID: "abc"}
	child := model.Process{PID: 12, ContainerID: "abc"}
	if got := containerRestart(c, []model.Process{shim, main}); got != "yes (restart policy: always)" {
		t.Errorf("main process: %q", got)
	}
	if got := containerRestart(c, []model.Process{shim, main, child}); !strings.Contains(got, "main process (pid 11)") {
		t.Errorf("child process: %q", got)
	}
	if got := containerRestart(nil, []model.Process{shim, main}); got != "" {
		t.Errorf("no details: %q, want none", got)
	}
}
