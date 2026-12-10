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

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// With ATE_CONTAINER_ENGINE=podman the Kind preflight asks podman, and its
// guidance names the command the user has to fix.
func TestCheckKindClusterAsksPodman(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "podman"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("ATE_CONTAINER_ENGINE", "podman")
	err := (&Config{}).CheckKindCluster(t.Context())
	if err == nil || !strings.Contains(err.Error(), "podman info") || !strings.Contains(err.Error(), "Podman") {
		t.Fatalf("CheckKindCluster() = %v, want Podman readiness guidance naming `podman info`", err)
	}
}

// A user who set ATE_CONTAINER_ENGINE only for the script sees the Docker error
// here, so it names the variable.
func TestCheckKindClusterDockerErrorNamesEngineVariable(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("ATE_CONTAINER_ENGINE", "")
	err := (&Config{}).CheckKindCluster(t.Context())
	if err == nil || !strings.Contains(err.Error(), "docker info") || !strings.Contains(err.Error(), "ATE_CONTAINER_ENGINE=podman") {
		t.Fatalf("CheckKindCluster() = %v, want Docker guidance that names ATE_CONTAINER_ENGINE=podman", err)
	}
}
