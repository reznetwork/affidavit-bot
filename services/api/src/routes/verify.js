import { Router } from "express";
import { db } from "../db.js";

const ZK_VAULT_URL = process.env.ZK_VAULT_URL || "http://localhost:8081";

export const verifyRouter = Router();

// Public verification - no auth required
verifyRouter.post("/", async (req, res) => {
  try {
    const { tenant_id, chat_id, hashes } = req.body;
    if (!tenant_id || !chat_id || !Array.isArray(hashes)) {
      return res.status(400).json({ error: "tenant_id, chat_id, hashes required" });
    }

    // Query ZK-Vault or DB for verification
    const r = await fetch(`${ZK_VAULT_URL}/v1/verify`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ tenant_id, chat_id, hashes }),
    });
    // ZK-Vault may not have verify endpoint yet - fallback to API DB query
    if (!r.ok) {
      const verified = await verifyAgainstDb(tenant_id, chat_id, hashes);
      return res.json(verified);
    }
    const data = await r.json();
    res.json(data);
  } catch (e) {
    res.status(500).json({ error: e.message });
  }
});

async function verifyAgainstDb(tenantId, chatId, hashes) {
  const client = await db.pool.connect();
  try {
    let allFound = true;
    for (const h of hashes) {
      const r = await client.query(
        `SELECT 1 FROM message_metadata WHERE tenant_id = $1 AND chat_id = $2 AND metadata_hash = $3`,
        [tenantId, chatId, h]
      );
      if (r.rows.length === 0) allFound = false;
    }
    const roots = await client.query(
      `SELECT DISTINCT root_hash, tx_hash FROM message_metadata 
       WHERE tenant_id = $1 AND chat_id = $2 AND anchored = TRUE LIMIT 1`,
      [tenantId, chatId]
    );
    return {
      valid: allFound,
      root_hash: roots.rows[0]?.root_hash,
      tx_hash: roots.rows[0]?.tx_hash,
      genesis_present: true,
    };
  } finally {
    client.release();
  }
}
