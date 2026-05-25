//go:build linux

package proc

import "testing"

func TestProcessState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields []string
		want   string
	}{
		{name: "running", fields: []string{"R", "1", "1", "0"}, want: "R"},
		{name: "sleeping", fields: []string{"S", "1", "1"}, want: "S"},
		{name: "zombie", fields: []string{"Z"}, want: "Z"},
		{name: "stopped", fields: []string{"T"}, want: "T"},
		// /proc/<pid>/stat sometimes emits trailing flag letters; only the
		// first character is the canonical state code.
		{name: "extra characters trimmed", fields: []string{"Sl", "1"}, want: "S"},
		{name: "empty fields", fields: nil, want: ""},
		{name: "blank state token", fields: []string{""}, want: ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := processState(tt.fields); got != tt.want {
				t.Errorf("processState(%v) = %q, want %q", tt.fields, got, tt.want)
			}
		})
	}
}

func TestExtractContainerID(t *testing.T) {
	t.Parallel()

	const longID = "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"

	tests := []struct {
		name        string
		cgroup      string
		dashPrefix  string
		slashPrefix string
		want        string
	}{
		{
			name:        "docker dash-prefix scope (typical systemd-managed docker)",
			cgroup:      "0::/system.slice/docker-" + longID + ".scope",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        longID,
		},
		{
			name:        "docker slash-prefix (cgroupv1 / older docker)",
			cgroup:      "12:devices:/docker/" + longID,
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        longID,
		},
		{
			name:        "podman libpod-prefix scope",
			cgroup:      "0::/user.slice/user-1000.slice/user@1000.service/app.slice/libpod-" + longID + ".scope",
			dashPrefix:  "libpod-",
			slashPrefix: "libpod/",
			want:        longID,
		},
		{
			name:        "slash-prefix path with extra ID chars uses first 64",
			cgroup:      "0::/docker/" + longID + "/extra",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        longID,
		},
		{
			name:        "slash-prefix path with too-short remainder returns empty",
			cgroup:      "0::/docker/shortid",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
		{
			name:        "no matching prefix",
			cgroup:      "0::/user.slice/user-1000.slice/session-2.scope",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
		{
			name:        "empty cgroup",
			cgroup:      "",
			dashPrefix:  "docker-",
			slashPrefix: "docker/",
			want:        "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := extractContainerID(tt.cgroup, tt.dashPrefix, tt.slashPrefix); got != tt.want {
				t.Errorf("extractContainerID(%q, %q, %q) = %q, want %q",
					tt.cgroup, tt.dashPrefix, tt.slashPrefix, got, tt.want)
			}
		})
	}
}

func TestExtractLXCContainerName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		cgroup string
		want   string
	}{
		{
			name:   "cgroupv2 simple container",
			cgroup: "0::/lxc.payload.mycontainer/init.scope",
			want:   "mycontainer",
		},
		{
			name:   "cgroupv2 container no subpath",
			cgroup: "0::/lxc.payload.mycontainer",
			want:   "mycontainer",
		},
		{
			name:   "cgroupv2 with retry suffix",
			cgroup: "0::/lxc.payload.mycontainer-0/init.scope",
			want:   "mycontainer",
		},
		{
			name:   "cgroupv2 with retry suffix -1",
			cgroup: "0::/lxc.payload.mycontainer-1/init.scope",
			want:   "mycontainer",
		},
		{
			name:   "cgroupv2 with project prefix",
			cgroup: "0::/lxc.payload.myproj_mycontainer/init.scope",
			want:   "myproj_mycontainer",
		},
		{
			name:   "cgroupv1 payload",
			cgroup: "8:devices:/lxc.payload/mycontainer",
			want:   "mycontainer",
		},
		{
			name:   "no lxc in cgroup",
			cgroup: "0::/system.slice/docker-abc123.scope",
			want:   "",
		},
		{
			name:   "empty cgroup",
			cgroup: "",
			want:   "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := extractLXCContainerName(tt.cgroup); got != tt.want {
				t.Errorf("extractLXCContainerName(%q) = %q, want %q", tt.cgroup, got, tt.want)
			}
		})
	}
}

func TestStripLXCRetrySuffix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, in, want string
	}{
		{"no suffix", "mycontainer", "mycontainer"},
		{"suffix -0", "mycontainer-0", "mycontainer"},
		{"suffix -1", "mycontainer-1", "mycontainer"},
		{"suffix -42", "mycontainer-42", "mycontainer"},
		{"hyphenated name no suffix", "my-container", "my-container"},
		{"hyphenated name with suffix", "my-container-0", "my-container"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := stripLXCRetrySuffix(tt.in); got != tt.want {
				t.Errorf("stripLXCRetrySuffix(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
