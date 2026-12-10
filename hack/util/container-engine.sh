#!/usr/bin/env bash

# Copyright 2026 The Agent Substrate Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Sourced by the kind scripts. Sets container_engine to the engine that runs the
# kind nodes and the helper containers, from ATE_CONTAINER_ENGINE (docker or
# podman, default docker), and points kind at podman through its experimental
# provider switch. ate-setup reads the same variable.

container_engine="${ATE_CONTAINER_ENGINE:-docker}"
case "${container_engine}" in
  docker)
    ;;
  podman)
    export KIND_EXPERIMENTAL_PROVIDER=podman
    ;;
  *)
    echo "error: ATE_CONTAINER_ENGINE must be docker or podman (got '${container_engine}')" >&2
    exit 1
    ;;
esac
