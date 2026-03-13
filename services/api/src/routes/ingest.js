import { Router } from "express";
import crypto from "crypto";
import { S3Client, PutObjectCommand, CreateBucketCommand, HeadBucketCommand } from "@aws-sdk/client-s3";
import { db } from "../db.js";

const ZK_VAULT_URL = process.env.ZK_VAULT_URL || "http://localhost:8081";

const s3 = new S3Client({
  endpoint: process.env.S3_ENDPOINT || "http://localhost:9000",
  region: process.env.S3_REGION || "us-east-1",
  credentials: {
    accessKeyId: process.env.S3_ACCESS_KEY || "minioadmin",
    secretAccessKey: process.env.S3_SECRET_KEY || "minioadmin",
  },
  forcePathStyle: true,
});

const BUCKET = process.env.S3_BUCKET || "affidavit-blobs";

// Ensure bucket exists (MinIO)
async function ensureBucket() {
  try {
    await s3.send(new HeadBucketCommand({ Bucket: BUCKET }));
  } catch {
    await s3.send(new CreateBucketCommand({ Bucket: BUCKET }));
  }
}
ensureBucket().catch(console.warn);

export const ingestRouter = Router();

function hashApiKey(key) {
  return crypto.createHash("sha256").update(key).digest("hex");
}

function getTenantFromApiKey(key) {
  const keyHash = hashApiKey(key);
  return db.pool.query(
    "SELECT tenant_id FROM api_keys WHERE key_hash = $1",
    [keyHash]
  ).then(r => r.rows[0]?.tenant_id);
}

ingestRouter.post("/message", async (req, res) => {
  try {
    const apiKey = req.headers["x-api-key"];
    if (!apiKey) return res.status(401).json({ error: "x-api-key required" });
    const tenantId = await getTenantFromApiKey(apiKey);
    if (!tenantId) return res.status(401).json({ error: "invalid api key" });

    const { chat_id, message_id, timestamp, content_hash, ciphertext } = req.body;
    if (!chat_id || !message_id || content_hash == null) {
      return res.status(400).json({ error: "chat_id, message_id, content_hash required" });
    }

    const blobRef = `${tenantId}/${chat_id}/${message_id}`;
    if (ciphertext) {
      const buf = Buffer.isBuffer(ciphertext) ? ciphertext : Buffer.from(ciphertext, "base64");
      await s3.send(new PutObjectCommand({
        Bucket: BUCKET,
        Key: blobRef,
        Body: buf,
      }));
    }

    const r = await fetch(`${ZK_VAULT_URL}/v1/store`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        tenant_id: tenantId,
        chat_id,
        message_id: Number(message_id),
        timestamp: timestamp || Date.now(),
        content_hash,
        blob_ref: blobRef,
      }),
    });
    if (!r.ok) {
      const t = await r.text();
      throw new Error(t || r.statusText);
    }
    res.json({ status: "stored" });
  } catch (e) {
    res.status(500).json({ error: e.message });
  }
});

ingestRouter.post("/anchor", async (req, res) => {
  try {
    const apiKey = req.headers["x-api-key"];
    if (!apiKey) return res.status(401).json({ error: "x-api-key required" });
    const tenantId = await getTenantFromApiKey(apiKey);
    if (!tenantId) return res.status(401).json({ error: "invalid api key" });

    const { chat_id } = req.body;
    if (!chat_id) return res.status(400).json({ error: "chat_id required" });

    const r = await fetch(`${ZK_VAULT_URL}/v1/anchor`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ tenant_id: tenantId, chat_id }),
    });
    const data = await r.json();
    if (!r.ok) return res.status(r.status).json(data);
    res.json(data);
  } catch (e) {
    res.status(500).json({ error: e.message });
  }
});
