# Run without Kubernetes

## Why

On Kubernetes each service writes its own `McpServer` and the gateway picks it up. Someone without
a cluster must still be able to run the gateway: one `docker run`, no CRD, no controller, no Lease.

## Goals

- `gw-mcp` alone serves `/mcp/<plugin>` from registrations read from a folder of YAML files.
- The files have the same shape as the `McpServer` CRD (`deployments/examples/mcpserver.yaml` works
  as is), so moving between the two modes is copying files.
- Same validation and status reasons as in the cluster.
- Kubernetes stays the default and keeps working unchanged.

Non-goals: services registering themselves over HTTP outside Kubernetes; writing status back to the
files; running `gw-controller` outside Kubernetes.

## Approaches

1. **Folder of YAML files (chosen).** The gateway reads the folder and reloads when a file
   changes. No state, fits docker-compose.
2. Registration route (`POST /registrations`). Services register at startup as in the cluster, but
   the catalog is lost on every gateway restart until each service registers again. Rejected for now.

## Design

- New `mcpserver.Repository` implementation in `internal/pkg/datastore/mcpserver/file`. The boost
  implementation set chooses it by config: `INTERNAL_PKG_DOMAIN_REPOSITORY_MCPSERVER_IMPLEMENTATION=file`
  (`kubernetes`, the `@Default`, otherwise). With `file`, no Kubernetes client is built.
- Options: `dir` (folder, default `/etc/mcp-gateway`) and `reload` (poll interval, default `5s`).
  Polling instead of fsnotify because bind mounts on Docker Desktop and ConfigMap symlinks do not
  deliver file events reliably.
- Reads `*.yaml`, `*.yml` and `*.json`, many documents per file (`---`); a document whose `kind` is
  not `McpServer` is skipped. Missing `metadata.namespace` is `default`.
- The repository validates what it loads with the same `validator.Service` and keeps the status in
  memory, so no controller is needed. `CreatedAt` is the file's modification time (age decides who
  keeps a duplicate plugin or query; ties by `namespace/name`).
- A read or parse error at start fails the start. On reload it is logged and the previous catalog is
  kept.
- The wire shape of `McpServer` moves to a shared package so the Kubernetes and file repositories
  decode the same struct.
- Docs: README "Run it" gets a Docker section; an example compose file in `deployments/docker`.
