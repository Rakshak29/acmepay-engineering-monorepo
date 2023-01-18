# AcmePay Financial — Core Engineering Monorepo

AcmePay Financial is a high-availability digital payment processing and clearing platform. This repository contains the unified microservices, infrastructure manifests, gateway proxies, and audit services powering AcmePay's global payments network.

---

## Architecture Overview

The system is structured as a distributed microservice monorepo across twelve domain services:

```
acmepay/
├── services/
│   ├── payment/         # Credit card intent routing, retries, and state transitions
│   ├── fraud/           # Real-time risk evaluation, velocity limits, and ML rules
│   ├── auth/            # OAuth2 token issuance, JWT verification, and KMS key vault
│   ├── ledger/          # Double-entry balance journals and audit verification
│   ├── notification/    # Event-driven webhooks, SMS gateway, and email alerts
│   ├── user/            # Merchant profile management and KYC verification
│   ├── reporting/       # Daily settlement summaries and CSV audit exporters
│   ├── settlement/      # Automated ACH clearing batches and bank reconciliation
│   ├── api-gateway/     # Ingress proxy, rate limiting, and OpenAPI specifications
│   └── compliance/      # PCI-DSS data sanitization and log retention policies
├── deployments/         # Helm charts, Kubernetes manifests, and CI/CD workflows
└── monitoring/          # Prometheus alert rules, Grafana dashboards, and PagerDuty routing
```

---

## Core Services

### Payment & Clearing Core
- **Payment Service (`services/payment/`)**: Processes payment intent lifecycle, card tokenization routing, and exponential backoff retry state machines.
- **Settlement Service (`services/settlement/`)**: Handles ACH clearing, payout batching, and daily bank reconciliation.
- **Ledger Service (`services/ledger/`)**: Maintains immutable double-entry journal balance books and audit trails.

### Security & Risk
- **Fraud Service (`services/fraud/`)**: Real-time risk scoring, transaction velocity limiters, and blacklist filters.
- **Auth Service (`services/auth/`)**: JWT issuer, OAuth token rotation, KMS key vault wrapper, and RBAC authorization middleware.
- **Compliance Service (`services/compliance/`)**: PCI-DSS cardholder data sanitizers and automated data retention scrubbing.

### Platform Infrastructure
- **API Gateway (`services/api-gateway/`)**: Rate limiting middleware, ingress proxies, and CORS validation plugins.
- **Deployment Infrastructure (`deployments/`)**: Kubernetes canary rollouts, Helm value configs, and automated GitHub Actions deployment pipelines.
- **Monitoring & Observability (`monitoring/`)**: Prometheus latency alerts, Grafana dashboard configs, and PagerDuty alert routing.

---

## Build & Test Instructions

### Go Services
```bash
# Test all Go services
go test ./services/...
```

### Python Services
```bash
# Run pytest on Python microservices
pytest services/fraud/ services/reporting/
```
