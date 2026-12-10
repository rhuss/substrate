// Copyright 2026 The Agent Substrate Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package images

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDockerBuildArgs(t *testing.T) {
	got := dockerBuildArgs("linux/amd64", []string{"--cache-from", "type=gha"}, "repo/img:build-1", "meta.json", "ctx")
	want := []string{"buildx", "build", "--platform=linux/amd64", "--push", "--metadata-file", "meta.json", "--cache-from", "type=gha", "-t", "repo/img:build-1", "ctx"}
	if !slices.Equal(got, want) {
		t.Errorf("dockerBuildArgs() = %q, want %q", got, want)
	}
	got = dockerBuildArgs("linux/amd64", nil, "repo/img:build-1", "meta.json", "ctx")
	want = []string{"buildx", "build", "--platform=linux/amd64", "--push", "--metadata-file", "meta.json", "-t", "repo/img:build-1", "ctx"}
	if !slices.Equal(got, want) {
		t.Errorf("dockerBuildArgs() without flags = %q, want %q", got, want)
	}
}

// The digest comes from what buildx pushed, so a tag that names another push
// cannot stand in for it.
func TestPushedDigest(t *testing.T) {
	const digest = "sha256:bab239626dc054856e882a2ef022dfa845834113d213697e1dccd27dfbfac1a5"
	for _, tc := range []struct {
		name     string
		metadata string
		want     string
		wantErr  bool
	}{
		{
			name:     "multi-platform push",
			metadata: `{"buildx.build.ref":"ate-release/ate-release0/x","containerimage.digest":"` + digest + `","image.name":"localhost:5000/substrate/envoy-dataplane:v1"}`,
			want:     digest,
		},
		{name: "no digest", metadata: `{"buildx.build.ref":"ate-release/ate-release0/x"}`, wantErr: true},
		{name: "not JSON", metadata: ``, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pushedDigest([]byte(tc.metadata))
			if (err != nil) != tc.wantErr {
				t.Fatalf("pushedDigest() error = %v, want error %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("pushedDigest() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Podman has no buildx: it builds a manifest list and pushes it in a second
// command that writes the pushed digest to a file. Docker treats a loopback
// registry (the Kind registry) as plain HTTP by default and Podman does not, so
// only such a push skips TLS verification.
func TestPodmanBuildCommands(t *testing.T) {
	for _, tc := range []struct {
		name string
		tag  string
		push []string
	}{
		{
			name: "loopback registry",
			tag:  "localhost:5001/x:build-1",
			push: []string{"manifest", "push", "--tls-verify=false", "--digestfile", "/tmp/d", "localhost:5001/x:build-1", "docker://localhost:5001/x:build-1"},
		},
		{
			name: "loopback IP registry",
			tag:  "127.0.0.1:5001/x:build-1",
			push: []string{"manifest", "push", "--tls-verify=false", "--digestfile", "/tmp/d", "127.0.0.1:5001/x:build-1", "docker://127.0.0.1:5001/x:build-1"},
		},
		{
			name: "remote registry",
			tag:  "us-docker.pkg.dev/p/r/x:build-1",
			push: []string{"manifest", "push", "--digestfile", "/tmp/d", "us-docker.pkg.dev/p/r/x:build-1", "docker://us-docker.pkg.dev/p/r/x:build-1"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := podmanBuildCommands("linux/arm64", []string{"--no-cache"}, tc.tag, "/tmp/d", ".")
			want := [][]string{
				{"build", "--platform=linux/arm64", "--manifest", tc.tag, "--no-cache", "."},
				tc.push,
			}
			if !slices.EqualFunc(got, want, slices.Equal) {
				t.Errorf("podmanBuildCommands() = %q, want %q", got, want)
			}
		})
	}
}

func TestPodmanPushedDigest(t *testing.T) {
	const digest = "sha256:bab239626dc054856e882a2ef022dfa845834113d213697e1dccd27dfbfac1a5"
	for _, tc := range []struct {
		name    string
		file    string
		want    string
		wantErr bool
	}{
		{name: "digest with newline", file: digest + "\n", want: digest},
		{name: "empty", file: "", wantErr: true},
		{name: "not a digest", file: "latest\n", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := podmanPushedDigest([]byte(tc.file))
			if (err != nil) != tc.wantErr {
				t.Fatalf("podmanPushedDigest() error = %v, want error %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("podmanPushedDigest() = %q, want %q", got, tc.want)
			}
		})
	}
}

// ko builds for .ko.yaml's defaultPlatforms unless KO_DEFAULTPLATFORMS says
// otherwise, and a Dockerfile image installed beside the ko images has to
// cover the same platforms or it cannot run on some of their nodes.
func TestDockerfilePlatforms(t *testing.T) {
	const twoPlatforms = "defaultPlatforms:\n  - linux/amd64\n  - linux/arm64\n"
	for _, tc := range []struct {
		name         string
		koYAML       string // empty: no ko config
		koYAMLFile   string // where it is written, relative to the root; default .ko.yaml
		koConfigPath string
		koPlatforms  string
		want         string
	}{
		{name: "explicit platforms win", koYAML: twoPlatforms, koPlatforms: "linux/s390x", want: "linux/s390x"},
		{name: "ko config", koYAML: twoPlatforms, want: "linux/amd64,linux/arm64"},
		{name: "ko config without platforms", koYAML: "defaultBaseImage: example.com/base\n", want: "linux/amd64"},
		{name: "no ko config", want: "linux/amd64"},
		{name: "KO_CONFIG_PATH file", koYAML: twoPlatforms, koYAMLFile: "conf/ko.yaml", koConfigPath: "conf/ko.yaml", want: "linux/amd64,linux/arm64"},
		{name: "KO_CONFIG_PATH directory", koYAML: twoPlatforms, koYAMLFile: "conf/.ko.yaml", koConfigPath: "conf", want: "linux/amd64,linux/arm64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("KO_CONFIG_PATH", tc.koConfigPath)
			if tc.koYAML != "" {
				file := filepath.Join(root, cmp.Or(tc.koYAMLFile, ".ko.yaml"))
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(tc.koYAML), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := dockerfilePlatforms(root, tc.koPlatforms)
			if err != nil {
				t.Fatalf("dockerfilePlatforms() error = %v", err)
			}
			if got != tc.want {
				t.Errorf("dockerfilePlatforms() = %q, want %q", got, tc.want)
			}
		})
	}
}

// Podman enforces short-name resolution and cannot prompt without a TTY, so a
// base image such as "envoyproxy/envoy" fails to build there. Every Dockerfile
// ate-setup builds names its base images with a registry host.
func TestDockerfileBaseImagesAreFullyQualified(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..")
	for _, path := range []string{
		"cmd/dataplane/envoy/Dockerfile",
		"demos/claude-code-multiplex/workload/Dockerfile",
	} {
		raw, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		stages := map[string]bool{}
		for _, line := range strings.Split(string(raw), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || !strings.EqualFold(fields[0], "FROM") {
				continue
			}
			args := slices.DeleteFunc(fields[1:], func(f string) bool { return strings.HasPrefix(f, "--") })
			image := args[0]
			if len(args) >= 3 && strings.EqualFold(args[1], "AS") {
				stages[args[2]] = true
			}
			if stages[image] || image == "scratch" {
				continue
			}
			host, _, found := strings.Cut(image, "/")
			if !found || !(strings.ContainsAny(host, ".:") || host == "localhost") {
				t.Errorf("%s: FROM %s has no registry host; use e.g. docker.io/library/%s", path, image, image)
			}
		}
	}
}

// podman build --manifest adds to an existing manifest list, so rebuilding under
// a reused tag (publish --overwrite) would push the old image beside the new
// one. The list is removed first; "not found" from that removal is ignored.
func TestPublishDockerfileImagePodmanStartsFromEmptyManifest(t *testing.T) {
	const digest = "sha256:bab239626dc054856e882a2ef022dfa845834113d213697e1dccd27dfbfac1a5"
	bin := t.TempDir()
	calls := filepath.Join(t.TempDir(), "calls")
	script := `#!/bin/sh
echo "$*" >> ` + calls + `
case "$1 $2" in
  "manifest rm") exit 1 ;;
  "manifest push")
    while [ $# -gt 0 ]; do
      if [ "$1" = "--digestfile" ]; then echo "` + digest + `" > "$2"; fi
      shift
    done ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(bin, "podman"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("ATE_CONTAINER_ENGINE", "podman")

	ref, err := PublishDockerfileImage(t.Context(), t.TempDir(), "localhost:5001", "x", "v1", ".", "linux/arm64", nil)
	if err != nil {
		t.Fatalf("PublishDockerfileImage() error = %v", err)
	}
	if want := "localhost:5001/x@" + digest; ref != want {
		t.Errorf("PublishDockerfileImage() = %q, want %q", ref, want)
	}
	raw, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	var verbs []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		fields := strings.Fields(line)
		verbs = append(verbs, strings.Join(fields[:min(2, len(fields))], " "))
	}
	want := []string{"manifest rm", "build --platform=linux/arm64", "manifest push"}
	if !slices.Equal(verbs, want) {
		t.Errorf("podman calls = %q, want %q", verbs, want)
	}
}
