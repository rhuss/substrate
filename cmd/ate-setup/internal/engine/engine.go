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

// Package engine selects the container engine CLI that ate-setup runs for
// local (kind) work.
package engine

import (
	"fmt"
	"os"
)

// EnvVar names the environment variable that selects the container engine.
const EnvVar = "ATE_CONTAINER_ENGINE"

// Name returns the container engine CLI to run: "docker" unless EnvVar is
// set to "podman". Any other non-empty value is an error, so a typo does not
// fall back to Docker silently.
func Name() (string, error) {
	switch v := os.Getenv(EnvVar); v {
	case "", "docker":
		return "docker", nil
	case "podman":
		return "podman", nil
	default:
		return "", fmt.Errorf("%s=%q is not supported; use docker or podman", EnvVar, v)
	}
}
