package model

import "testing"

// A hexadecimal ID is cut to 12 characters, as runtimes show it; an ID that
// is a name (LXC, LXD, Incus, Apple's container) or a jail number stays whole.
func TestShortContainerID(t *testing.T) {
	for in, want := range map[string]string{
		"a1b2c3d4e5f6a1b2c3d4e5f6": "a1b2c3d4e5f6",
		"A1B2C3D4E5F6A1B2C3D4E5F6": "A1B2C3D4E5F6",
		"a1b2c3d4e5f6":             "a1b2c3d4e5f6",
		"a1b2":                     "a1b2",
		"":                         "",
		"witre2e-stopped":          "witre2e-stopped",
		"my-long-lxd-instance":     "my-long-lxd-instance",
		"12":                       "12",
	} {
		if got := ShortContainerID(in); got != want {
			t.Errorf("ShortContainerID(%q) = %q, want %q", in, got, want)
		}
	}
	if got := ContainerLogsCommand("container", "", "witre2e-stopped"); got != "container logs witre2e-stopped" {
		t.Errorf("Apple's container logs command = %q", got)
	}
}

// A restart policy says whether a killed container comes back, for the
// runtimes that report one; Kubernetes' kubelet restarts it, so it has no
// stop command that would last.
func TestContainerRestartAndStop(t *testing.T) {
	for _, tc := range []struct{ runtime, policy, want string }{
		{"docker", "no", "no (restart policy: no)"},
		{"podman", "", "no (restart policy: no)"},
		{"docker", "always", "yes (restart policy: always)"},
		{"docker", "on-failure:5", "yes, unless it exits with status 0 (restart policy: on-failure:5)"},
		{"k8s", "", "yes, by the kubelet, unless its pod's restartPolicy is Never"},
		{"lxc", "", ""},
	} {
		if got := ContainerRestart(tc.runtime, tc.policy); got != tc.want {
			t.Errorf("ContainerRestart(%q, %q) = %q, want %q", tc.runtime, tc.policy, got, tc.want)
		}
	}
	if got := ContainerStopCommand("docker", "web", ""); got != "docker stop web" {
		t.Errorf("docker stop = %q", got)
	}
	if got := ContainerStopCommand("k8s", "", "a1b2c3d4e5f6"); got != "" {
		t.Errorf("k8s stop = %q, want none", got)
	}
}
