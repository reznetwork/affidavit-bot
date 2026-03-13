# WHITEPAPER: Affidavit Immutable Registry Protocol

**Project Name:** Affidavit  
**Concept:** Decentralized, High-Integrity Communication Archiving  
**Architecture:** Hybrid-Storage Zero-Knowledge (ZK) Anchor  
**Status:** System Blueprint v1.0

---

## 1. Executive Summary
**Affidavit** is a multi-tenant, high-security service designed to create an immutable, third-party verifiable record of chat communications. By combining **Zero-Knowledge (ZK)** encryption with a **Private Consortium Blockchain**, Affidavit provides corporate and legal entities with an unalterable "Chain of Custody" for digital evidence without compromising data privacy or ownership.

## 2. The Problem: The "Memory Hole" in Modern Comms
Modern messengers (Telegram, WhatsApp, Signal) allow for retroactive editing and deletion of messages. In legal or corporate disputes, this creates a "Memory Hole" where evidence can be destroyed. 
- **Centralized Vulnerability**: Standard archiving services store data in a way that can be seized, raided, or tampered with.
- **Lack of Proof**: There is no public, mathematical way to prove a specific message existed at a specific time once it has been deleted.

## 3. The Affidavit Solution
Affidavit acts as a **"Blind Witness."** It listens to chats, hashes the data, encrypts the content, and anchors the integrity of that record to a blockchain forever.

### 3.1. Hybrid-Storage "Anchor" Model
To balance cost and speed, Affidavit does not store bulk text on the blockchain.
1. **The Vault (Off-Chain)**: Encrypted message blobs and media are stored in a distributed, multi-tenant database.
2. **The Anchor (On-Chain)**: Batches of message hashes are bundled into a **Merkle Tree**. Only the **Root Hash** is written to a Private Consortium Blockchain (Hyperledger Besu).

### 3.2. Zero-Knowledge Privacy
- **Client-Side Encryption**: Encryption keys are generated and held by the Tenant. Content is encrypted via **AES-256-GCM** before it leaves the client’s browser or the ingestion RAM.
- **Server Blindness**: Affidavit servers store only gibberish. If the datacenter is breached, the data is useless.

## 4. The "Mbot Army" (Ingestion Layer)
Affidavit utilizes a fleet of specialized agents to monitor chats:
- **Legal Sentinel (Standard Bot)**: Compliant, high-stability monitoring via standard APIs.
- **Affidavit Mbot (MTProto Agent)**: Advanced agents that mimic human behavior (typing, scrolling, reading) to capture message edits and deletions while avoiding platform bans.
- **Proxy Management**: Paid tiers utilize **Dedicated 4G/5G Mobile Proxies** with a specialized Monitoring & Accounting Subsystem (PMAS) to maintain high reputation and bypass CGNAT detection.

## 5. Service Tiers & Lifecycle


| Tier | Target | Ingestion Engine | Retention Policy |
| :--- | :--- | :--- | :--- |
| **Free** | Community | Sacrificial Mbots | 7-day Blobs |
| **Freelancer** | Solopreneurs | Basic Mbots | 30-day Blobs |
| **Team/Business** | SMEs | Dedicated 4G/5G Fleet | 3-year Blobs |
| **Enterprise** | Corporations | High-Trust Custom Army | 10+ Year Blobs |

**The 10-Year Guarantee**: If a tenant stops paying, encrypted blobs are cryptographically wiped after a grace period. However, the **Blockchain Root Hashes** and **Verification API** remain active for 10 years, allowing anyone with a local backup to prove its authenticity.

## 6. Compliance & Legal Framework
- **Consent by Participation**: Upon entry, the agent posts a "Genesis Affidavit" (Legal Disclaimer). Continued participation in the chat constitutes legal agreement to the recording.
- **Verification Portal**: A public web tool and API allow third-party auditors to verify any log export against the blockchain record without needing access to the private data.

## 7. Technical Stack
- **Ingestion**: Go, Python (Telethon/Pyrogram).
- **Blockchain**: Hyperledger Besu (Private PoA).
- **Encryption**: WebCrypto API (Client-side).
- **Storage**: PostgreSQL (Metadata) + S3 (Blobs).

---
*Affidavit: What is written is anchored. What is anchored is truth.*
