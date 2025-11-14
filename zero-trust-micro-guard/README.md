# Zero Trust Micro Guard

A comprehensive simulation of microservices security using Zero Trust architecture with OPA, Envoy, SPIRE, Kubernetes, Docker, and Go.

## Architecture Overview

This project simulates a 4-device security system:

### Device Roles

1. **Admin Device** - Control plane with SPIRE server and monitoring
2. **Microservice Device 1** - User service with Envoy proxy
3. **Microservice Device 2** - Order service with Envoy proxy
4. **Attacker Device** - Attack simulation and monitoring

## Technologies Used

- **Go** - Backend microservices
- **React + Tailwind CSS** - Frontend dashboards
- **SPIRE** - Service identity and attestation
- **Envoy** - Service mesh proxy with mTLS
- **OPA** - Policy-based authorization
- **Docker** - Containerization
- **Kubernetes** - Orchestration
- **WebSocket** - Real-time communication

## Project Structure

```
zero-trust-micro-guard/
├── admin-device/              # Admin control plane
│   ├── cmd/                   # Main application
│   ├── internal/              # Internal packages
│   └── Dockerfile
├── microservice-device-1/     # User service
│   ├── cmd/
│   ├── internal/
│   └── Dockerfile
├── microservice-device-2/     # Order service
│   ├── cmd/
│   ├── internal/
│   └── Dockerfile
├── attacker-device/           # Attack simulator
│   ├── cmd/
│   ├── internal/
│   └── Dockerfile
├── shared/                    # Shared configurations
│   ├── policies/              # OPA policies
│   ├── configs/               # Envoy configs
│   └── certs/                 # Certificates
├── frontend/                  # React dashboards
│   ├── defender-dashboard/    # Defender UI
│   └── attacker-dashboard/    # Attacker UI
├── k8s/                       # Kubernetes manifests
├── scripts/                   # Helper scripts
└── docker-compose.yml         # Multi-device orchestration
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+
- Node.js 18+
- kubectl (for Kubernetes deployment)

### Running with Docker Compose (Recommended)

```bash
# Start all services
docker-compose up --build

# Access dashboards
# Defender Dashboard: http://localhost:3000
# Attacker Dashboard: http://localhost:3001
```

### Running Individual Devices

#### Admin Device
```bash
cd admin-device
go run cmd/main.go
```

#### Microservice Device 1 (User Service)
```bash
cd microservice-device-1
go run cmd/main.go
```

#### Microservice Device 2 (Order Service)
```bash
cd microservice-device-2
go run cmd/main.go
```

#### Attacker Device
```bash
cd attacker-device
go run cmd/main.go
```

### Running Frontends

#### Defender Dashboard
```bash
cd frontend/defender-dashboard
npm install
npm start
```

#### Attacker Dashboard
```bash
cd frontend/attacker-dashboard
npm install
npm start
```

## Features

### Defender Dashboard
- Real-time traffic monitoring
- Anomaly detection alerts
- Service health status
- Policy enforcement logs
- mTLS connection status
- Request/response metrics

### Attacker Dashboard
- Attack type selection
- Attack execution controls
- Success/failure metrics
- Attack logs and responses
- Target service selection

### Security Features
- **SPIRE-based Identity**: Each service gets a unique SVID
- **mTLS**: All inter-service communication encrypted
- **OPA Policies**: Fine-grained authorization
- **Envoy Proxy**: Traffic management and security
- **Zero Trust**: Never trust, always verify

### Attack Simulations
1. **Unauthorized Access** - Attempts without valid credentials
2. **Token Manipulation** - Modified or expired tokens
3. **Service Impersonation** - Fake service identities
4. **Rate Limiting** - DDoS simulation
5. **Policy Violation** - Unauthorized operations

## Configuration

### Environment Variables

Each service can be configured via environment variables:

```bash
# Admin Device
ADMIN_PORT=8080
SPIRE_SERVER_ADDRESS=unix:///tmp/spire-server/api.sock

# User Service
USER_SERVICE_PORT=8081
SPIRE_AGENT_ADDRESS=unix:///tmp/spire-agent/api.sock

# Order Service
ORDER_SERVICE_PORT=8082
SPIRE_AGENT_ADDRESS=unix:///tmp/spire-agent/api.sock

# Attacker Device
ATTACKER_PORT=8083
```

## Kubernetes Deployment

```bash
# Apply all manifests
kubectl apply -f k8s/

# Check pod status
kubectl get pods -n zero-trust

# Access services
kubectl port-forward svc/admin-service 8080:8080 -n zero-trust
```

## Development

### Building Services

```bash
# Build all services
./scripts/build-all.sh

# Build specific service
cd admin-device && go build -o bin/admin cmd/main.go
```

### Running Tests

```bash
# Run all tests
./scripts/test-all.sh

# Test specific service
cd admin-device && go test ./...
```

## Security Architecture

### Zero Trust Principles

1. **Verify Explicitly** - Every request authenticated via SPIRE SVIDs
2. **Least Privilege** - OPA policies enforce minimal access
3. **Assume Breach** - All traffic encrypted, continuous monitoring

### Authentication Flow

```
Client → Envoy Proxy → SPIRE Agent → Service
         ↓
    OPA Policy Check
         ↓
    Allow/Deny
```

## Monitoring and Observability

- Real-time traffic visualization
- Anomaly detection using pattern analysis
- Service health checks
- Policy decision logs
- Attack attempt tracking

## Troubleshooting

### Common Issues

1. **SPIRE Connection Failed**
   - Ensure SPIRE server is running
   - Check socket permissions

2. **OPA Policy Denied**
   - Review policy definitions in `shared/policies/`
   - Check service identity claims

3. **Envoy Proxy Error**
   - Verify Envoy configuration
   - Check certificate validity

## Contributing

This is an educational project demonstrating zero-trust security concepts.

## License

MIT License

## Authors

Zero Trust Micro Guard Team
