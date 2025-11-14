# Zero Trust Micro Guard Architecture

Zero Trust Micro Guard is a teaching and demonstration project that showcases how to secure a microservices landscape with zero-trust principles. The experience is split across four real or virtual devices to highlight the distributed nature of enforcement:

## Device Topology

| Device | Role | Components | Purpose |
|--------|------|------------|---------|
| Defender Admin Device | Operator Workstation | SPIRE server, policy management CLI, defender dashboard frontend, Kubernetes control (kubectl) | Issues workload identities, updates OPA policies, observes telemetry & alerts. |
| Defender Node A | Service node | Admin Gateway (Go service), Inventory Service (Go service), Envoy + OPA sidecars, SPIRE agent | Hosts external ingress gateway and catalog service for defenders. |
| Defender Node B | Service node | Orders Service (Go service), Telemetry Bus (Go service), Envoy + OPA sidecars, SPIRE agent | Runs internal business logic and streams telemetry to dashboard. |
| Attacker Device | Offensive workstation | Attack console frontend, red-team scripts, envoy test proxy (optional) | Simulates discovery, probing and exploit attempts against the defender mesh. |

## Workload Layout

All workload containers are orchestrated by Kubernetes. The base manifests live in `deploy/kubernetes/base` and can be combined with overlays like `deploy/kubernetes/overlays/dev` to produce an environment-specific deployment.

Each workload is packaged as a Docker container (refer to the `Dockerfile` in each service directory). Workloads use SPIFFE/SPIRE for workload identity:

- SPIRE server runs on the Defender Admin Device. The namespace `spiffe://zero-trust-micro-guard/ns/default/sa/<service>` is assigned per service account.
- SPIRE agents run on each defender node and issue per-pod X.509 SVIDs that Envoy sidecars consume for TLS upstream communication.

## Traffic Enforcement Flow

1. External users (and attackers) reach the system via the Admin Gateway's Envoy proxy.
2. Envoy performs mutual TLS using SPIRE-provisioned certificates to authenticate the caller workload identity.
3. Requests are authorized by the co-located OPA sidecar using policies from `policies/opa/`.
4. Authorized requests are forwarded to the target microservice over mTLS inside the mesh (Envoy-to-Envoy).
5. Telemetry events from Envoy (access logs) and application metrics flow into the Telemetry Bus service.
6. Defender Dashboard consumes telemetry over WebSocket to visualize traffic and anomalies. Policies can be updated in real time by the admin through the dashboard.

## Microservices

- **Admin Gateway (`services/admin-gateway`)** – Provides REST endpoints for the UI, aggregates inventory and orders data, and brokers policy updates to OPA bundles.
- **Inventory Service (`services/inventory-service`)** – Exposes read-only inventory catalog data.
- **Orders Service (`services/orders-service`)** – Mimics a stateful order management interface with simple authorization hooks.
- **Telemetry Bus (`services/telemetry-bus`)** – Centralizes audit logs, anomaly detections, and publishes them over WebSockets to the defender UI.
- **Attacker Console (`services/attacker-console`)** – Fixture service exposing endpoints that the red-team frontend uses to script attacks.

## Frontends

- **Defender Dashboard (`frontends/defender-dashboard`)** – React UI that displays traffic, anomaly alerts, and policy status. Connects to the telemetry bus and admin gateway APIs.
- **Attacker Console (`frontends/attacker-console`)** – React UI that stages reconnaissance and attack flows. Invokes the attacker console backend which drives scripted HTTP requests against the gateway.

## Policy & Control Plane

- **Envoy Config (`envoy/`)** – Base Envoy bootstrap templates, inline with SPIRE SDS settings. Use `templates/envoy-bootstrap.yaml.tpl` for generated configs.
- **OPA Policies (`policies/opa/`)** – Rego policies controlling API access, attack detection heuristics, and admin operations.
- **SPIRE (`spire/`)** – Contains SPIRE server and agent configuration. Device-specific instructions in `scripts/device-setup`. SPIRE issues SVIDs for each workload service account.

## Simulation Flow

1. Bring up Kubernetes cluster across the defender devices (multi-node or multi-VM cluster).
2. Install SPIRE server on the admin device. Launch SPIRE agents on the defender nodes and join them to the server.
3. Deploy the base workloads using `kustomize build deploy/kubernetes/overlays/dev | kubectl apply -f -` from the admin device.
4. Run the defender dashboard (Node/React app) and connect it to the telemetry bus.
5. On the attacker device, run the attack console frontend and start executing scenarios.
6. Observe how OPA policies and Envoy filters block unauthorized calls while telemetry identifies anomalies.

Detailed runbooks can be found in `docs/RUNBOOK_DEFENDER.md` and `docs/RUNBOOK_ATTACKER.md`.

