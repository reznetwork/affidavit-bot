# Affidavit - Development Setup

## Prerequisites

- **Go** 1.21+
- **Node.js** 18+
- **Python** 3.11+ (for Mbots)
- **Docker** and **Docker Compose**

## Quick Start

### 1. Start Infrastructure

```bash
docker compose up -d
```

This starts PostgreSQL (5432), Redis (6379), MinIO (9000/9001), and Besu (8545).

### 2. Build Services

**Go services (ZK-Vault, Orchestrator):**
```bash
cd services/zk-vault && go build -o ../../bin/zk-vault . && cd ../..
cd services/orchestrator && go build -o ../../bin/orchestrator . && cd ../..
```

**Chain (Solidity):**
```bash
cd chain && npm install && npm run build
# Deploy (with Besu running): BESU_RPC=http://localhost:8545 npm run deploy
```

**API:**
```bash
cd services/api && npm install
```

**Legal Bot:**
```bash
cd services/legal-bot && npm install
```

**Frontend:**
```bash
cd frontend && npm install && npm run build
```

### 3. Run Services

In separate terminals:

```bash
# API (port 8080)
cd services/api && npm start

# ZK-Vault (port 8081)
./bin/zk-vault
# Or: cd services/zk-vault && go run .

# Orchestrator (optional - for Mbot fleet)
./bin/orchestrator

# Legal Bot (requires TELEGRAM_BOT_TOKEN)
cd services/legal-bot && TELEGRAM_BOT_TOKEN=xxx API_URL=http://localhost:8080 npm start

# Frontend dev server (port 5173)
cd frontend && npm run dev
```

## Environment Variables

| Service | Variable | Default |
|---------|----------|---------|
| API | `DATABASE_URL` | `postgres://affidavit:affidavit_dev@localhost:5432/affidavit` |
| API | `PORT` | 8080 |
| API | `ZK_VAULT_URL` | http://localhost:8081 |
| API | `S3_ENDPOINT` | http://localhost:9000 |
| ZK-Vault | `DATABASE_URL` | (same as API) |
| ZK-Vault | `S3_ENDPOINT` | http://localhost:9000 |
| ZK-Vault | `PORT` | 8081 |
| Legal Bot | `TELEGRAM_BOT_TOKEN` | required |
| Legal Bot | `API_URL` | http://localhost:8080 |
| Orchestrator | `API_URL` | http://localhost:8080 |
| Orchestrator | `REDIS_ADDR` | localhost:6379 |

## Service Ports

- **8080** - API
- **8081** - ZK-Vault
- **5173** - Frontend (Vite dev)
- **5432** - PostgreSQL
- **6379** - Redis
- **9000/9001** - MinIO
- **8545** - Besu (EVM)

## Architecture

See [docs/SYSTEMS-ARCHITECTURE.md](docs/SYSTEMS-ARCHITECTURE.md) and [IMPLEMENTATION_PLAN.md](IMPLEMENTATION_PLAN.md).
