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

package engine

import (
	"strings"
	"testing"
)

func TestNameDefaultsToDocker(t *testing.T) {
	t.Setenv("ATE_CONTAINER_ENGINE", "")
	got, err := Name()
	if err != nil {
		t.Fatalf("Name() error = %v, want nil", err)
	}
	if got != "docker" {
		t.Errorf("Name() = %q, want %q", got, "docker")
	}
}

func TestNamePodman(t *testing.T) {
	t.Setenv("ATE_CONTAINER_ENGINE", "podman")
	got, err := Name()
	if err != nil {
		t.Fatalf("Name() error = %v, want nil", err)
	}
	if got != "podman" {
		t.Errorf("Name() = %q, want %q", got, "podman")
	}
}

func TestNameRejectsUnknown(t *testing.T) {
	t.Setenv("ATE_CONTAINER_ENGINE", "podmn")
	_, err := Name()
	if err == nil {
		t.Fatal("Name() error = nil, want an error for an unknown engine")
	}
	for _, want := range []string{"docker", "podman"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Name() error = %q, want it to name %q", err, want)
		}
	}
}
