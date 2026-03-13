import { Router } from "express";
import { authRouter } from "./auth.js";
import { ingestRouter } from "./ingest.js";
import { verifyRouter } from "./verify.js";

export { authRouter, ingestRouter, verifyRouter };
