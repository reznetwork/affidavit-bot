import { Router } from "express";
import jwt from "jsonwebtoken";
import { db } from "../db.js";

export const authRouter = Router();

authRouter.post("/register", async (req, res) => {
  try {
    const { email, password } = req.body;
    if (!email || !password) {
      return res.status(400).json({ error: "email and password required" });
    }
    // Placeholder: store hash (use bcrypt in production)
    const passwordHash = Buffer.from(password).toString("base64");
    const r = await db.pool.query(
      "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email",
      [email, passwordHash]
    );
    const token = jwt.sign(
      { userId: r.rows[0].id },
      process.env.JWT_SECRET || "dev-secret",
      { expiresIn: "7d" }
    );
    res.json({ token, user: { id: r.rows[0].id, email: r.rows[0].email } });
  } catch (e) {
    if (e.code === "23505") return res.status(409).json({ error: "email exists" });
    res.status(500).json({ error: e.message });
  }
});

authRouter.post("/login", async (req, res) => {
  try {
    const { email, password } = req.body;
    if (!email || !password) return res.status(400).json({ error: "email and password required" });
    const r = await db.pool.query("SELECT id, email, password_hash FROM users WHERE email = $1", [
      email,
    ]);
    if (r.rows.length === 0) return res.status(401).json({ error: "invalid credentials" });
    const stored = Buffer.from(r.rows[0].password_hash, "base64").toString();
    if (password !== stored) return res.status(401).json({ error: "invalid credentials" });
    const token = jwt.sign(
      { userId: r.rows[0].id },
      process.env.JWT_SECRET || "dev-secret",
      { expiresIn: "7d" }
    );
    res.json({ token, user: { id: r.rows[0].id, email: r.rows[0].email } });
  } catch (e) {
    res.status(500).json({ error: e.message });
  }
});
