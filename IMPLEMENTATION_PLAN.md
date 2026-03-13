# Immutable Chat Registry - Implementation Plan

## Overview

A phased implementation plan to build the Affidavit Immutable Chat Registry from the current documentation-only state into the full four-layer architecture (Ingestion, Transformation, Integrity, Persistence) plus Management and Verification, following the whitepaper and Systems Architecture Blueprint.

## Current State

- **Repo**: Documentation only. `README.md` and `DESIGN.md` describe Affidavit at a high level.
- **Gap**: The detailed Systems Architecture Blueprint (Mbot Orchestrator, PMAS, ZK-Vault, smart contract schema, data lifecycle) is not yet reflected in the repo or in a single source-of-truth doc.

---

## Target Architecture

```mermaid
flowchart TB
  subgraph ingestion [Ingestion Layer]
    LegalBot[Legal Sentinel Bot]
    MbotOrch[Mbot Army Orchestrator]
    Mbots[MTProto Mbots]
    MbotOrch --> Mbots
  end
  subgraph transform [Transformation Layer]
    ZKVault[ZK-Vault]
  end
  subgraph integrity [Integrity Layer]
    Besu[Hyperledger Besu]
    AnchorContract["TenantID ChatID MerkleRoot Timestamp"]
    Besu --> AnchorContract
  end
  subgraph persistence [Persistence Layer]
    PG[(PostgreSQL)]
    S3[S3 or MinIO]
  end
  subgraph management [Management Layer]
    PMAS[Proxy Monitoring and Accounting]
    Billing[Billing and Health]
  end
  ingestion --> transform
  transform --> persistence
  transform --> integrity
  management --> ingestion
  management --> persistence
```

**Data flow:** Message captured → Hashed → Encrypted (tenant key) → Stored (DB + blob) → Periodic Merkle root → Anchored on chain. Verification via Public Portal/API; Death Row: grace → suspend → prune blobs; hashes and Verification API remain 10 years.

---

## Decided Clarifications

| Topic | Decision |
|-------|----------|
| **Key provisioning** | Master Key created client-side when tenant registers a chat, before bot is added. Server receives only encryption context; never persists Master Key. |
| **Tenant auth** | API keys for programmatic access; simple login (email/password or magic link) for dashboard. |
| **Verification log format** | Support both Telegram JSON export and canonical schema (message_id, chat_id, timestamp, content_hash). Portal converts when needed. |
| **Tenant model** | Organization/workspace: one tenant per org; users belong to tenant. |
| **Key recovery** | No recovery. Lost key = unrecoverable blobs. Must be explicit in onboarding. |
| **Workspace roles** | Owner, Admin, Member, Auditor. |
| **Dashboard scope (MVP)** | Setup and operations: chat registration, key provisioning, bot onboarding, API keys, chat status, anchor status, retention state, verification history. |

---

## Technology Stack (Pinned)

| Component | Choice |
|-----------|--------|
| **Orchestrator** | Go |
| **Mbots** | Python + Telethon |
| **Legal Bot** | Node.js (shares repo with API) |
| **API** | Node.js |
| **ZK-Vault** | Go |
| **Chain** | Hyperledger Besu (EVM) + Solidity |
| **Ingestion path** | Synchronous HTTP POST from bots to API |
| **Frontend** | Vite + React + Tailwind + WebCrypto |
| **Data** | PostgreSQL (metadata), Redis (health, quota) |
| **Storage** | S3 or MinIO |

---

## Repo Structure (Monorepo)

```
docs/                    # Whitepaper + Systems Architecture
services/orchestrator/   # Go - Mbot Army Orchestrator
services/mbots/          # Python (Telethon) - MTProto agents
services/legal-bot/      # Node.js - Standard Bot API
services/api/            # Node.js - REST API, auth, verification
services/zk-vault/       # Go - Hashing, encryption, Merkle, anchoring
chain/                   # Solidity contracts, Besu deployment
frontend/                # React - Dashboard + Verification Portal
pkg/                     # Shared schemas, crypto, OpenAPI (optional)
```

---

## Phase 1 - Foundation

**Goal:** Anchoring and storage work; no real ingestion yet (use fixtures).

