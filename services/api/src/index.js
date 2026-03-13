import "dotenv/config";
import express from "express";
import cors from "cors";
import { db } from "./db.js";
import { authRouter, ingestRouter, verifyRouter } from "./routes/index.js";

const app = express();
app.use(cors());
app.use(express.json());

app.get("/health", (_, res) => res.json({ status: "ok" }));

app.use("/v1/auth", authRouter);
app.use("/v1/ingest", ingestRouter);
app.use("/v1/verify", verifyRouter);

const port = process.env.PORT || 8080;
db.migrate()
  .then(() => app.listen(port, () => console.log(`API listening on :${port}`)))
  .catch((err) => {
    console.error("Migration failed:", err);
    process.exit(1);
  });
