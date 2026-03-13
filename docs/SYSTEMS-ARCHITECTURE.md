# Systems Architecture Blueprint - Immutable Chat Registry

## 1. High-Level System Topology

The system is a Hybrid-Cloud & Blockchain architecture designed for Zero-Knowledge (ZK) data persistence and verifiable integrity.

- **Ingestion Layer (The Army):** Distributed fleet of Bots and Mbots.
- **Transformation Layer (The Crypt):** Server-side hashing and client-side encryption.
- **Persistence Layer (The Ledger & Vault):** Private EVM Chain and Encrypted Blob Storage.
- **Management Layer (The Commander):** Billing, Proxy Accounting, and Health Monitoring.

## 2. Tiered Ingestion Strategy

| Component | Free Tier | Freelancer / Team / Business | Enterprise |
|-----------|-----------|------------------------------|------------|
| Primary Driver | Standard "Legal" Bot API | Dedicated MTProto Mbots | Custom Proxy Fleet |
| Advanced Logs | Sacrificial Mbots (Pool) | Dedicated Managed Mbots | Dedicated Managed Mbots |
| Proxy Infra | Shared Datacenter IPs | Dedicated 4G/5G Mobile | Global Residential/Mobile |
| Disclaimer | Mandatory (Admin choice to pin) | Optional Pinning | Fully Customizable |

## 3. Technical Component Breakdown

### A. The Mbot Army Orchestrator

- **Behavioral Engine:** Randomized GetHistory, SendChatAction typing, variable sleep jitter.
- **Health Monitor:** Tracks "Cooked" status (0-100%). "Toasted" alerts on PeerFloodError or latency spikes.
- **Warming Service:** Automated lifecycle for new accounts; joining low-risk groups to build Telegram "Trust Score."

### B. Proxy Monitoring & Accounting Subsystem (PMAS)

- **Monitoring:** Real-time p99 latency, CGNAT IP rotation tracking, carrier throttling detection.
- **Accounting:** Metered data usage (GB) per Tenant. Controls "Sticky Session" duration for account reputation.
- **Hardware Control:** API-driven IP resets for 4G/5G modems when reputation drops.

### C. Zero-Knowledge (ZK) Vault

- **Encryption:** AES-256-GCM. Master Key generated in Tenant's browser via WebCrypto API.
- **Server Blindness:** Servers store only Ciphertext_Blob and Metadata_Hash.
- **Media:** Encrypted with unique file-key, wrapped with Tenant's Public Key.

### D. Consortium Blockchain (The Anchor)

- **Network:** Private Hyperledger Besu (Proof-of-Authority).
- **Logic:** Periodic anchoring of Merkle Tree Roots.
- **Smart Contract:** Maps TenantID -> ChatID -> MerkleRoot -> Timestamp.

## 4. Data Lifecycle & Retention

1. **Ingestion:** Message captured -> Hashed -> Encrypted -> Stored in DB.
2. **Anchoring:** Every N messages (by Tier), Merkle Root pushed to Blockchain.
3. **Audit/Verification:** Public Portal (drag-and-drop) and REST API.
4. **Death Row (Non-payment):** Grace Period -> Suspension -> Pruning -> Permanence (10-year hashes).

## 5. Technology Stack

- **Backend:** Go (Orchestrator), Python/Telethon (Mbots), Node.js (API).
- **Database:** PostgreSQL (Metadata), Redis (Health/Quota).
- **Storage:** AWS S3 or MinIO (Encrypted Blobs).
- **Blockchain:** Hyperledger Besu (EVM Compatible).
- **Frontend:** React.js + Tailwind, WebCrypto (Encryption).

## 6. Critical Security Constraints

- **RAM-Only Plaintext:** Ingestion servers use tmpfs; plaintext exists only in volatile memory during encryption cycle.
- **Cryptographic Wipe:** On deletion, Tenant's Public Key link is severed; stored blobs become unrecoverable.
