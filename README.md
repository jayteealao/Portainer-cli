# portctl

`portctl` is a Go-based CLI and TUI for exercising the entire Portainer HTTP surface: every `/api` endpoint, Docker and Kubernetes proxy routes, and WebSocket-enabled flows such as exec and log streaming. This repository currently ships the foundational scaffolding for that goal.

## Features implemented so far

- Profile-aware configuration stored at `~/.config/portctl/config.yaml` with overrides via flags or environment variables.
- API authentication via API key or JWT; `portctl login` exchanges username/password for a JWT and caches it in the active profile.
- Universal REST caller: `portctl api raw` hits any Portainer API path with headers, query parameters, and body sourced from inline data or files. Supports `--curl`/`--dry-run` to show an equivalent curl command.
- Docker and Kubernetes proxy helpers: `portctl docker <endpoint-id> <path>` and `portctl kube <endpoint-id> <path>` forward arbitrary methods, headers, and payloads to `/api/endpoints/{id}/docker/**` or `/api/endpoints/{id}/kubernetes/**`.
- First-class discovery commands: `portctl endpoint ls`, `portctl stack ls`, and `portctl container ls --endpoint <id>` to browse environments, stacks, and containers via Portainer APIs.
- Early TUI placeholder powered by Bubble Tea to prepare for richer interactive flows.

## Installation

With Go 1.22+ available and module downloads permitted:

```bash
GOPROXY=https://proxy.golang.org go install github.com/portctl/portctl/cmd/portctl@latest
```

If the Go proxy is blocked, clone the repository and run `go build ./cmd/portctl` once dependencies are reachable.

## Usage highlights

```bash
# configure a profile
portctl profile set --name default --base-url https://portainer.local:9443 --api-key $PORTAINER_API_KEY

# log in with credentials to obtain a JWT
portctl login -u admin -p changeme

# raw Portainer API call
portctl api raw --path /api/status --method GET -o json

# proxy to Docker
portctl docker 1 /containers/json --query all=1

# proxy to Kubernetes
portctl kube 1 /api/v1/namespaces/default/pods

# show equivalent curl without issuing the request
portctl api raw --path /api/stacks --method POST --data @payload.json --curl --dry-run
```

## Roadmap

- Generate typed Portainer CE/BE clients from the upstream OpenAPI specs under `internal/gen` and expose them via `pkg/portainer`.
- Add first-class commands for core Portainer objects (environments/endpoints, stacks, containers, users, registries, settings, etc.).
- Flesh out WebSocket helpers for exec and live logs.
- Expand the TUI into a fast, keyboard-first navigator.
- Integration tests with Portainer CE in testcontainers, plus CI with linting and release automation.

Contributions and feedback are welcome as the project matures.
