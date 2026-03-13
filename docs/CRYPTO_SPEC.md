# Client-Side Crypto and Key Provisioning

## Overview

Affidavit uses **AES-256-GCM** for message encryption. The Master Key is generated **client-side** in the tenant's browser via WebCrypto API when registering a chat, before any bot is added.

## Flow

1. **Chat Registration (Dashboard)**
   - Tenant initiates "Register Chat" with chat ID or invite link.
   - Browser generates Master Key via `crypto.subtle.generateKey()` (AES-GCM, 256-bit).
   - Browser derives or wraps material needed for server-side encryption in RAM only.
   - Client provisions encryption context (e.g. public key or wrapped key material) to the API.
   - Server stores only the provisioned context; **never** the Master Key.
   - Bot can now be added to the chat.

2. **Ingestion**
   - Messages arrive at ingestion (Legal Bot / Mbot).
   - Server uses provisioned context in **RAM only** to encrypt.
   - Plaintext exists only during hash+encrypt cycle; never persisted.
   - Ciphertext stored in S3; metadata hash in PostgreSQL.

3. **Media**
   - Unique file-key per media.
   - File-key wrapped with tenant's public key.
   - Store: wrapped key + ciphertext only.

## WebCrypto API Usage

- **Algorithm:** AES-GCM, 256-bit key
- **IV:** 12 bytes, random, prepended to ciphertext or stored with blob
- **Key wrap for media:** Use ECDH or similar for wrapping file-keys with tenant public key

## Key Recovery

**No recovery.** Lost Master Key = unrecoverable blobs. Document this clearly in onboarding.
