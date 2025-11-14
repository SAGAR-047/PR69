# Zero Trust Micro Guard

Zero Trust Micro Guard is a hands-on simulation that demonstrates how a zero-trust architecture can secure a microservices-based system. The simulation relies on four physical or virtual devices:

1. **Defender Admin Device** – Controls policy updates, observes telemetry, and manages microservice certificates via SPIRE.
2. **Defender Node A** – Hosts the admin gateway (Envoy + OPA sidecar) and inventory microservice.
3. **Defender Node B** – Hosts the orders microservice and telemetry streaming bus.
4. **Attacker Device** – Attempts reconnaissance and attack scenarios against the defender system.

The system combines **SPIRE** (for workload identity), **Envoy** (as a service mesh proxy), and **OPA** (for policy enforcement) to create a zero-trust enforcement perimeter. The stack is orchestrated with **Kubernetes**, with container images captured via **Docker** build specifications and a reference topology that can be distributed across the four devices above.

## Repository Layout

```
zero-trust-micro-guard/
├── README.md
├── config/
├── deploy/
├── docs/
├── envoy/
├── frontends/
├── policies/
├── scripts/
├── services/
├── spire/
└── templates/
```

Each top-level directory is documented in more detail in [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Getting Started

1. Follow the per-device bootstrap scripts under `scripts/device-setup/`.
2. Use the Kubernetes manifests under `deploy/kubernetes/overlays/dev` for a local simulation (e.g., `kind` or `k3d`).
3. Build and run the Go microservices and frontends as described in their respective directories.

Refer to the documentation within `docs/` for detailed guides on running the simulation, observing the system, and conducting attack scenarios.

