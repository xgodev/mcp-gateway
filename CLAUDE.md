# mcp-gateway

One MCP endpoint in front of many services. It answers no query: it only knows which service does.
README explains the components.

## Contract in English

Tool names, CRD fields, status `reason` and REST routes are in English. Changing the CRD
(`deployments/crd/mcpserver.yaml`) changes the contract for every service that writes `McpServer`.

## Generic goes to boost

Code that is not gateway logic (Kubernetes client/CRD, informer, leader election, MCP transport) is
implemented in `github.com/xgodev/boost`; the gateway only uses it.

## No company specifics

This repo is public and neutral: no company names, hosts, registries, clusters or people. Deployment
for a specific environment lives in that environment's own repo.