- **Blockchain**: Besu PoA (docker-compose), Anchor contract (TenantID → ChatID → MerkleRoot → Timestamp).
- **Databases**: PostgreSQL (tenants, users, roles, chats, message_metadata, tier, retention); Redis (health, quota).
- **Blob storage**: S3/MinIO for encrypted blobs only.
- **ZK-Vault (Go)**: Schema (Metadata_Hash, Ciphertext_Blob ref); hashing rule; Merkle tree; anchor-on-chain service.
- **Workspace data model**: Tenants, users, roles (owner/admin/member/auditor), chats, API keys.
- **Client-side crypto spec**: WebCrypto AES-256-GCM; Master Key at chat registration; key wrap for media. Document flow only.

**Deliverables:** Anchor on chain; store/retrieve encrypted blob refs; Merkle batching; workspace schema; key-provisioning flow documented.

---

## Phase 2 - Ingestion

**Goal:** Messages from Telegram flow into pipeline and anchor.

- **Dashboard**: Chat registration flow; key generation (WebCrypto); key provisioning to API; bot onboarding UI.
- **Legal Sentinel (Node.js)**: Bot API; post Genesis Affidavit; receive messages/edits/deletes; HTTP POST to ingestion API. Uses key from registration (RAM only).
- **Mbot Orchestrator (Go)**: Assign chats to Mbots; behavioral engine (jitter, typing, sleep); health monitor (Cooked 0-100%, Toasted alerts); warming service.
- **Mbots (Python/Telethon)**: MTProto; session on tmpfs; report to orchestrator/API; sacrificial pool (Free) vs dedicated (paid).

**Deliverables:** Legal Bot + one Mbot; end-to-end message → hash → encrypt → store → anchor.

---

## Phase 3 - Transformation Hardening

**Goal:** Tier-driven batching, retention, RAM-only plaintext, crypto wipe.

- **Tier config**: Anchor every N messages; retention per tier (7d / 30d / 1y / 3y / 10y).
- **ZK-Vault**: Plaintext only in RAM; tmpfs for staging; wipe after encrypt.
- **Death Row**: Grace period → suspend ingestion → prune blobs → sever key link. Merkle roots + Verification API remain 10 years.

**Deliverables:** Anchoring cadence per tier; retention and pruning job; crypto wipe; tmpfs session handling.

---

## Phase 4 - Management

**Goal:** PMAS, billing, tenant limits, Death Row automation.

- **PMAS**: p99 latency, CGNAT tracking, metered data per tenant; modem IP reset API.
- **Tenant/tier**: Signup, tier assignment, limits; billing hooks (Stripe or placeholder); Death Row on non-payment.

**Deliverables:** Tenant CRUD; PMAS metrics; Death Row triggered by billing; health/ops API or dashboard.

---

## Phase 5 - Verification and Portal

**Goal:** Public proof of existence.

- **Verification API**: REST; accept canonical or Telegram JSON; verify against Merkle roots and chain; return validity + chain proof. No auth.
- **Verification Portal**: Drag-and-drop or paste; convert Telegram → canonical; show green/red + tx/block/root.
- **Genesis**: Record and expose "genesis present" in verification response.

**Deliverables:** Public verification endpoint; Verification Portal; Genesis in response.

---

## Security Constraints

- **RAM-only plaintext**: Plaintext only in tmpfs during hash+encrypt; never persist.
- **Server blindness**: Store only Ciphertext_Blob + Metadata_Hash; no Master Key.
- **Crypto wipe**: On delete, sever key link; delete wrapped keys.
- **Mbot sessions**: Session files on tmpfs; clear on shutdown.

---

## Documentation

- Add `docs/WHITEPAPER.md` and `docs/SYSTEMS-ARCHITECTURE.md` (full blueprint).
- Update README to reference docs and four-layer topology.
- Trim DESIGN.md to summary or merge into SYSTEMS-ARCHITECTURE.

---

## Out of Scope (MVP)

- Multi-messenger: Telegram-only; extension points for later.
- Genesis disclaimer storage: Config or DB; implementation detail.
- Deployment: Assume containerized; topology deferred.
- Consortium membership: Besu validators; single vs multi-org deferred.
