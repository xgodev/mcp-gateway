# mcp-gateway

One MCP endpoint in front of many services. On Kubernetes each service registers itself with a
custom resource (`McpServer`); without Kubernetes the same registrations are files in a folder. The
gateway reads those registrations and routes every MCP call to the service that owns it. It answers
no query itself: it only knows who answers.

Built with [boost](https://github.com/xgodev/boost).

## Why

An AI assistant (Claude, or any MCP client) that needs data from dozens of services runs into three
problems:

1. **Too many endpoints.** One MCP server per service means one entry per service in every client
   config, and a new service means touching every client.
2. **Too many tools.** Hundreds of queries exposed as hundreds of MCP tools fill the model's
   context before it does anything. The gateway shows a REST service as two tools
   (`list_queries` and `run_query`): the model asks for the catalog of one domain only when it
   needs it.
3. **A central registry nobody maintains.** If someone has to register each query by hand, the
   registry drifts from the code. Here the service writes its own registration when it starts,
   from its own code, so it is always the deployed version.

It also plugs in APIs that already exist: a registration can map each query to any route, method
and field names, with no adapter service in between.

## How it works

```mermaid
flowchart LR
    client["MCP client<br/>(Claude)"]

    subgraph gateway["mcp-gateway"]
        mcp["gw-mcp<br/>serves /&lt;plugin&gt;"]
        ctrl["gw-controller<br/>validates, writes status<br/>(1 leader)"]
    end

    subgraph k8s["Kubernetes API"]
        crd[("McpServer<br/>registrations")]
        lease[("Lease")]
    end

    subgraph services["Services"]
        rest["REST service<br/>type: rest"]
        api["Existing REST API<br/>type: rest + routes"]
        mcpsvc["MCP service<br/>type: mcp"]
    end

    client -- "MCP (streamable HTTP)" --> mcp
    rest -- "writes own McpServer<br/>at startup" --> crd
    mcpsvc -- "writes own McpServer<br/>at startup" --> crd
    ctrl -- "list + watch,<br/>patch status" --> crd
    ctrl -- "leader election" --> lease
    mcp -- "list + watch<br/>(read only)" --> crd
    mcp -- "run_query → REST" --> rest
    mcp -- "run_query → REST" --> api
    mcp -- "reverse proxy (SSE)" --> mcpsvc
```

### Components

| Component | What it does |
|---|---|
| `McpServer` (CRD) | The registration, one per service: `plugin` (several `type: rest` services may share one, and their queries add up), `url`, `type` and, for `type: rest`, the query catalog. Kubernetes validates its shape when it is written, so a malformed catalog never gets in. |
| `gw-controller` | Watches every `McpServer`, checks the rules Kubernetes cannot (plugin conflict or duplicate query across services, URL, catalog, routes) and writes the `Ready` condition. One active replica, chosen by a `Lease`. It never talks to the client. |
| `gw-mcp` | Serves the client at `/<plugin>`. Reads the registrations straight from Kubernetes (list + watch, read only) and uses only the ones the controller marked `Ready` for their current generation. Scales horizontally. |
| Services | Your code. A service that only speaks REST registers `type: rest` with its queries; a service that already speaks MCP registers `type: mcp` with its endpoint. |

`gw-mcp` never calls `gw-controller`: if the controller is down, `gw-mcp` keeps serving the last
valid catalog. And the gateway never calls a service to learn what it answers, so a stopped service
does not break the catalog.

### Registration lifecycle

```mermaid
sequenceDiagram
    participant S as Service
    participant K as Kubernetes API
    participant C as gw-controller
    participant G as gw-mcp

    S->>K: create/update McpServer (at startup)
    K-->>C: watch event
    C->>C: validate against all registrations
    C->>K: patch status Ready=True/False (reason)
    K-->>G: watch event
    G->>G: catalog in memory (only Ready, current generation)
```

A new or changed registration is served as soon as it is `Ready`; a deleted one leaves at once.
The registrations live in Kubernetes, so the gateway restarts without losing anything. The
controller also reconciles on startup and every 5 minutes.

### A query, end to end

```mermaid
sequenceDiagram
    participant A as MCP client
    participant G as gw-mcp
    participant S as Service (type rest)

    A->>G: initialize, tools/list on /shop
    G-->>A: "orders: Customer orders and the status of each one"
    A->>G: list_queries(domain: "orders") on /shop
    G-->>A: queries of the domain, with question and params
    A->>G: run_query(order_status, {customer: "7", order: "42"})
    G->>G: find owner, check params
    G->>S: GET /v1/customers/7/orders/42
    S-->>G: 200 + body
    G-->>A: body as it came
```

## MCP tools

Each client points at its plugin's path (e.g. `/shop`) and sees only that plugin; `/mcp/<plugin>` still answers. `health` is the health check, not a plugin. What it
sees depends on the registration's `type`:

- `type: mcp`: `gw-mcp` proxies the request (headers, body and SSE stream, `Mcp-Session-Id`
  included) to the registration's `url`. The tools are the service's own.
- `type: rest` (default): `gw-mcp` serves two tools:

| Tool | What it does |
|---|---|
| `list_queries(domain)` | The catalog of a domain: each query's name, the question it answers and its params. `domain` is required. |
| `run_query(name, params)` | Finds the service that owns the query and forwards the params over REST. Returns the service's response as it came. |

On connecting, the client already gets everything the plugin has: each `domain` with its
`description`, in the server instructions and in the description of `list_queries` (clients
differ in which one they show the model). So the model knows which domain a question belongs to before
calling anything. Some clients cut these texts at 2 KB: keep the descriptions of a plugin under that
in total.

- Plugin with no `Ready` registration: 404.
- Query the plugin does not have: `NotFound` ("call list_queries"). Missing required param, or a
  param the query does not take: `BadRequest`, without calling the service.

## The registration: `McpServer`

```yaml
apiVersion: gateway.xgodev.io/v1alpha1
kind: McpServer
metadata:
  name: srv-sales
  namespace: shop
spec:
  plugin: shop
  domain: price
  description: Current price of each product.
  url: http://srv-sales.shop.svc.cluster.local:8080
  type: rest
  queries:
    - name: current_price
      question: What is the current price of a product?
      params:
        - {name: product, type: string, required: true}
```

Services of the same `plugin` answer together at `/<plugin>`, each with its `domain`. The gateway writes
its verdict in the `status` (see [Status reasons](#status-reasons)); the registration never carries it.

A service that already speaks MCP needs only `plugin`, `url` (its MCP endpoint) and `type: mcp`.
More in [deployments/examples](deployments/examples/mcpserver.yaml).

### REST contract and route mapping

By default `gw-mcp` calls `POST <url>/queries/<name>` with the params as JSON (`{}` when none). To
plug an API that already exists, each query states its route and each param where it goes:

| Where | Field | Default | What it does |
|---|---|---|---|
| query | `method` | `POST` | `GET`, `POST`, `PUT`, `PATCH` or `DELETE`; `GET` and `DELETE` send no body |
| query | `path` | `/queries/<name>` | route appended to `url`; `{x}` is replaced by param `x` (escaped) |
| param | `in` | `body` | `path`, `query`, `body` or `header` |
| param | `as` | the `name` | field name in the API |

An optional param that was not given goes nowhere. Values in path, query string or header go as
text; in the body they keep their type. A 2xx body is returned as it came; 404 becomes `NotFound`,
400/422 become `BadRequest` (with the response text), anything else is an internal error.

### Status reasons

| reason | When |
|---|---|
| `Registered` | Valid; `gw-mcp` serves it. |
| `InvalidURL` | `url` is not http(s) with a host. |
| `InvalidCatalog` | No plugin, `type` not `mcp` or `rest`, `type: mcp` with queries, or `type: rest` with no `domain`, `description` or queries, or with an empty or repeated query or param name. |
| `InvalidRoute` | Unknown `method`, `path` not starting with `/` or with a loose brace, `{x}` without an `in: path` param `x`, an `in: path` param missing from `path` or not required, a body param with `GET`/`DELETE`, unknown `in`, or two params in the same place with the same `as`. |
| `DuplicatePlugin` | An older valid registration already has this plugin and one of the two is `type: mcp`. `type: rest` registrations share a plugin. |
| `DuplicateQuery` | An older valid registration already has a query with this name. |

Ties in age are broken by `namespace/name`. An invalid registration takes no name from anyone.
`kubectl get mcpservers -A` shows plugin, type, Ready and reason for all of them.

## Run it

Each `vX.Y.Z` tag publishes `ghcr.io/xgodev/mcp-gateway:vX.Y.Z` (public), with both apps in `/app`;
the default command starts `gw-mcp`.

```bash
kubectl apply -f deployments/crd/mcpserver.yaml -f deployments/rbac/rbac.yaml -f deployments/deploy/gateway.yaml
```

Set the version in `deployments/deploy/gateway.yaml`. Or with Helm (each `vX.Y.Z` tag also publishes
the chart `X.Y.Z`, image `vX.Y.Z`):

```bash
helm install mcp-gateway oci://ghcr.io/xgodev/charts/mcp-gateway --version <X.Y.Z> -n mcp-gateway --create-namespace
```

The chart ([charts/mcp-gateway](charts/mcp-gateway/values.yaml)) installs the CRD (from `crds/`), RBAC,
`gw-controller` and `gw-mcp` with its Service and an optional Ingress. With `source=file` it installs
only `gw-mcp`, reading the `McpServer` documents of `registrations` from a ConfigMap:

```bash
helm install mcp-gateway oci://ghcr.io/xgodev/charts/mcp-gateway --version <X.Y.Z> \
  --set source=file --set-file 'registrations.shop\.yaml=deployments/examples/mcpserver.yaml'
```
 Each service's
ServiceAccount needs the `mcpserver-writer` ClusterRole to write its own registration.

| Config | Default |
|---|---|
| Kubernetes client | `BOOST_FACTORY_K8S_TYPE=INCLUSTER` in the cluster (boost's default reads `~/.kube/config`) |
| More than one `gw-mcp` replica | `BOOST_FACTORY_MCP_SERVER_STATELESS=true` |
| REST client to the services | `boost.factory.resty.clients.queryForwarder.*` |
| Controller resync | `...reconciler.local.resync` = `5m` |
| Lease | `boost.factory.k8s.leaderelection.{namespace,name,leaseDuration,renewDeadline,retryPeriod}` (empty = the pod's namespace and `boost.applicationName`; 15s, 10s, 2s). Set `BOOST_APPLICATION__NAME=gw-controller`: the default `boost_application` is not a valid Lease name |

### Without Kubernetes (Docker)

`gw-mcp` alone reads the registrations from a folder: one or more `*.yaml`, `*.yml` or `*.json`
files with `McpServer` documents in the same shape as the CRD (separated by `---`; other kinds are
skipped, no `namespace` is `default`). It validates them with the same rules and reasons as the
controller and keeps the status in memory, so there is no CRD, no `gw-controller` and no Lease.

```bash
docker run -p 8080:8080 \
  -e INTERNAL_PKG_DOMAIN_REPOSITORY_MCPSERVER_IMPLEMENTATION=file \
  -v "$PWD/registrations:/etc/mcp-gateway:ro" \
  ghcr.io/xgodev/mcp-gateway:v0.4.0
```

Or `docker compose -f deployments/docker/compose.yaml up`, which serves
[deployments/examples](deployments/examples/mcpserver.yaml).

| Config | Default |
|---|---|
| Registrations source | `INTERNAL_PKG_DOMAIN_REPOSITORY_MCPSERVER_IMPLEMENTATION` = `kubernetes`; `file` reads the folder |
| Folder | `INTERNAL_PKG_DATASTORE_MCPSERVER_FILE_DIR` = `/etc/mcp-gateway` |
| Reload check | `INTERNAL_PKG_DATASTORE_MCPSERVER_FILE_RELOAD` = `5s` |

A file added, removed or written is served on the next check. A malformed file fails the start; on
a later check it is logged and the previous catalog stays. The file's modification time is the
registration's age (the older one keeps a disputed plugin or query).

## Develop

`go generate ./...` writes `gen/` and `cmd/` from the annotations (boost builder). Then:

```bash
go test ./...
```

Layout: `internal/app/gw-controller` (the `@Job` that reconciles) and `internal/app/gw-mcp` (the
MCP tools and the `/<plugin>` router); domain contracts in `internal/pkg/domain`, the Kubernetes
and file datastores in `internal/pkg/datastore`, the REST forwarder in `internal/pkg/client`.

Tool names, CRD fields, status reasons and REST routes are in English. Code that is not gateway
logic (Kubernetes client, informer, leader election, MCP transport) belongs in boost.

## License

[MIT](LICENSE)
