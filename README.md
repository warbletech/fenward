# Fenward

<p align="center">
  <img src="brand/fenward-icon.svg" alt="Fenward logo: a heron standing in fen water" width="120" />
</p>

[![ci](https://github.com/warbletech/fenward/actions/workflows/ci.yml/badge.svg)](https://github.com/warbletech/fenward/actions/workflows/ci.yml)

**Kubernetes MCP server** for AI agents — live namespaces, pods, logs, events, HPA metrics, gated writes.

> **Formerly Heron Ops** (and before that SteadyHelm). The project was renamed to Fenward on 4 December 2026 to avoid a conflict with the Apache Heron name. The repository moved from `warbletech/heron-ops` to `warbletech/fenward`; GitHub redirects the old URLs, but the Go module path, binary, metric prefix and environment variable changed (see [Renamed from Heron Ops](#renamed-from-heron-ops)). Community home: **[warbleoss.org](https://warbleoss.org)**.

Pairs with **[Thornward](https://github.com/warbletech/thornward)** (manifest and Helm scanning, formerly ShrikeOps) and **Starling Lite** / Starling EX Community Edition.

## Features

- **Structured cluster context for LLMs** — resources as clean text models can reason over
- **Read-only & read-write modes** — write tools only when `--mode=readwrite`
- **RBAC gates** — kubeconfig or scoped ServiceAccount
- **stdio + HTTP transports** — Claude Desktop / Cursor via stdio, or HTTP sidecar
- **Metrics-server aware** — live CPU/memory (degrades if metrics-server absent)
- **Prometheus metrics** — tool calls, JSON-RPC and Kubernetes API latency on `/metrics`, plus a Grafana dashboard

## Safety for agents

Prefer `--mode=readonly` when an agent or LLM client can call this server.

Mode is set with the `--mode` flag (`readonly` or `readwrite`). The default is `readonly`. There is no environment variable for mode; any value other than `readwrite` is treated as `readonly`.

**`readonly`** exposes the read tools: `list_namespaces`, `list_pods`, `get_pod`, `get_pod_logs`, `list_nodes`, `list_events`, `list_deployments`, `list_hpas`, `list_pod_metrics`, `list_node_metrics`, `list_services`, `get_configmap`, and `cluster_summary`. The write tools `scale_deployment` and `delete_pod` are omitted from the tool list, and a call to either is refused with an error asking you to restart with `--mode=readwrite`.

**`readwrite`** adds those two write tools: `scale_deployment` changes a Deployment's replica count, and `delete_pod` deletes a pod (which triggers a restart). Enable this only in a tightly scoped setup — namespaced RBAC, short-lived credentials, and human approval.

Mode is an MCP tool gate, not a substitute for Kubernetes RBAC. The server uses `--kubeconfig`, or the `KUBECONFIG` environment variable, or `~/.kube/config`, or the in-cluster ServiceAccount. Give that identity least privilege. A read-only Role or ClusterRole limited to `get`, `list`, and `watch` is enough for the read tools.

See [SECURITY.md](SECURITY.md) for how to report vulnerabilities.

## Install

```bash
go install github.com/warbletech/fenward@latest
# or from army:
git clone --recurse-submodules https://github.com/warbletech/warble-army.git
cd warble-army && make fenward
./bin/fenward --mode=readonly --transport=stdio
```

The container image also keeps a `heron-ops` symlink to the `fenward` binary for one release after the rename. The old `steadyhelm` alias has been removed.

## MCP client

```json
{
  "mcpServers": {
    "fenward": {
      "command": "fenward",
      "args": ["--mode=readonly", "--transport=stdio"]
    }
  }
}
```

## Metrics

With `--transport=http`, Prometheus metrics are served on `GET /metrics` next to `/mcp`.
In stdio mode they are off unless you set `--metrics-addr=127.0.0.1:9090` (or `FENWARD_METRICS_ADDR`).
See [docs/metrics.md](docs/metrics.md) for every metric, its labels and example PromQL, and
[deploy/grafana](deploy/grafana/) for the Grafana dashboard.

## Try the flock

Public Starling Lite (includes Fenward tools):  
https://mcp.warbleoss.org

## Development

```bash
go test -race ./...   # unit tests use client-go's fake clientset; no cluster needed
go vet ./...
go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1
```

CI (`.github/workflows/ci.yml`) runs gofmt, `go mod tidy`, build, vet and tests on every push and PR.
It fails if total statement coverage drops below 80% and uploads `coverage.out` as the `coverage` artifact.
Pushing a `v*` tag runs `.github/workflows/release.yml`, which tests, builds binaries for Linux, macOS and
Windows (amd64/arm64), and publishes a GitHub release with `checksums.txt`.

## Renamed from Heron Ops

| What | Before | After |
|---|---|---|
| Repository | `warbletech/heron-ops` | `warbletech/fenward` (old URLs redirect) |
| Go module | `github.com/warbletech/heron-ops` | `github.com/warbletech/fenward` |
| Binary / CLI | `heron-ops` (alias `steadyhelm`) | `fenward` (image keeps a `heron-ops` symlink for one release) |
| MCP server name | `heron-ops` | `fenward` |
| Prometheus metrics | `heron_ops_*` | `fenward_*` (update dashboards and alerts) |
| Environment variable | `HERON_OPS_METRICS_ADDR` | `FENWARD_METRICS_ADDR` |
| Grafana dashboard | `deploy/grafana/heron-ops-dashboard.json` | `deploy/grafana/fenward-dashboard.json` |

MCP tool names (`list_pods`, `cluster_summary`, …), flags and the HTTP `/mcp` endpoint are unchanged.

## Foundation

A CNCF Sandbox application was first submitted on 4 December 2026 under the old names Heron Ops and ShrikeOps (https://github.com/cncf/sandbox/issues/561). After the rename it was refiled as **Fenward and Thornward**: https://github.com/cncf/sandbox/issues/564. Fenward and Thornward are not CNCF projects, and nothing has been donated or accepted.

This is **not** a CNCF project. The TOC has not voted to accept it, and no Contribution Agreement has been signed. Do not describe it as donated, contributed, or hosted by the CNCF.

## License

Apache 2.0 — see [LICENSE](LICENSE).

Built by [Warblecloud, LLC](https://warblecloud.com) · Community: [warbleoss.org](https://warbleoss.org)
